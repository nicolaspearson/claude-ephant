package run

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nicolaspearson/claude-ephant/internal/atomicfile"
)

const (
	appendHelperLines    = 200
	appendHelperReady    = "ELE_RUN_APPEND_READY"
	appendHelperVariable = "ELE_RUN_APPEND_HELPER"
)

func TestAlignmentFallsDueOnlyAtABoundary(t *testing.T) {
	commit := func(sha string, boundary bool) Event {
		return Event{Boundary: boundary, By: ByRun, Commit: sha, Kind: EventCommit, Tab: "t1"}
	}
	held := Event{Commit: "c1", Kind: EventCommit, Tab: "t1"}
	verdict := func(id string, verdict string) Event {
		return Event{ID: id, Kind: EventAligned, Plan: "notes/order", Tab: "t3", Verdict: verdict}
	}
	reader := func(landed int) Event {
		return Event{Kind: EventSpawn, Landed: landed, Plans: []string{"notes/order"}, Tab: "t3"}
	}
	type owed struct {
		commit  string
		rangeOf []string
		verdict string
	}
	tests := []struct {
		events []Event
		name   string
		owed   *owed
	}{
		{events: []Event{commit("c1", false), commit("c2", true)}, name: "a boundary after a commit short of one", owed: &owed{commit: "c2", rangeOf: []string{"c1", "c2"}}},
		{events: []Event{commit("c1", true), reader(1), verdict("v1", VerdictHolds), commit("c2", false), commit("c3", true)}, name: "a boundary after a holds verdict", owed: &owed{commit: "c3", rangeOf: []string{"c2", "c3"}}},
		{events: []Event{held, {Boundary: true, By: ByRun, Commit: "c1", Kind: EventCommit, Tab: "t1"}}, name: "a boundary recorded before its ele run commit event", owed: &owed{commit: "c1", rangeOf: []string{"c1"}}},
		{events: []Event{commit("c1", false), {Kind: EventEndTried, Landed: 1}, commit("c2", false)}, name: "a commit recorded after the end was tried", owed: &owed{commit: "c1", rangeOf: []string{"c1", "c2"}}},
		{events: []Event{commit("c1", false), {Kind: EventEndTried, Landed: 1}}, name: "a commit recorded before the end was tried", owed: &owed{commit: "c1", rangeOf: []string{"c1"}}},
		{events: []Event{commit("c1", true), reader(1), verdict("v1", VerdictHolds), commit("c2", false)}, name: "a commit short of a boundary after a holds verdict"},
		{events: []Event{commit("c1", false), {Kind: EventAbort}}, name: "a commit short of a boundary in an aborted run", owed: &owed{commit: "c1", rangeOf: []string{"c1"}}},
		{
			events: []Event{
				commit("c1", true), reader(1), verdict("v1", VerdictMisaligned),
				{Findings: []string{"v1"}, Item: "align-1", Kind: EventSpawn, Plan: "notes/order", Tab: "t4", Writes: true}, commit("c2", true),
				{ID: "v2", Kind: EventAligned, Landed: 1, Plan: "notes/order", Verdict: VerdictRuled},
			},
			name: "a ruling on a misaligned verdict an align tab holds past a later boundary",
			owed: &owed{commit: "c2", rangeOf: []string{"c2"}},
		},
		{events: []Event{commit("c1", false)}, name: "a commit that is no boundary"},
		{events: []Event{{Commit: "c0", Kind: EventCommit, Tab: "t1"}, commit("c1", true)}, name: "a ledger from before boundaries, at its first", owed: &owed{commit: "c1", rangeOf: []string{"c0", "c1"}}},
		{events: []Event{commit("c1", true), reader(1), verdict("v1", VerdictMisaligned), commit("c2", false)}, name: "a misaligned verdict standing between boundaries", owed: &owed{commit: "c1", rangeOf: []string{"c2"}, verdict: "v1"}},
		{
			events: []Event{
				commit("c1", true), reader(1), verdict("v1", VerdictMisaligned), commit("c2", false),
				{ID: "v2", Kind: EventAligned, Landed: 1, Plan: "notes/order", Verdict: VerdictRuled}, commit("c3", true),
			},
			name: "a ruling on a misaligned verdict standing between boundaries",
			owed: &owed{commit: "c3", rangeOf: []string{"c2", "c3"}},
		},
		{events: []Event{held, {By: ByRun, Commit: "c1", Kind: EventCommit, Short: true, Tab: "t1"}}, name: "a short commit recorded before its ele run commit event"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := Fold(append([]Event{
				{Kind: EventSpawn, Plan: "gateway/checkout", Tab: "t1", Writes: true},
				{Kind: EventSpawn, Plan: "notes/order", Tab: "t2", Writes: true},
			}, test.events...))

			alignment, is := state.Alignment("notes/order")

			if test.owed == nil {
				require.False(t, is)
				return
			}
			require.True(t, is)
			got := owed{commit: alignment.Commit}
			for _, one := range alignment.Range {
				got.rangeOf = append(got.rangeOf, one.SHA)
			}
			if alignment.Verdict != nil {
				got.verdict = alignment.Verdict.ID
			}
			require.Equal(t, *test.owed, got)
		})
	}
}

func TestAlignmentIsOwedAfterAnotherPlansCommitUntilAVerdictClearsIt(t *testing.T) {
	commit := func(tab string, sha string) Event {
		return Event{Boundary: true, Commit: sha, Kind: EventCommit, Tab: tab}
	}
	verdict := func(tab string, id string, verdict string) Event {
		return Event{ID: id, Kind: EventAligned, Plan: "notes/order", Tab: tab, Verdict: verdict}
	}
	reader := func(landed int) Event {
		return Event{Kind: EventSpawn, Landed: landed, Plans: []string{"notes/order"}, Tab: "t3"}
	}
	fixer := Event{Findings: []string{"v1"}, Item: "align-1", Kind: EventSpawn, Plan: "notes/order", Tab: "t5", Writes: true}
	ties := Event{Kind: EventTies, Ties: map[string][]string{"gateway/checkout": {"notes/order"}, "notes/order": {"gateway/checkout"}}}
	type owed struct {
		commit  string
		from    string
		order   int
		verdict string
	}
	tests := []struct {
		events []Event
		name   string
		owed   *owed
	}{
		{events: []Event{ties, commit("t4", "b1")}, name: "a commit of a plan not tied to it"},
		{events: []Event{ties, commit("t1", "c1"), commit("t4", "b1")}, name: "a commit of a plan not tied to it after a tied one's", owed: &owed{commit: "c1", from: "gateway/checkout"}},
		{events: []Event{ties, commit("t1", "c1")}, name: "a commit of a plan tied to it", owed: &owed{commit: "c1", from: "gateway/checkout"}},
		{events: []Event{commit("t1", "c1")}, name: "a commit of another plan", owed: &owed{commit: "c1", from: "gateway/checkout"}},
		{events: []Event{commit("t2", "n1")}, name: "a commit of the plan itself"},
		{events: []Event{commit("t1", "c1"), reader(1), commit("t1", "c2"), verdict("", "v1", VerdictRuled), verdict("t3", "v2", VerdictHolds)}, name: "a holds verdict after a ruling made while its tab read"},
		{events: []Event{commit("t1", "c1"), reader(1), verdict("t3", "v1", VerdictHolds), commit("t1", "c2")}, name: "a holds verdict before a later commit", owed: &owed{commit: "c2", from: "gateway/checkout", order: 1}},
		{events: []Event{commit("t1", "c1"), verdict("", "v1", VerdictHolds)}, name: "a holds verdict naming no tab", owed: &owed{commit: "c1", from: "gateway/checkout"}},
		{events: []Event{commit("t1", "c1"), reader(1), {Kind: EventGone, Tab: "t3"}, verdict("t3", "v1", VerdictHolds)}, name: "a holds verdict of a tab already gone", owed: &owed{commit: "c1", from: "gateway/checkout"}},
		{events: []Event{commit("t1", "c1"), reader(1), commit("t1", "c2"), verdict("t3", "v1", VerdictHolds)}, name: "a holds verdict of a tab opened before a later commit", owed: &owed{commit: "c2", from: "gateway/checkout", order: 1}},
		{events: []Event{commit("t1", "c1"), commit("t1", "c2"), reader(1), verdict("t3", "v1", VerdictHolds)}, name: "a holds verdict of a tab whose spawn is recorded after a commit its prompt did not name", owed: &owed{commit: "c2", from: "gateway/checkout", order: 1}},
		{events: []Event{commit("t1", "c1"), reader(1), verdict("t3", "v1", VerdictHolds)}, name: "a holds verdict recorded after the commit"},
		{events: []Event{commit("t1", "c1"), reader(1), verdict("t3", "v1", VerdictMisaligned)}, name: "a misaligned verdict", owed: &owed{commit: "c1", from: "gateway/checkout", verdict: "v1"}},
		{events: []Event{commit("t1", "c1"), reader(1), commit("t1", "c2"), verdict("", "v1", VerdictRuled), verdict("t3", "v2", VerdictMisaligned)}, name: "a misaligned verdict after a ruling made while its tab read"},
		{events: []Event{commit("t1", "c1"), reader(1), verdict("t3", "v1", VerdictMisaligned), fixer, commit("t1", "c2")}, name: "a misaligned verdict an align tab holds, past a later commit", owed: &owed{commit: "c2", from: "gateway/checkout", order: 1, verdict: "v1"}},
		{events: []Event{commit("t1", "c1"), reader(1), verdict("t3", "v1", VerdictMisaligned), fixer, verdict("", "v2", VerdictRuled), commit("t1", "c2")}, name: "a misaligned verdict an align tab holds, ruled before a later commit", owed: &owed{commit: "c2", from: "gateway/checkout", order: 1}},
		{events: []Event{commit("t1", "c1"), reader(1), verdict("t3", "v1", VerdictMisaligned), fixer, commit("t1", "c2"), {Kind: EventGone, Tab: "t5"}}, name: "a misaligned verdict past a later commit, its align tab gone", owed: &owed{commit: "c2", from: "gateway/checkout", order: 1}},
		{events: []Event{commit("t1", "c1"), reader(1), verdict("t3", "v1", VerdictMisaligned), verdict("", "v2", VerdictRuled)}, name: "a ruling after a misaligned verdict"},
		{events: []Event{commit("t1", "c1"), commit("t1", "c2"), verdict("", "v1", VerdictRuled)}, name: "a ruling counts every commit before it"},
		{name: "no commit"},
		{events: []Event{commit("t1", "c1"), commit("t2", "n1")}, name: "the plan's own commit after another's", owed: &owed{commit: "c1", from: "gateway/checkout"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := Fold(append([]Event{
				{Kind: EventSpawn, Plan: "gateway/checkout", Tab: "t1", Writes: true},
				{Kind: EventSpawn, Plan: "notes/order", Tab: "t2", Writes: true},
				{Kind: EventSpawn, Plan: "billing/invoice", Tab: "t4", Writes: true},
			}, test.events...))

			alignment, is := state.Alignment("notes/order")

			if test.owed == nil {
				require.False(t, is)
				return
			}
			require.True(t, is)
			got := owed{commit: alignment.Commit, from: alignment.From, order: alignment.Order}
			if alignment.Verdict != nil {
				got.verdict = alignment.Verdict.ID
			}
			require.Equal(t, *test.owed, got)
		})
	}
}

