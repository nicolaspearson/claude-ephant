package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nicolaspearson/claude-ephant/internal/plan"
	ledger "github.com/nicolaspearson/claude-ephant/internal/run"
)

const noGrant = "ele: auto-pilot is switched on only by the user's own prompt in the coordinator, /ele:super-agent <spec> auto or auto-pilot on\n"

func TestRunAnswerByAutoPilotRefuses(t *testing.T) {
	tests := []struct {
		args   []string
		change func(t *testing.T, root string, directory string)
		name   string
		stderr string
	}{
		{args: []string{"--cite", "Q1", "q1", "Coffee"}, name: "a cite that is no requirement or decision of the spec", stderr: "ele: Q1 is no requirement or decision of " + specPath + "\n"},
		{args: []string{"--cite", "R1", "q1", "Water"}, name: "a cited answer that is no option of the question", stderr: "ele: Water is no option of q1; auto-pilot answers with one of: Tea (Recommended), Coffee\n"},
		{
			args: []string{"q3", "Commit (Recommended)"},
			change: func(t *testing.T, _ string, directory string) {
				require.NoError(t, ledger.Append(directory, ledger.Event{ID: "q3", Kind: ledger.EventQuestion, Options: []ledger.Option{{Label: "Commit (Recommended)"}, {Label: "Hold"}}, Recommended: "Commit (Recommended)", Tab: "t1", Text: "Commit add-endpoint: the tick rests on your task test green"}))
			},
			name:   "a commit question",
			stderr: "ele: q3 is a commit question; auto-pilot answers none, since only the user's own yes lets the tab commit\n",
		},
		{
			args: []string{"q3", "Tea (Recommended)"},
			change: func(t *testing.T, _ string, directory string) {
				require.NoError(t, ledger.Append(directory, ledger.Event{ID: "q3", Kind: ledger.EventQuestion, MultiSelect: true, Options: []ledger.Option{{Label: "Tea (Recommended)"}, {Label: "Milk"}}, Recommended: "Tea (Recommended)", Tab: "t1", Text: "Which extras?"}))
			},
			name:   "a multi-select question",
			stderr: "ele: q3 lets the user pick several options; auto-pilot answers no such question\n",
		},
		{
			args: []string{"--cite", "R1", "q3", "Retry"},
			change: func(t *testing.T, _ string, directory string) {
				require.NoError(t, ledger.Append(directory, ledger.Event{ID: "q3", Kind: ledger.EventQuestion, Options: []ledger.Option{{Label: "Retry (Recommended)"}, {Label: "Hold"}}, Recommended: "Retry (Recommended)", Tab: "t1", Text: "ele run commit: run_commits is off. Retry once it is on?"}))
			},
			name:   "a question on a refused commit, its options Retry and Hold",
			stderr: "ele: q3 asks whether a refused ele run commit is settled; auto-pilot answers none, since only the user knows\n",
		},
		{args: []string{"q2", "Oat"}, name: "a question with no recommended option and no cite", stderr: "ele: q2 has no recommended option; auto-pilot answers it only with --cite naming the requirement or decision that settles it\n"},
		{
			args: []string{"q1", "Tea (Recommended)"},
			change: func(t *testing.T, root string, _ string) {
				writeFile(t, filepath.Join(root, specPath), specReady+"- R3: The gateway also refunds\n")
			},
			name:   "a spec changed since auto-pilot was granted",
			stderr: "ele: " + specPath + " changed since auto-pilot was granted; the user grants it again\n",
		},
		{args: []string{"a1", "Deployed"}, name: "an action's id", stderr: "ele: a1 is an action, which only the user settles: ele run action done a1 closes it on their word\n"},
		{args: []string{"q9", "Tea (Recommended)"}, name: "an id that is no question of the run", stderr: "ele: run " + runTestID + " has no question q9\n"},
		{args: []string{"q1", "Coffee"}, name: "an option that is not the recommended one, with no cite", stderr: "ele: Coffee is not q1's recommended option, Tea (Recommended); auto-pilot answers with that, or with --cite naming the requirement or decision that settles another\n"},
		{
			args: []string{"q1", "Tea (Recommended)"},
			change: func(t *testing.T, _ string, directory string) {
				require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventMode, Mode: ledger.ModeManual}))
			},
			name:   "auto-pilot off",
			stderr: "ele: auto-pilot is off for run " + runTestID + "\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root, directory := autoPilotRun(t)
			if test.change != nil {
				test.change(t, root, directory)
			}
			before, err := ledger.Read(directory)
			require.NoError(t, err)

			stdout, stderr, code := runSplit(t, append([]string{"run", "answer", "--by", "auto-pilot"}, test.args...)...)

			require.Equal(t, 1, code)
			require.Empty(t, stdout)
			require.Equal(t, test.stderr, stderr)
			after, err := ledger.Read(directory)
			require.NoError(t, err)
			require.Equal(t, before, after, "a refused answer records nothing")
		})
	}
}

