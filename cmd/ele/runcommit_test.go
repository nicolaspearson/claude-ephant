package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	ledger "github.com/nicolaspearson/claude-ephant/internal/run"
)

const (
	commitPlan     = ".documentation/plans/checkout-flow.md"
	commitPlanOpen = "---\nkind: plan\n---\n## Actions\n- [ ] add-endpoint: Add the endpoint\n- [ ] list-orders: List the orders\n- [x] sketch: Sketch the flow\n"
	commitQuery    = "[q1 gateway/checkout-flow add-endpoint] Commit add-endpoint: " + commitSubject + ", with endpoint.go and the plan?"
	commitSubject  = "feat(checkout): add the endpoint"
	noYes          = "ele: run commit: auto-pilot is off, and no picker answer in a coordinator's transcript says Commit to add-endpoint since its report\n"
)

func TestControlPathMatchesAnAgentsOrCIsOwnConfiguration(t *testing.T) {
	for _, name := range []string{
		".GitLab/CI/x.yml", ".claude-plugin/plugin.json", ".claude/settings.json", ".github/workflows/ci.yml", ".gitlab-ci.yml", ".gitlab/ci/.yml",
		".gitlab/ci/jobs/build.yml", ".gitlab/ci/test.yml", ".husky/pre-commit", ".mcp.json", ".pre-commit-config.yaml", "AGENTS.md", "CLAUDE.local.md", "CLAUDE.md",
		"GNUmakefile", "Makefile", "TASKFILE.YAML", "Taskfile.dist.yaml", "Taskfile.tools.yml", "Taskfile.yaml", "Taskfile.yml", "claude.local.md", "claude.md",
		"gnumakefile", "plugin/x/.claude/settings.json", "services/api/.gitlab/ci/x.yml", "services/api/GNUmakefile", "services/api/Makefile", "taskfile.dist.YAML",
	} {
		require.True(t, controlPath.MatchString(name), name)
	}
	for _, name := range []string{
		".claudex/x", ".github-old/x", ".gitlab/ci.yml", ".gitlab/ci/README.md", ".gitlab/ci/x.yaml", ".gitlab/x.yml", "CLAUDE.local.md.bak", "CLAUDE.md.bak",
		"README.md", "Taskfile.yaml.orig", "Taskfile.yml.orig", "docs/claude.md.txt", "my.claude/x", "my.gitlab/ci/x.yml", "xGNUmakefile",
	} {
		require.False(t, controlPath.MatchString(name), name)
	}
}

