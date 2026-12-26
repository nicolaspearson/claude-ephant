package main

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
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nicolaspearson/claude-ephant/internal/checkpoint"
	"github.com/nicolaspearson/claude-ephant/internal/datadir"
	ledger "github.com/nicolaspearson/claude-ephant/internal/run"
)

const (
	doneClaim   = "Ready to commit:\n```sh\ngit commit -m \"x\"\n```"
	editMain    = "EDIT:main.go"
	hookSession = "checkpoint-test-session"
	logRecord   = `{"change":{"files":1,"lines":2},"findings":[],"mode":"small","mutations":{"failed":0,"inconclusive":0,"run":0},"notes":{"approved":0,"proposed":0},"rereview":"skipped","scope":"uncommitted"}`
)

func TestCheckpointHooksRecordTheRunningVersion(t *testing.T) {
	data := t.TempDir()
	t.Setenv("ELE_HOME", data)
	t.Chdir(t.TempDir())

	snapshotHook(t)

	recorded, err := os.ReadFile(filepath.Join(data, "hook-versions", hookSession))
	require.NoError(t, err)
	require.Regexp(t, `^\S+\tdevel\n$`, string(recorded))
}

func TestRunCheckpointCheckNamesThePathCap(t *testing.T) {
	root := hookRepository(t)
	for index := range 201 {
		writeTestFile(t, root, fmt.Sprintf("a/%03d.txt", index), "x\n")
	}

	output, code := runCheckpoint(t, "check", root)

	require.Equal(t, 1, code)
	require.Contains(t, output, "has changed paths past the fingerprint's cap: 1")
}

func TestRunCheckpointCIStoresThenPrintsUntilACIFileMoves(t *testing.T) {
	root := hookRepository(t)
	writeTestFile(t, root, "Taskfile.yml", "tasks: {}\n")
	manifest := filepath.Join(t.TempDir(), "manifest.json")
	writeTestFile(t, filepath.Dir(manifest), "manifest.json", `{"checks": [{"command": "task check", "forced": "task check FORCE=1", "kind": "test", "name": "check", "whole_tree": true}], "files": ["Taskfile.yml"]}`)

	output, code := runCheckpoint(t, "ci")
	require.Equal(t, 1, code, output)
	require.Contains(t, output, "re-derive: "+root+" has no CI manifest")
	output, code = runCheckpoint(t, "ci", "--store", manifest)
	require.Equal(t, 0, code, output)
	require.Contains(t, output, "stored: "+root)
	output, code = runCheckpoint(t, "ci")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, "- check (test, reads the whole tree): task check\n  forced: task check FORCE=1\n")
	output, code = runCheckpoint(t, "ci", "--refresh")
	require.Equal(t, 1, code, output)
	require.Contains(t, output, "re-derive: --refresh given")

	writeTestFile(t, root, "Taskfile.yml", "tasks: {check: {}}\n")
	output, code = runCheckpoint(t, "ci")
	require.Equal(t, 1, code, output)
	require.Contains(t, output, "re-derive: Taskfile.yml moved")
	output, code = runCheckpoint(t, "gate-run", root, t.TempDir())
	require.Equal(t, 2, code, output)
	require.Contains(t, output, "Taskfile.yml moved since the CI manifest was stored")
}

func TestRunCheckpointClearedListsTheLinesInItsWindow(t *testing.T) {
	t.Setenv("ELE_HOME", t.TempDir())
	output, code := runCheckpoint(t, "cleared")
	require.Equal(t, 0, code, output)
	require.Equal(t, "No cleared lines logged in the range.\n", output, "a data directory with no log lists none")
	path, err := datadir.LogPath(datadir.GateClearedLog)
	require.NoError(t, err)
	for _, record := range []struct {
		at      string
		cleared checkpoint.Cleared
	}{
		{at: "2026-01-01 23:59:00", cleared: checkpoint.Cleared{Causes: []string{"negation"}, Line: "before the window", Root: "/w/alpha", Session: "s0"}},
		{at: "2026-01-02 09:30:00", cleared: checkpoint.Cleared{Causes: []string{"conditional", "negation"}, Line: "first in the window", Root: "/w/alpha", Session: "s1"}},
		{at: "2026-01-03 10:00:00", cleared: checkpoint.Cleared{Causes: []string{"quote"}, Line: "another project's", Root: "/w/beta-repo", Session: "s2"}},
		{at: "2026-01-04 00:00:00", cleared: checkpoint.Cleared{Causes: []string{"status"}, Line: "at the window's end", Root: "/w/alpha", Session: "s3"}},
	} {
		at, parseErr := time.ParseInLocation(time.DateTime, record.at, time.Local)
		require.NoError(t, parseErr)
		require.NoError(t, checkpoint.AppendCleared(path, []checkpoint.Cleared{record.cleared}, at))
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o600)
	require.NoError(t, err)
	_, err = file.WriteString("{\"causes\":[\"quote\"],\"date\":\"x\",\"line\":\"bad date\",\"root\":\"/w/alpha\"}\n{\"line\": \"cut short\n")
	require.NoError(t, errors.Join(err, file.Close()))

	output, code = runCheckpoint(t, "cleared", "--since", "2026-01-02", "--until", "2026-01-04")
	require.Equal(t, 0, code, output)
	require.Equal(t, "2026-01-02 09:30  alpha      s1  conditional,negation  first in the window\n2026-01-03 10:00  beta-repo  s2  quote                 another project's\n", output)
	output, code = runCheckpoint(t, "cleared", "--since", "2026-01-02", "--until", "2026-01-04", "--project", "beta-repo")
	require.Equal(t, 0, code, output)
	require.Equal(t, "2026-01-03 10:00  beta-repo  s2  quote  another project's\n", output)
	output, code = runCheckpoint(t, "cleared", "--since", "2026-01-05", "--until", "2026-01-06")
	require.Equal(t, 0, code, output)
	require.Equal(t, "No cleared lines logged in the range.\n", output)
	now := time.Now()
	require.NoError(t, checkpoint.AppendCleared(path, []checkpoint.Cleared{{Causes: []string{"quote"}, Line: "past 30 days", Root: "/w/alpha", Session: "s4"}}, now.AddDate(0, 0, -31)))
	require.NoError(t, checkpoint.AppendCleared(path, []checkpoint.Cleared{{Causes: []string{"quote"}, Line: "today", Root: "/w/alpha", Session: "s5"}}, now))
	output, code = runCheckpoint(t, "cleared")
	require.Equal(t, 0, code, output)
	require.Equal(t, now.Format("2006-01-02 15:04")+"  alpha  s5  quote  today\n", output)
}

func TestRunCheckpointDensityMeasuresTheWholeRepositoryFromASubdirectory(t *testing.T) {
	root, _ := checkpointRepository(t)
	require.NoError(t, os.WriteFile(filepath.Join(root, "main.go"), []byte("x := 1\n"), 0o600))
	added, err := exec.Command("git", "-C", root, "add", "main.go").CombinedOutput()
	require.NoError(t, err, string(added))

	output, code := runCheckpointDensity(t, filepath.Join(root, "sub"))

	require.Equal(t, 0, code, output)
	require.True(t, strings.HasPrefix(output, "file "), output)
	require.Contains(t, output, "\nmain.go ")
}

func TestRunCheckpointDensityRefusesOutsideARepositoryAndAnUnknownRef(t *testing.T) {
	root, _ := checkpointRepository(t)
	t.Chdir(t.TempDir())

	output, code := runCheckpointDensity(t)
	require.Equal(t, 2, code)
	require.Equal(t, "ele: the working directory is not inside a git repository\n", output)

	output, code = runCheckpointDensity(t, "--ref", "nowhere", root)
	require.Equal(t, 1, code)
	require.True(t, strings.HasPrefix(output, "ele: git "), output)
	require.Contains(t, output, "unknown revision")
}

func TestRunCheckpointGateBlocksADoneClaimOverThisTurnsEditsWithNoCheckpoint(t *testing.T) {
	for name, test := range map[string]struct {
		block      bool
		transcript []string
	}{
		"bug-fix prose that only looks like labels":           {block: true, transcript: []string{"PROMPT:go", editMain, "Fixed the off-by-one bug — loop stops at len. Trimmed a stale comment — it named the old function. Ready to commit."}},
		"bugs and prose reviewer labels":                      {transcript: []string{"PROMPT:go", editMain, "**Bugs reviewer:** two fixed. **Prose reviewer:** one comment cut. Ready to commit."}},
		"changes left in the working tree":                    {block: true, transcript: []string{"PROMPT:go", editMain, "Ready for review; changes left in the working tree."}},
		"checkpoint skill invoked in an earlier turn":         {block: true, transcript: []string{"PROMPT:earlier", "SKILL:checkpoint", "**Quality — ran.** **Prose — ran.**", "PROMPT:now", editMain, "Changed one more thing. Ready to commit."}},
		"checkpoint skill invoked this turn":                  {transcript: []string{"PROMPT:go", editMain, "SKILL:checkpoint", "Done. Ready to commit."}},
		"claimed done early, ended mid-task":                  {transcript: []string{"PROMPT:go", editMain, "Ready to commit.", "SKILL:none", "Found one more case; fixing it next turn."}},
		"claimed done, nothing reported":                      {block: true, transcript: []string{"PROMPT:go", editMain, doneClaim}},
		"commit message naming what is left":                  {block: true, transcript: []string{"PROMPT:go", editMain, "Here:\n```sh\ngit commit -m \"parser: two steps are left\"\n```"}},
		"commit offered after a step":                         {transcript: []string{"PROMPT:go", editMain, "After your run passes you can commit:\n```sh\ngit commit -m \"x\"\n```"}},
		"commit offered for later":                            {transcript: []string{"PROMPT:go", editMain, "Once the suite passes, you can commit:\n```sh\ngit commit -m \"x\"\n```"}},
		"commit offered now, mid-item":                        {block: true, transcript: []string{"PROMPT:go", editMain, "Still waiting on your run. To commit the progress lines now:\n```sh\ngit commit -m \"x\"\n```"}},
		"commit offered when the review lands":                {transcript: []string{"PROMPT:go", editMain, "When the review lands, you can then commit:\n```sh\ngit commit -m \"x\"\n```"}},
		"diff hunk before the done claim":                     {block: true, transcript: []string{"PROMPT:go", editMain, "Here:\n```diff\n@@ -1 +1 @@\n-old\n+new\n```\nReady to commit."}},
		"edit, ends on a question":                            {transcript: []string{"PROMPT:go", editMain, "Added the seed. Want me to add the second variant too?"}},
		"ele:checkpoint skill invoked this turn":              {transcript: []string{"PROMPT:go", editMain, "SKILL:ele:checkpoint", "Done. Ready to commit."}},
		"em-dash pass labels":                                 {transcript: []string{"PROMPT:go", editMain, "**Quality — ran now.** **Prose — ran now, two trims.** Ready to commit."}},
		"nothing left to do":                                  {block: true, transcript: []string{"PROMPT:go", editMain, "All done, nothing left to do."}},
		"progress count":                                      {transcript: []string{"PROMPT:go", editMain, "The parser step is now done; two are left."}},
		"progress count of what is still to do":               {transcript: []string{"PROMPT:go", editMain, "The parser step is now done, with the writer still to do."}},
		"progress count of what remains":                      {transcript: []string{"PROMPT:go", editMain, "The parser step is now done; three more remain."}},
		"progress phrase with nothing left":                   {block: true, transcript: []string{"PROMPT:go", editMain, "The parser step is now done."}},
		"prose named but no quality pass":                     {block: true, transcript: []string{"PROMPT:go", editMain, "**Prose — ran now, two trims.** Ready to commit."}},
		"quality named but no prose pass":                     {block: true, transcript: []string{"PROMPT:go", editMain, "# Quality review of the diff. Ready to commit."}},
		"quality review and comment audit":                    {transcript: []string{"PROMPT:go", editMain, "**Quality review — partial credit.** **Comment audit — stale.** Ready to commit."}},
		"the prompt asked for the passes, the reply ran none": {block: true, transcript: []string{"PROMPT:please\ndo a quality review and a prose audit", editMain, "Edited the file. Ready to commit."}},
		"user typed /checkpoint":                              {transcript: []string{"PROMPT:<command-message>checkpoint</command-message>\n<command-name>/checkpoint</command-name>", editMain, doneClaim}},
		"user typed /ele:checkpoint":                          {transcript: []string{"PROMPT:/ele:checkpoint", editMain, doneClaim}},
		"work not claimed done":                               {transcript: nil},
	} {
		t.Run(name, func(t *testing.T) {
			root := hookRepository(t)
			snapshotHook(t)
			dirty(t, root)

			output := gateHook(t, transcriptFile(t, test.transcript...), false)

			require.Equal(t, test.block, strings.Contains(output, `"hookSpecificOutput"`), output)
		})
	}
}

