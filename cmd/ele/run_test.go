package main

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	ledger "github.com/nicolaspearson/claude-ephant/internal/run"
)

const (
	askHelperHome           = "ELE_RUN_ASK_HOME"
	askHelperReady          = "ELE_RUN_ASK_READY"
	askHelperTimes          = 25
	backgroundAgentLaunch   = `{"type":"user","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_a1","content":"Async agent launched successfully."}]},"toolUseResult":{"isAsync":true,"status":"async_launched","agentId":"a1b2c3"},"timestamp":"2026-12-11T09:59:30.000Z"}`
	backgroundCommandLaunch = `{"type":"user","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_b1","content":"Command running in background with ID: bx1."}]},"toolUseResult":{"stdout":"","stderr":"","backgroundTaskId":"bx1"}}`
	finishingIdle           = "idle: t3 is idle with neither a report nor an open question\n  tell: Tab t3, window ele-" + runTestID + "-t3, stopped with neither a report nor an open question.\n" +
		"idle: t4 is idle, reported and not committed\n  tell: Tab t4, window ele-" + runTestID + "-t4, reported gateway/checkout-flow fix-typo and stopped with no commit of its own since.\n  next: ele run status --run " + runTestID + " --tab t4\n" +
		"idle: t6 is idle with no verdict on notes/order-page\n  tell: Tab t6, window ele-" + runTestID + "-t6, stopped with no verdict on notes/order-page.\n"
	runRef       = "gateway:" + specPath
	runTestID    = "checkout-20261211-1"
	tabOneWindow = "Tab t1, window ele-" + runTestID + "-t1,"
)

var runStart = time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)

func TestLiveRunsPassByARunMarkedEndedWithItsLedgerUnread(t *testing.T) {
	const done = "checkout-20261211-3"
	root := runHome(t)
	data := os.Getenv("ELE_HOME")
	start := ledger.Event{Kind: ledger.EventStart, Ref: runRef, Root: root, Spec: specPath}
	seedRun(t, runTestID, start)
	seedRun(t, "checkout-20261211-2", start, ledger.Event{Kind: ledger.EventAbort})
	marked := seedRun(t, done, start)
	output, code := runCommand(t, "run", "done", "--run", done)
	require.Equal(t, 0, code, output)
	require.NoError(t, os.Remove(filepath.Join(marked, "events.jsonl")))
	require.NoError(t, os.Mkdir(filepath.Join(marked, "events.jsonl"), 0o700))

	live, err := liveRuns(data, root)
	require.NoError(t, err, "a ledger no read can open is not read once its run is marked ended")
	require.Len(t, live, 1, "a run that ended with no file marking it is read, and left out all the same")
	require.Equal(t, runTestID, live[0].id)

	require.NoError(t, os.Remove(filepath.Join(marked, "ended")))
	_, err = liveRuns(data, root)
	require.Error(t, err, "with no file marking it, the run is read")
}

func TestRunAbortMarksEveryTabGoneAndEndsTheRun(t *testing.T) {
	root := runHome(t)
	directory := seedRun(t, runTestID,
		ledger.Event{Kind: ledger.EventStart, Ref: runRef, Root: root, Spec: specPath},
		ledger.Event{Kind: ledger.EventSpawn, Tab: "t1"},
		ledger.Event{Kind: ledger.EventBind, Session: "s1", Tab: "t1"},
		ledger.Event{Kind: ledger.EventSpawn, Tab: "t2"},
		ledger.Event{Kind: ledger.EventClosed, Tab: "t2"},
		ledger.Event{Kind: ledger.EventSpawn, Tab: "t3"},
	)

	t.Run("refused in a run tab", func(t *testing.T) {
		t.Setenv("ELE_RUN", runTestID)
		t.Setenv("ELE_RUN_TAB", "t1")
		stdout, stderr, code := runSplit(t, "run", "abort")
		require.Equal(t, 1, code)
		require.Empty(t, stdout)
		require.Equal(t, "ele: run abort is the coordinator's; a tab reports and asks\n", stderr)
		require.True(t, foldRun(t, directory).Live())
		require.NoFileExists(t, filepath.Join(directory, "ended"))
	})

	stdout, stderr, code := runSplit(t, "run", "abort")
	require.Equal(t, 0, code, stderr)
	require.Empty(t, stderr)
	require.Equal(t, "Aborted run "+runTestID+": 2 tabs marked gone.\n", stdout)

	state := foldRun(t, directory)
	require.Equal(t, ledger.EventAbort, state.Ended)
	require.FileExists(t, filepath.Join(directory, "ended"), "an ended run is marked, so a search for live runs reads its ledger no more")
	require.Equal(t, []string{ledger.TabGone, ledger.TabClosed, ledger.TabGone}, []string{state.Tabs[0].State, state.Tabs[1].State, state.Tabs[2].State})
	events, err := ledger.Read(directory)
	require.NoError(t, err)
	var gone []string
	for _, event := range events {
		if event.Kind == ledger.EventGone {
			gone = append(gone, event.Tab+" "+event.Reason)
		}
	}
	require.Equal(t, []string{"t1 abort", "t3 abort"}, gone)

	stdout, stderr, code = runSplit(t, "run", "status", "--run", runTestID)
	require.Equal(t, 0, code, stderr)
	require.Contains(t, stdout, "Run "+runTestID+" of "+runRef+": manual, 0 tabs live, ended by abort.\n")

	for _, subcommand := range [][]string{{"abort", "--run", runTestID}, {"done", "--run", runTestID}, {"note", "--run", runTestID, "Too late."}} {
		stdout, stderr, code = runSplit(t, append([]string{"run"}, subcommand...)...)
		require.Equal(t, 1, code, subcommand)
		require.Empty(t, stdout, subcommand)
		require.Equal(t, "ele: run "+runTestID+" has ended\n", stderr, subcommand)
	}
	_, stderr, code = runSplit(t, "run", "abort")
	require.Equal(t, 1, code)
	require.Equal(t, "ele: no live run here; --run <id> names one\n", stderr)
}

func TestRunAnswerRecordsTheAnswerForItsTab(t *testing.T) {
	directory := seedTab(t, ledger.Event{ID: "q1", Kind: ledger.EventQuestion, Tab: "t1", Text: "Tea?"})

	stdout, stderr, code := runSplit(t, "run", "answer", "--cite", "D2", "q1", "Tea", " (Recommended)")
	require.Equal(t, 0, code, stderr)
	require.Empty(t, stderr)
	require.Equal(t, "Answered q1; ring ele-"+runTestID+"-t1 so tab t1 reads it.\n", stdout)

	require.Equal(t, []ledger.Question{{Answer: "Tea (Recommended)", Answered: runStart, At: runStart, By: "user", Cite: "D2", ID: "q1", Tab: "t1", Text: "Tea?"}}, foldRun(t, directory).Questions)
	stdout, _, code = runSplit(t, "run", "status")
	require.Equal(t, 0, code)
	require.Contains(t, stdout, ": working, peer ele-"+runTestID+"-t1\nQuestions:\n- q1 t1: Tea? (answered by user: Tea (Recommended), undelivered)\n")
}

func TestRunAnswerRefuses(t *testing.T) {
	tests := []struct {
		args        []string
		code        int
		environment map[string]string
		name        string
		stderr      string
	}{
		{args: []string{"--by", "auto-pilot", "q1", "Tea"}, code: 1, name: "--by auto-pilot", stderr: "ele: auto-pilot is off for run " + runTestID + "\n"},
		{args: []string{"--by", "the tab", "q1", "Tea"}, code: 2, name: "--by naming neither", stderr: "ele run answer [--by <user|auto-pilot>] [--cite <id>] [--run <id>] <question> <answer>...\n"},
		{args: []string{"q2", "Coffee"}, code: 1, name: "a question already answered", stderr: "ele: q2 is already answered: Tea\n"},
		{args: []string{"q3", "Tea"}, code: 1, name: "a question of a gone tab", stderr: "ele: tab t2, which asked q3, is gone\n"},
		{args: []string{"q1"}, code: 2, name: "a question with no answer", stderr: "ele run answer [--by <user|auto-pilot>] [--cite <id>] [--run <id>] <question> <answer>...\n"},
		{args: []string{"q1", " "}, code: 2, name: "an answer of white space", stderr: "ele run answer [--by <user|auto-pilot>] [--cite <id>] [--run <id>] <question> <answer>...\n"},
		{args: []string{"q9", "Tea"}, code: 1, name: "an id that is no question of the run", stderr: "ele: run " + runTestID + " has no question q9\n"},
		{args: []string{"q1", "Tea"}, code: 1, environment: map[string]string{"ELE_RUN": runTestID, "ELE_RUN_TAB": "t1"}, name: "in a run tab", stderr: "ele: run answer is the coordinator's; a tab reports and asks\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory := seedTab(t,
				ledger.Event{ID: "q1", Kind: ledger.EventQuestion, Tab: "t1", Text: "Tea?"},
				ledger.Event{ID: "q2", Kind: ledger.EventQuestion, Tab: "t1", Text: "Milk?"},
				ledger.Event{Answer: "Tea", By: "user", ID: "q2", Kind: ledger.EventAnswer},
				ledger.Event{Kind: ledger.EventSpawn, Tab: "t2"},
				ledger.Event{ID: "q3", Kind: ledger.EventQuestion, Tab: "t2", Text: "Sugar?"},
				ledger.Event{Kind: ledger.EventGone, Tab: "t2"},
			)
			for name, value := range test.environment {
				t.Setenv(name, value)
			}
			before, err := ledger.Read(directory)
			require.NoError(t, err)

			stdout, stderr, code := runSplit(t, append([]string{"run", "answer"}, test.args...)...)

			require.Equal(t, test.code, code)
			require.Empty(t, stdout)
			require.Contains(t, stderr, test.stderr)
			require.Equal(t, test.code == 1, strings.HasPrefix(stderr, "ele: "), "a refusal is one line; a misuse is the command's help")
			after, err := ledger.Read(directory)
			require.NoError(t, err)
			require.Equal(t, before, after)
		})
	}
}

func TestRunDoneEndsARunOnlyWithNoLiveTab(t *testing.T) {
	root := runHome(t)
	directory := seedRun(t, runTestID,
		ledger.Event{Kind: ledger.EventStart, Ref: runRef, Root: root, Spec: specPath},
		ledger.Event{Kind: ledger.EventSpawn, Tab: "t1"},
		ledger.Event{Kind: ledger.EventSpawn, Tab: "t2"},
		ledger.Event{Kind: ledger.EventGone, Tab: "t2"},
		ledger.Event{Kind: ledger.EventSpawn, Tab: "t3"},
	)

	stdout, stderr, code := runSplit(t, "run", "done")
	require.Equal(t, 1, code)
	require.Empty(t, stdout)
	require.Equal(t, "ele: run "+runTestID+" has live tabs: t1, t3; close them, or ele run abort\n", stderr)
	require.True(t, foldRun(t, directory).Live())

	for _, tab := range []string{"t1", "t3"} {
		require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventClosed, Tab: tab}))
	}
	t.Run("refused in a run tab", func(t *testing.T) {
		t.Setenv("ELE_RUN", runTestID)
		t.Setenv("ELE_RUN_TAB", "t1")
		_, stderr, code = runSplit(t, "run", "done")
		require.Equal(t, 1, code)
		require.Equal(t, "ele: run done is the coordinator's; a tab reports and asks\n", stderr)
		require.True(t, foldRun(t, directory).Live())
		require.NoFileExists(t, filepath.Join(directory, "ended"))
	})

	stdout, stderr, code = runSplit(t, "run", "done")
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Run "+runTestID+" is done.\n", stdout)
	require.Equal(t, ledger.EventDone, foldRun(t, directory).Ended)
	require.FileExists(t, filepath.Join(directory, "ended"))
}

func TestRunHookEndRecordsTheTabClearedOrGoneByItsReason(t *testing.T) {
	tests := []struct {
		event  ledger.Event
		name   string
		reason string
		state  string
	}{
		{event: ledger.Event{Kind: ledger.EventCleared, Tab: "t1"}, name: "a clear", reason: "clear", state: ledger.TabCleared},
		{event: ledger.Event{Kind: ledger.EventGone, Reason: "logout", Tab: "t1"}, name: "a logout", reason: "logout", state: ledger.TabGone},
		{event: ledger.Event{Kind: ledger.EventGone, Reason: "other", Tab: "t1"}, name: "a window closed", reason: "other", state: ledger.TabGone},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory := seedTab(t)
			inRunTab(t, "t1", "s1")

			stdout, stderr, code := callHook(t, "end", `{"session_id":"s1","reason":"`+test.reason+`"}`)

			require.Equal(t, 0, code, stderr)
			require.Empty(t, stdout+stderr)
			events, err := ledger.Read(directory)
			require.NoError(t, err)
			test.event.At = runStart
			require.Equal(t, test.event, events[len(events)-1])
			require.Equal(t, test.state, ledger.Fold(events).Tabs[0].State)
		})
	}
}

func TestRunHookPermissionNamesTheCallItWaitsOn(t *testing.T) {
	directory := seedTab(t)
	request := func(input string) {
		t.Helper()
		inRunTab(t, "t1", "s1")
		stdout, stderr, code := callHook(t, "permission-request", `{"session_id":"s1","hook_event_name":"PermissionRequest",`+input+`}`)
		require.Equal(t, 0, code, stderr)
		require.Empty(t, stdout+stderr, "a hook that prints nothing leaves the dialog to the user")
	}
	notify := func() string {
		t.Helper()
		inRunTab(t, "t1", "s1")
		_, stderr, code := callHook(t, "permission", `{"session_id":"s1","notification_type":"permission_prompt","message":"Claude needs your permission"}`)
		require.Equal(t, 0, code, stderr)
		t.Setenv("ELE_RUN_TAB", "")
		stdout, _, _ := shortWait(t, "--for", "20ms")
		return stdout
	}

	request(`"tool_name":"Bash","tool_input":{"command":"git push origin main","description":"Push the branch"}`)
	t.Setenv("ELE_RUN_TAB", "")
	stdout, stderr, code := shortWait(t, "--for", "20ms")
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Nothing new in 20ms.\n", stdout, "a dialog answered before its Notification wakes nobody")

	require.Equal(t, "permission: t1 waits on a permission prompt: Bash: git push origin main\n", waitLines(notify()))
	status, _, _ := runSplit(t, "run", "status")
	require.Contains(t, status, "- t1 gateway/checkout-flow add-endpoint: permission (Bash: git push origin main), peer ele-"+runTestID+"-t1\n")
	tabView, _, _ := runSplit(t, "run", "status", "--tab", "t1")
	require.Contains(t, tabView, "gateway/checkout-flow add-endpoint, permission (Bash: git push origin main), peer ")

	request(`"tool_name":"Write","tool_input":{"content":"TOKEN=ghp_abcdefghijklmnopqrstuvwxyz0123456789AB","file_path":"/w/gateway/.env"}`)
	require.Equal(t, "permission: t1 waits on a permission prompt: Write: /w/gateway/.env\n", waitLines(notify()), "a write names its path, not its content")

	request(`"tool_name":"Bash","tool_input":{"command":"curl -H 'Authorization: token ghp_abcdefghijklmnopqrstuvwxyz0123456789AB' https://api.github.com/` + strings.Repeat("a", 400) + `"}`)
	notify()
	asks := foldRun(t, directory).Tabs[0].Asks
	require.Equal(t, "Bash: curl -H 'Authorization: token [redacted:github]' https://api.github.com/"+strings.Repeat("a", 300-len("curl -H 'Authorization: token [redacted:github]' https://api.github.com/"))+"…", asks, "a command is stored redacted and cut")

	request(`"tool_name":"mcp__docker__run","tool_input":{"command":["ls","-la"]}`)
	require.Equal(t, `permission: t1 waits on a permission prompt: mcp__docker__run: {"command":["ls","-la"]}`+"\n", waitLines(notify()), "a tool's command of another type than the guards read is still recorded")

	inRunTab(t, "t1", "s1")
	_, stderr, code = callHook(t, "prompt", `{"session_id":"s1","prompt":"Go on."}`)
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "permission: t1 waits on a permission prompt: Claude needs your permission\n", waitLines(notify()), "a call recorded in an earlier turn is not this dialog's")
}

func TestRunHookPermissionRecordsOnlyAPermissionPrompt(t *testing.T) {
	directory := seedTab(t)
	inRunTab(t, "t1", "s1")

	stdout, stderr, code := callHook(t, "permission", `{"session_id":"s1","notification_type":"idle_prompt","message":"Claude is waiting for your input"}`)
	require.Equal(t, 0, code, stderr)
	require.Empty(t, stdout+stderr)
	require.Equal(t, ledger.TabWorking, foldRun(t, directory).Tabs[0].State, "an idle prompt's notification is no permission wait")

	stdout, stderr, code = callHook(t, "permission", `{"session_id":"s1","notification_type":"permission_prompt","message":"Claude needs your permission\nto use Bash"}`)
	require.Equal(t, 0, code, stderr)
	require.Empty(t, stdout+stderr)
	events, err := ledger.Read(directory)
	require.NoError(t, err)
	require.Equal(t, ledger.Event{At: runStart, Kind: ledger.EventPermission, Tab: "t1", Text: "Claude needs your permission to use Bash"}, events[len(events)-1])
	require.Equal(t, ledger.TabPermission, ledger.Fold(events).Tabs[0].State)
}

