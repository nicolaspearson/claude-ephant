// Package run keeps a run's append-only ledger and folds it into the run's state.
package run

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/nicolaspearson/claude-ephant/internal/atomicfile"
)

const (
	ByAutoPilot = "auto-pilot"
	// ByRun marks a commit ele run commit made; one RecordCommits finds has no By unless it is the first carrying the
	// tab's pending subject.
	ByRun           = "run"
	ByUser          = "user"
	DefaultLauncher = "claude"
	ModeAutoPilot   = "auto-pilot"
	ModeManual      = "manual"
	endedName       = "ended"
	ledgerName      = "events.jsonl"
)

const (
	EventAbort             = "abort"
	EventAction            = "action"
	EventActionDone        = "action-done"
	EventAligned           = "aligned"
	EventAnswer            = "answer"
	EventBackground        = "background"
	EventBind              = "bind"
	EventCleared           = "cleared"
	EventClosed            = "closed"
	EventCommit            = "commit"
	EventCommitPending     = "commit-pending"
	EventCommitRefused     = "commit-refused"
	EventConfirm           = "confirm"
	EventContinued         = "continued"
	EventCoordinator       = "coordinator"
	EventCoordinatorEnd    = "coordinator-end"
	EventDelivered         = "delivered"
	EventDone              = "done"
	EventEndTried          = "end-tried"
	EventGone              = "gone"
	EventHold              = "hold"
	EventIdle              = "idle"
	EventLeft              = "left"
	EventMode              = "mode"
	EventNote              = "note"
	EventOverturn          = "overturn"
	EventPassed            = "passed"
	EventPermission        = "permission"
	EventPermissionRequest = "permission-request"
	EventPrompt            = "prompt"
	EventQuestion          = "question"
	EventRefused           = "refused"
	EventRelease           = "release"
	EventReport            = "report"
	EventSpawn             = "spawn"
	EventStale             = "stale"
	EventStart             = "start"
	EventStop              = "stop"
	EventTies              = "ties"
	EventWaited            = "waited"
)

const (
	TabCleared    = "cleared"
	TabClosed     = "closed"
	TabGone       = "gone"
	TabIdle       = "idle"
	TabPermission = "permission"
	TabSpawned    = "spawned"
	TabStopped    = "stopped"
	TabWorking    = "working"
)

const (
	VerdictHolds      = "holds"
	VerdictMisaligned = "misaligned"
	VerdictRuled      = "ruled"
)

// Clock stamps an event appended with no time and dates a new run's id.
var Clock = time.Now

var unsafeID = regexp.MustCompile(`^\.+|[^A-Za-z0-9._-]`)

// Action is something only the user can do, a deploy, a message or an approval, open until the user says it is done.
type Action struct {
	At   time.Time
	Done bool
	ID   string
	Kind string
	Text string
}

// Alignment is what a plan is owed after another plan's boundary commit: a verdict on whether it still holds, or, where
// Verdict is set, an answer to a misaligned one.
type Alignment struct {
	// Checkout is where Commit was made.
	Checkout string
	Commit   string
	// From is the plan Commit was made for.
	From string
	// Order places Commit among the run's commits, a later one higher.
	Order int
	// Range is what a pass opened now answers for: each commit recorded for a plan tied to it past the furthest commit
	// a verdict on it answers for.
	Range   []Landed
	Verdict *Verdict
}

// Ruled is how many of the run's commits a ruling now answers for: those the standing misaligned verdict's pass read,
// which an align tab's hold can leave short of a later boundary, else up to the boundary. A later commit is read at the
// next boundary, not ruled unseen.
func (a Alignment) Ruled() int {
	if a.Verdict != nil {
		return a.Verdict.Since
	}
	return a.Order + 1
}

type Commit struct {
	At time.Time
	// Boundary marks a commit ele run commit made that ticks an item another plan waits on or ends the item's batch.
	Boundary bool
	By       string
	SHA      string
	// Short marks a commit ele run commit made of an item its tab reported short of done, its box left unticked.
	Short   bool
	Subject string
}

// Outside is whether the commit was found on a tab's checkout with nothing yet saying ele run commit made it.
func (c Commit) Outside() bool {
	return c.By != ByRun
}

type Coordinator struct {
	// Ended is the reason the session's SessionEnd gave; empty while none is recorded.
	Ended   string
	Session string
}