func TestRunCheckpointGateFollowsTheRunTheRecordAndTheOptout(t *testing.T) {
	root := hookRepository(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", hookSession)
	done := transcriptFile(t, "PROMPT:go", editMain, "EDIT:deck/one.md", doneClaim)
	turn := func(change func()) string {
		snapshotHook(t)
		change()
		return gateHook(t, done, false)
	}
	freeze := func() {
		_, code := runCheckpoint(t, "freeze", root, t.TempDir(), "--", "main.go")
		require.Equal(t, 0, code)
	}

	require.Empty(t, turn(func() { dirty(t, root); freeze() }), "frozen, not recorded")
	_, code := runCheckpoint(t, "record", root)
	require.Equal(t, 0, code)
	require.Empty(t, turn(func() {}), "reviewed state, skill call out of view")
	require.Contains(t, turn(func() { dirty(t, root) }), `"hookSpecificOutput"`, "record closed the run")

	run, err := checkpoint.RunFile(context.Background(), root, hookSession)
	require.NoError(t, err)
	require.Contains(t, turn(func() {
		dirty(t, root)
		freeze()
		old := time.Now().Add(-3 * time.Hour)
		require.NoError(t, os.Chtimes(run+".open", old, old))
	}), `"hookSpecificOutput"`, "open marker abandoned hours ago")
	require.Contains(t, turn(func() {
		dirty(t, root)
		freeze()
		output, closed := runCheckpoint(t, "close", root)
		require.Equal(t, 0, closed)
		require.Equal(t, "closed: "+root+"\n", output)
	}), `"hookSpecificOutput"`, "close ended the run")
	again, closedAgain := runCheckpoint(t, "close", root)
	require.Equal(t, 0, closedAgain)
	require.Equal(t, "closed: "+root+", no run was open\n", again)
	require.Contains(t, turn(func() {
		dirty(t, root)
		t.Setenv("CLAUDE_CODE_SESSION_ID", "another-session")
		freeze()
		t.Setenv("CLAUDE_CODE_SESSION_ID", hookSession)
	}), `"hookSpecificOutput"`, "another session's run is open")

	require.NoError(t, os.MkdirAll(filepath.Join(root, "deck"), 0o700))
	output, code := runCheckpoint(t, "optout", root, "deck/*")
	require.Equal(t, 0, code, output)
	require.Equal(t, "opted out for this session: deck/*\n", output)
	runGit(t, root, "checkout", "-q", "--", ".")
	require.Empty(t, turn(func() { writeTestFile(t, root, "deck/one.md", "slide\n") }), "every moved path exempted")
	require.Contains(t, turn(func() { writeTestFile(t, root, "deck/one.md", "slide 2\n"); dirty(t, root) }), `"hookSpecificOutput"`, "a moved path outside the exemption")
}

func TestRunCheckpointGateLeavesAWritingTabsPathsToTheTab(t *testing.T) {
	overturn := "BASH:ele run overturn q1 no after all"
	bashWork, both := []string{"PROMPT:go", overturn, doneClaim}, "Changed: main.go theirs.go\n"
	longTurn := append(append([]string{"PROMPT:go", overturn}, slices.Repeat([]string{"Reading."}, 400)...), doneClaim)
	tests := []struct {
		block       string
		coordinator string
		entries     []string
		gone        bool
		name        string
		reads       bool
	}{
		{block: both, coordinator: "another-session", entries: bashWork, name: "Bash work beside another coordinator's writing tab"},
		{block: both, entries: bashWork, name: "a coordinator's Bash work beside a tab that only reads", reads: true},
		{entries: bashWork, name: "a coordinator's Bash work beside its writing tab"},
		{block: both, entries: bashWork, gone: true, name: "a coordinator's Bash work once its tab is gone"},
		{block: "Changed: main.go\n", entries: []string{"PROMPT:go", editMain, doneClaim}, name: "a coordinator's own edit beside its writing tab"},
		{entries: longTurn, name: "a coordinator's turn past the transcript's tail beside its writing tab"},
		{block: both, entries: longTurn, gone: true, name: "a coordinator's turn past the transcript's tail once its tab is gone"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := hookRepository(t)
			events := []ledger.Event{
				{Kind: ledger.EventStart, Ref: runRef, Root: root, Spec: specPath},
				{Kind: ledger.EventCoordinator, Session: cmp.Or(test.coordinator, hookSession)},
				{Checkout: root, Kind: ledger.EventSpawn, Tab: "t1", Writes: !test.reads},
			}
			if test.gone {
				events = append(events, ledger.Event{Kind: ledger.EventGone, Reason: "other", Tab: "t1"})
			}
			seedRun(t, runTestID, events...)
			snapshotHook(t)
			dirty(t, root)
			writeTestFile(t, root, "theirs.go", "package main\n")

			output := gateHook(t, transcriptFile(t, test.entries...), false)

			if test.block == "" {
				require.Empty(t, output)
				return
			}
			var block stopOutput
			require.NoError(t, json.Unmarshal([]byte(output), &block), output)
			require.Contains(t, block.HookSpecificOutput.AdditionalContext, test.block)
		})
	}
}

func TestRunCheckpointGateNamesTheLineItReadAsAClaim(t *testing.T) {
	const secret = "ghp_abcdefghijklmnopqrstuvwxyz0123456789AB"
	long := "Token " + secret + " is set, " + strings.Repeat("x", 300) + " ready to commit."
	for name, test := range map[string]struct {
		claim string
		reply string
	}{
		"commit claim names its first git commit line": {
			claim: `git commit -m "a"`,
			reply: "Commit with:\n```sh\ngit commit -m \"a\"\n```\nor\n```sh\ngit commit -m \"b\"\n```",
		},
		"done phrase below a git commit line": {claim: "Ready to commit.", reply: "```sh\ngit commit -m \"a\"\n```\nReady to commit."},
		"long line with a secret":             {claim: string([]rune("Token [redacted:github] is set, " + strings.Repeat("x", 300))[:300]) + "…", reply: long},
	} {
		t.Run(name, func(t *testing.T) {
			root := hookRepository(t)
			snapshotHook(t)
			dirty(t, root)

			output := gateHook(t, transcriptFile(t, "PROMPT:go", editMain, test.reply), false)

			var block stopOutput
			require.NoError(t, json.Unmarshal([]byte(output), &block), output)
			require.Contains(t, block.HookSpecificOutput.AdditionalContext, "\n\nChanged: main.go\n\nClaim: "+test.claim+"\n\nThe `ele:checkpoint` skill")
			require.NotContains(t, block.HookSpecificOutput.AdditionalContext, secret)
		})
	}
}

func TestRunCheckpointGateNamesWhatMovedAndLogsTheBlock(t *testing.T) {
	root := hookRepository(t)
	snapshotHook(t)
	require.NoError(t, os.WriteFile(filepath.Join(root, "coverage.out"), []byte("coverage\n"), 0o600))
	dirty(t, root)

	output := gateHook(t, transcriptFile(t, "PROMPT:go", "EDIT:coverage.out", editMain, doneClaim), false)

	var block stopOutput
	require.NoError(t, json.Unmarshal([]byte(output), &block), output)
	require.Equal(t, "Stop", block.HookSpecificOutput.HookEventName)
	require.Contains(t, block.HookSpecificOutput.AdditionalContext, "no checkpoint was reported.\n\nChanged: coverage.out main.go\n\nClaim: Ready to commit:\n\n")
	require.Contains(t, block.HookSpecificOutput.AdditionalContext, "The `ele:checkpoint` skill reviews work before it is reported done.")
	require.Contains(t, block.HookSpecificOutput.AdditionalContext, "`ele checkpoint optout '"+root+"' \"<glob>\" ...`")
	logged, err := os.ReadFile(os.Getenv("HOOK_LOG"))
	require.NoError(t, err)
	fields := strings.Split(strings.TrimSuffix(string(logged), "\n"), "\t")
	require.Equal(t, []string{"quality", "block", "checkpoint", filepath.Base(root), filepath.Base(os.Getenv("PWD"))}, fields[1:])
}

