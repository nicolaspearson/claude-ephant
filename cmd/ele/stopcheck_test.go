package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nicolaspearson/claude-ephant/internal/datadir"
	"github.com/nicolaspearson/claude-ephant/internal/dto"
	ledger "github.com/nicolaspearson/claude-ephant/internal/run"
	"github.com/nicolaspearson/claude-ephant/internal/transcript"
)

const (
	stopCheckEdit    = `{"type":"tool_use","name":"Edit","input":{"file_path":"main.go"}}`
	stopCheckGate    = `{"type":"tool_use","name":"Bash","input":{"command":"task check"}}`
	stopCheckSession = "0123456789abcdef"
	stopCheckText    = `{"type":"text","text":"Done."}`
)

var _, claudeSubagent = subagentTranscripts("", transcript.Format{})

type stopCheckRun struct {
	gateway        string
	home           string
	lines          strings.Builder
	messages       int
	session        string
	t              *testing.T
	transcriptPath string
}

func newStopCheckRun(t *testing.T) *stopCheckRun {
	home := recallFixture(t)
	gateway := filepath.Join(home, "w", "corp", "gateway")
	t.Chdir(gateway)
	return &stopCheckRun{gateway: gateway, home: home, session: stopCheckSession, t: t, transcriptPath: filepath.Join(t.TempDir(), stopCheckSession+".jsonl")}
}

func (run *stopCheckRun) command(name string) {
	run.write(`{"type":"user","sessionId":"` + run.session + `","message":{"content":"<command-name>/` + name + `</command-name>"}}`)
}

func (run *stopCheckRun) prompt() {
	run.write(`{"type":"user","sessionId":"` + run.session + `","message":{"content":"go on"}}`)
}

func (run *stopCheckRun) respond(tokens int, content string) {
	run.messages++
	run.write(fmt.Sprintf(`{"type":"assistant","sessionId":%q,"message":{"id":"m%d","content":[%s],"usage":{"cache_read_input_tokens":%d,"input_tokens":0,"output_tokens":0}}}`, run.session, run.messages, content, tokens))
}

func (run *stopCheckRun) stop(directory string, stopHookActive bool) (string, stopOutput) {
	var stdout, stderr bytes.Buffer
	input := fmt.Sprintf(`{"cwd":%q,"hook_event_name":"Stop","session_id":%q,"stop_hook_active":%t,"transcript_path":%q}`, directory, run.session, stopHookActive, run.transcriptPath)
	code := stopCheck(context.Background(), nil, strings.NewReader(input), &stdout, &stderr)
	require.Equal(run.t, 0, code, stderr.String())
	require.Empty(run.t, stderr.String())
	var output stopOutput
	if stdout.Len() == 0 {
		return "", output
	}
	decoder := json.NewDecoder(strings.NewReader(stdout.String()))
	decoder.DisallowUnknownFields()
	require.NoError(run.t, decoder.Decode(&output), stdout.String())
	return stdout.String(), output
}

func (run *stopCheckRun) write(line string) {
	fmt.Fprintln(&run.lines, line)
	writeFile(run.t, run.transcriptPath, run.lines.String())
}

// Returns a setter putting the hook's clock that many minutes after start.
func fixStopClock(t *testing.T, start time.Time) func(minutes int) {
	clock := stopClock
	t.Cleanup(func() { stopClock = clock })
	return func(minutes int) {
		stopClock = func() time.Time { return start.Add(time.Duration(minutes) * time.Minute) }
	}
}

func ompStopCheckLines(t *testing.T, run *stopCheckRun, parent string, lines ...string) string {
	t.Helper()
	header := `{"type":"session","version":3,"id":"` + run.session + `","timestamp":"2026-12-08T12:05:16.796Z","cwd":"` + run.gateway + `"`
	if parent != "" {
		header += `,"parentSession":"` + parent + `","forkTrigger":"task"`
	}
	return strings.Join(append([]string{`{"type":"title","v":1,"title":"","pad":"  "}`, header + "}"}, lines...), "\n") + "\n"
}

func subagentDirectory(transcriptPath string) string {
	directory, _ := subagentTranscripts(transcriptPath, transcript.Format{})
	return directory
}

