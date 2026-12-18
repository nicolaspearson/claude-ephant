package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nicolaspearson/claude-ephant/internal/checkpoint"
)

const (
	editFormatter = `for f in "$@"; do awk '{gsub(/  +/," ")}1' "$f" > "$f.tmp" && cat "$f.tmp" > "$f" && rm "$f.tmp"; done`
	editLinter    = `for f in "$@"; do echo "$f:1:1: lint finding in $f"; done; exit 1`
)

type editFixture struct {
	corp     string
	data     string
	personal string
}

type unreadInput struct {
	read bool
}

func TestEditCheckDoesNothingInARunTab(t *testing.T) {
	fixture := newEditFixture(t, `{"owners": {"corp": {"edit_checks": "format,lint"}}}`)
	t.Setenv("ELE_RUN", "run-1")
	input := &unreadInput{}

	output, code := runEditCheck(t, input)
	require.Equal(t, 0, code)
	require.Empty(t, output)
	require.False(t, input.read)
	require.NoDirExists(t, filepath.Join(fixture.data, "hook-versions"))
}

func TestEditCheckDoesNothingWithoutACurrentManifestDerivedWithTheForms(t *testing.T) {
	for name, prepare := range map[string]func(t *testing.T, fixture editFixture){
		"a manifest whose hash moved": func(t *testing.T, fixture editFixture) {
			storeEditManifest(t, fixture.corp, true)
			writeTestFile(t, fixture.corp, "Taskfile.yml", "tasks: {moved: {}}\n")
		},
		"a manifest with entries but no forms number": func(t *testing.T, fixture editFixture) {
			setManifestForms(t, fixture.corp, nil)
		},
		"a manifest with entries of a later forms number": func(t *testing.T, fixture editFixture) {
			setManifestForms(t, fixture.corp, 2)
		},
		"no manifest": func(*testing.T, editFixture) {},
	} {
		t.Run(name, func(t *testing.T) {
			fixture := newEditFixture(t, `{"owners": {"corp": {"edit_checks": "format,lint"}}}`)
			prepare(t, fixture)
			writeTestFile(t, fixture.corp, "a.txt", "a  = 1\n")

			output, code := runEditCheck(t, strings.NewReader(editBatch(t, fixture.corp, filepath.Join(fixture.corp, "a.txt"))))
			require.Equal(t, 0, code)
			require.Empty(t, output)
			require.Equal(t, "a  = 1\n", readTestFile(t, fixture.corp, "a.txt"))
		})
	}
}

func TestEditCheckDropsAFileOfAnOwnerWithoutTheOptionNoOwnerOrOutsideAnyRepository(t *testing.T) {
	fixture := newEditFixture(t, `{"owners": {"corp": {"edit_checks": "format,lint"}}}`)
	storeEditManifest(t, fixture.corp, true)
	storeEditManifest(t, fixture.personal, true)
	unowned := t.TempDir()
	runGit(t, unowned, "init", "-q")
	runGit(t, unowned, "commit", "-q", "--allow-empty", "-m", "first")
	unowned, err := checkpoint.Root(context.Background(), unowned)
	require.NoError(t, err)
	storeEditManifest(t, unowned, true)
	outside := filepath.Join(t.TempDir(), "loose.txt")
	writeTestFile(t, fixture.personal, "b.txt", "b  = 2\n")
	writeTestFile(t, unowned, "d.txt", "d  = 4\n")
	writeTestFile(t, filepath.Dir(outside), "loose.txt", "c  = 3\n")

	output, code := runEditCheck(t, strings.NewReader(editBatch(t, fixture.corp, filepath.Join(fixture.personal, "b.txt"), filepath.Join(unowned, "d.txt"), outside)))
	require.Equal(t, 0, code)
	require.Empty(t, output)
	require.Equal(t, "b  = 2\n", readTestFile(t, fixture.personal, "b.txt"))
	require.Equal(t, "d  = 4\n", readTestFile(t, unowned, "d.txt"))
	require.Equal(t, "c  = 3\n", readTestFile(t, filepath.Dir(outside), "loose.txt"))
}