// Event is one line of the ledger; a kind reads only the fields it sets.
type Event struct {
	At          time.Time           `json:"at"`
	Kind        string              `json:"kind"`
	Action      string              `json:"action,omitempty"`
	Answer      string              `json:"answer,omitempty"`
	Base        string              `json:"base,omitempty"`
	Block       string              `json:"block,omitempty"`
	Boundary    bool                `json:"boundary,omitempty"`
	By          string              `json:"by,omitempty"`
	Checkout    string              `json:"checkout,omitempty"`
	Cite        string              `json:"cite,omitempty"`
	Commit      string              `json:"commit,omitempty"`
	Decisions   []string            `json:"decisions,omitempty"`
	Deny        []string            `json:"deny,omitempty"`
	Findings    []string            `json:"findings,omitempty"`
	From        string              `json:"from,omitempty"`
	Group       string              `json:"group,omitempty"`
	Hash        string              `json:"hash,omitempty"`
	Header      string              `json:"header,omitempty"`
	ID          string              `json:"id,omitempty"`
	Item        string              `json:"item,omitempty"`
	Items       []string            `json:"items,omitempty"`
	Keeps       []string            `json:"keeps,omitempty"`
	Landed      int                 `json:"landed,omitempty"`
	Launcher    string              `json:"launcher,omitempty"`
	Mode        string              `json:"mode,omitempty"`
	MultiSelect bool                `json:"multi_select,omitempty"`
	Options     []Option            `json:"options,omitempty"`
	Path        string              `json:"path,omitempty"`
	Paths       []string            `json:"paths,omitempty"`
	Peer        string              `json:"peer,omitempty"`
	Plan        string              `json:"plan,omitempty"`
	Plans       []string            `json:"plans,omitempty"`
	PluginDir   string              `json:"plugin_dir,omitempty"`
	Reason      string              `json:"reason,omitempty"`
	Recommended string              `json:"recommended,omitempty"`
	Ref         string              `json:"ref,omitempty"`
	Root        string              `json:"root,omitempty"`
	Session     string              `json:"session,omitempty"`
	Short       bool                `json:"short,omitempty"`
	Spec        string              `json:"spec,omitempty"`
	Stopped     time.Time           `json:"stopped,omitzero"`
	Subject     string              `json:"subject,omitempty"`
	Tab         string              `json:"tab,omitempty"`
	Text        string              `json:"text,omitempty"`
	Through     int                 `json:"through,omitempty"`
	Ties        map[string][]string `json:"ties,omitempty"`
	Transcript  string              `json:"transcript,omitempty"`
	Verdict     string              `json:"verdict,omitempty"`
	Waits       map[string][]string `json:"waits,omitempty"`
	Window      string              `json:"window,omitempty"`
	Writes      bool                `json:"writes,omitempty"`
}

// Landed is a commit recorded for a tab's plan; a commit of a tab with no plan is not kept.
type Landed struct {
	Boundary bool
	Checkout string
	Plan     string
	SHA      string
}

type Note struct {
	At   time.Time
	From string
	Text string
}

type Option struct {
	Description string `json:"description,omitempty"`
	Label       string `json:"label"`
}

// Pass is the user's pass of a plan group's local test, for the group's items as they stood.
type Pass struct {
	At    time.Time
	Group string
	Items []string
	Plan  string
}

type Question struct {
	Answer      string
	Answered    time.Time
	At          time.Time
	By          string
	Cite        string
	Delivered   bool
	Header      string
	ID          string
	MultiSelect bool
	Options     []Option
	Recommended string
	// Settled is the kind of the event by which the user settled an auto-pilot answer, confirm or overturn; empty for
	// one still provisional, and for an answer the user gave.
	Settled string
	Tab     string
	Text    string
}

type Report struct {
	At        time.Time
	Decisions []string
	Keeps     []string
	Short     bool
	Text      string
}

type State struct {
	Actions      []Action
	Coordinators []Coordinator
	// Ended is empty while the run is live, else the kind of the event that ended it.
	Ended string
	// EndTried counts the commits of Landed recorded when ele run done last refused on unanswered ones: each is a
	// boundary from then on.
	EndTried int
	// Holds has each held commit's reason by its full sha.
	Holds map[string]string
	// Landed has the commits of the run's plans in the order recorded, which is the order alignment goes by: two
	// events can carry one time.
	Landed   []Landed
	Launcher string
	Mode     string
	// ModeHash is the sha256 of the spec file auto-pilot was granted against; empty under manual.
	ModeHash  string
	Notes     []Note
	Passes    []Pass
	PluginDir string
	Questions []Question
	Ref       string
	Root      string
	Spec      string
	// Stale holds when each condition ele run wait reports once was last reported, by staleKey.
	Stale map[string]time.Time
	Tabs  []Tab
	// Ties is nil where no ties event was recorded: every plan then bears on every other.
	Ties     map[string][]string
	Verdicts []Verdict
	// Waited counts the events the last ele run wait to return had read.
	Waited int
	// Waits has, by plan ref, the items of that plan another plan's open item waits on, as the last ties event recorded.
	Waits map[string][]string
}