func TestAdvance(t *testing.T) {
	tool := func(texts ...string) []transcript.Entry {
		var entries []transcript.Entry
		for _, text := range texts {
			entry := transcript.Entry{Kind: transcript.KindTool, Text: text}
			if command, ok := strings.CutPrefix(text, "Bash: "); ok {
				entry.Command = command
			}
			entries = append(entries, entry)
		}
		return entries
	}
	run := func(kind string, name string) []dto.TranscriptEvent {
		return []dto.TranscriptEvent{{Kind: kind, Name: name}}
	}
	tests := []struct {
		entries []transcript.Entry
		events  []dto.TranscriptEvent
		from    stopState
		name    string
		want    stopState
	}{
		{entries: tool("Bash: go test ./..."), name: "a Bash call that is not a read is work", want: stopState{MidTask: true, Pending: true}},
		{events: run(transcript.EventSkill, "ele:checkpoint"), from: stopState{InReview: true}, name: "a checkpoint ends a review", want: stopState{InCheckpoint: true}},
		{events: run(transcript.EventSkill, "ele:checkpoint"), from: stopState{MidTask: true, StretchBlocked: true}, name: "a checkpoint skill call starts a stretch", want: stopState{InCheckpoint: true}},
		{entries: tool("Bash: cd /w && ele remember --kind fact \"x\"; rm -rf y"), from: stopState{InCheckpoint: true, Pending: true}, name: "a checkpoint's own note and write are not work", want: stopState{InCheckpoint: true}},
		{entries: tool("Bash: go test ./..."), from: stopState{InCheckpoint: true}, name: "a checkpoint's own runs are not work", want: stopState{InCheckpoint: true}},
		{entries: tool("Bash: sed -i 's/ele remember //' plugin/a.md"), name: "a command naming ele remember is work", want: stopState{MidTask: true, Pending: true}},
		{events: run(transcript.EventSkill, "ele:handoff"), from: stopState{MidTask: true, Pending: true}, name: "a handoff proposes, still mid-task", want: stopState{MidTask: true, Proposing: true}},
		{entries: tool("Edit: .documentation/plans/p.md", "Bash: ele plan start .documentation/plans/p.md"), from: stopState{Planning: true}, name: "a plan run's edits and commands are work", want: stopState{MidTask: true, Pending: true, Planning: true}},
		{entries: tool(`AskUserQuestion: {"questions":[]}`), from: stopState{Planning: true}, name: "a plan run's question is not work", want: stopState{Planning: true}},
		{entries: tool("Bash: ele run start .documentation/specs/s.md", "Bash: ele run spawn gateway/checkout-flow", "Bash: ele run answer q1 yes", "Bash: ele run align", "Bash: ele run confirm q1", "Bash: ele run mode r manual", "Bash: ele run abort", "Bash: ele run action add deploy ship it", "Bash: ele run aligned notes/order-page ruled fine", "Bash: ele run close t1", "Bash: ele run done", "Bash: ele run hold c1 waits", "Bash: ele run note look at t2", "Bash: ele run release c1"), from: stopState{Planning: true}, name: "a coordinator's run bookkeeping is not work", want: stopState{MidTask: true, Planning: true}},
		{entries: tool("Bash: ele run overturn q1 no after all"), from: stopState{Planning: true}, name: "a coordinator's overturn writes a plan's inbox", want: stopState{MidTask: true, Pending: true, Planning: true}},
		{events: run(transcript.EventSkill, "ele:pr"), from: stopState{MidTask: true, Pending: true}, name: "a pr draft keeps earlier work pending", want: stopState{MidTask: true, Pending: true, Proposing: true}},
		{entries: []transcript.Entry{{Kind: transcript.KindPrompt, Text: "next"}}, from: stopState{InReview: true}, name: "a prompt does not end a review", want: stopState{InReview: true}},
		{entries: []transcript.Entry{{Kind: transcript.KindPrompt, Text: "go on"}}, from: stopState{Pending: true, Planning: true}, name: "a prompt ends a plan run", want: stopState{Pending: true}},
		{entries: []transcript.Entry{{Kind: transcript.KindPrompt, Text: "go on"}}, from: stopState{Proposing: true}, name: "a prompt ends a proposal", want: stopState{}},
		{entries: []transcript.Entry{{Kind: transcript.KindPrompt, Text: "go on"}}, from: stopState{InCheckpoint: true, StretchBlocked: true}, name: "a prompt ends the checkpoint, not the stretch", want: stopState{StretchBlocked: true}},
		{entries: []transcript.Entry{{Kind: transcript.KindHeadsUp, Text: "✦ Heads up · x"}}, from: stopState{InCheckpoint: true, Proposing: true}, name: "a sent heads-up ends a checkpoint and a proposal as a prompt does", want: stopState{}},
		{entries: tool("Bash: cd /w && ele remember --kind fact \"x\"; rm -rf y"), from: stopState{Pending: true, Proposing: true}, name: "a proposal's own note and write are not work", want: stopState{Proposing: true}},
		{entries: tool("Bash: git status --porcelain", "Edit: .documentation/plans/p.md"), from: stopState{Proposing: true}, name: "a proposal's own reads and edits are not work", want: stopState{Proposing: true}},
		{entries: tool(`AskUserQuestion: {"questions":[]}`), from: stopState{Proposing: true}, name: "a question asking a remember block's notes is not work", want: stopState{Proposing: true}},
		{entries: tool(`AskUserQuestion: {"questions":[]}`), name: "a question is work for notes, not mid-task", want: stopState{Pending: true}},
		{entries: tool(`AskUserQuestion: {"questions":[]}`), from: stopState{MidTask: true, Pending: true, Proposing: true}, name: "a question keeps work pending", want: stopState{MidTask: true, Pending: true, Proposing: true}},
		{entries: tool(`AskUserQuestion: {"questions":[]}`), from: stopState{InCheckpoint: true}, name: "a question mid-checkpoint is not work", want: stopState{InCheckpoint: true}},
		{entries: tool("Read: main.go"), name: "a read is not work", want: stopState{}},
		{entries: tool("Bash: git log --oneline -3 | head -1"), name: "a read-only command is mid-task, not work for notes", want: stopState{MidTask: true}},
		{events: []dto.TranscriptEvent{{Kind: transcript.EventSkill, Name: "ele:recipe", Timestamp: "2026-10-20T10:00:00.000Z"}}, from: stopState{MidTask: true, NotesProposed: "2026-10-20T09:00:00.000Z", Pending: true}, name: "a recipe keeps earlier work pending", want: stopState{MidTask: true, NotesProposed: "2026-10-20T09:00:00.000Z", Pending: true, Proposing: true}},
		{events: run(transcript.EventSkill, "ele:write-report"), from: stopState{MidTask: true, Pending: true}, name: "a report keeps earlier work pending", want: stopState{MidTask: true, Pending: true, Proposing: true}},
		{entries: tool("Bash: cd /w && ele checkpoint log /w <<'EOF'\n{}\nEOF"), from: stopState{InReview: true}, name: "a review's log line after cd ends it", want: stopState{}},
		{entries: tool("Bash: ele checkpoint log /w <<'EOF'\n{}\nEOF"), from: stopState{InReview: true}, name: "a review's log line ends it", want: stopState{}},
		{entries: tool(`AskUserQuestion: {"questions":[]}`, "Bash: git diff main", "Bash: ele remember --kind fact \"x\""), from: stopState{InReview: true}, name: "a review's own questions, runs and notes are not work", want: stopState{InReview: true}},
		{events: run(transcript.EventAgent, "ele:review-reader"), from: stopState{MidTask: true, Pending: true}, name: "a review's reader launch starts one, keeping pending work", want: stopState{InReview: true, MidTask: true, Pending: true}},
		{entries: tool("Agent: review"), name: "a subagent call is not work", want: stopState{}},
		{events: run(transcript.EventSkill, "ele:ticket-audit"), from: stopState{MidTask: true, Pending: true}, name: "a ticket-audit skill call starts a run as a plan does, its questions not work", want: stopState{MidTask: true, Pending: true, Planning: true}},
		{events: run(transcript.EventCommand, "checkpoint"), from: stopState{MidTask: true, Pending: true, StretchBlocked: true}, name: "a typed checkpoint starts a stretch, keeping pending work", want: stopState{InCheckpoint: true, Pending: true}},
		{events: run(transcript.EventCommand, "ele:plan"), from: stopState{MidTask: true, Pending: true}, name: "a typed plan starts a run, keeping pending work", want: stopState{MidTask: true, Pending: true, Planning: true}},
		{events: run(transcript.EventCommand, "ele:plan-audit"), from: stopState{MidTask: true, Pending: true}, name: "a typed plan-audit starts a run as a plan does, its questions not work", want: stopState{MidTask: true, Pending: true, Planning: true}},
		{events: run(transcript.EventCommand, "ele:pr"), from: stopState{Pending: true}, name: "a typed pr draft keeps earlier work pending", want: stopState{Pending: true, Proposing: true}},
		{events: run(transcript.EventCommand, "ele:remember"), from: stopState{Pending: true}, name: "a typed remember proposes", want: stopState{Proposing: true}},
		{events: run(transcript.EventCommand, "ele:write-report"), from: stopState{Pending: true}, name: "a typed report keeps earlier work pending", want: stopState{Pending: true, Proposing: true}},
		{events: run(transcript.EventCommand, "ele:review"), from: stopState{Pending: true}, name: "a typed review starts nothing before its readers", want: stopState{Pending: true}},
		{events: run(transcript.EventCommand, "ele:spec"), from: stopState{MidTask: true, Pending: true}, name: "a typed spec starts a run as a plan does, its questions not work", want: stopState{MidTask: true, Pending: true, Planning: true}},
		{events: run(transcript.EventCommand, "ele:super-agent"), from: stopState{MidTask: true, Pending: true}, name: "a typed super-agent starts a run as a plan does, its questions not work", want: stopState{MidTask: true, Pending: true, Planning: true}},
		{events: run(transcript.EventSkill, "ele:wrap"), from: stopState{MidTask: true, Pending: true}, name: "a wrap proposes, still mid-task", want: stopState{MidTask: true, Proposing: true}},
		{events: []dto.TranscriptEvent{{Kind: transcript.EventSkill, Name: "ele:remember", Timestamp: "2026-10-20T10:00:00.000Z"}}, from: stopState{NotesProposed: "2026-10-20T09:00:00.000Z", Pending: true}, name: "a proposal keeps its time", want: stopState{NotesProposed: "2026-10-20T10:00:00.000Z", Proposing: true}},
		{entries: tool("Bash: ele checkpoint log /w <<'EOF'\n{}\nEOF", "Edit: main.go"), from: stopState{InReview: true}, name: "an edit after a review's log is work", want: stopState{MidTask: true, Pending: true}},
		{entries: tool("Edit: main.go"), name: "an edit is work", want: stopState{MidTask: true, Pending: true}},
		{entries: tool("Bash: ele checkpoint log /w <<'EOF'\n{}\nEOF"), name: "an ele checkpoint log outside a review is not work", want: stopState{MidTask: true}},
		{entries: tool("Bash: cd /w && ele remember --kind fact \"x\""), from: stopState{Pending: true}, name: "an ele remember after cd && proposes", want: stopState{}},
		{entries: tool("Bash: cd /w; ele remember --kind fact \"x\""), from: stopState{Pending: true}, name: "an ele remember after cd ; proposes", want: stopState{}},
		{entries: tool("Bash: ele remember fact \"x\""), from: stopState{MidTask: true, Pending: true}, name: "an ele remember command proposes", want: stopState{MidTask: true}},
		{entries: tool("Bash: ele remember fact \"x\""), from: stopState{InCheckpoint: true, Pending: true}, name: "an ele remember command proposes mid-checkpoint", want: stopState{InCheckpoint: true}},
		{entries: tool("Bash: cd /w && ele remember --kind fact \"x\" && ele reminder list"), from: stopState{Pending: true}, name: "an ele remember followed by a read proposes and is mid-task", want: stopState{MidTask: true}},
		{entries: tool("Bash: cd /w && ele remember --kind fact \"x\"; rm -rf y"), from: stopState{Pending: true}, name: "an ele remember followed by a write is still work", want: stopState{MidTask: true, Pending: true}},
		{entries: tool("Bash: ele remember --kind fact \"$(cat <<'EOF'\nIt's done.\nEOF\n)\""), from: stopState{Pending: true}, name: "an ele remember with a heredoc body proposes", want: stopState{}},
		{entries: tool("Bash: ele remember --kind fact \"$(git log -1 --format=%s)\""), from: stopState{Pending: true}, name: "an ele remember with a read in its body proposes and is mid-task", want: stopState{MidTask: true}},
		{entries: tool("Bash: ele config get auto_note_writes"), from: stopState{Proposing: true}, name: "an option read is not work", want: stopState{Proposing: true}},
		{entries: tool("Edit: main.go", "Bash: ele remember --help"), name: "a help lookup after an edit still asks", want: stopState{MidTask: true, Pending: true}},
		{events: run(transcript.EventSkill, "ele:recall"), from: stopState{Pending: true}, name: "another skill changes nothing", want: stopState{Pending: true}},
		{entries: tool("Bash: ele handoff close 20261023-ab12cd"), name: "closing a handoff is not work for notes", want: stopState{MidTask: true}},
		{entries: tool("Bash: ele reminder close 20261023-ab12cd"), name: "closing a reminder is not work for notes", want: stopState{MidTask: true}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.want, advance(test.from, test.entries, test.events))
		})
	}
}

func TestLastContextTokensReadsBackPastALongLine(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.jsonl")
	writeFile(t, path, `{"type":"assistant","message":{"id":"m1","content":[],"usage":{"input_tokens":200000}}}`+"\n"+
		`{"type":"assistant","isSidechain":true,"message":{"id":"m2","content":[],"usage":{"input_tokens":5}}}`+"\n"+
		`{"type":"user","message":{"content":"`+strings.Repeat("x", 3*tailWindow)+`"}}`+"\n"+
		`{"type":"assistant","message":{"id":"m3","usage":{"input_tok`)

	tokens, err := lastContextTokens(path)
	require.NoError(t, err)
	require.Equal(t, 200000, tokens, "the last main-thread response, behind a subagent's, a line longer than the window and a half-written line")

	empty := filepath.Join(t.TempDir(), "empty.jsonl")
	writeFile(t, empty, "")
	tokens, err = lastContextTokens(empty)
	require.NoError(t, err)
	require.Zero(t, tokens)
}

func TestRememberBlock(t *testing.T) {
	const (
		hourAgo      = "2026-10-20T10:00:00.000Z"
		now          = "2026-10-20T11:00:00.000Z"
		underHourAgo = "2026-10-20T10:00:00.001Z"
	)
	tests := []struct {
		block          bool
		from           stopState
		name           string
		stopHookActive bool
		want           stopState
	}{
		{from: stopState{}, name: "no work"},
		{from: stopState{AskedAt: hourAgo, StretchBlocked: true}, name: "no work, blocked an hour ago", want: stopState{AskedAt: hourAgo}},
		{from: stopState{StretchBlocked: true}, name: "no work, blocked this stretch", want: stopState{StretchBlocked: true}},
		{block: true, from: stopState{MidTask: true, Pending: true}, name: "work pending", want: stopState{AskedAt: now, MidTask: true, Proposing: true, StretchBlocked: true}},
		{from: stopState{Pending: true}, name: "work pending, Stop hook already continuing", stopHookActive: true, want: stopState{Pending: true}},
		{block: true, from: stopState{AskedAt: hourAgo, Pending: true, StretchBlocked: true}, name: "work pending, blocked an hour ago", want: stopState{AskedAt: now, Proposing: true, StretchBlocked: true}},
		{from: stopState{Pending: true, StretchBlocked: true}, name: "work pending, blocked this stretch", want: stopState{Pending: true, StretchBlocked: true}},
		{from: stopState{AskedAt: underHourAgo, Pending: true, StretchBlocked: true}, name: "work pending, blocked under an hour ago", want: stopState{AskedAt: underHourAgo, Pending: true, StretchBlocked: true}},
		{from: stopState{InCheckpoint: true, Pending: true}, name: "work pending, mid-checkpoint", want: stopState{InCheckpoint: true, Pending: true}},
		{from: stopState{InReview: true, Pending: true}, name: "work pending, mid-review", want: stopState{InReview: true, Pending: true}},
	}
	at, err := time.Parse(time.RFC3339Nano, now)
	require.NoError(t, err)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			block, state := rememberBlock(test.from, test.stopHookActive, at)
			require.Equal(t, test.block, block)
			require.Equal(t, test.want, state)
		})
	}
}