func TestEditCheckFormatsAndHintsTheEditedFilesOfAnOptedInOwner(t *testing.T) {
	fixture := newEditFixture(t, `{"owners": {"corp": {"edit_checks": "format,lint"}}}`)
	storeEditManifest(t, fixture.corp, true)
	writeTestFile(t, fixture.corp, "a.txt", "a  = 1\n")
	writeTestFile(t, fixture.corp, "untouched.txt", "u  = 1\n")
	// A batch's Reads carry each file's content, which can pass 1 MiB.
	read := `{"tool_name": "Read", "tool_input": {"file_path": "/big"}, "tool_response": "` + strings.Repeat("x", 2<<20) + `"}`
	odd := `{"tool_name": "mcp__x", "tool_input": {"file_path": 7}, "tool_response": "ok"}`

	output, code := runEditCheck(t, strings.NewReader(editBatch(t, fixture.corp, filepath.Join(fixture.corp, "a.txt"), read, odd)))
	require.Equal(t, 0, code)
	var feedback editFeedback
	require.NoError(t, json.Unmarshal([]byte(output), &feedback), output)
	require.Equal(t, "PostToolBatch", feedback.HookSpecificOutput.HookEventName)
	require.Equal(t, "ele's edit checks, after this batch of edits:\nIn "+fixture.corp+":\n- a.txt was formatted by the repository's formatter.\n- lint: a.txt:1:1: lint finding in a.txt", feedback.HookSpecificOutput.AdditionalContext)
	require.Equal(t, "a = 1\n", readTestFile(t, fixture.corp, "a.txt"))
	require.Equal(t, "u  = 1\n", readTestFile(t, fixture.corp, "untouched.txt"))
	require.FileExists(t, filepath.Join(fixture.data, "hook-versions", hookSession))
}

func TestEditCheckLeavesBeforeReadingItsInputWithNoOwnerOptedIn(t *testing.T) {
	fixture := newEditFixture(t, `{"owners": {"corp": {"checkpoint_gate": false, "edit_checks": ""}}, "edit_checks": "format"}`)
	input := &unreadInput{}

	output, code := runEditCheck(t, input)
	require.Equal(t, 0, code)
	require.Empty(t, output)
	require.False(t, input.read)
	require.NoDirExists(t, filepath.Join(fixture.data, "hook-versions"))
}

func TestEditCheckRunsAFormOnlyForTheChecksTheOwnerTurnedOn(t *testing.T) {
	for options, want := range map[string][2]string{
		"format": {"a = 1\n", "- a.txt was formatted"},
		"lint":   {"a  = 1\n", "- lint: a.txt:1:1"},
	} {
		t.Run(options, func(t *testing.T) {
			fixture := newEditFixture(t, `{"owners": {"corp": {"edit_checks": "`+options+`"}}}`)
			storeEditManifest(t, fixture.corp, true)
			writeTestFile(t, fixture.corp, "a.txt", "a  = 1\n")

			output, code := runEditCheck(t, strings.NewReader(editBatch(t, fixture.corp, filepath.Join(fixture.corp, "a.txt"))))
			require.Equal(t, 0, code)
			require.Equal(t, want[0], readTestFile(t, fixture.corp, "a.txt"))
			require.Contains(t, output, want[1])
			require.Equal(t, 1, strings.Count(output, "\\n- "), output)
		})
	}
}

func TestEditCheckSaysNothingForABatchOfReadsOrInputItCannotRead(t *testing.T) {
	fixture := newEditFixture(t, `{"owners": {"corp": {"edit_checks": "format,lint"}}}`)
	storeEditManifest(t, fixture.corp, true)
	reads := editBatch(t, fixture.corp, `{"tool_name": "Read", "tool_input": {"file_path": "`+filepath.Join(fixture.corp, "Taskfile.yml")+`"}, "tool_response": "tasks"}`)
	writeTestFile(t, fixture.corp, "a.txt", "a  = 1\n")
	tooLarge := editBatch(t, fixture.corp, filepath.Join(fixture.corp, "a.txt"), `{"tool_name": "Read", "tool_input": {"file_path": "/big"}, "tool_response": "`+strings.Repeat("x", 16<<20)+`"}`)

	for name, input := range map[string]string{"a batch of Reads": reads, "input past 16 MiB holding an Edit": tooLarge, "malformed input": `{"session_id": `} {
		output, code := runEditCheck(t, strings.NewReader(input))
		require.Equal(t, 0, code, name)
		require.Empty(t, output, name)
	}
	require.Equal(t, "a  = 1\n", readTestFile(t, fixture.corp, "a.txt"))
}

func TestRunCheckpointCIReDerivesAManifestWithoutTheFormsForAnOptedInOwner(t *testing.T) {
	fixture := newEditFixture(t, `{"owners": {"personal": {"edit_checks": "lint"}}}`)
	storeEditManifest(t, fixture.corp, false)
	storeEditManifest(t, fixture.personal, false)

	t.Chdir(fixture.corp)
	output, code := runCheckpoint(t, "ci")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, "Edit hook: not derived with forms 1")
	t.Chdir(fixture.personal)
	output, code = runCheckpoint(t, "ci")
	require.Equal(t, 1, code, output)
	require.Contains(t, output, "re-derive: "+fixture.personal+"'s owner has edit_checks set and the manifest was not derived with the edit hook's forms")
}