func TestRunHookPromptDeliversAnAnswerOnce(t *testing.T) {
	directory := seedTab(t,
		ledger.Event{ID: "q1", Kind: ledger.EventQuestion, Tab: "t1", Text: "Tea?"},
		ledger.Event{ID: "q2", Kind: ledger.EventQuestion, Tab: "t1", Text: "Which route?"},
		ledger.Event{Kind: ledger.EventSpawn, Tab: "t2"},
		ledger.Event{ID: "q3", Kind: ledger.EventQuestion, Tab: "t2", Text: "Another tab's?"},
		ledger.Event{Answer: "Yes", By: "user", ID: "q3", Kind: ledger.EventAnswer},
		ledger.Event{ID: "q4", Kind: ledger.EventQuestion, Tab: "t1", Text: "Sugar?"},
		ledger.Event{Answer: "None", By: "user", ID: "q4", Kind: ledger.EventAnswer},
	)
	output, code := runCommand(t, "run", "answer", "q1", "Tea (Recommended)")
	require.Equal(t, 0, code, output)
	inRunTab(t, "t1", "s1")
	prompt := `{"session_id":"s1","prompt":"An answer is recorded for you; it is in this prompt's context."}`

	stdout, stderr, code := callHook(t, "prompt", prompt)
	require.Equal(t, 0, code, stderr)
	require.Empty(t, stderr)
	require.Equal(t, `{"hookSpecificOutput":{"additionalContext":"From the coordinator of run `+runTestID+`:\n- q1 \"Tea?\": Tea (Recommended) (answered by user)\n- q4 \"Sugar?\": None (answered by user)","hookEventName":"UserPromptSubmit"}}`+"\n", stdout, "every answer the tab awaits, and neither an open question nor another tab's answer")
	state := foldRun(t, directory)
	require.Equal(t, []bool{true, false, false, true}, []bool{state.Questions[0].Delivered, state.Questions[1].Delivered, state.Questions[2].Delivered, state.Questions[3].Delivered})
	status, _, _ := runSplit(t, "run", "status")
	require.Contains(t, status, "- q1 t1: Tea? (answered by user: Tea (Recommended))\n- q2 t1: Which route? (open)\n- q3 t2: Another tab's? (answered by user: Yes, undelivered)\n- q4 t1: Sugar? (answered by user: None)\n")
	require.Contains(t, status, "- t1 gateway/checkout-flow add-endpoint: working, peer ele-"+runTestID+"-t1, q2 open\n- t2  : spawned, peer \nQuestions:\n", "a tab's line names its own questions still open")

	stdout, stderr, code = callHook(t, "prompt", prompt)
	require.Equal(t, 0, code, stderr)
	require.Empty(t, stdout+stderr, "an answer is delivered once")
	events, err := ledger.Read(directory)
	require.NoError(t, err)
	kinds := map[string]int{}
	for _, event := range events {
		kinds[event.Kind]++
	}
	require.Equal(t, 2, kinds[ledger.EventPrompt])
	require.Equal(t, 2, kinds[ledger.EventDelivered])
}

func TestRunHookQuestionRecordsItAndRefusesTheDialog(t *testing.T) {
	directory := seedTab(t, ledger.Event{Kind: ledger.EventSpawn, Tab: "t2"}, ledger.Event{Kind: ledger.EventBind, Session: "s2", Tab: "t2"})
	inRunTab(t, "t1", "s1")
	deny := func(ids string) string {
		return `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"ele run: sent to the coordinator as ` + ids + `; the coordinator asks the user, and no dialog opens in a run tab. Do not ask again: end your turn, and the answer arrives as your next prompt."}}` + "\n"
	}
	tea := `{"question":"Tea?","header":"Drink","options":[{"label":"Tea (Recommended)"},{"label":"Coffee"}]}`

	stdout, stderr, code := callHook(t, "question", `{"session_id":"s1","tool_input":{"questions":[`+tea+`]}}`)
	require.Equal(t, 0, code, stderr)
	require.Empty(t, stderr)
	require.Equal(t, deny("q1"), stdout)
	asked := ledger.Question{At: runStart, Header: "Drink", ID: "q1", Options: []ledger.Option{{Label: "Tea (Recommended)"}, {Label: "Coffee"}}, Recommended: "Tea (Recommended)", Tab: "t1", Text: "Tea?"}
	require.Equal(t, []ledger.Question{asked}, foldRun(t, directory).Questions)
	status, _, statusCode := runSplit(t, "run", "status")
	require.Equal(t, 0, statusCode)
	require.Contains(t, status, "- t1 gateway/checkout-flow add-endpoint: working, peer ele-"+runTestID+"-t1, q1 open\n")
	require.Contains(t, status, "\nQuestions:\n- q1 t1: Tea? (open)\n")

	stdout, stderr, code = callHook(t, "question", `{"session_id":"s1","tool_input":{"questions":[`+tea+`,{"question":"Which\n route?","header":"Route","multiSelect":true,"options":[{"label":"/orders","description":"The old one."},{"label":"/v2/orders (Recommended)"}]},{"question":"Anything else?"}]}}`)
	require.Equal(t, 0, code, stderr)
	require.Equal(t, deny("q1, q2, q3"), stdout, "a question the tab still has unanswered keeps its id")
	require.Equal(t, []ledger.Question{
		asked,
		{At: runStart, Header: "Route", ID: "q2", MultiSelect: true, Options: []ledger.Option{{Description: "The old one.", Label: "/orders"}, {Label: "/v2/orders (Recommended)"}}, Tab: "t1", Text: "Which route?"},
		{At: runStart, ID: "q3", Tab: "t1", Text: "Anything else?"},
	}, foldRun(t, directory).Questions, "only a first option marked recommended is the recommended one")
	tabView, _, tabCode := runSplit(t, "run", "status", "--tab", "t1")
	require.Equal(t, 0, tabCode)
	require.Contains(t, tabView, "  header: Route\n  multi-select: the user may pick several\n  option: /orders\n", "the coordinator asks it as the tab did")
	require.Equal(t, 1, strings.Count(tabView, "multi-select"), "a single-select question says nothing")

	inRunTab(t, "t2", "s2")
	stdout, _, _ = callHook(t, "question", `{"session_id":"s2","tool_input":{"questions":[`+tea+`]}}`)
	require.Equal(t, deny("q4"), stdout, "another tab's question of the same words is its own")
	require.NoError(t, ledger.Append(directory, ledger.Event{Answer: "Coffee", By: "user", ID: "q1", Kind: ledger.EventAnswer}))
	inRunTab(t, "t1", "s1")
	stdout, _, _ = callHook(t, "question", `{"session_id":"s1","tool_input":{"questions":[`+tea+`]}}`)
	require.Equal(t, deny("q5"), stdout, "asked again once answered, it is a new question")

	stdout, stderr, code = callHook(t, "question", `{"session_id":"s1","tool_input":{}}`)
	require.Equal(t, 1, code, "the entry turns a failure into exit 2, which refuses the dialog")
	require.Empty(t, stdout)
	require.Equal(t, "ele: run hook question: the hook's input names no question\n", stderr)
	require.Len(t, foldRun(t, directory).Questions, 5)
}

func TestRunHookQuestionRefusesACommitQuestionNotOpeningWithItsItem(t *testing.T) {
	directory := seedTab(t)
	inRunTab(t, "t1", "s1")
	commit := func(text string) string {
		return `{"question":"` + text + `","header":"Commit","options":[{"label":"Commit (Recommended)"},{"label":"Hold"}]}`
	}
	tea := `{"question":"Tea?","header":"Drink","options":[{"label":"Tea (Recommended)"},{"label":"Coffee"}]}`
	refused := `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"ele run: a commit question opens \"Commit add-endpoint:\", with the item's name alone, as ele run commit reads it; ask it again opening that way, or open a question that is not this item's commit question with a word other than Commit. Nothing was recorded."}}` + "\n"

	for _, text := range []string{"\\n  Commit .documentation/plans/checkout-flow.md add-endpoint: led by space", "Commit .documentation/plans/checkout-flow.md add-endpoint: progress line only", "Commit add-endpoint progress line only", "Commit add-endpoints: the tick"} {
		stdout, stderr, code := callHook(t, "question", `{"session_id":"s1","tool_input":{"questions":[`+tea+`,`+commit(text)+`]}}`)
		require.Equal(t, 0, code, stderr)
		require.Equal(t, refused, stdout, text)
		require.Empty(t, foldRun(t, directory).Questions, "a call holding a malformed commit question records none of its questions")
	}

	stdout, stderr, code := callHook(t, "question", `{"session_id":"s1","tool_input":{"questions":[`+commit("Commit add-endpoint: the tick and its line")+`]}}`)
	require.Equal(t, 0, code, stderr)
	require.Contains(t, stdout, "sent to the coordinator as q1")
	require.Len(t, foldRun(t, directory).Questions, 1)
	stdout, _, _ = callHook(t, "question", `{"session_id":"s1","tool_input":{"questions":[{"question":"Commits so far look fine?"}]}}`)
	require.Contains(t, stdout, "sent to the coordinator as q2", "a question opening with another word than Commit and a space is no commit question")
}

func TestRunHookQuestionsAskedAtOnceTakeTheirOwnIds(t *testing.T) {
	if home := os.Getenv(askHelperHome); home != "" {
		t.Setenv("ELE_HOME", home)
		inRunTab(t, "t1", "s1")
		name := strconv.Itoa(os.Getpid())
		require.NoError(t, os.WriteFile(filepath.Join(os.Getenv(askHelperReady), name), nil, 0o600))
		for n := range askHelperTimes {
			_, stderr, code := callHook(t, "question", fmt.Sprintf(`{"session_id":"s1","tool_input":{"questions":[{"question":"Does %s ask a %dth time?"}]}}`, name, n))
			require.Equal(t, 0, code, stderr)
		}
		return
	}
	directory := seedTab(t)
	unlock, err := ledger.Lock(directory)
	require.NoError(t, err)
	held := true
	release := func() {
		if held {
			held = false
			unlock()
		}
	}
	ready := t.TempDir()
	var helpers []*exec.Cmd
	var outputs []*bytes.Buffer
	// Before the temp directories go: a helper left blocked on the lock would write into a removed one.
	t.Cleanup(func() {
		release()
		for at, helper := range helpers {
			_ = helper.Wait()
			if t.Failed() {
				t.Logf("helper %d printed:\n%s", at, outputs[at])
			}
		}
	})
	for range 2 {
		helper := exec.Command(os.Args[0], "-test.run=^TestRunHookQuestionsAskedAtOnceTakeTheirOwnIds$")
		helper.Env = append(os.Environ(), askHelperHome+"="+os.Getenv("ELE_HOME"), askHelperReady+"="+ready)
		outputs = append(outputs, &bytes.Buffer{})
		helper.Stdout, helper.Stderr = outputs[len(outputs)-1], outputs[len(outputs)-1]
		require.NoError(t, helper.Start())
		helpers = append(helpers, helper)
	}
	require.Eventually(t, func() bool {
		marks, readErr := os.ReadDir(ready)
		return readErr == nil && len(marks) == len(helpers)
	}, 30*time.Second, 10*time.Millisecond)
	time.Sleep(200 * time.Millisecond)
	require.Empty(t, foldRun(t, directory).Questions, "a question took its id while another caller held the run's lock")
	release()
	for at, helper := range helpers {
		require.NoError(t, helper.Wait(), outputs[at])
	}

	ids := map[string]bool{}
	for _, question := range foldRun(t, directory).Questions {
		ids[question.ID] = true
	}
	require.Len(t, ids, 2*askHelperTimes, "two questions given one id would leave one of them unread")
}

func TestRunHookStartBindsAClearedTabsSuccessor(t *testing.T) {
	step := successorStep
	t.Cleanup(func() { successorStep = step })
	successorStep = time.Millisecond
	fresh := func(t *testing.T, events ...ledger.Event) string {
		t.Helper()
		root := runHome(t)
		inRunTab(t, "t1", "")
		return seedRun(t, runTestID, append([]ledger.Event{{Kind: ledger.EventStart, Ref: runRef, Root: root, Spec: specPath}, {Kind: ledger.EventSpawn, Tab: "t1"}}, events...)...)
	}
	hook := func(t *testing.T, name string, input string) {
		t.Helper()
		stdout, stderr, code := callHook(t, name, input)
		require.Equal(t, 0, code, stderr)
		require.Empty(t, stdout+stderr)
	}
	bound := ledger.Event{Kind: ledger.EventBind, Session: "s1", Tab: "t1"}

	directory := fresh(t)
	hook(t, "start", `{"session_id":"s1","source":"startup"}`)
	tab := foldRun(t, directory).Tabs[0]
	require.Equal(t, []string{"s1", ledger.TabWorking}, []string{tab.Session, tab.State})
	hook(t, "end", `{"session_id":"s1","reason":"clear"}`)
	tab = foldRun(t, directory).Tabs[0]
	require.Equal(t, ledger.TabCleared, tab.State)
	require.True(t, tab.Live())
	hook(t, "start", `{"session_id":"s2","source":"clear"}`)
	tab = foldRun(t, directory).Tabs[0]
	require.Equal(t, []string{"s2", ledger.TabWorking}, []string{tab.Session, tab.State}, "the successor is bound and the tab is not gone")
	hook(t, "stop", `{"session_id":"s1","stop_hook_active":true}`)
	require.Equal(t, ledger.TabWorking, foldRun(t, directory).Tabs[0].State, "the cleared session's hooks are the tab's no longer")
	hook(t, "stop", `{"session_id":"s2","stop_hook_active":true}`)
	require.Equal(t, ledger.TabStopped, foldRun(t, directory).Tabs[0].State)

	tests := []struct {
		events []ledger.Event
		input  string
		name   string
	}{
		{input: `{"session_id":"s2","source":"clear"}`, name: "a clear in a tab never bound"},
		{events: []ledger.Event{bound}, input: `{"session_id":"s2","source":"clear"}`, name: "a clear in a tab whose session did not end"},
		{events: []ledger.Event{bound}, input: `{"session_id":"s1","source":"compact"}`, name: "a compaction"},
		{events: []ledger.Event{bound, {Kind: ledger.EventCleared, Tab: "t1"}}, input: `{"session_id":"s2","source":"startup"}`, name: "a startup in a cleared tab"},
		{events: []ledger.Event{bound}, input: `{"session_id":"nested","source":"startup"}`, name: "a startup in a tab already bound"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory := fresh(t, test.events...)
			before, err := ledger.Read(directory)
			require.NoError(t, err)

			hook(t, "start", test.input)

			after, err := ledger.Read(directory)
			require.NoError(t, err)
			require.Equal(t, before, after, "it binds nothing")
		})
	}

	t.Run("a clear recorded after its successor started", func(t *testing.T) {
		successorStep = 20 * time.Millisecond
		directory := fresh(t, bound)
		recorded := make(chan error, 1)
		go func() {
			time.Sleep(50 * time.Millisecond)
			recorded <- ledger.Append(directory, ledger.Event{Kind: ledger.EventCleared, Tab: "t1"})
		}()

		hook(t, "start", `{"session_id":"s2","source":"clear"}`)

		require.NoError(t, <-recorded)
		tab := foldRun(t, directory).Tabs[0]
		require.Equal(t, []string{"s2", ledger.TabWorking}, []string{tab.Session, tab.State})
	})
}

func TestRunHookStartWaitsForATabNotYetSpawned(t *testing.T) {
	step := successorStep
	t.Cleanup(func() { successorStep = step })
	successorStep = 20 * time.Millisecond
	root := runHome(t)
	inRunTab(t, "t1", "")
	directory := seedRun(t, runTestID, ledger.Event{Kind: ledger.EventStart, Ref: runRef, Root: root, Spec: specPath})
	recorded := make(chan error, 1)
	go func() {
		time.Sleep(50 * time.Millisecond)
		recorded <- ledger.Append(directory, ledger.Event{Kind: ledger.EventSpawn, Tab: "t1", Writes: true})
	}()

	stdout, stderr, code := callHook(t, "start", `{"session_id":"s1","source":"startup","transcript_path":"/p/s1.jsonl"}`)

	require.Equal(t, 0, code, stderr)
	require.Empty(t, stdout+stderr)
	require.NoError(t, <-recorded)
	tab := foldRun(t, directory).Tabs[0]
	require.Equal(t, []string{"s1", ledger.TabWorking}, []string{tab.Session, tab.State}, "a session that starts before its spawn is recorded is still bound")
	require.Equal(t, "/p/s1.jsonl", tab.Transcript, "its bind names the transcript, read for whether a quiet turn is alive")

	t.Setenv("ELE_RUN_TAB", "t2")
	started := time.Now()
	stdout, stderr, code = callHook(t, "start", `{"session_id":"s2","source":"startup"}`)
	require.Equal(t, 0, code, stderr)
	require.Empty(t, stdout+stderr)
	require.GreaterOrEqual(t, time.Since(started), successorSteps*successorStep, "a tab never spawned is waited for and then left")
	require.Len(t, foldRun(t, directory).Tabs, 1)
}