func TestRunCheckpointGateOffClearsTheBaselineAndABrokenConfigKeepsItOn(t *testing.T) {
	root := hookRepository(t)
	stateFile, err := checkpoint.StateFile(hookSession, root)
	require.NoError(t, err)
	done := transcriptFile(t, "PROMPT:go", editMain, doneClaim)

	snapshotHook(t)
	dirty(t, root)
	setGate(t, "false")
	require.Empty(t, gateHook(t, done, false))
	require.NoFileExists(t, stateFile)

	setGate(t, "")
	snapshotHook(t)
	setGate(t, "false")
	snapshotHook(t)
	require.NoFileExists(t, stateFile, "the snapshot clears a baseline while the gate is off")
	setGate(t, "")
	dirty(t, root)
	require.Empty(t, gateHook(t, done, false), "no baseline from while the gate was off")

	require.NoError(t, os.WriteFile(filepath.Join(os.Getenv("ELE_HOME"), "config.json"), []byte(`{"checkpoint_gate": fals`), 0o600))
	snapshotHook(t)
	dirty(t, root)
	require.Contains(t, gateHook(t, done, false), `"hookSpecificOutput"`)
}

func TestRunCheckpointGatePassesTurnsThatAreNotCheckpoints(t *testing.T) {
	for name, setup := range map[string]func(t *testing.T, root string) bool{
		"clean tree": func(t *testing.T, root string) bool {
			snapshotHook(t)
			return false
		},
		"dirty before the turn, unchanged during it": func(t *testing.T, root string) bool {
			dirty(t, root)
			snapshotHook(t)
			return false
		},
		"no baseline: dirt predates the session": func(t *testing.T, root string) bool {
			dirty(t, root)
			return false
		},
		"stop hook already fired": func(t *testing.T, root string) bool {
			snapshotHook(t)
			dirty(t, root)
			return true
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := hookRepository(t)
			stopHookActive := setup(t, root)

			require.Empty(t, gateHook(t, transcriptFile(t, "PROMPT:go", editMain, doneClaim), stopHookActive))
		})
	}
	t.Run("outside a repository", func(t *testing.T) {
		hookRepository(t)
		t.Chdir(t.TempDir())
		require.Empty(t, gateHook(t, transcriptFile(t, "PROMPT:go", editMain, doneClaim), false))
	})
}

func TestRunCheckpointGateReadsAnOmpTranscript(t *testing.T) {
	const edit = `{"type":"toolCall","id":"t1","name":"edit","arguments":{"input":"[main.go#1A2B]\nPUT 1.=1:\n+x"}}`
	line := func(id string, body string) string {
		return `{"id":"` + id + `","parentId":null,"timestamp":"2026-12-08T12:06:00.000Z",` + body + `}`
	}
	for name, test := range map[string]struct {
		block bool
		calls string
		typed bool
	}{
		"checkpoint skill read":     {calls: `{"type":"toolCall","id":"t0","name":"read","arguments":{"path":"skill://checkpoint"}},` + edit},
		"edit claimed done":         {block: true, calls: edit},
		"edit through apply_patch":  {block: true, calls: `{"type":"toolCall","id":"t0","name":"apply_patch","arguments":{"input":"*** Update File: main.go"}}`},
		"read of another skill too": {block: true, calls: `{"type":"toolCall","id":"t0","name":"read","arguments":{"path":"skill://recall"}},` + edit},
		"typed /skill:checkpoint":   {calls: edit, typed: true},
	} {
		t.Run(name, func(t *testing.T) {
			root := hookRepository(t)
			snapshotHook(t)
			dirty(t, root)
			lines := []string{
				`{"type":"title","v":1,"title":"","pad":"  "}`,
				`{"type":"session","version":3,"id":"01a2558b-377c-72e5-86d4-d4037dbab236","timestamp":"2026-12-08T12:05:16.796Z","cwd":"` + root + `"}`,
				line("a1", `"type":"message","message":{"role":"user","content":[{"type":"text","text":"go"}],"attribution":"user"}`),
			}
			if test.typed {
				lines = append(lines, line("a2", `"type":"custom_message","customType":"skill-prompt","content":"# Checkpoint","display":true,"attribution":"user","details":{"name":"checkpoint"}`))
			}
			lines = append(lines,
				line("a3", `"type":"message","message":{"role":"assistant","content":[`+test.calls+`]}`),
				line("a4", `"type":"custom","customType":"tool_execution_start"`),
				line("a5", `"type":"message","message":{"role":"assistant","content":[{"type":"text","text":"All done."}]}`),
			)
			path := filepath.Join(t.TempDir(), "omp.jsonl")
			require.NoError(t, os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o600))

			output := gateHook(t, path, false)

			require.Equal(t, test.block, strings.Contains(output, `"hookSpecificOutput"`), output)
			if test.block {
				require.Contains(t, output, `Changed: main.go`)
			}
		})
	}
}

func TestRunCheckpointGateReadsTheReplyTheTranscriptHasNotYetWritten(t *testing.T) {
	for name, test := range map[string]struct {
		block      bool
		reply      string
		transcript []string
	}{
		"no reply in the input, the transcript claiming done":            {block: true, transcript: []string{"PROMPT:go", editMain, doneClaim}},
		"reply claiming done, no transcript read":                        {reply: doneClaim},
		"reply claiming done, the transcript ending at the edit":         {block: true, reply: doneClaim, transcript: []string{"PROMPT:go", editMain}},
		"reply naming work left, the transcript claiming done":           {reply: "The parser step is now done; two are left.", transcript: []string{"PROMPT:go", editMain, doneClaim}},
		"reply of whitespace, the transcript claiming done":              {block: true, reply: " \n", transcript: []string{"PROMPT:go", editMain, doneClaim}},
		"reply reporting both passes, the transcript ending at the edit": {reply: "**Quality — ran.** **Prose — ran.** Ready to commit.", transcript: []string{"PROMPT:go", "All done.", editMain}},
	} {
		t.Run(name, func(t *testing.T) {
			root := hookRepository(t)
			snapshotHook(t)
			dirty(t, root)

			output := gateHookReplying(t, transcriptFile(t, test.transcript...), test.reply)

			require.Equal(t, test.block, strings.Contains(output, `"hookSpecificOutput"`), output)
		})
	}
}

func TestRunCheckpointGateRecordsTheLinesARuleClearedOnlyInAReplyItPasses(t *testing.T) {
	const secret = "ghp_abcdefghijklmnopqrstuvwxyz0123456789AB"
	long := "Token " + secret + " is set, " + strings.Repeat("x", 300) + " so tell me when that's done, and when it's ready to commit."
	both := "It isn't ready to commit; tell me when that's done."
	for name, test := range map[string]struct {
		cleared []checkpoint.Cleared
		reply   string
	}{
		"blocked reply leaves no record": {reply: both + "\nReady to commit."},
		"passed reply records each cleared line with its causes": {
			cleared: []checkpoint.Cleared{
				{Causes: []string{"conditional", "negation"}, Line: both},
				{Causes: []string{"conditional"}, Line: string([]rune("Token [redacted:github] is set, " + strings.Repeat("x", 300))[:300]) + "…"},
			},
			reply: both + "\nThe rename is next.\n" + long,
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := hookRepository(t)
			snapshotHook(t)
			dirty(t, root)
			before := time.Now().UTC().Truncate(time.Second)

			output := gateHook(t, transcriptFile(t, "PROMPT:go", editMain, test.reply), false)

			require.Equal(t, test.cleared != nil, output == "", output)
			path, err := datadir.LogPath(datadir.GateClearedLog)
			require.NoError(t, err)
			content, err := os.ReadFile(path)
			if test.cleared == nil {
				require.ErrorIs(t, err, fs.ErrNotExist)
				return
			}
			require.NoError(t, err)
			require.NotContains(t, string(content), secret)
			for want, file := range map[os.FileMode]string{0o600: path, 0o700: filepath.Dir(path)} {
				info, statErr := os.Stat(file)
				require.NoError(t, statErr)
				require.Equal(t, want, info.Mode().Perm(), file)
			}
			var records []checkpoint.Cleared
			for line := range strings.Lines(string(content)) {
				var record checkpoint.Cleared
				require.NoError(t, json.Unmarshal([]byte(line), &record))
				date, parseErr := time.Parse(time.RFC3339, record.Date)
				require.NoError(t, parseErr)
				require.False(t, date.Before(before), record.Date)
				require.Equal(t, root, record.Root)
				require.Equal(t, hookSession, record.Session)
				records = append(records, checkpoint.Cleared{Causes: record.Causes, Line: record.Line})
			}
			require.Equal(t, test.cleared, records)
		})
	}
}

func TestRunCheckpointGateRunReadsAPlanFileAloneWithItsWarning(t *testing.T) {
	root := hookRepository(t)
	writeTestFile(t, root, ".documentation/plans/p.md", "---\nkind: plan\ncreated: 2026-12-01\n---\n\n# P\n\n## Why\n\nw\n\n## Actions\n\n- [ ] Unnamed\n  done when it is\n- [ ] Close\n")
	manifest := filepath.Join(t.TempDir(), "manifest.json")
	writeTestFile(t, filepath.Dir(manifest), "manifest.json", `{"checks": [
		{"command": "echo docs ran", "forced": "echo docs ran", "kind": "lint", "name": "docs", "reads": [".documentation/"]},
		{"command": "echo go ran", "forced": "echo go ran", "kind": "test", "name": "go", "reads": ["*.go"]},
		{"command": "echo tree ran", "forced": "echo tree ran", "kind": "lint", "name": "tree", "whole_tree": true}]}`)
	_, code := runCheckpoint(t, "ci", "--store", manifest)
	require.Equal(t, 0, code)
	scratchpad := t.TempDir()
	writeTestFile(t, scratchpad, "gate.log", "an earlier gate\n")

	output, code := runCheckpoint(t, "gate-run", root, scratchpad, "--reads", filepath.Join(root, ".documentation/plans/p.md"), "--plan", ".documentation/plans/p.md")

	require.Equal(t, 0, code, output)
	log, err := os.ReadFile(filepath.Join(scratchpad, "gate.log"))
	require.NoError(t, err)
	require.Regexp(t, `^== round: docs, ele plan check \.documentation/plans/p\.md\n== docs: echo docs ran\ndocs ran\n== docs exit 0\n== ele plan check \.documentation/plans/p\.md\nPlan \.documentation/plans/p\.md: \d+ warnings?\.\n- `, string(log))
	require.NotContains(t, string(log), "go ran")
	require.NotContains(t, string(log), "tree ran")
	require.True(t, strings.HasSuffix(string(log), "gate exit 0\n"), string(log))
	require.Contains(t, output, "run docs: echo docs ran\n")

	output, code = runCheckpoint(t, "gate-run", root, scratchpad, "--only", "missing")
	require.Equal(t, 2, code, output)
	require.Contains(t, output, `no check "missing"`)
	output, code = runCheckpoint(t, "gate-run", root, scratchpad, "--reads", "../outside.md")
	require.Equal(t, 2, code, output)
	require.Contains(t, output, "outside the project")
}

