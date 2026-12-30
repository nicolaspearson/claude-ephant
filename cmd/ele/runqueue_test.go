package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	ledger "github.com/nicolaspearson/claude-ephant/internal/run"
)

const misalignedFinding = "the endpoint must return the order's total, not -1"

func TestRunActionRefuses(t *testing.T) {
	added := ledger.Event{Action: "deploy", ID: "a1", Kind: ledger.EventAction, Text: "Deploy the gateway."}
	tests := []struct {
		args        []string
		code        int
		environment map[string]string
		events      []ledger.Event
		name        string
		stderr      string
	}{
		{args: []string{"add", "rollout", "Roll it out."}, code: 2, name: "a kind that is none of the three", stderr: "ele run action add [--run <id>] <deploy|message|approval> <text>...\n"},
		{args: []string{"add", "deploy", "Deploy the gateway."}, code: 1, environment: map[string]string{"ELE_RUN": runTestID}, events: []ledger.Event{{Kind: ledger.EventAbort}}, name: "a run that has ended", stderr: "ele: run " + runTestID + " has ended\n"},
		{args: []string{"done", "a1"}, code: 1, events: []ledger.Event{added, {ID: "a1", Kind: ledger.EventActionDone}}, name: "an action already done", stderr: "ele: a1 is already done\n"},
		{args: []string{"done", "a9"}, code: 1, events: []ledger.Event{added}, name: "an action the run does not have", stderr: "ele: run " + runTestID + " has no action a9\n"},
		{args: []string{"add", "deploy"}, code: 2, name: "an action with no text", stderr: "ele run action add [--run <id>] <deploy|message|approval> <text>...\n"},
		{args: []string{"add", "deploy", "Deploy the gateway."}, code: 1, environment: map[string]string{"ELE_RUN_TAB": "t1"}, name: "in a run tab", stderr: "ele: run action is the coordinator's; a tab reports and asks\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory := seedTab(t, test.events...)
			for name, value := range test.environment {
				t.Setenv(name, value)
			}
			before, err := ledger.Read(directory)
			require.NoError(t, err)

			stdout, stderr, code := runSplit(t, append([]string{"run", "action"}, test.args...)...)

			require.Equal(t, test.code, code, stderr)
			require.Empty(t, stdout)
			require.Contains(t, stderr, test.stderr)
			after, err := ledger.Read(directory)
			require.NoError(t, err)
			require.Equal(t, before, after, "a refused action records nothing")
		})
	}
}

func TestRunActionStaysListedUntilClosed(t *testing.T) {
	spawnFixture(t)
	headline := "Run " + runTestID + " of " + runRef + ": manual, 0 tabs live.\n"
	listed := func(command ...string) string {
		t.Helper()
		stdout, stderr, code := runSplit(t, append([]string{"run"}, command...)...)
		require.Equal(t, 0, code, stderr)
		return stdout
	}

	require.Equal(t, "Action a1 open until ele run action done a1.\n", listed("action", "add", "deploy", "Deploy the  gateway", "to staging."))
	require.Equal(t, "Action a2 open until ele run action done a2.\n", listed("action", "add", "approval", "Ask Sam to approve the migration."))
	both := "Actions:\n- a1 deploy: Deploy the gateway to staging.\n- a2 approval: Ask Sam to approve the migration.\n"
	require.Equal(t, headline+both, listed("status"))
	require.Equal(t, "Queue for run "+runTestID+":\nNo tab has written in a checkout, so nothing is queued.\n"+both, listed("queue"))

	require.Equal(t, "Action a1 is done.\n", listed("action", "done", "a1"))
	require.Equal(t, headline+"Actions:\n- a2 approval: Ask Sam to approve the migration.\n", listed("status"), "an action is listed until the user closes it, and no longer")

	listed("action", "done", "a2")
	require.Equal(t, headline, listed("status"))
}