func TestRunHookStopRefusesAReadOnlyTabOnceWithAVerdictOwed(t *testing.T) {
	verdict := func(ref string) ledger.Event {
		return ledger.Event{Kind: ledger.EventAligned, Plan: ref, Tab: "t2", Verdict: ledger.VerdictHolds}
	}
	tests := []struct {
		events     []ledger.Event
		name       string
		refused    string
		transcript string
	}{
		{events: []ledger.Event{verdict("gateway/checkout-flow"), verdict("notes/order-page")}, name: "a verdict on each of its plans"},
		{events: []ledger.Event{verdict("gateway/checkout-flow"), {Kind: ledger.EventRefused, Tab: "t2"}}, name: "a verdict owed by a tab already refused"},
		{events: []ledger.Event{verdict("gateway/checkout-flow")}, name: "a verdict still owed on one plan", refused: "notes/order-page"},
		{name: "no verdict at all", refused: "gateway/checkout-flow, notes/order-page"},
		{name: "no verdict at all, its own agent still out", transcript: backgroundAgentLaunch + "\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory := seedTab(t, append([]ledger.Event{
				{Item: "alignment", Kind: ledger.EventSpawn, Plans: []string{"gateway/checkout-flow", "notes/order-page"}, Tab: "t2"},
				{Kind: ledger.EventBind, Session: "s2", Tab: "t2"},
			}, test.events...)...)
			inRunTab(t, "t2", "s2")
			path := "/p/s2.jsonl"
			if test.transcript != "" {
				path = filepath.Join(t.TempDir(), "s2.jsonl")
				writeFile(t, path, test.transcript)
			}

			stdout, stderr, code := callHook(t, "stop", `{"session_id":"s2","stop_hook_active":false,"transcript_path":"`+path+`"}`)

			require.Equal(t, 0, code, stderr)
			tab := foldRun(t, directory).Tab("t2")
			if test.refused == "" {
				require.Empty(t, stdout, "a read-only tab reports nothing, so no report is asked of it")
				require.Equal(t, ledger.TabStopped, tab.State)
				return
			}
			require.Equal(t, `{"hookSpecificOutput":{"additionalContext":"ele run: t2 has no verdict on `+test.refused+
				` and no open question. For each plan named, run ele run aligned <plan> holds, or ele run aligned <plan> misaligned -- <finding>; then stop.","hookEventName":"Stop"}}`+"\n", stdout)
			require.True(t, tab.Refused)
			require.Equal(t, ledger.TabWorking, tab.State)
		})
	}
}

func TestRunHookStopRefusesOnceWithNeitherReportNorQuestion(t *testing.T) {
	question := ledger.Event{ID: "q1", Kind: ledger.EventQuestion, Tab: "t1", Text: "Tea?"}
	answer := ledger.Event{Answer: "Tea", By: "user", ID: "q1", Kind: ledger.EventAnswer}
	tests := []struct {
		active     string
		events     []ledger.Event
		name       string
		refused    bool
		transcript string
	}{
		{active: "true", name: "a continuation"},
		{active: `"true"`, name: "a continuation told as a string"},
		{active: "false", name: "a first stop with neither", refused: true},
		{active: "false", name: "a first stop with neither, its agent handed back", refused: true, transcript: backgroundAgentLaunch + "\n" + `{"type":"queue-operation","operation":"enqueue","content":"<task-notification>\n<task-id>a1b2c3</task-id>\n<status>completed</status>\n</task-notification>"}` + "\n"},
		{active: "false", name: "a first stop with neither, its own agent still out", transcript: backgroundAgentLaunch + "\n"},
		{active: "false", name: "a first stop with neither, its own command still out", transcript: backgroundCommandLaunch + "\n"},
		{name: "a stop that does not say whether it continues", refused: true},
		{active: "false", events: []ledger.Event{{Kind: ledger.EventRefused, Tab: "t1"}}, name: "a tab already refused"},
		{active: "false", events: []ledger.Event{question, answer, {ID: "q1", Kind: ledger.EventDelivered, Tab: "t1"}}, name: "a tab given its answer, with no report", refused: true},
		{active: "false", events: []ledger.Event{{Kind: ledger.EventReport, Tab: "t1", Text: "Added the endpoint."}}, name: "a tab that reported"},
		{active: "false", events: []ledger.Event{question}, name: "a tab with a question awaiting its answer"},
		{active: "false", events: []ledger.Event{question, answer}, name: "a tab with an answer not yet delivered"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory := seedTab(t, test.events...)
			inRunTab(t, "t1", "s1")

			active := `"stop_hook_active":` + test.active + `,`
			if test.active == "" {
				active = ""
			}
			path := "/p/s1.jsonl"
			if test.transcript != "" {
				path = filepath.Join(t.TempDir(), "s1.jsonl")
				writeFile(t, path, test.transcript)
			}
			stdout, stderr, code := callHook(t, "stop", `{"session_id":"s1",`+active+`"transcript_path":"`+path+`"}`)

			require.Equal(t, 0, code, stderr)
			require.Empty(t, stderr)
			events, err := ledger.Read(directory)
			require.NoError(t, err)
			tab := ledger.Fold(events).Tabs[0]
			if !test.refused {
				require.Empty(t, stdout)
				require.Equal(t, ledger.Event{At: runStart, Kind: ledger.EventStop, Tab: "t1", Transcript: path}, events[len(events)-1])
				require.Equal(t, ledger.TabStopped, tab.State)
				return
			}
			require.Equal(t, `{"hookSpecificOutput":{"additionalContext":"ele run: add-endpoint has neither a report nor an open question. Run ele run report with what was done, the decisions taken and any keep lines, or ask what holds you; then stop.","hookEventName":"Stop"}}`+"\n", stdout)
			require.Equal(t, ledger.Event{At: runStart, Kind: ledger.EventRefused, Tab: "t1"}, events[len(events)-1])
			require.Equal(t, ledger.TabWorking, tab.State)
			require.True(t, tab.Refused)
		})
	}
}

func TestRunHooksAreSilentOutsideALiveTab(t *testing.T) {
	tests := []struct {
		environment map[string]string
		input       string
		name        string
	}{
		{environment: map[string]string{"ELE_RUN_TAB": "t2"}, name: "a gone tab"},
		{environment: map[string]string{"ELE_RUN": "order-20261211-7"}, name: "a run that is unknown"},
		{environment: map[string]string{"ELE_RUN_TAB": "t9"}, name: "a tab that is unknown"},
		{environment: map[string]string{"ELE_RUN_TAB": "t3"}, input: `{"stop_hook_active":false}`, name: "an input naming no session, in a tab not yet bound"},
		{environment: map[string]string{"ELE_RUN": ""}, name: "outside a run, in its checkout"},
		{environment: map[string]string{"ELE_RUN_TAB": ""}, input: "not JSON", name: "with no tab named, whatever the input"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory := seedTab(t, ledger.Event{Kind: ledger.EventSpawn, Tab: "t2"}, ledger.Event{Kind: ledger.EventBind, Session: "s1", Tab: "t2"}, ledger.Event{Kind: ledger.EventGone, Tab: "t2"}, ledger.Event{Kind: ledger.EventSpawn, Tab: "t3"})
			inRunTab(t, "t1", "s1")
			for name, value := range test.environment {
				t.Setenv(name, value)
			}
			before, err := ledger.Read(directory)
			require.NoError(t, err)

			stdout, stderr, code := callHook(t, "stop", cmp.Or(test.input, `{"session_id":"s1","stop_hook_active":true}`))

			require.Equal(t, 0, code)
			require.Empty(t, stdout+stderr)
			after, err := ledger.Read(directory)
			require.NoError(t, err)
			require.Equal(t, before, after)
			require.NoDirExists(t, filepath.Join(directory, "tabs"))
		})
	}
}

func TestRunHooksIgnoreANestedSession(t *testing.T) {
	tests := []struct {
		input string
		name  string
	}{
		{input: `{"session_id":"nested","reason":"other"}`, name: "end"},
		{input: `{"session_id":"nested","notification_type":"permission_prompt","message":"Claude needs your permission to use Bash"}`, name: "permission"},
		{input: `{"session_id":"nested","prompt":"Reply exactly: nested-ok"}`, name: "prompt"},
		{input: `{"session_id":"nested","tool_input":{"questions":[{"question":"Tea?","options":[{"label":"Tea"}]}]}}`, name: "question"},
		{input: `{"session_id":"nested","source":"startup"}`, name: "start"},
		{input: `{"session_id":"nested","stop_hook_active":false,"transcript_path":"/p/nested.jsonl"}`, name: "stop"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory := seedTab(t, ledger.Event{ID: "q1", Kind: ledger.EventQuestion, Tab: "t1", Text: "Tea?"}, ledger.Event{Answer: "Tea", By: "user", ID: "q1", Kind: ledger.EventAnswer})
			inRunTab(t, "t1", "nested")
			before, err := ledger.Read(directory)
			require.NoError(t, err)

			stdout, stderr, code := callHook(t, test.name, test.input)

			require.Equal(t, 0, code)
			require.Empty(t, stdout+stderr)
			after, err := ledger.Read(directory)
			require.NoError(t, err)
			require.Equal(t, before, after, "the tab is bound to s1")
			require.True(t, ledger.Alive(directory, "t1").Equal(runStart), "the hook ran in the tab all the same")
		})
	}
}

func TestRunHooksReadOnlyAHooksJSON(t *testing.T) {
	seedTab(t)
	inRunTab(t, "t1", "s1")
	terminal, err := os.Open(os.DevNull)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, terminal.Close()) })
	events := map[string]string{"bash": "PreToolUse", "edit": "PreToolUse", "end": "SessionEnd", "permission": "Notification", "permission-request": "PermissionRequest", "prompt": "UserPromptSubmit", "question": "PreToolUse", "start": "SessionStart", "stop": "Stop"}
	require.Len(t, runHooks, len(events))
	for name, event := range events {
		var stdout, stderr bytes.Buffer
		code := runsCommand(context.Background(), []string{"hook", name}, terminal, &stdout, &stderr)
		require.Equal(t, 1, code, name)
		require.Empty(t, stdout.String(), name)
		require.Equal(t, "ele: run hook "+name+" reads a "+event+" hook's JSON on stdin\n", stderr.String())

		_, failure, code := callHook(t, name, "not JSON")
		require.Equal(t, 1, code, name)
		require.Equal(t, "ele: run hook "+name+": the hook's input is not JSON\n", failure)
	}

	for _, name := range []string{"bash", "edit", "permission-request", "question"} {
		_, failure, code := callHook(t, name, `{"session_id":"s1","tool_name":"Bash","tool_input":"git push"}`)
		require.Equal(t, 1, code, "%s: a tool input of another shape fails, which a guard's entry turns into a refusal", name)
		require.Contains(t, failure, "ele: run hook "+name+": the hook's tool_input is not", name)
	}

	_, stderr, code := callHook(t, "read", `{}`)
	require.Equal(t, 2, code)
	require.Contains(t, stderr, "ele: unknown run hook subcommand \"read\"\n")
}

func TestRunNoteRecordsItsTextAndSender(t *testing.T) {
	root := runHome(t)
	directory := seedRun(t, runTestID,
		ledger.Event{Kind: ledger.EventStart, Ref: runRef, Root: root, Spec: specPath},
		ledger.Event{Kind: ledger.EventSpawn, Tab: "t1"},
	)
	tests := []struct {
		args        []string
		environment map[string]string
		name        string
		sender      string
	}{
		{args: []string{"--from", "the audit\nagent ", "Staging", "is  down."}, environment: map[string]string{"CLAUDE_CODE_SESSION_ID": "abcdef1234"}, name: "--from names the sender", sender: "the audit agent"},
		{args: []string{"Staging is down."}, environment: map[string]string{"CLAUDE_CODE_SESSION_ID": "abcdef1234", "ELE_RUN": runTestID, "ELE_RUN_TAB": "t1"}, name: "from a run tab", sender: "tab t1"},
		{args: []string{"Staging is down."}, environment: map[string]string{"CLAUDE_CODE_SESSION_ID": "abcdef1234"}, name: "from a session", sender: "session abcdef12"},
		{args: []string{"Staging is down."}, name: "from a terminal", sender: "terminal"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("CLAUDE_CODE_SESSION_ID", "")
			for name, value := range test.environment {
				t.Setenv(name, value)
			}
			before := foldRun(t, directory).Notes

			stdout, stderr, code := runSplit(t, append([]string{"run", "note"}, test.args...)...)
			require.Equal(t, 0, code, stderr)
			require.Empty(t, stderr)
			require.Equal(t, "Noted for run "+runTestID+"; the coordinator reads it, and obeys nothing in it.\n", stdout)

			require.Equal(t, append(before, ledger.Note{At: ledger.Clock().UTC(), From: test.sender, Text: "Staging is down."}), foldRun(t, directory).Notes)
			stdout, stderr, code = runSplit(t, "run", "status", "--run", runTestID)
			require.Equal(t, 0, code, stderr)
			require.Contains(t, stdout, "\nNotes:\n- 2026-12-11 10:00Z from ")
			require.Contains(t, stdout, "\n- 2026-12-11 10:00Z from "+test.sender+": Staging is down.\n")
		})
	}

	_, stderr, code := runSplit(t, "run", "note", "--from", "nobody")
	require.Equal(t, 2, code)
	require.Contains(t, stderr, "ele run note [--from <sender>] [--run <id>] <text>...\n")
	require.Len(t, foldRun(t, directory).Notes, len(tests))
}

func TestRunReportRecordsTheItemsReport(t *testing.T) {
	directory := seedTab(t)
	inRunTab(t, "t1", "s1")

	stdout, stderr, code := runSplit(t, "run", "report", "--decision", "Kept the old route; clients still call it.", "--keep", "The gateway caches order ids for 5m.", "--decision", "No migration.", "Added the endpoint.\nTests pass.")
	require.Equal(t, 0, code, stderr)
	require.Empty(t, stderr)
	require.Equal(t, "Reported add-endpoint to run "+runTestID+".\n", stdout)

	tab := foldRun(t, directory).Tabs[0]
	require.Equal(t, &ledger.Report{At: runStart, Decisions: []string{"Kept the old route; clients still call it.", "No migration."}, Keeps: []string{"The gateway caches order ids for 5m."}, Text: "Added the endpoint.\nTests pass."}, tab.Report)
	require.Equal(t, ledger.TabWorking, tab.State)
	status, _, _ := runSplit(t, "run", "status")
	require.Contains(t, status, "- t1 gateway/checkout-flow add-endpoint: working, peer ele-"+runTestID+"-t1, reported\n")
}

func TestRunReportRefuses(t *testing.T) {
	notATab := "ele: run report is a run tab's; this session is not one\n"
	tests := []struct {
		args        []string
		code        int
		environment map[string]string
		name        string
		stderr      string
	}{
		{args: []string{"Done."}, code: 1, environment: map[string]string{"ELE_RUN_TAB": "t2"}, name: "a gone tab", stderr: notATab},
		{args: []string{"Done."}, code: 1, environment: map[string]string{"ELE_RUN": "order-20261211-7"}, name: "a run that is unknown", stderr: "ele: no run order-20261211-7\n"},
		{args: []string{"--keep", "A line.", " "}, code: 2, name: "a summary of white space", stderr: "ele run report [--decision <text>]... [--keep <line>]... [--short] <summary>...\n"},
		{args: []string{"Done."}, code: 1, environment: map[string]string{"ELE_RUN_TAB": "t3", "CLAUDE_CODE_SESSION_ID": ""}, name: "a tab not yet bound, with no session", stderr: notATab},
		{args: []string{"Done."}, code: 1, environment: map[string]string{"ELE_RUN_TAB": "t9"}, name: "a tab the run does not have", stderr: notATab},
		{args: []string{"Done."}, code: 1, environment: map[string]string{"CLAUDE_CODE_SESSION_ID": "nested"}, name: "another session than the tab's", stderr: notATab},
		{args: []string{"Done."}, code: 1, environment: map[string]string{"ELE_RUN": ""}, name: "outside a run, in its checkout", stderr: notATab},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory := seedTab(t,
				ledger.Event{Kind: ledger.EventSpawn, Tab: "t2"}, ledger.Event{Kind: ledger.EventBind, Session: "s1", Tab: "t2"}, ledger.Event{Kind: ledger.EventGone, Tab: "t2"},
				ledger.Event{Kind: ledger.EventSpawn, Tab: "t3"},
			)
			inRunTab(t, "t1", "s1")
			for name, value := range test.environment {
				t.Setenv(name, value)
			}
			before, err := ledger.Read(directory)
			require.NoError(t, err)

			stdout, stderr, code := runSplit(t, append([]string{"run", "report"}, test.args...)...)

			require.Equal(t, test.code, code)
			require.Empty(t, stdout)
			if test.code == 1 {
				require.Equal(t, test.stderr, stderr)
			}
			require.Contains(t, stderr, test.stderr)
			after, err := ledger.Read(directory)
			require.NoError(t, err)
			require.Equal(t, before, after)
		})
	}

	t.Run("a run that has ended", func(t *testing.T) {
		seedTab(t, ledger.Event{Kind: ledger.EventGone, Reason: ledger.EventAbort, Tab: "t1"}, ledger.Event{Kind: ledger.EventAbort})
		inRunTab(t, "t1", "s1")
		_, stderr, code := runSplit(t, "run", "report", "Done.")
		require.Equal(t, 1, code)
		require.Equal(t, "ele: run "+runTestID+" has ended\n", stderr)
	})
}

