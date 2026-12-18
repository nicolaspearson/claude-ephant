package checkpoint

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestManifestMovesOnACIFileEditAndAWorkflowAddedBesideIt(t *testing.T) {
	root, _ := repository(t)
	writeFile(t, root, ".github/workflows/ci.yml", "jobs: {}\n")
	writeFile(t, root, "Taskfile.yml", "tasks: {}\n")
	input := `{"checks": [{"command": "task check", "forced": "task check FORCE=1", "kind": "test", "name": "check", "whole_tree": true}], "files": ["Taskfile.yml", ".github/workflows/ci.yml"]}`
	ctx := context.Background()

	_, err := StoreManifest(ctx, root, strings.NewReader(input), time.Now())
	require.NoError(t, err)
	manifest, moved, err := LoadManifest(ctx, root)
	require.NoError(t, err)
	require.Empty(t, moved)
	require.Equal(t, "task check FORCE=1", manifest.Checks[0].Forced)
	require.Equal(t, []string{".github/workflows/ci.yml", ".gitlab-ci.yml", "Taskfile.yml"}, manifest.Files)

	writeFile(t, root, "Taskfile.yml", "tasks: {check: {}}\n")
	_, moved, err = LoadManifest(ctx, root)
	require.NoError(t, err)
	require.Equal(t, []string{"Taskfile.yml"}, moved)

	_, err = StoreManifest(ctx, root, strings.NewReader(input), time.Now())
	require.NoError(t, err)
	writeFile(t, root, ".github/workflows/release.yml", "jobs: {}\n")
	_, moved, err = LoadManifest(ctx, root)
	require.NoError(t, err)
	require.Equal(t, []string{".github/workflows"}, moved)
}

func TestManifestStoresEachEditFormAndPrintsItBack(t *testing.T) {
	root, _ := repository(t)
	input := `{"checks": [{"command": "task lint", "forced": "task lint", "kind": "lint", "name": "lint", "whole_tree": true}],
		"edit": [
			{"fix": "gofmt -s -w {files}", "name": "gofmt", "ran": [0], "suffixes": [".go"]},
			{"file": "rumdl check {files}", "name": "rumdl", "suffixes": [".md"]},
			{"name": "vet", "package": "go vet {packages}", "suffixes": [".go"]}
		],
		"forms": 1}`
	ctx := context.Background()

	_, err := StoreManifest(ctx, root, strings.NewReader(input), time.Now())
	require.NoError(t, err)
	manifest, _, err := LoadManifest(ctx, root)
	require.NoError(t, err)
	require.Equal(t, editForms, manifest.Forms)
	require.Equal(t, []EditEntry{
		{Fix: "gofmt -s -w {files}", Name: "gofmt", RanStatuses: []int{0}, Suffixes: []string{".go"}},
		{File: "rumdl check {files}", Name: "rumdl", Suffixes: []string{".md"}},
		{Name: "vet", Package: "go vet {packages}", Suffixes: []string{".go"}},
	}, manifest.EditEntries)

	var printed strings.Builder
	manifest.Describe(&printed)
	require.Contains(t, printed.String(), "Edit hook, forms 1: 3 entries.\n"+
		"- gofmt (fixes files, .go): gofmt -s -w {files}\n  ran: exit 0\n"+
		"- rumdl (checks files, .md): rumdl check {files}\n"+
		"- vet (checks packages, .go): go vet {packages}\n")
}

func TestManifestWithoutFormsIsPrintedAsUnusedByTheHook(t *testing.T) {
	root, _ := repository(t)
	input := `{"checks": [{"command": "task lint", "forced": "task lint", "kind": "lint", "name": "lint", "whole_tree": true}]}`
	ctx := context.Background()

	_, err := StoreManifest(ctx, root, strings.NewReader(input), time.Now())
	require.NoError(t, err)
	manifest, _, err := LoadManifest(ctx, root)
	require.NoError(t, err)
	require.Empty(t, manifest.EditEntries)

	var printed strings.Builder
	manifest.Describe(&printed)
	require.Contains(t, printed.String(), "Edit hook: not derived with forms 1, so the hook will not use this manifest; --refresh re-derives it.\n")
	require.NotContains(t, printed.String(), "Edit hook, forms")
}