func TestRunAnswerByAutoPilotTakesAQuestionWithAnOptionBesideRetryAndHold(t *testing.T) {
	_, directory := autoPilotRun(t)
	require.NoError(t, ledger.Append(directory, ledger.Event{ID: "q3", Kind: ledger.EventQuestion, Options: []ledger.Option{{Label: "Retry (Recommended)"}, {Label: "Hold"}, {Label: "Skip"}}, Recommended: "Retry (Recommended)", Tab: "t1", Text: "Retry the push?"}))

	stdout, stderr, code := runSplit(t, "run", "answer", "--by", "auto-pilot", "q3", "Retry (Recommended)")

	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Answered q3; ring ele-"+runTestID+"-t1 so tab t1 reads it.\n", stdout)
}

func TestRunDigestListsEachAutoPilotAnswerUntilTheUserSettlesIt(t *testing.T) {
	_, directory := autoPilotRun(t)
	command := func(code int, args ...string) (string, string) {
		t.Helper()
		stdout, stderr, got := runSplit(t, append([]string{"run"}, args...)...)
		require.Equal(t, code, got, stdout+stderr)
		return stdout, stderr
	}
	tea := `- q1 t1 add-endpoint: "Tea?" answered Tea (Recommended) (recommended)` + "\n"
	milk := `- q2 t1 add-endpoint: "Is "oat" milk wanted?" answered None (cites R2)` + "\n"

	stdout, _ := command(0, "digest")
	require.Equal(t, "No auto-pilot answer awaits the user.\n", stdout)

	stdout, _ = command(0, "answer", "--by", "auto-pilot", "q1", "Tea (Recommended)")
	require.Equal(t, "Answered q1; ring ele-"+runTestID+"-t1 so tab t1 reads it.\n", stdout)
	command(0, "answer", "--by", "auto-pilot", "--cite", "R2", "q2", "None")
	stdout, _ = command(0, "digest")
	require.Equal(t, "Auto-pilot answers awaiting the user:\n"+tea+milk, stdout)
	stdout, _ = command(0, "status")
	require.Contains(t, stdout, "- q1 t1: Tea? (answered by auto-pilot: Tea (Recommended), undelivered, provisional)\n")

	_, stderr := command(1, "confirm", "q1", "q9")
	require.Equal(t, "ele: run "+runTestID+" has no question q9\n", stderr)
	stdout, _ = command(0, "digest")
	require.Equal(t, "Auto-pilot answers awaiting the user:\n"+tea+milk, stdout, "with one id refused, none is confirmed")

	stdout, _ = command(0, "confirm", "q1")
	require.Equal(t, "Confirmed q1.\n", stdout)
	_, stderr = command(1, "confirm", "q1")
	require.Equal(t, "ele: q1 is no auto-pilot answer awaiting the user\n", stderr)
	stdout, _ = command(0, "digest")
	require.Equal(t, "Auto-pilot answers awaiting the user:\n"+milk, stdout)
	stdout, _ = command(0, "status")
	require.Contains(t, stdout, "- q1 t1: Tea? (answered by auto-pilot: Tea (Recommended), undelivered, confirmed)\n")
	require.Equal(t, ledger.EventConfirm, foldRun(t, directory).Questions[0].Settled)

	inRunTab(t, "t1", "s1")
	for _, subcommand := range [][]string{{"confirm", "q2"}, {"digest"}, {"overturn", "q2", "No."}} {
		_, stderr = command(1, subcommand...)
		require.Equal(t, "ele: run "+subcommand[0]+" is the coordinator's; a tab reports and asks\n", stderr)
	}
}