type Tab struct {
	// Asks is the tool call the tab's permission dialog asks about, as its PermissionRequest hook recorded it in this
	// turn, or the Notification's message where none was; a turn's prompt and its stop clear it.
	Asks string
	// Background is whether the tab's last stop was read as stopped beside a launch of its own still out, not mid-turn;
	// any later event of the tab clears it, a commit apart, which is found on its checkout.
	Background bool
	Base       string
	Block      string
	Checkout   string
	// CommitRefused is why ele run commit last refused the tab, empty once a commit of its own followed.
	CommitRefused string
	Commits       []Commit
	Deny          []string
	// Findings are the misaligned verdicts an align-<n> tab was opened to apply, held for it while it is live.
	Findings []string
	ID       string
	Item     string
	// Landed counts the commits of State.Landed a read-only tab was opened after, as its spawn says: its verdict
	// answers for those, and for none that landed while it read.
	Landed int
	// LastChange is the time of the tab's last event that changed what it owes or holds: a report, a question, an answer
	// or finding delivered, a verdict or a refused commit. An idle tab is told again only once it has passed.
	LastChange time.Time
	// LastEvent is the time of the tab's last event but a commit, which is found on its checkout and is not the tab's doing.
	LastEvent time.Time
	// Left are the paths the user ruled the ended tab left uncommitted, once LeftRuled; none means it left nothing.
	Left      []string
	LeftRuled bool
	// Path is the plan file's, relative to Checkout.
	Path string
	// Paths are the plan files of Plans, each relative to Checkout, in Plans' order.
	Paths []string
	Peer  string
	// Pending is the subject and short mark of the commit ele run commit is making, nil once a commit of its own or a
	// refusal is recorded: a commit whose own event failed to append is known only by its subject.
	Pending *Commit
	Plan    string
	// Plans are the refs a read-only tab was opened to judge.
	Plans   []string
	Refused bool
	Report  *Report
	// Reported is when the tab first reported: a commit from then on is its own, though it reports again after.
	Reported time.Time
	Session  string
	Spawned  time.Time
	State    string
	Stopped  time.Time
	// Transcript is the path its bind or last stop named: ele run wait reads it for whether a stop ended the turn and
	// whether a quiet turn is alive.
	Transcript string
	// Verdicts are the plans of Plans the tab has recorded a verdict for.
	Verdicts []string
	// WentOn is the first prompt after the tab's last short commit, zero until one: from then it owes its item again.
	WentOn time.Time
	Window string
	Writes bool
}

// Verdict is an alignment verdict on a plan: a read-only tab's holds or misaligned, or the coordinator's ruled, with
// the commit the plan was due after and the plan file's sha256 when it was recorded.
type Verdict struct {
	At       time.Time
	Checkout string
	Commit   string
	// Delivered is whether a misaligned finding has been given to a tab writing in the plan's checkout.
	Delivered bool
	Hash      string
	ID        string
	// Path is the plan file's, relative to Checkout.
	Path string
	Plan string
	// Since counts the commits of State.Landed the verdict answers for: those its tab was opened after, or for a
	// ruling the count it was given, every commit before it where none was recorded.
	Since   int
	Tab     string
	Text    string
	Verdict string
}

// Append holds the ledger's lock for its one write, so two processes appending at once interleave no line. After a
// last line with no newline, which a killed append or a copy leaves, it starts its own on a new line, or Read would
// drop both.
func Append(directory string, event Event) error {
	if event.At.IsZero() {
		event.At = Clock()
	}
	event.At = event.At.UTC()
	var line bytes.Buffer
	encoder := json.NewEncoder(&line)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(event); err != nil {
		return err
	}
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return err
	}
	path := filepath.Join(directory, ledgerName)
	unlock, err := atomicfile.Lock(path + ".lock")
	if err != nil {
		return err
	}
	defer unlock()
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	written := line.Bytes()
	if info, statErr := file.Stat(); statErr == nil && info.Size() > 0 {
		last := make([]byte, 1)
		if _, readErr := file.ReadAt(last, info.Size()-1); readErr == nil && last[0] != '\n' {
			written = append([]byte("\n"), written...)
		}
	}
	_, err = file.Write(written)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	return err
}

// Changed counts the paths git status lists in the checkout, untracked ones included whatever the checkout's
// status.showUntrackedFiles says; with paths, only those, each taken literally.
func Changed(ctx context.Context, checkout string, paths ...string) (int, error) {
	listed, err := git(ctx, checkout, append([]string{"--literal-pathspecs", "status", "--porcelain", "--untracked-files=normal", "--"}, paths...)...)
	if err != nil {
		return 0, err
	}
	return strings.Count(listed, "\n"), nil
}

// CommitInfo gives a commit's git commit time, to the second, and its subject.
func CommitInfo(ctx context.Context, checkout string, sha string) (time.Time, string, error) {
	// A user's log.showSignature would print the signature check before the line asked for.
	output, err := git(ctx, checkout, "log", "-1", "--no-show-signature", "--format=%ct%x00%s", sha)
	if err != nil {
		return time.Time{}, "", err
	}
	stamp, subject, _ := strings.Cut(strings.TrimSpace(output), "\x00")
	seconds, err := strconv.ParseInt(stamp, 10, 64)
	if err != nil {
		return time.Time{}, "", fmt.Errorf("commit %s: time %q: %w", sha, stamp, err)
	}
	return time.Unix(seconds, 0).UTC(), subject, nil
}

