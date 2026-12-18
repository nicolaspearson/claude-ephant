package editcheck

import (
	"context"
	"encoding/json"
	"errors"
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

	"github.com/nicolaspearson/claude-ephant/internal/checkpoint"
)

const (
	clean = "a = 1\nb = 2\nc = 3\nd = 4\ne = 5\nf = 6\ng = 7\nh = 8\n"
	// Collapses runs of spaces on every line, as a formatter realigns a block.
	formatter = `for f in "$@"; do awk '{gsub(/  +/," ")}1' "$f" > "$f.tmp" && cat "$f.tmp" > "$f" && rm "$f.tmp"; done`
)

func TestEditedFilesTakesTheEditAndWriteCallsThatChangedTheirFile(t *testing.T) {
	var input Input
	require.NoError(t, json.Unmarshal([]byte(`{"tool_calls": [
		{"tool_name": "Edit", "tool_input": {"file_path": "/r/a.go"}, "tool_response": "The file /r/a.go has been updated successfully."},
		{"tool_name": "Write", "tool_input": {"file_path": "/r/b.go"}, "tool_response": "File created successfully at: /r/b.go (file state is current in your context)"},
		{"tool_name": "Edit", "tool_input": {"file_path": "/r/a.go"}, "tool_response": "The file /r/a.go has been updated successfully."},
		{"tool_name": "Edit", "tool_input": {"file_path": "/r/c.go"}, "tool_response": "<tool_use_error>String to replace not found in file.</tool_use_error>"},
		{"tool_name": "Edit", "tool_input": {"file_path": "/r/d.go"}, "tool_response": "PreToolUse:Edit hook error: [ele]: no"},
		{"tool_name": "Read", "tool_input": {"file_path": "/r/e.go"}, "tool_response": "1\tpackage e"},
		{"tool_name": "Agent", "tool_input": {}, "tool_response": [{"type": "text", "text": "done"}]}
	]}`), &input))

	require.Equal(t, []string{"/r/a.go", "/r/b.go"}, EditedFiles(input))
}

func TestHintCutsPastTheBudgetSayingHowManyLinesWereLeftOut(t *testing.T) {
	result := Result{Root: "/r"}
	for index := range 400 {
		result.Findings = append(result.Findings, fmt.Sprintf("vet: a.go:%d:1: %s", index, strings.Repeat("x", 40)))
	}

	hint := Hint([]Result{result})
	require.LessOrEqual(t, units(hint), HintBudget)
	require.Contains(t, hint, "ele's edit checks, after this batch of edits:\nIn /r:\n- vet: a.go:0:1: ")
	require.Regexp(t, `\n\d+ more lines left out\.$`, hint)
	require.Empty(t, Hint([]Result{{Root: "/r"}}))
}

func TestRunFormatAndLintNameNoFileTheToolExcludes(t *testing.T) {
	root := repository(t, map[string]string{"vendor/a.txt": "a = 1\n"})
	writeText(t, root, "vendor/a.txt", "a  = 1\n")
	excludes := `for f in "$@"; do case "$f" in vendor/*) ;; *) echo "$f:1:1: finding";; esac; done`
	fix := checkpoint.EditEntry{Fix: scriptForm(t, `for f in "$@"; do case "$f" in vendor/*) ;; *) echo x > "$f";; esac; done`, "{files}"), Name: "fmt", RanStatuses: []int{0}, Suffixes: []string{".txt"}}
	lint := checkpoint.EditEntry{File: scriptForm(t, excludes, "{files}"), Name: "lint", Suffixes: []string{".txt"}}

	result := Run(context.Background(), withEntries(t, root, []string{CheckFormat, CheckLint}, []string{"vendor/a.txt"}, fix, lint), time.Now().Add(CallLimit))
	require.Equal(t, Result{Root: root}, result)
	require.Equal(t, "a  = 1\n", readText(t, root, "vendor/a.txt"))
}

func TestRunFormatKeepsAHunkBesideALineChangedSinceHead(t *testing.T) {
	root := repository(t, map[string]string{"a.txt": "a = 1\nb = 2\nc = 3\ndd  = 4\ne = 5\n"})
	writeText(t, root, "a.txt", "a = 1\nb = 2\nc = 3\ndd  = 4\neee = 44\ne = 5\n")

	result := Run(context.Background(), formatOnly(t, root, "a.txt"), time.Now().Add(CallLimit))
	require.Equal(t, []string{"a.txt"}, result.Formatted)
	require.Empty(t, result.Unformatted)
	require.Equal(t, "a = 1\nb = 2\nc = 3\ndd = 4\neee = 44\ne = 5\n", readText(t, root, "a.txt"))
}