func TestRunAlignOpensAOneOffWritingTabWhereNoItemTabIs(t *testing.T) {
	finding := func(t *testing.T, tab string, session string) string {
		t.Helper()
		inRunTab(t, tab, session)
		stdout, stderr, code := callHook(t, "prompt", `{"session_id":"`+session+`"}`)
		require.Equal(t, 0, code, stderr)
		if stdout == "" {
			return ""
		}
		var output struct {
			HookSpecificOutput struct {
				AdditionalContext string `json:"additionalContext"`
			} `json:"hookSpecificOutput"`
		}
		require.NoError(t, json.Unmarshal([]byte(stdout), &output))
		return output.HookSpecificOutput.AdditionalContext
	}

	t.Run("where no tab writes in the plan's checkout", func(t *testing.T) {
		gateway, _, launcher, commit := misalignedGateway(t, false)
		directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
		peer := "ele-" + runTestID + "-t3"

		stdout, stderr, code := runSplit(t, "run", "align")

		require.Equal(t, 0, code, stderr)
		require.Equal(t, "Opened t3 to apply the findings for gateway/checkout-flow in "+gateway+": peer "+peer+".\n", stdout)
		require.Len(t, launcher.opened, 2)
		opened := launcher.opened[1]
		require.Equal(t, []string{"claude", "-n", peer, "--", "/ele:plan run tab t3 of run " + runTestID + ": apply the alignment findings for checkout-flow.md, the plan only."}, opened.Arguments)
		require.Equal(t, gateway, opened.Directory)
		require.NotContains(t, opened.Environment, "ELE_RUN_READONLY=1", "the tab that edits the plan writes")
		require.Contains(t, opened.Environment, `ELE_RUN_DENY=["task deploy*"]`)
		tab := foldRun(t, directory).Tab("t3")
		require.Equal(t, []string{headOf(t, gateway), gateway, "align-1", "checkout-flow.md", "gateway/checkout-flow"}, []string{tab.Base, tab.Checkout, tab.Item, tab.Path, tab.Plan})
		require.True(t, tab.Writes)

		stdout, stderr, code = runSplit(t, "run", "align")
		require.Equal(t, 0, code, stderr)
		require.Equal(t, "gateway/checkout-flow: its finding goes to tab t3, writing in "+gateway+", at that tab's next prompt\n", stdout)
		require.Len(t, launcher.opened, 2, "one tab applies a finding")

		require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventBind, Session: "s3", Tab: "t3"}))
		require.Equal(t, "From the coordinator of run "+runTestID+":\n- v1: gateway/checkout-flow is misaligned after "+commit[:7]+": "+misalignedFinding+" (found by t2)", finding(t, "t3", "s3"))
		require.Empty(t, finding(t, "t3", "s3"), "a finding is delivered once")
	})

	t.Run("where no tab writes there, with run_tab_model set", func(t *testing.T) {
		_, _, launcher, _ := misalignedGateway(t, false)
		writeFile(t, filepath.Join(os.Getenv("ELE_HOME"), "config.json"), `{"profiles": {"claude": {"run_tab_model": "sonnet"}}}`)

		_, stderr, code := runSplit(t, "run", "align")

		require.Equal(t, 0, code, stderr)
		require.Len(t, launcher.opened, 2)
		require.Equal(t, []string{"claude", "-n", "ele-" + runTestID + "-t3", "--model", "sonnet", "--", "/ele:plan run tab t3 of run " + runTestID + ": apply the alignment findings for checkout-flow.md, the plan only."}, launcher.opened[1].Arguments, "an alignment tab takes the option as a spawned one does")
	})

	t.Run("where another plan's commit lands before the tab reads its finding", func(t *testing.T) {
		_, notesRepository, _, commit := misalignedGateway(t, false)
		directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
		_, stderr, code := runSplit(t, "run", "align")
		require.Equal(t, 0, code, stderr)
		require.Equal(t, []string{"v1"}, foldRun(t, directory).Tab("t3").Findings)
		events, err := ledger.Read(directory)
		require.NoError(t, err)
		ties := slices.DeleteFunc(events, func(event ledger.Event) bool { return event.Kind != ledger.EventTies })
		require.Len(t, ties, 1, "ties unchanged since t2's spawn are not written again")
		commitIn(t, notesRepository, "list.go", "feat: list the orders")

		stdout, stderr, code := runSplit(t, "run", "status")

		require.Equal(t, 0, code, stderr)
		require.Contains(t, stdout, "misaligned: "+misalignedFinding)
		require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventBind, Session: "s3", Tab: "t3"}))
		require.Equal(t, "From the coordinator of run "+runTestID+":\n- v1: gateway/checkout-flow is misaligned after "+commit[:7]+": "+misalignedFinding+" (found by t2)", finding(t, "t3", "s3"), "the finding names the commit its reader judged")
	})

	t.Run("where an item's tab writes there, which is given the finding", func(t *testing.T) {
		gateway, _, launcher, commit := misalignedGateway(t, true)
		directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)

		stdout, stderr, code := runSplit(t, "run", "align")

		require.Equal(t, 0, code, stderr)
		require.Equal(t, "gateway/checkout-flow: its finding goes to tab t1, writing in "+gateway+", at that tab's next prompt\n", stdout)
		require.Len(t, launcher.opened, 2, "the item's tab and the read-only tab, and no third")

		require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventBind, Session: "s2", Tab: "t2"}))
		require.Empty(t, finding(t, "t2", "s2"), "a tab writing in another checkout is given nothing")
		require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventBind, Session: "s1", Tab: "t1"}))
		require.Equal(t, "From the coordinator of run "+runTestID+":\n- v1: gateway/checkout-flow is misaligned after "+commit[:7]+": "+misalignedFinding+" (found by t3)", finding(t, "t1", "s1"))
	})
}

func TestRunAlignRefusesATabOnAnotherProfileThanTheCoordinators(t *testing.T) {
	_, notesRepository, launcher := spawnFixture(t, "--launcher", "env CLAUDE_CONFIG_DIR=/p/hyve claude")
	home, err := filepath.EvalSymlinks(os.Getenv("HOME"))
	require.NoError(t, err)
	t.Setenv("HOME", home)
	directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
	require.NoError(t, ledger.Append(directory, ledger.Event{
		Base: headOf(t, notesRepository), Checkout: notesRepository, Item: "show-order", Kind: ledger.EventSpawn, Path: "order-page.md", Plan: "notes/order-page", Tab: "t1", Writes: true,
	}))
	boundaryIn(t, "t1", notesRepository, "order.go", "feat: show the order")

	stdout, stderr, code := runSplit(t, "run", "align")

	require.Equal(t, 1, code, stdout)
	require.Empty(t, stdout)
	require.Equal(t, "ele: run "+runTestID+"'s launcher env CLAUDE_CONFIG_DIR=/p/hyve claude starts tabs on /p/hyve, another Claude profile than this session's "+filepath.Join(home, ".claude")+
		", and a session reaches no peer on another profile: resume from a session started with env CLAUDE_CONFIG_DIR='/p/hyve' claude\n", stderr)
	require.Empty(t, launcher.opened)
}

func TestRunAlignWaitsForAReadOnlyTabThatCannotClearThePlan(t *testing.T) {
	align := func(t *testing.T) string {
		t.Helper()
		stdout, stderr, code := runSplit(t, "run", "align")
		require.Equal(t, 0, code, stderr)
		return stdout
	}

	t.Run("one opened before the commit", func(t *testing.T) {
		gateway, notesRepository, launcher := spawnFixture(t)
		spawnTab(t)
		boundaryIn(t, "t1", gateway, "endpoint.go", "feat: add the endpoint")
		require.Contains(t, align(t), "Opened t2, read-only, to judge notes/order-page in "+notesRepository)
		boundaryIn(t, "t1", gateway, "endpoint_test.go", "test: cover the endpoint")

		require.Equal(t, "notes/order-page: waits for tab t2, reading in "+notesRepository+", to close\n", align(t), "its verdict answers for the first commit alone")
		require.Len(t, launcher.opened, 2)
	})

	t.Run("one opened to judge another plan", func(t *testing.T) {
		gateway, notesRepository, launcher := spawnFixture(t)
		spawnTab(t)
		boundaryIn(t, "t1", gateway, "endpoint.go", "feat: add the endpoint")
		_, stderr, code := runSplit(t, "run", "status")
		require.Equal(t, 0, code, stderr)
		require.NoError(t, ledger.Append(ledger.Directory(os.Getenv("ELE_HOME"), runTestID), ledger.Event{
			Checkout: notesRepository, Item: "alignment", Kind: ledger.EventSpawn, Landed: 1, Paths: []string{"other.md"}, Plans: []string{"notes/other"}, Tab: "t2",
		}))

		require.Equal(t, "notes/order-page: waits for tab t2, reading in "+notesRepository+", to close\n", align(t), "ele run aligned would refuse t2 a verdict on it")
		require.Len(t, launcher.opened, 1)
	})
}