func TestRunDoneRefusesAnUnsettledAutoPilotAnswer(t *testing.T) {
	root, directory := autoPilotRun(t)
	writeFile(t, filepath.Join(root, commitPlan), specGatewayPlan)
	for _, answer := range [][]string{{"q1", "Tea (Recommended)"}, {"--cite", "R2", "q2", "None"}} {
		_, stderr, code := runSplit(t, append([]string{"run", "answer", "--by", "auto-pilot"}, answer...)...)
		require.Equal(t, 0, code, stderr)
	}
	require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventClosed, Tab: "t1"}))
	refused := func(ids string) {
		t.Helper()
		stdout, stderr, code := runSplit(t, "run", "done")
		require.Equal(t, 1, code)
		require.Empty(t, stdout)
		require.Equal(t, "ele: run "+runTestID+" has auto-pilot answers neither confirmed nor overturned: "+ids+"\n", stderr)
		require.True(t, foldRun(t, directory).Live())
	}

	refused("q1, q2")
	_, stderr, code := runSplit(t, "run", "confirm", "q1")
	require.Equal(t, 0, code, stderr)
	refused("q2")
	_, stderr, code = runSplit(t, "run", "overturn", "q2", "Oat, as the order page says.")
	require.Equal(t, 0, code, stderr)

	stdout, stderr, code := runSplit(t, "run", "done")
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Run "+runTestID+" is done.\n", stdout, "an overturned answer is settled as a confirmed one is")
}

func TestRunModeGrantsAutoPilot(t *testing.T) {
	tests := []struct {
		lines []string
		name  string
	}{
		{lines: []string{relayedPrompt("auto-pilot off"), taskNotification(), typedPrompt("auto-pilot on")}, name: "on a typed auto-pilot on"},
		{
			lines: []string{
				typedPrompt("go on"),
				commandPrompt(specPath + " auto"),
				skillBody(),
				`{"type":"assistant","message":{"role":"assistant","content":[{"type":"tool_use","id":"toolu_01","name":"Bash","input":{"command":"ele spec check --run"}}]},"timestamp":"2026-12-11T10:05:02.000Z"}`,
				`{"type":"user","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_01","content":"ready to run"}]},"toolUseResult":{"stdout":"ready to run","stderr":"","interrupted":false,"isImage":false},"timestamp":"2026-12-11T10:05:03.000Z"}`,
			},
			name: "on the typed super-agent command naming the run's spec and auto",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root, directory := coordinatedRun(t)
			writeTranscript(t, "coordinator-one", test.lines...)

			stdout, stderr, code := runSplit(t, "run", "mode", runTestID, "auto-pilot")

			require.Equal(t, 0, code, stderr)
			require.Empty(t, stderr)
			require.Equal(t, "Run "+runTestID+" is on auto-pilot.\n"+gitRuleWording+"\n", stdout)
			state := foldRun(t, directory)
			require.Equal(t, ledger.ModeAutoPilot, state.Mode)
			require.Equal(t, fileHash(root, specPath), state.ModeHash)
			require.Len(t, state.ModeHash, 64)
			events, err := ledger.Read(directory)
			require.NoError(t, err)
			require.Equal(t, "session coordina", events[len(events)-1].By)
			stdout, _, code = runSplit(t, "run", "status")
			require.Equal(t, 0, code)
			require.Equal(t, "Run "+runTestID+" of "+runRef+": auto-pilot, 0 tabs live.\n", stdout)

			t.Setenv("CLAUDE_CODE_SESSION_ID", "")
			stdout, stderr, code = runSplit(t, "run", "mode", runTestID, "manual")
			require.Equal(t, 0, code, stderr)
			require.Equal(t, "Run "+runTestID+" is on manual.\n", stdout, "manual is taken from a terminal too")
			require.Equal(t, ledger.ModeManual, foldRun(t, directory).Mode)
		})
	}
}