func TestStoreManifestRefusesAnIncompleteList(t *testing.T) {
	root, _ := repository(t)
	for name, input := range map[string]string{
		"a bare suffix":                             `{"checks": [], "edit": [{"file": "c {files}", "name": "a", "suffixes": ["go"]}], "forms": 1}`,
		"a check named twice":                       `{"checks": [{"command": "c", "forced": "c", "kind": "lint", "name": "a", "whole_tree": true}, {"command": "c", "forced": "c", "kind": "lint", "name": "a", "whole_tree": true}]}`,
		"a check with neither reads nor whole_tree": `{"checks": [{"command": "c", "forced": "c", "kind": "lint", "name": "a"}]}`,
		"a check with reads and whole_tree":         `{"checks": [{"command": "c", "forced": "c", "kind": "lint", "name": "a", "reads": ["*.go"], "whole_tree": true}]}`,
		"a check without a forced form":             `{"checks": [{"command": "c", "kind": "lint", "name": "a", "whole_tree": true}]}`,
		"a file form giving ran":                    `{"checks": [], "edit": [{"file": "c {files}", "name": "a", "ran": [0], "suffixes": [".go"]}], "forms": 1}`,
		"a file form with no placeholder":           `{"checks": [], "edit": [{"file": "c", "name": "a", "suffixes": [".go"]}], "forms": 1}`,
		"a file outside the root":                   `{"checks": [], "files": ["../ci.yml"]}`,
		"a fix with no placeholder":                 `{"checks": [], "edit": [{"fix": "c", "name": "a", "ran": [0], "suffixes": [".go"]}], "forms": 1}`,
		"a fix with no ran":                         `{"checks": [], "edit": [{"fix": "c {files}", "name": "a", "suffixes": [".go"]}], "forms": 1}`,
		"a forms number this binary does not know":  `{"checks": [], "forms": 2}`,
		"a name holding a space":                    `{"checks": [{"command": "c", "forced": "c", "kind": "lint", "name": "ele plan check", "whole_tree": true}]}`,
		"a package form with no placeholder":        `{"checks": [], "edit": [{"name": "a", "package": "c", "suffixes": [".go"]}], "forms": 1}`,
		"a per-package form with no placeholder":    `{"checks": [{"command": "c", "forced": "c", "kind": "test", "name": "a", "per_package": "go test", "whole_tree": true}]}`,
		"an edit entry named as a check":            `{"checks": [{"command": "c", "forced": "c", "kind": "lint", "name": "a", "whole_tree": true}], "edit": [{"file": "c {files}", "name": "a", "suffixes": [".go"]}], "forms": 1}`,
		"an edit entry with no form":                `{"checks": [], "edit": [{"name": "a", "suffixes": [".go"]}], "forms": 1}`,
		"an edit entry with no suffixes":            `{"checks": [], "edit": [{"file": "c {files}", "name": "a"}], "forms": 1}`,
		"an edit entry with two forms":              `{"checks": [], "edit": [{"file": "c {files}", "name": "a", "package": "c {packages}", "suffixes": [".go"]}], "forms": 1}`,
		"an edit entry without the forms number":    `{"checks": [], "edit": [{"file": "c {files}", "name": "a", "suffixes": [".go"]}]}`,
		"an unknown kind":                           `{"checks": [{"command": "c", "forced": "c", "kind": "vet", "name": "a", "whole_tree": true}]}`,
		"hashes the binary writes":                  `{"checks": [], "hashes": [{"hash": "x", "path": "y"}]}`,
	} {
		_, err := StoreManifest(context.Background(), root, strings.NewReader(input), time.Now())
		require.ErrorContains(t, err, "refused", name)
	}
}