func TestRunReportShortMarksTheItemShortOfDone(t *testing.T) {
	directory := seedTab(t)
	inRunTab(t, "t1", "s1")

	_, stderr, code := runSplit(t, "run", "report", "--short", "Added the endpoint; staging is next.")

	require.Equal(t, 0, code, stderr)
	require.Equal(t, &ledger.Report{At: runStart, Short: true, Text: "Added the endpoint; staging is next."}, foldRun(t, directory).Tabs[0].Report)
}

func TestRunStartRefuses(t *testing.T) {
	gateway, _ := specFixture(t)
	pinRunClock(t)
	writeFile(t, filepath.Join(gateway, "checkout-flow.md"), specGatewayPlan)
	root, rootErr := filepath.EvalSymlinks(gateway)
	require.NoError(t, rootErr)
	stray := filepath.Join(filepath.Dir(filepath.Dir(gateway)), "stray", "app")
	require.NoError(t, os.MkdirAll(filepath.Join(stray, ".git"), 0o700))
	writeFile(t, filepath.Join(stray, specPath), specReady)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "session-one")
	output, code := runCommand(t, "run", "start", specPath)
	require.Equal(t, 0, code, output)
	const notOneCommand = "ele: --launcher takes one command and its arguments, with no quoting and no other shell syntax, and no variable, ~ or glob, which nothing expands: env NAME=value <command> sets a variable, and a wrapper script carries an argument holding a space or a quote\n"
	tests := []struct {
		args        []string
		directory   string
		environment map[string]string
		name        string
		stderr      string
	}{
		{args: []string{specPath}, directory: stray, name: "a directory no owner covers", stderr: "ele: no owner in owner-map.json covers " + stray + " (project app); add a path rule or project entry, or pass --owner <name>\n"},
		{args: []string{"checkout-flow.md"}, name: "a file that is no spec", stderr: "ele: checkout-flow.md: invalid spec: kind \"plan\" is not spec\n"},
		{args: []string{"--launcher", "hclaude ;", specPath}, name: "a launcher ending in a separator", stderr: notOneCommand},
		{args: []string{"--launcher", "(hclaude)", specPath}, name: "a launcher in a subshell", stderr: notOneCommand},
		{args: []string{"--launcher", "hclaude --settings $HOME/s.json", specPath}, name: "a launcher naming a variable", stderr: notOneCommand},
		{args: []string{"--launcher", "cd /w && hclaude", specPath}, name: "a launcher of two commands", stderr: notOneCommand},
		{args: []string{"--launcher", "env CLAUDE_CONFIG_DIR=~/p claude", specPath}, name: "a launcher opening a path with ~", stderr: notOneCommand},
		{args: []string{"--launcher", "CLAUDE_CONFIG_DIR=/p claude", specPath}, name: "a launcher opening with an assignment", stderr: notOneCommand},
		{args: []string{"--launcher", "hclaude", specPath}, name: "a launcher other than the live run's", stderr: "ele: run " + runTestID + " was started with launcher claude\n"},
		{args: []string{"--launcher", "hclaude &", specPath}, name: "a launcher sent to the background", stderr: notOneCommand},
		{args: []string{"--launcher", "hclaude < in", specPath}, name: "a launcher that reads a file", stderr: notOneCommand},
		{args: []string{"--launcher", "hclaude > log", specPath}, name: "a launcher that redirects", stderr: notOneCommand},
		{args: []string{"--launcher", "hclaude --model `pick`", specPath}, name: "a launcher that substitutes a command", stderr: notOneCommand},
		{args: []string{"--launcher", "hclaude 'x", specPath}, name: "a launcher the shell scan cannot read", stderr: notOneCommand},
		{args: []string{"--launcher", "hclaude --append-system-prompt 'be brief'", specPath}, name: "a launcher with a quoted argument", stderr: notOneCommand},
		{args: []string{"../outside.md"}, name: "a path outside the checkout", stderr: "ele: ../outside.md is outside the project at " + root + "\n"},
		{args: []string{"--launcher", " ", specPath}, name: "an empty launcher", stderr: notOneCommand},
		{args: []string{"--launcher", `""`, specPath}, name: "an empty quoted launcher", stderr: notOneCommand},
		{args: []string{specPath}, environment: map[string]string{"ELE_RUN": runTestID}, name: "in a run tab", stderr: "ele: a run tab starts no run\n"},
		{args: []string{specPath}, environment: map[string]string{"CLAUDE_CODE_SESSION_ID": ""}, name: "outside a session", stderr: "ele: CLAUDE_CODE_SESSION_ID is unset\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("CLAUDE_CODE_SESSION_ID", "session-two")
			for name, value := range test.environment {
				t.Setenv(name, value)
			}
			if test.directory != "" {
				t.Chdir(test.directory)
			}

			stdout, stderr, code := runSplit(t, append([]string{"run", "start"}, test.args...)...)

			require.Equal(t, 1, code)
			require.Empty(t, stdout)
			require.Equal(t, test.stderr, stderr)
			ids, err := ledger.List(os.Getenv("ELE_HOME"))
			require.NoError(t, err)
			require.Equal(t, []string{runTestID}, ids)
			require.Equal(t, []ledger.Coordinator{{Session: "session-one"}}, foldRun(t, ledger.Directory(os.Getenv("ELE_HOME"), runTestID)).Coordinators)
		})
	}
}

func TestRunStartRefusesANewRunUnderAProfileUntilALauncherIsNamed(t *testing.T) {
	specFixture(t)
	pinRunClock(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "session-one")
	t.Setenv("CLAUDE_CONFIG_DIR", "/p/work")

	stdout, stderr, code := runSplit(t, "run", "start", specPath)

	require.Equal(t, 1, code)
	require.Empty(t, stdout)
	require.Equal(t, "ele: CLAUDE_CONFIG_DIR is set, and no tab of the run is given it: pass --launcher \"env CLAUDE_CONFIG_DIR=/p/work claude\" for this profile's, a wrapper script where the directory holds a space, or --launcher claude for the login shell's\n", stderr)
	ids, err := ledger.List(os.Getenv("ELE_HOME"))
	require.NoError(t, err)
	require.Empty(t, ids)

	for _, launcher := range []string{"claude", "env CLAUDE_CONFIG_DIR=/p/work claude"} {
		_, stderr, code = runSplit(t, "run", "start", "--launcher", launcher, specPath)
		require.Equal(t, 0, code, stderr)
		require.Equal(t, launcher, foldRun(t, ledger.Directory(os.Getenv("ELE_HOME"), runTestID)).Launcher, "a launcher named, the login shell's included")
		if launcher == "claude" {
			_, stderr, code = runSplit(t, "run", "abort")
			require.Equal(t, 0, code, stderr)
			require.NoError(t, os.RemoveAll(ledger.Directory(os.Getenv("ELE_HOME"), runTestID)))
		}
	}

	t.Setenv("CLAUDE_CODE_SESSION_ID", "session-two")
	stdout, stderr, code = runSplit(t, "run", "start", specPath)
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Resumed run "+runTestID+" of gateway:"+specPath+".\n", stdout, "a resumed run keeps the launcher it started with")
	require.Equal(t, "env CLAUDE_CONFIG_DIR=/p/work claude", foldRun(t, ledger.Directory(os.Getenv("ELE_HOME"), runTestID)).Launcher)
}

func TestRunStartRefusesAResumeFromAnotherProfileThanALiveTab(t *testing.T) {
	tests := []struct {
		closed      bool
		coordinator func(home string) string
		name        string
		stderr      func(home string) string
		tabProfiles func(home string) []string
	}{
		{
			closed:      true,
			coordinator: func(string) string { return "" },
			name:        "a closed tab on another profile",
			tabProfiles: func(string) []string { return []string{"/p/hyve"} },
		},
		{
			coordinator: func(home string) string { return filepath.Join(home, "hyve-link") },
			name:        "a link to the tab's profile",
			tabProfiles: func(home string) []string { return []string{filepath.Join(home, "hyve")} },
		},
		{
			coordinator: func(string) string { return "/p/hyve" },
			name:        "a tab not bound yet",
			tabProfiles: func(string) []string { return []string{""} },
		},
		{
			coordinator: func(home string) string { return filepath.Join(home, "hyve") },
			name:        "a tab started under a link to this profile",
			tabProfiles: func(home string) []string { return []string{filepath.Join(home, "hyve-link")} },
		},
		{
			coordinator: func(string) string { return "" },
			name:        "default profile, tab on another",
			stderr: func(home string) string {
				return "ele: run " + runTestID + " has a tab on another Claude profile than this session's " + filepath.Join(home, ".claude") + " (t1 on /p/hyve), and a session reaches no peer on another profile: resume from a session started with env CLAUDE_CONFIG_DIR='/p/hyve' claude\n"
			},
			tabProfiles: func(string) []string { return []string{"/p/hyve"} },
		},
		{
			coordinator: func(string) string { return "/p/hyve" },
			name:        "other profile, tab on the default",
			stderr: func(home string) string {
				return "ele: run " + runTestID + " has a tab on another Claude profile than this session's /p/hyve (t1 on " + filepath.Join(home, ".claude") + "), and a session reaches no peer on another profile: resume from a session started with env -u CLAUDE_CONFIG_DIR claude\n"
			},
			tabProfiles: func(home string) []string { return []string{filepath.Join(home, ".claude")} },
		},
		{
			coordinator: func(string) string { return "/p/hyve" },
			name:        "same profile as the tab",
			tabProfiles: func(string) []string { return []string{"/p/hyve"} },
		},
		{
			coordinator: func(string) string { return "" },
			name:        "tabs on two other profiles",
			stderr: func(home string) string {
				return "ele: run " + runTestID + " has tabs on other Claude profiles than this session's " + filepath.Join(home, ".claude") + " (t2, t3 on /p/a; t1 on /p/b), and a session reaches no peer on another profile\n"
			},
			tabProfiles: func(string) []string { return []string{"/p/b", "/p/a", "/p/a"} },
		},
		{
			coordinator: func(string) string { return "" },
			name:        "two tabs on another profile",
			stderr: func(home string) string {
				return "ele: run " + runTestID + " has tabs on another Claude profile than this session's " + filepath.Join(home, ".claude") + " (t1, t2 on /p/hyve), and a session reaches no peer on another profile: resume from a session started with env CLAUDE_CONFIG_DIR='/p/hyve' claude\n"
			},
			tabProfiles: func(string) []string { return []string{"/p/hyve", "/p/hyve"} },
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			specFixture(t)
			pinRunClock(t)
			home, err := filepath.EvalSymlinks(os.Getenv("HOME"))
			require.NoError(t, err)
			t.Setenv("HOME", home)
			require.NoError(t, os.MkdirAll(filepath.Join(home, "hyve"), 0o755))
			require.NoError(t, os.Symlink(filepath.Join(home, "hyve"), filepath.Join(home, "hyve-link")))
			t.Setenv("CLAUDE_CONFIG_DIR", "")
			t.Setenv("CLAUDE_CODE_SESSION_ID", "session-one")
			_, stderr, code := runSplit(t, "run", "start", "--launcher", "claude", specPath)
			require.Equal(t, 0, code, stderr)
			directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
			for index, profileDirectory := range test.tabProfiles(home) {
				tab := fmt.Sprintf("t%d", index+1)
				require.NoError(t, ledger.Append(directory, ledger.Event{Item: "item-" + tab, Kind: ledger.EventSpawn, Path: ".documentation/plans/checkout-flow.md", Peer: "ele-" + runTestID + "-" + tab, Plan: "gateway/checkout-flow", Tab: tab, Writes: true}))
				if profileDirectory != "" {
					require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventBind, Session: "s" + tab, Tab: tab, Transcript: filepath.Join(profileDirectory, "projects", "-w-corp-gateway", "s"+tab+".jsonl")}))
				}
			}
			if test.closed {
				require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventClosed, Tab: "t1"}))
			}

			t.Setenv("CLAUDE_CODE_SESSION_ID", "session-two")
			t.Setenv("CLAUDE_CONFIG_DIR", test.coordinator(home))
			stdout, stderr, code := runSplit(t, "run", "start", specPath)

			if test.stderr == nil {
				require.Equal(t, 0, code, stderr)
				require.Equal(t, "Resumed run "+runTestID+" of "+runRef+".\n", stdout)
				return
			}
			require.Equal(t, 1, code)
			require.Empty(t, stdout)
			require.Equal(t, test.stderr(home), stderr)
			require.Equal(t, []ledger.Coordinator{{Session: "session-one"}}, foldRun(t, directory).Coordinators, "a refused resume lists no coordinator")
		})
	}
}

func TestRunStartWritesARunTheFoldReadsBack(t *testing.T) {
	gateway, _ := specFixture(t)
	pinRunClock(t)
	root, err := filepath.EvalSymlinks(gateway)
	require.NoError(t, err)
	data := os.Getenv("ELE_HOME")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "session-one")

	stdout, stderr, code := runSplit(t, "run", "start", specPath)
	require.Equal(t, 0, code, stderr)
	require.Empty(t, stderr)
	require.Equal(t, "Started run "+runTestID+" of "+runRef+"; ele run status prints it.\n", stdout)
	started := ledger.State{Coordinators: []ledger.Coordinator{{Session: "session-one"}}, Launcher: "claude", Mode: ledger.ModeManual, Ref: runRef, Root: root, Spec: specPath}
	require.Equal(t, started, foldRun(t, ledger.Directory(data, runTestID)))
	stdout, _, code = runSplit(t, "run", "status")
	require.Equal(t, 0, code)
	require.Equal(t, "Run "+runTestID+" of "+runRef+": manual, 0 tabs live.\n", stdout)

	for _, session := range []string{"session-two", "session-two", "session-one"} {
		t.Setenv("CLAUDE_CODE_SESSION_ID", session)
		stdout, stderr, code = runSplit(t, "run", "start", "--launcher", "claude", specPath)
		require.Equal(t, 0, code, stderr)
		require.Equal(t, "Resumed run "+runTestID+" of "+runRef+".\n", stdout)
	}
	started.Coordinators = append(started.Coordinators, ledger.Coordinator{Session: "session-two"})
	require.Equal(t, started, foldRun(t, ledger.Directory(data, runTestID)), "a session resuming is listed once, and a session already listed not again")

	output, code := runCommand(t, "run", "done")
	require.Equal(t, 0, code, output)
	stdout, stderr, code = runSplit(t, "run", "start", specPath, "--launcher", " hclaude   --model\tx ", "--plugin-dir", "plugin")
	require.Equal(t, 0, code, stderr)
	second := "checkout-20261211-2"
	require.Equal(t, "Started run "+second+" of "+runRef+"; ele run status prints it.\n", stdout, "an ended run is not resumed, and its id not taken again")
	state := foldRun(t, ledger.Directory(data, second))
	require.Equal(t, "hclaude --model x", state.Launcher)
	require.Equal(t, filepath.Join(gateway, "plugin"), state.PluginDir)
	stdout, stderr, code = runSplit(t, "run", "start", "--launcher", "hclaude --model  x", specPath)
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Resumed run "+second+" of "+runRef+".\n", stdout, "the same words spaced another way are the run's launcher")
	stdout, _, code = runSplit(t, "run", "status")
	require.Equal(t, 0, code)
	require.Equal(t, "Run "+second+" of "+runRef+": manual, 0 tabs live, launcher hclaude --model x.\n", stdout)
}