func TestRunCheckpointGateSeesAnEditPastThePathCap(t *testing.T) {
	root := hookRepository(t)
	for index := range 200 {
		writeTestFile(t, root, fmt.Sprintf("a/%03d.txt", index), "x\n")
	}
	snapshotHook(t)
	dirty(t, root)

	output := gateHook(t, transcriptFile(t, "PROMPT:go", editMain, doneClaim), false)

	require.Contains(t, output, `"hookSpecificOutput"`, "main.go sorts past the cap, so no hash of it moved")
	require.Contains(t, output, "Changed: main.go")

	snapshotHook(t)
	dirty(t, root)
	output = gateHook(t, transcriptFile(t, "PROMPT:go", "BASH:echo x > main.go", doneClaim), false)
	require.Contains(t, output, "Changed: (Bash writes past the 200-path cap)", "a Bash write names no path to weigh")
}

func TestRunCheckpointGateWeighsOnlyWhatThisTurnWrote(t *testing.T) {
	for name, test := range map[string]struct {
		block   string
		entries []string
	}{
		"a Bash grep for a skill call is not one":                  {block: "Changed: main.go\n", entries: []string{"PROMPT:go", editMain, "BASH:grep -rn 'command-name>/ele:checkpoint' .", doneClaim}},
		"another session's file, the turn edited a file not moved": {entries: []string{"PROMPT:go", "EDIT:other.go", doneClaim}},
		"another session's file, the turn edited nothing":          {entries: []string{"PROMPT:go", doneClaim}},
		"another session's file, the turn only read through Bash":  {entries: []string{"PROMPT:go", "BASH:git status --short; git diff", doneClaim}},
		"the turn wrote through Bash beside an edit elsewhere":     {block: "Changed: main.go theirs.go\n", entries: []string{"PROMPT:go", "EDIT:/elsewhere/brief.md", "BASH:sed -i '' 's/a/b/' main.go", doneClaim}},
		"the turn wrote through Bash, naming no path":              {block: "Changed: main.go theirs.go\n", entries: []string{"PROMPT:go", "BASH:sed -i '' 's/a/b/' main.go", doneClaim}},
		"the turn's NotebookEdit beside another session's file":    {block: "Changed: main.go\n", entries: []string{"PROMPT:go", "NOTEBOOK:main.go", doneClaim}},
		"the turn's Write beside another session's file":           {block: "Changed: main.go\n", entries: []string{"PROMPT:go", "WRITE:main.go", doneClaim}},
		"the turn's edit beside another session's file":            {block: "Changed: main.go\n", entries: []string{"PROMPT:go", editMain, doneClaim}},
		"the turn's start past the transcript's tail":              {block: "Changed: main.go theirs.go\n", entries: append(append([]string{"PROMPT:go", editMain}, slices.Repeat([]string{"Reading."}, 400)...), doneClaim)},
	} {
		t.Run(name, func(t *testing.T) {
			root := hookRepository(t)
			snapshotHook(t)
			dirty(t, root)
			writeTestFile(t, root, "theirs.go", "package main\n")

			output := gateHook(t, transcriptFile(t, test.entries...), false)

			if test.block == "" {
				require.Empty(t, output)
				return
			}
			var block stopOutput
			require.NoError(t, json.Unmarshal([]byte(output), &block), output)
			require.Contains(t, block.HookSpecificOutput.AdditionalContext, test.block)
		})
	}
	t.Run("ele's data directory inside the repository", func(t *testing.T) {
		root := hookRepository(t)
		t.Setenv("ELE_HOME", filepath.Join(root, ".ele"))
		snapshotHook(t)
		writeTestFile(t, root, ".ele/notes/note.md", "kept\n")

		require.Empty(t, gateHook(t, transcriptFile(t, "PROMPT:go", "BASH:ele remember --kind decision x", doneClaim), false))

		snapshotHook(t)
		dirty(t, root)
		writeTestFile(t, root, ".ele/notes/other.md", "kept\n")
		writeTestFile(t, root, ".ele-other/x.md", "theirs\n")
		var block stopOutput
		output := gateHook(t, transcriptFile(t, "PROMPT:go", "BASH:sed -i '' 's/a/b/' main.go", doneClaim), false)
		require.NoError(t, json.Unmarshal([]byte(output), &block), output)
		require.Contains(t, block.HookSpecificOutput.AdditionalContext, "Changed: .ele-other/x.md main.go\n")

		for index := range 250 {
			writeTestFile(t, root, ".ele/notes/"+strconv.Itoa(index)+".md", "kept\n")
		}
		snapshotHook(t)
		dirty(t, root)
		output = gateHook(t, transcriptFile(t, "PROMPT:go", editMain, doneClaim), false)
		require.NoError(t, json.Unmarshal([]byte(output), &block), output)
		require.Contains(t, block.HookSpecificOutput.AdditionalContext, "Changed: main.go\n")
	})
	t.Run("the turn's own files recorded while another session's are dirty", func(t *testing.T) {
		root := hookRepository(t)
		t.Setenv("CLAUDE_CODE_SESSION_ID", hookSession)
		snapshotHook(t)
		dirty(t, root)
		_, code := runCheckpoint(t, "freeze", root, t.TempDir(), "--", "main.go")
		require.Equal(t, 0, code)
		_, code = runCheckpoint(t, "record", root)
		require.Equal(t, 0, code)
		writeTestFile(t, root, "theirs.go", "package main\n")

		require.Empty(t, gateHook(t, transcriptFile(t, "PROMPT:go", editMain, doneClaim), false))
	})
	t.Run("the turn reverted a recorded file", func(t *testing.T) {
		root := hookRepository(t)
		t.Setenv("CLAUDE_CODE_SESSION_ID", hookSession)
		dirty(t, root)
		_, code := runCheckpoint(t, "freeze", root, t.TempDir(), "--", "main.go")
		require.Equal(t, 0, code)
		_, code = runCheckpoint(t, "record", root)
		require.Equal(t, 0, code)
		snapshotHook(t)
		runGit(t, root, "checkout", "-q", "--", "main.go")

		require.Empty(t, gateHook(t, transcriptFile(t, "PROMPT:go", editMain, doneClaim), false))
	})
	t.Run("the turn's own files recorded, then another session records its own", func(t *testing.T) {
		root := hookRepository(t)
		t.Setenv("CLAUDE_CODE_SESSION_ID", hookSession)
		snapshotHook(t)
		dirty(t, root)
		_, code := runCheckpoint(t, "freeze", root, t.TempDir(), "--", "main.go")
		require.Equal(t, 0, code)
		_, code = runCheckpoint(t, "record", root)
		require.Equal(t, 0, code)
		writeTestFile(t, root, "theirs.go", "package main\n")
		t.Setenv("CLAUDE_CODE_SESSION_ID", "another-session")
		_, code = runCheckpoint(t, "freeze", root, t.TempDir(), "--", "theirs.go")
		require.Equal(t, 0, code)
		_, code = runCheckpoint(t, "record", root)
		require.Equal(t, 0, code)
		t.Setenv("CLAUDE_CODE_SESSION_ID", hookSession)

		require.Empty(t, gateHook(t, transcriptFile(t, "PROMPT:go", editMain, doneClaim), false))
	})

	// Another session's edited list is written by a gate run as that session, as its own Stop hook would.
	const other = "another-session"
	bashTurn := []string{"PROMPT:go", "BASH:sed -i '' 's/a/b/' main.go", doneClaim}
	tailCut := append(append([]string{"PROMPT:go", editMain}, slices.Repeat([]string{"Reading."}, 400)...), doneClaim)
	theirs := func(t *testing.T, root string, stopHookActive bool, entries ...string) string {
		t.Helper()
		if len(entries) == 0 {
			entries = []string{"PROMPT:go", "EDIT:theirs.go", "Editing."}
		}
		writeTestFile(t, root, "theirs.go", "package main\n")
		transcript := transcriptFile(t, entries...)
		require.Empty(t, gateHookAs(t, other, transcript, stopHookActive))
		return transcript
	}
	blocks := func(t *testing.T, output string, changed string) {
		t.Helper()
		var block stopOutput
		require.NoError(t, json.Unmarshal([]byte(output), &block), output)
		require.Contains(t, block.HookSpecificOutput.AdditionalContext, "Changed: "+changed+"\n")
	}
	t.Run("another session's listed file beside a Bash write", func(t *testing.T) {
		root := hookRepository(t)
		snapshotHook(t)
		dirty(t, root)
		theirs(t, root, false)

		blocks(t, gateHook(t, transcriptFile(t, bashTurn...), false), "main.go")
	})
	t.Run("only another session's listed file moved", func(t *testing.T) {
		root := hookRepository(t)
		snapshotHook(t)
		theirs(t, root, false)

		require.Empty(t, gateHook(t, transcriptFile(t, bashTurn...), false))
	})
	t.Run("another session's listed file, the turn's start past the tail", func(t *testing.T) {
		root := hookRepository(t)
		snapshotHook(t)
		dirty(t, root)
		theirs(t, root, false)

		blocks(t, gateHook(t, transcriptFile(t, tailCut...), false), "main.go")
	})
	t.Run("an ended session's file is weighed again", func(t *testing.T) {
		root := hookRepository(t)
		snapshotHook(t)
		dirty(t, root)
		theirs(t, root, false)
		sessionEndHook(t, other, "other")

		blocks(t, gateHook(t, transcriptFile(t, bashTurn...), false), "main.go theirs.go")
	})
	for _, reason := range []string{"clear", "resume"} {
		t.Run("a session ended by "+reason+" keeps its list", func(t *testing.T) {
			root := hookRepository(t)
			snapshotHook(t)
			dirty(t, root)
			theirs(t, root, false)
			sessionEndHook(t, other, reason)

			blocks(t, gateHook(t, transcriptFile(t, bashTurn...), false), "main.go")
		})
	}
	t.Run("this session's own listed path still blocks", func(t *testing.T) {
		root := hookRepository(t)
		dirty(t, root)
		require.Empty(t, gateHook(t, transcriptFile(t, "PROMPT:go", editMain, "Editing."), false))
		snapshotHook(t)
		dirty(t, root)

		blocks(t, gateHook(t, transcriptFile(t, bashTurn...), false), "main.go")
	})
	t.Run("a list saved on a stop_hook_active stop", func(t *testing.T) {
		root := hookRepository(t)
		snapshotHook(t)
		dirty(t, root)
		theirs(t, root, true)

		blocks(t, gateHook(t, transcriptFile(t, bashTurn...), false), "main.go")
	})
	t.Run("a list saved from a tail-cut turn", func(t *testing.T) {
		root := hookRepository(t)
		snapshotHook(t)
		dirty(t, root)
		theirs(t, root, false, append(append([]string{"PROMPT:go"}, slices.Repeat([]string{"Reading."}, 400)...), "EDIT:theirs.go", "Editing.")...)

		blocks(t, gateHook(t, transcriptFile(t, bashTurn...), false), "main.go")
	})
	t.Run("a committed path leaves the list", func(t *testing.T) {
		root := hookRepository(t)
		transcript := theirs(t, root, false)
		runGit(t, root, "add", "theirs.go")
		runGit(t, root, "commit", "-qm", "theirs")
		require.Empty(t, gateHookAs(t, other, transcript, false))
		snapshotHook(t)
		dirty(t, root)
		writeTestFile(t, root, "theirs.go", "package main // moved\n")

		blocks(t, gateHook(t, transcriptFile(t, bashTurn...), false), "main.go theirs.go")
	})
	t.Run("a reverted path leaves the list", func(t *testing.T) {
		root := hookRepository(t)
		transcript := theirs(t, root, false)
		require.NoError(t, os.Remove(filepath.Join(root, "theirs.go")))
		require.Empty(t, gateHookAs(t, other, transcript, false))
		snapshotHook(t)
		dirty(t, root)
		writeTestFile(t, root, "theirs.go", "package main\n")

		blocks(t, gateHook(t, transcriptFile(t, bashTurn...), false), "main.go theirs.go")
	})
	t.Run("a failed save leaves the verdict unchanged", func(t *testing.T) {
		root := hookRepository(t)
		snapshotHook(t)
		dirty(t, root)
		list, err := checkpoint.EditedFile(hookSession, root)
		require.NoError(t, err)
		require.NoError(t, os.Mkdir(list+".tmp", 0o700))

		blocks(t, gateHook(t, transcriptFile(t, "PROMPT:go", editMain, doneClaim), false), "main.go")
		require.NoFileExists(t, list)
	})
	t.Run("another repository's list and a leftover tmp list leave a path weighed", func(t *testing.T) {
		elsewhere := hookRepository(t)
		home := os.Getenv("ELE_HOME")
		dirty(t, elsewhere)
		require.Empty(t, gateHookAs(t, other, transcriptFile(t, "PROMPT:go", editMain, "Editing."), false))
		listed, err := checkpoint.EditedFile(other, elsewhere)
		require.NoError(t, err)
		require.FileExists(t, listed, "the other repository's list naming main.go")
		root := hookRepository(t)
		t.Setenv("ELE_HOME", home)
		list, err := checkpoint.EditedFile(other, root)
		require.NoError(t, err)
		writeTestFile(t, filepath.Dir(list), filepath.Base(list)+".tmp", "main.go\n")
		snapshotHook(t)
		dirty(t, root)

		blocks(t, gateHook(t, transcriptFile(t, bashTurn...), false), "main.go")
	})
}