func TestRunCommitKeepsItsCommitAsTheTabsOwnWhenItsRecordFails(t *testing.T) {
	skipAsRoot := func(t *testing.T) {
		t.Helper()
		if os.Geteuid() == 0 {
			t.Skip("root writes a read-only ledger")
		}
	}
	shortPlan := strings.Replace(commitPlanOpen, "Add the endpoint\n", "Add the endpoint\n  - as of 2026-12-11: the endpoint answers; staging is next\n", 1)

	t.Run("the commit's time unread", func(t *testing.T) {
		root, directory := commitTab(t, ticked("add-endpoint"))
		gitHook(t, root, "post-commit", "head=$(git rev-parse HEAD)\nrm -f \"$(git rev-parse --git-path objects)/$(echo \"$head\" | cut -c1-2)/$(echo \"$head\" | cut -c3-)\"\n")

		stdout, stderr, code := runSplit(t, "run", "commit", "--message", commitSubject, "--", "endpoint.go", commitPlan)

		require.Equal(t, 0, code, stderr)
		require.Contains(t, stderr, "ele: run commit: git could not read the commit's time, so it is recorded at the time of this call: ")
		require.Equal(t, "Committed "+headOf(t, root)[:7]+" "+commitSubject+".\n", stdout)
		require.Equal(t, []ledger.Commit{{At: runStart, By: ledger.ByRun, SHA: headOf(t, root), Subject: commitSubject}}, foldRun(t, directory).Tabs[0].Commits)
		require.True(t, foldRun(t, directory).Tabs[0].Committed())
	})

	t.Run("its event unappended", func(t *testing.T) {
		skipAsRoot(t)
		root, directory := commitTab(t, ticked("add-endpoint"))
		events := filepath.Join(directory, "events.jsonl")
		gitHook(t, root, "post-commit", "chmod 0400 '"+events+"'\n")

		stdout, stderr, code := runSplit(t, "run", "commit", "--message", commitSubject, "--", "endpoint.go", commitPlan)

		require.Equal(t, 1, code)
		require.Empty(t, stdout)
		require.Contains(t, stderr, "ele: run commit: committed "+headOf(t, root)[:7]+" but could not record it; the run's next record of commits takes it as the tab's own, so do not commit it again: ")
		require.NoError(t, os.Chmod(events, 0o600))
		_, stderr, code = runSplit(t, "run", "status")
		require.Equal(t, 0, code, stderr)
		require.Equal(t, []ledger.Commit{{At: runStart, By: ledger.ByRun, SHA: headOf(t, root), Subject: commitSubject}}, foldRun(t, directory).Tabs[0].Commits)
		require.True(t, foldRun(t, directory).Tabs[0].Committed(), "the wait can close the tab")
		require.Nil(t, foldRun(t, directory).Tabs[0].Pending)
	})

	t.Run("its event unappended for a commit short of done", func(t *testing.T) {
		skipAsRoot(t)
		root, directory := commitTab(t, shortPlan)
		require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventReport, Short: true, Tab: "t1", Text: "Added the endpoint; staging is next."}))
		events := filepath.Join(directory, "events.jsonl")
		gitHook(t, root, "post-commit", "chmod 0400 '"+events+"'\n")

		_, _, code := runSplit(t, "run", "commit", "--message", commitSubject, "--", "endpoint.go", commitPlan)

		require.Equal(t, 1, code)
		require.NoError(t, os.Chmod(events, 0o600))
		_, stderr, code := runSplit(t, "run", "status")
		require.Equal(t, 0, code, stderr)
		tab := foldRun(t, directory).Tabs[0]
		require.True(t, tab.CommittedShort(), "the pending short mark rides the commit")
		require.False(t, tab.Committed(), "a commit short of done closes no tab")
	})

	t.Run("its event unappended once the run has recorded the commit as made outside", func(t *testing.T) {
		skipAsRoot(t)
		root, directory := commitTab(t, ticked("add-endpoint"))
		events := filepath.Join(directory, "events.jsonl")
		gitHook(t, root, "post-commit", "printf '{\"at\":\"2026-12-11T10:00:00Z\",\"kind\":\"commit\",\"commit\":\"%s\",\"subject\":\"x\",\"tab\":\"t1\"}\\n' \"$(git rev-parse HEAD)\" >>'"+events+"'\nchmod 0400 '"+events+"'\n")

		_, _, code := runSplit(t, "run", "commit", "--message", commitSubject, "--", "endpoint.go", commitPlan)

		require.Equal(t, 1, code)
		require.True(t, foldRun(t, directory).Tabs[0].Commits[0].Outside(), "a read between the write and the event recorded the commit with no by")
		require.NoError(t, os.Chmod(events, 0o600))
		_, stderr, code := runSplit(t, "run", "status")
		require.Equal(t, 0, code, stderr)
		require.True(t, foldRun(t, directory).Tabs[0].Committed(), "the next read makes it the tab's own")
		require.Nil(t, foldRun(t, directory).Tabs[0].Pending, "no pending commit is left to credit a later one")
	})

	t.Run("its pending record unappended", func(t *testing.T) {
		skipAsRoot(t)
		root, directory := commitTab(t, ticked("add-endpoint"))
		head := headOf(t, root)
		require.NoError(t, os.Chmod(filepath.Join(directory, "events.jsonl"), 0o400))

		_, stderr, code := runSplit(t, "run", "commit", "--message", commitSubject, "--", "endpoint.go", commitPlan)

		require.Equal(t, 1, code)
		require.Contains(t, stderr, "permission denied")
		require.Equal(t, head, headOf(t, root), "no git write without the pending record")
	})

	for _, test := range []struct {
		before func(t *testing.T, root string)
		name   string
	}{
		{
			before: func(t *testing.T, root string) {
				gitHook(t, root, "pre-commit", "exit 1\n")
				_, _, code := runSplit(t, "run", "commit", "--message", commitSubject, "--", "endpoint.go", commitPlan)
				require.Equal(t, 1, code)
				require.NoError(t, os.Remove(filepath.Join(root, ".git", "hooks", "pre-commit")))
			},
			name: "a commit git refused",
		},
		{
			before: func(t *testing.T, root string) {
				_, stderr, code := runSplit(t, "run", "commit", "--message", commitSubject, "--", "endpoint.go", commitPlan)
				require.Equal(t, 0, code, stderr)
			},
			name: "a commit recorded",
		},
	} {
		t.Run("a hand commit of the same subject after "+test.name+" is made outside", func(t *testing.T) {
			root, directory := commitTab(t, ticked("add-endpoint"))
			test.before(t, root)
			writeTestFile(t, root, "hand.go", "package main\n")
			runGit(t, root, "add", "hand.go")
			runGit(t, root, "commit", "-qm", commitSubject, "--", "hand.go")

			_, stderr, code := runSplit(t, "run", "status")

			require.Equal(t, 0, code, stderr)
			commits := foldRun(t, directory).Tabs[0].Commits
			require.True(t, commits[len(commits)-1].Outside(), "no pending commit is left to credit it")
		})
	}
}

func TestRunCommitMarksATickThatEndsABatchOrThatAnotherPlanWaitsOnABoundary(t *testing.T) {
	grouped := func(other string) string {
		return "---\nkind: plan\n---\n## Actions\n### First\n- [ ] add-endpoint: Add the endpoint\n- [" + other + "] list-orders: List the orders\n### Second\n- [ ] add-total: Show the total\n### Close\n- [ ] Close\n"
	}
	waits := ledger.Event{Kind: ledger.EventTies, Waits: map[string][]string{"gateway/checkout-flow": {"add-endpoint"}}}
	tests := []struct {
		base     string
		boundary bool
		events   []ledger.Event
		name     string
		short    bool
	}{
		{base: grouped(" "), name: "a group's action with another still open"},
		{base: grouped("x"), boundary: true, name: "a group's last open action"},
		{base: commitPlanOpen, events: []ledger.Event{waits, {At: runStart.Add(time.Minute), Kind: ledger.EventReport, Short: true, Tab: "t1", Text: "Added the endpoint; staging is next."}}, name: "a short commit of an item another plan waits on", short: true},
		{base: commitPlanOpen, boundary: true, events: []ledger.Event{waits}, name: "a tick of an item another plan waits on"},
		{base: commitPlanOpen, name: "a tick that ends no batch, of an item no plan waits on"},
		{base: strings.Replace(commitPlanOpen, "- [ ] list-orders", "- [x] list-orders", 1), boundary: true, name: "the last open action of a plan with no group"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			plan := strings.Replace(test.base, "- [ ] add-endpoint", "- [x] add-endpoint", 1)
			if test.short {
				plan = strings.Replace(test.base, "Add the endpoint\n", "Add the endpoint\n  - as of 2026-12-11: the endpoint answers; staging is next\n", 1)
			}
			_, directory := commitTabFrom(t, test.base, plan)
			for _, event := range test.events {
				require.NoError(t, ledger.Append(directory, event))
			}
			if test.short {
				require.NoError(t, ledger.Append(directory, ledger.Event{Hash: "abc", Kind: ledger.EventMode, Mode: ledger.ModeAutoPilot}))
			}

			_, stderr, code := runSplit(t, "run", "commit", "--message", commitSubject, "--", "endpoint.go", commitPlan)

			require.Equal(t, 0, code, stderr)
			state := foldRun(t, directory)
			require.Equal(t, test.short, state.Tab("t1").Commits[0].Short)
			require.Equal(t, test.boundary, state.Tab("t1").Commits[0].Boundary)
			require.Equal(t, test.boundary, state.Landed[0].Boundary)
		})
	}
}