func TestRemoveStaleStateKeepsAWeekAndALockWhileItsStateStays(t *testing.T) {
	dataDirectory := t.TempDir()
	now := time.Date(2026, 10, 19, 12, 0, 0, 0, time.UTC)
	for name, age := range map[string]time.Duration{"fresh.json": 6 * 24 * time.Hour, "fresh.json.lock": 30 * 24 * time.Hour, "stale.json": 8 * 24 * time.Hour, "stale.json.lock": 30 * 24 * time.Hour} {
		path := filepath.Join(dataDirectory, editStateDirectory, name)
		writeFile(t, path, `{}`)
		require.NoError(t, os.Chtimes(path, now.Add(-age), now.Add(-age)))
	}

	require.NoError(t, removeStaleState(dataDirectory, editStateDirectory, now))
	require.FileExists(t, filepath.Join(dataDirectory, editStateDirectory, "fresh.json"))
	require.FileExists(t, filepath.Join(dataDirectory, editStateDirectory, "fresh.json.lock"))
	require.NoFileExists(t, filepath.Join(dataDirectory, editStateDirectory, "stale.json"))
	require.FileExists(t, filepath.Join(dataDirectory, editStateDirectory, "stale.json.lock"), "a hook may hold it as the pass removes its state")
	require.NoError(t, removeStaleState(dataDirectory, editStateDirectory, now))
	require.NoFileExists(t, filepath.Join(dataDirectory, editStateDirectory, "stale.json.lock"), "an orphan goes at the next pass")
	require.NoError(t, removeStaleState(t.TempDir(), "stop-check", now), "no state directory yet")
}

func TestRunStopCheckAsksForNotesAgainAnHourAfterTheAsk(t *testing.T) {
	block := stopOutput{HookSpecificOutput: continueWith(rememberReason)}
	at := fixStopClock(t, time.Date(2026, 10, 20, 10, 0, 0, 0, time.UTC))
	for _, test := range []struct {
		minutes int
		name    string
		want    stopOutput
		work    func(run *stopCheckRun)
	}{
		{minutes: 60, name: "a question since, an hour on", want: block, work: func(run *stopCheckRun) {
			run.respond(1000, `{"type":"tool_use","name":"AskUserQuestion","input":{"questions":[]}}`)
		}},
		{minutes: 60, name: "an edit since, an hour on", want: block, work: func(run *stopCheckRun) { run.respond(1000, stopCheckEdit) }},
		{minutes: 59, name: "an edit since, under an hour on", work: func(run *stopCheckRun) { run.respond(1000, stopCheckEdit) }},
		{minutes: 60, name: "nothing since, an hour on", work: func(run *stopCheckRun) { run.respond(1000, stopCheckText) }},
		{minutes: 60, name: "only a subagent edit stamped before the ask, an hour on", work: func(run *stopCheckRun) {
			writeFile(t, filepath.Join(subagentDirectory(run.transcriptPath), "agent-a1.jsonl"), `{"type":"assistant","isSidechain":true,"timestamp":"2026-10-20T09:59:00.000Z","message":{"id":"s","content":[`+stopCheckEdit+`]}}`+"\n")
			run.respond(1000, stopCheckText)
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			run := newStopCheckRun(t)
			at(0)
			run.respond(1000, stopCheckEdit)
			_, output := run.stop(run.gateway, false)
			require.Equal(t, block, output, "the first ask")

			run.prompt()
			test.work(run)
			at(test.minutes)
			_, output = run.stop(run.gateway, false)
			require.Equal(t, test.want, output)
		})
	}
}

func TestRunStopCheckAsksForNotesOncePerStretch(t *testing.T) {
	run := newStopCheckRun(t)
	block := stopOutput{HookSpecificOutput: continueWith(rememberReason)}

	run.respond(1000, `{"type":"tool_use","name":"Read","input":{"file_path":"main.go"}}`)
	raw, _ := run.stop(run.gateway, false)
	require.Empty(t, raw, "a read is not work")

	run.respond(1000, stopCheckEdit)
	raw, _ = run.stop(run.gateway, true)
	require.Empty(t, raw, "suppressed while a Stop hook is already continuing the turn")
	raw, output := run.stop(run.gateway, false)
	require.Equal(t, block, output, "the suppressed block waits for the next stop")
	require.Equal(t, `{"hookSpecificOutput":{"additionalContext":"This stretch's work has not been proposed as notes; /ele:remember's Propose section covers it: one Write/Skip question per note, at most four per question-tool call, AskUserQuestion's limit, which ele keeps under omp, and as many calls as it takes, then each approved note written with ele remember, the command never printed for the user to run. With nothing worth keeping, one line says so.","hookEventName":"Stop"}}`+"\n", raw)
	raw, _ = run.stop(run.gateway, false)
	require.Empty(t, raw, "no new work since the block")

	run.prompt()
	run.respond(1000, stopCheckGate)
	raw, _ = run.stop(run.gateway, false)
	require.Empty(t, raw, "once per stretch")

	run.respond(1000, `{"type":"tool_use","name":"Skill","input":{"skill":"ele:checkpoint"}}`)
	raw, _ = run.stop(run.gateway, false)
	require.Empty(t, raw, "not while a checkpoint runs")
	run.prompt()
	run.respond(1000, stopCheckText)
	_, output = run.stop(run.gateway, false)
	require.Equal(t, block, output, "a checkpoint starts a stretch and keeps the work before it")

	for _, proposal := range []func(){
		func() { run.command("ele:remember") },
		func() {
			run.respond(1000, `{"type":"tool_use","name":"Bash","input":{"command":"ele remember decision \"Kept\""}}`)
		},
		func() { run.respond(1000, `{"type":"tool_use","name":"Skill","input":{"skill":"ele:handoff"}}`) },
	} {
		run.command("checkpoint")
		run.prompt()
		run.respond(1000, stopCheckEdit)
		proposal()
		raw, _ = run.stop(run.gateway, false)
		require.Empty(t, raw, "a proposal after the work")
	}

	run.prompt()
	run.respond(1000, stopCheckEdit)
	run.write(`{"type":"assistant","sessionId":"` + stopCheckSession + `","message":{"id":"half`)
	_, output = run.stop(run.gateway, false)
	require.Equal(t, block, output, "past a half-written last line")
}

func TestRunStopCheckAsksForNotesOnlyWithNotesAsk(t *testing.T) {
	block := stopOutput{HookSpecificOutput: continueWith(rememberReason)}
	tests := []struct {
		config string
		name   string
		want   stopOutput
	}{
		{config: `{"notes_ask": fals`, name: "broken file reads as on", want: block},
		{name: "default on", want: block},
		{config: `{"notes_ask": false}`, name: "off"},
		{config: `{"owners": {"personal": {"notes_ask": false}}}`, name: "off for another owner", want: block},
		{config: `{"notes_ask": false, "owners": {"corp": {"notes_ask": true}}}`, name: "on for this owner", want: block},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			run := newStopCheckRun(t)
			if test.config != "" {
				writeFile(t, filepath.Join(run.home, "data", "config.json"), test.config)
			}
			run.respond(1000, stopCheckEdit)
			var stdout, stderr bytes.Buffer
			input := fmt.Sprintf(`{"cwd":%q,"session_id":%q,"transcript_path":%q}`, run.gateway, run.session, run.transcriptPath)
			require.Equal(t, 0, stopCheck(context.Background(), nil, strings.NewReader(input), &stdout, &stderr), stderr.String())
			var output stopOutput
			if stdout.Len() > 0 {
				require.NoError(t, json.Unmarshal(stdout.Bytes(), &output), stdout.String())
			}
			require.Equal(t, test.want, output)
		})
	}
}

func TestRunStopCheckAsksNoNotesInARunTab(t *testing.T) {
	run := newStopCheckRun(t)
	t.Setenv("ELE_RUN", "checkout-20261211-1")
	run.respond(1000, stopCheckEdit)
	run.respond(150000, stopCheckText)
	_, output := run.stop(run.gateway, false)
	require.Equal(t, stopOutput{SystemMessage: "Context 150k. At a pause: /compact"}, output, "a tab's notes go into its report; the size hint stays")

	t.Setenv("ELE_RUN", "")
	raw, _ := run.stop(run.gateway, false)
	require.Empty(t, raw, "work done in the tab is not asked about after it")
	run.respond(150000, stopCheckEdit)
	_, output = run.stop(run.gateway, false)
	require.Equal(t, stopOutput{HookSpecificOutput: continueWith(rememberReason)}, output, "outside a run tab it asks as before")
}

func TestRunStopCheckColoursTheHint(t *testing.T) {
	coloured := "\033[1mContext 150k.\033[22m Wrap up (\033[36m/ele:wrap\033[39m), then \033[36m/clear\033[39m"
	plain := "Context 150k. Wrap up (/ele:wrap), then /clear"
	tests := []struct {
		config  string
		name    string
		noColor string
		want    string
	}{
		{config: `{"colour": tru`, name: "broken file reads as on", want: coloured},
		{config: `{"colour": false}`, name: "colour off", want: plain},
		{config: `{"owners": {"personal": {"colour": false}}}`, name: "colour off for another owner", want: coloured},
		{config: `{"colour": false, "owners": {"corp": {"colour": true}}}`, name: "colour on for this owner", want: coloured},
		{name: "default on", want: coloured},
		{name: "NO_COLOR", noColor: "1", want: plain},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			run := newStopCheckRun(t)
			t.Setenv("NO_COLOR", test.noColor)
			if test.config != "" {
				writeFile(t, filepath.Join(run.home, "data", "config.json"), test.config)
			}
			run.respond(150000, stopCheckText)
			var stdout, stderr bytes.Buffer
			input := fmt.Sprintf(`{"cwd":%q,"session_id":%q,"transcript_path":%q}`, run.gateway, run.session, run.transcriptPath)
			require.Equal(t, 0, stopCheck(context.Background(), nil, strings.NewReader(input), &stdout, &stderr), stderr.String())
			var output stopOutput
			require.NoError(t, json.Unmarshal(stdout.Bytes(), &output), stdout.String())
			require.Equal(t, test.want, output.SystemMessage)
		})
	}
}

