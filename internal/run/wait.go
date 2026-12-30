package run

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/nicolaspearson/claude-ephant/internal/atomicfile"
	"github.com/nicolaspearson/claude-ephant/internal/transcript"
)

// Fixed, with no option: a time a user could stretch is a stale tab a coordinator never hears of.
const (
	bindWithin    = 2 * time.Minute
	deliverWithin = 5 * time.Minute
	silentAfter   = 15 * time.Minute
)

const (
	staleBind        = "bind"
	staleClose       = "close"
	staleIdle        = "idle"
	staleShort       = "short"
	staleSilent      = "silent"
	staleUndelivered = "undelivered"
)

// Line is one thing a coordinator is told: Tell is the message for the user, and Next the ele run command that acts on
// it, empty where none does.
type Line struct {
	Next string
	Tell string
	Text string
}

// Wake is what a waiting coordinator is told: Marks are the stale events that keep a condition in Lines from being
// told twice.
type Wake struct {
	Lines []Line
	Marks []Event
	Notes []Note
}

// StopReader keeps, for each transcript one wait has read, how far it read and what those lines held.
type StopReader struct {
	read map[string]*transcriptRead
}

type condition struct {
	line  Line
	mark  Event
	since time.Time
}

type transcriptRead struct {
	background transcript.Background
	offset     int64
	summaries  []transcript.StopSummary
}

// Alive is when a hook of the tab last ran, whether or not it recorded an event; zero where none has.
func Alive(directory string, tab string) time.Time {
	info, err := os.Stat(alivePath(directory, tab))
	if err != nil {
		return time.Time{}
	}
	return info.ModTime()
}

