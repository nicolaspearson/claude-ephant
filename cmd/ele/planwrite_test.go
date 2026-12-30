package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nicolaspearson/claude-ephant/internal/checkpoint"
)

const (
	statusFile    = ".documentation/plans/build.md"
	statusContent = `---
kind: plan
created: 2026-10-17
---

## Actions

- [ ] parser: Parser
  - done when it parses
- [ ] wire: Wire
  - blocked: parser
  - done when wired
- [ ] Close the plan
`
)

var statusCommands = [][]string{
	{"tick", statusFile, "parser", "--claim", "it parses"},
	{"progress", statusFile, "wire", "--done", "read the code", "--next", "write the test"},
	{"inbox", statusFile, "from a test: rename a flag"},
	{"block", statusFile, "wire", "--remove", "parser"},
}

func TestRunPlanBlockWritesExtendsAndRemovesBlockedLines(t *testing.T) {
	root := statusRepository(t, "")

	output, code := runCommand(t, "plan", "block", statusFile, "parser", "--reason", "waiting on the vendor")
	require.Equal(t, 0, code, output)
	require.Equal(t, "Wrote parser's blocked: line in "+statusFile+". CLAUDE_CODE_SESSION_ID is unset, so nothing is recorded and --undo cannot revert it.\n", output)
	require.Contains(t, readStatus(t, root), "- [ ] parser: Parser\n  - blocked: waiting on the vendor\n  - done when it parses\n")

	output, code = runCommand(t, "plan", "block", statusFile, "wire", "other/item,", "parser;", "needs", "both")
	require.Equal(t, 0, code, output)
	require.Contains(t, readStatus(t, root), "- [ ] wire: Wire\n  - blocked: parser, other/item; needs both\n  - done when wired\n")

	output, code = runCommand(t, "plan", "block", statusFile, "wire", "--remove", "parser")
	require.Equal(t, 0, code, output)
	require.True(t, strings.HasPrefix(output, "Removed parser from wire's blocked: lines in "+statusFile+"."), output)
	require.Contains(t, readStatus(t, root), "- [ ] wire: Wire\n  - blocked: other/item; needs both\n")
	output, code = runCommand(t, "plan", "block", statusFile, "parser", "--remove")
	require.Equal(t, 0, code, output)
	require.True(t, strings.HasPrefix(output, "Deleted parser's blocked: lines in "+statusFile+"."), output)
	require.Contains(t, readStatus(t, root), "- [ ] parser: Parser\n  - done when it parses\n")

	output, code = runCommand(t, "plan", "block", statusFile, "wire", "waiting", "on", "vendor")
	require.Equal(t, 1, code, output)
	require.Equal(t, "ele: \"waiting on vendor\" is not an item name, <plan>/<item> or <project>/<plan>/<item>\n", output)

	output, code = runCommand(t, "plan", "block", statusFile, "wire", "--reason", "vendor, then us")
	require.Equal(t, 1, code, output)
	require.Equal(t, "ele: reason \"vendor, then us\" would read as a list of item names; give them as names\n", output)
	for _, both := range [][]string{{"parser;", "now", "--reason", "twice"}, {"parser", "--reason", "names and a reason"}} {
		output, code = runCommand(t, append([]string{"plan", "block", statusFile, "wire"}, both...)...)
		require.Equal(t, 2, code, output)
		require.Contains(t, output, "ele plan block <path> <item> --reason <text>")
	}
}

func TestRunPlanInboxAddsADatedEntry(t *testing.T) {
	root := statusRepository(t, "")

	output, code := runCommand(t, "plan", "inbox", statusFile, "from", "a", "test:", "rename", "a", "flag")
	require.Equal(t, 0, code, output)
	require.Equal(t, "Added an inbox entry to "+statusFile+". CLAUDE_CODE_SESSION_ID is unset, so nothing is recorded and --undo cannot revert it.\n", output)
	require.Equal(t, statusContent+"\n## Inbox\n\n- 2026-10-21, from a test: rename a flag\n", readStatus(t, root))
}

func TestRunPlanProgressWritesTheDatedPair(t *testing.T) {
	root := statusRepository(t, "")

	output, code := runCommand(t, "plan", "progress", statusFile, "parser", "--done", "read the code", "--next", "write the test")
	require.Equal(t, 0, code, output)
	require.Contains(t, readStatus(t, root), "- [ ] parser: Parser\n  - done when it parses\n  - as of 2026-10-21: read the code\n  - next: write the test\n- [ ] wire")
	output, code = runCommand(t, "plan", "progress", statusFile, "parser", "--done", "read the code")
	require.Equal(t, 2, code, output)
}