func TestRunStopCheckCountsAQuestionForNotesOnly(t *testing.T) {
	run := newStopCheckRun(t)
	question := `{"type":"tool_use","name":"AskUserQuestion","input":{"questions":[{"header":"Scope","question":"Which?"}]}}`

	run.respond(150000, question)
	_, output := run.stop(run.gateway, false)
	require.Equal(t, stopOutput{HookSpecificOutput: continueWith(rememberReason), SystemMessage: "Context 150k. Wrap up (/ele:wrap), then /clear"}, output, "a question asks for notes but is not mid-task")

	run.respond(1000, question)
	run.command("checkpoint")
	run.prompt()
	run.respond(1000, stopCheckText)
	raw, _ := run.stop(run.gateway, false)
	require.Empty(t, raw, "skipping every note the block asked for leaves nothing pending")

	run.respond(1000, `{"type":"tool_use","name":"Skill","input":{"skill":"ele:remember"}}`)
	run.respond(1000, question)
	run.respond(1000, stopCheckText)
	raw, _ = run.stop(run.gateway, false)
	require.Empty(t, raw, "skipping every note the remember skill asked for leaves nothing pending")

	run.prompt()
	run.respond(1000, question)
	_, output = run.stop(run.gateway, false)
	require.Equal(t, continueWith(rememberReason), output.HookSpecificOutput, "after the next prompt, a question is work again")
}

func TestRunStopCheckCountsASubagentsEditBeforeTheFirstStop(t *testing.T) {
	run := newStopCheckRun(t)
	writeFile(t, filepath.Join(subagentDirectory(run.transcriptPath), "agent-a1.jsonl"), `{"type":"assistant","isSidechain":true,"message":{"id":"s","content":[`+stopCheckEdit+`]}}`+"\n")
	run.respond(1000, `{"type":"tool_use","name":"Agent","input":{"description":"build it"}}`)
	_, output := run.stop(run.gateway, false)
	require.Equal(t, stopOutput{HookSpecificOutput: continueWith(rememberReason)}, output)
}

func TestRunStopCheckCountsASubagentsEdits(t *testing.T) {
	run := newStopCheckRun(t)
	subagent := filepath.Join(subagentDirectory(run.transcriptPath), "agent-a1.jsonl")
	line := func(content string) string {
		return `{"type":"assistant","isSidechain":true,"sessionId":"` + stopCheckSession + `","message":{"id":"s","content":[` + content + `]}}` + "\n"
	}

	run.respond(1000, stopCheckText)
	raw, _ := run.stop(run.gateway, false)
	require.Empty(t, raw, "no subagents yet")

	run.prompt()
	run.respond(1000, `{"type":"tool_use","name":"Agent","input":{"description":"look around"}}`)
	writeFile(t, subagent, line(stopCheckGate))
	raw, _ = run.stop(run.gateway, false)
	require.Empty(t, raw, "a subagent's Bash is not work")

	writeFile(t, subagent, line(stopCheckGate)+line(stopCheckEdit))
	_, output := run.stop(run.gateway, false)
	require.Equal(t, stopOutput{HookSpecificOutput: continueWith(rememberReason)}, output, "an edit by a subagent first seen after the first stop is work")
}

func TestRunStopCheckDecidesEveryCombination(t *testing.T) {
	const threshold = 150000
	home := recallFixture(t)
	elsewhere := filepath.Join(home, "elsewhere")
	require.NoError(t, os.MkdirAll(elsewhere, 0o700))
	for project, titles := range map[string][]string{"lone": {"Next item"}, "none": nil, "several": {"First", "Second"}} {
		directory := filepath.Join(home, "w", "corp", project)
		require.NoError(t, os.MkdirAll(filepath.Join(directory, ".git"), 0o700))
		t.Chdir(directory)
		for index, title := range titles {
			name := fmt.Sprintf("plan%d.md", index)
			writeFile(t, filepath.Join(directory, name), "---\nkind: plan\n---\n\n## Actions\n\n- [ ] "+title+"\n")
			result, code := runCommand(t, "plan", "start", name)
			require.Equal(t, 0, code, result)
		}
	}
	tasks := []struct {
		advice  string
		midTask bool
		name    string
		project string
	}{
		{advice: "Wrap up (/ele:wrap), then /clear", name: "between tasks with a lone plan", project: "lone"},
		{advice: "At a pause: /compact Next item", midTask: true, name: "mid-task with a lone plan", project: "lone"},
		{advice: "At a pause: /compact", midTask: true, name: "mid-task with no plan", project: "none"},
		{advice: "At a pause: /compact", midTask: true, name: "mid-task with several plans", project: "several"},
	}
	contexts := []struct {
		name   string
		tokens int
	}{{name: "at", tokens: threshold}, {name: "over", tokens: threshold + 110000}, {name: "under", tokens: threshold - 1}}
	cases := 0
	for _, checkpoint := range []string{"none", "skill", "typed"} {
		for _, task := range tasks {
			for _, pending := range []bool{false, true} {
				for _, proposed := range []bool{false, true} {
					for _, size := range contexts {
						for _, hinted := range []bool{false, true} {
							for _, stopHookActive := range []bool{false, true} {
								for _, owned := range []bool{false, true} {
									if (checkpoint == "none" && pending && !task.midTask) || (task.midTask && !pending && !proposed) {
										continue
									}
									cases++
									name := fmt.Sprintf("checkpoint %s, %s, pending %t, proposed %t, %s, hinted %t, stop hook active %t, owned %t", checkpoint, task.name, pending, proposed, size.name, hinted, stopHookActive, owned)
									t.Run(name, func(t *testing.T) {
										run := &stopCheckRun{session: fmt.Sprintf("case%04d", cases), t: t, transcriptPath: filepath.Join(t.TempDir(), "s.jsonl")}
										proposal := `{"type":"tool_use","name":"Skill","input":{"skill":"ele:remember"}}`
										if proposed && pending {
											run.respond(1000, proposal)
											run.prompt()
										}
										if checkpoint != "none" {
											if pending && !task.midTask {
												run.respond(1000, stopCheckEdit)
											}
											if checkpoint == "skill" {
												run.respond(1000, `{"type":"tool_use","name":"Skill","input":{"skill":"checkpoint"}}`)
											} else {
												run.command("checkpoint")
											}
											run.prompt()
										}
										if task.midTask {
											run.respond(1000, stopCheckEdit)
										}
										if proposed && !pending {
											run.respond(1000, proposal)
										}
										run.respond(size.tokens, stopCheckText)
										if hinted {
											band := max(0, (size.tokens-threshold)/hintBand)
											writeFile(t, filepath.Join(home, "data", "stop-check", run.session+".json"), fmt.Sprintf(`{"band":%d}`, band))
										}
										directory := elsewhere
										if owned {
											directory = filepath.Join(home, "w", "corp", task.project)
										}

										var want stopOutput
										if owned && pending && !stopHookActive {
											want.HookSpecificOutput = continueWith(rememberReason)
										}
										if owned && size.tokens >= threshold && !hinted {
											want.SystemMessage = fmt.Sprintf("Context %dk. %s", size.tokens/1000, task.advice)
										}
										_, output := run.stop(directory, stopHookActive)
										require.Equal(t, want, output)
									})
								}
							}
						}
					}
				}
			}
		}
	}
	require.Equal(t, 3*4*2*2*3*2*2*2-(1*1*1*2*3*2*2*2)-(3*3*1*1*3*2*2*2), cases, "every combination but pending between tasks with no checkpoint, and mid-task with nothing pending and nothing proposed")
}

func TestRunStopCheckForgetsWorkDoneWhileNotesAskIsOff(t *testing.T) {
	run := newStopCheckRun(t)
	configPath := filepath.Join(run.home, "data", "config.json")
	writeFile(t, configPath, `{"notes_ask": false}`)
	run.respond(1000, stopCheckEdit)
	raw, _ := run.stop(run.gateway, false)
	require.Empty(t, raw, "off")

	writeFile(t, configPath, `{}`)
	run.prompt()
	run.respond(1000, stopCheckText)
	raw, _ = run.stop(run.gateway, false)
	require.Empty(t, raw, "the edit made while off is not asked about")

	run.prompt()
	run.respond(1000, stopCheckEdit)
	_, output := run.stop(run.gateway, false)
	require.Equal(t, stopOutput{HookSpecificOutput: continueWith(rememberReason)}, output, "an edit made once on is")
}

func TestRunStopCheckHintsAgainAfterCompactHintAtWasOff(t *testing.T) {
	run := newStopCheckRun(t)
	t.Setenv("NO_COLOR", "1")
	configPath := filepath.Join(run.home, "data", "config.json")
	run.respond(260000, stopCheckText)
	_, output := run.stop(run.gateway, false)
	require.Equal(t, "Context 260k. Wrap up (/ele:wrap), then /clear", output.SystemMessage, "band 1 hinted")

	writeFile(t, configPath, `{"compact_hint_at": 0}`)
	run.prompt()
	run.respond(40000, stopCheckText)
	raw, _ := run.stop(run.gateway, false)
	require.Empty(t, raw, "off, compacted")

	writeFile(t, configPath, `{}`)
	run.prompt()
	run.respond(160000, stopCheckText)
	_, output = run.stop(run.gateway, false)
	require.Equal(t, "Context 160k. Wrap up (/ele:wrap), then /clear", output.SystemMessage, "band 0 hinted again once on")
}

func TestRunStopCheckHintsFromCompactHintAt(t *testing.T) {
	tests := []struct {
		config string
		name   string
		tokens int
		want   string
	}{
		{config: `{"compact_hint_at": 0}`, name: "0 turns it off", tokens: 900000},
		{config: `{"compact_hint_at": 1`, name: "broken file reads as the default", tokens: 150000, want: "Context 150k. Wrap up (/ele:wrap), then /clear"},
		{name: "default, at", tokens: 150000, want: "Context 150k. Wrap up (/ele:wrap), then /clear"},
		{name: "default, below", tokens: 149999},
		{config: `{"owners": {"personal": {"compact_hint_at": 400000}}}`, name: "raised for another owner", tokens: 150000, want: "Context 150k. Wrap up (/ele:wrap), then /clear"},
		{config: `{"owners": {"corp": {"compact_hint_at": 400000}}}`, name: "raised for this owner", tokens: 150000},
		{config: `{"compact_hint_at": 400000}`, name: "raised, at", tokens: 400000, want: "Context 400k. Wrap up (/ele:wrap), then /clear"},
		{config: `{"compact_hint_at": 400000}`, name: "raised, below", tokens: 399999},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			run := newStopCheckRun(t)
			t.Setenv("NO_COLOR", "1")
			if test.config != "" {
				writeFile(t, filepath.Join(run.home, "data", "config.json"), test.config)
			}
			run.respond(test.tokens, stopCheckText)
			var stdout, stderr bytes.Buffer
			input := fmt.Sprintf(`{"cwd":%q,"session_id":%q,"transcript_path":%q}`, run.gateway, run.session, run.transcriptPath)
			require.Equal(t, 0, stopCheck(context.Background(), nil, strings.NewReader(input), &stdout, &stderr), stderr.String())
			var output stopOutput
			if stdout.Len() > 0 {
				require.NoError(t, json.Unmarshal(stdout.Bytes(), &output), stdout.String())
			}
			require.Equal(t, test.want, output.SystemMessage)
		})
	}
}

