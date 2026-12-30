package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nicolaspearson/claude-ephant/internal/plan"
	ledger "github.com/nicolaspearson/claude-ephant/internal/run"
	"github.com/nicolaspearson/claude-ephant/internal/spec"
)

const (
	spawnGatewayDone = "---\nkind: plan\nprogramme: gateway:.documentation/specs/checkout.md\n---\n## Actions\n- [x] add-endpoint: Add the endpoint\n"
	spawnOtherRun    = "order-20261211-7"
)

type fakeLauncher struct {
	closed  []string
	failure error
	leaks   bool
	onClose func()
	opened  []ledger.Launch
}

func (f *fakeLauncher) Close(_ context.Context, window string) error {
	f.closed = append(f.closed, window)
	if f.onClose != nil {
		f.onClose()
	}
	return f.failure
}

func (f *fakeLauncher) Open(_ context.Context, launch ledger.Launch) (ledger.Launched, error) {
	f.opened = append(f.opened, launch)
	if f.failure != nil && !f.leaks {
		return ledger.Launched{}, f.failure
	}
	return ledger.Launched{Block: fmt.Sprintf("b%d", len(f.opened)), Window: fmt.Sprintf("w%d", len(f.opened))}, f.failure
}

func TestPlanWaitsNameTheItemsAnotherPlansOpenItemWaitsOn(t *testing.T) {
	parsed := spec.Spec{Plans: []spec.Plan{{Name: "checkout", Project: "gateway"}, {Name: "orders", Project: "notes"}, {Name: "search", Project: "notes"}}}
	states := map[string]spec.PlanState{
		"gateway/checkout": {Parsed: plan.Plan{Actions: []plan.Item{{Done: true, Edges: []plan.Edge{{Name: "trail", Plan: "orders", Project: "notes"}}}}}},
		"notes/orders":     {Parsed: plan.Plan{Actions: []plan.Item{{Edges: []plan.Edge{{Name: "draft"}}}}}},
		"notes/search": {Parsed: plan.Plan{Actions: []plan.Item{
			{Edges: []plan.Edge{{Name: "list", Plan: "orders"}, {Name: "pay", Plan: "checkout", Project: "gateway"}}},
			{Edges: []plan.Edge{{Name: "filter", Plan: "orders"}, {Name: "list", Plan: "orders"}}},
		}}},
	}

	waits := planWaits(parsed, states)

	require.Equal(t, map[string][]string{"gateway/checkout": {"pay"}, "notes/orders": {"filter", "list"}}, waits,
		"a done item waits on nothing, and an item waiting in its own plan is no other plan's wait")
}

func TestPlanTiesTieARepositoryALockstepGroupAndABlockedLine(t *testing.T) {
	parsed := spec.Spec{
		Lockstep: []spec.Group{{Members: []plan.Edge{{Name: "pay", Plan: "invoice", Project: "billing"}, {Name: "list", Plan: "orders", Project: "notes"}}, Name: "pay"}},
		Plans:    []spec.Plan{{Name: "checkout", Project: "gateway"}, {Name: "refunds", Project: "gateway"}, {Name: "invoice", Project: "billing"}, {Name: "orders", Project: "notes"}, {Name: "search", Project: "notes"}, {Name: "audit", Project: "ledger"}},
	}
	states := map[string]spec.PlanState{
		"gateway/checkout": {Parsed: plan.Plan{Actions: []plan.Item{{Done: true, Edges: []plan.Edge{{Name: "trail", Plan: "audit", Project: "ledger"}}}}}},
		"notes/search":     {Parsed: plan.Plan{Actions: []plan.Item{{Edges: []plan.Edge{{Name: "list", Plan: "orders"}, {Name: "gone", Plan: "unlisted", Project: "other"}}}}}},
	}

	ties := planTies(parsed, states)

	require.Equal(t, map[string][]string{
		"billing/invoice":  {"notes/orders"},
		"gateway/checkout": {"gateway/refunds", "ledger/audit"},
		"gateway/refunds":  {"gateway/checkout"},
		"ledger/audit":     {"gateway/checkout"},
		"notes/orders":     {"billing/invoice", "notes/search"},
		"notes/search":     {"notes/orders"},
	}, ties)
}

func TestRunAlignLeavesAPlanDeliveredMidRunOutOfStatus(t *testing.T) {
	gateway, notesRepository, _ := spawnFixture(t)
	covered, err := os.Getwd()
	require.NoError(t, err)
	spawnTab(t)
	writeFile(t, filepath.Join(notesRepository, "order-page.md"), strings.Replace(specNotesPlan, "- [ ] show-order", "- [x] show-order", 1))
	t.Chdir(filepath.Join(filepath.Dir(filepath.Dir(covered)), "personal", "notes"))
	output, code := runCommand(t, "plan", "done", "order-page.md")
	require.Equal(t, 0, code, output)
	t.Chdir(covered)
	commitIn(t, gateway, "endpoint.go", "feat: add the endpoint")

	stdout, stderr, code := runSplit(t, "run", "align")

	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Nothing is due.\n", stdout)
	stdout, stderr, code = runSplit(t, "run", "status")
	require.Equal(t, 0, code, stderr)
	require.NotContains(t, stdout, "notes/order-page: due", "align records the ties status reads, the delivered plan in none")
}

func TestRunCloseClosesATabGoneOnPastItsShortCommitStoppedBesideItsOwnLaunch(t *testing.T) {
	report := ledger.Event{Kind: ledger.EventReport, Short: true, Tab: "t1", Text: "Added the endpoint; staging is next."}
	short := ledger.Event{By: ledger.ByRun, Commit: "c1", Kind: ledger.EventCommit, Short: true, Subject: "feat: add the endpoint", Tab: "t1"}
	onward := ledger.Event{Kind: ledger.EventPrompt, Tab: "t1"}
	stopped := ledger.Event{Kind: ledger.EventStop, Tab: "t1"}
	background := ledger.Event{Kind: ledger.EventBackground, Stopped: runStart, Tab: "t1"}

	directory := seedTab(t, report, short, onward, stopped, background)
	status, _, _ := runSplit(t, "run", "status")
	require.Contains(t, status, "- t1 gateway/checkout-flow add-endpoint: working (its own launch out), peer ")
	stdout, stderr, code := runSplit(t, "run", "close", "t1")
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Closed t1.\n", stdout, "a dev server started since it went on does not keep it from the user's close")
	require.Equal(t, ledger.TabClosed, foldRun(t, directory).Tab("t1").State)

	tests := []struct {
		events []ledger.Event
		name   string
		stderr string
	}{
		{events: []ledger.Event{report, short, onward, stopped, background, {Kind: ledger.EventPrompt, Tab: "t1"}}, name: "back at work since", stderr: "ele: t1 is not reported, committed and idle\n"},
		{events: []ledger.Event{report, short, onward, {ID: "q1", Kind: ledger.EventQuestion, Tab: "t1", Text: "Keep the server up?"}, stopped, background}, name: "owed an answer", stderr: "ele: t1 has a question whose answer it has not been given\n"},
		{events: []ledger.Event{report, short, onward, {Kind: ledger.EventReport, Tab: "t1", Text: "Staging is up."}, stopped, background}, name: "reported done since, with no commit after", stderr: "ele: t1 is not reported, committed and idle\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory := seedTab(t, test.events...)
			_, stderr, code := runSplit(t, "run", "close", "t1")
			require.Equal(t, 1, code)
			require.Equal(t, test.stderr, stderr)
			require.True(t, foldRun(t, directory).Tab("t1").Live())
		})
	}
}

func TestRunCloseClosesATabStoppedBesideItsOwnLaunchWhereItWouldIdle(t *testing.T) {
	report := ledger.Event{Kind: ledger.EventReport, Tab: "t1", Text: "Added the endpoint."}
	outside := ledger.Event{Commit: "abc1234def5678", Kind: ledger.EventCommit, Subject: "feat: add the endpoint", Tab: "t1"}
	stopped := ledger.Event{Kind: ledger.EventStop, Tab: "t1"}
	background := ledger.Event{Kind: ledger.EventBackground, Stopped: runStart, Tab: "t1"}

	directory := seedTab(t, report, outside, stopped, background)
	status, _, _ := runSplit(t, "run", "status")
	require.Contains(t, status, "- t1 gateway/checkout-flow add-endpoint: working (its own launch out), peer ")
	stdout, stderr, code := runSplit(t, "run", "close", "t1")
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Closed t1.\n", stdout, "a dev server of its own still out does not keep it from the user's close")
	require.Equal(t, ledger.TabClosed, foldRun(t, directory).Tab("t1").State)

	tests := []struct {
		events []ledger.Event
		name   string
		stderr string
	}{
		{events: []ledger.Event{report, outside, stopped, background, {Kind: ledger.EventPrompt, Tab: "t1"}}, name: "back at work since", stderr: "ele: t1 is not reported, committed and idle\n"},
		{events: []ledger.Event{report, outside, {ID: "q1", Kind: ledger.EventQuestion, Tab: "t1", Text: "Keep the server up?"}, stopped, background}, name: "owed an answer", stderr: "ele: t1 has a question whose answer it has not been given\n"},
		{events: []ledger.Event{report, stopped, background}, name: "with no commit since its report", stderr: "ele: t1 is not reported, committed and idle\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory := seedTab(t, test.events...)
			_, stderr, code := runSplit(t, "run", "close", "t1")
			require.Equal(t, 1, code)
			require.Equal(t, test.stderr, stderr)
			require.True(t, foldRun(t, directory).Tab("t1").Live())
		})
	}
}

func TestRunCloseClosesATabThatCommittedShortOfDoneWhichWaitLeaves(t *testing.T) {
	root := runHome(t)
	directory := seedRun(t, runTestID,
		ledger.Event{Kind: ledger.EventStart, Ref: runRef, Root: root, Spec: specPath},
		ledger.Event{Item: "add-endpoint", Kind: ledger.EventSpawn, Peer: "ele-" + runTestID + "-t1", Plan: "gateway/checkout-flow", Tab: "t1", Window: "w1", Writes: true},
		ledger.Event{Kind: ledger.EventBind, Session: "s-t1", Tab: "t1"},
		ledger.Event{Kind: ledger.EventReport, Short: true, Tab: "t1", Text: "Added the endpoint; staging is next."},
		ledger.Event{By: ledger.ByRun, Commit: "c1", Kind: ledger.EventCommit, Short: true, Subject: "feat: add the endpoint", Tab: "t1"},
		ledger.Event{Kind: ledger.EventStop, Tab: "t1"},
		ledger.Event{Kind: ledger.EventIdle, Stopped: runStart, Tab: "t1"},
		ledger.Event{Kind: ledger.EventWaited, Through: 7},
	)
	launcher := useLauncher(t)

	stdout, stderr, code := shortWait(t, "--for", "30ms")

	require.Equal(t, 0, code, stderr)
	require.Equal(t, "idle: t1 is idle, committed short of done\n"+waitTell(tabOneWindow+" committed gateway/checkout-flow add-endpoint short of done and stopped, the item left unticked in its plan.")+waitNext("ele run status --run "+runTestID+" --tab t1"), stdout)
	require.Empty(t, launcher.closed, "the wait leaves a short commit's tab for the user")

	stdout, stderr, code = runSplit(t, "run", "close", "t1")

	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Closed t1.\n", stdout)
	require.Equal(t, []string{"w1"}, launcher.closed)
	require.Equal(t, ledger.TabClosed, foldRun(t, directory).Tab("t1").State)
}