func TestRunCommitMakesOneCommitOfTheNamedPaths(t *testing.T) {
	committed := func(t *testing.T, root string, directory string) {
		t.Helper()
		head := headOf(t, root)
		shown, err := exec.Command("git", "-C", root, "show", "--name-only", "--format=%s", "HEAD").Output()
		require.NoError(t, err)
		require.Equal(t, commitSubject+"\n\n"+commitPlan+"\nendpoint.go\n", string(shown), "one commit, of the named paths alone")
		status, err := exec.Command("git", "-C", root, "status", "--porcelain").Output()
		require.NoError(t, err)
		require.Equal(t, "M  main.go\n?? notes.txt\n", string(status), "what else was staged or new stays out of the commit, as it was")
		require.Equal(t, []ledger.Commit{{At: runStart, By: ledger.ByRun, SHA: head, Subject: commitSubject}}, foldRun(t, directory).Tabs[0].Commits)

		stdout, stderr, code := runSplit(t, "run", "status")
		require.Equal(t, 0, code, stderr)
		require.Contains(t, stdout, ", reported, 1 commit, q1 open\n", "the commit is in the ledger once, however often commits are recorded")
		require.True(t, foldRun(t, directory).Tabs[0].Committed())
	}

	t.Run("on the user's yes in the transcript of a coordinator listed before a later one", func(t *testing.T) {
		root, directory := commitTab(t, ticked("add-endpoint"))
		t.Chdir(filepath.Join(root, "sub"))

		stdout, stderr, code := runSplit(t, "run", "commit", "--message", commitSubject, "--", "../endpoint.go", filepath.Join("..", commitPlan))

		require.Equal(t, 0, code, stderr)
		require.Empty(t, stderr)
		require.Equal(t, "Committed "+headOf(t, root)[:7]+" "+commitSubject+".\n", stdout)
		committed(t, root, directory)
	})

	t.Run("a tab whose item is ticked, its alignment fix ticking nothing", func(t *testing.T) {
		_, directory := tickedAndCommitted(t)
		_, _, code := runSplit(t, "run", "commit", "--message", "fix(checkout): align the endpoint", "--", "endpoint.go")
		require.Equal(t, 1, code, "the first commit's yes is spent")
		writeTranscript(t, "coordinator-one", pickerLines("toolu_02", commitQuery, "Commit (Recommended)", "2026-12-11T10:07:00.000Z")...)
		_, stderr, code := runSplit(t, "run", "commit", "--message", "fix(checkout): align the endpoint", "--", "endpoint.go")
		require.Equal(t, 0, code, stderr, "a tab whose item is ticked may commit a change that ticks nothing, on a yes since its last commit")
		require.Len(t, foldRun(t, directory).Tabs[0].Commits, 2)
	})

	t.Run("a commit that ticks nothing", func(t *testing.T) {
		kinds := []struct {
			after string
			name  string
			paths []string
			short bool
			start func(t *testing.T) (string, string)
		}{
			{after: "its last commit", name: "after its tick", paths: []string{"endpoint.go"}, start: tickedAndCommitted},
			{after: "its report", name: "short of done", paths: []string{"endpoint.go", commitPlan}, short: true, start: reportedShort},
		}
		for _, kind := range kinds {
			noPicker := "and no picker answer in a coordinator's transcript says Commit to add-endpoint since " + kind.after + "\n"
			for _, test := range []struct {
				asked     bool
				autoPilot bool
				control   bool
				name      string
				stderr    string
			}{
				{autoPilot: true, name: "under auto-pilot, asking nothing since"},
				{asked: true, autoPilot: true, name: "under auto-pilot, having asked its commit question", stderr: "ele: run commit: add-endpoint asked its commit question, so its commit needs the user's yes, auto-pilot or not, " + noPicker},
				{autoPilot: true, control: true, name: "under auto-pilot, naming a control path", stderr: "ele: run commit: the change names an agent's or CI's own configuration, CLAUDE.md, which auto-pilot commits only on the user's yes, " + noPicker},
				{name: "with auto-pilot off", stderr: "ele: run commit: auto-pilot is off, " + noPicker},
			} {
				t.Run(kind.name+", "+test.name, func(t *testing.T) {
					root, directory := kind.start(t)
					writeTranscript(t, "coordinator-one")
					paths := append([]string{}, kind.paths...)
					if test.autoPilot {
						require.NoError(t, ledger.Append(directory, ledger.Event{Hash: "abc", Kind: ledger.EventMode, Mode: ledger.ModeAutoPilot}))
					}
					if test.asked {
						require.NoError(t, ledger.Append(directory, ledger.Event{
							At: runStart.Add(7 * time.Minute), ID: "q2", Kind: ledger.EventQuestion, Options: []ledger.Option{{Label: "Commit (Recommended)"}, {Label: "Hold"}},
							Recommended: "Commit (Recommended)", Tab: "t1", Text: "Commit add-endpoint: the work rests on your staging walk",
						}))
					}
					if test.control {
						recheck(t, root, "CLAUDE.md", "# Checkout\n")
						paths = append(paths, "CLAUDE.md")
					}
					head := headOf(t, root)

					_, stderr, code := runSplit(t, append([]string{"run", "commit", "--message", "fix(checkout): carry the endpoint", "--"}, paths...)...)

					if test.stderr != "" {
						require.Equal(t, 1, code)
						require.Equal(t, test.stderr, stderr)
						require.Equal(t, head, headOf(t, root), "a refused commit commits nothing")
						refused(t, directory, "t1", stderr)
						return
					}
					require.Equal(t, 0, code, stderr, "auto-pilot commits work that ticks nothing with no yes")
					commits := foldRun(t, directory).Tabs[0].Commits
					last := commits[len(commits)-1]
					require.Equal(t, []any{ledger.ByRun, headOf(t, root), kind.short}, []any{last.By, last.SHA, last.Short})
				})
			}
		}
	})

	t.Run("a tab reported short of done, its change ticking nothing", func(t *testing.T) {
		root, directory := reportedShort(t)

		stdout, stderr, code := runSplit(t, "run", "commit", "--message", commitSubject, "--", "endpoint.go", commitPlan)

		require.Equal(t, 0, code, stderr)
		require.Equal(t, "Committed "+headOf(t, root)[:7]+" "+commitSubject+".\n", stdout)
		tab := foldRun(t, directory).Tabs[0]
		require.Equal(t, []ledger.Commit{{At: runStart, By: ledger.ByRun, SHA: headOf(t, root), Short: true, Subject: commitSubject}}, tab.Commits)
		require.False(t, tab.Committed(), "a short commit leaves the item unticked, so the tab is not done")
		require.True(t, tab.CommittedShort())
	})

	t.Run("under auto-pilot, a tab that asked its commit question", func(t *testing.T) {
		_, directory := commitTab(t, ticked("add-endpoint"))
		writeTranscript(t, "coordinator-one")
		require.NoError(t, ledger.Append(directory, ledger.Event{Hash: "abc", Kind: ledger.EventMode, Mode: ledger.ModeAutoPilot}))
		// Asked a minute after its report, as a tab asks, not at the report's instant.
		require.NoError(t, ledger.Append(directory, ledger.Event{
			At: runStart.Add(time.Minute), ID: "q2", Kind: ledger.EventQuestion, Options: []ledger.Option{{Label: "Commit (Recommended)"}, {Label: "Hold"}},
			Recommended: "Commit (Recommended)", Tab: "t1", Text: "Commit add-endpoint: the tick rests on your task test green",
		}))

		_, stderr, code := runSplit(t, "run", "commit", "--message", commitSubject, "--", "endpoint.go", commitPlan)
		require.Equal(t, 1, code)
		require.Equal(t, "ele: run commit: add-endpoint asked its commit question, so its commit needs the user's yes, auto-pilot or not, and no picker answer in a coordinator's transcript says Commit to add-endpoint since its report\n", stderr, "a tab asks under auto-pilot only for work resting on the user")
		refused(t, directory, "t1", stderr)

		writeTranscript(t, "coordinator-one", pickerLines("toolu_01", "[q2 gateway/checkout-flow add-endpoint] Commit add-endpoint: the tick rests on your task test green", "Commit (Recommended)", "2026-12-11T10:05:00.000Z")...)
		_, stderr, code = runSplit(t, "run", "commit", "--message", commitSubject, "--", "endpoint.go", commitPlan)
		require.Equal(t, 0, code, stderr, "on the user's yes it commits")
	})

	t.Run("under auto-pilot, a change naming a control path", func(t *testing.T) {
		root, directory := commitTab(t, ticked("add-endpoint"))
		writeTranscript(t, "coordinator-one")
		require.NoError(t, ledger.Append(directory, ledger.Event{Hash: "abc", Kind: ledger.EventMode, Mode: ledger.ModeAutoPilot}))
		require.NoError(t, ledger.Append(directory, ledger.Event{At: runStart.Add(time.Minute), Kind: ledger.EventReport, Tab: "t1", Text: "Added the endpoint."}))
		recheck(t, root, "CLAUDE.md", "# Checkout\n")
		recheck(t, root, "Makefile", "all:\n")
		recheck(t, root, ".gitlab/ci/jobs/build.yml", "build:\n")
		recheck(t, root, "CLAUDE.local.md", "# Mine\n")
		recheck(t, root, "GNUmakefile", "all:\n")
		recheck(t, root, "Taskfile.dist.yaml", "version: '3'\n")
		recheck(t, root, "Taskfile.yaml", "version: '3'\n")
		head := headOf(t, root)
		t.Chdir(filepath.Join(root, "sub"))
		named := []string{
			"run", "commit", "--message", commitSubject, "--", "../endpoint.go", "../CLAUDE.md", filepath.Join("..", commitPlan), "../Makefile",
			"../.gitlab/ci/jobs/build.yml", "../CLAUDE.local.md", "../GNUmakefile", "../Taskfile.dist.yaml", "../Taskfile.yaml",
		}

		_, stderr, code := runSplit(t, named...)
		require.Equal(t, 1, code)
		require.Equal(t, "ele: run commit: the change names an agent's or CI's own configuration, CLAUDE.md, Makefile, .gitlab/ci/jobs/build.yml, CLAUDE.local.md, GNUmakefile, Taskfile.dist.yaml, Taskfile.yaml, which auto-pilot commits only on the user's yes, and no picker answer in a coordinator's transcript says Commit to add-endpoint since its report\n", stderr)
		require.Equal(t, head, headOf(t, root), "a refused commit commits nothing")
		refused(t, directory, "t1", stderr)

		writeTranscript(t, "coordinator-one", pickerLines("toolu_01", commitQuery, "Commit (Recommended)", "2026-12-11T10:05:00.000Z")...)
		_, stderr, code = runSplit(t, named...)
		require.Equal(t, 0, code, stderr, "on the user's yes it commits")
		require.NotEqual(t, head, headOf(t, root))
	})

	t.Run("under auto-pilot, with no question since its report and no yes anywhere", func(t *testing.T) {
		root, directory := commitTab(t, ticked("add-endpoint"))
		writeTranscript(t, "coordinator-one")
		require.NoError(t, ledger.Append(directory, ledger.Event{Hash: "abc", Kind: ledger.EventMode, Mode: ledger.ModeAutoPilot}))
		// A report after the question moves the window past it, as for a tab that asked nothing since its report.
		require.NoError(t, ledger.Append(directory, ledger.Event{At: runStart.Add(time.Minute), Kind: ledger.EventReport, Tab: "t1", Text: "Added the endpoint."}))

		_, stderr, code := runSplit(t, "run", "commit", "--message", commitSubject, "--", "endpoint.go", commitPlan)

		require.Equal(t, 0, code, stderr)
		committed(t, root, directory)
	})

	t.Run("on a yes the picker recorded without the recommended mark", func(t *testing.T) {
		root, directory := commitTab(t, ticked("add-endpoint"))
		writeTranscript(t, "coordinator-one", pickerLines("toolu_01", commitQuery, "Commit", "2026-12-11T10:05:00.000Z")...)

		_, stderr, code := runSplit(t, "run", "commit", "--message", commitSubject, "--", "endpoint.go", commitPlan)

		require.Equal(t, 0, code, stderr)
		committed(t, root, directory)
	})
}