func TestRunFormatKeepsTheResultOfAFormLeavingAChildRunning(t *testing.T) {
	root := repository(t, map[string]string{})
	writeText(t, root, "new.txt", "a  = 1\n")
	entry := checkpoint.EditEntry{Fix: scriptForm(t, formatter+"; sleep 30 &", "{files}"), Name: "fmt", RanStatuses: []int{0}, Suffixes: []string{".txt"}}
	started := time.Now()

	result := Run(context.Background(), withEntries(t, root, []string{CheckFormat}, []string{"new.txt"}, entry), time.Now().Add(CallLimit))
	require.Equal(t, []string{"new.txt"}, result.Formatted)
	require.Equal(t, "a = 1\n", readText(t, root, "new.txt"))
	require.Less(t, time.Since(started), 2*time.Second)
}

func TestRunFormatLeavesAFileAnotherWriterChangedAsItIs(t *testing.T) {
	root := repository(t, map[string]string{"a.txt": "a  = 1\n" + clean})
	writeText(t, root, "a.txt", "a  = 1\n"+strings.Replace(clean, "h = 8", "h  = 88", 1))
	beforePutBack = func(file string) { require.NoError(t, os.WriteFile(file, []byte("theirs\n"), 0o600)) }
	t.Cleanup(func() { beforePutBack = func(string) {} })

	result := Run(context.Background(), formatOnly(t, root, "a.txt"), time.Now().Add(CallLimit))
	require.Empty(t, result.Formatted)
	require.Empty(t, result.Unformatted)
	require.Equal(t, "theirs\n", readText(t, root, "a.txt"))
}

func TestRunFormatPutsBackAFileNamedInACaseGitDoesNotKnow(t *testing.T) {
	root := repository(t, map[string]string{"a.txt": clean})
	if _, err := os.Stat(filepath.Join(root, "A.txt")); err != nil {
		t.Skip("the disk tells A.txt from a.txt")
	}
	edited := strings.Replace(clean, "h = 8", "h  = 88", 1)
	writeText(t, root, "a.txt", edited)

	result := Run(context.Background(), formatOnly(t, root, "A.txt"), time.Now().Add(CallLimit))
	require.Equal(t, Result{Root: root}, result)
	require.Equal(t, edited, readText(t, root, "a.txt"))
}

func TestRunFormatPutsBackAFileNearTheEditWhateverTheUsersHunkContext(t *testing.T) {
	root := repository(t, map[string]string{"a.txt": "a = 1\nb = 2\nc = 3\nd = 4\ne  = 5\nf = 6\ng = 7\nh = 8\n"})
	edited := "a = 1\nb  = 22\nc = 3\nd = 4\ne  = 5\nf = 6\ng = 7\nh = 8\n"
	writeText(t, root, "a.txt", edited)
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "diff.interHunkContext")
	t.Setenv("GIT_CONFIG_VALUE_0", "3")

	result := Run(context.Background(), formatOnly(t, root, "a.txt"), time.Now().Add(CallLimit))
	require.Equal(t, []string{"a.txt"}, result.Unformatted)
	require.Equal(t, edited, readText(t, root, "a.txt"))
}

func TestRunFormatPutsBackAFileOfAFailedDiffUnnamed(t *testing.T) {
	root := repository(t, map[string]string{"a.txt": clean})
	edited := strings.Replace(clean, "h = 8", "h  = 88", 1)
	writeText(t, root, "a.txt", edited)
	git, err := exec.LookPath("git")
	require.NoError(t, err)
	shadow := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(shadow, "git"), []byte("#!/bin/sh\ncase \"$*\" in *--no-index*) exit 2;; esac\nexec '"+git+"' \"$@\"\n"), 0o700))
	t.Setenv("PATH", shadow+string(os.PathListSeparator)+os.Getenv("PATH"))

	result := Run(context.Background(), formatOnly(t, root, "a.txt"), time.Now().Add(CallLimit))
	require.Equal(t, Result{Root: root}, result)
	require.Equal(t, edited, readText(t, root, "a.txt"))
}

func TestRunFormatPutsBackAFileWhoseFormatterChangedALineAwayFromTheEdit(t *testing.T) {
	root := repository(t, map[string]string{"a.txt": "a  = 1\n" + clean})
	edited := "a  = 1\n" + strings.Replace(clean, "h = 8", "h  = 88", 1)
	writeText(t, root, "a.txt", edited)

	result := Run(context.Background(), formatOnly(t, root, "a.txt"), time.Now().Add(CallLimit))
	require.Empty(t, result.Formatted)
	require.Equal(t, []string{"a.txt"}, result.Unformatted)
	require.Equal(t, edited, readText(t, root, "a.txt"))
	require.Contains(t, Hint([]Result{result}), "- a.txt is left as edited: the formatter's result was put back, as it removed the file or changed lines away from those changed since HEAD.")
}