func TestRunStopCheckHintsOncePerBandAndNamesTheLonePlan(t *testing.T) {
	run := newStopCheckRun(t)
	stop := func() (string, stopOutput) {
		return run.stop(run.gateway, false)
	}

	run.respond(149999, stopCheckText)
	raw, _ := stop()
	require.Empty(t, raw, "under the threshold")

	run.respond(150000, `{"type":"tool_use","name":"Read","input":{"file_path":"main.go"}}`)
	_, output := stop()
	require.Equal(t, stopOutput{SystemMessage: "Context 150k. Wrap up (/ele:wrap), then /clear"}, output, "a read is not work")
	run.respond(249999, stopCheckText)
	raw, _ = stop()
	require.Empty(t, raw, "the band is hinted once")

	run.respond(250000, stopCheckEdit)
	_, output = stop()
	require.Equal(t, "Context 250k. At a pause: /compact", output.SystemMessage, "mid-task with no active plan")
	require.Equal(t, continueWith(rememberReason), output.HookSpecificOutput, "the hint and the remember block go out together")

	writeFile(t, filepath.Join(run.gateway, "build.md"), "---\nkind: plan\n---\n\n## Actions\n\n- [x] Parser\n- [ ] Size hint token=abc123secret\n")
	result, code := runCommand(t, "plan", "start", "build.md")
	require.Equal(t, 0, code, result)
	run.respond(350000, stopCheckText)
	raw, output = stop()
	require.Equal(t, stopOutput{SystemMessage: "Context 350k. At a pause: /compact Size hint token=[redacted:assignment]"}, output, "the lone plan's next item is the focus")
	require.Equal(t, `{"systemMessage":"Context 350k. At a pause: /compact Size hint token=[redacted:assignment]"}`+"\n", raw)

	writeFile(t, filepath.Join(run.gateway, "other.md"), "---\nkind: plan\n---\n\n## Actions\n\n- [ ] Other\n")
	result, code = runCommand(t, "plan", "start", "other.md")
	require.Equal(t, 0, code, result)
	run.respond(450000, stopCheckText)
	_, output = stop()
	require.Equal(t, stopOutput{SystemMessage: "Context 450k. At a pause: /compact"}, output, "no focus with several plans")

	run.command("checkpoint")
	run.respond(550000, stopCheckGate)
	_, output = stop()
	require.Equal(t, stopOutput{SystemMessage: "Context 550k. Wrap up (/ele:wrap), then /clear"}, output, "a typed checkpoint ends the task, its own gate run included")

	run.prompt()
	run.respond(650000, stopCheckEdit)
	run.respond(650000, `{"type":"tool_use","name":"Skill","input":{"skill":"ele:checkpoint"}}`)
	run.respond(650000, stopCheckGate)
	run.respond(650000, stopCheckEdit)
	_, output = stop()
	require.Equal(t, stopOutput{SystemMessage: "Context 650k. Wrap up (/ele:wrap), then /clear"}, output, "a checkpoint skill call ends the task, its gate run and fixes included")

	run.prompt()
	run.respond(40000, stopCheckGate)
	_, output = stop()
	require.Equal(t, stopOutput{HookSpecificOutput: continueWith(rememberReason)}, output, "compacted under the threshold, no hint")
	statePath := filepath.Join(run.home, "data", "stop-check", stopCheckSession+".json")
	state, err := readStopState(statePath)
	require.NoError(t, err)
	require.Equal(t, noBand, state.Band, "the band resets")
	writeFile(t, statePath, `{"band":`)
	run.respond(160000, stopCheckText)
	_, output = stop()
	require.Equal(t, "Context 160k. At a pause: /compact", output.SystemMessage, "regrown past the threshold, hinted again past a cut-short state file; a Bash call after a prompt is work")

	elsewhere := filepath.Join(run.home, "elsewhere")
	require.NoError(t, os.MkdirAll(elsewhere, 0o700))
	run.respond(900000, stopCheckText)
	raw, _ = run.stop(elsewhere, false)
	require.Empty(t, raw, "no owner covers the directory")
}

func TestRunStopCheckKeepsASubagentsEditBeforeACheckpoint(t *testing.T) {
	run := newStopCheckRun(t)
	run.respond(1000, stopCheckText)
	raw, _ := run.stop(run.gateway, false)
	require.Empty(t, raw, "no subagents yet")

	run.prompt()
	run.respond(1000, `{"type":"tool_use","name":"Agent","input":{"description":"build it"}}`)
	writeFile(t, filepath.Join(subagentDirectory(run.transcriptPath), "agent-a1.jsonl"), `{"type":"assistant","isSidechain":true,"timestamp":"2026-10-20T10:00:00.000Z","message":{"id":"s","content":[`+stopCheckEdit+`]}}`+"\n")
	run.write(`{"type":"assistant","sessionId":"` + stopCheckSession + `","timestamp":"2026-10-20T10:00:05.000Z","message":{"id":"c1","content":[{"type":"tool_use","name":"Skill","input":{"skill":"ele:checkpoint"}}]}}`)
	raw, _ = run.stop(run.gateway, false)
	require.Empty(t, raw, "not while the checkpoint runs")

	run.prompt()
	run.respond(1000, stopCheckText)
	_, output := run.stop(run.gateway, false)
	require.Equal(t, stopOutput{HookSpecificOutput: continueWith(rememberReason)}, output, "a delegated edit made before the checkpoint, read only once it began, is kept")
}

func TestRunStopCheckLeavesAModelInvokedGrillRunsRoundsOutOfNotes(t *testing.T) {
	run := newStopCheckRun(t)
	question := `{"type":"tool_use","name":"AskUserQuestion","input":{"questions":[{"header":"Store","question":"Q1: Which store?"}]}}`

	run.respond(1000, `{"type":"tool_use","name":"Skill","input":{"skill":"ele:grill"}}`)
	run.respond(1000, question)
	run.respond(1000, stopCheckText)
	raw, _ := run.stop(run.gateway, false)
	require.Empty(t, raw, "a grill round asks for no notes")

	run.write(`{"type":"user","sessionId":"` + run.session + `","origin":{"kind":"task-notification"},"promptSource":"system","message":{"content":"<task-notification>explorer done</task-notification>"}}`)
	run.respond(1000, question)
	run.respond(1000, stopCheckText)
	raw, _ = run.stop(run.gateway, false)
	require.Empty(t, raw, "a round asked after an explorer's wake, with no prompt between, asks for no notes")

	run.prompt()
	run.respond(1000, question)
	_, output := run.stop(run.gateway, false)
	require.Equal(t, continueWith(rememberReason), output.HookSpecificOutput, "after the next prompt, a question is work again")
}

func TestRunStopCheckLeavesAPlanRunsQuestionsOutOfNotes(t *testing.T) {
	run := newStopCheckRun(t)
	question := `{"type":"tool_use","name":"AskUserQuestion","input":{"questions":[{"header":"Plan","question":"Which plan?"}]}}`

	run.command("ele:plan")
	run.respond(1000, question)
	run.respond(1000, question)
	run.respond(1000, stopCheckText)
	raw, _ := run.stop(run.gateway, false)
	require.Empty(t, raw, "a plan run's questions ask for no notes")

	run.prompt()
	run.respond(1000, question)
	_, output := run.stop(run.gateway, false)
	require.Equal(t, continueWith(rememberReason), output.HookSpecificOutput, "after the next prompt, a question is work again")
}

func TestRunStopCheckLeavesASuperAgentRunsRelayedQuestionsOutOfNotes(t *testing.T) {
	run := newStopCheckRun(t)
	question := `{"type":"tool_use","name":"AskUserQuestion","input":{"questions":[{"header":"Drink","question":"[q1 gateway/checkout-flow add-endpoint] Tea?"}]}}`

	run.command("ele:super-agent")
	run.respond(1000, stopCheckText)
	raw, _ := run.stop(run.gateway, false)
	require.Empty(t, raw)

	run.write(`{"type":"user","sessionId":"` + run.session + `","origin":{"kind":"task-notification"},"promptSource":"system","message":{"content":"<task-notification>ele run wait exited</task-notification>"}}`)
	run.respond(1000, question)
	run.respond(1000, stopCheckText)
	raw, _ = run.stop(run.gateway, false)
	require.Empty(t, raw, "a question relayed in a turn ele run wait's exit started asks for no notes: a wake is no prompt, so the run goes on")

	run.prompt()
	run.respond(1000, question)
	_, output := run.stop(run.gateway, false)
	require.Equal(t, continueWith(rememberReason), output.HookSpecificOutput, "after the next prompt, a question is work again")
}

func TestRunStopCheckLeavesAnAuditRunsQuestionsOutOfNotes(t *testing.T) {
	tests := []struct {
		name  string
		start func(run *stopCheckRun)
	}{
		{name: "a model-invoked ticket-audit", start: func(run *stopCheckRun) {
			run.respond(1000, `{"type":"tool_use","name":"Skill","input":{"skill":"ele:ticket-audit"}}`)
		}},
		{name: "a typed plan-audit", start: func(run *stopCheckRun) { run.command("ele:plan-audit") }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			run := newStopCheckRun(t)
			question := `{"type":"tool_use","name":"AskUserQuestion","input":{"questions":[{"header":"scope","question":"Approve the scope?"}]}}`

			test.start(run)
			run.respond(1000, question)
			run.respond(1000, stopCheckText)
			raw, _ := run.stop(run.gateway, false)
			require.Empty(t, raw, "an audit's questions ask for no notes")

			run.prompt()
			run.respond(1000, question)
			_, output := run.stop(run.gateway, false)
			require.Equal(t, continueWith(rememberReason), output.HookSpecificOutput, "after the next prompt, a question is work again")
		})
	}
}