func TestRunCloseClosesATabThatReportedAgainAfterItsCommit(t *testing.T) {
	root := runHome(t)
	second := func(count int) time.Time { return runStart.Add(time.Duration(count) * time.Second) }
	directory := seedRun(t, runTestID,
		ledger.Event{Kind: ledger.EventStart, Ref: runRef, Root: root, Spec: specPath},
		ledger.Event{Item: "add-endpoint", Kind: ledger.EventSpawn, Plan: "gateway/checkout-flow", Tab: "t1", Window: "w1", Writes: true},
		ledger.Event{Kind: ledger.EventBind, Session: "s-t1", Tab: "t1"},
		ledger.Event{At: second(1), Kind: ledger.EventReport, Tab: "t1", Text: "Added the endpoint."},
		ledger.Event{At: second(2), By: ledger.ByRun, Commit: "c1", Kind: ledger.EventCommit, Subject: "feat: add the endpoint", Tab: "t1"},
		ledger.Event{At: second(3), Kind: ledger.EventReport, Tab: "t1", Text: "Committed it."},
		ledger.Event{At: second(4), Kind: ledger.EventStop, Tab: "t1"},
		ledger.Event{At: second(4), Kind: ledger.EventIdle, Stopped: second(4), Tab: "t1"},
	)
	launcher := useLauncher(t)

	stdout, stderr, code := runSplit(t, "run", "close", "t1")

	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Closed t1.\n", stdout)
	require.Equal(t, []string{"w1"}, launcher.closed)
	require.Equal(t, ledger.TabClosed, foldRun(t, directory).Tab("t1").State)
}

func TestRunCloseClosesOnlyAFinishedTab(t *testing.T) {
	unfinished := " is not reported, committed and idle\n"
	tests := []struct {
		closed      []string
		code        int
		environment map[string]string
		failure     error
		name        string
		recorded    bool
		stderr      string
		tab         string
	}{
		{code: 1, name: "a read-only tab with a verdict still owed", stderr: "ele: t6 is not idle with a verdict recorded for each of its plans\n", tab: "t6"},
		{closed: []string{"w2"}, name: "a read-only tab with its verdicts in", tab: "t2"},
		{code: 1, name: "a tab idle with no report", stderr: "ele: t3" + unfinished, tab: "t3"},
		{code: 1, name: "a tab owed an answer", stderr: "ele: t7 has a question whose answer it has not been given\n", tab: "t7"},
		{code: 1, name: "a tab reported and committed, still working", stderr: "ele: t5" + unfinished, tab: "t5"},
		{code: 1, name: "a tab reported and not committed", stderr: "ele: t4" + unfinished, tab: "t4"},
		{code: 1, name: "a tab the run does not have", stderr: "ele: run " + runTestID + " has no live tab t9\n", tab: "t9"},
		{closed: []string{"w1"}, code: 1, failure: errors.New("no Rex session"), name: "a window Rex does not close", recorded: true, stderr: "ele: t1 is recorded closed, but its window would not close: no Rex session\n", tab: "t1"},
		{closed: []string{"w1"}, name: "a writing tab reported, committed and idle", tab: "t1"},
		{name: "a writing tab with no window", tab: "t8"},
		{code: 1, environment: map[string]string{"ELE_RUN_TAB": "t3"}, name: "in a run tab", stderr: "ele: run close is the coordinator's; a tab reports and asks\n", tab: "t1"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory, launcher := seedFinishing(t)
			launcher.failure = test.failure
			for name, value := range test.environment {
				t.Setenv(name, value)
			}
			before := len(liveTabs(foldRun(t, directory)))

			stdout, stderr, code := runSplit(t, "run", "close", test.tab)

			require.Equal(t, test.code, code, stderr)
			require.Equal(t, test.stderr, stderr)
			require.Equal(t, test.closed, launcher.closed)
			live := liveTabs(foldRun(t, directory))
			if test.recorded {
				require.Empty(t, stdout)
				require.Len(t, live, before-1)
				require.Equal(t, ledger.TabClosed, foldRun(t, directory).Tab(test.tab).State, "a tab is recorded closed before its window is")
				return
			}
			if test.code != 0 {
				require.Empty(t, stdout)
				require.Len(t, live, before, "a refused close closes nothing")
				return
			}
			require.Equal(t, "Closed "+test.tab+".\n", stdout)
			require.Len(t, live, before-1)
			require.Equal(t, ledger.TabClosed, foldRun(t, directory).Tab(test.tab).State)
		})
	}
}

func TestRunCloseLeavesATabClosedWhereverItsSessionEndLands(t *testing.T) {
	sessionEnd := func(t *testing.T) {
		t.Helper()
		t.Setenv("ELE_RUN", runTestID)
		t.Setenv("ELE_RUN_TAB", "t1")
		defer os.Unsetenv("ELE_RUN_TAB")
		_, stderr, code := callHook(t, "end", `{"session_id":"s-t1","reason":"other"}`)
		require.Equal(t, 0, code, stderr)
	}
	tests := []struct {
		during bool
		name   string
	}{
		{name: "after the close"},
		{during: true, name: "while the window closes"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory, launcher := seedFinishing(t)
			if test.during {
				launcher.onClose = func() { sessionEnd(t) }
			}

			_, stderr, code := runSplit(t, "run", "close", "t1")
			if !test.during {
				sessionEnd(t)
			}

			require.Equal(t, 0, code, stderr)
			state := foldRun(t, directory)
			require.Equal(t, ledger.TabClosed, state.Tab("t1").State)
			events, err := ledger.Read(directory)
			require.NoError(t, err)
			require.False(t, slices.ContainsFunc(events, func(event ledger.Event) bool { return event.Kind == ledger.EventGone }), "the session's end finds the tab closed and records nothing")
		})
	}
}

func TestRunCloseRecordsACommitNotYetInTheLedger(t *testing.T) {
	gateway, _, launcher := spawnFixture(t)
	directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
	spawnTab(t)
	writeFile(t, filepath.Join(gateway, "endpoint.go"), "package endpoint\n")
	runGit(t, gateway, "add", "endpoint.go")
	runGit(t, gateway, "commit", "-q", "-m", "feat: add the endpoint")
	for _, event := range []ledger.Event{{Kind: ledger.EventBind, Session: "s1"}, {Kind: ledger.EventReport, Text: "Added the endpoint."}, {Kind: ledger.EventStop}, {Kind: ledger.EventIdle, Stopped: runStart}} {
		event.Tab = "t1"
		require.NoError(t, ledger.Append(directory, event))
	}

	stdout, stderr, code := runSplit(t, "run", "close", "t1")

	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Closed t1.\n", stdout)
	require.Equal(t, []string{"w1"}, launcher.closed)
	tab := foldRun(t, directory).Tabs[0]
	require.Equal(t, ledger.TabClosed, tab.State)
	require.Equal(t, []string{"feat: add the endpoint"}, []string{tab.Commits[0].Subject}, "a commit made since the last status or wait counts")
}

func TestRunCloseRefusesAShortCommittedTabOwedAnAnswer(t *testing.T) {
	root := runHome(t)
	seedRun(t, runTestID,
		ledger.Event{Kind: ledger.EventStart, Ref: runRef, Root: root, Spec: specPath},
		ledger.Event{Item: "add-endpoint", Kind: ledger.EventSpawn, Plan: "gateway/checkout-flow", Tab: "t1", Window: "w1", Writes: true},
		ledger.Event{Kind: ledger.EventBind, Session: "s-t1", Tab: "t1"},
		ledger.Event{Kind: ledger.EventReport, Short: true, Tab: "t1", Text: "Added the endpoint; staging is next."},
		ledger.Event{By: ledger.ByRun, Commit: "c1", Kind: ledger.EventCommit, Short: true, Subject: "feat: add the endpoint", Tab: "t1"},
		ledger.Event{ID: "q1", Kind: ledger.EventQuestion, Tab: "t1", Text: "Stage it now?"},
		ledger.Event{Kind: ledger.EventStop, Tab: "t1"},
		ledger.Event{Kind: ledger.EventIdle, Stopped: runStart, Tab: "t1"},
	)
	launcher := useLauncher(t)

	_, stderr, code := runSplit(t, "run", "close", "t1")

	require.Equal(t, 1, code)
	require.Equal(t, "ele: t1 has a question whose answer it has not been given\n", stderr)
	require.Empty(t, launcher.closed)
}

func TestRunCloseRefusesATabWhoseOnlyCommitOutsideEleRunCommitCameBeforeItsReport(t *testing.T) {
	seedTab(t,
		ledger.Event{At: runStart.Add(-time.Minute), Commit: "abc1234def5678", Kind: ledger.EventCommit, Subject: "chore: rebase onto main", Tab: "t1"},
		ledger.Event{Kind: ledger.EventReport, Tab: "t1", Text: "Added the endpoint."},
		ledger.Event{Kind: ledger.EventStop, Tab: "t1"},
		ledger.Event{Kind: ledger.EventIdle, Stopped: runStart, Tab: "t1"},
	)

	_, stderr, code := runSplit(t, "run", "close", "t1")

	require.Equal(t, 1, code)
	require.Equal(t, "ele: t1 is not reported, committed and idle\n", stderr)
}

func TestRunLeftRecordsWhatTheUserRulesAnEndedTabLeft(t *testing.T) {
	gateway, _, _ := spawnFixture(t)
	directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
	spawnTab(t)
	gone(t, "t1")
	writeFile(t, filepath.Join(gateway, "endpoint.go"), "package endpoint\n")
	writeFile(t, filepath.Join(gateway, "hap-1.md"), "# Another session's draft\n")

	stdout, stderr, code := runSplit(t, "run", "left", "t1", "--", "endpoint.go")
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Recorded that t1 left endpoint.go in "+gateway+": no tab opens there while it is changed.\n", stdout)
	require.Equal(t, []string{"endpoint.go"}, foldRun(t, directory).Tab("t1").Left)

	writeFile(t, filepath.Join(gateway, "handlers", "order.go"), "package handlers\n")
	stdout, stderr, code = runSplit(t, "run", "left", "t1", "--", "handlers/order.go")
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Recorded that t1 left handlers/order.go in "+gateway+": no tab opens there while it is changed.\n", stdout,
		"a file in a directory git does not track yet is changed, though git status folds the directory to one line")

	stdout, stderr, code = runSplit(t, "run", "left", "t1")
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Recorded that t1 left nothing in "+gateway+": no changed path there holds a tab.\n", stdout)
	events, err := ledger.Read(directory)
	require.NoError(t, err)
	last := events[len(events)-1]
	require.Equal(t, []string{ledger.EventLeft, "t1"}, []string{last.Kind, last.Tab})
	require.Empty(t, last.Paths, "a later ruling replaces the earlier one")
}