func TestRunCommitRefuses(t *testing.T) {
	named := []string{"--message", commitSubject, "--", "endpoint.go", commitPlan}
	flips := func(ticks string) string {
		return "ele: run commit: " + commitPlan + " ticks " + ticks + "; the commit ticks add-endpoint and flips no other box\n"
	}
	// A second writing tab on the item, t2, bound to s2 and entered: its spawn as given, and it has not reported.
	second := func(spawn ledger.Event, more ...ledger.Event) func(t *testing.T, root string, directory string) {
		return func(t *testing.T, root string, directory string) {
			t.Helper()
			spawn.Checkout, spawn.Item, spawn.Kind, spawn.Tab, spawn.Writes = root, "add-endpoint", ledger.EventSpawn, "t2", true
			for _, event := range append([]ledger.Event{spawn, {Kind: ledger.EventBind, Session: "s2", Tab: "t2"}}, more...) {
				require.NoError(t, ledger.Append(directory, event))
			}
			inRunTab(t, "t2", "s2")
		}
	}
	tests := []struct {
		after      func(t *testing.T, root string, directory string)
		args       []string
		name       string
		pending    bool
		plan       string
		spansLines bool
		stderr     string
		unrecorded bool
	}{
		{name: "a box unticked beside the item's tick", plan: strings.Replace(ticked("add-endpoint"), "- [x] sketch", "- [ ] sketch", 1), stderr: flips("add-endpoint, sketch (unticked)")},
		{
			after: func(t *testing.T, root string, _ string) {
				gitHook(t, root, "pre-commit", "echo 'lint: endpoint.go is not formatted' >&2\necho 'lint: run the formatter' >&2\nexit 1\n")
			},
			name:       "a commit git refuses, its reason spanning lines",
			pending:    true,
			spansLines: true,
			stderr:     "ele: run commit: git -C ",
		},
		{
			after: func(t *testing.T, root string, _ string) {
				writeTranscript(t, "coordinator-one")
				recheck(t, root, "CLAUDE.md", "# Checkout\n")
			},
			args:   append(append([]string{}, named...), "CLAUDE.md"),
			name:   "a control path with auto-pilot off",
			stderr: noYes,
		},
		{args: []string{"--message", commitSubject, "--", ".documentation", "endpoint.go"}, name: "a directory in place of its paths", stderr: "ele: run commit: .documentation is a directory; name each path of the change\n"},
		{
			after: func(t *testing.T, _ string, directory string) {
				writeTranscript(t, "coordinator-one")
				require.NoError(t, ledger.Append(directory, ledger.Event{Answer: "Commit (Recommended)", By: ledger.ByUser, ID: "q1", Kind: ledger.EventAnswer}))
				require.NoError(t, ledger.Append(directory, ledger.Event{ID: "q1", Kind: ledger.EventDelivered, Tab: "t1"}))
			},
			name:   "a ledger answer marked the user's and no picker result",
			stderr: noYes,
		},
		{args: []string{"--message", "Add the endpoint", "--", "endpoint.go", commitPlan}, name: "a message that is no conventional commit", stderr: `ele: run commit: "Add the endpoint" is no conventional commit subject, such as feat(checkout): add the endpoint` + "\n"},
		{
			after: func(t *testing.T, root string, _ string) {
				writeTestFile(t, root, "endpoint.go", "package main\n\nfunc endpoint() { panic(1) }\n")
			},
			name:   "a path changed since the checkpoint recorded it",
			stderr: "ele: run commit: the checkpoint's record does not cover endpoint.go as it stands; run the checkpoint over the change, then commit\n",
		},
		{
			after: func(t *testing.T, root string, _ string) { writeTestFile(t, root, "other.go", "package main\n") },
			args:  append(append([]string{}, named...), "other.go"),
			name:  "a path no checkpoint recorded",
			// The staged main.go is dirt too, and unnamed: it is not what refuses the commit.
			stderr: "ele: run commit: the checkpoint's record does not cover other.go as it stands; run the checkpoint over the change, then commit\n",
		},
		{args: []string{"--message", commitSubject, "--", "../elsewhere.go", commitPlan}, name: "a path outside the checkout", stderr: "ele: run commit: ../elsewhere.go is outside the tab's checkout, "},
		{
			after: func(t *testing.T, _ string, _ string) {
				writeTranscript(t, "coordinator-one", pickerLines("toolu_01", commitQuery, "Commit (Recommended)", "2026-12-11T09:59:59.000Z")...)
			},
			name:   "a picker answer from before the report",
			stderr: noYes,
		},
		{
			after: func(t *testing.T, _ string, directory string) {
				require.NoError(t, ledger.Append(directory, ledger.Event{At: runStart.Add(10 * time.Minute), By: ledger.ByRun, Commit: "1111111aaaa", Kind: ledger.EventCommit, Subject: "docs: an earlier commit", Tab: "t1"}))
			},
			name:   "a picker answer from before the tab's last commit through ele run commit",
			stderr: strings.Replace(noYes, "its report", "its last commit", 1),
		},
		{
			after: func(t *testing.T, _ string, _ string) {
				writeTranscript(t, "side-session", pickerLines("toolu_01", commitQuery, "Commit (Recommended)", "2026-12-11T10:05:00.000Z")...)
				writeTranscript(t, "coordinator-one")
			},
			name:   "a picker answer in a session that is no coordinator of the run",
			stderr: noYes,
		},
		{
			after: func(t *testing.T, _ string, _ string) {
				writeTranscript(t, "coordinator-one", pickerLines("toolu_01", commitQuery, "Commit after you rename the handler", "2026-12-11T10:05:00.000Z")...)
			},
			name:   "a picker answer in the user's own words that starts Commit",
			stderr: noYes,
		},
		{
			after: func(t *testing.T, _ string, _ string) {
				writeTranscript(t, "coordinator-one", pickerLines("toolu_01", commitQuery, "Hold", "2026-12-11T10:05:00.000Z")...)
			},
			name:   "a picker answer of Hold",
			stderr: noYes,
		},
		{
			after: func(t *testing.T, _ string, _ string) {
				writeTranscript(t, "coordinator-one", pickerLines("toolu_01", strings.Replace(commitQuery, "[q1 ", "[q11 ", 1), "Commit (Recommended)", "2026-12-11T10:05:00.000Z")...)
			},
			name:   "a picker answer to another question's id",
			stderr: noYes,
		},
		{name: "a plan file that does not parse", plan: "---\nkind: plan\n", stderr: "ele: run commit: " + commitPlan + ": "},
		{
			after: func(t *testing.T, root string, directory string) {
				require.NoError(t, ledger.Append(directory, ledger.Event{Checkout: root, Item: "alignment", Kind: ledger.EventSpawn, Paths: []string{commitPlan}, Plans: []string{"gateway/checkout-flow"}, Tab: "t2"}))
				require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventBind, Session: "s2", Tab: "t2"}))
				inRunTab(t, "t2", "s2")
			},
			name:   "a read-only tab",
			stderr: "ele: run commit: a read-only tab commits nothing\n",
		},
		{after: second(ledger.Event{Path: commitPlan}), name: "a tab that has not reported", stderr: "ele: run commit: add-endpoint has not reported; run ele run report first\n"},
		{
			after:  second(ledger.Event{Path: commitPlan}, ledger.Event{Hash: "abc", Kind: ledger.EventMode, Mode: ledger.ModeAutoPilot}),
			name:   "a tab that has not reported, under auto-pilot",
			stderr: "ele: run commit: add-endpoint has not reported; run ele run report first\n",
		},
		{after: second(ledger.Event{}), name: "a tab whose spawn names no plan file", stderr: "ele: run commit: tab t2 names no plan file\n"},
		{name: "another item's box ticked", plan: ticked("list-orders"), stderr: flips("list-orders")},
		{
			after: func(t *testing.T, _ string, directory string) {
				require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventReport, Short: true, Tab: "t1", Text: "Short of done."}))
			},
			name:   "another item's box ticked by a tab reported short of done",
			plan:   ticked("list-orders"),
			stderr: flips("list-orders"),
		},
		{
			after: func(t *testing.T, root string, _ string) {
				for index := range 200 {
					writeTestFile(t, root, fmt.Sprintf("other/%03d.txt", index), "another session's\n")
				}
			},
			name:   "another session's dirty paths past the checkpoint's path cap",
			stderr: "ele: run commit: the checkout holds 204 dirty files, past the checkpoint's cap of 200, so its record covers none of them; bring the checkout to 200 dirty files or fewer, then run the checkpoint over the change and commit\n",
		},
		{name: "no box ticked", plan: strings.Replace(commitPlanOpen, "Add the endpoint\n", "Add the endpoint\n  - as of 2026-12-11: the endpoint answers\n", 1), stderr: flips("nothing")},
		{
			after:      func(t *testing.T, _ string, _ string) { t.Setenv("CLAUDE_CODE_SESSION_ID", "nested") },
			name:       "outside the session the tab is bound to",
			stderr:     "ele: run commit is a run tab's; this session is not one\n",
			unrecorded: true,
		},
		{args: []string{"--message", commitSubject, "--", "endpoint.go"}, name: "the plan file not among the paths", stderr: "ele: run commit: the plan file " + commitPlan + " is not among the paths; the tick rides in the item's commit\n"},
		{name: "two boxes ticked", plan: strings.Replace(ticked("add-endpoint"), "- [ ] list-orders", "- [x] list-orders", 1), stderr: flips("add-endpoint, list-orders")},
		{
			after: func(t *testing.T, _ string, _ string) {
				require.NoError(t, os.Remove(filepath.Join(os.Getenv("ELE_HOME"), "config.json")))
			},
			name:   "with run_commits off",
			stderr: "ele: run commit: is off; the user turns it on outside a session: ele config set run_commits true\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			plan := test.plan
			if plan == "" {
				plan = ticked("add-endpoint")
			}
			root, directory := commitTab(t, plan)
			if test.after != nil {
				test.after(t, root, directory)
			}
			args := test.args
			if args == nil {
				args = named
			}
			head := headOf(t, root)
			before, err := ledger.Read(directory)
			require.NoError(t, err)

			stdout, stderr, code := runSplit(t, append([]string{"run", "commit"}, args...)...)

			require.Equal(t, 1, code)
			require.Empty(t, stdout)
			require.True(t, strings.HasPrefix(stderr, test.stderr), stderr)
			require.Equal(t, strings.HasSuffix(test.stderr, "\n"), stderr == test.stderr, stderr)
			require.Equal(t, head, headOf(t, root), "a refused commit commits nothing")
			status, err := exec.Command("git", "-C", root, "status", "--porcelain").Output()
			require.NoError(t, err)
			require.NotContains(t, string(status), "A  ", "and stages nothing")
			after, err := ledger.Read(directory)
			require.NoError(t, err)
			if test.unrecorded {
				require.Equal(t, before, after)
				return
			}
			require.Equal(t, test.spansLines, strings.Count(stderr, "\n") > 1, stderr)
			recorded := after[len(before) : len(after)-1]
			if test.pending {
				require.Len(t, recorded, 1, "git refuses after the commit it was to make is recorded as pending")
				require.Equal(t, ledger.EventCommitPending, recorded[0].Kind)
				recorded = recorded[1:]
			}
			require.Equal(t, before, after[:len(before)])
			require.Empty(t, recorded, "the refusal is recorded for the coordinator, and nothing else")
			refused(t, directory, os.Getenv("ELE_RUN_TAB"), stderr)
		})
	}

	t.Run("with no message", func(t *testing.T) {
		commitTab(t, ticked("add-endpoint"))
		_, stderr, code := runSplit(t, "run", "commit", "--", "endpoint.go", commitPlan)
		require.Equal(t, 2, code)
		require.True(t, strings.HasPrefix(stderr, "ele run commit --message <subject> -- <path>...\n"), stderr)
	})
}

