package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/nicolaspearson/claude-ephant/internal/atomicfile"
	"github.com/nicolaspearson/claude-ephant/internal/config"
	"github.com/nicolaspearson/claude-ephant/internal/datadir"
	"github.com/nicolaspearson/claude-ephant/internal/dto"
	"github.com/nicolaspearson/claude-ephant/internal/highlight"
	"github.com/nicolaspearson/claude-ephant/internal/index"
	"github.com/nicolaspearson/claude-ephant/internal/notes"
	"github.com/nicolaspearson/claude-ephant/internal/ownermap"
	"github.com/nicolaspearson/claude-ephant/internal/plan"
	"github.com/nicolaspearson/claude-ephant/internal/redact"
	"github.com/nicolaspearson/claude-ephant/internal/transcript"
)

const (
	hintBand = 100000
	noBand   = -1
	// Facts, not orders: context worded as a system command can read as a prompt injection.
	rememberReason      = "This stretch's work has not been proposed as notes; /ele:remember's Propose section covers it: one Write/Skip question per note, at most four per question-tool call, AskUserQuestion's limit, which ele keeps under omp, and as many calls as it takes, then each approved note written with ele remember, the command never printed for the user to run. With nothing worth keeping, one line says so."
	rememberWriteReason = "This stretch's work has not been proposed as notes; /ele:remember's Propose section covers it: auto_note_writes is on, so each note is written with ele remember without asking and reported by id with its words, the command never printed for the user to run. With nothing worth keeping, one line says so."
	reviewReader        = "ele:review-reader"
	stopStateMaxAge     = 7 * 24 * time.Hour
	stretchAskAgain     = time.Hour
	tailWindow          = 1 << 20
)

var (
	checkpointNames = []string{"checkpoint", "ele:checkpoint"}
	// Drafts for the user, not notes: work before one stays pending.
	draftNames    = []string{"ele:pr", "ele:recipe", "ele:write-report"}
	planNames     = []string{"ele:grill", "ele:plan", "ele:plan-audit", "ele:spec", "ele:super-agent", "ele:ticket-audit"}
	proposalNames = []string{"ele:handoff", "ele:remember", "ele:wrap"}
	// A third of the Stop hook's 30s timeout: a scan killed by the timeout saves no offset, so every later stop would start it over.
	scanBudget = 10 * time.Second
	// Tests fix it.
	stopClock = time.Now
	// Not Bash: research and review subagents run it to read.
	subagentWorkTools = []string{"Edit", "NotebookEdit", "Write"}
	// Bash unless it is a read: a command can change files, and /clear mid-task loses more than /compact between tasks.
	workTools = []string{"Bash", "Edit", "NotebookEdit", "Write"}
)

type stopState struct {
	AskedAt           string           `json:"askedAt,omitempty"`
	Band              int              `json:"band"`
	CheckpointStarted string           `json:"checkpointStarted,omitempty"`
	InCheckpoint      bool             `json:"inCheckpoint"`
	InReview          bool             `json:"inReview"`
	MidTask           bool             `json:"midTask"`
	NotesProposed     string           `json:"notesProposed,omitempty"`
	Offset            int64            `json:"offset"`
	Pending           bool             `json:"pending"`
	Planning          bool             `json:"planning"`
	Proposing         bool             `json:"proposing"`
	StretchBlocked    bool             `json:"stretchBlocked"`
	Subagents         map[string]int64 `json:"subagents"`
}

// Not decision "block": that reaches the user labelled a hook error.
type stopFeedback struct {
	AdditionalContext string `json:"additionalContext"`
	HookEventName     string `json:"hookEventName"`
}

type stopOutput struct {
	HookSpecificOutput stopFeedback `json:"hookSpecificOutput,omitzero"`
	SystemMessage      string       `json:"systemMessage,omitempty"`
}

func continueWith(additionalContext string) stopFeedback {
	return stopFeedback{AdditionalContext: additionalContext, HookEventName: "Stop"}
}