// Attention lists each event since the last wait returned that the coordinator acts on, then each condition of a tab
// or an answer not reported since it arose.
func Attention(directory string, id string, events []Event, now time.Time) Wake {
	final := Fold(events)
	waited := final.Waited
	state := State{Mode: ModeManual}
	var wake Wake
	// firstIndex has where each tab's commit was first recorded: before the last wait returned, it has been told.
	firstIndex := map[string]int{}
	for index, event := range events {
		key := event.Tab + " " + event.Commit
		recorded, again := firstIndex[key]
		if !state.apply(event) {
			continue
		}
		if event.Kind == EventCommit && !again {
			firstIndex[key] = index
		}
		if index < waited {
			continue
		}
		tab := state.Tab(event.Tab)
		switch event.Kind {
		case EventAligned:
			// A holds verdict asks nothing of anyone. Judged on the final state, since a later event may have superseded it.
			if owed, ok := final.Alignment(event.Plan); event.Verdict == VerdictMisaligned && ok && owed.Verdict != nil && owed.Verdict.ID == event.ID {
				wake.Lines = append(wake.Lines, Misaligned(id, event.Plan, event.Tab, event.Text))
			}
		case EventCommit:
			// Who made it is judged on the final state: ele run wait can record a commit before ele run commit's own event.
			made := final.Tab(event.Tab).commit(event.Commit)
			sha := event.Commit[:min(7, len(event.Commit))]
			line := Line{
				Tell: fmt.Sprintf("Tab %s's commit %s landed: %s. It waits in the push queue.", tab.ID, sha, made.Subject),
				Text: fmt.Sprintf("commit: %s %s %s", tab.ID, sha, made.Subject),
			}
			switch {
			case made.Outside():
				line.Text += " (made outside ele run commit)"
				line.Tell = fmt.Sprintf("Commit %s in tab %s's checkout was made outside the run, not by the tab: %s.", sha, tab.ID, made.Subject)
			// The event that says who made it follows in this wake, and tells the commit once.
			case event.By == "":
				continue
			case again && recorded < waited:
				line.Text += " (the tab's own, by ele run commit; told before as made outside)"
				line.Tell = fmt.Sprintf("Tab %s made commit %s after all, by ele run commit, though it was told as made outside the run: %s.", tab.ID, sha, made.Subject)
			}
			if made.Boundary {
				line.Next = "ele run align --run " + id
				line.Text += " (a boundary)"
				line.Tell += " It ticks an item another plan waits on or ends its batch, so each plan tied to it is due an alignment pass."
			}
			wake.Lines = append(wake.Lines, line)
		case EventCommitRefused:
			wake.Lines = append(wake.Lines, Line{
				Tell: fmt.Sprintf("Tab %s's commit was refused and nothing was committed: ele %s. The tab retries once that is settled, or asks you about it.", tab.ID, event.Text),
				Text: fmt.Sprintf("refused: %s (%s %s): ele %s", tab.ID, tab.Plan, tab.Item, event.Text),
			})
		case EventGone:
			// An abort marks every tab gone at once, and the coordinator ran it.
			if event.Reason != EventAbort {
				tell := fmt.Sprintf("Tab %s's session ended before its item %s was closed.", tab.ID, named(*tab))
				if unjudged := tab.Unjudged(); !tab.Writes && len(unjudged) > 0 {
					tell = fmt.Sprintf("Tab %s's session ended before it recorded a verdict on %s.", tab.ID, strings.Join(unjudged, ", "))
				} else if !tab.Writes {
					tell = fmt.Sprintf("Tab %s's session ended after it recorded each verdict.", tab.ID)
				}
				wake.Lines = append(wake.Lines, Line{
					Tell: tell,
					Text: fmt.Sprintf("gone: %s (%s)", tab.ID, cmp.Or(event.Reason, "no reason given")),
				})
			}
		case EventNote:
			wake.Notes = append(wake.Notes, Note{At: event.At, From: event.From, Text: event.Text})
		case EventPermission:
			wake.Lines = append(wake.Lines, permission(*tab, event.Text))
		case EventQuestion:
			wake.Lines = append(wake.Lines, asked(id, *tab, event.ID, event.Text))
		case EventReport:
			first, _, _ := strings.Cut(event.Text, "\n")
			wake.Lines = append(wake.Lines, Line{
				Next: fmt.Sprintf("ele run status --run %s --tab %s", id, tab.ID),
				Tell: fmt.Sprintf("Tab %s reported on %s: %s", tab.ID, named(*tab), first),
				Text: fmt.Sprintf("report from %s (%s %s): %s", tab.ID, tab.Plan, tab.Item, first),
			})
		}
	}
	for _, standing := range conditions(directory, id, state, now) {
		mark := standing.mark
		if marked, reported := state.Stale[staleKey(mark.Reason, cmp.Or(mark.ID, mark.Tab))]; reported && !marked.Before(standing.since) {
			continue
		}
		mark.At, mark.Kind = now, EventStale
		wake.Lines, wake.Marks = append(wake.Lines, standing.line), append(wake.Marks, mark)
	}
	return wake
}

// Closed is the line that tells a coordinator a finished tab's window was closed; ele run next opens no tab for a due
// plan, so next names align then.
func Closed(id string, tab Tab, alignmentDue bool) Line {
	tell := fmt.Sprintf("Tab %s's item %s is reported and committed, and its window is closed.", tab.ID, named(tab))
	if !tab.Writes {
		tell = fmt.Sprintf("Tab %s recorded its verdicts on %s; its window is closed.", tab.ID, strings.Join(tab.Plans, ", "))
	}
	next := "ele run next --run " + id
	if alignmentDue {
		next = "ele run align --run " + id
		tell += " A plan is due an alignment pass, which opens before that plan's next item."
	}
	return Line{
		Next: next,
		Tell: tell,
		Text: fmt.Sprintf("closed: %s (%s)", tab.ID, named(tab)),
	}
}

// Misaligned is the line that tells a coordinator an alignment pass found the plan misaligned.
func Misaligned(id string, plan string, tab string, finding string) Line {
	return Line{
		Next: "ele run align --run " + id,
		Tell: fmt.Sprintf("Tab %s found %s misaligned: %s", tab, plan, finding),
		Text: fmt.Sprintf("misaligned: %s, by %s: %s", plan, tab, finding),
	}
}