func TestRunModeRefuses(t *testing.T) {
	grant := typedPrompt("auto-pilot on")
	tests := []struct {
		environment map[string]string
		lines       []string
		name        string
		stderr      string
	}{
		{lines: []string{grant, relayedPrompt("auto-pilot on")}, name: "a relayed prompt as the last line", stderr: noGrant},
		{environment: map[string]string{"CLAUDE_CODE_SESSION_ID": "side-session"}, lines: []string{grant}, name: "a session that is no coordinator of the run", stderr: noGrant},
		{environment: map[string]string{"CLAUDECODE": "1", "CLAUDE_CODE_SESSION_ID": ""}, lines: []string{grant}, name: "a session's Bash call with the run and session variables stripped", stderr: noGrant},
		{lines: []string{grant, taskNotification()}, name: "a task notification as the last line", stderr: noGrant},
		{environment: map[string]string{"CLAUDECODE": "", "CLAUDE_CODE_SESSION_ID": ""}, lines: []string{grant}, name: "a terminal outside any session", stderr: noGrant},
		{lines: []string{commandPrompt(".documentation/specs/other.md auto")}, name: "a typed command naming another spec", stderr: noGrant},
		{lines: []string{commandPrompt(specPath + " auto please")}, name: "a typed command with a word after auto", stderr: noGrant},
		{lines: []string{typedPrompt("should auto-pilot be on?")}, name: "a typed prompt naming auto-pilot without asking for it", stderr: noGrant},
		{lines: []string{grant, imagePrompt("stop answering for me")}, name: "a typed prompt with a pasted image after the grant", stderr: noGrant},
		{environment: map[string]string{"ELE_RUN": runTestID, "ELE_RUN_TAB": "t1"}, lines: []string{grant}, name: "in a run tab", stderr: "ele: run mode is the coordinator's; a tab reports and asks\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, directory := coordinatedRun(t)
			for _, session := range []string{"coordinator-one", "side-session"} {
				writeTranscript(t, session, test.lines...)
			}
			for name, value := range test.environment {
				t.Setenv(name, value)
			}
			before, err := ledger.Read(directory)
			require.NoError(t, err)

			stdout, stderr, code := runSplit(t, "run", "mode", runTestID, "auto-pilot")

			require.Equal(t, 1, code)
			require.Empty(t, stdout)
			require.Equal(t, test.stderr, stderr)
			after, err := ledger.Read(directory)
			require.NoError(t, err)
			require.Equal(t, before, after)
			require.Equal(t, ledger.ModeManual, ledger.Fold(after).Mode)
		})
	}
}