func TestRunFormatPutsBackAnIgnoredFileUnnamed(t *testing.T) {
	root := repository(t, map[string]string{".gitignore": "ignored.txt\n"})
	writeText(t, root, "ignored.txt", "a  = 1\n")

	result := Run(context.Background(), formatOnly(t, root, "ignored.txt"), time.Now().Add(CallLimit))
	require.Equal(t, Result{Root: root}, result)
	require.Equal(t, "a  = 1\n", readText(t, root, "ignored.txt"))
}

func TestRunFormatPutsEveryFileBackWhenTheFormatterFailsOrIsStopped(t *testing.T) {
	for name, script := range map[string]string{
		"deleted the file and failed": `rm -f "$@"; exit 3`,
		"exit 3":                      formatter + "; exit 3",
		"stopped":                     formatter + `; sleep 30 & echo $! > "` + "PIDFILE" + `"; wait`,
	} {
		t.Run(name, func(t *testing.T) {
			root := repository(t, map[string]string{"a.txt": clean})
			edited := strings.Replace(clean, "h = 8", "h  = 88", 1)
			writeText(t, root, "a.txt", edited)
			pidFile := filepath.Join(t.TempDir(), "pid")
			script = strings.ReplaceAll(script, "PIDFILE", pidFile)
			previous := CheckLimit
			CheckLimit = 500 * time.Millisecond
			t.Cleanup(func() { CheckLimit = previous })

			result := Run(context.Background(), withEntries(t, root, []string{CheckFormat}, []string{"a.txt"}, checkpoint.EditEntry{Fix: scriptForm(t, script, "{files}"), Name: "fmt", RanStatuses: []int{0}, Suffixes: []string{".txt"}}), time.Now().Add(CallLimit))
			require.Empty(t, result.Formatted)
			require.Empty(t, result.Unformatted)
			require.Equal(t, edited, readText(t, root, "a.txt"))
			if name == "stopped" {
				content, err := os.ReadFile(pidFile)
				require.NoError(t, err)
				pid, err := strconv.Atoi(strings.TrimSpace(string(content)))
				require.NoError(t, err)
				// A killed child is reaped by init in its own time, a zombie answering kill 0 until then.
				require.Eventually(t, func() bool { return errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) }, 5*time.Second, 50*time.Millisecond, "the formatter's child still runs")
			}
		})
	}
}

func TestRunFormatRestoresAndNamesAFileARunningFormatterRemoved(t *testing.T) {
	root := repository(t, map[string]string{"a.txt": clean})
	edited := strings.Replace(clean, "h = 8", "h  = 88", 1)
	writeText(t, root, "a.txt", edited)
	entry := checkpoint.EditEntry{Fix: scriptForm(t, `rm -f "$@"`, "{files}"), Name: "fmt", RanStatuses: []int{0}, Suffixes: []string{".txt"}}

	result := Run(context.Background(), withEntries(t, root, []string{CheckFormat}, []string{"a.txt"}, entry), time.Now().Add(CallLimit))
	require.Equal(t, []string{"a.txt"}, result.Unformatted)
	require.Equal(t, edited, readText(t, root, "a.txt"))
}

func TestRunFormatRewritesANewFileWholeAndOnlyTheEditedFiles(t *testing.T) {
	root := repository(t, map[string]string{"old.txt": "x  = 1\n"})
	writeText(t, root, "new.txt", "a  = 1\nb  = 2\n")

	result := Run(context.Background(), formatOnly(t, root, "new.txt"), time.Now().Add(CallLimit))
	require.Equal(t, []string{"new.txt"}, result.Formatted)
	require.Equal(t, "a = 1\nb = 2\n", readText(t, root, "new.txt"))
	require.Equal(t, "x  = 1\n", readText(t, root, "old.txt"))
}

func TestRunFormatRunsNoEntryWithoutAFixingForm(t *testing.T) {
	root := repository(t, map[string]string{"a.txt": "a = 1\n"})
	writeText(t, root, "a.txt", "a  = 1\n")
	marker := filepath.Join(t.TempDir(), "ran")
	lint := checkpoint.EditEntry{File: scriptForm(t, `touch "`+marker+`"`, "{files}"), Name: "lint", Suffixes: []string{".txt"}}

	result := Run(context.Background(), withEntries(t, root, []string{CheckFormat}, []string{"a.txt"}, lint), time.Now().Add(CallLimit))
	require.Equal(t, Result{Root: root}, result)
	require.NoFileExists(t, marker)
}