func TestAlignmentRuledAnswersOnlyForWhatAPassRead(t *testing.T) {
	commit := func(sha string, boundary bool) Event {
		return Event{Boundary: boundary, By: ByRun, Commit: sha, Kind: EventCommit, Tab: "t1"}
	}
	misaligned := Event{ID: "v1", Kind: EventAligned, Plan: "notes/order", Tab: "t3", Verdict: VerdictMisaligned}
	reader := func(landed int) Event {
		return Event{Kind: EventSpawn, Landed: landed, Plans: []string{"notes/order"}, Tab: "t3"}
	}
	tests := []struct {
		events []Event
		name   string
		ruled  int
	}{
		{events: []Event{commit("c1", true), reader(1), misaligned, {Findings: []string{"v1"}, Item: "align-1", Kind: EventSpawn, Plan: "notes/order", Tab: "t4", Writes: true}, commit("c2", true)}, name: "a misaligned verdict an align tab holds past a later boundary", ruled: 1},
		{events: []Event{commit("c1", true), commit("c2", false), reader(2), misaligned}, name: "a misaligned verdict a tab read past a commit short of a boundary", ruled: 2},
		{events: []Event{commit("c1", false), commit("c2", true), commit("c3", false)}, name: "no verdict", ruled: 2},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			state := Fold(append([]Event{
				{Kind: EventSpawn, Plan: "gateway/checkout", Tab: "t1", Writes: true},
				{Kind: EventSpawn, Plan: "notes/order", Tab: "t2", Writes: true},
			}, test.events...))

			alignment, is := state.Alignment("notes/order")

			require.True(t, is)
			require.Equal(t, test.ruled, alignment.Ruled())
		})
	}
}

func TestAppendFromTwoProcessesLosesNoLine(t *testing.T) {
	if target := os.Getenv(appendHelperVariable); target != "" {
		directory, name := target, strconv.Itoa(os.Getpid())
		require.NoError(t, os.WriteFile(filepath.Join(os.Getenv(appendHelperReady), name), nil, 0o600))
		for n := range appendHelperLines {
			require.NoError(t, Append(directory, Event{From: name, Kind: EventNote, Text: fmt.Sprintf("%s line %d of a note long enough to span a short write", name, n)}))
		}
		return
	}
	directory := filepath.Join(t.TempDir(), "runs", "checkout-1")
	unlock, err := atomicfile.Lock(filepath.Join(directory, ledgerName+".lock"))
	require.NoError(t, err)
	ready := t.TempDir()
	var helpers []*exec.Cmd
	for range 2 {
		helper := exec.Command(os.Args[0], "-test.run=^TestAppendFromTwoProcessesLosesNoLine$")
		helper.Env = append(os.Environ(), appendHelperVariable+"="+directory, appendHelperReady+"="+ready)
		require.NoError(t, helper.Start())
		helpers = append(helpers, helper)
	}
	// Each helper marks itself ready on its way into its first append, so the wait below is time for that call to
	// reach the lock, never time for a process to start.
	require.Eventually(t, func() bool {
		marks, readErr := os.ReadDir(ready)
		return readErr == nil && len(marks) == len(helpers)
	}, 30*time.Second, 10*time.Millisecond)
	time.Sleep(200 * time.Millisecond)
	held, err := Read(directory)
	require.NoError(t, err)
	require.Empty(t, held, "an append went in while another writer held the ledger's lock")
	unlock()
	for _, helper := range helpers {
		require.NoError(t, helper.Wait())
	}

	events, err := Read(directory)
	require.NoError(t, err)
	require.Len(t, events, 2*appendHelperLines)
	seen := map[string]bool{}
	for _, event := range events {
		require.Equal(t, EventNote, event.Kind)
		require.False(t, event.At.IsZero())
		seen[event.Text] = true
	}
	require.Len(t, seen, 2*appendHelperLines, "each helper's every line, whole and once")
}

func TestAppendWritesEveryTimeInUTC(t *testing.T) {
	clock := Clock
	t.Cleanup(func() { Clock = clock })
	local := time.Date(2026, 12, 12, 8, 12, 27, 0, time.FixedZone("+04", 4*60*60))
	Clock = func() time.Time { return local }
	directory := t.TempDir()
	require.NoError(t, Append(directory, Event{Kind: EventStart, Spec: "s.md"}))
	require.NoError(t, Append(directory, Event{At: local, Kind: EventStale, Reason: staleIdle, Tab: "t1"}))

	raw, err := os.ReadFile(filepath.Join(directory, ledgerName))
	require.NoError(t, err)
	require.Equal(t, 2, strings.Count(string(raw), `"at":"2026-12-12T04:12:27Z"`), string(raw))
}

func TestAppendWritesTheLedgerAt0600(t *testing.T) {
	// Under any umask, so a mode wider than 0600 asked of the system shows.
	previous := syscall.Umask(0)
	t.Cleanup(func() { syscall.Umask(previous) })
	directory := filepath.Join(t.TempDir(), "runs", "checkout-1")
	require.NoError(t, Append(directory, Event{Kind: EventStart, Spec: "s.md"}))

	for path, mode := range map[string]os.FileMode{
		directory:                                    0o700,
		filepath.Dir(directory):                      0o700,
		filepath.Join(directory, ledgerName):         0o600,
		filepath.Join(directory, ledgerName+".lock"): 0o600,
	} {
		info, err := os.Stat(path)
		require.NoError(t, err)
		require.Equal(t, mode, info.Mode().Perm(), path)
	}
}