// Open lists what still stands for the coordinator, told or not: each open question of a live tab, each tab waiting on
// a permission prompt, each idle tab still owing a report, a commit or a verdict, and each tab or answer past its time.
// A standing misaligned verdict is the caller's, since whether it stands depends on the plan file.
func Open(directory string, id string, state State, now time.Time) []Line {
	var lines []Line
	for _, question := range state.Questions {
		if tab := state.Tab(question.Tab); question.Open() && tab != nil && tab.Live() {
			lines = append(lines, asked(id, *tab, question.ID, question.Text))
		}
	}
	for _, tab := range state.Tabs {
		if tab.State == TabPermission {
			lines = append(lines, permission(tab, tab.Asks))
		}
	}
	for _, standing := range conditions(directory, id, state, now) {
		lines = append(lines, standing.line)
	}
	return lines
}

// StopEnds gives events with how each stopped tab's stop ended appended, read from its transcript, for a reader that
// records nothing: only a wait records a stop's end, so a tab that stopped with no wait running would otherwise read as
// stopped without end.
func StopEnds(events []Event, now time.Time) []Event {
	var reader StopReader
	withEnds := slices.Clip(events)
	for _, tab := range Fold(events).Tabs {
		if tab.State != TabStopped {
			continue
		}
		if outcome, ended := reader.StopOutcome(tab); ended {
			outcome.At = cmp.Or(outcome.At, now)
			withEnds = append(withEnds, outcome)
		}
	}
	return withEnds
}

// StopOutcome reads the transcript the tab's last stop named for whether that stop has ended, and gives the event that
// records how: idle; continued where a hook kept the turn going, at the time the transcript gives; or background where
// a launch of the tab's own, started since any go-on, is still out and the tab owes work. A transcript it has never
// read holds no end yet. As of 2026-12-11 (Claude Code 2.1.332) the stop's summary is written once its slowest Stop
// hook ends, so no hook can see it, and is stamped to the millisecond, so a summary in the stop event's own millisecond
// is that stop's; as of 2026-12-12 an agent's hand-back starts the tab's next turn, a command's end not seen. Each call
// reads only what was appended since the reader's last call on that transcript.
func (reader *StopReader) StopOutcome(tab Tab) (Event, bool) {
	read := reader.advance(tab.Transcript)
	since := tab.Stopped.Truncate(time.Millisecond)
	for _, summary := range read.summaries {
		// A timestamp that does not parse reads as the zero time, before any stop.
		at, _ := time.Parse(time.RFC3339Nano, summary.Timestamp)
		switch {
		case at.Before(since):
		case summary.Continued:
			return Event{At: at, Kind: EventContinued, Stopped: tab.Stopped, Tab: tab.ID}, true
		// A launch such as a dev server may never end, so one beside a tab owing nothing, or from before its go-on, would
		// hold it working for good.
		case tab.owesWork() && len(read.background.Pending(tab.WentOn)) > 0:
			return Event{Kind: EventBackground, Stopped: tab.Stopped, Tab: tab.ID}, true
		default:
			return Event{Kind: EventIdle, Stopped: tab.Stopped, Tab: tab.ID}, true
		}
	}
	return Event{}, false
}

// A last line with no newline is taken only once it is whole JSON: the session may be writing it. A file shorter than
// what was read is a new one, read from its start.
func (reader *StopReader) advance(path string) *transcriptRead {
	if reader.read == nil {
		reader.read = map[string]*transcriptRead{}
	}
	read := reader.read[path]
	if read == nil {
		read = &transcriptRead{}
		reader.read[path] = read
	}
	file, err := os.Open(path)
	if err != nil {
		return read
	}
	defer file.Close()
	if info, statErr := file.Stat(); statErr == nil && info.Size() < read.offset {
		*read = transcriptRead{}
	}
	if _, err = file.Seek(read.offset, io.SeekStart); err != nil {
		return read
	}
	raw, _ := io.ReadAll(file)
	for len(raw) > 0 {
		line, rest, whole := bytes.Cut(raw, []byte("\n"))
		if !whole && !json.Valid(line) {
			break
		}
		if summary, ok := transcript.StopSummaryLine(line); ok {
			read.summaries = append(read.summaries, summary)
		}
		read.background.Read(line)
		read.offset += int64(len(raw) - len(rest))
		raw = rest
	}
	return read
}

func (line Line) String() string {
	text := line.Text + "\n  tell: " + line.Tell
	if line.Next != "" {
		text += "\n  next: " + line.Next
	}
	return text
}