func TestRunLintKeepsTheLinesNamingAnEditedFile(t *testing.T) {
	root := repository(t, map[string]string{"a.md": "# a\n", "b.md": "# b\n", "p/c.go": "package p\n"})
	lint := checkpoint.EditEntry{File: scriptForm(t, `for f in "$@"; do echo "$f:1:1: [MD1] from $f"; done; echo "b.md:2:1: [MD2] unedited"; exit 1`, "{files}"), Name: "rumdl", Suffixes: []string{".md"}}
	vet := checkpoint.EditEntry{Name: "vet", Package: scriptForm(t, `echo "p/d.go:3:1: unedited file of the package"; exit 1`, "{packages}"), Suffixes: []string{".go"}}
	fix := checkpoint.EditEntry{Fix: scriptForm(t, formatter, "{files}"), Name: "fmt", RanStatuses: []int{0}, Suffixes: []string{".md"}}
	writeText(t, root, "a.md", "#  a\n")

	result := Run(context.Background(), withEntries(t, root, []string{CheckLint}, []string{"a.md", "p/c.go"}, fix, lint, vet), time.Now().Add(CallLimit))
	require.Equal(t, []string{"rumdl: a.md:1:1: [MD1] from a.md"}, result.Findings)
	require.Empty(t, result.Formatted)
	require.Equal(t, "#  a\n", readText(t, root, "a.md"))
}

func TestRunLintReadsNoFindingFromARunNamingNoEditedFile(t *testing.T) {
	root := repository(t, map[string]string{"a.md": "# a\n"})
	for name, script := range map[string]string{
		"a clean run printing a line naming no file": `echo "Success: No issues found in 1 file"`,
		"a failed run naming no file at all":         `echo "panic: config not found" >&2; exit 2`,
	} {
		entry := checkpoint.EditEntry{File: scriptForm(t, script, "{files}"), Name: "lint", Suffixes: []string{".md"}}
		result := Run(context.Background(), withEntries(t, root, []string{CheckLint}, []string{"a.md"}, entry), time.Now().Add(CallLimit))
		require.Empty(t, result.Findings, name)
	}
}

func TestRunLintRunsNoEntryWhoseSuffixesTakeNoEditedFile(t *testing.T) {
	root := repository(t, map[string]string{"a.md": "# a\n"})
	marker := filepath.Join(t.TempDir(), "ran")
	vet := checkpoint.EditEntry{Name: "vet", Package: scriptForm(t, `touch "`+marker+`"`, "{packages}"), Suffixes: []string{".go"}}

	Run(context.Background(), withEntries(t, root, []string{CheckLint, CheckFormat}, []string{"a.md"}, vet), time.Now().Add(CallLimit))
	require.NoFileExists(t, marker)
}

func formatOnly(t *testing.T, root string, files ...string) Repository {
	t.Helper()
	return withEntries(t, root, []string{CheckFormat}, files, checkpoint.EditEntry{Fix: scriptForm(t, formatter, "{files}"), Name: "fmt", RanStatuses: []int{0}, Suffixes: []string{".txt"}})
}

func readText(t *testing.T, root string, name string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(root, name))
	require.NoError(t, err)
	return string(content)
}

func repository(t *testing.T, files map[string]string) string {
	t.Helper()
	directory := t.TempDir()
	runGit(t, directory, "init", "-q")
	for name, content := range files {
		writeText(t, directory, name, content)
	}
	runGit(t, directory, "add", "-A")
	runGit(t, directory, "commit", "-q", "--allow-empty", "-m", "first")
	root, err := checkpoint.Root(context.Background(), directory)
	require.NoError(t, err)
	return root
}

func runGit(t *testing.T, root string, args ...string) {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", root, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	output, err := command.CombinedOutput()
	require.NoError(t, err, string(output))
}

func scriptForm(t *testing.T, script string, placeholder string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "form.sh")
	require.NoError(t, os.WriteFile(path, []byte(script+"\n"), 0o600))
	return "sh '" + path + "' " + placeholder
}

func withEntries(t *testing.T, root string, checks []string, files []string, entries ...checkpoint.EditEntry) Repository {
	t.Helper()
	absolute := make([]string, 0, len(files))
	for _, name := range files {
		absolute = append(absolute, filepath.Join(root, name))
	}
	return Repository{Checks: checks, Files: absolute, Manifest: checkpoint.Manifest{EditEntries: entries, Forms: 1}, Root: root}
}

func writeText(t *testing.T, root string, name string, content string) {
	t.Helper()
	path := filepath.Join(root, name)
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
}