func TestCommitPathsCommitsOnlyTheNamedPathsUnderTheGitBlock(t *testing.T) {
	ctx := context.Background()
	checkout := t.TempDir()
	write := func(file string, content string) {
		t.Helper()
		require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(checkout, file)), 0o700))
		require.NoError(t, os.WriteFile(filepath.Join(checkout, file), []byte(content), 0o600))
	}
	runGit(t, checkout, "init", "--quiet")
	for _, file := range []string{"a.md", "c.md", "docs/a.md"} {
		write(file, "first\n")
	}
	runGit(t, checkout, "add", ".")
	runGit(t, checkout, "commit", "--quiet", "-m", "docs: the base")
	for _, file := range []string{"a.md", "c.md", "docs/a.md", "docs/[a].md", "untracked.md"} {
		write(file, "second\n")
	}
	runGit(t, checkout, "add", "c.md")
	// The commit runs as a tab's does: under the block, and with no git config but what the environment carries.
	for name, value := range map[string]string{
		"GIT_AUTHOR_EMAIL": "t@example.com", "GIT_AUTHOR_NAME": "t", "GIT_COMMITTER_EMAIL": "t@example.com", "GIT_COMMITTER_NAME": "t",
		"GIT_CONFIG_COUNT": "0", "GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_SYSTEM": os.DevNull,
	} {
		t.Setenv(name, value)
	}
	for _, entry := range GitBlock() {
		name, value, _ := strings.Cut(entry, "=")
		t.Setenv(name, value)
	}

	sha, err := CommitPaths(ctx, checkout, "feat: add the endpoint", []string{"a.md", "docs/[a].md"})

	require.NoError(t, err)
	head, err := git(ctx, checkout, "rev-parse", "HEAD")
	require.NoError(t, err)
	require.Equal(t, strings.TrimSpace(head), sha)
	committed, err := git(ctx, checkout, "show", "--name-only", "--format=%s", "HEAD")
	require.NoError(t, err)
	require.Equal(t, "feat: add the endpoint\n\na.md\ndocs/[a].md\n", committed, "the untracked path is added, and [a] is no pattern for docs/a.md")
	status, err := git(ctx, checkout, "status", "--porcelain")
	require.NoError(t, err)
	require.Equal(t, "M  c.md\n M docs/a.md\n?? untracked.md\n", status, "what was staged stays staged and uncommitted, and nothing else is added")

	_, err = CommitPaths(ctx, checkout, "feat: nothing", []string{"a.md"})
	require.Error(t, err, "a path with no change is no commit")
}

func TestCommitPathsUnstagesWhatItAddedWhenTheCommitFails(t *testing.T) {
	ctx := context.Background()
	refuses, err := exec.LookPath("false")
	require.NoError(t, err)
	tests := []struct {
		hook func(t *testing.T, path string)
		kept string
		name string
	}{
		{
			// A link to false refuses every commit, and is no new executable for the system to check.
			hook: func(t *testing.T, path string) { require.NoError(t, os.Symlink(refuses, path)) },
			kept: "second\n",
			name: "a hook that fails",
		},
		{
			hook: func(t *testing.T, path string) {
				require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\necho formatted > new.md\nexit 1\n"), 0o700))
			},
			kept: "formatted\n",
			name: "a hook that rewrites the new file, then fails",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			checkout := t.TempDir()
			runGit(t, checkout, "init", "--quiet")
			require.NoError(t, os.WriteFile(filepath.Join(checkout, "a.md"), []byte("first\n"), 0o600))
			runGit(t, checkout, "add", "a.md")
			runGit(t, checkout, "commit", "--quiet", "-m", "docs: the base")
			for _, file := range []string{"a.md", "new.md"} {
				require.NoError(t, os.WriteFile(filepath.Join(checkout, file), []byte("second\n"), 0o600))
			}
			for name, value := range map[string]string{
				"GIT_AUTHOR_EMAIL": "t@example.com", "GIT_AUTHOR_NAME": "t", "GIT_COMMITTER_EMAIL": "t@example.com", "GIT_COMMITTER_NAME": "t",
				"GIT_CONFIG_COUNT": "0", "GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_SYSTEM": os.DevNull,
			} {
				t.Setenv(name, value)
			}
			require.NoError(t, os.MkdirAll(filepath.Join(checkout, ".git", "hooks"), 0o700))
			test.hook(t, filepath.Join(checkout, ".git", "hooks", "pre-commit"))
			head, err := git(ctx, checkout, "rev-parse", "HEAD")
			require.NoError(t, err)

			_, err = CommitPaths(ctx, checkout, "feat: add the endpoint", []string{"a.md", "new.md"})

			require.Error(t, err)
			after, headErr := git(ctx, checkout, "rev-parse", "HEAD")
			require.NoError(t, headErr)
			require.Equal(t, head, after)
			status, err := git(ctx, checkout, "status", "--porcelain")
			require.NoError(t, err)
			require.Equal(t, " M a.md\n?? new.md\n", status, "the path the call added is untracked again, not left staged for the user's next commit")
			content, err := os.ReadFile(filepath.Join(checkout, "new.md"))
			require.NoError(t, err)
			require.Equal(t, test.kept, string(content), "the working tree is left as the hook left it")
		})
	}
}

func TestFoldIgnoresAnUnknownEvent(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	known := []Event{
		{At: at, Kind: EventStart, Ref: "gateway:s.md", Spec: "s.md"},
		{At: at, Kind: EventSpawn, Tab: "t1"},
		{At: at, Kind: EventBind, Session: "s1", Tab: "t1"},
	}
	withUnknown := []Event{known[0], known[1], {At: at.Add(time.Minute), Kind: "teleport", Session: "s9", Tab: "t1", Text: "elsewhere"}, known[2]}

	state := Fold(withUnknown)

	require.Equal(t, Fold(known), state)
	require.True(t, state.Live())
	require.Equal(t, TabWorking, state.Tabs[0].State)
}

func TestFoldKeepsEachActionHoldAndFindingUntilItIsSettled(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	state := Fold([]Event{
		{At: at, Action: "deploy", ID: "a1", Kind: EventAction, Text: "Deploy the gateway."},
		{At: at, Action: "message", ID: "a1", Kind: EventAction, Text: "The same id again."},
		{At: at, Action: "message", Kind: EventAction, Text: "No id."},
		{At: at, ID: "a9", Kind: EventActionDone},
		{At: at, Action: "approval", ID: "a2", Kind: EventAction, Text: "Ask Sam."},
		{At: at, ID: "a1", Kind: EventActionDone},
		{At: at, Commit: "c1", Kind: EventHold, Reason: "the release note"},
		{At: at, Kind: EventHold, Reason: "no commit"},
		{At: at, Commit: "c2", Kind: EventRelease},
		{At: at, Commit: "c3", Kind: EventHold},
		{At: at, Commit: "c3", Kind: EventRelease},
		{At: at, Checkout: "/w/gateway", Kind: EventSpawn, Tab: "t1", Writes: true},
		{At: at, Checkout: "/w/notes", Kind: EventSpawn, Tab: "t2", Writes: true},
		{At: at, Checkout: "/w/gateway", Kind: EventSpawn, Plans: []string{"gateway/checkout"}, Tab: "t3"},
		{At: at, Checkout: "/w/gateway", ID: "v1", Kind: EventAligned, Plan: "gateway/checkout", Tab: "t3", Text: "The total is gone.", Verdict: VerdictMisaligned},
		{At: at, Checkout: "/w/gateway", ID: "v2", Kind: EventAligned, Plan: "gateway/checkout", Tab: "t3", Verdict: VerdictHolds},
		{At: at, ID: "v1", Kind: EventDelivered, Tab: "t2"},
		{At: at, ID: "v2", Kind: EventDelivered, Tab: "t1"},
	})

	require.Equal(t, []Action{{At: at, Done: true, ID: "a1", Kind: "deploy", Text: "Deploy the gateway."}, {At: at, ID: "a2", Kind: "approval", Text: "Ask Sam."}}, state.Actions,
		"an action with a taken id or none, and the closing of none, change nothing")
	require.Equal(t, map[string]string{"c1": "the release note"}, state.Holds, "a hold of no commit and a release of nothing held change nothing")
	require.Equal(t, []bool{false, false}, []bool{state.Verdicts[0].Delivered, state.Verdicts[1].Delivered}, "a finding goes to a tab in the plan's checkout, and a holds verdict to none")

	state = Fold([]Event{
		{At: at, Checkout: "/w/gateway", Kind: EventSpawn, Tab: "t1", Writes: true},
		{At: at, Checkout: "/w/gateway", Kind: EventSpawn, Plans: []string{"gateway/checkout"}, Tab: "t3"},
		{At: at, Checkout: "/w/gateway", ID: "v1", Kind: EventAligned, Plan: "gateway/checkout", Tab: "t3", Verdict: VerdictMisaligned},
		{At: at, ID: "v1", Kind: EventDelivered, Tab: "t1"},
	})
	require.True(t, state.Verdicts[0].Delivered)
	require.Equal(t, TabWorking, state.Tab("t1").State)
}

func TestFoldKeepsTheLastRulingOnWhatAnEndedWritingTabLeft(t *testing.T) {
	at := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	events := []Event{
		{At: at, Checkout: "/w/gateway", Kind: EventSpawn, Tab: "t1", Writes: true},
		{At: at, Checkout: "/w/gateway", Kind: EventSpawn, Plans: []string{"gateway/checkout"}, Tab: "t3"},
		{At: at, Kind: EventLeft, Paths: []string{"live.go"}, Tab: "t1"},
		{At: at, Kind: EventGone, Reason: "exit", Tab: "t1"},
		{At: at, Kind: EventClosed, Tab: "t3"},
		{At: at, Kind: EventLeft, Paths: []string{"read.go"}, Tab: "t3"},
		{At: at, Kind: EventLeft, Paths: []string{"nobody.go"}, Tab: "t9"},
	}
	state := Fold(events)
	require.False(t, state.Tab("t1").LeftRuled, "a ruling on a live tab changes nothing")
	require.False(t, state.Tab("t3").LeftRuled, "a read-only tab writes nothing to leave")

	events = append(events, Event{At: at, Kind: EventLeft, Paths: []string{"endpoint.go"}, Tab: "t1"})
	state = Fold(events)
	require.True(t, state.Tab("t1").LeftRuled)
	require.Equal(t, []string{"endpoint.go"}, state.Tab("t1").Left)

	state = Fold(append(events, Event{At: at, Kind: EventLeft, Tab: "t1"}))
	require.True(t, state.Tab("t1").LeftRuled, "a later ruling naming no path says the tab left nothing")
	require.Empty(t, state.Tab("t1").Left)
}