func TestRunLeftRefuses(t *testing.T) {
	tests := []struct {
		arrange func(t *testing.T, gateway string)
		args    []string
		code    int
		name    string
		stderr  func(gateway string) string
	}{
		{
			args:   []string{"t1"},
			code:   1,
			name:   "a live tab",
			stderr: func(string) string { return "ele: t1 is live: what it leaves is ruled on once it is closed or gone\n" },
		},
		{
			arrange: func(t *testing.T, _ string) { gone(t, "t1") },
			args:    []string{"t1", "--", "endpoint.go"},
			code:    1,
			name:    "a path git does not list as changed",
			stderr: func(gateway string) string {
				return "ele: endpoint.go is not changed in " + gateway + ", so the tab cannot have left it\n"
			},
		},
		{
			arrange: func(t *testing.T, _ string) { gone(t, "t1") },
			args:    []string{"t1", "--", "../outside.go"},
			code:    1,
			name:    "a path outside the checkout",
			stderr:  func(gateway string) string { return "ele: ../outside.go is not a path inside " + gateway + "\n" },
		},
		{
			arrange: func(t *testing.T, gateway string) {
				gone(t, "t1")
				directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
				require.NoError(t, ledger.Append(directory, ledger.Event{Checkout: gateway, Kind: ledger.EventSpawn, Plans: []string{"gateway/checkout-flow"}, Tab: "t2"}))
				require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventClosed, Tab: "t2"}))
			},
			args:   []string{"t2"},
			code:   1,
			name:   "a read-only tab",
			stderr: func(string) string { return "ele: t2 only reads, so it leaves nothing\n" },
		},
		{
			arrange: func(t *testing.T, _ string) {
				require.NoError(t, ledger.Append(ledger.Directory(os.Getenv("ELE_HOME"), runTestID), ledger.Event{Kind: ledger.EventAbort}))
			},
			args:   []string{"--run", runTestID, "t1"},
			code:   1,
			name:   "a run that has ended",
			stderr: func(string) string { return "ele: run " + runTestID + " has ended\n" },
		},
		{
			args:   []string{"t9"},
			code:   1,
			name:   "a tab the run does not have",
			stderr: func(string) string { return "ele: run " + runTestID + " has no tab t9\n" },
		},
		{
			arrange: func(t *testing.T, _ string) { t.Setenv("ELE_RUN_TAB", "t1") },
			args:    []string{"t1"},
			code:    1,
			name:    "in a run tab",
			stderr:  func(string) string { return "ele: run left is the coordinator's; a tab reports and asks\n" },
		},
		{code: 2, name: "no tab", stderr: func(string) string { return "ele run left [--run <id>] <tab> [<path>...]\n" }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gateway, _, _ := spawnFixture(t)
			spawnTab(t)
			if test.arrange != nil {
				test.arrange(t, gateway)
			}
			directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
			before, err := ledger.Read(directory)
			require.NoError(t, err)

			stdout, stderr, code := runSplit(t, append([]string{"run", "left"}, test.args...)...)

			require.Equal(t, test.code, code, stderr)
			require.Empty(t, stdout)
			require.Contains(t, stderr, test.stderr(gateway))
			after, err := ledger.Read(directory)
			require.NoError(t, err)
			require.Equal(t, before, after, "a refused ruling records nothing")
		})
	}
}

func TestRunNextAndSpawnGoOnPastADeliveredPlan(t *testing.T) {
	gateway, notesRepository, _ := spawnFixture(t)
	// spawnFixture returns symlink-resolved paths, which the owner map does not cover; the directory it leaves is unresolved.
	covered, err := os.Getwd()
	require.NoError(t, err)
	writeFile(t, filepath.Join(notesRepository, "order-page.md"), strings.Replace(specNotesPlan, "- [ ] show-order", "- [x] show-order", 1))
	t.Chdir(filepath.Join(filepath.Dir(filepath.Dir(covered)), "personal", "notes"))
	output, code := runCommand(t, "plan", "done", "order-page.md")
	require.Equal(t, 0, code, output)
	t.Chdir(covered)
	delivered := "notes/order-page: delivered, closed with every named item done\n"

	stdout, stderr, code := runSplit(t, "run", "next")

	require.Equal(t, 0, code, stderr)
	require.Equal(t, "gateway/checkout-flow: add-endpoint would take tab t1 in "+gateway+"\n"+delivered, stdout)
	stdout, stderr, code = runSplit(t, "run", "spawn", "notes/order-page")
	require.Equal(t, 1, code, stdout)
	require.Equal(t, "ele: "+delivered, stderr)
	_, stderr, code = runSplit(t, "run", "spawn", "gateway/checkout-flow")
	require.Equal(t, 0, code, stderr)
	require.Equal(t, map[string][]string{"gateway/checkout-flow": nil}, foldRun(t, ledger.Directory(os.Getenv("ELE_HOME"), runTestID)).Ties, "a delivered plan is tied to nothing, so no commit makes it due")
}

func TestRunNextAndSpawnRefuseAStartedPlanWithOpenItemsAndNoGroup(t *testing.T) {
	gateway, _, launcher := spawnFixture(t)
	writeFile(t, filepath.Join(gateway, "checkout-flow.md"), specGatewayPlan+"- [ ] Close\n")
	notReady := "ele: " + specPath + " is not ready to run; ele spec check --run " + specPath + " lists why\n"

	stdout, stderr, code := runSplit(t, "run", "next")
	require.Equal(t, 1, code, stdout)
	require.Equal(t, notReady, stderr)
	stdout, stderr, code = runSplit(t, "run", "spawn", "gateway/checkout-flow")
	require.Equal(t, 1, code, stdout)
	require.Equal(t, notReady, stderr)
	require.Empty(t, launcher.opened)
}

func TestRunNextAndSpawnStopAtAPackagesEndUntilItIsPassed(t *testing.T) {
	gateway, notesRepository, _ := spawnFixture(t)
	directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
	planFile := func(first string, rest string) {
		t.Helper()
		writeFile(t, filepath.Join(gateway, "checkout-flow.md"), "---\nkind: plan\nprogramme: gateway:.documentation/specs/checkout.md\n---\n## Actions\n### First\nRun the checkout locally.\n```sh\ntask demo\n```\n- [x] add-endpoint: Add the endpoint\n- [x] add-route: Add the route\n"+first+rest+"### Close\n- [ ] Close\n")
	}
	next := func(want string, message string) {
		t.Helper()
		stdout, stderr, code := runSplit(t, "run", "next")
		require.Equal(t, 0, code, stderr)
		require.Equal(t, want, stdout, message)
	}
	second := "### Second\nOpen the order page.\n- [ ] add-total: Show the total\n- [ ] add-tax: Show the tax\n"
	planFile("", second)
	next("gateway/checkout-flow: add-total would take tab t1 in "+gateway+"\nnotes/order-page: show-order would take tab t1 in "+notesRepository+"\n", "a group finished before the run owes no pass")

	for _, event := range []ledger.Event{
		{Checkout: gateway, Item: "add-route", Kind: ledger.EventSpawn, Path: "checkout-flow.md", Plan: "gateway/checkout-flow", Tab: "t1", Window: "w1", Writes: true},
		{Kind: ledger.EventBind, Session: "s-t1", Tab: "t1"},
		{Kind: ledger.EventReport, Tab: "t1", Text: "Added the route."},
		{Boundary: true, By: ledger.ByRun, Commit: "c1", Kind: ledger.EventCommit, Subject: "feat: add the route", Tab: "t1"},
		{Kind: ledger.EventClosed, Tab: "t1"},
	} {
		require.NoError(t, ledger.Append(directory, event))
	}
	waits := "package First of gateway/checkout-flow waits on the user's pass; ele run passed gateway/checkout-flow First records it"
	next("gateway/checkout-flow: "+waits+"\nnotes/order-page: "+waits+"\nPackage First of gateway/checkout-flow, to test locally:\n  Run the checkout locally.\n  ```sh\n  task demo\n  ```\n", "a package the run committed in stops every plan")
	stdout, stderr, code := runSplit(t, "run", "spawn", "notes/order-page")
	require.Equal(t, 1, code, stdout)
	require.Equal(t, "ele: "+waits+"\n", stderr)

	_, stderr, code = runSplit(t, "run", "passed", "gateway/checkout-flow", "Second")
	require.Equal(t, 1, code)
	require.Equal(t, "ele: package Second of gateway/checkout-flow has items not done, and a pass is for a finished package\n", stderr)
	stdout, stderr, code = runSplit(t, "run", "passed", "gateway/checkout-flow", "First")
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Passed package First of gateway/checkout-flow: ele run next goes on past it.\n", stdout)
	due := "notes/order-page: notes/order-page is due an alignment pass after c1; ele run align opens it\n"
	next("gateway/checkout-flow: add-total would take tab t2 in "+gateway+"\n"+due, "a pass lets the run go on")
	_, stderr, code = runSplit(t, "run", "passed", "gateway/checkout-flow", "First")
	require.Equal(t, 1, code)
	require.Equal(t, "ele: package First of gateway/checkout-flow is already passed for its items\n", stderr)
	_, stderr, code = runSplit(t, "run", "passed", "gateway/nope", "First")
	require.Equal(t, 1, code)
	require.Equal(t, "ele: "+specPath+" lists no plan gateway/nope\n", stderr)

	redone := runStart.Add(time.Hour)
	for _, event := range []ledger.Event{
		{At: redone, Checkout: gateway, Item: "add-route", Kind: ledger.EventSpawn, Path: "checkout-flow.md", Plan: "gateway/checkout-flow", Tab: "t2", Window: "w2", Writes: true},
		{At: redone, Kind: ledger.EventBind, Session: "s-t2", Tab: "t2"},
		{At: redone, Kind: ledger.EventReport, Tab: "t2", Text: "Fixed the route."},
		{At: redone, By: ledger.ByRun, Commit: "c2", Kind: ledger.EventCommit, Subject: "fix: the route", Tab: "t2"},
		{At: redone, Kind: ledger.EventClosed, Tab: "t2"},
	} {
		require.NoError(t, ledger.Append(directory, event))
	}
	stdout, _, _ = runSplit(t, "run", "next")
	require.True(t, strings.HasPrefix(stdout, "gateway/checkout-flow: "+waits+"\n"), "an item the run commits again after the pass owes a new pass: "+stdout)
	ledger.Clock = func() time.Time { return redone.Add(time.Hour) }
	_, stderr, code = runSplit(t, "run", "passed", "gateway/checkout-flow", "First")
	require.Equal(t, 0, code, stderr)

	planFile("- [x] add-log: Log the route\n", second)
	stdout, _, _ = runSplit(t, "run", "next")
	require.True(t, strings.HasPrefix(stdout, "gateway/checkout-flow: "+waits+"\n"), "an item added to a passed package owes a new pass: "+stdout)

	_, stderr, code = runSplit(t, "run", "passed", "gateway/checkout-flow", "First")
	require.Equal(t, 0, code, stderr)
	planFile("- [x] add-log: Log the route\n", "### Second\nOpen the order page.\n- [ ] add-total: Show the total\n  blocked: notes/order-page/show-order\n### Third\nRead the docs.\n- [ ] add-docs: Write the docs\n")
	next("gateway/checkout-flow: package Second holds add-total, which cannot start yet, and packages run in order\n"+due, "a held item keeps the run from starting the next package")

	later := redone.Add(2 * time.Hour)
	for _, event := range []ledger.Event{
		{At: later, Checkout: gateway, Item: "add-total", Kind: ledger.EventSpawn, Path: "checkout-flow.md", Plan: "gateway/checkout-flow", Tab: "t3", Window: "w3", Writes: true},
		{At: later, Kind: ledger.EventBind, Session: "s-t3", Tab: "t3"},
		{At: later, Kind: ledger.EventReport, Tab: "t3", Text: "Showed the total."},
		{At: later, By: ledger.ByRun, Commit: "c3", Kind: ledger.EventCommit, Subject: "feat: show the total", Tab: "t3"},
		{At: later, Kind: ledger.EventClosed, Tab: "t3"},
	} {
		require.NoError(t, ledger.Append(directory, event))
	}
	stdout, _, _ = runSplit(t, "run", "next")
	require.True(t, strings.HasPrefix(stdout, "gateway/checkout-flow: package Second holds add-total"), "a commit of another group's item leaves a pass standing: "+stdout)
}