func TestRunOverturnWritesThePlansInboxLine(t *testing.T) {
	root, directory := autoPilotRun(t)
	file := filepath.Join(root, commitPlan)
	writeFile(t, file, specGatewayPlan+"\n## Inbox\n\n## Out of scope\n")
	for _, answer := range [][]string{{"q1", "Tea (Recommended)"}, {"--cite", "R2", "q2", "None"}} {
		_, stderr, code := runSplit(t, append([]string{"run", "answer", "--by", "auto-pilot"}, answer...)...)
		require.Equal(t, 0, code, stderr)
	}
	milk := `- 2026-12-11, from run ` + runTestID + `'s auto-pilot: "Is "oat" milk wanted?" was answered None for add-endpoint and the user overturned it: Oat, as the order page says.; built on it: no commit yet`
	tea := `- 2026-12-11, from run ` + runTestID + `'s auto-pilot: "Tea?" was answered Tea (Recommended) for add-endpoint and the user overturned it: -decaf only, as R1 says; built on it: 2222222`

	require.NoError(t, os.Chmod(file, 0o400))
	unsettled, err := ledger.Read(directory)
	require.NoError(t, err)
	_, stderr, code := runSplit(t, "run", "overturn", "q2", "Oat.")
	require.Equal(t, 1, code)
	require.Contains(t, stderr, "permission denied")
	kept, err := ledger.Read(directory)
	require.NoError(t, err)
	require.Equal(t, unsettled, kept, "the line is written before the event: with no line, the answer stays provisional")
	require.NoError(t, os.Chmod(file, 0o600))

	stdout, stderr, code := runSplit(t, "run", "overturn", "q2", "Oat,", "as the order page says.")
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Overturned q2; "+commitPlan+" in "+root+" has the inbox line.\n", stdout)

	// The answers were recorded at the pinned clock's time: one commit made before it, two after, the later recorded
	// first, as a commit found late is.
	for _, commit := range []struct {
		minutes int
		sha     string
	}{{minutes: -1, sha: "1111111aaaa"}, {minutes: 3, sha: "3333333cccc"}, {minutes: 1, sha: "2222222bbbb"}} {
		require.NoError(t, ledger.Append(directory, ledger.Event{At: runStart.Add(time.Duration(commit.minutes) * time.Minute), Commit: commit.sha, Kind: ledger.EventCommit, Subject: "feat: add the endpoint", Tab: "t1"}))
	}
	_, stderr, code = runSplit(t, "run", "overturn", "q1", "--", "-decaf", "only,", "as R1 says")
	require.Equal(t, 0, code, stderr)

	content, err := os.ReadFile(file)
	require.NoError(t, err)
	require.Equal(t, specGatewayPlan+"\n## Inbox\n\n"+milk+"\n"+tea+"\n\n## Out of scope\n", string(content), "the line names the tab's earliest commit made after the answer")
	parsed, err := plan.Parse(content)
	require.NoError(t, err)
	require.Len(t, parsed.Inbox, 2)
	state := foldRun(t, directory)
	require.Equal(t, []string{ledger.EventOverturn, ledger.EventOverturn}, []string{state.Questions[0].Settled, state.Questions[1].Settled})

	before, err := ledger.Read(directory)
	require.NoError(t, err)
	for _, refused := range []struct {
		args   []string
		code   int
		stderr string
	}{
		{args: []string{"q1", "Again."}, code: 1, stderr: "ele: q1 is no auto-pilot answer awaiting the user\n"},
		{args: []string{"q9", "No such question."}, code: 1, stderr: "ele: run " + runTestID + " has no question q9\n"},
		{args: []string{"q1"}, code: 2, stderr: "ele run overturn [--run <id>] <question> <text>...\n"},
	} {
		_, stderr, code = runSplit(t, append([]string{"run", "overturn"}, refused.args...)...)
		require.Equal(t, refused.code, code, refused.args)
		require.Contains(t, stderr, refused.stderr, refused.args)
	}
	after, err := ledger.Read(directory)
	require.NoError(t, err)
	require.Equal(t, before, after)
	unchanged, err := os.ReadFile(file)
	require.NoError(t, err)
	require.Equal(t, content, unchanged, "a refused overturn writes no line")
}

// A run on auto-pilot, granted against the spec as written, entered from its checkout with no session: tab t1 asked
// q1, Tea recommended, and q2, with no recommendation, and the run has an open action, a1.
func autoPilotRun(t *testing.T) (string, string) {
	t.Helper()
	root := runHome(t)
	writeFile(t, filepath.Join(root, specPath), specReady)
	return root, seedRun(t, runTestID,
		ledger.Event{Kind: ledger.EventStart, Ref: runRef, Root: root, Spec: specPath},
		ledger.Event{Checkout: root, Item: "add-endpoint", Kind: ledger.EventSpawn, Path: commitPlan, Peer: "ele-" + runTestID + "-t1", Plan: "gateway/checkout-flow", Tab: "t1", Writes: true},
		ledger.Event{Kind: ledger.EventBind, Session: "s1", Tab: "t1"},
		ledger.Event{Hash: fileHash(root, specPath), Kind: ledger.EventMode, Mode: ledger.ModeAutoPilot},
		ledger.Event{Header: "Drink", ID: "q1", Kind: ledger.EventQuestion, Options: []ledger.Option{{Label: "Tea (Recommended)"}, {Label: "Coffee"}}, Recommended: "Tea (Recommended)", Tab: "t1", Text: "Tea?"},
		ledger.Event{Header: "Milk", ID: "q2", Kind: ledger.EventQuestion, Options: []ledger.Option{{Label: "Oat"}, {Label: "None"}}, Tab: "t1", Text: `Is "oat" milk wanted?`},
		ledger.Event{Action: "deploy", ID: "a1", Kind: ledger.EventAction, Text: "Deploy the gateway."},
	)
}

// commandPrompt is the user line Claude Code 2.1.332 writes for the plugin's /ele:super-agent command, typed or given
// as the opening prompt: a human origin and no promptSource.
func commandPrompt(arguments string) string {
	content := "<command-message>ele:super-agent</command-message>\n<command-name>/ele:super-agent</command-name>\n<command-args>" + arguments + "</command-args>"
	return `{"type":"user","origin":{"kind":"human"},"message":{"role":"user","content":` + strconv.Quote(content) + `},"timestamp":"2026-12-11T10:05:00.000Z"}`
}