func Touch(directory string, tab string) error {
	path := alivePath(directory, tab)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	now := Clock()
	return os.Chtimes(path, now, now)
}

// TryWait holds the run's wait lock; held is false where another wait has it.
func TryWait(directory string) (unlock func(), held bool, err error) {
	return atomicfile.TryLock(filepath.Join(directory, "wait.lock"))
}

// Unclosed is the line that tells a coordinator a finished tab's window would not close, with the stale mark that
// keeps it from being told twice; tell is false where it has been told since the tab's last event.
func Unclosed(state State, tab Tab, failure error, now time.Time) (line Line, mark Event, tell bool) {
	if marked, told := state.Stale[staleKey(staleClose, tab.ID)]; told && !marked.Before(tab.LastEvent) {
		return Line{}, Event{}, false
	}
	// Rex's stderr can run to several lines, and a line with no tell under it reads as an older ele.
	reason := strings.Join(strings.Fields(failure.Error()), " ")
	line = Line{
		Tell: fmt.Sprintf("Tab %s is finished, but its window %s would not close: %s. Close that window yourself.", tab.ID, tab.Peer, reason),
		Text: fmt.Sprintf("stale: %s is finished and its window would not close: %s", tab.ID, reason),
	}
	return line, Event{At: now, Kind: EventStale, Reason: staleClose, Tab: tab.ID}, true
}

func alivePath(directory string, tab string) string {
	return filepath.Join(directory, "tabs", tab+".alive")
}

func asked(id string, tab Tab, question string, text string) Line {
	return Line{
		Next: fmt.Sprintf(`ele run answer --run %s %s -- "<label>"`, id, question),
		Tell: fmt.Sprintf("[%s %s %s] %s", question, tab.Plan, tab.Item, text),
		Text: fmt.Sprintf("question %s from %s (%s %s): %s", question, tab.ID, tab.Plan, tab.Item, text),
	}
}

