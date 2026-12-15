package run

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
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

// Wake is what a waiting coordinator is told: Marks are the stale events that keep a condition in Lines from being
// told twice.
type Wake struct {
	Lines []string
	Marks []Event
	Notes []Note
}

// StopReader keeps, for each transcript one wait has read, how far it read and what those lines held.
type StopReader struct {
	read map[string]*transcriptRead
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
func Attention(directory string, events []Event, now time.Time) Wake {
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
			// The coordinator runs ele run align on it; a holds verdict asks nothing of anyone. Judged on the final state,
			// since a later event may have superseded it.
			if owed, ok := final.Alignment(event.Plan); event.Verdict == VerdictMisaligned && ok && owed.Verdict != nil && owed.Verdict.ID == event.ID {
				wake.Lines = append(wake.Lines, fmt.Sprintf("misaligned: %s, by %s: %s", event.Plan, event.Tab, event.Text))
			}
		case EventCommit:
			// Who made it is judged on the final state: ele run wait can record a commit before ele run commit's own event.
			made := final.Tab(event.Tab).commit(event.Commit)
			line := fmt.Sprintf("commit: %s %s %s", tab.ID, event.Commit[:min(7, len(event.Commit))], made.Subject)
			switch {
			case made.Outside():
				line += " (made outside ele run commit)"
			// The event that says who made it follows in this wake, and tells the commit once.
			case event.By == "":
				continue
			case again && recorded < waited:
				line += " (the tab's own, by ele run commit; told before as made outside)"
			}
			wake.Lines = append(wake.Lines, line)
		case EventCommitRefused:
			wake.Lines = append(wake.Lines, fmt.Sprintf("refused: %s (%s %s): ele %s", tab.ID, tab.Plan, tab.Item, event.Text))
		case EventGone:
			// An abort marks every tab gone at once, and the coordinator ran it.
			if event.Reason != EventAbort {
				wake.Lines = append(wake.Lines, fmt.Sprintf("gone: %s (%s)", tab.ID, cmp.Or(event.Reason, "no reason given")))
			}
		case EventNote:
			wake.Notes = append(wake.Notes, Note{At: event.At, From: event.From, Text: event.Text})
		case EventPermission:
			wake.Lines = append(wake.Lines, fmt.Sprintf("permission: %s waits on a permission prompt: %s", tab.ID, event.Text))
		case EventQuestion:
			wake.Lines = append(wake.Lines, fmt.Sprintf("question %s from %s (%s %s): %s", event.ID, tab.ID, tab.Plan, tab.Item, event.Text))
		case EventReport:
			first, _, _ := strings.Cut(event.Text, "\n")
			wake.Lines = append(wake.Lines, fmt.Sprintf("report from %s (%s %s): %s", tab.ID, tab.Plan, tab.Item, first))
		}
	}
	once := func(mark Event, since time.Time, line string) {
		if marked, reported := state.Stale[staleKey(mark.Reason, cmp.Or(mark.ID, mark.Tab))]; reported && !marked.Before(since) {
			return
		}
		mark.At, mark.Kind = now, EventStale
		wake.Lines, wake.Marks = append(wake.Lines, line), append(wake.Marks, mark)
	}
	for _, tab := range state.Tabs {
		switch tab.State {
		case TabCleared:
			if now.Sub(tab.LastEvent) > bindWithin {
				once(Event{Reason: staleBind, Tab: tab.ID}, tab.LastEvent, fmt.Sprintf("stale: %s has not bound within %s of its /clear", tab.ID, minutes(bindWithin)))
			}
		case TabIdle:
			if tab.Report == nil && !tab.Closable() && !state.Awaiting(tab.ID) {
				line := fmt.Sprintf("idle: %s is idle with neither a report nor an open question", tab.ID)
				// A read-only tab reports nothing: what it owes is a verdict on each plan it was opened for.
				if unjudged := tab.Unjudged(); !tab.Writes && len(unjudged) > 0 {
					line = fmt.Sprintf("idle: %s is idle with no verdict on %s", tab.ID, strings.Join(unjudged, ", "))
				}
				once(Event{Reason: staleIdle, Tab: tab.ID}, tab.LastChange, line)
			} else if tab.Writes && tab.CommittedShort() && !tab.Committed() && !state.Awaiting(tab.ID) {
				// Not closed by the wait: the item is left unticked, and whether to leave it is the user's. Its mark is its
				// own: a commit moves no LastChange, so the mark of a line told before the commit would hide this one.
				once(Event{Reason: staleShort, Tab: tab.ID}, tab.LastChange, fmt.Sprintf("idle: %s is idle, committed short of done", tab.ID))
			} else if tab.Writes && !tab.Committed() && !state.Awaiting(tab.ID) {
				once(Event{Reason: staleIdle, Tab: tab.ID}, tab.LastChange, fmt.Sprintf("idle: %s is idle, reported and not committed", tab.ID))
			}
		case TabSpawned:
			if now.Sub(tab.Spawned) > bindWithin {
				once(Event{Reason: staleBind, Tab: tab.ID}, tab.Spawned, fmt.Sprintf("stale: %s has not bound within %s of its spawn", tab.ID, minutes(bindWithin)))
			}
		case TabStopped:
			if now.Sub(tab.Stopped) > silentAfter {
				once(Event{Reason: staleSilent, Tab: tab.ID}, tab.Stopped, fmt.Sprintf("stale: %s stopped %s ago and its transcript records no end to that stop", tab.ID, minutes(silentAfter)))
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
				once(Event{Reason: staleSilent, Tab: tab.ID}, since, fmt.Sprintf("stale: %s has recorded nothing for %s while working", tab.ID, minutes(silentAfter)))
			}
		}
	}
	for _, question := range state.Questions {
		if tab := state.Tab(question.Tab); !question.Open() && !question.Delivered && tab.Live() && now.Sub(question.Answered) > deliverWithin {
			once(Event{ID: question.ID, Reason: staleUndelivered}, question.Answered, fmt.Sprintf("stale: the answer to %s has gone undelivered to %s for %s", question.ID, tab.ID, minutes(deliverWithin)))
		}
	}
	return wake
}

// StopOutcome reads the transcript the tab's last stop named for whether that stop has ended, and gives the event that
// records how: idle; continued where a hook kept the turn going, at the time the transcript gives; or background where
// a launch of the tab's own is still out and the tab owes work or, writing, has not committed. A transcript it has never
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
		// A committed tab, one committed short of done, or a read-only one with each verdict in, owes nothing more, and a
		// launch such as a dev server may never end.
		case (tab.owesWork() || tab.Writes && !tab.Committed() && !tab.CommittedShort()) && len(read.background.Pending()) > 0:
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
func Unclosed(state State, tab Tab, failure error, now time.Time) (line string, mark Event, tell bool) {
	if marked, told := state.Stale[staleKey(staleClose, tab.ID)]; told && !marked.Before(tab.LastEvent) {
		return "", Event{}, false
	}
	line = fmt.Sprintf("stale: %s is finished and its window would not close: %v", tab.ID, failure)
	return line, Event{At: now, Kind: EventStale, Reason: staleClose, Tab: tab.ID}, true
}

func alivePath(directory string, tab string) string {
	return filepath.Join(directory, "tabs", tab+".alive")
}

func minutes(duration time.Duration) string {
	return fmt.Sprintf("%dm", int(duration.Minutes()))
}

func staleKey(reason string, subject string) string {
	return reason + " " + subject
}