func TestRunCheckpointHooksRefuseATerminalAndPassBadInput(t *testing.T) {
	root := hookRepository(t)
	for command, reason := range map[string]string{
		"end":      "ele: checkpoint end reads a SessionEnd hook's JSON on stdin\n",
		"gate":     "ele: checkpoint gate reads a Stop hook's JSON on stdin\n",
		"snapshot": "ele: checkpoint snapshot reads a UserPromptSubmit hook's JSON on stdin\n",
	} {
		device, err := os.Open(os.DevNull)
		require.NoError(t, err)
		var stdout, stderr bytes.Buffer
		code := checkpointCommand(context.Background(), []string{command}, device, &stdout, &stderr)
		require.NoError(t, device.Close())
		require.Equal(t, 1, code, command)
		require.Equal(t, reason, stderr.String(), command)

		stdout.Reset()
		stderr.Reset()
		code = checkpointCommand(context.Background(), []string{command}, strings.NewReader("not json"), &stdout, &stderr)
		require.Equal(t, 0, code, command)
		require.Empty(t, stdout.String()+stderr.String(), command)
	}

	stateFile, err := checkpoint.StateFile(hookSession, root)
	require.NoError(t, err)
	oversized := `{"session_id":"` + hookSession + `","prompt":"` + strings.Repeat("x", hookInputLimit) + `"}`
	var stdout, stderr bytes.Buffer
	code := checkpointCommand(context.Background(), []string{"snapshot"}, strings.NewReader(oversized), &stdout, &stderr)
	require.Equal(t, 0, code)
	require.Empty(t, stdout.String()+stderr.String())
	require.NoFileExists(t, stateFile, "a payload past the limit takes no baseline")
}

func TestRunCheckpointLogAppendsFromASubdirectory(t *testing.T) {
	root, logPath := checkpointRepository(t)

	output, code := runCheckpointLog(t, logRecord, filepath.Join(root, "sub"))

	require.Equal(t, 0, code, output)
	require.Equal(t, "logged: "+root+"\n", output)
	written, err := os.ReadFile(logPath)
	require.NoError(t, err)
	require.Contains(t, string(written), `"repository":"`+root+`"`)
}

func TestRunCheckpointLogRefusesARecordAndKeepsTheFreezeTimeForTheRetry(t *testing.T) {
	root, logPath := checkpointRepository(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "this-session")
	run, err := checkpoint.RunFile(context.Background(), root, "this-session")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(run+".started", []byte("1\n"), 0o600))

	output, code := runCheckpointLog(t, strings.Replace(logRecord, `"small"`, `"medium"`, 1), root)

	require.Equal(t, 2, code)
	require.Equal(t, "ele: record refused:\n  mode \"medium\" is not one of full, small\n", output)
	require.NoFileExists(t, logPath)
	require.FileExists(t, run+".started")

	output, code = runCheckpointLog(t, "{", root)
	require.Equal(t, 2, code)
	require.True(t, strings.HasPrefix(output, "ele: the record is not JSON: "), output)
}

func TestRunCheckpointLogRefusesASkippedReReviewOverAFixButStoresAReworkWithNone(t *testing.T) {
	root, logPath := checkpointRepository(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "this-session")
	t.Setenv("ELE_HOME", t.TempDir())
	t.Setenv("TMPDIR", t.TempDir())
	skipped := strings.Replace(logRecord, `"mutations":{"failed":0,"inconclusive":0,"run":0},`, `"regate":[],"rework":false,"version":3,`, 1)
	checkpointRun := func(start ...string) {
		t.Helper()
		output, code := runCheckpoint(t, append(append([]string{"freeze", root, t.TempDir()}, start...), "--", "main.go")...)
		require.Equal(t, 0, code, output)
		output, code = runCheckpoint(t, "record", root)
		require.Equal(t, 0, code, output)
	}
	writeMain := func(content string) {
		t.Helper()
		require.NoError(t, os.WriteFile(filepath.Join(root, "main.go"), []byte(content), 0o600))
	}
	writeMain("package main // reviewed\n")
	output, code := runCheckpoint(t, "freeze", root, t.TempDir(), "--start", "--", "main.go")
	require.Equal(t, 0, code, output)
	writeMain("package main // fixed\n")
	checkpointRun()

	output, code = runCheckpointLog(t, skipped, root)
	require.Equal(t, 2, code)
	require.Equal(t, "ele: record refused:\n  rereview is skipped, but main.go moved since the reviewed freeze; have the fixes re-reviewed, freeze again, record, and log rereview ran\n", output)
	require.NoFileExists(t, logPath)
	output, code = runCheckpointLog(t, strings.Replace(skipped, `"rereview":"skipped"`, `"rereview":"ran","rereview_files":["bugs"]`, 1), root)
	require.Equal(t, 0, code, output)

	writeMain("package main // reworked\n")
	checkpointRun("--start")
	output, code = runCheckpointLog(t, strings.Replace(skipped, `"rework":false`, `"rework":true`, 1), root)
	require.Equal(t, 0, code, output)
	written, err := os.ReadFile(logPath)
	require.NoError(t, err)
	lines := strings.Split(strings.TrimSuffix(string(written), "\n"), "\n")
	require.Len(t, lines, 2)
	require.Contains(t, lines[1], `"rereview":"skipped"`)
	require.Contains(t, lines[1], `"rework":true`)
}

func TestRunCheckpointLogStoresAPlanFileGateFindingAndRefusesACheckNoManifestHolds(t *testing.T) {
	root, logPath := checkpointRepository(t)
	gate := func(check string) string {
		return strings.NewReplacer(`"findings":[]`, `"findings":[{"category":"plan-warning","check":"`+check+`","evidence":"run","origin":"change","severity":"nit","source":"gate","stage":"gate","summary":"s","verdict":"fixed"}]`, `"mutations":{"failed":0,"inconclusive":0,"run":0},`, `"regate":[],"rework":false,"version":4,`).Replace(logRecord)
	}

	output, code := runCheckpointLog(t, gate("lint"), root)
	require.Equal(t, 2, code)
	require.Equal(t, "ele: record refused:\n  findings[0].check \"lint\": no CI manifest is stored for "+root+"; ele checkpoint ci stores one\n", output)
	require.NoFileExists(t, logPath)

	output, code = runCheckpointLog(t, gate("ele plan check .documentation/plans/a.md"), root)
	require.Equal(t, 0, code, output)
	written, err := os.ReadFile(logPath)
	require.NoError(t, err)
	require.Contains(t, string(written), `"check":"ele plan check .documentation/plans/a.md"`)
}

func TestRunCheckpointLogStoresAnOlderRecordsFreeCategory(t *testing.T) {
	root, logPath := checkpointRepository(t)
	record := strings.Replace(logRecord, `"findings":[]`, `"findings":[{"category":"stale-comment","origin":"change","severity":"nit","source":"prose","stage":"review","summary":"s","verdict":"fixed"}]`, 1)

	output, code := runCheckpointLog(t, record, root)

	require.Equal(t, 0, code, output)
	written, err := os.ReadFile(logPath)
	require.NoError(t, err)
	require.Contains(t, string(written), `"category":"stale-comment"`)
}

func TestRunCheckpointLogRefusesOutsideARepository(t *testing.T) {
	t.Chdir(t.TempDir())

	for _, args := range [][]string{{}, {""}} {
		output, code := runCheckpointLog(t, logRecord, args...)

		require.Equal(t, 2, code, args)
		require.Equal(t, "ele: the working directory is not inside a git repository\n", output, "an empty root reads as none, as the script's ${1:-.} did")
	}
}