// conditions lists each idle tab still owing a report, a commit or a verdict, and each tab or answer past its time,
// with the stale mark that keeps a wait from telling it twice and when it arose.
func conditions(directory string, id string, state State, now time.Time) []condition {
	var found []condition
	add := func(mark Event, since time.Time, line Line) {
		found = append(found, condition{line: line, mark: mark, since: since})
	}
	for _, tab := range state.Tabs {
		window := fmt.Sprintf("Tab %s, window %s,", tab.ID, tab.Peer)
		switch tab.State {
		case TabCleared:
			if now.Sub(tab.LastEvent) > bindWithin {
				add(Event{Reason: staleBind, Tab: tab.ID}, tab.LastEvent, Line{
					Tell: fmt.Sprintf("%s has not started its session within %s of its /clear: a trust or login dialog there is yours to answer.", window, wordedMinutes(bindWithin)),
					Text: fmt.Sprintf("stale: %s has not bound within %s of its /clear", tab.ID, minutes(bindWithin)),
				})
			}
		case TabIdle:
			if tab.Report == nil && !tab.Closable() && !state.Awaiting(tab.ID) {
				line := Line{
					Tell: window + " stopped with neither a report nor an open question.",
					Text: fmt.Sprintf("idle: %s is idle with neither a report nor an open question", tab.ID),
				}
				// A read-only tab reports nothing: what it owes is a verdict on each plan it was opened for.
				if unjudged := tab.Unjudged(); !tab.Writes && len(unjudged) > 0 {
					line = Line{
						Tell: fmt.Sprintf("%s stopped with no verdict on %s.", window, strings.Join(unjudged, ", ")),
						Text: fmt.Sprintf("idle: %s is idle with no verdict on %s", tab.ID, strings.Join(unjudged, ", ")),
					}
				}
				add(Event{Reason: staleIdle, Tab: tab.ID}, tab.LastChange, line)
			} else if tab.Writes && tab.CommittedShort() && !tab.Committed() && !state.Awaiting(tab.ID) {
				// Not closed by the wait: the item is left unticked, and whether to leave it is the user's. Its mark is its
				// own: a commit moves no LastChange, so the mark of a line told before the commit would hide this one.
				add(Event{Reason: staleShort, Tab: tab.ID}, tab.LastChange, Line{
					Next: fmt.Sprintf("ele run status --run %s --tab %s", id, tab.ID),
					Tell: fmt.Sprintf("%s committed %s short of done and stopped, the item left unticked in its plan.", window, named(tab)),
					Text: fmt.Sprintf("idle: %s is idle, committed short of done", tab.ID),
				})
			} else if tab.Writes && !tab.Committed() && !state.Awaiting(tab.ID) {
				add(Event{Reason: staleIdle, Tab: tab.ID}, tab.LastChange, Line{
					Next: fmt.Sprintf("ele run status --run %s --tab %s", id, tab.ID),
					Tell: fmt.Sprintf("%s reported %s and stopped with no commit of its own since.", window, named(tab)),
					Text: fmt.Sprintf("idle: %s is idle, reported and not committed", tab.ID),
				})
			}
		case TabSpawned:
			if now.Sub(tab.Spawned) > bindWithin {
				add(Event{Reason: staleBind, Tab: tab.ID}, tab.Spawned, Line{
					Tell: fmt.Sprintf("%s has not started its session within %s of being opened: a trust or login dialog there is yours to answer.", window, wordedMinutes(bindWithin)),
					Text: fmt.Sprintf("stale: %s has not bound within %s of its spawn", tab.ID, minutes(bindWithin)),
				})
			}
		case TabStopped:
			if now.Sub(tab.Stopped) > silentAfter {
				add(Event{Reason: staleSilent, Tab: tab.ID}, tab.Stopped, Line{
					Tell: fmt.Sprintf("%s stopped %s ago and has recorded nothing since: it may be dead; look at that window.", window, wordedMinutes(silentAfter)),
					Text: fmt.Sprintf("stale: %s stopped %s ago and its transcript records no end to that stop", tab.ID, minutes(silentAfter)),
				})
			}
		case TabWorking:
			since := tab.LastEvent
			if alive := Alive(directory, tab.ID); alive.After(since) {
				since = alive
			}
			// No hook fires while a turn reads, thinks or waits on an agent, but its transcript grows.
			if info, err := os.Stat(tab.Transcript); err == nil && info.ModTime().After(since) {
				since = info.ModTime()
			}
			if now.Sub(since) > silentAfter {
				add(Event{Reason: staleSilent, Tab: tab.ID}, since, Line{
					Tell: fmt.Sprintf("%s has recorded nothing for %s while working: it may be dead, or idle while a command it started, such as a dev server, keeps running; look at that window.", window, wordedMinutes(silentAfter)),
					Text: fmt.Sprintf("stale: %s has recorded nothing for %s while working", tab.ID, minutes(silentAfter)),
				})
			}
		}
	}
	for _, question := range state.Questions {
		if tab := state.Tab(question.Tab); !question.Open() && !question.Delivered && tab.Live() && now.Sub(question.Answered) > deliverWithin {
			add(Event{ID: question.ID, Reason: staleUndelivered}, question.Answered, Line{
				Tell: fmt.Sprintf("Tab %s, window %s, has not taken its answer to %s for %s.", tab.ID, tab.Peer, question.ID, wordedMinutes(deliverWithin)),
				Text: fmt.Sprintf("stale: the answer to %s has gone undelivered to %s for %s", question.ID, tab.ID, minutes(deliverWithin)),
			})
		}
	}
	return found
}

func minutes(duration time.Duration) string {
	return fmt.Sprintf("%dm", int(duration.Minutes()))
}

func named(tab Tab) string {
	return strings.TrimSpace(tab.Plan + " " + tab.Item)
}

func permission(tab Tab, text string) Line {
	return Line{
		Tell: fmt.Sprintf("Tab %s, window %s, waits on a permission prompt: %s. You answer it in that window; Claude cannot answer it for you.", tab.ID, tab.Peer, text),
		Text: fmt.Sprintf("permission: %s waits on a permission prompt: %s", tab.ID, text),
	}
}

func staleKey(reason string, subject string) string {
	return reason + " " + subject
}

func wordedMinutes(duration time.Duration) string {
	return fmt.Sprintf("%d minutes", int(duration.Minutes()))
}