func TestRunCommitTakesAnAlignmentTabsPlanEditWithNoBoxTicked(t *testing.T) {
	const subject = "docs(plan): align the checkout plan"
	aligning := func(t *testing.T, plan string) (string, string) {
		t.Helper()
		root, directory := commitTab(t, plan)
		for _, event := range []ledger.Event{
			{Checkout: root, Item: "align-1", Kind: ledger.EventSpawn, Path: commitPlan, Plan: "gateway/checkout-flow", Tab: "t2", Writes: true},
			{Kind: ledger.EventBind, Session: "s2", Tab: "t2"},
			{Kind: ledger.EventReport, Tab: "t2", Text: "Aligned the plan."},
			{Hash: "abc", Kind: ledger.EventMode, Mode: ledger.ModeAutoPilot},
		} {
			require.NoError(t, ledger.Append(directory, event))
		}
		inRunTab(t, "t2", "s2")
		return root, directory
	}

	t.Run("an edit that ticks nothing", func(t *testing.T) {
		root, directory := aligning(t, strings.Replace(commitPlanOpen, "List the orders\n", "List the orders, newest first\n", 1))

		stdout, stderr, code := runSplit(t, "run", "commit", "--message", subject, "--", commitPlan)

		require.Equal(t, 0, code, stderr)
		require.Equal(t, "Committed "+headOf(t, root)[:7]+" "+subject+".\n", stdout)
		require.Equal(t, []ledger.Commit{{At: runStart, By: ledger.ByRun, SHA: headOf(t, root), Subject: subject}}, foldRun(t, directory).Tab("t2").Commits)
	})

	t.Run("an edit that ticks a box", func(t *testing.T) {
		root, directory := aligning(t, ticked("add-endpoint"))
		head := headOf(t, root)

		_, stderr, code := runSplit(t, "run", "commit", "--message", subject, "--", commitPlan)

		require.Equal(t, 1, code)
		require.Equal(t, "ele: run commit: "+commitPlan+" ticks add-endpoint, and align-1 is in no plan: its commit changes the plan and ticks no box\n", stderr)
		require.Equal(t, head, headOf(t, root))
		refused(t, directory, "t2", stderr)
	})
}