func TestRunStatusPrintsEachTabFromTheLedgerAlone(t *testing.T) {
	root := runHome(t)
	at := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	peer := "ele-" + runTestID + "-"
	ended := filepath.Join(t.TempDir(), "t7.jsonl")
	writeFile(t, ended, stopSummaryLine("2026-12-11T09:00:00.500Z", `"hasOutput":false,"hookAdditionalContext":[]`))
	seedRun(t, runTestID,
		ledger.Event{At: at, Kind: ledger.EventStart, Ref: runRef, Root: root, Spec: specPath},
		ledger.Event{At: at, Kind: ledger.EventCoordinator, Session: "session-one"},
		ledger.Event{At: at, Base: "b0", Checkout: filepath.Join(root, "absent"), Item: "add-endpoint", Kind: ledger.EventSpawn, Peer: peer + "t1", Plan: "gateway/checkout-flow", Tab: "t1", Writes: true},
		ledger.Event{At: at, Kind: ledger.EventBind, Session: "s1", Tab: "t1"},
		ledger.Event{At: at, Kind: ledger.EventStop, Tab: "t1"},
		ledger.Event{At: at, Kind: ledger.EventIdle, Stopped: at, Tab: "t1"},
		ledger.Event{At: at, Kind: ledger.EventStale, Reason: "idle", Tab: "t1"},
		ledger.Event{At: at, Item: "show-order", Kind: ledger.EventSpawn, Peer: peer + "t2", Plan: "notes/order-page", Tab: "t2", Writes: true},
		ledger.Event{At: at, Kind: ledger.EventBind, Session: "s2", Tab: "t2"},
		ledger.Event{At: at, By: ledger.ByRun, Commit: "c1", Kind: ledger.EventCommit, Subject: "feat: show the order", Tab: "t2"},
		ledger.Event{At: at, Commit: "c2", Kind: ledger.EventCommit, Subject: "test: cover the order page", Tab: "t2"},
		ledger.Event{At: at, Kind: ledger.EventCommitRefused, Tab: "t2", Text: "run commit: is off"},
		ledger.Event{At: at, Item: "alignment", Kind: ledger.EventSpawn, Peer: peer + "t3", Plan: "notes/order-page", Tab: "t3"},
		ledger.Event{At: at, Item: "fix-typo", Kind: ledger.EventSpawn, Peer: peer + "t4", Plan: "gateway/checkout-flow", Tab: "t4", Writes: true},
		ledger.Event{At: at, Kind: ledger.EventBind, Session: "s4", Tab: "t4"},
		ledger.Event{At: at, Kind: ledger.EventStop, Tab: "t4"},
		ledger.Event{At: at, ID: "q1", Kind: ledger.EventQuestion, Tab: "t4", Text: "Tea?"},
		ledger.Event{At: at, Kind: ledger.EventPermission, Tab: "t2", Text: "Bash: git push origin main"},
		ledger.Event{At: at, Item: "add-banner", Kind: ledger.EventSpawn, Peer: peer + "t5", Plan: "notes/order-page", Tab: "t5", Writes: true},
		ledger.Event{At: at, ID: "q2", Kind: ledger.EventQuestion, Tab: "t5", Text: "Coffee?"},
		ledger.Event{At: at, Kind: ledger.EventGone, Reason: "other", Tab: "t5"},
		ledger.Event{At: at, Kind: ledger.EventLeft, Paths: []string{"banner.md", "web/banner.go"}, Tab: "t5"},
		ledger.Event{At: at, Item: "drop-banner", Kind: ledger.EventSpawn, Peer: peer + "t6", Plan: "notes/order-page", Tab: "t6", Writes: true},
		ledger.Event{At: at, Kind: ledger.EventGone, Reason: "other", Tab: "t6"},
		ledger.Event{At: at, Kind: ledger.EventLeft, Tab: "t6"},
		ledger.Event{At: at, Item: "rename-field", Kind: ledger.EventSpawn, Peer: peer + "t7", Plan: "gateway/checkout-flow", Tab: "t7", Writes: true},
		ledger.Event{At: at, Kind: ledger.EventBind, Session: "s7", Tab: "t7"},
		ledger.Event{At: at, Kind: ledger.EventStop, Tab: "t7", Transcript: ended},
		ledger.Event{At: at.Add(65 * time.Minute), From: "session abcdef12", Kind: ledger.EventNote, Text: "Staging is down until noon."},
	)
	headline := "Run " + runTestID + " of " + runRef + ": manual, 5 tabs live.\n"
	printed := headline + `Tabs:
- t1 gateway/checkout-flow add-endpoint: idle, peer ele-checkout-20261211-1-t1
- t2 notes/order-page show-order: permission (Bash: git push origin main), peer ele-checkout-20261211-1-t2, 2 commits, 1 outside ele run commit, commit refused
- t3 notes/order-page alignment: spawned, peer ele-checkout-20261211-1-t3
- t4 gateway/checkout-flow fix-typo: stopped, peer ele-checkout-20261211-1-t4, q1 open
- t5 notes/order-page add-banner: gone, peer ele-checkout-20261211-1-t5, left banner.md, web/banner.go, q2 open
- t6 notes/order-page drop-banner: gone, peer ele-checkout-20261211-1-t6, left nothing
- t7 gateway/checkout-flow rename-field: idle, peer ele-checkout-20261211-1-t7
Questions:
- q1 t4: Tea? (open)
- q2 t5: Coffee? (open)
Open:
- question q1 from t4 (gateway/checkout-flow fix-typo): Tea?
  tell: [q1 gateway/checkout-flow fix-typo] Tea?
  next: ele run answer --run checkout-20261211-1 q1 -- "<label>"
- permission: t2 waits on a permission prompt: Bash: git push origin main
  tell: Tab t2, window ele-checkout-20261211-1-t2, waits on a permission prompt: Bash: git push origin main. You answer it in that window; Claude cannot answer it for you.
- idle: t1 is idle with neither a report nor an open question
  tell: Tab t1, window ele-checkout-20261211-1-t1, stopped with neither a report nor an open question.
- stale: t3 has not bound within 2m of its spawn
  tell: Tab t3, window ele-checkout-20261211-1-t3, has not started its session within 2 minutes of being opened: a trust or login dialog there is yours to answer.
- stale: t4 stopped 15m ago and its transcript records no end to that stop
  tell: Tab t4, window ele-checkout-20261211-1-t4, stopped 15 minutes ago and has recorded nothing since: it may be dead; look at that window.
- idle: t7 is idle with neither a report nor an open question
  tell: Tab t7, window ele-checkout-20261211-1-t7, stopped with neither a report nor an open question.
Notes:
- 2026-12-11 10:05Z from session abcdef12: Staging is down until noon.
  tell: A note from session abcdef12: Staging is down until noon.
`

	stdout, stderr, code := runSplit(t, "run", "status")
	require.Equal(t, 0, code, stderr)
	require.Equal(t, printed, stdout)
	require.Contains(t, stderr, "ele: git -C "+filepath.Join(root, "absent")+" rev-list", "a checkout git cannot read is named, and the ledger still printed")

	t.Run("a tab's own run", func(t *testing.T) {
		t.Chdir(t.TempDir())
		_, stderr, code := runSplit(t, "run", "status")
		require.Equal(t, 1, code)
		require.Equal(t, "ele: no live run here; --run <id> names one\n", stderr)

		t.Setenv("ELE_RUN", runTestID)
		stdout, _, code := runSplit(t, "run", "status")
		require.Equal(t, 0, code)
		require.Equal(t, printed, stdout)
	})

	t.Run("no such run", func(t *testing.T) {
		writeFile(t, filepath.Join(os.Getenv("ELE_HOME"), "runs", ".lock"), "")
		writeFile(t, filepath.Join(os.Getenv("ELE_HOME"), "runs", "stray"), "")
		require.NoError(t, ledger.Append(os.Getenv("ELE_HOME"), ledger.Event{Kind: ledger.EventStart, Ref: "gateway:above.md", Root: root, Spec: "above.md"}))
		for _, id := range []string{"checkout-20261211-9", "../" + runTestID, "..", ".lock", "stray", "x/../" + runTestID} {
			stdout, stderr, code := runSplit(t, "run", "status", "--run", id)
			require.Equal(t, 1, code, id)
			require.Empty(t, stdout, id)
			require.Equal(t, "ele: no run "+id+"\n", stderr, id)
		}
	})

	t.Run("several live runs here", func(t *testing.T) {
		second := "order-20261211-1"
		seedRun(t, second, ledger.Event{At: at, Kind: ledger.EventStart, Launcher: "hclaude", Ref: "gateway:.documentation/specs/order.md", Root: root, Spec: ".documentation/specs/order.md"})
		seedRun(t, "elsewhere-20261211-1", ledger.Event{At: at, Kind: ledger.EventStart, Ref: "notes:s.md", Root: filepath.Join(root, "other"), Spec: "s.md"})
		seedRun(t, "ended-20261211-1", ledger.Event{At: at, Kind: ledger.EventStart, Ref: "gateway:e.md", Root: root, Spec: "e.md"}, ledger.Event{At: at, Kind: ledger.EventDone})

		stdout, stderr, code := runSplit(t, "run", "status")
		require.Equal(t, 0, code, stderr)
		require.Empty(t, stderr)
		require.Equal(t, headline+"Run "+second+" of gateway:.documentation/specs/order.md: manual, 0 tabs live, launcher hclaude.\n", stdout)

		_, stderr, code = runSplit(t, "run", "note", "Which run?")
		require.Equal(t, 1, code)
		require.Equal(t, "ele: several live runs here: "+runTestID+", "+second+"; --run <id> names one\n", stderr)

		stdout, _, code = runSplit(t, "run", "status", "--run", runTestID)
		require.Equal(t, 0, code)
		require.Equal(t, printed, stdout)
	})
}

func TestRunStatusTabPrintsATabsReportAndEachQuestionsOptions(t *testing.T) {
	root := runHome(t)
	at := time.Date(2026, 12, 11, 9, 0, 0, 0, time.UTC)
	peer := "ele-" + runTestID + "-"
	seedRun(t, runTestID,
		ledger.Event{At: at, Kind: ledger.EventStart, Ref: runRef, Root: root, Spec: specPath},
		ledger.Event{At: at, Kind: ledger.EventCoordinator, Session: "session-one"},
		ledger.Event{At: at, Item: "add-endpoint", Kind: ledger.EventSpawn, Peer: peer + "t1", Plan: "gateway/checkout-flow", Tab: "t1", Writes: true},
		ledger.Event{At: at, Kind: ledger.EventBind, Session: "s1", Tab: "t1"},
		ledger.Event{At: at, Header: "Route", ID: "q1", Kind: ledger.EventQuestion, Options: []ledger.Option{{Description: "The old\none.", Label: "/orders"}, {Label: "/v2/orders"}}, Tab: "t1", Text: "Which route?"},
		ledger.Event{At: at, Answer: "/orders", By: "user", ID: "q1", Kind: ledger.EventAnswer},
		ledger.Event{At: at, Decisions: []string{"POST, since it creates", "No retry, since the caller has one"}, Keeps: []string{"The gateway rejects a body over 1 MB", "Orders are keyed by a ULID"}, Kind: ledger.EventReport, Tab: "t1", Text: "Added the endpoint.\nIts test passes."},
		ledger.Event{At: at, Header: "Commit", ID: "q2", Kind: ledger.EventQuestion, Options: []ledger.Option{{Label: "Commit (Recommended)"}, {Label: "Hold"}}, Recommended: "Commit (Recommended)", Tab: "t1", Text: "Commit add-endpoint: feat: add the endpoint"},
		ledger.Event{At: at, By: ledger.ByRun, Commit: "abc1234def5678", Kind: ledger.EventCommit, Subject: "docs: sketch the endpoint", Tab: "t1"},
		ledger.Event{At: at, Commit: "fed9876cba5432", Kind: ledger.EventCommit, Subject: "chore: rebase onto main", Tab: "t1"},
		ledger.Event{At: at, Kind: ledger.EventCommitRefused, Tab: "t1", Text: "run commit: is off; the user turns it on outside a session: ele config set run_commits true"},
		ledger.Event{At: at, Item: "show-order", Kind: ledger.EventSpawn, Peer: peer + "t2", Plan: "notes/order-page", Tab: "t2", Writes: true},
		ledger.Event{At: at, ID: "q3", Kind: ledger.EventQuestion, Tab: "t2", Text: "Another tab's?"},
		ledger.Event{At: at, Item: "alignment", Kind: ledger.EventSpawn, Peer: peer + "t3", Plans: []string{"notes/order-page", "notes/search"}, Tab: "t3"},
		ledger.Event{At: at, Item: "show-banner", Kind: ledger.EventSpawn, Peer: peer + "t4", Plan: "web/banner", Tab: "t4", Writes: true},
		ledger.Event{At: at, Kind: ledger.EventGone, Reason: "other", Tab: "t4"},
		ledger.Event{At: at, Kind: ledger.EventLeft, Paths: []string{"banner.md", "web/banner.go"}, Tab: "t4"},
		ledger.Event{At: at, Item: "hide-banner", Kind: ledger.EventSpawn, Peer: peer + "t5", Plan: "web/banner", Tab: "t5", Writes: true},
		ledger.Event{At: at, Kind: ledger.EventGone, Reason: "other", Tab: "t5"},
		ledger.Event{At: at, Kind: ledger.EventLeft, Tab: "t5"},
	)

	tests := []struct {
		code   int
		name   string
		stderr string
		stdout string
		tab    string
	}{
		{
			name:   "a gone tab ruled to have left nothing",
			stdout: "Tab t5 of run " + runTestID + ": web/banner hide-banner, gone, peer " + peer + "t5, left nothing.\n",
			tab:    "t5",
		},
		{
			name:   "a gone tab ruled to have left two paths",
			stdout: "Tab t4 of run " + runTestID + ": web/banner show-banner, gone, peer " + peer + "t4, left banner.md, web/banner.go.\n",
			tab:    "t4",
		},
		{
			name: "a report, an answered question and an open one",
			stdout: "Tab t1 of run " + runTestID + ": gateway/checkout-flow add-endpoint, working, peer " + peer + `t1.
Report:
Added the endpoint.
Its test passes.
Decisions:
- POST, since it creates
- No retry, since the caller has one
Keep lines:
- The gateway rejects a body over 1 MB
- Orders are keyed by a ULID
Commits:
- abc1234 docs: sketch the endpoint
- fed9876 chore: rebase onto main (made outside ele run commit)
Commit refused: ele run commit: is off; the user turns it on outside a session: ele config set run_commits true
Questions:
- q1 (answered by user: /orders, undelivered): Which route?
  header: Route
  option: /orders
    The old one.
  option: /v2/orders
- q2 (open): Commit add-endpoint: feat: add the endpoint
  header: Commit
  option: Commit (Recommended)
  option: Hold
`,
			tab: "t1",
		},
		{
			name:   "a question with neither header nor options, and no report",
			stdout: "Tab t2 of run " + runTestID + ": notes/order-page show-order, spawned, peer " + peer + "t2.\nQuestions:\n- q3 (open): Another tab's?\n",
			tab:    "t2",
		},
		{
			name:   "a read-only tab with neither",
			stdout: "Tab t3 of run " + runTestID + ": notes/order-page,notes/search alignment, spawned, peer " + peer + "t3.\n",
			tab:    "t3",
		},
		{code: 1, name: "an unknown tab", stderr: "ele: run " + runTestID + " has no tab t9\n", tab: "t9"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			stdout, stderr, code := runSplit(t, "run", "status", "--tab", test.tab)
			require.Equal(t, test.code, code, stderr)
			require.Equal(t, test.stderr, stderr)
			require.Equal(t, test.stdout, stdout)
		})
	}

	t.Run("several live runs here and none named", func(t *testing.T) {
		second := "order-20261211-1"
		seedRun(t, second, ledger.Event{At: at, Kind: ledger.EventStart, Ref: "gateway:.documentation/specs/order.md", Root: root, Spec: ".documentation/specs/order.md"})

		stdout, stderr, code := runSplit(t, "run", "status", "--tab", "t3")
		require.Equal(t, 1, code)
		require.Empty(t, stdout)
		require.Equal(t, "ele: several live runs here: "+runTestID+", "+second+"; --run <id> names one\n", stderr)

		stdout, stderr, code = runSplit(t, "run", "status", "--run", runTestID, "--tab", "t3")
		require.Equal(t, 0, code, stderr)
		require.Equal(t, "Tab t3 of run "+runTestID+": notes/order-page,notes/search alignment, spawned, peer "+peer+"t3.\n", stdout)
	})
}