func TestRunCheckpointLogWritesEachGateFindingsKindFromTheManifestOverASentOne(t *testing.T) {
	root, logPath := checkpointRepository(t)
	t.Chdir(root)
	manifest := filepath.Join(t.TempDir(), "manifest.json")
	writeTestFile(t, filepath.Dir(manifest), "manifest.json", `{"checks": [{"command": "task lint", "forced": "task lint", "kind": "lint", "name": "lint", "whole_tree": true}]}`)
	_, code := runCheckpoint(t, "ci", "--store", manifest)
	require.Equal(t, 0, code)
	finding := func(check string) string {
		return `{"category":"other","check":"` + check + `","evidence":"run","kind":"test","origin":"change","severity":"nit","source":"gate","stage":"gate","summary":"s","verdict":"fixed"}`
	}
	record := strings.NewReplacer(`"findings":[]`, `"findings":[`+finding("lint")+`,`+finding("ele plan check")+`]`, `"mutations":{"failed":0,"inconclusive":0,"run":0},`, `"regate":[],"rework":false,"version":4,`).Replace(logRecord)

	output, code := runCheckpointLog(t, record, root)

	require.Equal(t, 0, code, output)
	written, err := os.ReadFile(logPath)
	require.NoError(t, err)
	var line struct {
		Findings []map[string]any `json:"findings"`
	}
	require.NoError(t, json.Unmarshal(written, &line))
	require.Len(t, line.Findings, 2)
	require.Equal(t, "lint", line.Findings[0]["kind"], "the manifest's kind, not the sent test")
	require.NotContains(t, line.Findings[1], "kind", "a plan check has no manifest entry, so a sent kind is dropped")

	require.NoError(t, os.Remove(logPath))
	older := strings.Replace(logRecord, `"findings":[]`, `"findings":[{"category":"lint","kind":"lint","origin":"change","severity":"nit","source":"lint","stage":"gate","summary":"s","verdict":"fixed"}]`, 1)
	output, code = runCheckpointLog(t, older, root)
	require.Equal(t, 0, code, output)
	written, err = os.ReadFile(logPath)
	require.NoError(t, err)
	var olderLine struct {
		Findings []map[string]any `json:"findings"`
	}
	require.NoError(t, json.Unmarshal(written, &olderLine))
	require.Len(t, olderLine.Findings, 1)
	require.NotContains(t, olderLine.Findings[0], "kind", "an older skill's record gets no kind, and keeps none it sent")
}

func TestRunCheckpointRecordSubcommandsRefuseBadCalls(t *testing.T) {
	root := hookRepository(t)
	work := t.TempDir()
	for name, args := range map[string][]string{
		"optout with no glob": {"optout", root},
		"two roots":           {"check", root, root},
	} {
		_, code := runCheckpoint(t, args...)
		require.Equal(t, 2, code, name)
	}
	synopsis := "ele checkpoint freeze <root> <dir> [--base <commit>] [--start] -- <path>...\n"
	for args, reason := range map[string]string{
		"freeze " + root:                                      "ele: checkpoint freeze needs a root and an out directory\n",
		"freeze " + root + " " + work + " --":                 "ele: checkpoint freeze names no path\n",
		"freeze " + root + " " + work + " --base":             "ele: --base needs a commit\n",
		"freeze " + root + " " + work + "/missing -- main.go": "ele: " + work + "/missing is not a directory\n",
	} {
		output, code := runCheckpoint(t, strings.Fields(args)...)
		require.Equal(t, 2, code, args)
		require.True(t, strings.HasPrefix(output, reason+synopsis), "%s printed %q", args, output)
	}
	output, code := runCheckpoint(t, "optout", root, "deck/*")
	require.Equal(t, 1, code)
	require.Equal(t, "ele: CLAUDE_CODE_SESSION_ID is unset\n", output)
	t.Setenv("CLAUDE_CODE_SESSION_ID", hookSession)
	output, code = runCheckpoint(t, "optout", root, "*")
	require.Equal(t, 1, code)
	require.Equal(t, "ele: '*' is too broad; name the paths\n", output)
	output, code = runCheckpoint(t, "check", root)
	require.Equal(t, 1, code)
	require.Equal(t, "not covered: "+root+" has changed since a checkpoint, or none ran\n", output)
}

func TestRunCheckpointCommitsPrintsTheLastFreezesUncommittedPathsByCommit(t *testing.T) {
	root := hookRepository(t)
	t.Setenv("ELE_RUN", "")
	writeTestFile(t, root, "old.go", "package main\n\nfunc old() {}\n")
	writeTestFile(t, root, "docs/guide.md", "# Guide\n")
	runGit(t, root, "add", "old.go", "docs/guide.md")
	runGit(t, root, "commit", "-qm", "base")
	t.Setenv("CLAUDE_CODE_SESSION_ID", hookSession)
	resolved, err := checkpoint.Root(context.Background(), root)
	require.NoError(t, err)
	commits := func(t *testing.T, args ...string) (string, int) {
		t.Helper()
		output, code := runCheckpoint(t, append([]string{"commits", root}, args...)...)
		return strings.ReplaceAll(output, "git -C "+resolved+" --literal-pathspecs ", "git "), code
	}

	output, code := commits(t, "--subject", "feat: x")
	require.Equal(t, 1, code, output)
	require.Contains(t, output, "no freeze in")

	writeTestFile(t, root, "main.go", "package main\n\nfunc main() {}\n")
	runGit(t, root, "mv", "old.go", "new.go")
	writeTestFile(t, root, "docs/guide.md", "# Guide\n\nMore.\n")
	writeTestFile(t, root, "docs/new page.md", "# New\n")
	writeTestFile(t, root, "=eq.md", "# Eq\n")
	writeTestFile(t, root, "theirs.go", "package main\n")
	_, code = runCheckpoint(t, "freeze", root, t.TempDir(), "--", "main.go", "new.go", "old.go", "docs/guide.md", "docs/new page.md", "=eq.md")
	require.Equal(t, 0, code)

	t.Run("a path no split takes, a rename and a dirty path the freeze did not name", func(t *testing.T) {
		output, code := commits(t, "--subject", "feat: it's x")
		require.Equal(t, 0, code, output)
		require.Equal(t, "git add -- 'docs/new page.md' '=eq.md'\ngit commit -m 'feat: it'\\''s x' -- main.go old.go new.go docs/guide.md 'docs/new page.md' '=eq.md'\n", output)
	})
	t.Run("a split taking one name of a rename takes both", func(t *testing.T) {
		output, code := commits(t, "--subject", "feat: x", "--split", "docs/*=docs: y", "--split", "new.go=refactor: z")
		require.Equal(t, 0, code, output)
		require.Equal(t, "git add -- '=eq.md'\ngit commit -m 'feat: x' -- main.go '=eq.md'\ngit add -- 'docs/new page.md'\ngit commit -m 'docs: y' -- docs/guide.md 'docs/new page.md'\ngit commit -m 'refactor: z' -- old.go new.go\n", output)
	})
	t.Run("a glob that takes no path", func(t *testing.T) {
		output, code := commits(t, "--subject", "feat: x", "--split", "theirs.go=chore: y")
		require.Equal(t, 1, code, output)
		require.Contains(t, output, "--split theirs.go takes no uncommitted path")
	})
	t.Run("a path two splits take", func(t *testing.T) {
		output, code := commits(t, "--subject", "feat: x", "--split", "*.md=docs: y", "--split", "docs/*=docs: z")
		require.Equal(t, 1, code, output)
		require.Contains(t, output, "docs/guide.md is taken by both --split *.md and --split docs/*")
	})
	t.Run("a split that is not glob=subject", func(t *testing.T) {
		output, code := commits(t, "--subject", "feat: x", "--split", "docs/*")
		require.Equal(t, 2, code, output)
		require.Contains(t, output, "--split docs/* is not glob=subject")
	})
	t.Run("ELE_RUN left from a run no longer live", func(t *testing.T) {
		t.Setenv("ELE_RUN", runTestID)
		t.Setenv("ELE_RUN_TAB", "t1")
		output, code := commits(t, "--subject", "feat: x")
		require.Equal(t, 0, code, output)
		require.Contains(t, output, "git commit -m 'feat: x' -- ")
	})
	t.Run("a run tab", func(t *testing.T) {
		t.Setenv("ELE_RUN", runTestID)
		t.Setenv("ELE_RUN_TAB", "t1")
		seedRun(t, runTestID,
			ledger.Event{Kind: ledger.EventStart, Ref: runRef, Root: root, Spec: specPath},
			ledger.Event{Kind: ledger.EventSpawn, Tab: "t1"},
			ledger.Event{Kind: ledger.EventBind, Session: hookSession, Tab: "t1"},
		)
		var stdout, stderr bytes.Buffer
		code := checkpointCommand(context.Background(), []string{"commits", root, "--subject", "feat: x"}, strings.NewReader(""), &stdout, &stderr)
		require.Equal(t, 0, code, stderr.String())
		require.Empty(t, stdout.String())
		require.Equal(t, "ele: a run tab commits through ele run commit, so no command is printed\n", stderr.String())
	})
}

func TestRunCheckpointCommitsTakesOnlyTheUncommittedPartAndRefusesHalfARename(t *testing.T) {
	root := hookRepository(t)
	t.Setenv("ELE_RUN", "")
	writeTestFile(t, root, "a.go", "package main\n")
	writeTestFile(t, root, "b.go", "package main\n")
	writeTestFile(t, root, "c.go", "package main\n")
	runGit(t, root, "add", "a.go", "b.go", "c.go")
	runGit(t, root, "commit", "-qm", "base")
	base, err := exec.Command("git", "-C", root, "rev-parse", "HEAD").Output()
	require.NoError(t, err)
	writeTestFile(t, root, "a.go", "package main\n\nfunc a() {}\n")
	runGit(t, root, "commit", "-qam", "branch")
	writeTestFile(t, root, "b.go", "package main\n\nfunc b() {}\n")
	t.Setenv("CLAUDE_CODE_SESSION_ID", hookSession)
	resolved, err := checkpoint.Root(context.Background(), root)
	require.NoError(t, err)
	commits := func(t *testing.T) (string, int) {
		t.Helper()
		output, code := runCheckpoint(t, "commits", root, "--subject", "feat: x")
		return strings.ReplaceAll(output, "git -C "+resolved+" --literal-pathspecs ", "git "), code
	}

	t.Run("a branch freeze's committed path", func(t *testing.T) {
		_, code := runCheckpoint(t, "freeze", root, t.TempDir(), "--base", strings.TrimSpace(string(base)), "--", "a.go", "b.go")
		require.Equal(t, 0, code)
		output, code := commits(t)
		require.Equal(t, 0, code, output)
		require.Equal(t, "git commit -m 'feat: x' -- b.go\n", output)
	})
	t.Run("every frozen path committed since the freeze", func(t *testing.T) {
		_, code := runCheckpoint(t, "freeze", root, t.TempDir(), "--", "b.go")
		require.Equal(t, 0, code)
		runGit(t, root, "commit", "-qm", "b", "--", "b.go")
		output, code := commits(t)
		require.Equal(t, 1, code, output)
		require.Contains(t, output, "no path the last freeze in "+resolved+" named is uncommitted")
	})
	t.Run("a freeze naming one side of a rename", func(t *testing.T) {
		runGit(t, root, "mv", "c.go", "d.go")
		_, code := runCheckpoint(t, "freeze", root, t.TempDir(), "--", "d.go")
		require.Equal(t, 0, code)
		output, code := commits(t)
		require.Equal(t, 1, code, output)
		require.Contains(t, output, "the last freeze names one side of the rename c.go -> d.go")
	})
}