func TestFoldMovesATabByItsEvents(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	later := at.Add(time.Minute)
	spawned := Tab{Base: "b0", Block: "block-1", Checkout: "/w/gateway", Deny: []string{"task deploy*"}, ID: "t1", Item: "add-endpoint", LastEvent: at, Path: "plans/checkout-flow.md", Peer: "ele-checkout-1-t1", Plan: "gateway/checkout-flow", Plans: []string{"notes/order-page"}, Spawned: at, State: TabSpawned, Window: "window-1", Writes: true}
	with := func(change func(tab *Tab)) Tab {
		tab := spawned
		tab.LastEvent = later
		change(&tab)
		return tab
	}
	tests := []struct {
		events []Event
		name   string
		tab    Tab
	}{
		{events: []Event{{At: at, Kind: EventStop, Tab: "t1"}, {At: later, Kind: EventStop, Tab: "t1"}, {At: later.Add(time.Second), Kind: EventBackground, Stopped: at, Tab: "t1"}}, name: "a background launch read for an earlier stop changes nothing", tab: with(func(tab *Tab) { tab.State, tab.Stopped = TabStopped, later })},
		{events: []Event{{At: at, Kind: EventStop, Tab: "t1"}, {At: later, Kind: EventBackground, Stopped: at, Tab: "t1"}}, name: "a background launch still out at the stop sets it working", tab: with(func(tab *Tab) { tab.Background, tab.State, tab.Stopped = true, TabWorking, at })},
		{
			events: []Event{{At: at, Kind: EventStop, Tab: "t1"}, {At: later, Kind: EventBackground, Stopped: at, Tab: "t1"}, {At: later, Commit: "abc1234", Kind: EventCommit, Tab: "t1"}},
			name:   "a background launch still out keeps the tab beside it past a commit found on its checkout",
			tab: with(func(tab *Tab) {
				tab.Background, tab.Commits, tab.State, tab.Stopped = true, []Commit{{At: later, SHA: "abc1234"}}, TabWorking, at
			}),
		},
		{events: []Event{{At: at, Kind: EventStop, Tab: "t1"}, {At: at, Kind: EventBackground, Stopped: at, Tab: "t1"}, {At: later, Kind: EventPrompt, Tab: "t1"}}, name: "a background launch's tab back at work is no longer beside it", tab: with(func(tab *Tab) { tab.State, tab.Stopped = TabWorking, at })},
		{
			events: []Event{{At: at, ID: "q1", Kind: EventQuestion, Tab: "t1", Text: "Tea?"}, {At: at, Kind: EventStop, Tab: "t1"}, {At: at, Kind: EventBackground, Stopped: at, Tab: "t1"}, {At: later, ID: "q1", Kind: EventQuestion, Tab: "t1", Text: "Tea?"}},
			name:   "a background launch's tab keeps it past an event the fold ignores",
			tab: with(func(tab *Tab) {
				tab.Background, tab.LastChange, tab.LastEvent, tab.State, tab.Stopped = true, at, at, TabWorking, at
			}),
		},
		{events: []Event{{At: later, Kind: EventBind, Session: "s1", Tab: "t1"}}, name: "a bind gives the session and working", tab: with(func(tab *Tab) { tab.Session, tab.State = "s1", TabWorking })},
		{events: []Event{{At: later, Kind: EventBind, Session: "s1", Tab: "t1", Transcript: "/p/s1.jsonl"}}, name: "a bind names its transcript", tab: with(func(tab *Tab) { tab.Session, tab.State, tab.Transcript = "s1", TabWorking, "/p/s1.jsonl" })},
		{events: []Event{{At: at, Kind: EventBind, Session: "s1", Tab: "t1"}, {At: later, Kind: EventCleared, Tab: "t1"}}, name: "a clear ends the session and leaves the tab live", tab: with(func(tab *Tab) { tab.State = TabCleared })},
		{events: []Event{{At: later, Kind: EventClosed, Tab: "t1"}, {At: later.Add(time.Minute), Kind: EventPrompt, Tab: "t1"}}, name: "a closed tab takes no later event", tab: with(func(tab *Tab) { tab.State = TabClosed })},
		{
			events: []Event{{At: at, Kind: EventCommitRefused, Tab: "t1", Text: "run commit: is off"}, {At: later, By: "run", Commit: "c1", Kind: EventCommit, Subject: "feat: add it", Tab: "t1"}},
			name:   "a commit ele run commit made clears the refusal before it",
			tab: with(func(tab *Tab) {
				tab.LastChange, tab.Commits, tab.LastEvent = at, []Commit{{At: later, By: "run", SHA: "c1", Subject: "feat: add it"}}, at
			}),
		},
		{
			events: []Event{
				{At: at, Kind: EventCommitRefused, Tab: "t1", Text: "run commit: is off"},
				{At: later, Commit: "c1", Kind: EventCommit, Subject: "feat: add it", Tab: "t1"},
				{At: later.Add(time.Minute), By: "run", Commit: "c1", Kind: EventCommit, Subject: "feat: add it", Tab: "t1"},
			},
			name: "a commit ele run commit made, recorded first with nobody, clears the refusal before it",
			tab: with(func(tab *Tab) {
				tab.LastChange, tab.Commits, tab.LastEvent = at, []Commit{{At: later, By: "run", SHA: "c1", Subject: "feat: add it"}}, at
			}),
		},
		{
			events: []Event{{At: later, By: "run", Commit: "c1", Kind: EventCommit, Subject: "feat: add it", Tab: "t1"}, {At: later, Commit: "c1", Kind: EventCommit, Subject: "feat: add it", Tab: "t1"}},
			name:   "a commit is kept once and is not the session's doing",
			tab: with(func(tab *Tab) {
				tab.Commits, tab.LastEvent = []Commit{{At: later, By: "run", SHA: "c1", Subject: "feat: add it"}}, at
			}),
		},
		{
			events: []Event{{At: later, Commit: "c1", Kind: EventCommit, Subject: "feat: add it", Tab: "t1"}, {At: later.Add(time.Minute), By: "run", Commit: "c1", Kind: EventCommit, Subject: "feat: another subject", Tab: "t1"}},
			name:   "a commit recorded first with nobody takes who made it from a later event, and nothing else",
			tab: with(func(tab *Tab) {
				tab.Commits, tab.LastEvent = []Commit{{At: later, By: "run", SHA: "c1", Subject: "feat: add it"}}, at
			}),
		},
		{
			events: []Event{{At: at, Kind: EventStop, Tab: "t1"}, {At: later, Kind: EventStop, Tab: "t1"}, {At: at.Add(time.Second), Kind: EventContinued, Stopped: at, Tab: "t1"}},
			name:   "a continuation read for an earlier stop changes nothing",
			tab:    with(func(tab *Tab) { tab.State, tab.Stopped = TabStopped, later }),
		},
		{events: []Event{{At: at, Kind: EventStop, Tab: "t1"}, {At: later, Kind: EventContinued, Stopped: at, Tab: "t1"}}, name: "a continuation read from the transcript sets it working", tab: with(func(tab *Tab) { tab.State, tab.Stopped = TabWorking, at })},
		{
			events: []Event{{At: at, Kind: EventStop, Tab: "t1"}, {At: later, Kind: EventPrompt, Tab: "t1"}, {At: later.Add(time.Minute), Kind: EventContinued, Stopped: at, Tab: "t1"}},
			name:   "a continuation told after the tab went on changes nothing",
			tab:    with(func(tab *Tab) { tab.State, tab.Stopped = TabWorking, at }),
		},
		{
			events: []Event{{At: at, ID: "q1", Kind: EventQuestion, Tab: "t1", Text: "Tea?"}, {At: at, Answer: "Tea", ID: "q1", Kind: EventAnswer}, {At: at, Kind: EventStop, Tab: "t1"}, {At: later, ID: "q1", Kind: EventDelivered, Tab: "t1"}},
			name:   "a delivery sets it working",
			tab:    with(func(tab *Tab) { tab.LastChange, tab.State, tab.Stopped = later, TabWorking, at }),
		},
		{
			events: []Event{
				{At: at, Checkout: "/w/gateway", ID: "v1", Kind: EventAligned, Plan: "notes/order-page", Tab: "t1", Text: "The page reads a dropped field.", Verdict: VerdictMisaligned},
				{At: later, ID: "v1", Kind: EventDelivered, Tab: "t1"},
			},
			name: "a finding delivered changes what it holds and sets it working",
			tab: with(func(tab *Tab) {
				tab.LastChange, tab.State, tab.Verdicts = later, TabWorking, []string{"notes/order-page"}
			}),
		},
		{events: []Event{{At: later, Kind: EventGone, Reason: "other", Tab: "t1"}, {At: later.Add(time.Minute), Kind: EventBind, Session: "s2", Tab: "t1"}}, name: "a gone tab takes no later event", tab: with(func(tab *Tab) { tab.State = TabGone })},
		{events: []Event{{At: later, Kind: EventPermissionRequest, Tab: "t1", Text: "Bash: git push"}}, name: "a permission dialog's call leaves a working tab working", tab: with(func(tab *Tab) { tab.Asks = "Bash: git push" })},
		{events: []Event{{At: at, Kind: EventPermission, Tab: "t1", Text: "Bash: git push"}, {At: later, Kind: EventPermissionRequest, Tab: "t1", Text: "Bash: go test ./..."}}, name: "a permission dialog opening while the tab waits on another sets it working", tab: with(func(tab *Tab) { tab.Asks, tab.State = "Bash: go test ./...", TabWorking })},
		{events: []Event{{At: later, Kind: EventPermission, Tab: "t1", Text: "Bash: git push"}}, name: "a permission prompt names what it asks", tab: with(func(tab *Tab) { tab.Asks, tab.State = "Bash: git push", TabPermission })},
		{
			events: []Event{{At: at, Kind: EventReport, Tab: "t1", Text: "Done."}, {At: later, By: ByRun, Commit: "c1", Kind: EventCommit, Subject: "feat: add it", Tab: "t1"}, {At: later.Add(time.Minute), Kind: EventPrompt, Tab: "t1"}},
			name:   "a prompt after a full commit marks no go-on",
			tab: with(func(tab *Tab) {
				tab.Commits, tab.LastChange, tab.LastEvent, tab.Report, tab.Reported, tab.State = []Commit{{At: later, By: ByRun, SHA: "c1", Subject: "feat: add it"}}, at, later.Add(time.Minute), &Report{At: at, Text: "Done."}, at, TabWorking
			}),
		},
		{
			events: []Event{{At: at, Kind: EventReport, Short: true, Tab: "t1", Text: "Half."}, {At: later, By: ByRun, Commit: "c1", Kind: EventCommit, Short: true, Subject: "feat: add half", Tab: "t1"}, {At: later.Add(time.Minute), Kind: EventPrompt, Tab: "t1"}},
			name:   "a prompt after a short commit marks the tab gone on",
			tab: with(func(tab *Tab) {
				tab.Commits, tab.LastChange, tab.LastEvent = []Commit{{At: later, By: ByRun, SHA: "c1", Short: true, Subject: "feat: add half"}}, at, later.Add(time.Minute)
				tab.Report, tab.Reported, tab.State, tab.WentOn = &Report{At: at, Short: true, Text: "Half."}, at, TabWorking, later.Add(time.Minute)
			}),
		},
		{events: []Event{{At: at, Kind: EventPermissionRequest, Tab: "t1", Text: "Bash: git push"}, {At: later, Kind: EventPrompt, Tab: "t1"}}, name: "a prompt clears the call a dialog asked about", tab: with(func(tab *Tab) { tab.State = TabWorking })},
		{events: []Event{{At: at, Kind: EventStop, Tab: "t1"}, {At: later, Kind: EventPrompt, Tab: "t1"}}, name: "a prompt sets it working", tab: with(func(tab *Tab) { tab.State, tab.Stopped = TabWorking, at })},
		{events: []Event{{At: later, ID: "q1", Kind: EventQuestion, Tab: "t1", Text: "Tea?"}}, name: "a question changes what it holds", tab: with(func(tab *Tab) { tab.LastChange = later })},
		{events: []Event{{At: at, Kind: EventStop, Tab: "t1"}, {At: later, Kind: EventRefused, Tab: "t1"}}, name: "a refusal is kept and sets it working", tab: with(func(tab *Tab) { tab.Refused, tab.State, tab.Stopped = true, TabWorking, at })},
		{
			events: []Event{{At: at, Kind: EventStop, Tab: "t1"}, {At: later, Kind: EventCommitRefused, Tab: "t1", Text: "run commit: is off"}},
			name:   "a refused commit is kept and leaves the tab's state alone",
			tab: with(func(tab *Tab) {
				tab.LastChange, tab.CommitRefused, tab.State, tab.Stopped = later, "run commit: is off", TabStopped, at
			}),
		},
		{
			events: []Event{{At: later, Decisions: []string{"Kept the old route."}, Keeps: []string{"Order ids are cached 5m."}, Kind: EventReport, Tab: "t1", Text: "Added the endpoint."}},
			name:   "a report",
			tab: with(func(tab *Tab) {
				tab.Report = &Report{At: later, Decisions: []string{"Kept the old route."}, Keeps: []string{"Order ids are cached 5m."}, Text: "Added the endpoint."}
				tab.LastChange, tab.Reported = later, later
			}),
		},
		{
			events: []Event{
				{At: at, Kind: EventReport, Short: true, Tab: "t1", Text: "Half."},
				{At: later, By: ByRun, Commit: "c1", Kind: EventCommit, Short: true, Subject: "feat: add half", Tab: "t1"},
				{At: later.Add(time.Minute), Kind: EventPrompt, Tab: "t1"},
				{At: later.Add(2 * time.Minute), Kind: EventPrompt, Tab: "t1"},
			},
			name: "a second prompt after a short commit keeps the first one's time",
			tab: with(func(tab *Tab) {
				tab.Commits, tab.LastChange, tab.LastEvent = []Commit{{At: later, By: ByRun, SHA: "c1", Short: true, Subject: "feat: add half"}}, at, later.Add(2*time.Minute)
				tab.Report, tab.Reported, tab.State, tab.WentOn = &Report{At: at, Short: true, Text: "Half."}, at, TabWorking, later.Add(time.Minute)
			}),
		},
		{
			events: []Event{{At: at, Kind: EventReport, Tab: "t1", Text: "First."}, {At: later, Kind: EventReport, Tab: "t1", Text: "Second."}},
			name:   "a second report keeps the first one's time",
			tab: with(func(tab *Tab) {
				tab.LastChange, tab.LastEvent, tab.Report, tab.Reported = later, later, &Report{At: later, Text: "Second."}, at
			}),
		},
		{
			events: []Event{
				{At: at, Kind: EventReport, Short: true, Tab: "t1", Text: "Half."},
				{At: later, By: ByRun, Commit: "c1", Kind: EventCommit, Short: true, Subject: "feat: add half", Tab: "t1"},
				{At: later.Add(time.Minute), Kind: EventPrompt, Tab: "t1"},
				{At: later.Add(2 * time.Minute), By: ByRun, Commit: "c2", Kind: EventCommit, Short: true, Subject: "feat: add more", Tab: "t1"},
			},
			name: "a short commit after a go-on clears it",
			tab: with(func(tab *Tab) {
				tab.Commits = []Commit{{At: later, By: ByRun, SHA: "c1", Short: true, Subject: "feat: add half"}, {At: later.Add(2 * time.Minute), By: ByRun, SHA: "c2", Short: true, Subject: "feat: add more"}}
				tab.LastChange, tab.LastEvent, tab.Report, tab.Reported, tab.State = at, later.Add(time.Minute), &Report{At: at, Short: true, Text: "Half."}, at, TabWorking
			}),
		},
		{
			events: []Event{
				{At: at, Kind: EventReport, Short: true, Tab: "t1", Text: "Half."},
				{At: later, By: ByRun, Commit: "c1", Kind: EventCommit, Short: true, Subject: "feat: add half", Tab: "t1"},
				{At: later.Add(time.Minute), Kind: EventPrompt, Tab: "t1"},
				{At: later.Add(2 * time.Minute), Commit: "c2", Kind: EventCommit, Subject: "feat: add more", Tab: "t1"},
				{At: later.Add(3 * time.Minute), By: ByRun, Commit: "c2", Kind: EventCommit, Short: true, Subject: "feat: add more", Tab: "t1"},
			},
			name: "a short commit after a go-on, recorded first with nobody, clears it once ele run commit names it",
			tab: with(func(tab *Tab) {
				tab.Commits = []Commit{{At: later, By: ByRun, SHA: "c1", Short: true, Subject: "feat: add half"}, {At: later.Add(2 * time.Minute), By: ByRun, SHA: "c2", Short: true, Subject: "feat: add more"}}
				tab.LastChange, tab.LastEvent, tab.Report, tab.Reported, tab.State = at, later.Add(time.Minute), &Report{At: at, Short: true, Text: "Half."}, at, TabWorking
			}),
		},
		{events: []Event{{At: at, Kind: EventPermissionRequest, Tab: "t1", Text: "Bash: git push"}, {At: later, Kind: EventStop, Tab: "t1"}}, name: "a stop clears the call a dialog asked about", tab: with(func(tab *Tab) { tab.State, tab.Stopped = TabStopped, later })},
		{events: []Event{{At: later, Kind: EventStop, Tab: "t1", Transcript: "/p/s1.jsonl"}}, name: "a stop names its time and transcript", tab: with(func(tab *Tab) { tab.State, tab.Stopped, tab.Transcript = TabStopped, later, "/p/s1.jsonl" })},
		{events: []Event{{At: later, Kind: EventSpawn, Item: "other", Tab: "t1"}}, name: "a tab id spawned twice keeps the first", tab: spawned},
		{
			events: []Event{{At: at, Kind: EventAligned, Plan: "notes/order-page", Tab: "t1", Verdict: "holds"}, {At: later, Kind: EventAligned, Plan: "notes/order-page", Tab: "t1", Verdict: "holds"}},
			name:   "a verdict names its plan once",
			tab:    with(func(tab *Tab) { tab.LastChange, tab.Verdicts = later, []string{"notes/order-page"} }),
		},
		{events: []Event{{At: later, Kind: EventIdle, Tab: "t7"}}, name: "an event for a tab never spawned", tab: spawned},
		{events: []Event{{At: at, Kind: EventStop, Tab: "t1"}, {At: later, Kind: EventIdle, Stopped: at, Tab: "t1"}}, name: "an idle after its stop", tab: with(func(tab *Tab) { tab.State, tab.Stopped = TabIdle, at })},
		{
			events: []Event{{At: at, Kind: EventStop, Tab: "t1"}, {At: later, Kind: EventStop, Tab: "t1"}, {At: later.Add(time.Minute), Kind: EventIdle, Stopped: at, Tab: "t1"}},
			name:   "an idle read for an earlier stop changes nothing",
			tab:    with(func(tab *Tab) { tab.State, tab.Stopped = TabStopped, later }),
		},
		{
			events: []Event{{At: at, Kind: EventStop, Tab: "t1"}, {At: later, Kind: EventPrompt, Tab: "t1"}, {At: later.Add(time.Minute), Kind: EventIdle, Stopped: at, Tab: "t1"}},
			name:   "an idle told after the tab went on changes nothing",
			tab:    with(func(tab *Tab) { tab.State, tab.Stopped = TabWorking, at }),
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			spawn := Event{At: at, Base: "b0", Block: "block-1", Checkout: "/w/gateway", Deny: []string{"task deploy*"}, Item: "add-endpoint", Kind: EventSpawn, Path: "plans/checkout-flow.md", Peer: "ele-checkout-1-t1", Plan: "gateway/checkout-flow", Plans: []string{"notes/order-page"}, Tab: "t1", Window: "window-1", Writes: true}

			state := Fold(append([]Event{spawn}, test.events...))

			require.Equal(t, []Tab{test.tab}, state.Tabs)
			require.Equal(t, test.tab.State != TabClosed && test.tab.State != TabGone, state.Tabs[0].Live())
		})
	}
}