// CommitPaths commits the named paths as they stand in the working tree and nothing else the index holds, adding
// first those git does not track and does not ignore, and gives the new HEAD. Each path is taken literally, never as
// a pattern. Where the commit fails, as on a hook or a signing error, what it added is unstaged again: left in the
// index, it would ride the user's next commit.
func CommitPaths(ctx context.Context, checkout string, subject string, paths []string) (string, error) {
	untracked, err := git(ctx, checkout, append([]string{"--literal-pathspecs", "ls-files", "--others", "--exclude-standard", "-z", "--"}, paths...)...)
	if err != nil {
		return "", err
	}
	added := strings.FieldsFunc(untracked, func(separator rune) bool { return separator == 0 })
	if len(added) > 0 {
		if _, err = git(ctx, checkout, append([]string{"--literal-pathspecs", "add", "--"}, added...)...); err != nil {
			return "", err
		}
	}
	if _, err = git(ctx, checkout, append([]string{"--literal-pathspecs", "commit", "--quiet", "--message", subject, "--"}, paths...)...); err != nil {
		if len(added) > 0 {
			// --force: a hook that rewrote the new file leaves the index differing from it, which rm otherwise refuses;
			// with --cached nothing in the working tree is touched.
			_, unstageErr := git(ctx, checkout, append([]string{"--literal-pathspecs", "rm", "--cached", "--force", "--quiet", "--"}, added...)...)
			err = errors.Join(err, unstageErr)
		}
		return "", err
	}
	return Head(ctx, checkout)
}

func Directory(dataDirectory string, id string) string {
	return filepath.Join(dataDirectory, "runs", id)
}

// EndMarked is whether the run's directory holds the file MarkEnded leaves.
func EndMarked(directory string) bool {
	_, err := os.Lstat(filepath.Join(directory, endedName))
	return err == nil
}

// Fold ignores a kind it does not know, a spawn naming no tab, a second spawn of a tab id, an event naming a tab no
// spawn opened, any other event for a tab already gone or closed, an idle, continued or background for a tab not
// stopped at the stop it names, a question with a taken id or none, an answer to no open question, a delivery of
// anything but an answer to the tab's own question or a misaligned verdict on a plan in the tab's checkout, an action
// with a taken id or none, an action-done or a release of nothing open or held, a hold naming no commit, a left naming
// no writing tab that is gone or closed, an aligned naming no tab that is not ruled, a mode that is neither manual nor
// auto-pilot, a confirm or an overturn of anything but a provisional answer, and a coordinator-end naming no session
// the run lists.
func Fold(events []Event) State {
	state := State{Mode: ModeManual}
	for _, event := range events {
		state.apply(event)
	}
	return state
}

func Head(ctx context.Context, checkout string) (string, error) {
	head, err := git(ctx, checkout, "rev-parse", "HEAD")
	return strings.TrimSpace(head), err
}