func TestRunNextNamesTheItemOnceTheUserRulesAnEndedTabLeftNothing(t *testing.T) {
	gateway, _, _ := spawnFixture(t)
	directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
	held := "gateway/checkout-flow: add-endpoint was committed short of done, and 1 changed path is left uncommitted in " + gateway + "; settle them first, or ele run left t1 records what the tab left\n"
	gatewayLine := func(t *testing.T) string {
		t.Helper()
		stdout, stderr, code := runSplit(t, "run", "next")
		require.Equal(t, 0, code, stderr)
		return strings.SplitAfter(stdout, "\n")[0]
	}
	spawnTab(t)
	for _, event := range []ledger.Event{
		{Kind: ledger.EventReport, Short: true, Text: "Added the endpoint; staging is next."},
		{By: ledger.ByRun, Commit: "c1", Kind: ledger.EventCommit, Short: true},
		{Kind: ledger.EventClosed},
	} {
		event.Tab = "t1"
		require.NoError(t, ledger.Append(directory, event))
	}
	writeFile(t, filepath.Join(gateway, "hap-1.md"), "# Another session's draft\n")
	require.Equal(t, held, gatewayLine(t))

	_, stderr, code := runSplit(t, "run", "left", "t1")
	require.Equal(t, 0, code, stderr)
	writeFile(t, filepath.Join(gateway, "hap-2.md"), "# Another session's next draft\n")
	require.Equal(t, "gateway/checkout-flow: add-endpoint would take tab t2 in "+gateway+"\n", gatewayLine(t))

	writeFile(t, filepath.Join(gateway, "endpoint.go"), "package endpoint\n")
	_, stderr, code = runSplit(t, "run", "left", "t1", "--", "endpoint.go")
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "gateway/checkout-flow: add-endpoint: the user ruled tab t1 left endpoint.go, and it is still changed in "+gateway+"; commit or discard it, or ele run left t1 rules again\n", gatewayLine(t),
		"a path the tab left still holds the checkout, only it is counted, and the line asks for no second ruling")
}

func TestRunNextNamesTheItemSpawnWouldTake(t *testing.T) {
	gateway, _, launcher := spawnFixture(t)
	blocked := "notes/order-page: every open item is blocked\n"

	stdout, stderr, code := runSplit(t, "run", "next")
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "gateway/checkout-flow: add-endpoint would take tab t1 in "+gateway+"\n"+blocked, stdout)
	require.Empty(t, launcher.opened, "next opens nothing")

	stdout, stderr, code = runSplit(t, "run", "spawn", "gateway/checkout-flow")
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Spawned t1 for gateway/checkout-flow add-endpoint in "+gateway+": peer ele-"+runTestID+"-t1.\n", stdout, "spawn takes the item and the tab next named")

	stdout, stderr, code = runSplit(t, "run", "next")
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "gateway/checkout-flow: tab t1 is writing in "+gateway+"; one writing tab per checkout\n"+blocked, stdout)

	t.Setenv("ELE_HARNESS", "omp")
	stdout, stderr, code = runSplit(t, "run", "next")
	require.Equal(t, 1, code)
	require.Empty(t, stdout)
	require.Equal(t, "ele: run next needs a Claude Code coordinator: the commit's yes is read from Claude Code's picker record and a tab is rung with SendMessage, and omp has neither\n", stderr)
}

func TestRunNextOwesAPassForAGroupOfSeveralItemsWithNoTestSteps(t *testing.T) {
	gateway, _, _ := spawnFixture(t)
	directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
	writeFile(t, filepath.Join(gateway, "checkout-flow.md"), "---\nkind: plan\nprogramme: gateway:.documentation/specs/checkout.md\n---\n## Actions\n### First\n- [x] add-endpoint: Add the endpoint\n- [x] add-route: Add the route\n### Second\nOpen the order page.\n- [ ] add-total: Show the total\n### Close\n- [ ] Close\n")
	for _, event := range []ledger.Event{
		{Checkout: gateway, Item: "add-route", Kind: ledger.EventSpawn, Path: "checkout-flow.md", Plan: "gateway/checkout-flow", Tab: "t1", Window: "w1", Writes: true},
		{Kind: ledger.EventBind, Session: "s-t1", Tab: "t1"},
		{Kind: ledger.EventReport, Tab: "t1", Text: "Added the route."},
		{By: ledger.ByRun, Commit: "c1", Kind: ledger.EventCommit, Subject: "feat: add the route", Tab: "t1"},
		{Kind: ledger.EventClosed, Tab: "t1"},
	} {
		require.NoError(t, ledger.Append(directory, event))
	}

	stdout, stderr, code := runSplit(t, "run", "next")

	require.Equal(t, 0, code, stderr)
	waits := "package First of gateway/checkout-flow waits on the user's pass; ele run passed gateway/checkout-flow First records it"
	require.Equal(t, "gateway/checkout-flow: "+waits+"\nnotes/order-page: "+waits+"\nPackage First of gateway/checkout-flow, to test locally:\n", stdout, "only a one-item group with no test steps, such as a walk's, goes without a pass")
}

func TestRunNextOwesAPassForAOneItemGroupWithTestSteps(t *testing.T) {
	gateway, _, _ := spawnFixture(t)
	directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
	writeFile(t, filepath.Join(gateway, "checkout-flow.md"), "---\nkind: plan\nprogramme: gateway:.documentation/specs/checkout.md\n---\n## Actions\n### First\nRun the checkout locally.\n- [x] add-endpoint: Add the endpoint\n### Second\nOpen the order page.\n- [ ] add-total: Show the total\n### Close\n- [ ] Close\n")
	for _, event := range []ledger.Event{
		{Checkout: gateway, Item: "add-endpoint", Kind: ledger.EventSpawn, Path: "checkout-flow.md", Plan: "gateway/checkout-flow", Tab: "t1", Window: "w1", Writes: true},
		{Kind: ledger.EventBind, Session: "s-t1", Tab: "t1"},
		{Kind: ledger.EventReport, Tab: "t1", Text: "Added the endpoint."},
		{By: ledger.ByRun, Commit: "c1", Kind: ledger.EventCommit, Subject: "feat: add the endpoint", Tab: "t1"},
		{Kind: ledger.EventClosed, Tab: "t1"},
	} {
		require.NoError(t, ledger.Append(directory, event))
	}

	stdout, stderr, code := runSplit(t, "run", "next")

	require.Equal(t, 0, code, stderr)
	waits := "package First of gateway/checkout-flow waits on the user's pass; ele run passed gateway/checkout-flow First records it"
	require.Equal(t, "gateway/checkout-flow: "+waits+"\nnotes/order-page: "+waits+"\nPackage First of gateway/checkout-flow, to test locally:\n  Run the checkout locally.\n", stdout, "a one-item group with test steps keeps its stop")
}

func TestRunNextOwesNoPassForAOneItemGroupWithNoTestSteps(t *testing.T) {
	gateway, _, _ := spawnFixture(t)
	directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
	planFile := func(walk string) {
		t.Helper()
		writeFile(t, filepath.Join(gateway, "checkout-flow.md"), "---\nkind: plan\nprogramme: gateway:.documentation/specs/checkout.md\n---\n## Actions\n### First\nRun the checkout locally.\n- [x] add-endpoint: Add the endpoint\n- [x] add-route: Add the route\n### Walk First\n- ["+walk+"] walk-first: Walk the checkout on staging and production\n### Second\nOpen the order page.\n- [ ] add-total: Show the total\n### Close\n- [ ] Close\n")
	}
	committed := func(tab string, item string, commit string) {
		t.Helper()
		for _, event := range []ledger.Event{
			{Checkout: gateway, Item: item, Kind: ledger.EventSpawn, Path: "checkout-flow.md", Plan: "gateway/checkout-flow", Tab: tab, Window: "w-" + tab, Writes: true},
			{Kind: ledger.EventBind, Session: "s-" + tab, Tab: tab},
			{Kind: ledger.EventReport, Tab: tab, Text: "Did " + item + "."},
			{Boundary: true, By: ledger.ByRun, Commit: commit, Kind: ledger.EventCommit, Subject: "feat: " + item, Tab: tab},
			{Kind: ledger.EventClosed, Tab: tab},
		} {
			require.NoError(t, ledger.Append(directory, event))
		}
	}
	next := func(want string, message string) {
		t.Helper()
		stdout, stderr, code := runSplit(t, "run", "next")
		require.Equal(t, 0, code, stderr)
		require.Equal(t, want, stdout, message)
	}
	planFile(" ")
	committed("t1", "add-route", "c1")
	waits := "package First of gateway/checkout-flow waits on the user's pass; ele run passed gateway/checkout-flow First records it"
	next("gateway/checkout-flow: "+waits+"\nnotes/order-page: "+waits+"\nPackage First of gateway/checkout-flow, to test locally:\n  Run the checkout locally.\n", "the walk waits on its group's pass")

	_, stderr, code := runSplit(t, "run", "passed", "gateway/checkout-flow", "First")
	require.Equal(t, 0, code, stderr)
	next("gateway/checkout-flow: walk-first would take tab t2 in "+gateway+"\nnotes/order-page: notes/order-page is due an alignment pass after c1; ele run align opens it\n", "the walk's tab follows the pass")

	planFile("x")
	committed("t2", "walk-first", "c2")
	next("gateway/checkout-flow: add-total would take tab t3 in "+gateway+"\nnotes/order-page: notes/order-page is due an alignment pass after c2; ele run align opens it\n", "a walk group's tick is its pass")
}

func TestRunSpawnClosesAWindowItsLaunchReturnedWithAnError(t *testing.T) {
	_, _, launcher := spawnFixture(t)
	launcher.failure, launcher.leaks = errors.New("rex window new: the session went away"), true

	stdout, stderr, code := runSplit(t, "run", "spawn", "gateway/checkout-flow")

	require.Equal(t, 1, code)
	require.Empty(t, stdout)
	require.True(t, strings.HasPrefix(stderr, "ele: rex window new: the session went away"), stderr)
	require.Equal(t, []string{"w1"}, launcher.closed, "a window with no spawn event is a session nothing guards")
	require.Empty(t, foldRun(t, ledger.Directory(os.Getenv("ELE_HOME"), runTestID)).Tabs)
}