func TestRunAlignedAnswersForTheCommitItsTabWasOpenedAfter(t *testing.T) {
	gateway, _, _ := spawnFixture(t)
	directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
	spawnTab(t)
	first := boundaryIn(t, "t1", gateway, "endpoint.go", "feat: add the endpoint")
	_, stderr, code := runSplit(t, "run", "align")
	require.Equal(t, 0, code, stderr)
	require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventBind, Session: "s2", Tab: "t2"}))
	second := boundaryIn(t, "t1", gateway, "endpoint_test.go", "test: cover the endpoint")
	_, stderr, code = runSplit(t, "run", "status")
	require.Equal(t, 0, code, stderr)

	inRunTab(t, "t2", "s2")
	_, stderr, code = runSplit(t, "run", "aligned", "notes/order-page", "holds")
	require.Equal(t, 0, code, stderr)
	leaveRunTab(t)

	verdict := foldRun(t, directory).Verdicts[0]
	require.Equal(t, first, verdict.Commit, "the commit its prompt named, not one that landed while it read")
	stdout, _, _ := runSplit(t, "run", "status")
	require.Contains(t, stdout, "Alignment:\n- notes/order-page: due after "+second[:7]+"\n", "a holds verdict clears no commit its tab was not opened after")
}

func TestRunAlignedRefuses(t *testing.T) {
	reader := map[string]string{"CLAUDE_CODE_SESSION_ID": "s2", "ELE_RUN": runTestID, "ELE_RUN_TAB": "t2"}
	writer := map[string]string{"CLAUDE_CODE_SESSION_ID": "s1", "ELE_RUN": runTestID, "ELE_RUN_TAB": "t1"}
	usage := "ele run aligned [--run <id>] <project>/<plan> <holds|misaligned|ruled> [<text>...]\n"
	tests := []struct {
		args        []string
		code        int
		environment map[string]string
		name        string
		stderr      string
	}{
		{args: []string{"notes/order-page", "misaligned"}, code: 2, environment: reader, name: "a misaligned verdict with no finding", stderr: usage},
		{args: []string{"notes/order-page", "holds"}, code: 1, environment: map[string]string{"CLAUDE_CODE_SESSION_ID": "nested", "ELE_RUN": runTestID, "ELE_RUN_TAB": "t2"}, name: "a nested session in the read-only tab", stderr: "ele: run aligned holds is a run tab's; this session is not one\n"},
		{args: []string{"gateway/checkout-flow", "holds"}, code: 1, environment: reader, name: "a read-only tab on a plan it was not opened to judge", stderr: "ele: t2 was not opened to judge gateway/checkout-flow\n"},
		{args: []string{"notes/order-page", "ruled"}, code: 1, environment: reader, name: "a read-only tab ruling", stderr: "ele: run aligned ruled is the coordinator's; a tab reports and asks\n"},
		{args: []string{"notes/order-page", "fine"}, code: 2, environment: reader, name: "a verdict that is none of the three", stderr: usage},
		{args: []string{"notes/order-page", "holds"}, code: 1, environment: writer, name: "a writing tab's verdict", stderr: "ele: run aligned holds is a read-only tab's; t1 writes\n"},
		{args: []string{"notes/order-page", "holds"}, code: 1, name: "the coordinator recording holds", stderr: "ele: run aligned holds is a run tab's; this session is not one\n"},
		{args: []string{"notes/order-page", "misaligned", "The page is stale."}, code: 1, name: "the coordinator recording misaligned", stderr: "ele: run aligned misaligned is a run tab's; this session is not one\n"},
		{args: []string{"notes/order-page", "ruled"}, code: 1, name: "the coordinator ruling on a plan not due", stderr: "ele: notes/order-page is not due an alignment pass\n"},
		{args: []string{"gateway/absent", "ruled"}, code: 1, name: "the coordinator ruling on a plan the spec does not list", stderr: "ele: " + specPath + " lists no plan gateway/absent\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory := seedTab(t,
				ledger.Event{Item: "alignment", Kind: ledger.EventSpawn, Paths: []string{"order-page.md"}, Plans: []string{"notes/order-page"}, Tab: "t2"},
				ledger.Event{Kind: ledger.EventBind, Session: "s2", Tab: "t2"},
			)
			root, err := os.Getwd()
			require.NoError(t, err)
			writeFile(t, filepath.Join(root, specPath), specReady)
			for name, value := range test.environment {
				t.Setenv(name, value)
			}
			before, err := ledger.Read(directory)
			require.NoError(t, err)

			stdout, stderr, code := runSplit(t, append([]string{"run", "aligned"}, test.args...)...)

			require.Equal(t, test.code, code, stderr)
			require.Empty(t, stdout)
			require.Contains(t, stderr, test.stderr)
			after, err := ledger.Read(directory)
			require.NoError(t, err)
			require.Equal(t, before, after, "a refused verdict records nothing")
		})
	}
}