func TestFoldReadsACoordinatorsEndByItsSession(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	events := []Event{
		{At: at, Kind: EventStart, Spec: "s.md"},
		{At: at, Kind: EventCoordinator, Session: "s1"},
		{At: at, Kind: EventCoordinator, Session: "s2"},
		{At: at, Kind: EventCoordinator},
	}

	state := Fold(append(events,
		Event{At: at, Kind: EventCoordinatorEnd, Reason: "other", Session: "s1"},
		Event{At: at, Kind: EventCoordinatorEnd, Reason: "clear", Session: "s1"},
		Event{At: at, Kind: EventCoordinatorEnd, Reason: "logout", Session: "s9"},
	))
	require.Equal(t, []Coordinator{{Ended: "clear", Session: "s1"}, {Session: "s2"}, {}}, state.Coordinators,
		"the session's last end stands, and an end naming a session the run does not list changes nothing")
	require.True(t, state.Live(), "a coordinator's end ends no run")
	require.True(t, state.Coordinates("s1"), "an ended session stays listed: the user's yes may sit in its transcript")
	require.True(t, state.Coordinates("s2"))
	require.False(t, state.Coordinates("s9"))
	require.False(t, state.Coordinates(""), "a coordinator event naming no session lists no caller that has none")
}

func TestFoldReadsEachQuestionWithItsAnswerAndDelivery(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	later := at.Add(time.Minute)
	options := []Option{{Label: "Tea (Recommended)"}, {Description: "With milk.", Label: "Coffee"}}
	asked := []Event{
		{At: at, Kind: EventSpawn, Tab: "t1"},
		{At: at, Kind: EventSpawn, Tab: "t2"},
		{At: at, Kind: EventSpawn, Tab: "t3"},
		{At: at, Kind: EventGone, Tab: "t3"},
		{At: at, Header: "Drink", ID: "q1", Kind: EventQuestion, Options: options, Recommended: "Tea (Recommended)", Tab: "t1", Text: "Tea?"},
		{At: at, ID: "q1", Kind: EventQuestion, Tab: "t2", Text: "The same id again?"},
		{At: at, Kind: EventQuestion, Tab: "t2", Text: "No id?"},
		{At: at, ID: "q2", Kind: EventQuestion, Tab: "t3", Text: "From a gone tab?"},
		{At: at, Answer: "Coffee", ID: "q9", Kind: EventAnswer},
		{At: at, ID: "q1", Kind: EventDelivered, Tab: "t1"},
	}
	question := Question{At: at, Header: "Drink", ID: "q1", Options: options, Recommended: "Tea (Recommended)", Tab: "t1", Text: "Tea?"}

	state := Fold(asked)
	require.Equal(t, []Question{question}, state.Questions, "a question with a taken id or none, one from a gone tab, an answer to no question and a delivery before any answer change nothing")
	require.True(t, state.Questions[0].Open())

	answered := append(asked[:len(asked)-1:len(asked)-1],
		Event{At: later, Answer: "Tea (Recommended)", By: "user", Cite: "D2", ID: "q1", Kind: EventAnswer},
		Event{At: later.Add(time.Minute), Answer: "Coffee", By: "user", ID: "q1", Kind: EventAnswer},
		Event{At: later, ID: "q1", Kind: EventDelivered, Tab: "t2"},
	)
	question.Answer, question.Answered, question.By, question.Cite = "Tea (Recommended)", later, "user", "D2"
	state = Fold(answered)
	require.Equal(t, []Question{question}, state.Questions, "a second answer and another tab's delivery change nothing")
	require.False(t, state.Questions[0].Open())
	require.True(t, state.Awaiting("t1"))
	require.False(t, state.Awaiting("t2"))

	state = Fold(append(answered, Event{At: later, ID: "q1", Kind: EventDelivered, Tab: "t1"}))
	require.True(t, state.Questions[0].Delivered)
	require.False(t, state.Awaiting("t1"))
}