func TestRunSpawnClosesTheWindowOfATabItCannotRecord(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root writes a read-only ledger")
	}
	_, _, launcher := spawnFixture(t)
	directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
	require.NoError(t, os.Chmod(filepath.Join(directory, "events.jsonl"), 0o400))

	stdout, stderr, code := runSplit(t, "run", "spawn", "gateway/checkout-flow")

	require.Equal(t, 1, code)
	require.Empty(t, stdout)
	require.Contains(t, stderr, "permission denied")
	require.Len(t, launcher.opened, 1)
	require.Equal(t, []string{"w1"}, launcher.closed, "a window with no spawn event is a session nothing guards")
	require.Empty(t, foldRun(t, directory).Tabs)
}

func TestRunSpawnLaunchesPickupWithTheGateInItsEnvironment(t *testing.T) {
	block := []string{"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=url.ele-run-no-push://.pushInsteadOf", "GIT_CONFIG_VALUE_0="}
	environment := func(tab string, deny string) []string {
		return append(append([]string{"ELE_RUN=" + runTestID, "ELE_RUN_TAB=" + tab, "ELE_RUN_DENY=" + deny}, block...), "ELE_HOME="+os.Getenv("ELE_HOME"))
	}
	peer := func(tab string) string { return "ele-" + runTestID + "-" + tab }
	prompt := func(tab string, item string, path string) string {
		return "/ele:plan run tab " + tab + " of run " + runTestID + ": pick up " + item + " in " + path + "."
	}
	spawn := func(t *testing.T, ref string) string {
		t.Helper()
		stdout, stderr, code := runSplit(t, "run", "spawn", ref)
		require.Equal(t, 0, code, stderr)
		require.Empty(t, stderr)
		return stdout
	}

	t.Run("with claude where the run names no launcher", func(t *testing.T) {
		gateway, _, launcher := spawnFixture(t)
		head := headOf(t, gateway)

		stdout := spawn(t, "gateway/checkout-flow")

		require.Equal(t, "Spawned t1 for gateway/checkout-flow add-endpoint in "+gateway+": peer "+peer("t1")+".\n", stdout)
		require.Equal(t, []ledger.Launch{{
			Arguments:   []string{"claude", "-n", peer("t1"), "--", prompt("t1", "add-endpoint", "checkout-flow.md")},
			Directory:   gateway,
			Environment: environment("t1", `["task deploy*"]`),
			Label:       peer("t1"),
		}}, launcher.opened)
		require.Equal(t, []ledger.Tab{{
			Base: head, Block: "b1", Checkout: gateway, Deny: []string{"task deploy*"}, ID: "t1", Item: "add-endpoint", LastEvent: runStart, Path: "checkout-flow.md",
			Peer: peer("t1"), Plan: "gateway/checkout-flow", Spawned: runStart, State: ledger.TabSpawned, Window: "w1", Writes: true,
		}}, foldRun(t, ledger.Directory(os.Getenv("ELE_HOME"), runTestID)).Tabs)
		require.Equal(t, map[string][]string{"gateway/checkout-flow": {"notes/order-page"}, "notes/order-page": {"gateway/checkout-flow"}}, foldRun(t, ledger.Directory(os.Getenv("ELE_HOME"), runTestID)).Ties)
		require.Equal(t, map[string][]string{"gateway/checkout-flow": {"add-endpoint"}}, foldRun(t, ledger.Directory(os.Getenv("ELE_HOME"), runTestID)).Waits, "recorded beside the ties, for ele run commit")
	})

	t.Run("in a checkout whose remote sets a pushurl", func(t *testing.T) {
		gateway, _, launcher := spawnFixture(t)
		runGit(t, gateway, "remote", "add", "origin", "/w/gateway.git")
		runGit(t, gateway, "remote", "set-url", "--push", "origin", "/w/fork.git")

		spawn(t, "gateway/checkout-flow")

		require.Len(t, launcher.opened, 1)
		require.Equal(t, []string{
			"ELE_RUN=" + runTestID, "ELE_RUN_TAB=t1", `ELE_RUN_DENY=["task deploy*"]`, "GIT_CONFIG_COUNT=2", "GIT_CONFIG_KEY_0=remote.origin.pushurl", "GIT_CONFIG_VALUE_0=",
			"GIT_CONFIG_KEY_1=url.ele-run-no-push://.pushInsteadOf", "GIT_CONFIG_VALUE_1=", "ELE_HOME=" + os.Getenv("ELE_HOME"),
		}, launcher.opened[0].Environment)
	})

	t.Run("with the run's launcher and plugin directory", func(t *testing.T) {
		plugin := t.TempDir()
		_, _, launcher := spawnFixture(t, "--launcher", "hclaude  --model x", "--plugin-dir", plugin)
		writeFile(t, filepath.Join(os.Getenv("ELE_HOME"), "config.json"), `{"profiles": {"claude": {"run_tab_model": "opus"}}}`)

		spawn(t, "gateway/checkout-flow")

		require.Len(t, launcher.opened, 1)
		require.Equal(t, []string{"hclaude", "--model", "x", "-n", peer("t1"), "--plugin-dir", plugin, "--", prompt("t1", "add-endpoint", "checkout-flow.md")}, launcher.opened[0].Arguments, "the launcher's own --model wins over run_tab_model")
	})

	t.Run("with run_tab_model set and a launcher naming its own --model= model", func(t *testing.T) {
		_, _, launcher := spawnFixture(t, "--launcher", "claude --model=haiku")
		writeFile(t, filepath.Join(os.Getenv("ELE_HOME"), "config.json"), `{"profiles": {"claude": {"run_tab_model": "opus"}}}`)

		spawn(t, "gateway/checkout-flow")

		require.Len(t, launcher.opened, 1)
		require.Equal(t, []string{"claude", "--model=haiku", "-n", peer("t1"), "--", prompt("t1", "add-endpoint", "checkout-flow.md")}, launcher.opened[0].Arguments)
	})

	t.Run("with run_tab_model set for the coordinator's profile", func(t *testing.T) {
		_, _, launcher := spawnFixture(t)
		writeFile(t, filepath.Join(os.Getenv("ELE_HOME"), "config.json"), `{"profiles": {"claude": {"run_tab_model": "opus"}, "work": {"run_tab_model": "haiku"}}}`)

		spawn(t, "gateway/checkout-flow")

		require.Len(t, launcher.opened, 1)
		require.Equal(t, []string{"claude", "-n", peer("t1"), "--model", "opus", "--", prompt("t1", "add-endpoint", "checkout-flow.md")}, launcher.opened[0].Arguments, "the option is read for the profile spawn runs in, the coordinator's")
	})

	t.Run("in another repository while a tab writes in the first", func(t *testing.T) {
		gateway, notesRepository, launcher := spawnFixture(t)
		directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
		writeFile(t, filepath.Join(gateway, "checkout-flow.md"), spawnGatewayDone)
		require.NoError(t, ledger.Append(directory, ledger.Event{Checkout: gateway, Kind: ledger.EventSpawn, Tab: "t1", Writes: true}))

		stdout := spawn(t, "notes/order-page")

		require.Equal(t, "Spawned t2 for notes/order-page show-order in "+notesRepository+": peer "+peer("t2")+".\n", stdout)
		require.Equal(t, []ledger.Launch{{
			Arguments:   []string{"claude", "-n", peer("t2"), "--", prompt("t2", "show-order", "order-page.md")},
			Directory:   notesRepository,
			Environment: environment("t2", "[]"),
			Label:       peer("t2"),
		}}, launcher.opened)
		tab := foldRun(t, directory).Tabs[1]
		require.Equal(t, []string{headOf(t, notesRepository), notesRepository, "order-page.md", "notes/order-page"}, []string{tab.Base, tab.Checkout, tab.Path, tab.Plan})
	})

	t.Run("over another session's files once the user ruled what an ended tab left", func(t *testing.T) {
		ended := map[string][]ledger.Event{
			"committed short of done": {
				{Kind: ledger.EventReport, Short: true, Text: "Added the endpoint; staging is next."},
				{By: ledger.ByRun, Commit: "c1", Kind: ledger.EventCommit, Short: true},
				{Kind: ledger.EventClosed},
			},
			"gone":                       {{Kind: ledger.EventGone, Reason: "other"}},
			"reported and not committed": {{Kind: ledger.EventReport, Text: "Added the endpoint."}, {Kind: ledger.EventGone, Reason: "other"}},
		}
		for name, events := range ended {
			for _, ruled := range [][]string{nil, {"endpoint.go"}} {
				t.Run(fmt.Sprintf("%s, ruled to have left %v", name, ruled), func(t *testing.T) {
					gateway, _, launcher := spawnFixture(t)
					directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
					spawn(t, "gateway/checkout-flow")
					for _, event := range events {
						event.Tab = "t1"
						require.NoError(t, ledger.Append(directory, event))
					}
					writeFile(t, filepath.Join(gateway, "hap-1.md"), "# Another session's draft\n")
					require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventLeft, Paths: ruled, Tab: "t1"}))
					writeFile(t, filepath.Join(gateway, "hap-1.md"), "# Another session's draft, edited on\n")
					writeFile(t, filepath.Join(gateway, "hap-2.md"), "# Another session's next draft\n")
					head := headOf(t, gateway)

					spawn(t, "gateway/checkout-flow")

					require.Len(t, launcher.opened, 2, "paths the user ruled no part of the ended tab's leftovers hold no tab, however the other session goes on")
					require.Equal(t, head, headOf(t, gateway), "nobody committed the other session's files")
					status, err := exec.Command("git", "-C", gateway, "status", "--porcelain").Output()
					require.NoError(t, err)
					require.Equal(t, "?? hap-1.md\n?? hap-2.md\n", string(status), "nobody moved or discarded them")
				})
			}
		}
	})

	t.Run("over changed paths a closed tab left", func(t *testing.T) {
		gateway, _, launcher := spawnFixture(t)
		directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
		spawn(t, "gateway/checkout-flow")
		for _, event := range []ledger.Event{{Kind: ledger.EventReport, Text: "Added the endpoint."}, {By: ledger.ByRun, Commit: "c1", Kind: ledger.EventCommit}, {Kind: ledger.EventClosed}} {
			event.Tab = "t1"
			require.NoError(t, ledger.Append(directory, event))
		}
		writeFile(t, filepath.Join(gateway, "notes.txt"), "the user's own\n")

		spawn(t, "gateway/checkout-flow")

		require.Len(t, launcher.opened, 2, "what the user left in a checkout whose last tab finished holds no tab")
	})

	t.Run("over changed paths a tab closed on a commit ele run commit did not make left", func(t *testing.T) {
		for name, ruled := range map[string][]string{"ruled to have left notes.txt": {"notes.txt"}, "with no ruling": nil} {
			t.Run(name, func(t *testing.T) {
				gateway, _, launcher := spawnFixture(t)
				directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
				spawn(t, "gateway/checkout-flow")
				for _, event := range []ledger.Event{{Kind: ledger.EventReport, Text: "Added the endpoint."}, {Commit: "c1", Kind: ledger.EventCommit}, {Kind: ledger.EventClosed}} {
					event.Tab = "t1"
					require.NoError(t, ledger.Append(directory, event))
				}
				writeFile(t, filepath.Join(gateway, "notes.txt"), "the user's own\n")
				if ruled != nil {
					require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventLeft, Paths: ruled, Tab: "t1"}))
				}

				spawn(t, "gateway/checkout-flow")

				require.Len(t, launcher.opened, 2, "the user closed it on their word that the item is committed")
			})
		}
	})

	t.Run("where nothing in the checkout holds a second tab", func(t *testing.T) {
		gateway, notesRepository, launcher := spawnFixture(t)
		directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
		spawn(t, "gateway/checkout-flow")
		require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventReport, Tab: "t1", Text: "Added the endpoint."}))
		require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventGone, Reason: "other", Tab: "t1"}))
		require.NoError(t, ledger.Append(directory, ledger.Event{Checkout: gateway, Item: "alignment", Kind: ledger.EventSpawn, Tab: "t2"}))
		seedRun(t, "ended-20261211-1",
			ledger.Event{Kind: ledger.EventStart, Ref: "notes:other.md", Root: notesRepository, Spec: "other.md"},
			ledger.Event{Checkout: gateway, Kind: ledger.EventSpawn, Tab: "t1", Writes: true},
			ledger.Event{Kind: ledger.EventDone},
		)
		seedRun(t, "other-20261211-1",
			ledger.Event{Kind: ledger.EventStart, Ref: "notes:other.md", Root: notesRepository, Spec: "other.md"},
			ledger.Event{Checkout: gateway, Kind: ledger.EventSpawn, Tab: "t1", Writes: true},
			ledger.Event{Kind: ledger.EventGone, Tab: "t1"},
		)

		stdout := spawn(t, "gateway/checkout-flow")

		require.Equal(t, "Spawned t3 for gateway/checkout-flow add-endpoint in "+gateway+": peer "+peer("t3")+".\n", stdout,
			"a clean checkout a gone tab left, a live tab that only reads, an ended run's tab and another run's gone tab hold nothing")
		require.Len(t, launcher.opened, 2)
		require.Equal(t, environment("t3", `["task deploy*"]`), launcher.opened[1].Environment)
	})
}

