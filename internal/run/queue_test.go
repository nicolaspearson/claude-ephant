package run

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCutHoldsAGroupQueuedBehindAnotherThatIsNotReady(t *testing.T) {
	groups := []Group{
		{Members: []string{"gateway/checkout/one", "notes/order/three"}, Name: "release"},
		{Members: []string{"gateway/checkout/two", "billing/invoices/four"}, Name: "invoicing"},
	}
	tabs := func(three ...Commit) []Tab {
		return []Tab{
			{Checkout: "/w/gateway", Commits: []Commit{{SHA: "c1"}}, Item: "one", Plan: "gateway/checkout"},
			{Checkout: "/w/gateway", Commits: []Commit{{SHA: "c2"}}, Item: "two", Plan: "gateway/checkout"},
			{Checkout: "/w/notes", Commits: three, Item: "three", Plan: "notes/order"},
			{Checkout: "/w/billing", Commits: []Commit{{SHA: "c4"}}, Item: "four", Plan: "billing/invoices"},
		}
	}
	tests := []struct {
		billing   []Queued
		delivered map[string]bool
		gateway   []Queued
		name      string
		pushable  []int
		state     State
		untracked bool
	}{
		{
			billing: []Queued{{Group: "invoicing", Item: "four", SHA: "c4", Waits: "gateway/checkout/two"}, {Foreign: true, SHA: "c5"}},
			gateway: []Queued{
				{Foreign: true, Held: true, Reason: "not yet", SHA: "c0"},
				{Group: "release", Item: "one", SHA: "c1", Waits: "gateway/checkout/one"},
				{Group: "invoicing", Item: "two", SHA: "c2", Waits: "gateway/checkout/two"},
			},
			name:     "a held commit ahead of both groups' members",
			pushable: []int{0, 0},
			state:    State{Holds: map[string]string{"c0": "not yet"}, Tabs: tabs(Commit{SHA: "c3"})},
		},
		{
			gateway: []Queued{
				{Foreign: true, SHA: "c0"},
				{Item: "one", SHA: "c1"},
				{Group: "invoicing", Item: "two", SHA: "c2", Waits: "billing/invoices/four"},
			},
			name:      "a member committed in a checkout whose branch tracks no upstream",
			pushable:  []int{2, 0},
			state:     State{Tabs: tabs(Commit{SHA: "c3"})},
			untracked: true,
		},
		{
			delivered: map[string]bool{"billing/invoices": true},
			gateway: []Queued{
				{Foreign: true, SHA: "c0"},
				{Item: "one", SHA: "c1"},
				{Group: "invoicing", Item: "two", SHA: "c2", Waits: "billing/invoices/four"},
			},
			name:      "a member of a delivered plan whose commit is stranded",
			pushable:  []int{2, 0},
			state:     State{Tabs: tabs(Commit{SHA: "c3"})},
			untracked: true,
		},
		{
			billing:   []Queued{{Item: "four", SHA: "c4"}, {Foreign: true, SHA: "c5"}},
			delivered: map[string]bool{"notes/order": true},
			gateway:   []Queued{{Foreign: true, SHA: "c0"}, {Item: "one", SHA: "c1"}, {Item: "two", SHA: "c2"}},
			name:      "a member of a delivered plan with no commit",
			pushable:  []int{3, 2},
			state:     State{Tabs: tabs()},
		},
		{
			billing:  []Queued{{Item: "four", SHA: "c4"}, {Foreign: true, SHA: "c5"}},
			gateway:  []Queued{{Foreign: true, SHA: "c0"}, {Item: "one", SHA: "c1"}, {Item: "two", SHA: "c2"}},
			name:     "every member committed and nothing held, one member's commit already pushed",
			pushable: []int{3, 2},
			state:    State{Tabs: tabs(Commit{SHA: "c3"})},
		},
		{
			billing: []Queued{{Group: "invoicing", Item: "four", SHA: "c4", Waits: "gateway/checkout/two"}, {Foreign: true, SHA: "c5"}},
			gateway: []Queued{
				{Foreign: true, SHA: "c0"},
				{Group: "release", Item: "one", SHA: "c1", Waits: "notes/order/three"},
				{Group: "invoicing", Item: "two", SHA: "c2", Waits: "gateway/checkout/two"},
			},
			name:     "one group short of a member's commit, and a second group queued behind it",
			pushable: []int{1, 0},
			state:    State{Tabs: tabs()},
		},
	}
	strip := func(commits []Queued) []Queued {
		var stripped []Queued
		for _, queued := range commits {
			queued.member = ""
			stripped = append(stripped, queued)
		}
		return stripped
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cut := []Queue{
				{Checkout: "/w/gateway", Commits: []Queued{{SHA: "c0"}, {SHA: "c1"}, {SHA: "c2"}}, Upstream: "origin/main"},
				{Checkout: "/w/billing", Commits: []Queued{{SHA: "c4"}, {SHA: "c5"}}, Upstream: "origin/main"},
				{Checkout: "/w/notes", Upstream: "origin/main"},
			}
			if test.untracked {
				cut[1] = Queue{Checkout: "/w/billing"}
			}

			Cut(test.state, cut, groups, test.delivered)

			require.Equal(t, test.gateway, strip(cut[0].Commits))
			require.Equal(t, test.billing, strip(cut[1].Commits))
			require.Equal(t, test.pushable, []int{cut[0].Pushable, cut[1].Pushable})
		})
	}
}

func TestUnpushedListsEachCommitAfterItsParents(t *testing.T) {
	clearGitBlock(t)
	repository := t.TempDir()
	bare := filepath.Join(t.TempDir(), "origin.git")
	commit := func(date string, subject string) {
		t.Helper()
		t.Setenv("GIT_COMMITTER_DATE", date)
		runGit(t, repository, "commit", "--quiet", "--allow-empty", "-m", subject)
	}
	runGit(t, repository, "init", "--quiet", "--initial-branch", "main")
	commit("2026-12-01T10:00:00Z", "chore: start")
	runGit(t, repository, "init", "--quiet", "--bare", bare)
	runGit(t, repository, "remote", "add", "origin", bare)
	runGit(t, repository, "push", "--quiet", "--set-upstream", "origin", "main")
	// The parent is dated after one of its two children, so a walk by date alone lists it after that child.
	commit("2026-12-05T10:00:00Z", "feat: the parent")
	runGit(t, repository, "checkout", "--quiet", "-b", "side")
	commit("2026-12-01T11:00:00Z", "feat: a child dated before its parent")
	runGit(t, repository, "checkout", "--quiet", "main")
	commit("2026-12-10T10:00:00Z", "feat: a child dated after it")
	t.Setenv("GIT_COMMITTER_DATE", "2026-12-11T10:00:00Z")
	runGit(t, repository, "merge", "--quiet", "--no-ff", "-m", "chore: merge the side branch", "side")

	queue, err := Unpushed(context.Background(), repository)

	require.NoError(t, err)
	require.Equal(t, []string{"main", "refs/heads/main", "origin", "origin/main"}, []string{queue.Branch, queue.Merge, queue.Remote, queue.Upstream})
	require.Len(t, queue.Commits, 4)
	require.Equal(t, "feat: the parent", queue.Commits[0].Subject, "a push of either child carries the parent, which is listed before both")
	require.Equal(t, "chore: merge the side branch", queue.Commits[3].Subject)
}