func TestRunAlignmentIsDueAfterAnotherPlansCommitUntilAHoldsVerdict(t *testing.T) {
	gateway, notesRepository, launcher := spawnFixture(t)
	directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
	peer := "ele-" + runTestID + "-t2"
	spawnTab(t)
	command := func(args ...string) (string, string) {
		t.Helper()
		stdout, stderr, _ := runSplit(t, append([]string{"run"}, args...)...)
		return stdout, stderr
	}
	early := commitIn(t, gateway, "start.go", "feat: start the endpoint")
	stdout, _ := command("status")
	require.NotContains(t, stdout, "Alignment:", "a commit that ends no batch and ticks no waited-on item makes no plan due")
	stdout, _ = command("align")
	require.Equal(t, "Nothing is due.\n", stdout)
	first := boundaryIn(t, "t1", gateway, "endpoint.go", "feat: add the endpoint")
	due := "ele: notes/order-page is due an alignment pass after " + first[:7] + "; ele run align opens it\n"

	stdout, _ = command("status")
	require.Equal(t, "Run "+runTestID+" of "+runRef+": manual, 1 tab live.\nTabs:\n- t1 gateway/checkout-flow add-endpoint: spawned, peer ele-"+runTestID+"-t1, 2 commits, 1 outside ele run commit\n"+
		"Alignment:\n- notes/order-page: due after "+first[:7]+"\n", stdout, "the plan that committed is not due, every other plan of the spec is")
	_, stderr := command("spawn", "notes/order-page")
	require.Equal(t, due, stderr)
	stdout, _ = command("next")
	require.Equal(t, "gateway/checkout-flow: tab t1 is writing in "+gateway+"; one writing tab per checkout\nnotes/order-page: "+strings.TrimPrefix(due, "ele: "), stdout)
	require.Len(t, launcher.opened, 1)

	stdout, stderr = command("align")
	require.Empty(t, stderr)
	require.Equal(t, "Opened t2, read-only, to judge notes/order-page in "+notesRepository+" after "+first[:7]+": peer "+peer+".\n", stdout)
	require.Len(t, launcher.opened, 2)
	require.Equal(t, ledger.Launch{
		Arguments: []string{"claude", "-n", peer, "--", "/ele:plan-audit order-page.md run tab t2 of run " + runTestID + ": after commits " + early[:7] + ", " + first[:7] + " in gateway (" + gateway + "), say whether each plan still holds: notes/order-page is order-page.md."},
		Directory: notesRepository,
		Environment: []string{
			"ELE_RUN=" + runTestID, "ELE_RUN_TAB=t2", "ELE_RUN_DENY=[]", "GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=url.ele-run-no-push://.pushInsteadOf", "GIT_CONFIG_VALUE_0=",
			"ELE_RUN_READONLY=1", "ELE_HOME=" + os.Getenv("ELE_HOME"),
		},
		Label: peer,
	}, launcher.opened[1])
	tab := foldRun(t, directory).Tab("t2")
	require.Equal(t, []string{notesRepository, "alignment", "order-page.md", "notes/order-page"}, []string{tab.Checkout, tab.Item, strings.Join(tab.Paths, " "), strings.Join(tab.Plans, " ")})
	require.False(t, tab.Writes)
	require.Equal(t, 2, tab.Landed, "the two commits recorded when align chose to open it")

	stdout, _ = command("align")
	require.Equal(t, "notes/order-page: tab t2 is reading in "+notesRepository+"\n", stdout)
	require.Len(t, launcher.opened, 2, "one read-only tab a checkout")

	require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventBind, Session: "s2", Tab: "t2"}))
	inRunTab(t, "t2", "s2")
	stdout, _ = command("tab")
	require.Equal(t, "Run "+runTestID+" tab t2: item alignment of order-page.md; manual; read-only\n", stdout)
	stdout, stderr = command("aligned", "notes/order-page", "holds")
	require.Empty(t, stderr)
	require.Equal(t, "Recorded notes/order-page holds for run "+runTestID+".\n", stdout)
	leaveRunTab(t)
	hash := sha256.Sum256([]byte(specNotesPlan))
	require.Equal(t, []ledger.Verdict{{
		At: runStart, Checkout: notesRepository, Commit: first, Hash: hex.EncodeToString(hash[:]), ID: "v1", Path: "order-page.md", Plan: "notes/order-page", Since: 2, Tab: "t2", Verdict: ledger.VerdictHolds,
	}}, foldRun(t, directory).Verdicts)

	stdout, _ = command("status")
	require.NotContains(t, stdout, "Alignment:", "a holds verdict recorded after the commit clears it")
	stdout, _ = command("align")
	require.Equal(t, "Nothing is due.\n", stdout)
	_, stderr = command("spawn", "notes/order-page")
	require.Equal(t, "ele: notes/order-page: every open item is blocked\n", stderr, "what refuses the spawn is the plan's own state again")

	second := boundaryIn(t, "t1", gateway, "endpoint_test.go", "test: cover the endpoint")
	stdout, _ = command("status")
	require.Contains(t, stdout, "Alignment:\n- notes/order-page: due after "+second[:7]+"\n", "a later boundary makes it due again")
}

func TestRunDoneRefusesWhileACommitHasNoVerdictAndAlignThenOpensItsPass(t *testing.T) {
	gateway, notesRepository, launcher := spawnFixture(t)
	directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
	spawnTab(t)
	early := commitIn(t, gateway, "start.go", "feat: start the endpoint")
	command := func(args ...string) (string, string, int) {
		t.Helper()
		return runSplit(t, append([]string{"run"}, args...)...)
	}
	_, stderr, code := command("status")
	require.Equal(t, 0, code, stderr)
	require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventClosed, Tab: "t1"}))
	stdout, _, _ := command("align")
	require.Equal(t, "Nothing is due.\n", stdout, "between boundaries")
	_, stderr, code = command("aligned", "notes/order-page", "ruled")
	require.Equal(t, 1, code)
	require.Equal(t, "ele: notes/order-page is not due an alignment pass\n", stderr, "a ruling between boundaries with no misaligned verdict standing")

	stdout, stderr, code = command("done")

	require.Equal(t, 1, code, stdout)
	require.Equal(t, "ele: run "+runTestID+" has commits no alignment verdict answers for, tied to notes/order-page; ele run align --run "+runTestID+" opens their passes\n", stderr)
	state := foldRun(t, directory)
	require.True(t, state.Live())
	require.Equal(t, 1, state.EndTried)

	stdout, stderr, code = command("align")
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Opened t2, read-only, to judge notes/order-page in "+notesRepository+" after "+early[:7]+": peer ele-"+runTestID+"-t2.\n", stdout)
	prompt := launcher.opened[len(launcher.opened)-1].Arguments
	require.True(t, strings.HasSuffix(prompt[len(prompt)-1], ": after commit "+early[:7]+" in gateway ("+gateway+"), say whether each plan still holds: notes/order-page is order-page.md."), prompt[len(prompt)-1])
	require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventBind, Session: "s2", Tab: "t2"}))
	inRunTab(t, "t2", "s2")
	_, stderr, code = command("aligned", "notes/order-page", "holds")
	require.Equal(t, 0, code, stderr)
	leaveRunTab(t)
	require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventClosed, Tab: "t2"}))

	stdout, stderr, code = command("done")
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Run "+runTestID+" is done.\n", stdout)
}