func TestRunSpawnRefuses(t *testing.T) {
	notReady := "ele: " + specPath + " is not ready to run; ele spec check --run " + specPath + " lists why\n"
	tests := []struct {
		arrange func(t *testing.T, gateway string, notesRepository string, launcher *fakeLauncher)
		name    string
		opened  int
		ref     string
		start   []string
		stderr  func(gateway string) string
	}{
		{
			arrange: func(t *testing.T, _ string, _ string, _ *fakeLauncher) { t.Setenv("ELE_HARNESS", "omp") },
			name:    "a coordinator under omp",
			stderr: func(string) string {
				return "ele: run spawn needs a Claude Code coordinator: the commit's yes is read from Claude Code's picker record and a tab is rung with SendMessage, and omp has neither\n"
			},
		},
		{
			arrange: func(t *testing.T, gateway string, _ string, _ *fakeLauncher) {
				spawnTab(t)
				runGit(t, gateway, "config", "status.showUntrackedFiles", "no")
				gone(t, "t1")
				writeFile(t, filepath.Join(gateway, "left.go"), "package left\n")
				writeFile(t, filepath.Join(gateway, "also.go"), "package left\n")
			},
			name:   "a dirty checkout a gone tab left",
			opened: 1,
			stderr: func(gateway string) string {
				return "ele: " + gateway + " is dirty and tab t1, which worked there, is gone: 2 changed paths; settle them first, or ele run left t1 records what the tab left\n"
			},
		},
		{
			arrange: func(t *testing.T, gateway string, _ string, _ *fakeLauncher) {
				spawnTab(t)
				directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
				require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventReport, Tab: "t1", Text: "Added the endpoint."}))
				require.NoError(t, ledger.Append(directory, ledger.Event{By: ledger.ByRun, Commit: "c1", Kind: ledger.EventCommit, Tab: "t1"}))
				gone(t, "t1")
				writeFile(t, filepath.Join(gateway, "left.go"), "package left\n")
			},
			name:   "a dirty checkout a gone tab left after its commit",
			opened: 1,
			stderr: func(gateway string) string {
				return "ele: " + gateway + " is dirty and tab t1, which worked there, is gone: 1 changed path; settle them first, or ele run left t1 records what the tab left\n"
			},
		},
		{
			arrange: func(t *testing.T, gateway string, _ string, _ *fakeLauncher) {
				spawnTab(t)
				directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
				require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventReport, Tab: "t1", Text: "Added the endpoint."}))
				require.NoError(t, ledger.Append(directory, ledger.Event{Commit: "c1", Kind: ledger.EventCommit, Tab: "t1"}))
				gone(t, "t1")
				writeFile(t, filepath.Join(gateway, "left.go"), "package left\n")
			},
			name:   "a dirty checkout a gone tab left after no commit but one ele run commit did not make",
			opened: 1,
			stderr: func(gateway string) string {
				return "ele: add-endpoint is reported and not committed in " + gateway + "; commit it, or ele run left t1 records what the tab left\n"
			},
		},
		{
			arrange: func(t *testing.T, gateway string, _ string, _ *fakeLauncher) {
				spawnTab(t)
				directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
				for _, event := range []ledger.Event{
					{Kind: ledger.EventReport, Short: true, Text: "Added the endpoint; staging is next."},
					{By: ledger.ByRun, Commit: "c1", Kind: ledger.EventCommit, Short: true},
					{Commit: "c2", Kind: ledger.EventCommit},
					{Kind: ledger.EventClosed},
				} {
					event.Tab = "t1"
					require.NoError(t, ledger.Append(directory, event))
				}
				writeFile(t, filepath.Join(gateway, "left.go"), "package left\n")
			},
			name:   "a dirty checkout a tab committed short of done left, closed over a commit ele run commit did not make",
			opened: 1,
			stderr: func(gateway string) string {
				return "ele: add-endpoint was committed short of done, and 1 changed path is left uncommitted in " + gateway + "; settle them first, or ele run left t1 records what the tab left\n"
			},
		},
		{
			arrange: func(t *testing.T, gateway string, _ string, _ *fakeLauncher) {
				spawnTab(t)
				gone(t, "t1")
				writeFile(t, filepath.Join(gateway, "left.go"), "package left\n")
				writeFile(t, filepath.Join(gateway, "hap-1.md"), "# Another session's draft\n")
				require.NoError(t, ledger.Append(ledger.Directory(os.Getenv("ELE_HOME"), runTestID), ledger.Event{Kind: ledger.EventLeft, Paths: []string{"left.go"}, Tab: "t1"}))
			},
			name:   "a gone tab ruled to have left a path still changed beside another session's",
			opened: 1,
			stderr: func(gateway string) string {
				return "ele: add-endpoint: the user ruled tab t1 left left.go, and it is still changed in " + gateway + "; commit or discard it, or ele run left t1 rules again\n"
			},
		},
		{
			arrange: func(t *testing.T, gateway string, _ string, _ *fakeLauncher) {
				spawnTab(t)
				gone(t, "t1")
				writeFile(t, filepath.Join(gateway, "left.go"), "package left\n")
				writeFile(t, filepath.Join(gateway, "right.go"), "package right\n")
				writeFile(t, filepath.Join(gateway, "hap-1.md"), "# Another session's draft\n")
				require.NoError(t, ledger.Append(ledger.Directory(os.Getenv("ELE_HOME"), runTestID), ledger.Event{Kind: ledger.EventLeft, Paths: []string{"left.go", "right.go"}, Tab: "t1"}))
			},
			name:   "a gone tab ruled to have left two paths still changed beside another session's",
			opened: 1,
			stderr: func(gateway string) string {
				return "ele: add-endpoint: the user ruled tab t1 left left.go, right.go, and 2 changed paths under them are still in " + gateway + "; commit or discard them, or ele run left t1 rules again\n"
			},
		},
		{
			arrange: func(t *testing.T, gateway string, _ string, _ *fakeLauncher) {
				spawnTab(t)
				gone(t, "t1")
				writeFile(t, filepath.Join(gateway, "left.go"), "package left\n")
				writeFile(t, filepath.Join(gateway, "hap-1.md"), "# Another session's draft\n")
				require.NoError(t, ledger.Append(ledger.Directory(os.Getenv("ELE_HOME"), runTestID), ledger.Event{Kind: ledger.EventLeft, Paths: []string{"left.go", "right.go"}, Tab: "t1"}))
			},
			name:   "a gone tab ruled to have left two paths, one still changed beside another session's",
			opened: 1,
			stderr: func(gateway string) string {
				return "ele: add-endpoint: the user ruled tab t1 left left.go, right.go, and 1 changed path under them is still in " + gateway + "; commit or discard them, or ele run left t1 rules again\n"
			},
		},
		{
			arrange: func(t *testing.T, _ string, _ string, launcher *fakeLauncher) {
				launcher.failure = errors.New("rex window new: exit status 3: no Rex session")
			},
			name:   "a launch Rex fails",
			opened: 1,
			stderr: func(string) string { return "ele: rex window new: exit status 3: no Rex session\n" },
		},
		{name: "a launcher that starts omp", start: []string{"--launcher", "/opt/bin/omp --model x"}, stderr: func(string) string {
			return "ele: launcher /opt/bin/omp --model x starts omp, and omp tabs are not built\n"
		}},
		{
			arrange: func(t *testing.T, gateway string, _ string, _ *fakeLauncher) {
				writeFile(t, filepath.Join(gateway, "checkout-flow.md"), spawnGatewayDone+"- [ ] Fold the plan into its spec and delete it\n")
			},
			name: "a next item with no name",
			stderr: func(string) string {
				return "ele: gateway/checkout-flow: its next item has no name, as a closing action has none, and a tab takes a named item\n"
			},
		},
		{name: "a plan the spec does not list", ref: "gateway/absent", stderr: func(string) string { return "ele: " + specPath + " lists no plan gateway/absent\n" }},
		{
			arrange: func(t *testing.T, gateway string, _ string, _ *fakeLauncher) {
				writeFile(t, filepath.Join(gateway, "checkout-flow.md"), spawnGatewayDone)
			},
			name:   "a plan with every item done",
			stderr: func(string) string { return "ele: gateway/checkout-flow: every item is done\n" },
		},
		{name: "a plan with every open item blocked", ref: "notes/order-page", stderr: func(string) string { return "ele: notes/order-page: every open item is blocked\n" }},
		{
			arrange: func(t *testing.T, gateway string, _ string, _ *fakeLauncher) {
				spawnTab(t)
				directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
				require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventReport, Tab: "t1", Text: "Added the endpoint."}))
				gone(t, "t1")
				writeFile(t, filepath.Join(gateway, "endpoint.go"), "package endpoint\n")
				writeFile(t, filepath.Join(gateway, "hap-1.md"), "# Another session's draft\n")
				require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventLeft, Paths: []string{"endpoint.go"}, Tab: "t1"}))
			},
			name:   "a reported tab ruled to have left a path still changed beside another session's",
			opened: 1,
			stderr: func(gateway string) string {
				return "ele: add-endpoint: the user ruled tab t1 left endpoint.go, and it is still changed in " + gateway + "; commit or discard it, or ele run left t1 rules again\n"
			},
		},
		{arrange: func(t *testing.T, _ string, _ string, _ *fakeLauncher) { spawnTab(t) }, name: "a second writing tab in a checkout", opened: 1, stderr: func(gateway string) string {
			return "ele: tab t1 is writing in " + gateway + "; one writing tab per checkout\n"
		}},
		{
			arrange: func(t *testing.T, gateway string, _ string, _ *fakeLauncher) {
				spawnTab(t)
				directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
				require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventReport, Short: true, Tab: "t1", Text: "Added the endpoint; staging is next."}))
				require.NoError(t, ledger.Append(directory, ledger.Event{By: ledger.ByRun, Commit: "c1", Kind: ledger.EventCommit, Short: true, Tab: "t1"}))
				gone(t, "t1")
				writeFile(t, filepath.Join(gateway, "endpoint.go"), "package endpoint\n")
				writeFile(t, filepath.Join(gateway, "hap-1.md"), "# Another session's draft\n")
				writeFile(t, filepath.Join(gateway, "hap-2.md"), "# Another session's draft\n")
				require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventLeft, Paths: []string{"endpoint.go"}, Tab: "t1"}))
			},
			name:   "a short-committed tab ruled to have left a path still changed beside another session's",
			opened: 1,
			stderr: func(gateway string) string {
				return "ele: add-endpoint: the user ruled tab t1 left endpoint.go, and it is still changed in " + gateway + "; commit or discard it, or ele run left t1 rules again\n"
			},
		},
		{
			arrange: func(t *testing.T, gateway string, _ string, _ *fakeLauncher) {
				writeFile(t, filepath.Join(gateway, specPath), strings.Replace(specReady, "  - done when a call returns an order id\n", "", 1))
			},
			name:   "a spec no longer ready to plan",
			stderr: func(string) string { return notReady },
		},
		{
			arrange: func(t *testing.T, _ string, notesRepository string, _ *fakeLauncher) {
				writeFile(t, filepath.Join(notesRepository, "order-page.md"), strings.Replace(specNotesPlan, "checkout.md", "other.md", 1))
			},
			name:   "a spec not ready to run",
			stderr: func(string) string { return notReady },
		},
		{
			arrange: func(t *testing.T, gateway string, _ string, _ *fakeLauncher) {
				spawnTab(t)
				directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
				require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventReport, Tab: "t1", Text: "Added the endpoint."}))
				gone(t, "t1")
				writeFile(t, filepath.Join(gateway, "endpoint.go"), "package endpoint\n")
			},
			name:   "an uncommitted reported item",
			opened: 1,
			stderr: func(gateway string) string {
				return "ele: add-endpoint is reported and not committed in " + gateway + "; commit it, or ele run left t1 records what the tab left\n"
			},
		},
		{
			arrange: func(t *testing.T, gateway string, _ string, _ *fakeLauncher) {
				spawnTab(t)
				directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
				require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventReport, Short: true, Tab: "t1", Text: "Added the endpoint; staging is next."}))
				require.NoError(t, ledger.Append(directory, ledger.Event{By: ledger.ByRun, Commit: "c1", Kind: ledger.EventCommit, Short: true, Subject: "feat: add the endpoint", Tab: "t1"}))
				gone(t, "t1")
				writeFile(t, filepath.Join(gateway, "endpoint.go"), "package endpoint\n")
			},
			name:   "an item committed short of done with a path left uncommitted",
			opened: 1,
			stderr: func(gateway string) string {
				return "ele: add-endpoint was committed short of done, and 1 changed path is left uncommitted in " + gateway + "; settle them first, or ele run left t1 records what the tab left\n"
			},
		},
		{
			arrange: func(t *testing.T, gateway string, notesRepository string, _ *fakeLauncher) {
				seedRun(t, spawnOtherRun,
					ledger.Event{Kind: ledger.EventStart, Ref: "notes:other.md", Root: notesRepository, Spec: "other.md"},
					ledger.Event{Checkout: gateway, Kind: ledger.EventSpawn, Tab: "t4"},
				)
			},
			name: "another run's live tab in the checkout",
			stderr: func(gateway string) string {
				return "ele: run " + spawnOtherRun + " has live tab t4 in " + gateway + "\n"
			},
		},
		{arrange: func(t *testing.T, _ string, _ string, _ *fakeLauncher) { t.Setenv("ELE_RUN_TAB", "t1") }, name: "in a run tab", stderr: func(string) string {
			return "ele: run spawn is the coordinator's; a tab reports and asks\n"
		}},
		{
			arrange: func(t *testing.T, _ string, notesRepository string, _ *fakeLauncher) {
				t.Chdir(notesRepository)
				t.Setenv("ELE_RUN", runTestID)
			},
			name: "outside the checkout the spec is in",
			stderr: func(gateway string) string {
				return "ele: run " + runTestID + " is of a spec in " + gateway + "; ele run spawn runs there\n"
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gateway, notesRepository, launcher := spawnFixture(t, test.start...)
			if test.arrange != nil {
				test.arrange(t, gateway, notesRepository, launcher)
			}
			directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
			before, err := ledger.Read(directory)
			require.NoError(t, err)

			stdout, stderr, code := runSplit(t, "run", "spawn", cmp.Or(test.ref, "gateway/checkout-flow"))

			require.Equal(t, 1, code)
			require.Empty(t, stdout)
			require.Equal(t, test.stderr(gateway), stderr)
			require.Len(t, launcher.opened, test.opened)
			after, err := ledger.Read(directory)
			require.NoError(t, err)
			require.Equal(t, before, after, "a refused spawn records nothing")
		})
	}
}