// commitTab is a repository in which run tab t1, bound to s1 and entered, has finished add-endpoint and may commit
// it: endpoint.go is new and the plan file is as given, both recorded by a checkpoint; run_commits is on; the tab
// reported, then asked its commit question, q1; and the user's Commit to it sits in the transcript of the first of
// the run's two coordinators. main.go is changed and staged and notes.txt is new, neither a path of the change. The
// tab's git runs under the block a tab's environment carries.
func commitTab(t *testing.T, plan string) (string, string) {
	t.Helper()
	return commitTabFrom(t, commitPlanOpen, plan)
}

// commitTabFrom is commitTab with the plan file last committed as base.
func commitTabFrom(t *testing.T, base string, plan string) (string, string) {
	t.Helper()
	root := hookRepository(t)
	t.Setenv("HOME", t.TempDir())
	pinRunClock(t)
	for name, value := range map[string]string{
		"GIT_AUTHOR_EMAIL": "t@example.com", "GIT_AUTHOR_NAME": "t", "GIT_COMMITTER_DATE": runStart.Format(time.RFC3339), "GIT_COMMITTER_EMAIL": "t@example.com", "GIT_COMMITTER_NAME": "t",
		"GIT_CONFIG_COUNT": "0", "GIT_CONFIG_GLOBAL": os.DevNull, "GIT_CONFIG_SYSTEM": os.DevNull,
	} {
		t.Setenv(name, value)
	}
	for _, entry := range ledger.GitBlock() {
		name, value, _ := strings.Cut(entry, "=")
		t.Setenv(name, value)
	}
	writeTestFile(t, root, commitPlan, base)
	runGit(t, root, "add", commitPlan)
	runGit(t, root, "commit", "-qm", "docs: plan the checkout")
	directory := seedRun(t, runTestID,
		ledger.Event{Kind: ledger.EventStart, Ref: runRef, Root: root, Spec: specPath},
		ledger.Event{Kind: ledger.EventCoordinator, Session: "coordinator-one"},
		ledger.Event{Kind: ledger.EventCoordinator, Session: "coordinator-two"},
		ledger.Event{Base: headOf(t, root), Checkout: root, Item: "add-endpoint", Kind: ledger.EventSpawn, Path: commitPlan, Peer: "ele-" + runTestID + "-t1", Plan: "gateway/checkout-flow", Tab: "t1", Writes: true},
		ledger.Event{Kind: ledger.EventBind, Session: "s1", Tab: "t1"},
		ledger.Event{Kind: ledger.EventReport, Tab: "t1", Text: "Added the endpoint."},
		ledger.Event{ID: "q1", Kind: ledger.EventQuestion, Options: []ledger.Option{{Label: "Commit (Recommended)"}, {Label: "Hold"}}, Recommended: "Commit (Recommended)", Tab: "t1", Text: "Commit add-endpoint: " + commitSubject + ", with endpoint.go and the plan?"},
	)
	inRunTab(t, "t1", "s1")
	writeTestFile(t, root, "endpoint.go", "package main\n\nfunc endpoint() {}\n")
	writeTestFile(t, root, commitPlan, plan)
	writeTestFile(t, root, "main.go", "package main // edited by another hand\n")
	runGit(t, root, "add", "main.go")
	writeTestFile(t, root, "notes.txt", "not part of the change\n")
	output, code := runCheckpoint(t, "freeze", root, t.TempDir(), "--", "endpoint.go", commitPlan)
	require.Equal(t, 0, code, output)
	output, code = runCheckpoint(t, "record", root)
	require.Equal(t, 0, code, output)
	writeFile(t, filepath.Join(os.Getenv("ELE_HOME"), "config.json"), `{"run_commits": true}`)
	writeTranscript(t, "coordinator-one", pickerLines("toolu_01", commitQuery, "Commit (Recommended)", "2026-12-11T10:05:00.000Z")...)
	writeTranscript(t, "coordinator-two", typedPrompt("go on"))
	return root, directory
}