func TestRunAlignedRuledTakesAStandingMisalignedVerdictBetweenBoundaries(t *testing.T) {
	_, notesRepository, _, _ := misalignedGateway(t, false)
	commitIn(t, notesRepository, "order_test.go", "test: cover the order")
	stdout, stderr, code := runSplit(t, "run", "status")
	require.Equal(t, 0, code, stderr)
	require.Contains(t, stdout, "- gateway/checkout-flow: misaligned: "+misalignedFinding+"\n", "a commit short of a boundary leaves the verdict standing")

	stdout, stderr, code = runSplit(t, "run", "aligned", "gateway/checkout-flow", "ruled")

	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Recorded gateway/checkout-flow ruled for run "+runTestID+".\n", stdout)
	directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
	for _, tab := range []string{"t1", "t2"} {
		require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventClosed, Tab: tab}))
	}
	_, stderr, code = runSplit(t, "run", "done")
	require.Equal(t, 1, code)
	require.Contains(t, stderr, "tied to gateway/checkout-flow;", "the ruling answers for nothing past the boundary it was given at")
}

func TestRunHoldAndReleaseRefuse(t *testing.T) {
	clearGitBlock(t)
	checkout, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	runGit(t, checkout, "init", "-q")
	runGit(t, checkout, "commit", "-q", "--allow-empty", "-m", "feat: add the endpoint")
	head := headOf(t, checkout)
	held := ledger.Event{Checkout: checkout, Commit: head, Kind: ledger.EventHold, Reason: "the release note"}
	tests := []struct {
		args        []string
		code        int
		environment map[string]string
		events      []ledger.Event
		name        string
		stderr      string
	}{
		{args: []string{"hold", "0123456789"}, code: 1, name: "a commit no checkout of the run holds", stderr: "ele: no checkout of run " + runTestID + " holds a commit 0123456789\n"},
		{args: []string{"hold", head[:8]}, code: 1, events: []ledger.Event{held}, name: "a hold of a commit already held", stderr: "ele: " + head[:7] + " is already held: the release note\n"},
		{args: []string{"hold", ""}, code: 2, name: "a hold of an empty name", stderr: "ele run hold [--run <id>] <commit> [<reason>...]\n"},
		{args: []string{"hold"}, code: 2, name: "a hold with no commit", stderr: "ele run hold [--run <id>] <commit> [<reason>...]\n"},
		{args: []string{"release", head[:8]}, code: 1, name: "a release of a commit not held", stderr: "ele: " + head[:7] + " is not held\n"},
		{args: []string{"release", "0123456789"}, code: 1, events: []ledger.Event{held}, name: "a release of a commit the run does not know", stderr: "ele: no checkout of run " + runTestID + " holds a commit 0123456789\n"},
		{args: []string{"release", ""}, code: 2, events: []ledger.Event{held}, name: "a release of an empty name", stderr: "ele run release [--run <id>] <commit>\n"},
		{args: []string{"hold", head}, code: 1, environment: map[string]string{"ELE_RUN_TAB": "t1"}, name: "hold in a run tab", stderr: "ele: run hold is the coordinator's; a tab reports and asks\n"},
		{args: []string{"release", head}, code: 1, environment: map[string]string{"ELE_RUN_TAB": "t1"}, events: []ledger.Event{held}, name: "release in a run tab", stderr: "ele: run release is the coordinator's; a tab reports and asks\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory := seedTab(t, append([]ledger.Event{{Checkout: checkout, Kind: ledger.EventSpawn, Plan: "gateway/checkout-flow", Tab: "t2", Writes: true}}, test.events...)...)
			for name, value := range test.environment {
				t.Setenv(name, value)
			}
			before, err := ledger.Read(directory)
			require.NoError(t, err)

			stdout, stderr, code := runSplit(t, append([]string{"run"}, test.args...)...)

			require.Equal(t, test.code, code, stderr)
			require.Empty(t, stdout)
			require.Contains(t, stderr, test.stderr)
			after, err := ledger.Read(directory)
			require.NoError(t, err)
			require.Equal(t, before, after, "a refused hold or release records nothing")
		})
	}
}