func TestRunSpawnRefusesACoordinatorOnAnotherProfileThanItsTabs(t *testing.T) {
	refused := func(launcher string, on string, coordinator string, start string) string {
		return "ele: run " + runTestID + "'s launcher " + launcher + " starts tabs on " + on + ", another Claude profile than this session's " + coordinator +
			", and a session reaches no peer on another profile: resume from a session started with " + start + "\n"
	}
	tests := []struct {
		coordinator func(base string) string
		launcher    func(base string) string
		name        string
		stderr      func(home string, base string) string
		tabProfile  func(base string) string
	}{
		{
			coordinator: func(base string) string { return filepath.Join(base, "hyve") },
			launcher:    func(string) string { return "env -i PATH=/usr/bin claude" },
			name:        "a launcher clearing the environment",
			stderr: func(home string, base string) string {
				return refused("env -i PATH=/usr/bin claude", filepath.Join(home, ".claude"), filepath.Join(base, "hyve"), "env -u CLAUDE_CONFIG_DIR claude")
			},
		},
		{
			coordinator: func(base string) string { return filepath.Join(base, "hyve") },
			launcher:    func(string) string { return "env --ignore-environment PATH=/usr/bin claude" },
			name:        "a launcher clearing the environment in a long option",
			stderr: func(home string, base string) string {
				return refused("env --ignore-environment PATH=/usr/bin claude", filepath.Join(home, ".claude"), filepath.Join(base, "hyve"), "env -u CLAUDE_CONFIG_DIR claude")
			},
		},
		{
			coordinator: func(base string) string { return filepath.Join(base, "hyve") },
			launcher:    func(string) string { return "env - PATH=/usr/bin claude" },
			name:        "a launcher clearing the environment with -",
			stderr: func(home string, base string) string {
				return refused("env - PATH=/usr/bin claude", filepath.Join(home, ".claude"), filepath.Join(base, "hyve"), "env -u CLAUDE_CONFIG_DIR claude")
			},
		},
		{
			coordinator: func(base string) string { return filepath.Join(base, "hyve") },
			launcher:    func(string) string { return "env -u" },
			name:        "a launcher ending in -u",
		},
		{
			coordinator: func(string) string { return "/p/a" },
			launcher:    func(string) string { return "env -- CLAUDE_CONFIG_DIR=/p/b claude" },
			name:        "a launcher ending its options with --",
			stderr: func(string, string) string {
				return refused("env -- CLAUDE_CONFIG_DIR=/p/b claude", "/p/b", "/p/a", "env CLAUDE_CONFIG_DIR='/p/b' claude")
			},
		},
		{
			coordinator: func(base string) string { return filepath.Join(base, "hyve") },
			launcher:    func(string) string { return "env CLAUDE_CONFIG_DIR=hyve claude" },
			name:        "a launcher naming a relative profile",
		},
		{
			coordinator: func(base string) string { return filepath.Join(base, "hyve") },
			launcher:    func(string) string { return "claude" },
			name:        "a launcher naming no profile",
		},
		{
			coordinator: func(string) string { return "" },
			launcher:    func(string) string { return "env CLAUDE_CONFIG_DIR=/p/hyve claude --chrome" },
			name:        "a launcher on another profile",
			stderr: func(home string, _ string) string {
				return refused("env CLAUDE_CONFIG_DIR=/p/hyve claude --chrome", "/p/hyve", filepath.Join(home, ".claude"), "env CLAUDE_CONFIG_DIR='/p/hyve' claude")
			},
		},
		{
			coordinator: func(base string) string { return filepath.Join(base, "hyve") },
			launcher: func(base string) string {
				return "env CLAUDE_CONFIG_DIR=" + filepath.Join(base, "hyve") + " claude"
			},
			name: "a launcher on the coordinator's profile and a live tab on another",
			stderr: func(_ string, base string) string {
				return "ele: run " + runTestID + " has a tab on another Claude profile than this session's " + filepath.Join(base, "hyve") + " (t1 on " + filepath.Join(base, "other") +
					"), and a session reaches no peer on another profile: resume from a session started with env CLAUDE_CONFIG_DIR='" + filepath.Join(base, "other") + "' claude\n"
			},
			tabProfile: func(base string) string { return filepath.Join(base, "other") },
		},
		{
			coordinator: func(base string) string { return filepath.Join(base, "hyve") },
			launcher: func(base string) string {
				return "env CLAUDE_CONFIG_DIR=" + filepath.Join(base, "hyve-link") + " claude"
			},
			name: "a launcher on the coordinator's profile through a link",
		},
		{
			coordinator: func(string) string { return "/p/a" },
			launcher:    func(string) string { return "env CLAUDE_CONFIG_DIR=/p/a CLAUDE_CONFIG_DIR=/p/b claude" },
			name:        "a launcher setting the profile twice",
			stderr: func(string, string) string {
				return refused("env CLAUDE_CONFIG_DIR=/p/a CLAUDE_CONFIG_DIR=/p/b claude", "/p/b", "/p/a", "env CLAUDE_CONFIG_DIR='/p/b' claude")
			},
		},
		{
			coordinator: func(base string) string { return filepath.Join(base, "hyve") },
			launcher:    func(string) string { return "env CLAUDE_CONFIG_DIR=/p/b CLAUDE_CONFIG_DIR=hyve claude" },
			name:        "a launcher setting the profile twice, the last relative",
		},
		{
			coordinator: func(base string) string { return filepath.Join(base, "hyve") },
			launcher:    func(string) string { return "env -u OTHER claude" },
			name:        "a launcher unsetting another variable",
		},
		{
			coordinator: func(base string) string { return filepath.Join(base, "hyve") },
			launcher:    func(string) string { return "env -u CLAUDE_CONFIG_DIR claude" },
			name:        "a launcher unsetting the profile",
			stderr: func(home string, base string) string {
				return refused("env -u CLAUDE_CONFIG_DIR claude", filepath.Join(home, ".claude"), filepath.Join(base, "hyve"), "env -u CLAUDE_CONFIG_DIR claude")
			},
		},
		{
			coordinator: func(base string) string { return filepath.Join(base, "hyve") },
			launcher:    func(string) string { return "env --unset=CLAUDE_CONFIG_DIR claude" },
			name:        "a launcher unsetting the profile in one long word",
			stderr: func(home string, base string) string {
				return refused("env --unset=CLAUDE_CONFIG_DIR claude", filepath.Join(home, ".claude"), filepath.Join(base, "hyve"), "env -u CLAUDE_CONFIG_DIR claude")
			},
		},
		{
			coordinator: func(base string) string { return filepath.Join(base, "hyve") },
			launcher:    func(string) string { return "env -uCLAUDE_CONFIG_DIR claude" },
			name:        "a launcher unsetting the profile in one short word",
			stderr: func(home string, base string) string {
				return refused("env -uCLAUDE_CONFIG_DIR claude", filepath.Join(home, ".claude"), filepath.Join(base, "hyve"), "env -u CLAUDE_CONFIG_DIR claude")
			},
		},
		{
			coordinator: func(base string) string { return filepath.Join(base, "hyve") },
			launcher:    func(string) string { return "env --unset CLAUDE_CONFIG_DIR claude" },
			name:        "a launcher unsetting the profile in two long words",
			stderr: func(home string, base string) string {
				return refused("env --unset CLAUDE_CONFIG_DIR claude", filepath.Join(home, ".claude"), filepath.Join(base, "hyve"), "env -u CLAUDE_CONFIG_DIR claude")
			},
		},
		{
			coordinator: func(base string) string { return filepath.Join(base, "hyve") },
			launcher:    func(string) string { return "env -v CLAUDE_CONFIG_DIR=/p/other claude" },
			name:        "a launcher with an option ele does not read",
		},
		{
			coordinator: func(string) string { return "" },
			launcher:    func(string) string { return "claude" },
			name:        "a live tab on another profile",
			stderr: func(home string, base string) string {
				return "ele: run " + runTestID + " has a tab on another Claude profile than this session's " + filepath.Join(home, ".claude") + " (t1 on " + filepath.Join(base, "hyve") +
					"), and a session reaches no peer on another profile: resume from a session started with env CLAUDE_CONFIG_DIR='" + filepath.Join(base, "hyve") + "' claude\n"
			},
			tabProfile: func(base string) string { return filepath.Join(base, "hyve") },
		},
		{
			coordinator: func(base string) string { return filepath.Join(base, "hyve") },
			launcher:    func(string) string { return "env claude CLAUDE_CONFIG_DIR=/p/other" },
			name:        "a profile word after the command",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			base, err := filepath.EvalSymlinks(t.TempDir())
			require.NoError(t, err)
			require.NoError(t, os.MkdirAll(filepath.Join(base, "hyve"), 0o755))
			require.NoError(t, os.Symlink(filepath.Join(base, "hyve"), filepath.Join(base, "hyve-link")))
			_, _, launcher := spawnFixture(t, "--launcher", test.launcher(base))
			home, err := filepath.EvalSymlinks(os.Getenv("HOME"))
			require.NoError(t, err)
			t.Setenv("HOME", home)
			directory := ledger.Directory(os.Getenv("ELE_HOME"), runTestID)
			if test.tabProfile != nil {
				require.NoError(t, ledger.Append(directory, ledger.Event{Checkout: "/w/elsewhere", Item: "item-t1", Kind: ledger.EventSpawn, Peer: "ele-" + runTestID + "-t1", Plan: "notes/order-page", Tab: "t1", Writes: true}))
				require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventBind, Session: "st1", Tab: "t1", Transcript: filepath.Join(test.tabProfile(base), "projects", "-w-elsewhere", "st1.jsonl")}))
			}
			t.Setenv("CLAUDE_CONFIG_DIR", test.coordinator(base))
			before, err := ledger.Read(directory)
			require.NoError(t, err)

			stdout, stderr, code := runSplit(t, "run", "spawn", "gateway/checkout-flow")

			if test.stderr == nil {
				require.Equal(t, 0, code, stderr)
				require.Len(t, launcher.opened, 1)
				return
			}
			require.Equal(t, 1, code, stdout)
			require.Empty(t, stdout)
			require.Equal(t, test.stderr(home, base), stderr)
			require.Empty(t, launcher.opened)
			after, err := ledger.Read(directory)
			require.NoError(t, err)
			require.Equal(t, before, after, "a refused spawn records nothing")
		})
	}
}