func gitHook(t *testing.T, root string, name string, script string) {
	t.Helper()
	hook := filepath.Join(root, ".git", "hooks", name)
	writeFile(t, hook, "#!/bin/sh\n"+script)
	require.NoError(t, os.Chmod(hook, 0o755))
}

// refused requires the ledger's last event to be the tab's refused commit, its reason as printed, on one line.
func refused(t *testing.T, directory string, tab string, stderr string) {
	t.Helper()
	events, err := ledger.Read(directory)
	require.NoError(t, err)
	reason := strings.Join(strings.Fields(strings.TrimPrefix(stderr, "ele: ")), " ")
	require.Equal(t, ledger.Event{At: events[len(events)-1].At, Kind: ledger.EventCommitRefused, Tab: tab, Text: reason}, events[len(events)-1])
}

// reportedShort is a tab whose item has a progress line and whose short report comes a minute after the fixture's
// commit question, as for a tab that asked nothing since its report.
func reportedShort(t *testing.T) (string, string) {
	t.Helper()
	root, directory := commitTab(t, strings.Replace(commitPlanOpen, "Add the endpoint\n", "Add the endpoint\n  - as of 2026-12-11: the endpoint answers; staging is next\n", 1))
	require.NoError(t, ledger.Append(directory, ledger.Event{At: runStart.Add(time.Minute), Kind: ledger.EventReport, Short: true, Tab: "t1", Text: "Added the endpoint; staging is next."}))
	return root, directory
}

func ticked(item string) string {
	return strings.Replace(commitPlanOpen, "- [ ] "+item, "- [x] "+item, 1)
}

// tickedAndCommitted commits the tab's tick on the fixture's yes, at 10:06, then checkpoints an alignment fix.
func tickedAndCommitted(t *testing.T) (string, string) {
	t.Helper()
	root, directory := commitTab(t, ticked("add-endpoint"))
	t.Setenv("GIT_COMMITTER_DATE", "2026-12-11T10:06:00Z")
	_, stderr, code := runSplit(t, "run", "commit", "--message", commitSubject, "--", "endpoint.go", commitPlan)
	require.Equal(t, 0, code, stderr)
	recheck(t, root, "endpoint.go", "package endpoint\n\n// Aligned.\n")
	return root, directory
}

// recheck writes the file and records a checkpoint over it, so a next commit of it is covered.
func recheck(t *testing.T, root string, name string, content string) {
	t.Helper()
	writeTestFile(t, root, name, content)
	output, code := runCheckpoint(t, "freeze", root, t.TempDir(), "--", name)
	require.Equal(t, 0, code, output)
	output, code = runCheckpoint(t, "record", root)
	require.Equal(t, 0, code, output)
}