// A checkpoint's own gate runs and fixes are not new work; the next prompt ends it. A checkpoint starts a stretch but
// keeps unproposed work, so a stop after it still asks for notes. A proposal's own calls, after a remember block or
// proposal until the next prompt, are not work: counted, a proposal that writes nothing would ask again. A review's calls
// are not work either, from its readers' launch across prompts until its log line: its turns end while readers run and at a Print it.
// A planNames run's questions, from its typed command or Skill call until the next prompt, are not work: counted, every
// round, audit proposal and question a run's coordinator relays would end in a notes ask.
func advance(state stopState, entries []transcript.Entry, events []dto.TranscriptEvent) stopState {
	for _, entry := range entries {
		switch {
		case transcript.Prompted(entry.Kind):
			state.InCheckpoint, state.Planning, state.Proposing = false, false, false
		case entry.Kind != transcript.KindTool:
		case strings.HasPrefix(entry.Text, "Bash: ") && writesNote(entry.Command):
			state.NotesProposed, state.Pending = max(state.NotesProposed, entry.Timestamp), false
			if !state.InCheckpoint && !state.InReview && !state.Proposing {
				other, work := besideNotes(entry.Command)
				state.MidTask, state.Pending = state.MidTask || other || work, work
			}
		case state.InReview && strings.HasPrefix(entry.Text, "Bash: ") && logsCheckpoint(entry.Command):
			state.InReview = false
		case state.InCheckpoint || state.InReview || state.Proposing:
		case state.Planning && strings.HasPrefix(entry.Text, "AskUserQuestion: "):
		case strings.HasPrefix(entry.Text, "AskUserQuestion: "):
			state.Pending = true
		// Mid-task, not work: /clear mid-investigation loses what the reads found.
		case strings.HasPrefix(entry.Text, "Bash: ") && !commandIsWork(entry.Command):
			state.MidTask = true
		case slices.ContainsFunc(workTools, func(name string) bool { return strings.HasPrefix(entry.Text, name+": ") }):
			state.MidTask, state.Pending = true, true
		}
	}
	for _, event := range events {
		switch {
		// Not at the review's command: a run refused at its target never logs, so its stretch would never end.
		case event.Kind == transcript.EventAgent && event.Name == reviewReader:
			state.InReview = true
		case event.Kind != transcript.EventSkill && event.Kind != transcript.EventCommand:
		case slices.Contains(checkpointNames, event.Name):
			state.CheckpointStarted, state.InCheckpoint, state.InReview, state.MidTask, state.StretchBlocked = event.Timestamp, true, false, false, false
		case slices.Contains(proposalNames, event.Name):
			state.NotesProposed, state.Pending, state.Proposing = max(state.NotesProposed, event.Timestamp), false, true
		case slices.Contains(draftNames, event.Name):
			state.Proposing = true
		case slices.Contains(planNames, event.Name):
			state.Planning = true
		}
	}
	return state
}

// Only whole lines are consumed: a live transcript's last line can be half written.
// At least one line whatever the deadline, so each stop advances.
func consumeLines(file *os.File, offset int64, deadline time.Time, consume func(line []byte)) (int64, bool, error) {
	if _, err := file.Seek(offset, io.SeekStart); err != nil {
		return offset, false, fmt.Errorf("read %s: %w", file.Name(), err)
	}
	lines := bufio.NewReaderSize(file, 1<<20)
	for read := false; ; read = true {
		if read && !deadline.IsZero() && time.Now().After(deadline) {
			if _, err := lines.Peek(1); err == nil {
				return offset, true, nil
			}
		}
		line, err := lines.ReadBytes('\n')
		if errors.Is(err, io.EOF) {
			return offset, false, nil
		}
		if err != nil {
			return offset, false, fmt.Errorf("read %s: %w", file.Name(), err)
		}
		offset += int64(len(line))
		consume(line)
	}
}

// Read from the end: the hook runs every turn, on a transcript that can pass 100 MB. A line cut by the window fails
// to parse and is read whole by the next.
func lastContextTokens(path string) (int, error) {
	file, format, err := openTranscript(path)
	if err != nil {
		return 0, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return 0, err
	}
	end := info.Size()
	for window := int64(tailWindow); ; window *= 4 {
		start := max(0, end-window)
		chunk := make([]byte, end-start)
		if _, err = file.ReadAt(chunk, start); err != nil && !errors.Is(err, io.EOF) {
			return 0, fmt.Errorf("read %s: %w", path, err)
		}
		for _, line := range slices.Backward(bytes.Split(chunk, []byte("\n"))) {
			translated := format.Line(line)
			if translated == nil {
				continue
			}
			if tokens, ok := transcript.ContextTokens(translated); ok {
				return tokens, nil
			}
		}
		if start == 0 {
			return 0, nil
		}
	}
}