func editBatch(t *testing.T, directory string, calls ...string) string {
	t.Helper()
	var entries []string
	for _, call := range calls {
		if strings.HasPrefix(call, "{") {
			entries = append(entries, call)
			continue
		}
		entries = append(entries, `{"tool_name": "Edit", "tool_input": {"file_path": "`+call+`"}, "tool_response": "The file `+call+` has been updated successfully."}`)
	}
	return `{"cwd": "` + directory + `", "session_id": "` + hookSession + `", "tool_calls": [` + strings.Join(entries, ", ") + `]}`
}

func newEditFixture(t *testing.T, config string) editFixture {
	t.Helper()
	home := t.TempDir()
	data := filepath.Join(home, "data")
	t.Setenv("ELE_HOME", data)
	t.Setenv("ELE_RUN", "")
	t.Setenv("CHECKPOINT_REVIEWED_DIR", filepath.Join(t.TempDir(), "reviewed"))
	repositories := map[string]string{}
	for _, owner := range []string{"corp", "personal"} {
		directory := filepath.Join(home, "w", owner, "repository")
		require.NoError(t, os.MkdirAll(directory, 0o700))
		runGit(t, directory, "init", "-q")
		writeTestFile(t, directory, "Taskfile.yml", "tasks: {}\n")
		runGit(t, directory, "add", "-A")
		runGit(t, directory, "commit", "-qm", "first")
		root, err := checkpoint.Root(context.Background(), directory)
		require.NoError(t, err)
		repositories[owner] = root
	}
	resolvedHome := filepath.Dir(filepath.Dir(filepath.Dir(repositories["corp"])))
	writeFile(t, filepath.Join(data, "owner-map.json"), `{"owners": ["corp", "personal"], "paths": {"`+filepath.Join(resolvedHome, "w", "corp")+`": "corp", "`+filepath.Join(resolvedHome, "w", "personal")+`": "personal"}}`)
	writeFile(t, filepath.Join(data, "config.json"), config)
	return editFixture{corp: repositories["corp"], data: data, personal: repositories["personal"]}
}

func readTestFile(t *testing.T, root string, name string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(root, name))
	require.NoError(t, err)
	return string(content)
}

func runEditCheck(t *testing.T, input io.Reader) (string, int) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := editCheck(context.Background(), nil, input, &stdout, &stderr)
	require.Empty(t, stderr.String())
	return stdout.String(), code
}

func setManifestForms(t *testing.T, root string, forms any) {
	t.Helper()
	storeEditManifest(t, root, true)
	file, err := checkpoint.ReviewedFile(context.Background(), root)
	require.NoError(t, err)
	content, err := os.ReadFile(file + ".ci")
	require.NoError(t, err)
	var manifest map[string]any
	require.NoError(t, json.Unmarshal(content, &manifest))
	manifest["forms"] = forms
	content, err = json.Marshal(manifest)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(file+".ci", content, 0o600))
}

func storeEditManifest(t *testing.T, root string, forms bool) {
	t.Helper()
	scripts := t.TempDir()
	writeTestFile(t, scripts, "fmt.sh", editFormatter+"\n")
	writeTestFile(t, scripts, "lint.sh", editLinter+"\n")
	manifest := map[string]any{
		"checks": []map[string]any{{"command": "task check", "forced": "task check", "kind": "test", "name": "check", "whole_tree": true}},
		"files":  []string{"Taskfile.yml"},
	}
	if forms {
		manifest["edit"] = []map[string]any{
			{"fix": "sh " + filepath.Join(scripts, "fmt.sh") + " {files}", "name": "fmt", "ran": []int{0}, "suffixes": []string{".txt"}},
			{"file": "sh " + filepath.Join(scripts, "lint.sh") + " {files}", "name": "lint", "suffixes": []string{".txt"}},
		}
		manifest["forms"] = 1
	}
	content, err := json.Marshal(manifest)
	require.NoError(t, err)
	_, err = checkpoint.StoreManifest(context.Background(), root, bytes.NewReader(content), time.Now())
	require.NoError(t, err)
}

func (u *unreadInput) Read([]byte) (int, error) {
	u.read = true
	return 0, os.ErrClosed
}