func TestRunPlanStatusUndoRevertsTheLastRecordedWriteToTheItem(t *testing.T) {
	root := statusRepository(t, "this-session")

	for _, write := range statusCommands {
		output, code := runCommand(t, append([]string{"plan"}, write...)...)
		require.Equal(t, 0, code, output)
		require.True(t, strings.HasSuffix(output, " Recorded for this session; --undo reverts it.\n"), output)
	}

	output, code := runCommand(t, "plan", "progress", statusFile, "wire", "--undo")
	require.Equal(t, 1, code, output)
	require.Equal(t, "ele: the last recorded write to wire of "+statusFile+" is a block write; ele plan block --undo reverts it\n", output)
	output, code = runCommand(t, "plan", "inbox", statusFile, "--undo")
	require.Equal(t, 0, code, output)
	require.Equal(t, "Deleted the inbox entry \"2026-10-21, from a test: rename a flag\" from "+statusFile+".\n", output)
	for _, undo := range [][]string{
		{"block", statusFile, "wire", "--undo"},
		{"progress", statusFile, "wire", "--undo"},
		{"tick", statusFile, "parser", "--undo"},
	} {
		output, code = runCommand(t, append([]string{"plan"}, undo...)...)
		require.Equal(t, 0, code, output)
	}
	require.Equal(t, statusContent+"\n## Inbox\n", readStatus(t, root))
	output, code = runCommand(t, "plan", "tick", statusFile, "parser", "--undo")
	require.Equal(t, 1, code, output)
	require.Equal(t, "ele: this session recorded no write to parser of "+statusFile+" to revert\n", output)

	output, code = runCommand(t, "plan", "tick", statusFile, "parser", "--claim", "it parses")
	require.Equal(t, 0, code, output)
	writeTestFile(t, root, statusFile, strings.Replace(readStatus(t, root), "  - done when it parses\n", "  - done when it parses, by hand\n", 1))
	output, code = runCommand(t, "plan", "tick", statusFile, "parser", "--undo")
	require.Equal(t, 1, code, output)
	require.Equal(t, "ele: parser changed since its last recorded write; put it back by hand from:\n- [ ] parser: Parser\n  - done when it parses\n", output)
}

func TestRunPlanStatusWritesAreReadBackAfterABranchAndAStartFreezeAndClearedByTheLog(t *testing.T) {
	root := statusRepository(t, "this-session")
	base := strings.TrimSpace(gitOutput(t, root, "rev-list", "--max-parents=0", "HEAD"))
	written := func(t *testing.T) []checkpoint.StatusWrite {
		t.Helper()
		writes, err := checkpoint.StatusWrites(context.Background(), root, "this-session")
		require.NoError(t, err)
		return writes
	}

	for _, write := range statusCommands {
		output, code := runCommand(t, append([]string{"plan"}, write...)...)
		require.Equal(t, 0, code, output)
	}
	want := []checkpoint.StatusWrite{
		{Changes: []checkpoint.FieldChange{{After: "- [x] parser: Parser", Before: "- [ ] parser: Parser", Field: "checkbox"}, {After: "  - asserted in the parser commit: it parses", Field: "tick"}}, Item: "parser", Kind: "tick", Plan: statusFile, Sequence: 1},
		{Changes: []checkpoint.FieldChange{{After: "  - as of 2026-10-21: read the code", Field: "as of"}, {After: "  - next: write the test", Field: "next"}}, Item: "wire", Kind: "progress", Plan: statusFile, Sequence: 2},
		{Changes: []checkpoint.FieldChange{{After: "- 2026-10-21, from a test: rename a flag", Field: "inbox"}}, Kind: "inbox", Plan: statusFile, Sequence: 3},
		{Changes: []checkpoint.FieldChange{{Before: "  - blocked: parser", Field: "blocked"}}, Item: "wire", Kind: "block", Plan: statusFile, Sequence: 4},
	}
	fields := func(writes []checkpoint.StatusWrite) []checkpoint.StatusWrite {
		for at := range writes {
			writes[at].At, writes[at].ItemAfter, writes[at].ItemBefore = time.Time{}, "", ""
		}
		return writes
	}

	output, code := runCheckpoint(t, "freeze", root, t.TempDir(), "--base", base, "--", statusFile)
	require.Equal(t, 0, code, output)
	require.Equal(t, want, fields(written(t)), "a branch-scope freeze keeps the record")
	output, code = runCheckpoint(t, "freeze", root, t.TempDir(), "--start", "--", statusFile)
	require.Equal(t, 0, code, output)
	require.Equal(t, want, fields(written(t)), "a start freeze keeps the record")
	require.Equal(t, "- [ ] wire: Wire\n  - blocked: parser\n  - done when wired\n  - as of 2026-10-21: read the code\n  - next: write the test", written(t)[3].ItemBefore)

	output, code = runCheckpoint(t, "record", root)
	require.Equal(t, 0, code, output)
	output, code = runCheckpointLog(t, logRecord, root)
	require.Equal(t, 0, code, output)
	require.Empty(t, written(t), "ele checkpoint log clears the record")
}