func lonePlanFocus(ctx context.Context, dataDirectory string, directory string, owner string, project string) string {
	all, _, err := notes.ReadOwner(filepath.Join(dataDirectory, "notes"), owner)
	if err != nil {
		return ""
	}
	active := activePlans(all, project)
	if len(active) != 1 {
		return ""
	}
	root, err := filepath.EvalSymlinks(index.GitRoot(directory))
	if err != nil {
		return ""
	}
	content, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(active[0].Body)))
	if err != nil {
		return ""
	}
	parsed, err := plan.Parse(content)
	if err != nil {
		return ""
	}
	next, ok := loadPlanSet(root, all, project, filepath.Join(dataDirectory, "notes")).resolve(ctx, parsed).Next()
	if !ok {
		return ""
	}
	return redact.Redact(next.Title)
}

func openTranscript(path string) (*os.File, transcript.Format, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, transcript.Format{}, err
	}
	format, err := transcript.DetectAt(file)
	if err != nil {
		file.Close()
		return nil, transcript.Format{}, err
	}
	return file, format, nil
}

// A file that does not parse reads as a fresh session, so a write cut short by the timeout cannot fail every later stop.
func readStopState(path string) (stopState, error) {
	content, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return stopState{Band: noBand}, nil
	}
	if err != nil {
		return stopState{}, err
	}
	var state stopState
	if json.Unmarshal(content, &state) != nil {
		return stopState{Band: noBand}, nil
	}
	return state, nil
}

// Not mid-checkpoint or mid-review: either's turn can end while reviewers run.
func rememberBlock(state stopState, held bool, now time.Time) (bool, stopState) {
	if asked, err := time.Parse(time.RFC3339Nano, state.AskedAt); err == nil && !now.Before(asked.Add(stretchAskAgain)) {
		state.StretchBlocked = false
	}
	if !state.Pending || state.InCheckpoint || state.InReview || state.StretchBlocked || held {
		return false, state
	}
	state.AskedAt, state.Pending, state.Proposing, state.StretchBlocked = transcriptStamp(now), false, true, true
	return true, state
}

// The transcript's own timestamp form, so an ask's time compares with a subagent edit's stamp as a string; "" for the
// zero time.
func transcriptStamp(at time.Time) string {
	if at.IsZero() {
		return ""
	}
	return at.UTC().Format("2006-01-02T15:04:05.000Z")
}

func removeStaleState(dataDirectory string, name string, now time.Time) error {
	directory := filepath.Join(dataDirectory, name)
	entries, err := os.ReadDir(directory)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	listed := map[string]bool{}
	for _, entry := range entries {
		listed[entry.Name()] = true
	}
	for _, entry := range entries {
		info, infoErr := entry.Info()
		if errors.Is(infoErr, fs.ErrNotExist) {
			continue
		}
		if infoErr != nil {
			return infoErr
		}
		// flock never touches a lock's mtime: a lock whose state was listed stays, even where this pass removes the state, and only an orphan is aged by its own.
		if state, isLock := strings.CutSuffix(entry.Name(), ".lock"); isLock && listed[state] {
			continue
		}
		if now.Sub(info.ModTime()) > stopStateMaxAge {
			if err = os.Remove(filepath.Join(directory, entry.Name())); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return err
			}
		}
	}
	return nil
}

// Read after the transcript.
func scanSubagents(directory string, match func(name string) bool, state stopState) (stopState, error) {
	if state.Subagents == nil {
		state.Subagents = map[string]int64{}
	}
	listing, err := os.ReadDir(directory)
	if errors.Is(err, fs.ErrNotExist) {
		return state, nil
	}
	if err != nil {
		return state, err
	}
	for _, listed := range listing {
		name := listed.Name()
		if !match(name) {
			continue
		}
		path := filepath.Join(directory, name)
		info, statErr := os.Stat(path)
		if errors.Is(statErr, fs.ErrNotExist) {
			continue
		}
		if statErr != nil {
			return state, statErr
		}
		offset := state.Subagents[name]
		if info.Size() == offset {
			state.Subagents[name] = info.Size()
			continue
		}
		if info.Size() < offset {
			offset = 0
		}
		file, format, openErr := openTranscript(path)
		if errors.Is(openErr, fs.ErrNotExist) {
			continue
		}
		if openErr != nil {
			return state, openErr
		}
		offset, _, err = consumeLines(file, offset, time.Time{}, func(line []byte) {
			entries, _, parseErr := transcript.Parse(format.Line(line))
			if parseErr != nil {
				return
			}
			for _, entry := range entries {
				if subagentWorks(entry) {
					state = subagentEdit(state, entry.Timestamp)
				}
			}
		})
		file.Close()
		if err != nil {
			return state, err
		}
		state.Subagents[name] = offset
	}
	return state, nil
}