func TestRunQueueCountsAMemberOfAPlanDeliveredBeforeTheRunReady(t *testing.T) {
	gateway, notesRepository := specFixture(t)
	pinRunClock(t)
	clearGitBlock(t)
	startSpecPlan(t, gateway, "checkout-flow.md", specGatewayPlan)
	startSpecPlan(t, notesRepository, "order-page.md", specNotesPlan)
	writeFile(t, filepath.Join(notesRepository, "order-page.md"), strings.Replace(specNotesPlan, "- [ ] show-order", "- [x] show-order", 1))
	t.Chdir(notesRepository)
	output, code := runCommand(t, "plan", "done", "order-page.md")
	require.Equal(t, 0, code, output)
	t.Chdir(gateway)
	runGit(t, gateway, "init", "-q")
	runGit(t, gateway, "add", ".")
	runGit(t, gateway, "commit", "-q", "-m", "chore: start")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "session-one")
	stdout, stderr, code := runSplit(t, "run", "start", specPath)
	require.Equal(t, 0, code, stdout+stderr)
	useLauncher(t)
	branch := track(t, gateway, "HEAD")
	spawnTab(t)
	endpoint := commitIn(t, gateway, "endpoint.go", "feat: add the endpoint")

	stdout, stderr, code = runSplit(t, "run", "queue", "--push")

	require.Equal(t, 0, code, stderr)
	resolved, err := filepath.EvalSymlinks(gateway)
	require.NoError(t, err)
	require.Equal(t, "Queue for run "+runTestID+":\ngateway ("+resolved+"), "+branch+" to origin/"+branch+": 1 unpushed, 1 pushable.\n"+
		"  "+endpoint[:7]+" feat: add the endpoint  add-endpoint\n"+
		"  push: git -C "+shellWord(resolved)+" push origin "+endpoint+":refs/heads/"+branch+"\n", stdout,
		"the delivered plan's member is done, so the group goes with the gateway's commit alone")
}

func TestRunQueueCutsThePushablePrefixAtAHeldCommit(t *testing.T) {
	gateway, _, _ := spawnFixture(t)
	writeFile(t, filepath.Join(gateway, specPath), strings.Replace(specReady, "## Lockstep\n- release: gateway/checkout-flow/add-endpoint, notes/order-page/show-order\n", "", 1))
	branch := track(t, gateway, "HEAD")
	spawnTab(t)
	first := commitIn(t, gateway, "endpoint.go", "feat: add the endpoint")
	second := commitIn(t, gateway, "endpoint_test.go", "test: cover the endpoint")
	third := commitIn(t, gateway, "endpoint.md", "docs: describe the endpoint")
	queue := func(pushable string, held string, push string) string {
		return "Queue for run " + runTestID + ":\ngateway (" + gateway + "), " + branch + " to origin/" + branch + ": 3 unpushed, " + pushable + " pushable.\n" +
			"  " + first[:7] + " feat: add the endpoint  add-endpoint\n" +
			"  " + second[:7] + " test: cover the endpoint  add-endpoint" + held + "\n" +
			"  " + third[:7] + " docs: describe the endpoint  add-endpoint\n" + push
	}
	push := func(sha string) string {
		return "  push: git -C " + shellWord(gateway) + " push origin " + sha + ":refs/heads/" + branch + "\n"
	}
	command := func(args ...string) string {
		t.Helper()
		stdout, stderr, code := runSplit(t, append([]string{"run"}, args...)...)
		require.Equal(t, 0, code, stderr)
		return stdout
	}

	require.Equal(t, queue("3", "", ""), command("queue"), "no push command is printed unless --push asks for it")
	require.Equal(t, queue("3", "", push(third)), command("queue", "--push"))

	require.Equal(t, "Held "+second[:7]+" in "+gateway+": nothing from it on is pushable until ele run release "+second[:7]+".\n", command("hold", second[:9], "awaiting", "the release note"))
	require.Equal(t, queue("1", "  held: awaiting the release note", push(first)), command("queue", "--push"), "the push names the last commit before the held one")

	require.Equal(t, "Released "+second[:7]+".\n", command("release", second[:9]))
	require.Equal(t, queue("3", "", push(third)), command("queue", "--push"))
}

func TestRunQueueHoldsALockstepGroupUntilEveryMemberIsPushable(t *testing.T) {
	gateway, notesRepository, _ := spawnFixture(t)
	directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
	branch := track(t, gateway, "HEAD")
	spawnTab(t)
	endpoint := commitIn(t, gateway, "endpoint.go", "feat: add the endpoint")
	waits := "  lockstep release: waits on notes/order-page/show-order"
	gatewayQueue := func(pushable string, note string, push bool) string {
		queued := "gateway (" + gateway + "), " + branch + " to origin/" + branch + ": 1 unpushed, " + pushable + " pushable.\n  " + endpoint[:7] + " feat: add the endpoint  add-endpoint" + note + "\n"
		if push {
			queued += "  push: git -C " + shellWord(gateway) + " push origin " + endpoint + ":refs/heads/" + branch + "\n"
		}
		return queued
	}
	command := func(args ...string) string {
		t.Helper()
		stdout, stderr, code := runSplit(t, append([]string{"run"}, args...)...)
		require.Equal(t, 0, code, stderr)
		return stdout
	}
	header := "Queue for run " + runTestID + ":\n"

	require.Equal(t, header+gatewayQueue("0", waits, false), command("queue", "--push"),
		"a member with no commit holds the group, and no push is offered")

	base := headOf(t, notesRepository)
	require.NoError(t, ledger.Append(directory, ledger.Event{Base: base, Checkout: notesRepository, Item: "show-order", Kind: ledger.EventSpawn, Path: "order-page.md", Plan: "notes/order-page", Tab: "t2", Writes: true}))
	require.Contains(t, command("queue"), "notes: no upstream, so nothing is queued\n")
	order := commitIn(t, notesRepository, "order.go", "feat: show the order")
	require.Equal(t, header+gatewayQueue("0", waits, false)+"notes: no upstream, so nothing is queued\n", command("queue", "--push"),
		"a member committed where no upstream takes it holds the group: the other half goes out with it or not at all")
	notesBranch := track(t, notesRepository, base)
	notesQueue := func(pushable string, note string, push bool) string {
		queued := "notes (" + notesRepository + "), " + notesBranch + " to origin/" + notesBranch + ": 1 unpushed, " + pushable + " pushable.\n  " + order[:7] + " feat: show the order  show-order" + note + "\n"
		if push {
			queued += "  push: git -C " + shellWord(notesRepository) + " push origin " + order + ":refs/heads/" + notesBranch + "\n"
		}
		return queued
	}

	require.Equal(t, header+gatewayQueue("1", "", true)+notesQueue("1", "", true), command("queue", "--push"), "every member committed and none held: the group goes")

	command("hold", order)
	require.Equal(t, header+gatewayQueue("0", waits, false)+notesQueue("0", "  held"+waits, false), command("queue", "--push"),
		"one member held holds the other repository's member too")
}