func TestRunStopCheckLetsACheckpointClearASubagentsEarlierEdit(t *testing.T) {
	stamped := func(id string, timestamp string, content string) string {
		return `{"type":"assistant","sessionId":"` + stopCheckSession + `","timestamp":"` + timestamp + `","message":{"id":"` + id + `","content":[` + content + `]}}`
	}
	asked := stopOutput{HookSpecificOutput: continueWith(rememberReason), SystemMessage: "Context 150k. Wrap up (/ele:wrap), then /clear"}
	compact := stopOutput{HookSpecificOutput: continueWith(rememberReason), SystemMessage: "Context 150k. At a pause: /compact"}
	for _, test := range []struct {
		edit     string
		name     string
		proposal bool
		want     stopOutput
	}{
		{edit: `"timestamp":"2026-10-20T10:00:05.000Z",`, name: "stamped at its start", want: compact},
		{edit: `"timestamp":"2026-10-20T10:00:00.000Z",`, name: "stamped before it", want: asked},
		{edit: `"timestamp":"2026-10-20T10:00:00.000Z",`, name: "stamped before it and a proposal", proposal: true, want: stopOutput{SystemMessage: asked.SystemMessage}},
		{name: "unstamped", want: compact},
	} {
		writeCheckpoint := func(run *stopCheckRun) int {
			run.respond(1000, `{"type":"tool_use","name":"Agent","input":{"description":"build it"}}`)
			run.write(stamped("c1", "2026-10-20T10:00:05.000Z", `{"type":"tool_use","name":"Skill","input":{"skill":"ele:checkpoint"}}`))
			if test.proposal {
				run.write(stamped("n1", "2026-10-20T10:00:10.000Z", `{"type":"tool_use","name":"Bash","input":{"command":"ele remember --kind fact \"Kept\""}}`))
				return 3
			}
			return 2
		}
		subagent := func(run *stopCheckRun) {
			writeFile(t, filepath.Join(subagentDirectory(run.transcriptPath), "agent-a1.jsonl"), `{"type":"assistant","isSidechain":true,`+test.edit+`"message":{"id":"s1","content":[`+stopCheckEdit+`]}}`+"\n")
		}
		t.Run(test.name+", read after the next prompt", func(t *testing.T) {
			run := newStopCheckRun(t)
			run.respond(1000, stopCheckText)
			raw, _ := run.stop(run.gateway, false)
			require.Empty(t, raw, "no subagents yet")

			writeCheckpoint(run)
			run.prompt()
			subagent(run)
			run.respond(150000, stopCheckText)
			_, output := run.stop(run.gateway, false)
			require.Equal(t, test.want, output)
		})
		t.Run(test.name+", read by a behind stop catching up past the next prompt", func(t *testing.T) {
			run := newStopCheckRun(t)
			budget := scanBudget
			scanBudget = 0
			t.Cleanup(func() { scanBudget = budget })
			subagent(run)
			behind := writeCheckpoint(run)
			run.prompt()
			for range behind {
				raw, _ := run.stop(run.gateway, false)
				require.Empty(t, raw, "no output while the scan is behind")
			}

			scanBudget = budget
			run.respond(150000, stopCheckText)
			_, output := run.stop(run.gateway, false)
			require.Equal(t, test.want, output)
		})
	}
}

func TestRunStopCheckLetsAProposalClearASubagentsEarlierEdit(t *testing.T) {
	stamped := func(id string, timestamp string, content string) string {
		return `{"type":"assistant","sessionId":"` + stopCheckSession + `","timestamp":"` + timestamp + `","message":{"id":"` + id + `","content":[` + content + `]}}`
	}
	note := `{"type":"tool_use","name":"Bash","input":{"command":"ele remember --kind fact \"Kept\""}}`
	for _, test := range []struct {
		checkpoint bool
		name       string
	}{
		{checkpoint: true, name: "with a checkpoint between"},
		{name: "without a checkpoint"},
	} {
		t.Run(test.name, func(t *testing.T) {
			run := newStopCheckRun(t)
			subagent := filepath.Join(subagentDirectory(run.transcriptPath), "agent-a1.jsonl")
			run.respond(1000, stopCheckText)
			raw, _ := run.stop(run.gateway, false)
			require.Empty(t, raw, "no subagents yet")

			run.prompt()
			run.respond(1000, `{"type":"tool_use","name":"Agent","input":{"description":"build it"}}`)
			writeFile(t, subagent, `{"type":"assistant","isSidechain":true,"timestamp":"2026-10-20T10:00:00.000Z","message":{"id":"s1","content":[`+stopCheckEdit+`]}}`+"\n")
			if test.checkpoint {
				run.write(stamped("c1", "2026-10-20T10:00:05.000Z", `{"type":"tool_use","name":"Skill","input":{"skill":"ele:checkpoint"}}`))
			}
			run.write(stamped("n1", "2026-10-20T10:00:10.000Z", note))
			raw, _ = run.stop(run.gateway, false)
			require.Empty(t, raw, "the proposal clears the subagent's earlier edit")

			run.prompt()
			run.respond(1000, stopCheckText)
			raw, _ = run.stop(run.gateway, false)
			require.Empty(t, raw, "no ask without new work")

			writeFile(t, subagent, `{"type":"assistant","isSidechain":true,"timestamp":"2026-10-20T10:00:00.000Z","message":{"id":"s1","content":[`+stopCheckEdit+`]}}`+"\n"+`{"type":"assistant","isSidechain":true,"timestamp":"2026-10-20T10:01:00.000Z","message":{"id":"s2","content":[`+stopCheckEdit+`]}}`+"\n")
			_, output := run.stop(run.gateway, false)
			require.Equal(t, stopOutput{HookSpecificOutput: continueWith(rememberReason)}, output, "a subagent edit after the proposal is work")
		})
	}
}

func TestRunStopCheckNamesAnUnarmedWait(t *testing.T) {
	const second = "checkout-20261211-2"
	line := func(id string, tabs string) string {
		return "Run " + id + " has " + tabs + " and no ele run wait armed: ele run wait --run " + id + ", run in the background, wakes this session when a tab records something."
	}
	spawn := func(tab string) ledger.Event {
		return ledger.Event{Kind: ledger.EventSpawn, Tab: tab, Writes: true}
	}
	seed := func(t *testing.T, run *stopCheckRun, id string, coordinator string, events ...ledger.Event) string {
		t.Helper()
		return seedRun(t, id, append([]ledger.Event{
			{Kind: ledger.EventStart, Ref: runRef, Root: run.gateway, Spec: specPath},
			{Kind: ledger.EventCoordinator, Session: coordinator},
		}, events...)...)
	}
	tests := []struct {
		coordinator    string
		events         []ledger.Event
		held           bool
		name           string
		stopHookActive bool
		twice          bool
		want           string
		work           bool
	}{
		{coordinator: stopCheckSession, events: []ledger.Event{spawn("t1")}, name: "a live tab and no wait armed", want: line(runTestID, "1 live tab")},
		{coordinator: stopCheckSession, events: []ledger.Event{spawn("t1")}, name: "a live tab and no wait armed after work with no notes proposed", want: rememberReason + "\n\n" + line(runTestID, "1 live tab"), work: true},
		{coordinator: stopCheckSession, events: []ledger.Event{spawn("t1")}, held: true, name: "a live tab and the wait lock held"},
		{coordinator: stopCheckSession, events: []ledger.Event{spawn("t1"), {Kind: ledger.EventAbort}}, name: "a run that has ended"},
		{coordinator: "fedcba9876543210", events: []ledger.Event{spawn("t1")}, name: "a session the run does not list"},
		{coordinator: stopCheckSession, events: []ledger.Event{spawn("t1")}, name: "a stop a hook already continues", stopHookActive: true},
		{coordinator: stopCheckSession, events: []ledger.Event{spawn("t1"), {Kind: ledger.EventClosed, Tab: "t1"}}, name: "no live tab"},
		{coordinator: stopCheckSession, events: []ledger.Event{spawn("t1")}, name: "two live runs listing the session", twice: true, want: line(runTestID, "1 live tab") + "\n" + line(second, "1 live tab")},
		{coordinator: stopCheckSession, events: []ledger.Event{spawn("t1"), spawn("t2"), spawn("t3"), {Kind: ledger.EventGone, Reason: "other", Tab: "t3"}}, name: "two live tabs and one gone", want: line(runTestID, "2 live tabs")},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			run := newStopCheckRun(t)
			directory := seed(t, run, runTestID, test.coordinator, test.events...)
			if test.twice {
				seed(t, run, second, test.coordinator, test.events...)
			}
			if test.held {
				unlock, held, err := ledger.TryWait(directory)
				require.NoError(t, err)
				require.True(t, held)
				defer unlock()
			}
			run.respond(1000, stopCheckText)
			if test.work {
				run.respond(1000, stopCheckEdit)
			}

			raw, output := run.stop(run.gateway, test.stopHookActive)

			if test.want == "" {
				require.Empty(t, raw)
			} else {
				require.Equal(t, stopOutput{HookSpecificOutput: continueWith(test.want)}, output)
			}
			if !test.held {
				unlock, free, err := ledger.TryWait(directory)
				require.NoError(t, err)
				require.True(t, free, "the hook lets go of the lock it tried, so an ele run wait started next is not refused")
				unlock()
			}
		})
	}

	t.Run("a ledger that cannot be read", func(t *testing.T) {
		run := newStopCheckRun(t)
		seed(t, run, runTestID, stopCheckSession, spawn("t1"))
		require.NoError(t, os.MkdirAll(filepath.Join(ledger.Directory(os.Getenv("ELE_HOME"), "broken-20261211-1"), "events.jsonl"), 0o700))
		run.respond(1000, stopCheckEdit)
		run.respond(150000, stopCheckText)
		input := fmt.Sprintf(`{"cwd":%q,"hook_event_name":"Stop","session_id":%q,"stop_hook_active":false,"transcript_path":%q}`, run.gateway, run.session, run.transcriptPath)
		var stdout, stderr bytes.Buffer

		code := stopCheck(context.Background(), nil, strings.NewReader(input), &stdout, &stderr)

		require.Equal(t, 0, code, stderr.String())
		require.Regexp(t, `^ele: read \S+events\.jsonl: is a directory\n$`, stderr.String())
		var output stopOutput
		require.NoError(t, json.Unmarshal(stdout.Bytes(), &output), stdout.String())
		require.Equal(t, stopOutput{HookSpecificOutput: continueWith(rememberReason), SystemMessage: "Context 150k. At a pause: /compact"}, output, "the run line alone is left out")
		require.FileExists(t, filepath.Join(os.Getenv("ELE_HOME"), "stop-check", run.session+".json"))
	})
}