// A transcript shorter than the offset was replaced, so it is read again from the start.
func scanTranscript(path string, state stopState, deadline time.Time) (stopState, transcript.Format, bool, error) {
	file, format, err := openTranscript(path)
	if err != nil {
		return state, format, false, err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return state, format, false, err
	}
	if info.Size() < state.Offset {
		state = stopState{Band: state.Band}
	}
	offset, behind, err := consumeLines(file, state.Offset, deadline, func(line []byte) {
		if entries, events, parseErr := transcript.Parse(format.Line(line)); parseErr == nil {
			state = advance(state, entries, events)
		}
	})
	state.Offset = offset
	return state, format, behind, err
}

// Reset below the threshold: a compacted session that regrows is hinted again.
func sizeHint(tokens int, threshold int, hinted int, midTask bool, focus string) (string, int) {
	if tokens < threshold {
		return "", noBand
	}
	band := (tokens - threshold) / hintBand
	if band <= hinted {
		return "", hinted
	}
	size := fmt.Sprintf("Context %dk.", tokens/1000)
	if !midTask {
		return size + " Wrap up (/ele:wrap), then /clear", band
	}
	if focus == "" {
		return size + " At a pause: /compact", band
	}
	return size + " At a pause: /compact " + focus, band
}

func stopCheck(ctx context.Context, args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("stop-check", stderr)
	replay := flags.Bool("replay", false, "replay the hook as built over each Stop of the archived main transcripts with a line in the window, one JSON line per stop")
	since := flags.String("since", "", "with --replay, the window's start: YYYY-MM-DD, from local midnight, or an RFC 3339 time")
	until := flags.String("until", "", "with --replay, the window's end, exclusive: YYYY-MM-DD, from local midnight, or an RFC 3339 time; default now")
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 || *replay != (*since != "") || (*until != "" && !*replay) {
		return rejectCall(flags, err, stdout, stderr)
	}
	if *replay {
		from, err := replayTime(*since, time.Time{}, time.Local)
		if err != nil {
			fmt.Fprintf(stderr, "ele: --since: %v\n", err)
			return 2
		}
		to, err := replayTime(*until, time.Now(), time.Local)
		if err != nil {
			fmt.Fprintf(stderr, "ele: --until: %v\n", err)
			return 2
		}
		return stopReplay(ctx, from, to, stdout, stderr)
	}
	var hook struct {
		Directory      string `json:"cwd"`
		SessionID      string `json:"session_id"`
		StopHookActive bool   `json:"stop_hook_active"`
		TranscriptPath string `json:"transcript_path"`
	}
	if !readHookInput(stdin, &hook) || hook.SessionID == "" || !notes.ValidSession(hook.SessionID) || hook.TranscriptPath == "" || hook.Directory == "" {
		fmt.Fprintln(stderr, "ele: stop-check reads a Stop hook's JSON on stdin, with session_id, transcript_path and cwd")
		return 1
	}
	recordHookVersion(hook.SessionID)
	dataDirectory, err := datadir.Path()
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	ownerMap, err := ownermap.Load(filepath.Join(dataDirectory, "owner-map.json"))
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	project, owner := index.NewProjects(ownerMap).Resolve(hook.Directory)
	if owner == "" {
		return 0
	}
	tokens, err := lastContextTokens(hook.TranscriptPath)
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	statePath := filepath.Join(dataDirectory, "stop-check", hook.SessionID+".json")
	state, err := readStopState(statePath)
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	state, format, behind, err := scanTranscript(hook.TranscriptPath, state, time.Now().Add(scanBudget))
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	// Edits are placed against the parent's state, partial while behind.
	if !behind {
		directory, match := subagentTranscripts(hook.TranscriptPath, format)
		if state, err = scanSubagents(directory, match, state); err != nil {
			fmt.Fprintf(stderr, "ele: %v\n", err)
			return 1
		}
	}
	now := stopClock()
	// State from before AskedAt: its hour starts at the first stop not behind, after the scans, so no edit they read
	// counts as asked about.
	if state.StretchBlocked && state.AskedAt == "" && !behind {
		state.AskedAt = transcriptStamp(now)
	}
	settings := loadConfig(dataDirectory, stderr)
	var output stopOutput
	if hintAt := compactHintAt(settings, owner); hintAt > 0 {
		output.SystemMessage, state.Band = sizeHint(tokens, hintAt, state.Band, state.MidTask, "")
		if output.SystemMessage != "" && state.MidTask {
			output.SystemMessage, _ = sizeHint(tokens, hintAt, noBand, true, lonePlanFocus(ctx, dataDirectory, hook.Directory, owner, project))
		}
	} else {
		// Band reset while off, so one hinted before does not hold back the hint once on.
		state.Band = noBand
	}
	// Pending cleared while off, so turning it on asks only for work done after. In a run tab the notes go into the
	// tab's report as keep lines, and the coordinator proposes them to the user.
	if !notesAskOn(settings, owner) || os.Getenv(runVariable) != "" {
		state.Pending = false
	}
	var block bool
	// Behind, a proposal not yet read may have cleared the pending work.
	if block, state = rememberBlock(state, hook.StopHookActive || behind, now); block {
		output.HookSpecificOutput = continueWith(rememberReason)
		if value, valueErr := settings.Value("auto_note_writes", config.Scope{Owner: owner}); valueErr == nil && value.Value == true {
			output.HookSpecificOutput = continueWith(rememberWriteReason)
		}
	}
	// On a stop a hook already continued, the line is left out: given at every such stop, it would keep the turn from
	// ever ending.
	if !hook.StopHookActive {
		unarmed, runErr := unarmedWaits(dataDirectory, hook.SessionID)
		if runErr != nil {
			// The line is an extra: a ledger that cannot be read costs the stop neither its state nor its other output.
			fmt.Fprintln(stderr, "ele:", runErr)
		}
		if reason := output.HookSpecificOutput.AdditionalContext; reason != "" && unarmed != "" {
			unarmed = reason + "\n\n" + unarmed
		}
		if unarmed != "" {
			output.HookSpecificOutput = continueWith(unarmed)
		}
	}
	if err = writeStopState(statePath, state); err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	if output == (stopOutput{}) {
		return 0
	}
	output.SystemMessage = highlight.Message(output.SystemMessage, colourOn(settings, owner))
	encoder := json.NewEncoder(stdout)
	encoder.SetEscapeHTML(false)
	if err = encoder.Encode(output); err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	return 0
}