func TestTabLaunchSaysWhichTabReadsOnly(t *testing.T) {
	clearGitBlock(t)
	t.Setenv("ELE_HOME", "")
	resolved := resolvedRun{id: runTestID, state: ledger.State{Launcher: "claude"}}
	opening := tabOpening{checkout: "/w/notes", deny: []string{}}
	block := []string{"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=url.ele-run-no-push://.pushInsteadOf", "GIT_CONFIG_VALUE_0="}
	base := append([]string{"ELE_RUN=" + runTestID, "ELE_RUN_TAB=t2", "ELE_RUN_DENY=[]"}, block...)

	writing, err := tabLaunch(resolved, "t2", opening, true, "/ele:plan")
	require.NoError(t, err)
	require.Equal(t, base, writing.Environment, "with no ELE_HOME set, the tab's own data directory is the run's")

	reading, err := tabLaunch(resolved, "t2", opening, false, "/ele:plan-audit")
	require.NoError(t, err)
	require.Equal(t, append(base, "ELE_RUN_READONLY=1"), reading.Environment)
	require.Equal(t, []string{"claude", "-n", "ele-" + runTestID + "-t2", "--", "/ele:plan-audit"}, reading.Arguments)
}

func clearGitBlock(t *testing.T) {
	t.Helper()
	t.Setenv("GIT_CONFIG_COUNT", "0")
}

func gone(t *testing.T, tab string) {
	t.Helper()
	require.NoError(t, ledger.Append(ledger.Directory(os.Getenv("ELE_HOME"), runTestID), ledger.Event{Kind: ledger.EventGone, Reason: "other", Tab: tab}))
}

func headOf(t *testing.T, repository string) string {
	t.Helper()
	output, err := exec.Command("git", "-C", repository, "rev-parse", "HEAD").Output()
	require.NoError(t, err)
	return strings.TrimSpace(string(output))
}

// A run with tabs at each stage of finishing, every event the last wait already told: t1 and t8 are writing tabs
// reported, committed and idle, t2 a read-only tab with its two verdicts in, and t3 to t7 each fall short of closing.
func seedFinishing(t *testing.T) (string, *fakeLauncher) {
	t.Helper()
	root := runHome(t)
	events := []ledger.Event{{Kind: ledger.EventStart, Ref: runRef, Root: root, Spec: specPath}}
	tab := func(id string, spawn ledger.Event, rest ...ledger.Event) {
		spawn.Kind, spawn.Tab = ledger.EventSpawn, id
		spawn.Peer = "ele-" + runTestID + "-" + id
		events = append(events, spawn, ledger.Event{Kind: ledger.EventBind, Session: "s-" + id, Tab: id})
		for _, event := range rest {
			event.Tab = id
			events = append(events, event)
		}
	}
	report := ledger.Event{Kind: ledger.EventReport, Text: "Added the endpoint."}
	commit := ledger.Event{By: ledger.ByRun, Commit: "c1", Kind: ledger.EventCommit, Subject: "feat: add the endpoint"}
	stop, idle := ledger.Event{Kind: ledger.EventStop}, ledger.Event{Kind: ledger.EventIdle, Stopped: runStart}
	verdict := func(ref string) ledger.Event {
		return ledger.Event{Kind: ledger.EventAligned, Plan: ref, Verdict: "holds"}
	}
	both := []string{"gateway/checkout-flow", "notes/order-page"}
	tab("t1", ledger.Event{Item: "add-endpoint", Plan: "gateway/checkout-flow", Window: "w1", Writes: true}, report, commit, stop, idle)
	tab("t2", ledger.Event{Item: "alignment", Plans: both, Window: "w2"}, verdict(both[0]), verdict(both[1]), stop, idle)
	tab("t3", ledger.Event{Window: "w3", Writes: true}, stop, idle)
	tab("t4", ledger.Event{Item: "fix-typo", Plan: "gateway/checkout-flow", Window: "w4", Writes: true}, report, stop, idle)
	tab("t5", ledger.Event{Item: "list-orders", Plan: "notes/order-page", Window: "w5", Writes: true}, report, commit)
	tab("t6", ledger.Event{Plans: both, Window: "w6"}, verdict(both[0]), stop, idle)
	tab("t7", ledger.Event{Window: "w7", Writes: true}, report, commit, ledger.Event{ID: "q1", Kind: ledger.EventQuestion, Text: "Tea?"}, stop, idle)
	tab("t8", ledger.Event{Item: "show-order", Plan: "notes/order-page", Writes: true}, report, commit, stop, idle)
	events = append(events, ledger.Event{Kind: ledger.EventWaited, Through: len(events)})
	return seedRun(t, runTestID, events...), useLauncher(t)
}

// The spec's two plans started, each repository a real one with its plan committed, and a run of the spec started
// from gateway, the working directory. The paths returned are the checkouts' roots as ele prints them.
func spawnFixture(t *testing.T, start ...string) (string, string, *fakeLauncher) {
	t.Helper()
	gateway, notesRepository := specFixture(t)
	pinRunClock(t)
	clearGitBlock(t)
	startSpecPlan(t, gateway, "checkout-flow.md", specGatewayPlan)
	startSpecPlan(t, notesRepository, "order-page.md", specNotesPlan)
	t.Chdir(gateway)
	for _, repository := range []*string{&gateway, &notesRepository} {
		require.NoError(t, os.RemoveAll(filepath.Join(*repository, ".git")))
		runGit(t, *repository, "init", "-q")
		runGit(t, *repository, "add", ".")
		runGit(t, *repository, "commit", "-q", "-m", "chore: start")
		resolved, err := filepath.EvalSymlinks(*repository)
		require.NoError(t, err)
		*repository = resolved
	}
	t.Setenv("CLAUDE_CODE_SESSION_ID", "session-one")
	stdout, stderr, code := runSplit(t, append(append([]string{"run", "start"}, start...), specPath)...)
	require.Equal(t, 0, code, stdout+stderr)
	return gateway, notesRepository, useLauncher(t)
}

func spawnTab(t *testing.T) {
	t.Helper()
	_, stderr, code := runSplit(t, "run", "spawn", "gateway/checkout-flow")
	require.Equal(t, 0, code, stderr)
}

func useLauncher(t *testing.T) *fakeLauncher {
	t.Helper()
	launcher := runLauncher
	t.Cleanup(func() { runLauncher = launcher })
	fake := &fakeLauncher{}
	runLauncher = fake
	return fake
}