func TestRunStopCheckOnARecordedTranscript(t *testing.T) {
	home := recallFixture(t)
	writeFile(t, filepath.Join(home, "data", "config.json"), `{"compact_hint_at": 60000}`)
	gateway := filepath.Join(home, "w", "corp", "gateway")
	recorded, err := os.ReadFile(filepath.Join("testdata", "stop-check.jsonl"))
	require.NoError(t, err)
	lines := strings.SplitAfter(string(recorded), "\n")
	transcriptPath := filepath.Join(t.TempDir(), "s.jsonl")
	stop := func(count int, stopHookActive bool) string {
		writeFile(t, transcriptPath, strings.Join(lines[:count], ""))
		stdin := filepath.Join(t.TempDir(), "stdin.json")
		writeFile(t, stdin, fmt.Sprintf(`{"cwd":%q,"hook_event_name":"Stop","session_id":"2be5afc9-9f1e-463a-bc5c-b67c4a969394","stop_hook_active":%t,"transcript_path":%q}`, gateway, stopHookActive, transcriptPath))
		file, err := os.Open(stdin)
		require.NoError(t, err)
		defer file.Close()
		saved := os.Stdin
		os.Stdin = file
		defer func() { os.Stdin = saved }()
		var stdout, stderr bytes.Buffer
		require.Equal(t, 0, run(context.Background(), []string{"stop-check"}, &stdout, &stderr), stderr.String())
		require.Empty(t, stderr.String())
		return stdout.String()
	}

	require.Equal(t, `{"hookSpecificOutput":{"additionalContext":"`+rememberReason+`","hookEventName":"Stop"},"systemMessage":"Context 63k. At a pause: /compact"}`+"\n", stop(88, false), "the first turn ran Bash and proposed nothing")
	require.Empty(t, stop(len(lines), true), "the stop the block continued, in the same band")
}

func TestRunStopCheckReadsAnOmpSubagentsEdits(t *testing.T) {
	run := newStopCheckRun(t)
	writeFile(t, run.transcriptPath, ompStopCheckLines(t, run, "",
		`{"type":"message","id":"a1","parentId":null,"timestamp":"2026-12-08T12:06:00.000Z","message":{"role":"user","content":[{"type":"text","text":"Build it"}],"attribution":"user"}}`,
		`{"type":"message","id":"a2","parentId":"a1","timestamp":"2026-12-08T12:06:02.000Z","message":{"role":"assistant","content":[{"type":"text","text":"Done."}]}}`,
	))
	raw, _ := run.stop(run.gateway, false)
	require.Empty(t, raw, "a prompt and a reply are not work")

	subagent := filepath.Join(strings.TrimSuffix(run.transcriptPath, ".jsonl"), "Worker.jsonl")
	writeFile(t, subagent, ompStopCheckLines(t, run, run.transcriptPath,
		`{"type":"message","id":"b1","parentId":null,"timestamp":"2026-12-08T12:06:01.000Z","message":{"role":"assistant","content":[{"type":"toolCall","id":"t1","name":"write","arguments":{"path":"a.go","content":"x"}}]}}`,
	))
	writeFile(t, filepath.Join(filepath.Dir(subagent), "Worker.md"), "the subagent's output, not a transcript")
	_, output := run.stop(run.gateway, false)
	require.Equal(t, continueWith(rememberReason), output.HookSpecificOutput)
}

func TestRunStopCheckReadsAnOmpTranscript(t *testing.T) {
	run := newStopCheckRun(t)
	writeFile(t, run.transcriptPath, ompStopCheckLines(t, run, "",
		`{"type":"message","id":"a1","parentId":null,"timestamp":"2026-12-08T12:06:00.000Z","message":{"role":"user","content":[{"type":"text","text":"Fix it"}],"attribution":"user"}}`,
		`{"type":"custom","customType":"tool_execution_start","id":"a2","parentId":"a1","timestamp":"2026-12-08T12:06:01.000Z"}`,
		`{"type":"message","id":"a3","parentId":"a2","timestamp":"2026-12-08T12:06:02.000Z","message":{"role":"assistant","content":[{"type":"toolCall","id":"t1","name":"edit","arguments":{"input":"[a.go#1A2B]\nPUT 1.=1:\n+x"}}],"usage":{"input":1,"output":1,"cacheRead":1000,"cacheWrite":0}}}`,
	))
	_, output := run.stop(run.gateway, false)
	require.Equal(t, continueWith(rememberReason), output.HookSpecificOutput)
}

func TestRunStopCheckReasonFollowsAutoNoteWrites(t *testing.T) {
	tests := []struct {
		config string
		name   string
		want   string
	}{
		{config: `{"auto_note_writes": tru`, name: "broken file reads as off", want: rememberReason},
		{name: "default off", want: rememberReason},
		{config: `{"auto_note_writes": true, "owners": {"corp": {"auto_note_writes": false}}}`, name: "off for this owner", want: rememberReason},
		{config: `{"auto_note_writes": true}`, name: "on", want: rememberWriteReason},
		{config: `{"owners": {"personal": {"auto_note_writes": true}}}`, name: "on for another owner", want: rememberReason},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			run := newStopCheckRun(t)
			if test.config != "" {
				writeFile(t, filepath.Join(run.home, "data", "config.json"), test.config)
			}
			run.respond(1000, stopCheckEdit)
			var stdout, stderr bytes.Buffer
			input := fmt.Sprintf(`{"cwd":%q,"session_id":%q,"transcript_path":%q}`, run.gateway, run.session, run.transcriptPath)
			require.Equal(t, 0, stopCheck(context.Background(), nil, strings.NewReader(input), &stdout, &stderr), stderr.String())
			var output stopOutput
			require.NoError(t, json.Unmarshal(stdout.Bytes(), &output), stdout.String())
			require.Equal(t, stopOutput{HookSpecificOutput: continueWith(test.want)}, output)
		})
	}
}

func TestRunStopCheckRecordsTheRunningVersion(t *testing.T) {
	run := newStopCheckRun(t)
	run.prompt()

	run.stop(run.gateway, false)

	recorded, err := os.ReadFile(filepath.Join(run.home, "data", "hook-versions", run.session))
	require.NoError(t, err)
	require.Regexp(t, `^\S+\tdevel\n$`, string(recorded))
}

func TestRunStopCheckRefusesBadInput(t *testing.T) {
	recallFixture(t)
	for _, input := range []string{"", "not json", `{"cwd":"/w","session_id":"../escape","transcript_path":"/t.jsonl"}`, `{"cwd":"/w","session_id":"","transcript_path":"/t.jsonl"}`, `{"cwd":"/w","session_id":"0123456789abcdef"}`} {
		var stdout, stderr bytes.Buffer
		code := stopCheck(context.Background(), nil, strings.NewReader(input), &stdout, &stderr)
		require.Equal(t, 1, code, input)
		require.Empty(t, stdout.String())
		require.Equal(t, "ele: stop-check reads a Stop hook's JSON on stdin, with session_id, transcript_path and cwd\n", stderr.String())
	}
}

func TestRunStopCheckResumesAScanCutByItsBudget(t *testing.T) {
	run := newStopCheckRun(t)
	budget := scanBudget
	scanBudget = 0
	t.Cleanup(func() { scanBudget = budget })
	subagent := `{"type":"assistant","message":{"content":[` + stopCheckEdit + `]}}` + "\n"
	writeFile(t, filepath.Join(subagentDirectory(run.transcriptPath), "agent-a1.jsonl"), subagent)
	dataDirectory, err := datadir.Path()
	require.NoError(t, err)
	statePath := filepath.Join(dataDirectory, "stop-check", run.session+".json")

	run.respond(1000, stopCheckText)
	first := len(run.lines.String())
	run.respond(1000, stopCheckText)
	second := len(run.lines.String())
	run.respond(1000, stopCheckText)

	for _, offset := range []int{first, second} {
		raw, _ := run.stop(run.gateway, false)
		require.Empty(t, raw, "no notes ask while the scan is behind")
		state, readErr := readStopState(statePath)
		require.NoError(t, readErr)
		require.Equal(t, int64(offset), state.Offset, "one line a stop at a zero budget")
		require.Nil(t, state.Subagents, "subagent files wait for the scan to catch up")
	}
	_, output := run.stop(run.gateway, false)
	require.Equal(t, stopOutput{HookSpecificOutput: continueWith(rememberReason)}, output, "caught up, the subagent's edit is asked about")
	state, err := readStopState(statePath)
	require.NoError(t, err)
	require.Equal(t, map[string]int64{"agent-a1.jsonl": int64(len(subagent))}, state.Subagents)
}

func TestRunStopCheckStartsAnOldStatesHourAtTheFirstStopThatLoadsIt(t *testing.T) {
	run := newStopCheckRun(t)
	at := fixStopClock(t, time.Date(2026, 10, 20, 10, 0, 0, 0, time.UTC))
	dataDirectory, err := datadir.Path()
	require.NoError(t, err)
	statePath := filepath.Join(dataDirectory, "stop-check", run.session+".json")

	at(0)
	run.respond(1000, stopCheckEdit)
	_, output := run.stop(run.gateway, false)
	require.Equal(t, stopOutput{HookSpecificOutput: continueWith(rememberReason)}, output, "the first ask")
	state, err := readStopState(statePath)
	require.NoError(t, err)
	state.AskedAt = ""
	require.NoError(t, writeStopState(statePath, state))

	at(30)
	run.prompt()
	run.respond(1000, stopCheckText)
	writeFile(t, filepath.Join(subagentDirectory(run.transcriptPath), "agent-a1.jsonl"), `{"type":"assistant","isSidechain":true,"timestamp":"2026-10-20T10:20:00.000Z","message":{"id":"s","content":[`+stopCheckEdit+`]}}`+"\n")
	raw, _ := run.stop(run.gateway, false)
	require.Empty(t, raw, "loaded blocked with no ask time, read as asked now, after the subagent edit it reads")
	at(89)
	raw, _ = run.stop(run.gateway, false)
	require.Empty(t, raw, "under an hour since it loaded")
	at(90)
	_, output = run.stop(run.gateway, false)
	require.Equal(t, stopOutput{HookSpecificOutput: continueWith(rememberReason)}, output, "an hour since it loaded, with work since")
}