func TestRunCheckpointConventionsPrintsTheGlobalFileItsImportAndEachInstructionFileDownToThePath(t *testing.T) {
	root := hookRepository(t)
	global := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", global)
	writeTestFile(t, global, "CLAUDE.md", "# Global\n\n@services.md\n")
	writeTestFile(t, global, "services.md", "# Services\n")
	writeTestFile(t, root, "CLAUDE.md", "# Root\n")
	writeTestFile(t, root, "pkg/CLAUDE.md", "# Package\n")
	writeTestFile(t, root, "pkg/a.go", "package pkg\n")

	output, code := runCheckpoint(t, "conventions", root, "--", "pkg/a.go")

	require.Equal(t, 0, code, output)
	require.Equal(t, strings.Join([]string{
		filepath.Join(global, "CLAUDE.md"), filepath.Join(global, "services.md"),
		filepath.Join(root, "CLAUDE.md"), filepath.Join(root, "pkg/CLAUDE.md"),
	}, "\n")+"\n", output)
}

func TestRunCheckpointRegatePrintsTheRerunRoundForAPlanFileEditedSinceTheGate(t *testing.T) {
	root := hookRepository(t)
	writeTestFile(t, root, ".documentation/plans/p.md", "# P\n")
	manifest := filepath.Join(t.TempDir(), "manifest.json")
	writeTestFile(t, filepath.Dir(manifest), "manifest.json", `{"checks": [
		{"command": "true", "forced": "true", "kind": "lint", "name": "docs", "reads": [".documentation/"]},
		{"command": "true", "forced": "true", "kind": "test", "name": "go", "reads": ["*.go"]}]}`)
	_, code := runCheckpoint(t, "ci", "--store", manifest)
	require.Equal(t, 0, code)
	scratchpad := t.TempDir()
	output, code := runCheckpoint(t, "regate", root, scratchpad)
	require.Equal(t, 2, code, output)
	require.Contains(t, output, "holds no gate.start")
	output, code = runCheckpoint(t, "gate-run", root, scratchpad)
	require.Equal(t, 0, code, output)
	writeTestFile(t, root, ".documentation/plans/p.md", "# P\n\nEdited.\n")

	output, code = runCheckpoint(t, "regate", root, scratchpad)

	require.Equal(t, 0, code, output)
	require.Equal(t, "Edited since the last round: .documentation/plans/p.md.\n- docs: .documentation/plans/p.md\nele checkpoint gate-run "+root+" "+scratchpad+" --only docs --plan "+filepath.Join(root, ".documentation/plans/p.md")+"\n", output)
}

func TestRunCheckpointScopePrintsTheCoverageLineOnlyAgainstHEAD(t *testing.T) {
	root := hookRepository(t)
	head, err := exec.Command("git", "-C", root, "rev-parse", "HEAD").Output()
	require.NoError(t, err)
	base := strings.TrimSpace(string(head))
	writeTestFile(t, root, "main.go", "package main // edited\n")

	output, code := runCheckpoint(t, "scope", root)
	require.Equal(t, 0, code, output)
	require.Equal(t, "not covered: "+root+" has changed since a checkpoint, or none ran\nchange list against HEAD, 1 paths, 2 lines, untracked marked ?:\n  main.go\nstaged differently: none\nrenamed: none\n", output)

	output, code = runCheckpoint(t, "scope", root, "--base", base)
	require.Equal(t, 0, code, output)
	require.True(t, strings.HasPrefix(output, "change list against "+base+","), output)
}

func TestRunCheckpointSnapshotKeepsTheBaselineOfATurnStillRunning(t *testing.T) {
	root := hookRepository(t)
	snapshotHook(t)
	dirty(t, root)
	snapshotHook(t)

	require.Contains(t, gateHook(t, transcriptFile(t, "PROMPT:go", editMain, doneClaim), false), `"hookSpecificOutput"`)
}

func TestRunCheckpointStatsClassesReadsNoIndexAndNamesTheProject(t *testing.T) {
	t.Setenv("CHECKPOINT_LOG", filepath.Join(t.TempDir(), "checkpoints.jsonl"))
	home := filepath.Join(t.TempDir(), "absent")
	t.Setenv("ELE_HOME", home)

	output, code := runCheckpointStats(t, "--classes", "--project", "gateway", "--since", "2026-01-02", "--until", "2026-01-09")

	require.Equal(t, 0, code, output)
	require.True(t, strings.HasPrefix(output, "Since 2026-01-02, before 2026-01-09, project gateway: 0 checkpoints logged (full 0, small 0).\n"), output)
	require.NoDirExists(t, home, "--classes syncs no session index")
}

func TestRunCheckpointStatsJoinsEachRunToItsLogLine(t *testing.T) {
	checkpointCostFixture(t)
	logPath := filepath.Join(t.TempDir(), "checkpoints.jsonl")
	t.Setenv("CHECKPOINT_LOG", logPath)
	// Stats leave out a repository under the temp directory, where the fixture's is; one gone from disk names its project.
	record := func(date string, mode string, session string) string {
		if session != "" {
			session = `"session":"` + session + `",`
		}
		return `{"change":{"files":1,"lines":10},"date":"2026-10-15T` + date + `Z","findings":[],"mode":"` + mode + `","mutations":{"run":0},"repository":"/w/corp/gateway","rereview":"ran",` + session + `"scope":"uncommitted"}` + "\n"
	}
	writeFile(t, logPath, record("10:04:30", "full", "s1")+record("10:13:30", "small", "s1")+record("10:13:40", "small", "")+record("10:30:00", "small", "other"))

	output, code := runCheckpointStats(t, "--since", "2026-10-01", "--no-sync")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, "\nCost per checkpoint, from the run in the session index that logged it: 2 joined by session (50%), 1 by repository and time (25%), 1 not joined (25%)\n",
		"the skill's run and the one a freeze opened each join their own line; a line with no session joins by time; one whose session holds no run stays out")
	require.Regexp(t, `\nfull +1 +3 +6345 +53\n`, output, "the skill's run: the Skill call and two Bash calls, three main-thread calls and the subagent's one")
	require.Regexp(t, `\nsmall +2 +4 +15345 +0\n`, output, "the freeze's run: four tool calls in three main-thread calls, twice")

	output, code = runCheckpointStats(t, "--since", "2026-10-01", "--join", "time", "--no-sync")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, ": 0 joined by session (0%), 3 by repository and time (75%), 1 not joined (25%)\n", "--join time joins a line that carries a session by its repository and time")
	require.Regexp(t, `\nfull +1 +3 +6345 +53\n`, output)

	output, code = runCheckpointStats(t, "--since", "2026-10-01", "--until", "2026-10-15", "--no-sync")
	require.Equal(t, 0, code, output)
	require.True(t, strings.HasPrefix(output, "Since 2026-10-01, before 2026-10-15: 0 checkpoints logged."), output)
	output, code = runCheckpointStats(t, "--since", "2026-10-01", "--until", "2026-10-16", "--no-sync")
	require.Equal(t, 0, code, output)
	require.True(t, strings.HasPrefix(output, "Since 2026-10-01, before 2026-10-16: 4 checkpoints logged."), output)
}

func TestRunCheckpointStatsRefusesBadArguments(t *testing.T) {
	t.Setenv("CHECKPOINT_LOG", filepath.Join(t.TempDir(), "checkpoints.jsonl"))

	for _, args := range [][]string{{"7"}, {"--since", "7d", "7"}} {
		output, code := runCheckpointStats(t, args...)
		require.Equal(t, 2, code, "a bare number of days is refused")
		require.True(t, strings.HasPrefix(output, "ele checkpoint stats [--since <YYYY-MM-DD|Nd>] [--until <YYYY-MM-DD|Nd>] [--project <name>] [--join session|time] [--no-sync] [--classes]\n"), output)
	}

	output, code := runCheckpointStats(t, "--since", "last week")
	require.Equal(t, 2, code)
	require.Equal(t, "ele: --since takes YYYY-MM-DD or a number of days like 7d, not \"last week\"\n", output)

	output, code = runCheckpointStats(t, "--until", "monday")
	require.Equal(t, 2, code)
	require.Equal(t, "ele: --until takes YYYY-MM-DD or a number of days like 7d, not \"monday\"\n", output)

	output, code = runCheckpointStats(t, "--since", "2026-10-15", "--until", "2026-10-15")
	require.Equal(t, 2, code)
	require.Equal(t, "ele: --until 2026-10-15 is not after --since 2026-10-15, so the range is empty\n", output)

	output, code = runCheckpointStats(t, "--join", "repository")
	require.Equal(t, 2, code)
	require.Equal(t, "ele: --join takes session or time, not \"repository\"\n", output)

	output, code = runCheckpointStats(t, "--baseline")
	require.Equal(t, 2, code, "the mined baseline moved to ele mine --report")
	require.Contains(t, output, "flag provided but not defined: -baseline")
}