func TestFoldReadsTheModeAndEachAutoPilotAnswerUntilTheUserSettlesIt(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	events := []Event{
		{At: at, Kind: EventSpawn, Tab: "t1"},
		{At: at, ID: "q1", Kind: EventQuestion, Tab: "t1", Text: "Tea?"},
		{At: at, ID: "q2", Kind: EventQuestion, Tab: "t1", Text: "Milk?"},
		{At: at, ID: "q3", Kind: EventQuestion, Tab: "t1", Text: "Sugar?"},
		{At: at, ID: "q4", Kind: EventQuestion, Tab: "t1", Text: "Cup?"},
		{At: at, Answer: "Tea", By: ByAutoPilot, ID: "q1", Kind: EventAnswer},
		{At: at, Answer: "No", By: ByAutoPilot, Cite: "D2", ID: "q2", Kind: EventAnswer},
		{At: at, Answer: "One", By: "user", ID: "q3", Kind: EventAnswer},
	}
	ids := func(state State) []string {
		var awaiting []string
		for _, question := range state.Provisional() {
			awaiting = append(awaiting, question.ID)
		}
		return awaiting
	}

	state := Fold(events)
	require.Equal(t, ModeManual, state.Mode)
	require.Empty(t, state.ModeHash)
	require.Equal(t, []string{"q1", "q2"}, ids(state), "the user's own answer and an open question await nobody")

	state = Fold(append(events,
		Event{At: at, Hash: "abc", Kind: EventMode, Mode: ModeAutoPilot},
		Event{At: at, Hash: "def", Kind: EventMode, Mode: "full-send"},
		Event{At: at, ID: "q1", Kind: EventConfirm},
		Event{At: at, ID: "q1", Kind: EventOverturn},
		Event{At: at, ID: "q2", Kind: EventOverturn, Text: "Milk after all."},
		Event{At: at, ID: "q3", Kind: EventConfirm},
		Event{At: at, ID: "q4", Kind: EventOverturn},
		Event{At: at, ID: "q9", Kind: EventConfirm},
	))
	require.Equal(t, ModeAutoPilot, state.Mode)
	require.Equal(t, "abc", state.ModeHash, "a mode that is neither changes nothing")
	require.Empty(t, ids(state))
	require.Equal(t, []string{EventConfirm, EventOverturn, "", ""}, []string{state.Questions[0].Settled, state.Questions[1].Settled, state.Questions[2].Settled, state.Questions[3].Settled},
		"an answer is settled once, and only an auto-pilot answer is")

	state = Fold(append(events, Event{At: at, Hash: "abc", Kind: EventMode, Mode: ModeAutoPilot}, Event{At: at, Kind: EventMode, Mode: ModeManual}))
	require.Equal(t, ModeManual, state.Mode)
	require.Empty(t, state.ModeHash)
}