func TestRunStopCheckStartsAnOldStatesHourAtTheStopThatCatchesUp(t *testing.T) {
	run := newStopCheckRun(t)
	at := fixStopClock(t, time.Date(2026, 10, 20, 10, 0, 0, 0, time.UTC))
	dataDirectory, err := datadir.Path()
	require.NoError(t, err)
	statePath := filepath.Join(dataDirectory, "stop-check", run.session+".json")

	at(0)
	run.respond(1000, stopCheckEdit)
	_, output := run.stop(run.gateway, false)
	require.Equal(t, stopOutput{HookSpecificOutput: continueWith(rememberReason)}, output, "the first ask")
	state, err := readStopState(statePath)
	require.NoError(t, err)
	state.AskedAt = ""
	require.NoError(t, writeStopState(statePath, state))

	at(30)
	run.prompt()
	run.respond(1000, stopCheckText)
	writeFile(t, filepath.Join(subagentDirectory(run.transcriptPath), "agent-a1.jsonl"), `{"type":"assistant","isSidechain":true,"timestamp":"2026-10-20T10:20:00.000Z","message":{"id":"s","content":[`+stopCheckEdit+`]}}`+"\n")
	budget := scanBudget
	scanBudget = 0
	t.Cleanup(func() { scanBudget = budget })
	raw, _ := run.stop(run.gateway, false)
	require.Empty(t, raw, "behind")
	state, err = readStopState(statePath)
	require.NoError(t, err)
	require.Empty(t, state.AskedAt, "behind, the subagent edit is unread, so the hour waits")

	scanBudget = budget
	at(40)
	raw, _ = run.stop(run.gateway, false)
	require.Empty(t, raw, "caught up, read as asked now, after the subagent edit it reads")
	at(99)
	raw, _ = run.stop(run.gateway, false)
	require.Empty(t, raw, "under an hour since it caught up")
	at(100)
	_, output = run.stop(run.gateway, false)
	require.Equal(t, stopOutput{HookSpecificOutput: continueWith(rememberReason)}, output, "an hour since it caught up, the subagent's edit still work")
}

func TestRunSyncReportsStopCheckStateItCannotRemove(t *testing.T) {
	home := recallFixture(t)
	writeFile(t, filepath.Join(home, "data", "stop-check"), "not a directory")

	output, code := runCommand(t, "sync")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, "\nCould not remove old hook state: ")
	require.FileExists(t, filepath.Join(home, "data", "last-sync"))
}

func TestScanSubagentsCountsFileChangesOnly(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "subagents")
	path := filepath.Join(directory, "agent-a1.jsonl")
	line := func(content string) string {
		return `{"type":"assistant","isSidechain":true,"message":{"id":"s","content":[` + content + `]}}` + "\n"
	}
	reads := line(stopCheckGate) + line(`{"type":"tool_use","name":"Read","input":{"file_path":"main.go"}}`)

	edit := line(stopCheckEdit)
	writeFile(t, path, edit)
	state, err := scanSubagents(directory, claudeSubagent, stopState{})
	require.NoError(t, err)
	require.Equal(t, stopState{MidTask: true, Pending: true, Subagents: map[string]int64{"agent-a1.jsonl": int64(len(edit))}}, state, "with no saved state, every file is read from its start")

	state, err = scanSubagents(filepath.Join(t.TempDir(), "subagents"), claudeSubagent, stopState{})
	require.NoError(t, err)
	require.Equal(t, stopState{Subagents: map[string]int64{}}, state, "no subagents directory")

	writeFile(t, path, reads)
	writeFile(t, filepath.Join(directory, "agent-a1.meta.json"), `{"agentType":"Explore"}`)
	state, err = scanSubagents(directory, claudeSubagent, state)
	require.NoError(t, err)
	require.Equal(t, stopState{Subagents: map[string]int64{"agent-a1.jsonl": int64(len(reads))}}, state, "a subagent's Bash and reads are not work")

	writeFile(t, path, reads+edit+`{"type":"assistant","isSidechain":true,"message":{"id":"half`)
	state, err = scanSubagents(directory, claudeSubagent, state)
	require.NoError(t, err)
	require.Equal(t, stopState{MidTask: true, Pending: true, Subagents: map[string]int64{"agent-a1.jsonl": int64(len(reads + edit))}}, state, "an edit is work, and the unterminated line waits")

	state, err = scanSubagents(directory, claudeSubagent, stopState{InCheckpoint: true, Subagents: map[string]int64{"agent-a1.jsonl": int64(len(reads))}})
	require.NoError(t, err)
	require.Equal(t, stopState{InCheckpoint: true, Pending: true, Subagents: map[string]int64{"agent-a1.jsonl": int64(len(reads + edit))}}, state, "an unstamped edit while a checkpoint runs is work, not mid-task")

	stamped := func(timestamp string) string {
		return `{"type":"assistant","isSidechain":true,"timestamp":"` + timestamp + `","message":{"id":"s","content":[` + stopCheckEdit + `]}}` + "\n"
	}
	// Fresh each call: a scan moves its state's offsets in place.
	checkpoint := func() stopState {
		return stopState{CheckpointStarted: "2026-10-20T10:00:00.000Z", InCheckpoint: true, Subagents: map[string]int64{"agent-a1.jsonl": 0}}
	}
	after := stamped("2026-10-20T10:00:01.000Z")
	writeFile(t, path, after)
	state, err = scanSubagents(directory, claudeSubagent, checkpoint())
	require.NoError(t, err)
	require.False(t, state.Pending, "an edit made after the checkpoint started is a reviewer's")

	before := stamped("2026-10-20T09:59:59.000Z")
	writeFile(t, path, after+before)
	state, err = scanSubagents(directory, claudeSubagent, state)
	require.NoError(t, err)
	require.Equal(t, stopState{CheckpointStarted: "2026-10-20T10:00:00.000Z", InCheckpoint: true, Pending: true, Subagents: map[string]int64{"agent-a1.jsonl": int64(len(after + before))}}, state, "an edit made before the checkpoint started is work, not mid-task")

	exactly := stamped("2026-10-20T10:00:00.000Z")
	writeFile(t, path, exactly)
	state, err = scanSubagents(directory, claudeSubagent, checkpoint())
	require.NoError(t, err)
	require.True(t, state.Pending, "an edit stamped at the checkpoint's start is work")

	proposed := func() stopState {
		return stopState{NotesProposed: "2026-10-20T10:00:00.000Z", Proposing: true, Subagents: map[string]int64{"agent-a1.jsonl": 0}}
	}
	writeFile(t, path, before)
	state, err = scanSubagents(directory, claudeSubagent, proposed())
	require.NoError(t, err)
	require.Equal(t, stopState{MidTask: true, NotesProposed: "2026-10-20T10:00:00.000Z", Proposing: true, Subagents: map[string]int64{"agent-a1.jsonl": int64(len(before))}}, state, "an edit made before a proposal is mid-task, not work")

	checkpointProposed := stopState{CheckpointStarted: "2026-10-20T09:59:00.000Z", InCheckpoint: true, NotesProposed: "2026-10-20T10:00:00.000Z", Subagents: map[string]int64{"agent-a1.jsonl": 0}}
	state, err = scanSubagents(directory, claudeSubagent, checkpointProposed)
	require.NoError(t, err)
	require.Equal(t, stopState{CheckpointStarted: "2026-10-20T09:59:00.000Z", InCheckpoint: true, NotesProposed: "2026-10-20T10:00:00.000Z", Subagents: map[string]int64{"agent-a1.jsonl": int64(len(before))}}, state, "an edit made before a proposal while a checkpoint runs is neither work nor mid-task")

	for name, content := range map[string]string{"made after": after, "stamped at": exactly, "unstamped after": edit} {
		writeFile(t, path, content)
		state, err = scanSubagents(directory, claudeSubagent, proposed())
		require.NoError(t, err)
		require.True(t, state.Pending, "an edit %s a proposal, before the next prompt, is work", name)
	}

	writeFile(t, path, edit)
	state, err = scanSubagents(directory, claudeSubagent, stopState{Subagents: map[string]int64{"agent-a1.jsonl": 5000}})
	require.NoError(t, err)
	require.Equal(t, stopState{MidTask: true, Pending: true, Subagents: map[string]int64{"agent-a1.jsonl": int64(len(edit))}}, state, "a shorter file is read again from the start")
}

func TestScanTranscriptConsumesWholeLinesOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.jsonl")
	edit := `{"type":"assistant","message":{"id":"m1","content":[` + stopCheckEdit + `]}}` + "\n"
	writeFile(t, path, edit+`{"type":"assistant","message":{"id":"m2","content":[{"type":"tool_use","name":"Skill","input":{"skill":"ele:remember"}}]}}`)

	state, _, behind, err := scanTranscript(path, stopState{Band: noBand}, time.Time{})
	require.NoError(t, err)
	require.False(t, behind)
	require.Equal(t, stopState{Band: noBand, MidTask: true, Offset: int64(len(edit)), Pending: true}, state, "the unterminated line waits")

	writeFile(t, path, "{}\n")
	state, _, _, err = scanTranscript(path, stopState{Band: 2, Offset: 500, StretchBlocked: true}, time.Time{})
	require.NoError(t, err)
	require.Equal(t, stopState{Band: 2, Offset: 3}, state, "a shorter transcript is read again from the start, keeping the band")
}

func TestSizeHint(t *testing.T) {
	const threshold = 150000
	tests := []struct {
		band    int
		focus   string
		hinted  int
		message string
		midTask bool
		name    string
		tokens  int
	}{
		{band: 0, hinted: 0, midTask: true, name: "at, band hinted", tokens: 249999},
		{band: 0, hinted: noBand, message: "Context 150k. Wrap up (/ele:wrap), then /clear", name: "at, between tasks", tokens: 150000},
		{band: 0, focus: "Size hint", hinted: noBand, message: "Context 150k. At a pause: /compact Size hint", midTask: true, name: "at, mid-task with a lone plan", tokens: 150000},
		{band: 0, hinted: noBand, message: "Context 150k. At a pause: /compact", midTask: true, name: "at, mid-task with no lone plan", tokens: 150000},
		{band: 3, hinted: 3, name: "over, band hinted", tokens: 480000},
		{band: 3, hinted: 0, message: "Context 480k. Wrap up (/ele:wrap), then /clear", name: "over, bands skipped", tokens: 480000},
		{band: 1, hinted: 0, message: "Context 250k. Wrap up (/ele:wrap), then /clear", name: "over, next band", tokens: 250000},
		{band: noBand, hinted: 2, name: "under resets the band", tokens: 40000},
		{band: noBand, hinted: noBand, name: "under, nothing hinted", tokens: 149999},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			message, band := sizeHint(test.tokens, threshold, test.hinted, test.midTask, test.focus)
			require.Equal(t, test.message, message)
			require.Equal(t, test.band, band)
		})
	}
}