func subagentTranscripts(transcriptPath string, format transcript.Format) (string, func(name string) bool) {
	stem := strings.TrimSuffix(transcriptPath, filepath.Ext(transcriptPath))
	if format.Omp() {
		return stem, func(name string) bool { return strings.HasSuffix(name, ".jsonl") && !strings.HasPrefix(name, ".") }
	}
	return filepath.Join(stem, "subagents"), func(name string) bool { return strings.HasPrefix(name, "agent-") && strings.HasSuffix(name, ".jsonl") }
}

// An edit stamped before the last proposal or notes ask was cleared by it, and one stamped before the last checkpoint's
// start is not mid-task. Else, while a checkpoint runs, one stamped after it started is a reviewer's. An unstamped one is
// work: a doubtful edit costs an ask, not lost work.
func subagentEdit(state stopState, timestamp string) stopState {
	stamped := timestamp != ""
	cleared := stamped && timestamp < state.CheckpointStarted
	switch {
	case stamped && (timestamp < state.NotesProposed || timestamp < state.AskedAt):
		state.MidTask = state.MidTask || !state.InCheckpoint && !cleared
	case !state.InCheckpoint:
		state.MidTask, state.Pending = state.MidTask || !cleared, true
	case !stamped || timestamp <= state.CheckpointStarted:
		state.Pending = true
	}
	return state
}

func subagentWorks(entry transcript.Entry) bool {
	return entry.Kind == transcript.KindTool && slices.ContainsFunc(subagentWorkTools, func(tool string) bool { return strings.HasPrefix(entry.Text, tool+": ") })
}

func writeStopState(path string, state stopState) error {
	content, err := json.Marshal(state)
	if err != nil {
		return err
	}
	return atomicfile.Write(path, content)
}