func TestRunQueueNamesAForeignCommitAPushWouldCarry(t *testing.T) {
	gateway, _, _ := spawnFixture(t)
	writeFile(t, filepath.Join(gateway, specPath), strings.Replace(specReady, "## Lockstep\n- release: gateway/checkout-flow/add-endpoint, notes/order-page/show-order\n", "", 1))
	branch := track(t, gateway, "HEAD")
	foreign := commitIn(t, gateway, "notes.txt", "chore: the user's own")
	spawnTab(t)
	endpoint := commitIn(t, gateway, "endpoint.go", "feat: add the endpoint")

	stdout, stderr, code := runSplit(t, "run", "queue", "--push")

	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Queue for run "+runTestID+":\ngateway ("+gateway+"), "+branch+" to origin/"+branch+": 2 unpushed, 2 pushable.\n"+
		"  "+foreign[:7]+" chore: the user's own  foreign: not this run's\n"+
		"  "+endpoint[:7]+" feat: add the endpoint  add-endpoint\n"+
		"  carries a commit that is not this run's: "+foreign[:7]+" chore: the user's own\n"+
		"  push: git -C "+shellWord(gateway)+" push origin "+endpoint+":refs/heads/"+branch+"\n", stdout)

	_, stderr, code = runSplit(t, "run", "hold", foreign)
	require.Equal(t, 0, code, stderr)
	stdout, _, _ = runSplit(t, "run", "queue", "--push")
	require.NotContains(t, stdout, "carries a commit", "a foreign commit behind the cut is carried by no push")
	require.NotContains(t, stdout, "push:")
}

func TestRunReleaseTakesAPrefixOfAHeldShaNoCheckoutResolves(t *testing.T) {
	first, second := "0123456789abcdef0123456789abcdef01234567", "0123456"+strings.Repeat("f", 33)
	held := func(sha string) ledger.Event {
		return ledger.Event{Checkout: "/w/gone", Commit: sha, Kind: ledger.EventHold, Reason: "the release note"}
	}

	t.Run("one held sha starts with it", func(t *testing.T) {
		directory := seedTab(t, held(first), held("f"+second[1:]))

		stdout, stderr, code := runSplit(t, "run", "release", "0123456789")

		require.Equal(t, 0, code, stderr)
		require.Equal(t, "Released 0123456.\n", stdout)
		require.Equal(t, map[string]string{"f" + second[1:]: "the release note"}, foldRun(t, directory).Holds)
	})

	t.Run("two held shas start with it", func(t *testing.T) {
		directory := seedTab(t, held(first), held(second))

		stdout, stderr, code := runSplit(t, "run", "release", "0123456")

		require.Equal(t, 1, code)
		require.Empty(t, stdout)
		require.Equal(t, "ele: 0123456 starts more than one held sha: 01234567, 0123456f; give more of it\n", stderr)
		require.Len(t, foldRun(t, directory).Holds, 2)
	})
}

func TestRunSpawnRefusesAMisalignedPlanUntilItChangesOrTheUserRules(t *testing.T) {
	refusal := "gateway/checkout-flow is misaligned: " + misalignedFinding + "; its plan changes or the user rules first\n"
	refused := func(t *testing.T) (string, *fakeLauncher) {
		t.Helper()
		gateway, _, launcher, _ := misalignedGateway(t, false)
		stdout, stderr, code := runSplit(t, "run", "spawn", "gateway/checkout-flow")
		require.Equal(t, 1, code)
		require.Empty(t, stdout)
		require.Equal(t, "ele: "+refusal, stderr)
		require.Len(t, launcher.opened, 1, "the read-only tab, and no item's tab")
		stdout, _, _ = runSplit(t, "run", "status")
		require.Contains(t, stdout, "Alignment:\n- gateway/checkout-flow: misaligned: "+misalignedFinding+"\n")
		require.Contains(t, stdout, "- misaligned: gateway/checkout-flow, by t2: "+misalignedFinding+"\n"+waitTell("Tab t2 found gateway/checkout-flow misaligned: "+misalignedFinding)+waitNext("ele run align --run "+runTestID), "a standing finding is an open line")
		stdout, _, _ = runSplit(t, "run", "next")
		require.Contains(t, stdout, "gateway/checkout-flow: "+refusal)
		return gateway, launcher
	}
	spawned := func(t *testing.T, gateway string) {
		t.Helper()
		stdout, stderr, code := runSplit(t, "run", "spawn", "gateway/checkout-flow")
		require.Equal(t, 0, code, stderr)
		require.Equal(t, "Spawned t3 for gateway/checkout-flow add-endpoint in "+gateway+": peer ele-"+runTestID+"-t3.\n", stdout)
	}

	t.Run("not once the run has ended", func(t *testing.T) {
		refused(t)
		_, stderr, code := runSplit(t, "run", "abort")
		require.Equal(t, 0, code, stderr)
		stdout, stderr, code := runSplit(t, "run", "status", "--run", runTestID)
		require.Equal(t, 0, code, stderr)
		require.Contains(t, stdout, "Alignment:\n- gateway/checkout-flow: misaligned: ")
		require.NotContains(t, stdout, "- misaligned: ", "ele run align refuses an ended run")
	})

	t.Run("until the plan file changes", func(t *testing.T) {
		gateway, _ := refused(t)
		writeFile(t, filepath.Join(gateway, "checkout-flow.md"), specGatewayPlan+"  - as of 2026-12-11: the endpoint returns the order's total\n")
		stdout, _, _ := runSplit(t, "run", "status")
		require.NotContains(t, stdout, "- misaligned: ", "a changed plan's finding no longer stands")
		spawned(t, gateway)
	})

	t.Run("until the user rules", func(t *testing.T) {
		gateway, _ := refused(t)
		stdout, stderr, code := runSplit(t, "run", "aligned", "gateway/checkout-flow", "ruled", "the page reads no total")
		require.Equal(t, 0, code, stderr)
		require.Equal(t, "Recorded gateway/checkout-flow ruled for run "+runTestID+".\n", stdout)
		spawned(t, gateway)
	})

	t.Run("until the user rules, where the verdict recorded no sha256", func(t *testing.T) {
		gateway, launcher := refused(t)
		require.NoError(t, ledger.Append(ledger.Directory(os.Getenv("ELE_HOME"), runTestID), ledger.Event{
			Checkout: gateway, ID: "v2", Kind: ledger.EventAligned, Path: "checkout-flow.md", Plan: "gateway/checkout-flow", Tab: "t2", Text: misalignedFinding, Verdict: ledger.VerdictMisaligned,
		}))
		writeFile(t, filepath.Join(gateway, "checkout-flow.md"), specGatewayPlan+"  - as of 2026-12-11: the endpoint returns the order's total\n")

		_, stderr, code := runSplit(t, "run", "spawn", "gateway/checkout-flow")
		require.Equal(t, 1, code)
		require.Equal(t, "ele: "+refusal, stderr, "with no sha256 to compare, an edit cannot be told from none")
		require.Len(t, launcher.opened, 1)

		_, stderr, code = runSplit(t, "run", "aligned", "gateway/checkout-flow", "ruled")
		require.Equal(t, 0, code, stderr)
		spawned(t, gateway)
	})

	t.Run("while the plan file cannot be read", func(t *testing.T) {
		gateway, _ := refused(t)
		require.NoError(t, os.Remove(filepath.Join(gateway, "checkout-flow.md")))
		stdout, _, _ := runSplit(t, "run", "status")
		require.Contains(t, stdout, "Alignment:\n- gateway/checkout-flow: misaligned: "+misalignedFinding+"\n", "a file that is gone is no edit that answers the finding")
	})
}