// checkpointCostFixture syncs session s1 in the corp repository gateway: a checkpoint run its skill call opens, from 10:01
// to the prompt after its log call, and one a freeze with --start opens, from 10:11 to the next prompt, then a call in
// no run.
func checkpointCostFixture(t *testing.T) {
	t.Helper()
	home := recallFixture(t)
	gateway := filepath.Join(home, "w", "corp", "gateway")
	line := func(minute string, body string) string {
		return `{"cwd":"` + gateway + `","sessionId":"s1","timestamp":"2026-10-15T10:` + minute + `:00Z","uuid":"s1-` + minute + `",` + body + "}\n"
	}
	prompt := func(minute string, text string) string {
		return line(minute, `"type":"user","message":{"content":"`+text+`"}`)
	}
	call := func(minute string, cacheRead string, tools ...string) string {
		content := strings.Join(tools, ",")
		if content == "" {
			content = `{"type":"text","text":"Done."}`
		}
		return line(minute, `"type":"assistant","message":{"id":"m`+minute+`","usage":{"input_tokens":10,"cache_creation_input_tokens":100,"cache_read_input_tokens":`+cacheRead+`,"output_tokens":5},"content":[`+content+`]}`)
	}
	tool := func(name string, key string, value string) string {
		return `{"type":"tool_use","name":"` + name + `","input":{"` + key + `":"` + value + `"}}`
	}
	writeFile(t, filepath.Join(home, ".claude", "projects", "-gateway", "s1.jsonl"),
		prompt("00", "check it")+
			call("01", "1000", tool("Skill", "skill", "ele:checkpoint"))+
			call("02", "2000", tool("Bash", "command", "git status"))+
			call("04", "3000", tool("Bash", "command", "ele checkpoint log "+gateway))+
			prompt("10", "go on")+
			call("11", "4000", tool("Bash", "command", "ele checkpoint freeze "+gateway+" /s --start -- a.go"))+
			call("12", "5000", tool("Read", "file_path", gateway+"/a.go"), tool("Grep", "pattern", "x"))+
			call("13", "6000", tool("Bash", "command", "ele checkpoint log "+gateway))+
			prompt("20", "thanks")+
			call("21", "7000"))
	writeFile(t, filepath.Join(home, ".claude", "projects", "-gateway", "s1", "subagents", "agent-1.jsonl"),
		line("03", `"type":"assistant","isSidechain":true,"message":{"id":"m03","usage":{"input_tokens":1,"cache_creation_input_tokens":1,"cache_read_input_tokens":50,"output_tokens":1},"content":[{"type":"text","text":"Reviewed."}]}`))
	output, code := runCommand(t, "sync")
	require.Equal(t, 0, code, output)
}

func checkpointRepository(t *testing.T) (string, string) {
	t.Helper()
	directory := t.TempDir()
	for _, args := range [][]string{{"init", "-q"}, {"commit", "-q", "--allow-empty", "-m", "first"}} {
		output, err := exec.Command("git", append([]string{"-C", directory, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...).CombinedOutput()
		require.NoError(t, err, string(output))
	}
	require.NoError(t, os.MkdirAll(filepath.Join(directory, "sub"), 0o700))
	root, err := checkpoint.Root(context.Background(), directory)
	require.NoError(t, err)
	logPath := filepath.Join(t.TempDir(), "checkpoints.jsonl")
	t.Setenv("CHECKPOINT_LOG", logPath)
	t.Setenv("CHECKPOINT_REVIEWED_DIR", filepath.Join(t.TempDir(), "reviewed"))
	return root, logPath
}

func dirty(t *testing.T, root string) {
	t.Helper()
	writeTestFile(t, root, "main.go", "package main // "+time.Now().Format(time.RFC3339Nano)+"\n")
}

func gateHook(t *testing.T, transcriptPath string, stopHookActive bool) string {
	t.Helper()
	return gateHookAs(t, hookSession, transcriptPath, stopHookActive)
}

func gateHookAs(t *testing.T, session string, transcriptPath string, stopHookActive bool) string {
	t.Helper()
	return gateHookWith(t, map[string]any{"session_id": session, "stop_hook_active": stopHookActive, "transcript_path": transcriptPath})
}

func gateHookReplying(t *testing.T, transcriptPath string, reply string) string {
	t.Helper()
	fields := map[string]any{"session_id": hookSession, "stop_hook_active": false, "transcript_path": transcriptPath}
	if reply != "" {
		fields["last_assistant_message"] = reply
	}
	return gateHookWith(t, fields)
}

func gateHookWith(t *testing.T, fields map[string]any) string {
	t.Helper()
	input, err := json.Marshal(fields)
	require.NoError(t, err)
	var stdout, stderr bytes.Buffer
	code := checkpointCommand(context.Background(), []string{"gate"}, bytes.NewReader(input), &stdout, &stderr)
	require.Equal(t, 0, code, stderr.String())
	require.Empty(t, stderr.String())
	return stdout.String()
}

// hookRepository is a repository holding a committed main.go, entered, with every path the hooks write kept under the test.
func hookRepository(t *testing.T) string {
	t.Helper()
	root, _ := checkpointRepository(t)
	writeTestFile(t, root, "main.go", "package main\n")
	runGit(t, root, "add", "main.go")
	runGit(t, root, "commit", "-qm", "main")
	t.Setenv("CLAUDE_CODE_SESSION_ID", "")
	t.Setenv("ELE_HOME", t.TempDir())
	t.Setenv("HOOK_LOG", filepath.Join(t.TempDir(), "hooks.log"))
	t.Setenv("TMPDIR", t.TempDir())
	t.Chdir(root)
	t.Setenv("PWD", root)
	return root
}

func runCheckpoint(t *testing.T, args ...string) (string, int) {
	t.Helper()
	var output bytes.Buffer
	code := checkpointCommand(context.Background(), args, strings.NewReader(""), &output, &output)
	return output.String(), code
}

func runCheckpointDensity(t *testing.T, args ...string) (string, int) {
	t.Helper()
	var output bytes.Buffer
	code := checkpointCommand(context.Background(), append([]string{"density"}, args...), strings.NewReader(""), &output, &output)
	return output.String(), code
}

func runCheckpointLog(t *testing.T, record string, args ...string) (string, int) {
	t.Helper()
	var output bytes.Buffer
	code := checkpointCommand(context.Background(), append([]string{"log"}, args...), strings.NewReader(record), &output, &output)
	return output.String(), code
}

func runCheckpointStats(t *testing.T, args ...string) (string, int) {
	t.Helper()
	var output bytes.Buffer
	code := checkpointCommand(context.Background(), append([]string{"stats"}, args...), strings.NewReader(""), &output, &output)
	return output.String(), code
}

func TestRunCheckpointStatsWindowsBySince(t *testing.T) {
	t.Setenv("CHECKPOINT_LOG", filepath.Join(t.TempDir(), "checkpoints.jsonl"))
	today := time.Now()

	output, code := runCheckpointStats(t, "--since", "7d")
	require.Equal(t, 0, code, output)
	require.True(t, strings.HasPrefix(output, "Since "+today.AddDate(0, 0, -7).Format(time.DateOnly)+":"), output)
	output, code = runCheckpointStats(t, "--since", "2026-01-02")
	require.Equal(t, 0, code, output)
	require.True(t, strings.HasPrefix(output, "Since 2026-01-02:"), output)
	output, code = runCheckpointStats(t)
	require.Equal(t, 0, code, output)
	require.True(t, strings.HasPrefix(output, "Since "+today.AddDate(0, 0, -30).Format(time.DateOnly)+":"), output)
	output, code = runCheckpointStats(t, "--until", "2026-01-02", "--no-sync")
	require.Equal(t, 0, code, output)
	require.True(t, strings.HasPrefix(output, "Since 2025-12-03, before 2026-01-02:"), "an --until alone reaches 30 days back from it, not from today: "+output)
}

func runGit(t *testing.T, root string, args ...string) {
	t.Helper()
	output, err := exec.Command("git", append([]string{"-C", root, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...).CombinedOutput()
	require.NoError(t, err, string(output))
}

func sessionEndHook(t *testing.T, session string, reason string) {
	t.Helper()
	input, err := json.Marshal(map[string]any{"reason": reason, "session_id": session})
	require.NoError(t, err)
	var stdout, stderr bytes.Buffer
	code := checkpointCommand(context.Background(), []string{"end"}, bytes.NewReader(input), &stdout, &stderr)
	require.Equal(t, 0, code, stderr.String())
	require.Empty(t, stdout.String()+stderr.String())
}

func setGate(t *testing.T, value string) {
	t.Helper()
	path := filepath.Join(os.Getenv("ELE_HOME"), "config.json")
	if value == "" {
		require.NoError(t, os.RemoveAll(path))
		return
	}
	require.NoError(t, os.WriteFile(path, []byte(`{"checkpoint_gate": `+value+`}`), 0o600))
}

func snapshotHook(t *testing.T) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := checkpointCommand(context.Background(), []string{"snapshot"}, strings.NewReader(`{"session_id":"`+hookSession+`"}`), &stdout, &stderr)
	require.Equal(t, 0, code, stderr.String())
	require.Empty(t, stdout.String()+stderr.String())
}

// transcriptFile writes a turn: a typed prompt (PROMPT:), a Bash call (BASH:), an Edit, NotebookEdit or Write of a path
// under the working directory (EDIT:, NOTEBOOK:, WRITE:), a skill call (SKILL:) or assistant text.
func transcriptFile(t *testing.T, entries ...string) string {
	t.Helper()
	tool := func(name string, input map[string]any) map[string]any {
		return map[string]any{"message": map[string]any{"content": []any{map[string]any{"input": input, "name": name, "type": "tool_use"}}, "role": "assistant"}, "type": "assistant"}
	}
	absolute := func(path string) string {
		path, err := filepath.Abs(path)
		require.NoError(t, err)
		return path
	}
	var lines bytes.Buffer
	for _, entry := range entries {
		var line map[string]any
		switch {
		case strings.HasPrefix(entry, "BASH:"):
			line = tool("Bash", map[string]any{"command": strings.TrimPrefix(entry, "BASH:")})
		case strings.HasPrefix(entry, "EDIT:"):
			line = tool("Edit", map[string]any{"file_path": absolute(strings.TrimPrefix(entry, "EDIT:"))})
		case strings.HasPrefix(entry, "NOTEBOOK:"):
			line = tool("NotebookEdit", map[string]any{"notebook_path": absolute(strings.TrimPrefix(entry, "NOTEBOOK:"))})
		case strings.HasPrefix(entry, "PROMPT:"):
			line = map[string]any{"isMeta": false, "message": map[string]any{"content": strings.TrimPrefix(entry, "PROMPT:"), "role": "user"}, "type": "user"}
		case strings.HasPrefix(entry, "SKILL:"):
			line = tool("Skill", map[string]any{"skill": strings.TrimPrefix(entry, "SKILL:")})
		case strings.HasPrefix(entry, "WRITE:"):
			line = tool("Write", map[string]any{"file_path": absolute(strings.TrimPrefix(entry, "WRITE:"))})
		default:
			line = map[string]any{"message": map[string]any{"content": []any{map[string]any{"text": entry, "type": "text"}}, "role": "assistant"}, "type": "assistant"}
		}
		encoded, err := json.Marshal(line)
		require.NoError(t, err)
		lines.Write(append(encoded, '\n'))
	}
	path := filepath.Join(t.TempDir(), "transcript.jsonl")
	require.NoError(t, os.WriteFile(path, lines.Bytes(), 0o600))
	return path
}

func writeTestFile(t *testing.T, root string, file string, content string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(filepath.Join(root, file)), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(root, file), []byte(content), 0o600))
}