func List(dataDirectory string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(dataDirectory, "runs"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, entry := range entries {
		if entry.IsDir() {
			ids = append(ids, entry.Name())
		}
	}
	return ids, nil
}

// Lock is held from reading the ledger to appending what was decided from it, where two callers deciding at once
// would give two questions one id or answer one question twice.
func Lock(directory string) (func(), error) {
	return atomicfile.Lock(filepath.Join(directory, "run.lock"))
}

// MarkEnded leaves an empty file in the directory of a run whose ledger holds its end, so a search for live runs
// passes the run by without reading its ledger. The ledger stays the truth: a run with no such file is read and
// folded. The file's name sorts before the ledger's, so a copy made in name order that holds it holds the end too.
func MarkEnded(directory string) error {
	return os.WriteFile(filepath.Join(directory, endedName), nil, 0o600)
}

// NewID adds a date and a number that never form the note-id shape, eight digits, a dash and six hex characters, while n
// stays under six digits; a spec name that itself holds that shape passes through unchanged. Leading dots become a
// dash, since an id starting with a dot names no run.
func NewID(specBase string, now time.Time, taken func(string) bool) string {
	prefix := cmp.Or(unsafeID.ReplaceAllString(specBase, "-"), "-") + "-" + now.Format("20060102") + "-"
	for n := 1; ; n++ {
		if id := prefix + strconv.Itoa(n); !taken(id) {
			return id
		}
	}
}

func (q Question) Open() bool {
	return q.Answer == ""
}

// Provisional is whether auto-pilot gave the answer and the user has neither confirmed nor overturned it.
func (q Question) Provisional() bool {
	return q.By == ByAutoPilot && q.Settled == ""
}

// Read skips a line that does not decode and a last line with no newline, which an append or a copy was cut inside;
// a run with no ledger reads as no events.
func Read(directory string) ([]Event, error) {
	content, err := os.ReadFile(filepath.Join(directory, ledgerName))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var events []Event
	for {
		line, rest, whole := bytes.Cut(content, []byte("\n"))
		if !whole {
			return events, nil
		}
		content = rest
		var event Event
		if json.Unmarshal(line, &event) == nil && event.Kind != "" {
			events = append(events, event)
		}
	}
}

// RecordCommits appends a commit event for each commit past a live writing tab's base that state holds none for, and,
// while the tab has a pending commit, for one held with no By that carries its subject; the first commit carrying the
// pending subject gets By and Short from it, since ele run commit's own event can fail after its git write. A checkout
// git cannot read is named in the error and the other tabs still recorded.
func RecordCommits(ctx context.Context, directory string, state State) error {
	var failed []error
	for _, tab := range state.Tabs {
		if !tab.Live() || !tab.Writes || tab.Base == "" || tab.Checkout == "" {
			continue
		}
		listed, err := git(ctx, tab.Checkout, "rev-list", "--reverse", tab.Base+"..HEAD")
		if err != nil {
			failed = append(failed, err)
			continue
		}
		pending := tab.Pending
		for _, sha := range strings.Fields(listed) {
			held := slices.IndexFunc(tab.Commits, func(commit Commit) bool { return commit.SHA == sha })
			if held >= 0 && (tab.Commits[held].By != "" || pending == nil) {
				continue
			}
			at, subject, err := CommitInfo(ctx, tab.Checkout, sha)
			if err == nil && held >= 0 && subject != pending.Subject {
				continue
			}
			if err == nil {
				event := Event{At: at, Checkout: tab.Checkout, Commit: sha, Kind: EventCommit, Subject: subject, Tab: tab.ID}
				if pending != nil && subject == pending.Subject {
					event.Boundary, event.By, event.Short, pending = pending.Boundary, ByRun, pending.Short, nil
				}
				err = Append(directory, event)
			}
			if err != nil {
				failed = append(failed, err)
				break
			}
		}
	}
	return errors.Join(failed...)
}

// Alignment is what the plan is owed, and whether it is owed anything. A boundary commit recorded for a plan tied to it
// makes it due. A holds or a ruled verdict that answers for that commit clears it, a tab's answering for the commits
// recorded before the tab was opened and a ruling for those Alignment.Ruled counted when it was given; a misaligned one
// leaves it due, and the caller clears that where the plan file no longer has the verdict's hash. A misaligned verdict
// a live align tab holds answers for later commits too, unless a verdict on the plan followed it.
func (s State) Alignment(ref string) (Alignment, bool) {
	at := len(s.Landed) - 1
	for at >= 0 && (!s.tied(ref, s.Landed[at].Plan) || !s.boundary(at)) {
		at--
	}
	if at < 0 {
		return Alignment{}, false
	}
	owed := Alignment{Checkout: s.Landed[at].Checkout, Commit: s.Landed[at].SHA, From: s.Landed[at].Plan, Order: at}
	from := 0
	for _, verdict := range s.Verdicts {
		if verdict.Plan == ref {
			from = max(from, verdict.Since)
		}
	}
	for index := from; index < len(s.Landed); index++ {
		if s.tied(ref, s.Landed[index].Plan) {
			owed.Range = append(owed.Range, s.Landed[index])
		}
	}
	newer := false
	for index := len(s.Verdicts) - 1; index >= 0; index-- {
		verdict := &s.Verdicts[index]
		if verdict.Plan != ref {
			continue
		}
		// The newest verdict that answers for the commit decides: a tab opened before a ruling can record after it. A
		// held one answers past later commits only where no verdict on the plan followed it, a ruling included.
		if verdict.Since <= at && (newer || !s.held(verdict.ID)) {
			newer = true
			continue
		}
		if verdict.Verdict != VerdictMisaligned {
			return Alignment{}, false
		}
		owed.Verdict = verdict
		break
	}
	return owed, true
}

// Awaiting is whether the tab has a question whose answer it has not been given, answered yet or not.
func (s State) Awaiting(tab string) bool {
	for _, question := range s.Questions {
		if question.Tab == tab && !question.Delivered {
			return true
		}
	}
	return false
}

// Coordinates is whether the run lists the session as a coordinator, its session ended or not.
func (s State) Coordinates(session string) bool {
	return session != "" && slices.ContainsFunc(s.Coordinators, func(coordinator Coordinator) bool { return coordinator.Session == session })
}

func (s State) Live() bool {
	return s.Ended == ""
}

// Overtook is the place in Landed of the last commit, among the first count, recorded for a plan tied to ref; -1 where
// there is none.
func (s State) Overtook(ref string, count int) int {
	at := min(count, len(s.Landed)) - 1
	for at >= 0 && !s.tied(ref, s.Landed[at].Plan) {
		at--
	}
	return at
}

// Passed is whether the user passed the plan's group with these items, in any order, at or after ele run commit last
// committed one of them, short commits aside: an added item changes the items, and one committed again after the pass
// owes a new one.
func (s State) Passed(plan string, group string, items []string) bool {
	var since time.Time
	for _, tab := range s.Tabs {
		if tab.Plan != plan || !slices.Contains(items, tab.Item) {
			continue
		}
		for _, commit := range tab.Commits {
			if commit.By == ByRun && !commit.Short && commit.At.After(since) {
				since = commit.At
			}
		}
	}
	want := slices.Sorted(slices.Values(items))
	return slices.ContainsFunc(s.Passes, func(pass Pass) bool {
		return pass.Plan == plan && pass.Group == group && !pass.At.Before(since) && slices.Equal(slices.Sorted(slices.Values(pass.Items)), want)
	})
}

// Provisional are the questions whose auto-pilot answers still await the user, in the order asked.
func (s State) Provisional() []Question {
	var awaiting []Question
	for _, question := range s.Questions {
		if question.Provisional() {
			awaiting = append(awaiting, question)
		}
	}
	return awaiting
}

// Tab is the run's tab of that id in any state, nil where it has none.
func (s State) Tab(id string) *Tab {
	for at := range s.Tabs {
		if s.Tabs[at].ID == id {
			return &s.Tabs[at]
		}
	}
	return nil
}

// Closable is whether the tab's work is over: a writing tab idle with its item reported and committed, a read-only
// tab idle with a verdict for each plan it was opened for, at least one.
func (t Tab) Closable() bool {
	if t.State != TabIdle {
		return false
	}
	if !t.Writes {
		return len(t.Plans) > 0 && len(t.Unjudged()) == 0
	}
	return t.Committed()
}

// Committed is whether the tab reported and ele run commit made a commit, not a short one, on its checkout at or after
// its first report; a commit recorded before ele run commit's own event is not yet known to be short.
func (t Tab) Committed() bool {
	return t.Report != nil && slices.ContainsFunc(t.Commits, func(commit Commit) bool { return commit.By == ByRun && !commit.Short && t.since(commit) })
}

// CommittedOutside is whether the tab reported and a commit with no by was found on its checkout at or after its first
// report.
func (t Tab) CommittedOutside() bool {
	return t.Report != nil && slices.ContainsFunc(t.Commits, func(commit Commit) bool { return commit.Outside() && t.since(commit) })
}

// CommittedShort is whether the tab committed, through ele run commit, an item it reported short of done.
func (t Tab) CommittedShort() bool {
	return t.Report != nil && t.Report.Short && slices.ContainsFunc(t.Commits, func(commit Commit) bool { return commit.Short && t.since(commit) })
}

func (t Tab) Live() bool {
	return t.State != TabClosed && t.State != TabGone
}

// Unjudged are the plans a read-only tab was opened to judge and has recorded no verdict on.
func (t Tab) Unjudged() []string {
	var owed []string
	for _, ref := range t.Plans {
		if !slices.Contains(t.Verdicts, ref) {
			owed = append(owed, ref)
		}
	}
	return owed
}

func (t Tab) owesWork() bool {
	if t.Writes {
		return !t.Committed() && (!t.CommittedShort() || !t.WentOn.IsZero())
	}
	return len(t.Unjudged()) > 0
}

// commit is the tab's recorded commit of that sha, which must be recorded for it.
func (t Tab) commit(sha string) Commit {
	return t.Commits[slices.IndexFunc(t.Commits, func(commit Commit) bool { return commit.SHA == sha })]
}

// A commit carries git's time, to the second, so the first report's is taken to the second too.
func (t Tab) since(commit Commit) bool {
	return !commit.At.Before(t.Reported.Truncate(time.Second))
}

func (s *State) action(id string) *Action {
	for at := range s.Actions {
		if s.Actions[at].ID == id {
			return &s.Actions[at]
		}
	}
	return nil
}

// apply reports whether the event changed the state.
func (s *State) apply(event Event) bool {
	switch event.Kind {
	case EventAbort, EventDone:
		s.Ended = event.Kind
	case EventAction:
		if event.ID == "" || s.action(event.ID) != nil {
			return false
		}
		s.Actions = append(s.Actions, Action{At: event.At, ID: event.ID, Kind: event.Action, Text: event.Text})
	case EventActionDone:
		action := s.action(event.ID)
		if action == nil || action.Done {
			return false
		}
		action.Done = true
	case EventAligned:
		// The coordinator's ruling names no tab; a tab's verdict is the tab's event, dropped once the tab is gone.
		if event.Tab == "" && event.Verdict != VerdictRuled || event.Tab != "" && !s.applyToTab(event) {
			return false
		}
		// A ruling written before rulings carried their count answers for every commit before it.
		since := cmp.Or(event.Landed, len(s.Landed))
		if tab := s.Tab(event.Tab); tab != nil {
			since = tab.Landed
		}
		s.Verdicts = append(s.Verdicts, Verdict{
			At: event.At, Checkout: event.Checkout, Commit: event.Commit, Hash: event.Hash, ID: event.ID, Path: event.Path, Plan: event.Plan,
			Since: since, Tab: event.Tab, Text: event.Text, Verdict: event.Verdict,
		})
	case EventAnswer:
		question := s.question(event.ID)
		if question == nil || !question.Open() {
			return false
		}
		question.Answer, question.Answered, question.By, question.Cite = event.Answer, event.At, event.By, event.Cite
	case EventConfirm, EventOverturn:
		question := s.question(event.ID)
		if question == nil || !question.Provisional() {
			return false
		}
		question.Settled = event.Kind
	case EventCoordinator:
		s.Coordinators = append(s.Coordinators, Coordinator{Session: event.Session})
	case EventCoordinatorEnd:
		at := slices.IndexFunc(s.Coordinators, func(coordinator Coordinator) bool { return coordinator.Session == event.Session })
		if at < 0 {
			return false
		}
		// A session resumed after its end can end again, and the later reason is the one that stands.
		s.Coordinators[at].Ended = event.Reason
	case EventEndTried:
		s.EndTried = max(s.EndTried, event.Landed)
	case EventHold:
		if event.Commit == "" {
			return false
		}
		if s.Holds == nil {
			s.Holds = map[string]string{}
		}
		s.Holds[event.Commit] = event.Reason
	case EventLeft:
		tab := s.Tab(event.Tab)
		if tab == nil || tab.Live() || !tab.Writes {
			return false
		}
		tab.Left, tab.LeftRuled = event.Paths, true
	case EventMode:
		if event.Mode != ModeAutoPilot && event.Mode != ModeManual {
			return false
		}
		s.Mode, s.ModeHash = event.Mode, event.Hash
	case EventNote:
		s.Notes = append(s.Notes, Note{At: event.At, From: event.From, Text: event.Text})
	case EventPassed:
		if event.Plan == "" || event.Group == "" {
			return false
		}
		s.Passes = append(s.Passes, Pass{At: event.At, Group: event.Group, Items: event.Items, Plan: event.Plan})
	case EventRelease:
		if _, held := s.Holds[event.Commit]; !held {
			return false
		}
		delete(s.Holds, event.Commit)
	case EventSpawn:
		if event.Tab == "" || s.Tab(event.Tab) != nil {
			return false
		}
		s.Tabs = append(s.Tabs, Tab{
			Base: event.Base, Block: event.Block, Checkout: event.Checkout, Deny: event.Deny, Findings: event.Findings, ID: event.Tab, Item: event.Item, Landed: event.Landed, LastEvent: event.At,
			Path: event.Path, Paths: event.Paths, Peer: event.Peer, Plan: event.Plan, Plans: event.Plans, Spawned: event.At, State: TabSpawned, Window: event.Window, Writes: event.Writes,
		})
	case EventStale:
		if s.Stale == nil {
			s.Stale = map[string]time.Time{}
		}
		s.Stale[staleKey(event.Reason, cmp.Or(event.ID, event.Tab))] = event.At
	case EventStart:
		s.Launcher, s.PluginDir = cmp.Or(event.Launcher, DefaultLauncher), event.PluginDir
		s.Ref, s.Root, s.Spec = event.Ref, event.Root, event.Spec
	case EventTies:
		s.Ties, s.Waits = event.Ties, event.Waits
	case EventWaited:
		s.Waited = max(s.Waited, event.Through)
	case EventBackground, EventBind, EventCleared, EventClosed, EventCommit, EventCommitPending, EventCommitRefused, EventContinued, EventDelivered, EventGone, EventIdle, EventPermission, EventPermissionRequest, EventPrompt, EventQuestion, EventRefused, EventReport, EventStop:
		return s.applyToTab(event)
	default:
		return false
	}
	return true
}

func (s *State) applyToTab(event Event) bool {
	tab := s.Tab(event.Tab)
	if tab == nil || !tab.Live() {
		return false
	}
	// ele run wait reads each from the transcript, and can append it after the tab has gone on or stopped again.
	if (event.Kind == EventBackground || event.Kind == EventContinued || event.Kind == EventIdle) && (tab.State != TabStopped || !event.Stopped.Equal(tab.Stopped)) {
		return false
	}
	switch event.Kind {
	case EventAligned:
		if !slices.Contains(tab.Verdicts, event.Plan) {
			tab.Verdicts = append(tab.Verdicts, event.Plan)
		}
	case EventBind:
		tab.Session, tab.State = event.Session, TabWorking
		if event.Transcript != "" {
			tab.Transcript = event.Transcript
		}
	case EventCleared:
		// The cleared session is over, so no later hook of it is the tab's.
		tab.Session, tab.State = "", TabCleared
	case EventClosed:
		tab.State = TabClosed
	case EventCommit:
		// Two readers recording at once can each append the same commit, and ele run wait can record one between ele
		// run commit's git write and its event, which is then the only one to say who made it.
		if at := slices.IndexFunc(tab.Commits, func(commit Commit) bool { return commit.SHA == event.Commit }); at >= 0 {
			if tab.Commits[at].By != "" || event.By == "" {
				return false
			}
			tab.CommitRefused, tab.Commits[at].Boundary, tab.Commits[at].By, tab.Commits[at].Short, tab.Pending = "", event.Boundary, event.By, event.Short, nil
			if event.Short {
				tab.WentOn = time.Time{}
			}
			if landed := slices.IndexFunc(s.Landed, func(one Landed) bool { return one.SHA == event.Commit && one.Plan == tab.Plan }); landed >= 0 {
				s.Landed[landed].Boundary = event.Boundary
			}
			return true
		}
		if event.By == ByRun {
			tab.CommitRefused, tab.Pending = "", nil
		}
		if event.Short {
			tab.WentOn = time.Time{}
		}
		tab.Commits = append(tab.Commits, Commit{At: event.At, Boundary: event.Boundary, By: event.By, SHA: event.Commit, Short: event.Short, Subject: event.Subject})
		if tab.Plan != "" {
			s.Landed = append(s.Landed, Landed{Boundary: event.Boundary, Checkout: tab.Checkout, Plan: tab.Plan, SHA: event.Commit})
		}
		return true
	case EventCommitPending:
		tab.Pending = &Commit{Boundary: event.Boundary, Short: event.Short, Subject: event.Subject}
	case EventCommitRefused:
		tab.CommitRefused, tab.Pending = event.Text, nil
	case EventDelivered:
		if verdict := s.verdict(event.ID); verdict != nil {
			if verdict.Verdict != VerdictMisaligned || verdict.Checkout != tab.Checkout {
				return false
			}
			verdict.Delivered, tab.State = true, TabWorking
			break
		}
		question := s.question(event.ID)
		if question == nil || question.Tab != tab.ID || question.Open() {
			return false
		}
		question.Delivered, tab.State = true, TabWorking
	case EventBackground, EventContinued:
		tab.State = TabWorking
	case EventGone:
		tab.State = TabGone
	case EventIdle:
		tab.State = TabIdle
	case EventPermission:
		tab.Asks, tab.State = event.Text, TabPermission
	case EventPermissionRequest:
		tab.Asks = event.Text
		// A dialog opening while the tab waits on another means that one was answered.
		if tab.State == TabPermission {
			tab.State = TabWorking
		}
	case EventPrompt:
		tab.Asks, tab.State = "", TabWorking
		if tab.WentOn.IsZero() && tab.CommittedShort() {
			tab.WentOn = event.At
		}
	case EventQuestion:
		if event.ID == "" || s.question(event.ID) != nil {
			return false
		}
		s.Questions = append(s.Questions, Question{At: event.At, Header: event.Header, ID: event.ID, MultiSelect: event.MultiSelect, Options: event.Options, Recommended: event.Recommended, Tab: tab.ID, Text: event.Text})
	case EventRefused:
		tab.Refused, tab.State = true, TabWorking
	case EventReport:
		tab.Report = &Report{At: event.At, Decisions: event.Decisions, Keeps: event.Keeps, Short: event.Short, Text: event.Text}
		if tab.Reported.IsZero() {
			tab.Reported = event.At
		}
	case EventStop:
		tab.Asks, tab.State, tab.Stopped, tab.Transcript = "", TabStopped, event.At, event.Transcript
	}
	switch event.Kind {
	case EventAligned, EventCommitRefused, EventDelivered, EventQuestion, EventReport:
		tab.LastChange = event.At
	}
	tab.Background, tab.LastEvent = event.Kind == EventBackground, event.At
	return true
}

func (s State) boundary(at int) bool {
	return s.Landed[at].Boundary || at < s.EndTried || !s.Live()
}

func git(ctx context.Context, root string, args ...string) (string, error) {
	var stdout, stderr bytes.Buffer
	command := exec.CommandContext(ctx, "git", append([]string{"-C", root}, args...)...)
	command.Stdout, command.Stderr = &stdout, &stderr
	if err := command.Run(); err != nil {
		return "", fmt.Errorf("git -C %s %s: %w: %s", root, strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.String(), nil
}

func (s State) held(verdict string) bool {
	return verdict != "" && slices.ContainsFunc(s.Tabs, func(tab Tab) bool { return tab.Live() && slices.Contains(tab.Findings, verdict) })
}

func (s *State) question(id string) *Question {
	for at := range s.Questions {
		if s.Questions[at].ID == id {
			return &s.Questions[at]
		}
	}
	return nil
}

func (s State) tied(ref string, other string) bool {
	return other != ref && (s.Ties == nil || slices.Contains(s.Ties[ref], other))
}

// A verdict recorded with no id, as a ledger written by hand holds, takes no delivery.
func (s *State) verdict(id string) *Verdict {
	for at := range s.Verdicts {
		if id != "" && s.Verdicts[at].ID == id {
			return &s.Verdicts[at]
		}
	}
	return nil
}