func TestRunTabPrintsItsAssignmentOnlyInItsBoundSession(t *testing.T) {
	notATab := "ele: not a run tab\n"
	tests := []struct {
		code        int
		environment map[string]string
		events      []ledger.Event
		name        string
		stderr      string
		stdout      string
	}{
		{environment: map[string]string{"CLAUDE_CODE_SESSION_ID": "s2", "ELE_RUN_TAB": "t2"}, name: "a read-only tab's session", stdout: "Run " + runTestID + " tab t2: item alignment of .documentation/plans/order-page.md; manual; read-only\n"},
		{code: 1, events: []ledger.Event{{Kind: ledger.EventAbort}}, name: "a run that has ended", stderr: notATab},
		{code: 1, environment: map[string]string{"ELE_RUN": "order-20261211-7"}, name: "a run that is unknown", stderr: notATab},
		{code: 1, environment: map[string]string{"CLAUDE_CODE_SESSION_ID": "", "ELE_RUN_TAB": "t3"}, name: "a tab not yet bound, with no session", stderr: notATab},
		{code: 1, environment: map[string]string{"CLAUDE_CODE_SESSION_ID": "nested"}, name: "another session than the tab's", stderr: notATab},
		{code: 1, environment: map[string]string{"ELE_RUN": ""}, name: "outside a run, in its checkout", stderr: notATab},
		{name: "the tab's bound session", stdout: "Run " + runTestID + " tab t1: item add-endpoint of .documentation/plans/checkout-flow.md; manual\n"},
		{code: 1, environment: map[string]string{"ELE_RUN_TAB": ""}, name: "with no tab named", stderr: notATab},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			seedTab(t, append([]ledger.Event{
				{Item: "alignment", Kind: ledger.EventSpawn, Path: ".documentation/plans/order-page.md", Tab: "t2"}, {Kind: ledger.EventBind, Session: "s2", Tab: "t2"},
				{Kind: ledger.EventSpawn, Tab: "t3"},
			}, test.events...)...)
			inRunTab(t, "t1", "s1")
			for name, value := range test.environment {
				t.Setenv(name, value)
			}

			stdout, stderr, code := runSplit(t, "run", "tab")
			require.Equal(t, test.code, code, stderr)
			require.Equal(t, test.stderr, stderr)
			require.Equal(t, test.stdout, stdout)
		})
	}
}

func TestRunWaitClosesAFinishedTabAndNoOther(t *testing.T) {
	directory, launcher := seedFinishing(t)

	stdout, stderr, code := shortWait(t)

	require.Equal(t, 0, code, stderr)
	require.Empty(t, stderr)
	require.Equal(t, finishingIdle+
		"closed: t1 (gateway/checkout-flow add-endpoint)\n"+waitTell("Tab t1's item gateway/checkout-flow add-endpoint is reported and committed, and its window is closed.")+waitNext("ele run next --run "+runTestID)+
		"closed: t2 (alignment)\n"+waitTell("Tab t2 recorded its verdicts on gateway/checkout-flow, notes/order-page; its window is closed.")+waitNext("ele run next --run "+runTestID)+
		"closed: t8 (notes/order-page show-order)\n"+waitTell("Tab t8's item notes/order-page show-order is reported and committed, and its window is closed.")+waitNext("ele run next --run "+runTestID), stdout)
	require.Equal(t, []string{"w1", "w2"}, launcher.closed, "a tab with no window is closed in the ledger alone")
	require.Equal(t, []string{"t3", "t4", "t5", "t6", "t7"}, liveTabs(foldRun(t, directory)))

	stdout, _, code = shortWait(t, "--for", "20ms")
	require.Equal(t, 0, code)
	require.Equal(t, "Nothing new in 20ms.\n", stdout)
	require.Len(t, launcher.closed, 2, "a tab is closed once")
}

func TestRunWaitNamesAlignUnderABoundaryAndAClosedLineWhileAPlanIsDue(t *testing.T) {
	gateway, _, launcher := spawnFixture(t)
	directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
	spawnTab(t)
	require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventReport, Tab: "t1", Text: "Added the endpoint."}))
	commit := boundaryIn(t, "t1", gateway, "endpoint.go", "feat: add the endpoint")
	_, stderr, code := runSplit(t, "run", "status")
	require.Equal(t, 0, code, stderr)
	for _, event := range []ledger.Event{{Kind: ledger.EventStop, Tab: "t1"}, {Kind: ledger.EventIdle, Stopped: runStart, Tab: "t1"}} {
		require.NoError(t, ledger.Append(directory, event))
	}

	stdout, stderr, code := shortWait(t, "--for", "2s")

	require.Equal(t, 0, code, stderr)
	align := waitNext("ele run align --run " + runTestID)
	require.Contains(t, stdout, "commit: t1 "+commit[:7]+" feat: add the endpoint (a boundary)\n"+
		waitTell("Tab t1's commit "+commit[:7]+" landed: feat: add the endpoint. It waits in the push queue. It ticks an item another plan waits on or ends its batch, so each plan tied to it is due an alignment pass.")+align)
	require.Contains(t, stdout, "closed: t1 (gateway/checkout-flow add-endpoint)\n"+
		waitTell("Tab t1's item gateway/checkout-flow add-endpoint is reported and committed, and its window is closed. A plan is due an alignment pass, which opens before that plan's next item.")+align)
	require.Len(t, launcher.closed, 1)
}

func TestRunWaitClosesNoTabOnACommitEleRunCommitDidNotMake(t *testing.T) {
	outside := ledger.Event{Commit: "abc1234def5678", Kind: ledger.EventCommit, Subject: "feat: add the endpoint", Tab: "t1"}
	told := "report from t1 (gateway/checkout-flow add-endpoint): Added the endpoint.\ncommit: t1 abc1234 feat: add the endpoint (made outside ele run commit)\nidle: t1 is idle, reported and not committed\n"
	tests := []struct {
		name   string
		report ledger.Event
	}{
		{name: "a commit of the user's own, a rebase's or another session's", report: ledger.Event{Kind: ledger.EventReport, Tab: "t1", Text: "Added the endpoint."}},
		{name: "a short commit recorded so far with nobody", report: ledger.Event{Kind: ledger.EventReport, Short: true, Tab: "t1", Text: "Added the endpoint."}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory := seedTab(t, test.report, outside, ledger.Event{Kind: ledger.EventStop, Tab: "t1"}, ledger.Event{Kind: ledger.EventIdle, Stopped: runStart, Tab: "t1"})

			stdout, stderr, code := shortWait(t, "--for", "2s")

			require.Equal(t, 0, code, stderr)
			require.Equal(t, told, waitLines(stdout))
			require.Equal(t, []string{"t1"}, liveTabs(foldRun(t, directory)), "the wait closes a tab only on a commit ele run commit made")

			stdout, stderr, code = runSplit(t, "run", "close", "t1")

			require.Equal(t, 0, code, stderr)
			require.Equal(t, "Closed t1.\n", stdout, "ele run close takes it on the user's word")
			require.Equal(t, ledger.TabClosed, foldRun(t, directory).Tab("t1").State)
		})
	}
}

func TestRunWaitDoesNotReturnOnIdleAlone(t *testing.T) {
	question := ledger.Event{ID: "q1", Kind: ledger.EventQuestion, Tab: "t1", Text: "Tea?"}
	answer := ledger.Event{Answer: "Tea", By: "user", ID: "q1", Kind: ledger.EventAnswer}
	idle := ledger.Event{Kind: ledger.EventIdle, Stopped: runStart, Tab: "t1"}
	stopped := ledger.Event{Kind: ledger.EventStop, Tab: "t1"}
	tests := []struct {
		after  time.Duration
		events []ledger.Event
		name   string
	}{
		{after: 2 * time.Minute, events: []ledger.Event{{Kind: ledger.EventCleared, Tab: "t1"}}, name: "a cleared tab within its time"},
		{after: 6 * time.Minute, events: []ledger.Event{question, answer, {Kind: ledger.EventGone, Tab: "t1"}, {Kind: ledger.EventWaited, Through: 6}}, name: "a gone tab's undelivered answer"},
		{events: []ledger.Event{{From: "terminal", Kind: ledger.EventNote, Text: "Staging is down."}}, name: "a note alone"},
		{after: 15 * time.Minute, events: []ledger.Event{{Kind: ledger.EventStop, Tab: "t1", Transcript: "/p/absent.jsonl"}}, name: "a stopped tab within its time"},
		{events: []ledger.Event{question, stopped, {Kind: ledger.EventWaited, Through: 5}, idle}, name: "a tab idle with a question awaiting its answer"},
		{events: []ledger.Event{{Kind: ledger.EventReport, Tab: "t1", Text: "Added the endpoint."}, question, stopped, {Kind: ledger.EventWaited, Through: 6}, idle}, name: "a tab idle with a report and a question awaiting its answer"},
		{events: []ledger.Event{question, answer, stopped, {Kind: ledger.EventWaited, Through: 6}, idle}, name: "a tab idle with an answer not yet delivered"},
		{events: []ledger.Event{{Kind: ledger.EventGone, Reason: ledger.EventAbort, Tab: "t1"}}, name: "a tab marked gone by an abort"},
		{after: 2 * time.Minute, events: []ledger.Event{{Kind: ledger.EventSpawn, Tab: "t2"}}, name: "a tab not bound within its time"},
		{after: 15 * time.Minute, name: "a working tab within its time"},
		{after: 6 * time.Minute, events: []ledger.Event{question, answer, {ID: "q1", Kind: ledger.EventDelivered, Tab: "t1"}, {Kind: ledger.EventWaited, Through: 6}}, name: "an answer the tab was given"},
		{after: 5 * time.Minute, events: []ledger.Event{question, answer, {Kind: ledger.EventWaited, Through: 5}}, name: "an answer undelivered within its time"},
		{events: []ledger.Event{{Kind: ledger.EventGone, Tab: "t1"}, {Kind: ledger.EventWaited, Through: 4}, {Kind: ledger.EventPermission, Tab: "t1", Text: "Claude needs your permission"}}, name: "an event of a tab already gone"},
		{events: []ledger.Event{question, {Kind: ledger.EventWaited, Through: 4}}, name: "an event the last wait told"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			seedTab(t, test.events...)
			ledger.Clock = func() time.Time { return runStart.Add(test.after) }

			started := time.Now()
			stdout, stderr, code := shortWait(t, "--for", "20ms")

			require.Equal(t, 0, code, stderr)
			require.Empty(t, stderr)
			require.Equal(t, "Nothing new in 20ms.\n", stdout)
			require.GreaterOrEqual(t, time.Since(started), 20*time.Millisecond, "--for is how long it waits with nothing new")
		})
	}

	for _, hook := range []string{"bash", "edit", "permission"} {
		t.Run("a working tab whose "+hook+" hook still runs", func(t *testing.T) {
			seedTab(t)
			inRunTab(t, "t1", "s1")
			ledger.Clock = func() time.Time { return runStart.Add(10 * time.Minute) }
			stdout, stderr, code := callHook(t, hook, `{"session_id":"s1","tool_input":{"command":"go test ./..."}}`)
			require.Equal(t, 0, code, stderr)
			require.Empty(t, stdout)
			t.Setenv("ELE_RUN_TAB", "")
			ledger.Clock = func() time.Time { return runStart.Add(20 * time.Minute) }

			stdout, _, code = shortWait(t, "--for", "20ms")
			require.Equal(t, 0, code)
			require.Equal(t, "Nothing new in 20ms.\n", stdout, "a turn that runs past the silent time with its hooks firing is not stale")
		})
	}

	t.Run("a stop a hook continued long ago, with a hook run since", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "s1.jsonl")
		writeFile(t, path, stopSummaryLine("2026-12-11T10:00:02.400Z", `"hookAdditionalContext":["Checkpoint the change first."]`))
		directory := seedTab(t, ledger.Event{Kind: ledger.EventStop, Tab: "t1", Transcript: path})
		ledger.Clock = func() time.Time { return runStart.Add(10 * time.Minute) }
		require.NoError(t, ledger.Touch(directory, "t1"))
		ledger.Clock = func() time.Time { return runStart.Add(16 * time.Minute) }

		stdout, _, code := shortWait(t, "--for", "20ms")
		require.Equal(t, 0, code)
		require.Equal(t, "Nothing new in 20ms.\n", stdout, "a continued turn is no stop left without an end")
		status, _, _ := runSplit(t, "run", "status")
		require.Contains(t, status, "- t1 gateway/checkout-flow add-endpoint: working, peer ele-"+runTestID+"-t1\n")
	})

	t.Run("a stop with neither report nor question while the tab's own agent is out", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "s1.jsonl")
		writeFile(t, path, backgroundAgentLaunch+"\n"+stopSummaryLine("2026-12-11T10:00:02.400Z", `"hookAdditionalContext":[]`))
		directory := seedTab(t, ledger.Event{At: runStart, Kind: ledger.EventStop, Tab: "t1", Transcript: path})

		stdout, _, code := shortWait(t, "--for", "20ms")
		require.Equal(t, 0, code)
		require.Equal(t, "Nothing new in 20ms.\n", stdout, "a tab waiting on its own reviewers is not idle")
		events, err := ledger.Read(directory)
		require.NoError(t, err)
		for _, event := range events {
			require.NotEqual(t, ledger.EventStale, event.Kind)
		}
		status, _, _ := runSplit(t, "run", "status")
		require.Contains(t, status, "- t1 gateway/checkout-flow add-endpoint: working (its own launch out), peer ele-"+runTestID+"-t1\n")
	})
}

func TestRunWaitEndsWhenTheRunDoes(t *testing.T) {
	directory := seedTab(t)
	ended := make(chan error, 1)
	go func() {
		time.Sleep(30 * time.Millisecond)
		ended <- ledger.Append(directory, ledger.Event{Kind: ledger.EventDone})
	}()

	stdout, stderr, code := shortWait(t, "--for", "2s")

	require.NoError(t, <-ended)
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Run "+runTestID+" has ended.\n", stdout)
}

func TestRunWaitReadsATabIdleOnlyWhereItsTranscriptShowsNoHookContinuedItsStop(t *testing.T) {
	earlier := stopSummaryLine("2026-12-11T09:59:58.120Z", `"hasOutput":false,"hookAdditionalContext":[]`)
	tests := []struct {
		appended   string
		committed  bool
		name       string
		prompted   bool
		state      string
		stopped    time.Duration
		transcript string
		unreported bool
	}{
		{appended: ledger.EventContinued, name: "a stop a hook continued", state: ledger.TabWorking, transcript: earlier + stopSummaryLine("2026-12-11T10:00:02.400Z", `"hasOutput":true,"hookAdditionalContext":["Checkpoint the change first."]`)},
		{appended: ledger.EventIdle, name: "a stop no hook continued", state: ledger.TabIdle, transcript: earlier + stopSummaryLine("2026-12-11T10:00:02.400Z", `"hasOutput":false,"hookAdditionalContext":[]`)},
		{appended: ledger.EventIdle, name: "a stop no hook continued, its agent handed back", state: ledger.TabIdle, transcript: earlier + backgroundAgentLaunch + "\n" + `{"type":"queue-operation","operation":"enqueue","content":"<task-notification>\n<task-id>a1b2c3</task-id>\n<status>completed</status>\n</task-notification>"}` + "\n" + stopSummaryLine("2026-12-11T10:00:02.400Z", `"hasOutput":false,"hookAdditionalContext":[]`), unreported: true},
		{appended: ledger.EventBackground, name: "a stop no hook continued, its own agent still out", state: ledger.TabWorking, transcript: earlier + backgroundAgentLaunch + "\n" + stopSummaryLine("2026-12-11T10:00:02.400Z", `"hasOutput":false,"hookAdditionalContext":[]`), unreported: true},
		{appended: ledger.EventBackground, name: "a stop no hook continued, its own command still out", state: ledger.TabWorking, transcript: earlier + backgroundCommandLaunch + "\n" + stopSummaryLine("2026-12-11T10:00:02.400Z", `"hasOutput":false,"hookAdditionalContext":[]`), unreported: true},
		{appended: ledger.EventIdle, committed: true, name: "a stop no hook continued, its own command still out once reported and committed", state: ledger.TabIdle, transcript: earlier + backgroundCommandLaunch + "\n" + stopSummaryLine("2026-12-11T10:00:02.400Z", `"hasOutput":false,"hookAdditionalContext":[]`)},
		{appended: ledger.EventBackground, name: "a stop no hook continued, its own command still out once reported and not committed", state: ledger.TabWorking, transcript: earlier + backgroundCommandLaunch + "\n" + stopSummaryLine("2026-12-11T10:00:02.400Z", `"hasOutput":false,"hookAdditionalContext":[]`)},
		{name: "a stop whose summary is not written yet", state: ledger.TabStopped, transcript: earlier},
		{name: "a subagent's stop after it", state: ledger.TabStopped, transcript: earlier + stopSummaryLine("2026-12-11T10:00:02.400Z", `"isSidechain":true,"hookAdditionalContext":[]`)},
		{appended: ledger.EventIdle, name: "a summary in the stop's own millisecond", state: ledger.TabIdle, stopped: 700 * time.Microsecond, transcript: earlier + stopSummaryLine("2026-12-11T10:00:00.000Z", `"hasOutput":false,"hookAdditionalContext":[]`)},
		{name: "a tab prompted since its stop", prompted: true, state: ledger.TabWorking, transcript: earlier + stopSummaryLine("2026-12-11T10:00:02.400Z", `"hasOutput":false,"hookAdditionalContext":[]`)},
		{name: "no transcript", state: ledger.TabStopped},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "s1.jsonl")
			if test.transcript != "" {
				writeFile(t, path, `{"type":"user","message":{"role":"user","content":"go on"},"timestamp":"2026-12-11T09:59:00.000Z"}`+"\n"+test.transcript)
			}
			report := ledger.Event{Kind: ledger.EventReport, Tab: "t1", Text: "Added the endpoint."}
			if test.unreported {
				report = ledger.Event{From: "terminal", Kind: ledger.EventNote, Text: "Staging is down."}
			}
			seeded := []ledger.Event{report}
			if test.committed {
				seeded = append(seeded, ledger.Event{By: ledger.ByRun, Commit: "abc1234def", Kind: ledger.EventCommit, Subject: "feat: add the endpoint", Tab: "t1"})
			}
			seeded = append(seeded,
				ledger.Event{ID: "q1", Kind: ledger.EventQuestion, Tab: "t1", Text: "Commit add-endpoint: feat: add the endpoint"},
				ledger.Event{Kind: ledger.EventWaited, Through: 4 + len(seeded)},
				ledger.Event{At: runStart.Add(test.stopped), Kind: ledger.EventStop, Tab: "t1", Transcript: path},
			)
			directory := seedTab(t, seeded...)
			if test.prompted {
				require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventPrompt, Tab: "t1"}))
			}

			stdout, stderr, code := shortWait(t, "--for", "30ms")

			require.Equal(t, 0, code, stderr)
			require.Equal(t, "Nothing new in 30ms.\n", stdout, "a reported tab idle with its commit question up is nothing to tell")
			events, err := ledger.Read(directory)
			require.NoError(t, err)
			tab := ledger.Fold(events).Tabs[0]
			require.Equal(t, test.state, tab.State)
			read := map[string]int{}
			for _, event := range events {
				read[event.Kind]++
			}
			if test.appended != "" {
				require.Equal(t, 1, read[test.appended], "what the transcript shows is recorded once, over many passes")
			}
			require.Equal(t, read[test.appended], read[ledger.EventBackground]+read[ledger.EventIdle]+read[ledger.EventContinued])
			raw, err := os.ReadFile(filepath.Join(directory, "events.jsonl"))
			require.NoError(t, err)
			require.Equal(t, len(events), bytes.Count(raw, []byte("\n")), "a stop with no end yet appends nothing")
			if test.appended == ledger.EventContinued {
				require.True(t, tab.LastEvent.Equal(runStart.Add(2400*time.Millisecond)), "a continuation is dated when the transcript says the stop ended")
			}
		})
	}
}