func TestFoldReadsTheRunFromItsStartToItsEnd(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	events := []Event{
		{At: at, Kind: EventStart, Launcher: "hclaude --model x", PluginDir: "/w/plugin", Ref: "gateway:s.md", Root: "/w/gateway", Spec: "s.md"},
		{At: at, Kind: EventCoordinator, Session: "s1"},
		{At: at, Kind: EventCoordinator, Session: "s2"},
		{At: at, From: "terminal", Kind: EventNote, Text: "The staging key rotates at noon."},
	}

	state := Fold(events)
	require.Equal(t, State{
		Coordinators: []Coordinator{{Session: "s1"}, {Session: "s2"}},
		Launcher:     "hclaude --model x",
		Mode:         ModeManual,
		Notes:        []Note{{At: at, From: "terminal", Text: "The staging key rotates at noon."}},
		PluginDir:    "/w/plugin",
		Ref:          "gateway:s.md",
		Root:         "/w/gateway",
		Spec:         "s.md",
	}, state)
	require.True(t, state.Live())
	require.Equal(t, DefaultLauncher, Fold([]Event{{At: at, Kind: EventStart, Spec: "s.md"}}).Launcher, "a run started with no launcher")

	for _, kind := range []string{EventAbort, EventDone} {
		ended := Fold(append(events[:len(events):len(events)], Event{At: at, Kind: kind}))
		require.Equal(t, kind, ended.Ended)
		require.False(t, ended.Live())
	}
}

func TestListNamesEachRunDirectory(t *testing.T) {
	data := t.TempDir()
	ids, err := List(data)
	require.NoError(t, err)
	require.Empty(t, ids, "no runs directory yet")

	for _, id := range []string{"order-20261211-1", "checkout-20261211-1"} {
		require.NoError(t, Append(Directory(data, id), Event{Kind: EventStart, Spec: "s.md"}))
	}
	require.NoError(t, os.WriteFile(filepath.Join(data, "runs", ".lock"), nil, 0o600))

	ids, err = List(data)
	require.NoError(t, err)
	require.Equal(t, []string{"checkout-20261211-1", "order-20261211-1"}, ids)
}

func TestNewIDTakesTheFirstFreeNumber(t *testing.T) {
	now := time.Date(2026, 12, 11, 23, 30, 0, 0, time.UTC)
	require.Equal(t, "check-out-v1.2-20261211-1", NewID("check out/v1.2", now, func(string) bool { return false }))
	require.Equal(t, "-x-20261211-1", NewID("..x", now, func(string) bool { return false }), "an id never starts with a dot, which names no run")
	require.Equal(t, "-x-20261211-1", NewID(".x", now, func(string) bool { return false }))
	require.Equal(t, "--20261211-1", NewID("", now, func(string) bool { return false }))
	taken := map[string]bool{"checkout-20261211-1": true, "checkout-20261211-2": true}
	require.Equal(t, "checkout-20261211-3", NewID("checkout", now, func(id string) bool { return taken[id] }))
}

func TestReadSkipsATornLastLine(t *testing.T) {
	directory := t.TempDir()
	events, err := Read(directory)
	require.NoError(t, err)
	require.Empty(t, events, "no ledger yet")

	require.NoError(t, Append(directory, Event{Kind: EventStart, Spec: "s.md"}))
	path := filepath.Join(directory, ledgerName)
	whole, err := os.ReadFile(path)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, append(whole, []byte(`{"at":"2026-12-11T10:00:00Z","kind":"no`+"\n"+`{"at":"2026-12-11T10:01:00Z","kind":"note","text":"kept"}`+"\n"+`{"at":"2026-12-11T10:02:00Z","kind":"note","text":"torn"}`)...), 0o600))

	events, err = Read(directory)
	require.NoError(t, err)
	require.Len(t, events, 2, "a line cut inside and a last line with no newline are both skipped")
	require.Equal(t, EventStart, events[0].Kind)
	require.Equal(t, "kept", events[1].Text)

	require.NoError(t, os.WriteFile(path, append(whole, []byte(`{"at":"2026-12-11T10:03:00Z","kind":"no`)...), 0o600))
	require.NoError(t, Append(directory, Event{Kind: EventNote, Text: "after"}))
	events, err = Read(directory)
	require.NoError(t, err)
	require.Len(t, events, 2, "an append after a torn tail starts its own line, so only the torn one is lost")
	require.Equal(t, "after", events[1].Text)
}

func TestRecordCommitsRecordsACommitPastTheBaseOnce(t *testing.T) {
	ctx := context.Background()
	checkout := t.TempDir()
	commit := func(file string, subject string) string {
		require.NoError(t, os.WriteFile(filepath.Join(checkout, file), []byte(subject+"\n"), 0o600))
		runGit(t, checkout, "add", file)
		runGit(t, checkout, "commit", "-m", subject)
		sha, err := git(ctx, checkout, "rev-parse", "HEAD")
		require.NoError(t, err)
		return strings.TrimSpace(sha)
	}
	runGit(t, checkout, "init", "--quiet")
	base := commit("a.md", "docs: the base")
	t.Setenv("GIT_COMMITTER_DATE", "2026-12-10T08:30:00Z")
	added := commit("b.md", "feat: add the endpoint")
	directory := filepath.Join(t.TempDir(), "runs", "checkout-1")
	for _, event := range []Event{
		{Kind: EventStart, Spec: "s.md"},
		{Base: base, Checkout: checkout, Kind: EventSpawn, Tab: "t1", Writes: true},
		{Base: base, Checkout: checkout, Kind: EventSpawn, Tab: "t2"},
		{Base: base, Checkout: checkout, Kind: EventSpawn, Tab: "t3", Writes: true},
		{Kind: EventGone, Tab: "t3"},
	} {
		require.NoError(t, Append(directory, event))
	}

	var events []Event
	for range 2 {
		var err error
		events, err = Read(directory)
		require.NoError(t, err)
		require.NoError(t, RecordCommits(ctx, directory, Fold(events)))
	}

	events, err := Read(directory)
	require.NoError(t, err)
	var commits []Event
	for _, event := range events {
		if event.Kind == EventCommit {
			commits = append(commits, event)
		}
	}
	require.Equal(t, []Event{{At: time.Date(2026, 12, 10, 8, 30, 0, 0, time.UTC), Checkout: checkout, Commit: added, Kind: EventCommit, Subject: "feat: add the endpoint", Tab: "t1"}}, commits, "the base itself, a read-only tab and a gone tab record none; a commit is dated as git dates it, not when it was found")
	require.Len(t, Fold(events).Tabs[0].Commits, 1)

	require.NoError(t, Append(directory, Event{Base: base, Checkout: filepath.Join(checkout, "absent"), Kind: EventSpawn, Tab: "t4", Writes: true}))
	events, err = Read(directory)
	require.NoError(t, err)
	require.ErrorContains(t, RecordCommits(ctx, directory, Fold(events)), "absent")
}

func TestStopOutcomeReadsALaunchOfATabGoneOnPastItsShortCommit(t *testing.T) {
	directory := t.TempDir()
	at := time.Date(2026, 12, 23, 14, 48, 0, 0, time.UTC)
	stopped := at.Add(28 * time.Minute)
	path := filepath.Join(directory, "s1.jsonl")
	for _, event := range []Event{
		{At: at, Checkout: "/w/console", Item: "screen-shift", Kind: EventSpawn, Plan: "console/insights", Tab: "t1", Writes: true},
		{At: at.Add(time.Second), Kind: EventBind, Session: "s1", Tab: "t1", Transcript: path},
		{At: at.Add(time.Minute), Kind: EventReport, Short: true, Tab: "t1", Text: "Screen 1 holds its height; the staging walk is left"},
		{At: at.Add(10 * time.Minute), By: ByRun, Commit: "d2620f8", Kind: EventCommit, Short: true, Subject: "fix(insights): hold screen 1's height", Tab: "t1"},
		{At: at.Add(27 * time.Minute), Kind: EventPrompt, Tab: "t1"},
		{At: stopped, Kind: EventStop, Tab: "t1", Transcript: path},
	} {
		require.NoError(t, Append(directory, event))
	}
	poll := `{"type":"user","timestamp":"2026-12-23T15:15:30.000Z","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_p1","content":"started"}]},"toolUseResult":{"backgroundTaskId":"bpoll01"}}`
	summary := `{"type":"system","subtype":"stop_hook_summary","timestamp":"2026-12-23T15:16:00.000Z","hookAdditionalContext":[]}`
	require.NoError(t, os.WriteFile(path, []byte(poll+"\n"+summary+"\n"), 0o600))
	events, err := Read(directory)
	require.NoError(t, err)

	var reader StopReader
	outcome, ended := reader.StopOutcome(*Fold(events).Tab("t1"))
	require.True(t, ended)
	require.NoError(t, Append(directory, outcome))
	events, err = Read(directory)
	require.NoError(t, err)
	tab := Fold(events).Tab("t1")
	require.Equal(t, TabWorking, tab.State, "the user sent the tab on past its short commit, and it stopped beside its own poll")
	require.True(t, tab.Background)
}