func TestRunPlanStatusWritesRecordNothingWithNoSession(t *testing.T) {
	root := statusRepository(t, "")
	for _, write := range statusCommands {
		output, code := runCommand(t, append([]string{"plan"}, write...)...)
		require.Equal(t, 0, code, output)
		require.True(t, strings.HasSuffix(output, " CLAUDE_CODE_SESSION_ID is unset, so nothing is recorded and --undo cannot revert it.\n"), output)
	}
	content := readStatus(t, root)
	for _, line := range []string{"- [x] parser: Parser", "  - asserted in the parser commit: it parses", "  - next: write the test", "- 2026-10-21, from a test: rename a flag"} {
		require.Contains(t, content, line+"\n")
	}
	require.NotContains(t, content, "blocked:")
	reviewed, err := os.ReadDir(os.Getenv("CHECKPOINT_REVIEWED_DIR"))
	require.True(t, err == nil || os.IsNotExist(err), err)
	for _, entry := range reviewed {
		require.False(t, strings.HasSuffix(entry.Name(), ".writes"), entry.Name())
	}
	output, code := runCommand(t, "plan", "tick", statusFile, "parser", "--undo")
	require.Equal(t, 1, code, output)
	require.Equal(t, "ele: CLAUDE_CODE_SESSION_ID is unset, so no write is recorded to revert\n", output)
}

func TestRunPlanTickChecksTheBoxAndWritesTheTickLine(t *testing.T) {
	root := statusRepository(t, "")

	output, code := runCommand(t, "plan", "tick", statusFile, "parser", "--claim", "it parses, at the unit boundary", "--commit", "wire")
	require.Equal(t, 0, code, output)
	require.Equal(t, "Ticked parser in "+statusFile+". CLAUDE_CODE_SESSION_ID is unset, so nothing is recorded and --undo cannot revert it.\n", output)
	require.Contains(t, readStatus(t, root), "- [x] parser: Parser\n  - done when it parses\n  - asserted in the wire commit: it parses, at the unit boundary\n- [ ] wire")

	output, code = runCommand(t, "plan", "check", statusFile)
	require.Equal(t, 1, code, output)
	require.NotContains(t, output, "tick line")
	output, code = runCommand(t, "plan", "tick", statusFile, "parser", "--claim", "again")
	require.Equal(t, 1, code, output)
	require.Equal(t, "ele: parser is already ticked\n", output)
	output, code = runCommand(t, "plan", "tick", statusFile, "nothing", "--claim", "it does")
	require.Equal(t, 1, code, output)
	require.Equal(t, "ele: no item named nothing\n", output)
	output, code = runCommand(t, "plan", "tick", statusFile, "wire")
	require.Equal(t, 2, code, output)
}

func gitOutput(t *testing.T, root string, args ...string) string {
	t.Helper()
	output, err := exec.Command("git", append([]string{"-C", root}, args...)...).Output()
	require.NoError(t, err)
	return string(output)
}

func readStatus(t *testing.T, root string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(root, statusFile))
	require.NoError(t, err)
	return string(content)
}

func statusRepository(t *testing.T, session string) string {
	t.Helper()
	root, _ := checkpointRepository(t)
	writeTestFile(t, root, statusFile, statusContent)
	runGit(t, root, "add", statusFile)
	runGit(t, root, "commit", "-qm", "plan")
	t.Setenv("CLAUDE_CODE_SESSION_ID", session)
	t.Setenv("ELE_HOME", t.TempDir())
	t.Setenv("ELE_RUN", "")
	t.Setenv("TMPDIR", t.TempDir())
	t.Chdir(root)
	return root
}