func TestShellWordQuotesAWordUnlessEveryCharacterIsPlain(t *testing.T) {
	tests := []struct {
		name   string
		quoted string
		word   string
	}{
		{name: "a path holding a space", quoted: `'/w/my repo'`, word: "/w/my repo"},
		{name: "a plain path", quoted: "/w/corp/gateway-2.1", word: "/w/corp/gateway-2.1"},
		{name: "a ref", quoted: "refs/heads/main", word: "refs/heads/main"},
		{name: "a remote's name", quoted: "origin", word: "origin"},
		{name: "a word holding a quote", quoted: `'it'\''s'`, word: "it's"},
		{name: "a word holding a variable", quoted: `'$HOME/w'`, word: "$HOME/w"},
		{name: "an empty word", quoted: "''", word: ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.quoted, shellWord(test.word))
		})
	}
}

// boundaryIn commits as ele run commit commits a tick that ends a batch, its pending event first: the run's next record
// of commits takes it as the tab's own boundary.
func boundaryIn(t *testing.T, tab string, repository string, file string, subject string) string {
	t.Helper()
	require.NoError(t, ledger.Append(ledger.Directory(os.Getenv("ELE_HOME"), runTestID), ledger.Event{Boundary: true, Kind: ledger.EventCommitPending, Subject: subject, Tab: tab}))
	return commitIn(t, repository, file, subject)
}

func commitIn(t *testing.T, repository string, file string, subject string) string {
	t.Helper()
	writeFile(t, filepath.Join(repository, file), subject+"\n")
	runGit(t, repository, "add", file)
	runGit(t, repository, "commit", "-q", "-m", subject)
	return headOf(t, repository)
}

func leaveRunTab(t *testing.T) {
	t.Helper()
	t.Setenv("ELE_RUN", "")
	t.Setenv("ELE_RUN_TAB", "")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "session-one")
}

// A run in which a commit for notes/order-page left gateway/checkout-flow due, and the read-only tab ele run align
// opened in gateway called it misaligned. With writing, an item's tab, t1, was writing in gateway before that; the
// tab that committed in notes and the read-only tab take the next two ids. The commit returned is the notes one.
func misalignedGateway(t *testing.T, writing bool) (string, string, *fakeLauncher, string) {
	t.Helper()
	gateway, notesRepository, launcher := spawnFixture(t)
	directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
	committer, reader := "t1", "t2"
	if writing {
		spawnTab(t)
		committer, reader = "t2", "t3"
	}
	require.NoError(t, ledger.Append(directory, ledger.Event{
		Base: headOf(t, notesRepository), Checkout: notesRepository, Item: "show-order", Kind: ledger.EventSpawn, Path: "order-page.md", Plan: "notes/order-page", Tab: committer, Writes: true,
	}))
	commit := boundaryIn(t, committer, notesRepository, "order.go", "feat: show the order")
	stdout, stderr, code := runSplit(t, "run", "align")
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Opened "+reader+", read-only, to judge gateway/checkout-flow in "+gateway+" after "+commit[:7]+": peer ele-"+runTestID+"-"+reader+".\n", stdout)
	require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventBind, Session: "s-" + reader, Tab: reader}))
	inRunTab(t, reader, "s-"+reader)
	_, stderr, code = runSplit(t, append([]string{"run", "aligned", "gateway/checkout-flow", "misaligned", "--"}, strings.Fields(misalignedFinding)...)...)
	require.Equal(t, 0, code, stderr)
	leaveRunTab(t)
	return gateway, notesRepository, launcher, commit
}

func track(t *testing.T, repository string, pushed string) string {
	t.Helper()
	clearGitBlock(t)
	bare := filepath.Join(t.TempDir(), "origin.git")
	branch, err := exec.Command("git", "-C", repository, "rev-parse", "--abbrev-ref", "HEAD").Output()
	require.NoError(t, err)
	name := strings.TrimSpace(string(branch))
	runGit(t, repository, "init", "-q", "--bare", bare)
	runGit(t, repository, "remote", "add", "origin", bare)
	runGit(t, repository, "push", "-q", "origin", pushed+":refs/heads/"+name)
	runGit(t, repository, "branch", "-q", "--set-upstream-to=origin/"+name)
	return name
}