func TestStopOutcomeReadsALaunchStillOutOnlyWhileTheTabOwesWorkOrACommit(t *testing.T) {
	stopped := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	path := filepath.Join(t.TempDir(), "s1.jsonl")
	launch := `{"type":"user","timestamp":"2026-12-11T09:59:00.000Z","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_a1","content":"launched"}]},"toolUseResult":{"status":"async_launched","agentId":"a1b2c3"}}`
	summary := `{"type":"system","subtype":"stop_hook_summary","timestamp":"2026-12-11T10:00:02.400Z","hookAdditionalContext":[]}`
	require.NoError(t, os.WriteFile(path, []byte(launch+"\n"+summary+"\n"), 0o600))
	shortCommit := []Commit{{At: stopped, By: ByRun, Short: true}}
	tests := []struct {
		kind string
		name string
		tab  Tab
	}{
		{kind: EventBackground, name: "a read-only tab short of a verdict", tab: Tab{Plans: []string{"gateway/checkout-flow", "notes/order-page"}, Verdicts: []string{"notes/order-page"}}},
		{kind: EventIdle, name: "a read-only tab with each verdict in", tab: Tab{Plans: []string{"notes/order-page"}, Verdicts: []string{"notes/order-page"}}},
		{kind: EventIdle, name: "a writing tab gone on past its short commit, its launch from before", tab: Tab{Commits: shortCommit, Report: &Report{At: stopped, Short: true}, Reported: stopped, WentOn: stopped.Add(-30 * time.Second), Writes: true}},
		{kind: EventBackground, name: "a writing tab gone on past its short commit, its launch started since", tab: Tab{Commits: shortCommit, Report: &Report{At: stopped, Short: true}, Reported: stopped, WentOn: stopped.Add(-2 * time.Minute), Writes: true}},
		{kind: EventIdle, name: "a writing tab gone on past its short commit, reported done since, its launch from before", tab: Tab{Commits: shortCommit, Report: &Report{At: stopped}, Reported: stopped, WentOn: stopped.Add(-30 * time.Second), Writes: true}},
		{kind: EventIdle, name: "a writing tab reported and committed", tab: Tab{Commits: []Commit{{At: stopped, By: ByRun}}, Report: &Report{At: stopped}, Reported: stopped, Writes: true}},
		{kind: EventIdle, name: "a writing tab reported and committed short of done", tab: Tab{Commits: []Commit{{At: stopped, Short: true}}, Report: &Report{At: stopped, Short: true}, Reported: stopped, Writes: true}},
		{kind: EventBackground, name: "a writing tab reported and not committed", tab: Tab{Report: &Report{At: stopped}, Reported: stopped, Writes: true}},
		{kind: EventBackground, name: "a writing tab reported, its only commit made outside ele run commit", tab: Tab{Commits: []Commit{{At: stopped}}, Report: &Report{At: stopped}, Reported: stopped, Writes: true}},
		{kind: EventBackground, name: "a writing tab yet to report", tab: Tab{Writes: true}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			test.tab.ID, test.tab.Stopped, test.tab.Transcript = "t1", stopped, path
			var reader StopReader
			outcome, ended := reader.StopOutcome(test.tab)
			require.True(t, ended)
			require.Equal(t, test.kind, outcome.Kind)
		})
	}
}

func TestStopReaderReadsOnlyWhatWasAppendedSinceItsLastCall(t *testing.T) {
	stopped := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	path := filepath.Join(t.TempDir(), "s1.jsonl")
	launch := `{"type":"user","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_a1","content":"launched"}]},"toolUseResult":{"status":"async_launched","agentId":"a1b2c3"}}` + "\n"
	summary := `{"type":"system","subtype":"stop_hook_summary","timestamp":"2026-12-11T10:00:02.400Z","hookAdditionalContext":[]}`
	tab := Tab{ID: "t1", Stopped: stopped, Transcript: path, Writes: true}
	var reader StopReader
	require.NoError(t, os.WriteFile(path, []byte(launch), 0o600))

	_, ended := reader.StopOutcome(tab)
	require.False(t, ended, "no summary yet")

	// The launch line overwritten in place: a reader that read the file again would find no launch.
	require.NoError(t, os.WriteFile(path, []byte(strings.Repeat(" ", len(launch)-1)+"\n"+summary[:20]), 0o600))
	_, ended = reader.StopOutcome(tab)
	require.False(t, ended, "a half-written line is not taken")

	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
	require.NoError(t, err)
	_, err = file.WriteString(summary[20:] + "\n")
	require.NoError(t, err)
	require.NoError(t, file.Close())
	outcome, ended := reader.StopOutcome(tab)
	require.True(t, ended)
	require.Equal(t, EventBackground, outcome.Kind, "the launch read on the first call is kept")

	require.NoError(t, os.WriteFile(path, []byte(summary+"\n"), 0o600))
	outcome, ended = reader.StopOutcome(tab)
	require.True(t, ended)
	require.Equal(t, EventIdle, outcome.Kind, "a shorter file is a new one, read from its start")

	var unterminated StopReader
	require.NoError(t, os.WriteFile(path, []byte(summary), 0o600))
	_, ended = unterminated.StopOutcome(tab)
	require.True(t, ended, "a last line with no newline is taken once it is whole")
}

func TestTabClosableOnlyOnceItsWorkIsOver(t *testing.T) {
	at := time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)
	reported := &Report{At: at}
	tests := []struct {
		closable bool
		name     string
		tab      Tab
	}{
		{name: "a read-only tab opened for no plan", tab: Tab{State: TabIdle}},
		{name: "a read-only tab still working", tab: Tab{Plans: []string{"notes/order-page"}, State: TabWorking, Verdicts: []string{"notes/order-page"}}},
		{closable: true, name: "a read-only tab with each verdict in", tab: Tab{Plans: []string{"gateway/checkout-flow", "notes/order-page"}, State: TabIdle, Verdicts: []string{"notes/order-page", "gateway/checkout-flow"}}},
		{name: "a read-only tab with one verdict of two", tab: Tab{Plans: []string{"gateway/checkout-flow", "notes/order-page"}, State: TabIdle, Verdicts: []string{"notes/order-page"}}},
		{closable: true, name: "a writing tab committed after its first report, then reported again", tab: Tab{Commits: []Commit{{At: at.Add(time.Second), By: ByRun}}, Report: &Report{At: at.Add(2 * time.Second)}, Reported: at, State: TabIdle, Writes: true}},
		{name: "a writing tab committed before its report", tab: Tab{Commits: []Commit{{At: at.Add(-time.Second), By: ByRun}}, Report: reported, Reported: at, State: TabIdle, Writes: true}},
		{closable: true, name: "a writing tab committed in its report's second, git's time having no fraction", tab: Tab{Commits: []Commit{{At: at, By: ByRun}}, Report: &Report{At: at.Add(700 * time.Millisecond)}, Reported: at.Add(700 * time.Millisecond), State: TabIdle, Writes: true}},
		{name: "a writing tab committed short of done", tab: Tab{Commits: []Commit{{At: at, By: ByRun, Short: true}}, Report: &Report{At: at, Short: true}, Reported: at, State: TabIdle, Writes: true}},
		{name: "a writing tab committed short of done, the commit recorded so far with nobody", tab: Tab{Commits: []Commit{{At: at}}, Report: &Report{At: at, Short: true}, Reported: at, State: TabIdle, Writes: true}},
		{name: "a writing tab committed with no report", tab: Tab{Commits: []Commit{{At: at, By: ByRun}}, State: TabIdle, Writes: true}},
		{name: "a writing tab reported and committed, stopped and not yet idle", tab: Tab{Commits: []Commit{{At: at, By: ByRun}}, Report: reported, Reported: at, State: TabStopped, Writes: true}},
		{name: "a writing tab reported and not committed", tab: Tab{Report: reported, Reported: at, State: TabIdle, Writes: true}},
		{closable: true, name: "a writing tab reported, committed and idle", tab: Tab{Commits: []Commit{{At: at.Add(-time.Second), By: ByRun}, {At: at, By: ByRun}}, Report: reported, Reported: at, State: TabIdle, Writes: true}},
		{name: "a writing tab reported, its only commit since made outside ele run commit", tab: Tab{Commits: []Commit{{At: at}}, Report: reported, Reported: at, State: TabIdle, Writes: true}},
		{name: "a writing tab with a read-only tab's verdicts", tab: Tab{Plans: []string{"notes/order-page"}, State: TabIdle, Verdicts: []string{"notes/order-page"}, Writes: true}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.closable, test.tab.Closable())
		})
	}
}

func runGit(t *testing.T, root string, args ...string) {
	t.Helper()
	output, err := exec.Command("git", append([]string{"-C", root, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...).CombinedOutput()
	require.NoError(t, err, string(output))
}