func TestRunWaitRefuses(t *testing.T) {
	directory := seedTab(t)
	tests := []struct {
		args        []string
		code        int
		environment map[string]string
		name        string
		stderr      string
	}{
		{args: []string{"--for", "soon"}, code: 2, name: "--for no time", stderr: "ele: --for takes a time like 90s or 10m, not \"soon\"\n"},
		{args: []string{"--for", "0s"}, code: 2, name: "--for no time at all", stderr: "ele: --for takes a time like 90s or 10m, not \"0s\"\n"},
		{args: []string{"--run", "order-20261211-7"}, code: 1, name: "a run that is unknown", stderr: "ele: no run order-20261211-7\n"},
		{code: 1, environment: map[string]string{"ELE_RUN": runTestID, "ELE_RUN_TAB": "t1"}, name: "in a run tab", stderr: "ele: run wait is the coordinator's; a tab reports and asks\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for name, value := range test.environment {
				t.Setenv(name, value)
			}
			stdout, stderr, code := shortWait(t, test.args...)
			require.Equal(t, test.code, code)
			require.Empty(t, stdout)
			require.Equal(t, test.stderr, stderr)
		})
	}

	t.Run("while another wait is armed", func(t *testing.T) {
		unlock, held, err := ledger.TryWait(directory)
		require.NoError(t, err)
		require.True(t, held)
		stdout, stderr, code := shortWait(t, "--for", "20ms")
		require.Equal(t, 1, code)
		require.Empty(t, stdout)
		require.Equal(t, "ele: a wait is armed for run "+runTestID+"\n", stderr)

		unlock()
		stdout, _, code = shortWait(t, "--for", "20ms")
		require.Equal(t, 0, code)
		require.Equal(t, "Nothing new in 20ms.\n", stdout, "a wait that returned holds the run no longer")
	})

	t.Run("a run that has ended", func(t *testing.T) {
		require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventDone}))
		_, stderr, code := shortWait(t, "--run", runTestID)
		require.Equal(t, 1, code)
		require.Equal(t, "ele: run "+runTestID+" has ended\n", stderr)
	})
}

func TestRunWaitReturnsOnEachCallForTheCoordinator(t *testing.T) {
	question := ledger.Event{ID: "q1", Kind: ledger.EventQuestion, Tab: "t1", Text: "Tea?"}
	answer := ledger.Event{Answer: "Tea", By: "user", ID: "q1", Kind: ledger.EventAnswer}
	asked := "question q1 from t1 (gateway/checkout-flow add-endpoint): Tea?\n" + waitTell("[q1 gateway/checkout-flow add-endpoint] Tea?") + waitNext("ele run answer --run "+runTestID+` q1 -- "<label>"`)
	landed := "commit: t1 abc1234 feat: add the endpoint\n" + waitTell("Tab t1's commit abc1234 landed: feat: add the endpoint. It waits in the push queue.")
	boundaryTell := " It ticks an item another plan waits on or ends its batch, so each plan tied to it is due an alignment pass."
	boundary := "commit: t1 abc1234 feat: add the endpoint (a boundary)\n" + waitTell("Tab t1's commit abc1234 landed: feat: add the endpoint. It waits in the push queue."+boundaryTell) + waitNext("ele run align --run "+runTestID)
	misaligned := "misaligned: notes/order-page, by t2: The page reads a field the endpoint dropped.\n" + waitTell("Tab t2 found notes/order-page misaligned: The page reads a field the endpoint dropped.") + waitNext("ele run align --run "+runTestID)
	silent := "stale: t1 has recorded nothing for 15m while working\n" + waitTell(tabOneWindow+" has recorded nothing for 15 minutes while working: it may be dead, or idle while a command it started, such as a dev server, keeps running; look at that window.")
	tests := []struct {
		after  time.Duration
		events []ledger.Event
		name   string
		stdout string
	}{
		{events: []ledger.Event{{Boundary: true, By: ledger.ByRun, Commit: "abc1234def5678", Kind: ledger.EventCommit, Subject: "feat: add the endpoint", Tab: "t1"}}, name: "a boundary ele run commit made", stdout: boundary},
		{
			events: []ledger.Event{
				{Commit: "abc1234def5678", Kind: ledger.EventCommit, Subject: "feat: add the endpoint", Tab: "t1"},
				{Boundary: true, By: ledger.ByRun, Commit: "abc1234def5678", Kind: ledger.EventCommit, Subject: "feat: add the endpoint", Tab: "t1"},
			},
			name:   "a boundary recorded with nobody, then as ele run commit's",
			stdout: boundary,
		},
		{after: 2*time.Minute + time.Second, events: []ledger.Event{{Kind: ledger.EventCleared, Tab: "t1"}}, name: "a cleared tab with no successor past its time", stdout: "stale: t1 has not bound within 2m of its /clear\n" + waitTell(tabOneWindow+" has not started its session within 2 minutes of its /clear: a trust or login dialog there is yours to answer.")},
		{events: []ledger.Event{{Commit: "abc1234def5678", Kind: ledger.EventCommit, Subject: "feat: add the endpoint", Tab: "t1"}}, name: "a commit ele run commit did not make", stdout: "commit: t1 abc1234 feat: add the endpoint (made outside ele run commit)\n" + waitTell("Commit abc1234 in tab t1's checkout was made outside the run, not by the tab: feat: add the endpoint.")},
		{events: []ledger.Event{{By: ledger.ByRun, Commit: "abc1234def5678", Kind: ledger.EventCommit, Subject: "feat: add the endpoint", Tab: "t1"}}, name: "a commit ele run commit made", stdout: landed},
		{
			events: []ledger.Event{
				{Commit: "abc1234def5678", Kind: ledger.EventCommit, Subject: "feat: add the endpoint", Tab: "t1"},
				{By: ledger.ByRun, Commit: "abc1234def5678", Kind: ledger.EventCommit, Subject: "feat: add the endpoint", Tab: "t1"},
			},
			name:   "a commit recorded with nobody, then as ele run commit's, in one wake",
			stdout: landed,
		},
		{
			events: []ledger.Event{
				{Commit: "abc1234def5678", Kind: ledger.EventCommit, Subject: "feat: add the endpoint", Tab: "t1"}, {Kind: ledger.EventWaited, Through: 4},
				{By: ledger.ByRun, Commit: "abc1234def5678", Kind: ledger.EventCommit, Subject: "feat: add the endpoint", Tab: "t1"},
			},
			name:   "a commit told as made outside, then recorded as ele run commit's",
			stdout: "commit: t1 abc1234 feat: add the endpoint (the tab's own, by ele run commit; told before as made outside)\n" + waitTell("Tab t1 made commit abc1234 after all, by ele run commit, though it was told as made outside the run: feat: add the endpoint."),
		},
		{
			events: []ledger.Event{
				{Item: "alignment", Kind: ledger.EventSpawn, Plans: []string{"notes/order-page"}, Tab: "t2"}, {Kind: ledger.EventBind, Session: "s2", Tab: "t2"},
				{ID: "v1", Kind: ledger.EventAligned, Plan: "notes/order-page", Tab: "t2", Verdict: ledger.VerdictHolds},
				{Kind: ledger.EventGone, Reason: "other", Tab: "t2"},
			},
			name:   "a gone read-only tab with each verdict recorded",
			stdout: "gone: t2 (other)\n" + waitTell("Tab t2's session ended after it recorded each verdict."),
		},
		{
			events: []ledger.Event{
				{Item: "alignment", Kind: ledger.EventSpawn, Plans: []string{"gateway/checkout-flow", "notes/order-page"}, Tab: "t2"}, {Kind: ledger.EventBind, Session: "s2", Tab: "t2"},
				{ID: "v1", Kind: ledger.EventAligned, Plan: "gateway/checkout-flow", Tab: "t2", Verdict: ledger.VerdictHolds},
				{Kind: ledger.EventGone, Reason: "other", Tab: "t2"},
			},
			name:   "a gone read-only tab with a verdict still owed",
			stdout: "gone: t2 (other)\n" + waitTell("Tab t2's session ended before it recorded a verdict on notes/order-page."),
		},
		{events: []ledger.Event{{Kind: ledger.EventGone, Reason: "other", Tab: "t1"}}, name: "a gone tab", stdout: "gone: t1 (other)\n" + waitTell("Tab t1's session ended before its item gateway/checkout-flow add-endpoint was closed.")},
		{events: []ledger.Event{{Kind: ledger.EventGone, Tab: "t1"}}, name: "a gone tab that gave no reason", stdout: "gone: t1 (no reason given)\n" + waitTell("Tab t1's session ended before its item gateway/checkout-flow add-endpoint was closed.")},
		{
			events: []ledger.Event{
				{Boundary: true, Commit: "abc1234def5678", Kind: ledger.EventCommit, Subject: "feat: add the endpoint", Tab: "t1"}, {Kind: ledger.EventWaited, Through: 4},
				{Item: "alignment", Kind: ledger.EventSpawn, Landed: 1, Plans: []string{"notes/order-page"}, Tab: "t2"}, {Kind: ledger.EventBind, Session: "s2", Tab: "t2"},
				{ID: "v1", Kind: ledger.EventAligned, Plan: "notes/order-page", Tab: "t2", Text: "The page reads a field the endpoint dropped.", Verdict: ledger.VerdictMisaligned},
			},
			name:   "a misaligned verdict",
			stdout: misaligned,
		},
		{
			events: []ledger.Event{
				{Boundary: true, Commit: "abc1234def5678", Kind: ledger.EventCommit, Subject: "feat: add the endpoint", Tab: "t1"}, {Kind: ledger.EventWaited, Through: 4},
				{Item: "alignment", Kind: ledger.EventSpawn, Landed: 1, Plans: []string{"notes/order-page"}, Tab: "t2"}, {Kind: ledger.EventBind, Session: "s2", Tab: "t2"},
				{ID: "v1", Kind: ledger.EventAligned, Plan: "notes/order-page", Tab: "t2", Text: "The page reads a field the endpoint dropped.", Verdict: ledger.VerdictMisaligned},
				{Boundary: true, By: ledger.ByRun, Commit: "fed9876cba5432", Kind: ledger.EventCommit, Subject: "fix: keep the field", Tab: "t1"},
			},
			name: "a misaligned verdict a later boundary passed",
			stdout: "commit: t1 fed9876 fix: keep the field (a boundary)\n" + waitTell("Tab t1's commit fed9876 landed: fix: keep the field. It waits in the push queue."+boundaryTell) +
				waitNext("ele run align --run "+runTestID),
		},
		{
			events: []ledger.Event{
				{Boundary: true, Commit: "abc1234def5678", Kind: ledger.EventCommit, Subject: "feat: add the endpoint", Tab: "t1"}, {Kind: ledger.EventWaited, Through: 4},
				{Item: "alignment", Kind: ledger.EventSpawn, Landed: 1, Plans: []string{"notes/order-page"}, Tab: "t2"}, {Kind: ledger.EventBind, Session: "s2", Tab: "t2"},
				{ID: "v1", Kind: ledger.EventAligned, Plan: "notes/order-page", Tab: "t2", Text: "The page reads a field the endpoint dropped.", Verdict: ledger.VerdictMisaligned},
				{By: ledger.ByRun, Commit: "fed9876cba5432", Kind: ledger.EventCommit, Subject: "fix: keep the field", Tab: "t1"},
			},
			name:   "a misaligned verdict standing past a later commit short of a boundary",
			stdout: misaligned + "commit: t1 fed9876 fix: keep the field\n" + waitTell("Tab t1's commit fed9876 landed: fix: keep the field. It waits in the push queue."),
		},
		{events: []ledger.Event{{Kind: ledger.EventPermission, Tab: "t1", Text: "Claude needs your permission to use Bash"}}, name: "a permission wait", stdout: "permission: t1 waits on a permission prompt: Claude needs your permission to use Bash\n" + waitTell(tabOneWindow+" waits on a permission prompt: Claude needs your permission to use Bash. You answer it in that window; Claude cannot answer it for you.")},
		{events: []ledger.Event{question}, name: "a question", stdout: asked},
		{
			events: []ledger.Event{{From: "terminal", Kind: ledger.EventNote, Text: "An old note."}, {Kind: ledger.EventWaited, Through: 4}, {From: "tab t1", Kind: ledger.EventNote, Text: "Staging is down."}, question},
			name:   "a question, with the notes filed since the last wait",
			stdout: asked + "Notes:\n- 2026-12-11 10:00Z from tab t1: Staging is down.\n" + waitTell("A note from tab t1: Staging is down."),
		},
		{
			events: []ledger.Event{{Kind: ledger.EventCommitRefused, Tab: "t1", Text: "run commit: is off; the user turns it on outside a session: ele config set run_commits true"}},
			name:   "a refused commit",
			stdout: "refused: t1 (gateway/checkout-flow add-endpoint): ele run commit: is off; the user turns it on outside a session: ele config set run_commits true\n" + waitTell("Tab t1's commit was refused and nothing was committed: ele run commit: is off; the user turns it on outside a session: ele config set run_commits true. The tab retries once that is settled, or asks you about it."),
		},
		{events: []ledger.Event{{Kind: ledger.EventReport, Tab: "t1", Text: "Added the endpoint.\nTests pass."}}, name: "a report, by its first line", stdout: "report from t1 (gateway/checkout-flow add-endpoint): Added the endpoint.\n" + waitTell("Tab t1 reported on gateway/checkout-flow add-endpoint: Added the endpoint.") + waitNext("ele run status --run "+runTestID+" --tab t1")},
		{after: 15*time.Minute + time.Second, events: []ledger.Event{{Kind: ledger.EventStop, Tab: "t1", Transcript: "/p/absent.jsonl"}}, name: "a stopped tab whose stop never ends, past its time", stdout: "stale: t1 stopped 15m ago and its transcript records no end to that stop\n" + waitTell(tabOneWindow+" stopped 15 minutes ago and has recorded nothing since: it may be dead; look at that window.")},
		{events: []ledger.Event{{Kind: ledger.EventStop, Tab: "t1"}, {Kind: ledger.EventIdle, Stopped: runStart, Tab: "t1"}}, name: "a tab idle with neither a report nor a question", stdout: "idle: t1 is idle with neither a report nor an open question\n" + waitTell(tabOneWindow+" stopped with neither a report nor an open question.")},
		{
			events: []ledger.Event{{Kind: ledger.EventReport, Tab: "t1", Text: "Added the endpoint."}, {Kind: ledger.EventStop, Tab: "t1"}, {Kind: ledger.EventWaited, Through: 5}, {Kind: ledger.EventIdle, Stopped: runStart, Tab: "t1"}},
			name:   "a tab idle, reported and not committed",
			stdout: "idle: t1 is idle, reported and not committed\n" + waitTell(tabOneWindow+" reported gateway/checkout-flow add-endpoint and stopped with no commit of its own since.") + waitNext("ele run status --run "+runTestID+" --tab t1"),
		},
		{after: 2*time.Minute + time.Second, events: []ledger.Event{{Kind: ledger.EventSpawn, Peer: "ele-" + runTestID + "-t2", Tab: "t2"}}, name: "a tab not bound past its time", stdout: "stale: t2 has not bound within 2m of its spawn\n" + waitTell("Tab t2, window ele-"+runTestID+"-t2, has not started its session within 2 minutes of being opened: a trust or login dialog there is yours to answer.")},
		{after: 15*time.Minute + time.Second, name: "a working tab silent past its time", stdout: silent},
		{after: 5*time.Minute + time.Second, events: []ledger.Event{question, answer, {Kind: ledger.EventWaited, Through: 5}}, name: "an answer undelivered past its time", stdout: "stale: the answer to q1 has gone undelivered to t1 for 5m\n" + waitTell(tabOneWindow+" has not taken its answer to q1 for 5 minutes.")},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory := seedTab(t, test.events...)
			before, err := ledger.Read(directory)
			require.NoError(t, err)
			ledger.Clock = func() time.Time { return runStart.Add(test.after) }

			stdout, stderr, code := shortWait(t, "--for", "2s")

			require.Equal(t, 0, code, stderr)
			require.Empty(t, stderr)
			require.Equal(t, test.stdout, stdout)
			require.Equal(t, len(before), foldRun(t, directory).Waited, "the wait marks what it read as told")
		})
	}

	t.Run("a commit past a tab's base", func(t *testing.T) {
		checkout := t.TempDir()
		head := func() string {
			output, err := exec.Command("git", "-C", checkout, "rev-parse", "HEAD").Output()
			require.NoError(t, err)
			return strings.TrimSpace(string(output))
		}
		runGit(t, checkout, "init", "--quiet")
		runGit(t, checkout, "commit", "--quiet", "--allow-empty", "-m", "docs: the base")
		base := head()
		runGit(t, checkout, "commit", "--quiet", "--allow-empty", "-m", "feat: add the endpoint")
		seedTab(t, ledger.Event{Base: base, Checkout: checkout, Kind: ledger.EventSpawn, Tab: "t2", Writes: true}, ledger.Event{Kind: ledger.EventBind, Session: "s2", Tab: "t2"})

		stdout, stderr, code := shortWait(t, "--for", "2s")

		require.Equal(t, 0, code, stderr)
		require.Equal(t, "commit: t2 "+head()[:7]+" feat: add the endpoint (made outside ele run commit)\n", waitLines(stdout))
	})

	t.Run("a stop a hook continued, silent past its time", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "s1.jsonl")
		writeFile(t, path, stopSummaryLine("2026-12-11T10:00:02.400Z", `"hookAdditionalContext":["Checkpoint the change first."]`))
		require.NoError(t, os.Chtimes(path, runStart.Add(2400*time.Millisecond), runStart.Add(2400*time.Millisecond)))
		seedTab(t, ledger.Event{Kind: ledger.EventStop, Tab: "t1", Transcript: path})
		ledger.Clock = func() time.Time { return runStart.Add(15*time.Minute + 3*time.Second) }

		stdout, stderr, code := shortWait(t, "--for", "2s")

		require.Equal(t, 0, code, stderr)
		require.Equal(t, "stale: t1 has recorded nothing for 15m while working\n"+waitTell(tabOneWindow+" has recorded nothing for 15 minutes while working: it may be dead, or idle while a command it started, such as a dev server, keeps running; look at that window."), stdout)
	})

	t.Run("a working tab no hook has run for, its transcript written since", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "s1.jsonl")
		writeFile(t, path, `{"type":"assistant","message":{"role":"assistant","content":"Reading."}}`+"\n")
		require.NoError(t, os.Chtimes(path, runStart.Add(10*time.Minute), runStart.Add(10*time.Minute)))
		seedTab(t, ledger.Event{Kind: ledger.EventBind, Session: "s1", Tab: "t1", Transcript: path})
		ledger.Clock = func() time.Time { return runStart.Add(20 * time.Minute) }

		stdout, stderr, code := shortWait(t, "--for", "30ms")

		require.Equal(t, 0, code, stderr)
		require.Equal(t, "Nothing new in 30ms.\n", stdout)
	})
}