// A run of the spec in a checkout of its own, coordinated by the session coordinator-one, which the test runs as,
// under a home that holds no transcript yet.
func coordinatedRun(t *testing.T) (string, string) {
	t.Helper()
	root := runHome(t)
	t.Setenv("HOME", t.TempDir())
	t.Setenv("CLAUDE_CODE_SESSION_ID", "coordinator-one")
	writeFile(t, filepath.Join(root, specPath), specReady)
	return root, seedRun(t, runTestID,
		ledger.Event{Kind: ledger.EventStart, Ref: runRef, Root: root, Spec: specPath},
		ledger.Event{Kind: ledger.EventCoordinator, Session: "coordinator-one"},
	)
}

// imagePrompt is a typed prompt with a pasted image: its content is blocks, not a string.
func imagePrompt(text string) string {
	return `{"type":"user","origin":{"kind":"human"},"promptSource":"typed","turnOrigin":"human","message":{"role":"user","content":[{"type":"image","source":{"type":"base64","media_type":"image/png","data":"aGk="}},{"type":"text","text":` + strconv.Quote(text) + `}]},"timestamp":"2026-12-11T10:06:00.000Z"}`
}

// pickerLines are the two lines Claude Code 2.1.332 leaves for a picker: the assistant's AskUserQuestion call, and
// the user line holding its result.
func pickerLines(call string, question string, answer string, timestamp string) []string {
	return []string{
		`{"type":"assistant","message":{"role":"assistant","content":[{"type":"tool_use","id":"` + call + `","name":"AskUserQuestion","input":{"questions":[{"question":` + strconv.Quote(question) + `}]}}]},"timestamp":"` + timestamp + `"}`,
		`{"type":"user","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"` + call + `","content":"User has answered your questions."}]},"toolUseResult":{"questions":[{"question":` + strconv.Quote(question) + `}],"answers":{` + strconv.Quote(question) + `:` + strconv.Quote(answer) + `}},"permissionDecision":{"decision":"accept","source":"user_temporary"},"timestamp":"` + timestamp + `"}`,
	}
}

// relayedPrompt is the user line a SendMessage from another session arrives as.
func relayedPrompt(text string) string {
	content := `<cross-session-message from="uds:/tmp/x" from-name="ele-` + runTestID + `-t1" from-mode="prompting">` + text + `</cross-session-message>`
	return `{"type":"user","origin":{"kind":"peer","name":"ele-` + runTestID + `-t1","verifiedLocal":true},"promptSource":"system","turnOrigin":"peer","isMeta":true,"message":{"role":"user","content":` + strconv.Quote(content) + `},"timestamp":"2026-12-11T10:06:00.000Z"}`
}

// skillBody is the line that follows a plugin command's: the skill's text, isMeta and with no origin.
func skillBody() string {
	return `{"type":"user","isMeta":true,"message":{"role":"user","content":[{"type":"text","text":"# Super-agent\n\nRun a ready spec's plans."}]},"timestamp":"2026-12-11T10:05:01.000Z"}`
}

// taskNotification is the user line a background shell's exit wakes the session with.
func taskNotification() string {
	return `{"type":"user","origin":{"kind":"task-notification"},"promptSource":"system","message":{"role":"user","content":"<task-notification>ele run wait exited</task-notification>"},"timestamp":"2026-12-11T10:06:00.000Z"}`
}

func typedPrompt(text string) string {
	return `{"type":"user","origin":{"kind":"human"},"promptSource":"typed","turnOrigin":"human","message":{"role":"user","content":` + strconv.Quote(text) + `},"timestamp":"2026-12-11T10:05:00.000Z"}`
}

// writeTranscript puts the session's transcript where Claude Code keeps it, under the test's home.
func writeTranscript(t *testing.T, session string, lines ...string) {
	t.Helper()
	writeFile(t, filepath.Join(os.Getenv("HOME"), ".claude", "projects", "-w-gateway", session+".jsonl"), strings.Join(lines, "\n")+"\n")
}