func TestRunWaitTellsAStaleConditionOnce(t *testing.T) {
	tests := []struct {
		after  time.Duration
		events []ledger.Event
		name   string
		stdout string
	}{
		{
			events: []ledger.Event{{Kind: ledger.EventReport, Tab: "t1", Text: "Added the endpoint."}, {Kind: ledger.EventStop, Tab: "t1"}, {Kind: ledger.EventWaited, Through: 5}, {Kind: ledger.EventIdle, Stopped: runStart, Tab: "t1"}},
			name:   "a tab idle, reported and not committed",
			stdout: "idle: t1 is idle, reported and not committed\n",
		},
		{after: 3 * time.Minute, events: []ledger.Event{{Kind: ledger.EventSpawn, Tab: "t2"}}, name: "a tab not bound", stdout: "stale: t2 has not bound within 2m of its spawn\n"},
		{after: 16 * time.Minute, name: "a working tab gone silent", stdout: "stale: t1 has recorded nothing for 15m while working\n"},
		{
			after:  6 * time.Minute,
			events: []ledger.Event{{ID: "q1", Kind: ledger.EventQuestion, Tab: "t1", Text: "Tea?"}, {Answer: "Tea", By: "user", ID: "q1", Kind: ledger.EventAnswer}, {Kind: ledger.EventWaited, Through: 5}},
			name:   "an answer undelivered",
			stdout: "stale: the answer to q1 has gone undelivered to t1 for 5m\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			seedTab(t, test.events...)
			ledger.Clock = func() time.Time { return runStart.Add(test.after) }

			stdout, stderr, code := shortWait(t, "--for", "2s")
			require.Equal(t, 0, code, stderr)
			require.Equal(t, test.stdout, waitLines(stdout))

			stdout, stderr, code = shortWait(t, "--for", "20ms")
			require.Equal(t, 0, code, stderr)
			require.Equal(t, "Nothing new in 20ms.\n", stdout)
		})
	}
}

func TestRunWaitTellsEachThingOnce(t *testing.T) {
	directory := seedTab(t, ledger.Event{ID: "q1", Kind: ledger.EventQuestion, Tab: "t1", Text: "Tea?"})
	wait := func(want string) {
		t.Helper()
		stdout, stderr, code := shortWait(t, "--for", "20ms")
		require.Equal(t, 0, code, stderr)
		require.Equal(t, want, waitLines(stdout))
	}
	minute := 0
	turn := func(tab string, events ...ledger.Event) {
		t.Helper()
		at := runStart.Add(time.Duration(minute) * time.Minute)
		minute++
		ledger.Clock = func() time.Time { return at }
		for _, event := range append(events, ledger.Event{Kind: ledger.EventStop}, ledger.Event{Kind: ledger.EventIdle, Stopped: at}) {
			if event.Kind != ledger.EventAnswer {
				event.Tab = tab
			}
			require.NoError(t, ledger.Append(directory, event))
		}
	}
	// A stop the wait read as not the turn's end: a hook continued it, or a launch of the tab's own was still out.
	stopped := func(kind string) []ledger.Event {
		return []ledger.Event{{Kind: ledger.EventPrompt}, {Kind: ledger.EventStop}, {Kind: kind, Stopped: runStart.Add(time.Duration(minute) * time.Minute)}}
	}
	prompt := ledger.Event{Kind: ledger.EventPrompt}
	nothing := "Nothing new in 20ms.\n"
	unreported := "idle: t1 is idle with neither a report nor an open question\n"
	uncommitted := "idle: t1 is idle, reported and not committed\n"
	short := "idle: t1 is idle, committed short of done\n"

	wait("question q1 from t1 (gateway/checkout-flow add-endpoint): Tea?\n")
	wait(nothing)

	turn("t1", ledger.Event{Answer: "Tea", By: "user", ID: "q1", Kind: ledger.EventAnswer}, ledger.Event{ID: "q1", Kind: ledger.EventDelivered})
	wait(unreported)
	wait(nothing)

	turn("t1", prompt)
	wait(nothing)
	turn("t1", stopped(ledger.EventBackground)...)
	wait(nothing)
	turn("t1", stopped(ledger.EventContinued)...)
	wait(nothing)
	turn("t1", ledger.Event{Kind: ledger.EventCleared}, ledger.Event{Kind: ledger.EventBind, Session: "s1"}, prompt)
	wait(nothing)
	turn("t1", prompt, ledger.Event{Kind: ledger.EventPermission, Text: "Claude needs your permission to use Bash"})
	wait("permission: t1 waits on a permission prompt: Claude needs your permission to use Bash\n")

	turn("t1", prompt, ledger.Event{Kind: ledger.EventReport, Short: true, Text: "Added the endpoint; staging is next."})
	wait("report from t1 (gateway/checkout-flow add-endpoint): Added the endpoint; staging is next.\n" + uncommitted)
	wait(nothing)
	turn("t1", prompt)
	wait(nothing)

	turn("t1", prompt, ledger.Event{Kind: ledger.EventCommitRefused, Text: "run commit: is off"})
	wait("refused: t1 (gateway/checkout-flow add-endpoint): ele run commit: is off\n" + uncommitted)
	turn("t1", prompt, ledger.Event{By: ledger.ByRun, Commit: "abc1234def5678", Kind: ledger.EventCommit, Short: true, Subject: "feat: add the endpoint"})
	wait("commit: t1 abc1234 feat: add the endpoint\n" + short)
	turn("t1", prompt)
	wait(nothing)

	turn("t1", prompt, ledger.Event{ID: "q2", Kind: ledger.EventQuestion, Text: "Coffee?"})
	wait("question q2 from t1 (gateway/checkout-flow add-endpoint): Coffee?\n")
	turn("t1", ledger.Event{Answer: "Coffee", By: "user", ID: "q2", Kind: ledger.EventAnswer}, ledger.Event{ID: "q2", Kind: ledger.EventDelivered})
	wait(short)
	wait(nothing)

	both := []string{"gateway/checkout-flow", "notes/order-page"}
	turn("t2", ledger.Event{Item: "alignment", Kind: ledger.EventSpawn, Plans: both}, ledger.Event{Kind: ledger.EventBind, Session: "s2"})
	wait("idle: t2 is idle with no verdict on gateway/checkout-flow, notes/order-page\n")
	turn("t2", prompt)
	wait(nothing)
	turn("t2", prompt, ledger.Event{Kind: ledger.EventAligned, Plan: both[0], Verdict: ledger.VerdictHolds})
	wait("idle: t2 is idle with no verdict on notes/order-page\n")
	wait(nothing)

	turn("t2", prompt, ledger.Event{ID: "v1", Kind: ledger.EventAligned, Plan: both[1], Text: "The page reads a dropped field.", Verdict: ledger.VerdictMisaligned})
	wait("closed: t2 (alignment)\n")
	turn("t1", prompt, ledger.Event{ID: "v1", Kind: ledger.EventDelivered})
	wait(short)
	wait(nothing)
}

func TestRunWaitTellsOnceOfAWindowThatWouldNotClose(t *testing.T) {
	directory, launcher := seedFinishing(t)
	launcher.failure = errors.New("no Rex session\n  rex: exit 1")
	require.NoError(t, ledger.Append(directory, ledger.Event{ID: "q2", Kind: ledger.EventQuestion, Tab: "t5", Text: "Coffee?"}))

	stdout, stderr, code := shortWait(t)

	require.Equal(t, 0, code, stderr)
	require.Empty(t, stderr)
	require.Equal(t, "question q2 from t5 (notes/order-page list-orders): Coffee?\n"+waitTell("[q2 notes/order-page list-orders] Coffee?")+waitNext("ele run answer --run "+runTestID+` q2 -- "<label>"`)+
		finishingIdle+
		"stale: t1 is finished and its window would not close: no Rex session rex: exit 1\n"+waitTell("Tab t1 is finished, but its window ele-"+runTestID+"-t1 would not close: no Rex session rex: exit 1. Close that window yourself.")+
		"stale: t2 is finished and its window would not close: no Rex session rex: exit 1\n"+waitTell("Tab t2 is finished, but its window ele-"+runTestID+"-t2 would not close: no Rex session rex: exit 1. Close that window yourself.")+
		"closed: t8 (notes/order-page show-order)\n"+waitTell("Tab t8's item notes/order-page show-order is reported and committed, and its window is closed.")+waitNext("ele run next --run "+runTestID), stdout, "another tab's question is still told")
	require.Equal(t, []string{"w1", "w2"}, launcher.closed)
	require.Equal(t, []string{"t3", "t4", "t5", "t6", "t7"}, liveTabs(foldRun(t, directory)), "a tab is recorded closed before its window is")

	stdout, _, code = shortWait(t, "--for", "20ms")
	require.Equal(t, 0, code)
	require.Equal(t, "Nothing new in 20ms.\n", stdout, "it is told once")
	require.Equal(t, []string{"w1", "w2"}, launcher.closed, "and not tried again")
}

func callHook(t *testing.T, name string, input string) (string, string, int) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := runsCommand(context.Background(), []string{"hook", name}, strings.NewReader(input), &stdout, &stderr)
	return stdout.String(), stderr.String(), code
}

func foldRun(t *testing.T, directory string) ledger.State {
	t.Helper()
	events, err := ledger.Read(directory)
	require.NoError(t, err)
	return ledger.Fold(events)
}

func inRunTab(t *testing.T, tab string, session string) {
	t.Helper()
	t.Setenv("ELE_RUN", runTestID)
	t.Setenv("ELE_RUN_TAB", tab)
	t.Setenv("CLAUDE_CODE_SESSION_ID", session)
}

func pinRunClock(t *testing.T) {
	t.Helper()
	clock := ledger.Clock
	t.Cleanup(func() { ledger.Clock = clock })
	ledger.Clock = func() time.Time { return runStart }
}

func runHome(t *testing.T) string {
	t.Helper()
	t.Setenv("ELE_HOME", filepath.Join(t.TempDir(), "data"))
	t.Setenv("CLAUDE_CODE_SESSION_ID", "")
	root, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	t.Chdir(root)
	pinRunClock(t)
	return root
}

func seedRun(t *testing.T, id string, events ...ledger.Event) string {
	t.Helper()
	directory := ledger.Directory(os.Getenv("ELE_HOME"), id)
	for _, event := range events {
		require.NoError(t, ledger.Append(directory, event))
	}
	return directory
}

func seedTab(t *testing.T, events ...ledger.Event) string {
	t.Helper()
	root := runHome(t)
	return seedRun(t, runTestID, append([]ledger.Event{
		{Kind: ledger.EventStart, Ref: runRef, Root: root, Spec: specPath},
		{Item: "add-endpoint", Kind: ledger.EventSpawn, Path: ".documentation/plans/checkout-flow.md", Peer: "ele-" + runTestID + "-t1", Plan: "gateway/checkout-flow", Tab: "t1", Writes: true},
		{Kind: ledger.EventBind, Session: "s1", Tab: "t1"},
	}, events...)...)
}

func shortWait(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	pass := waitPass
	t.Cleanup(func() { waitPass = pass })
	waitPass = 2 * time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var stdout, stderr bytes.Buffer
	code := run(ctx, append([]string{"run", "wait"}, args...), &stdout, &stderr)
	return stdout.String(), stderr.String(), code
}

func stopSummaryLine(timestamp string, rest string) string {
	return `{"type":"system","subtype":"stop_hook_summary","hookCount":6,"hookErrors":[],"preventedContinuation":false,"stopReason":"","timestamp":"` + timestamp + `",` + rest + `}` + "\n"
}

// waitLines drops each line's tell and next, for a test of what is told rather than how.
func waitLines(output string) string {
	var kept strings.Builder
	for line := range strings.Lines(output) {
		if !strings.HasPrefix(line, "  tell: ") && !strings.HasPrefix(line, "  next: ") {
			kept.WriteString(line)
		}
	}
	return kept.String()
}

func waitNext(command string) string {
	return "  next: " + command + "\n"
}

func waitTell(message string) string {
	return "  tell: " + message + "\n"
}
