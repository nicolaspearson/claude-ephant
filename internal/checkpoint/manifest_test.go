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

func TestStoreManifestRefusesAnIncompleteCheck(t *testing.T) {
	root, _ := repository(t)
	for name, input := range map[string]string{
		"a check named twice":                       `{"checks": [{"command": "c", "forced": "c", "kind": "lint", "name": "a", "whole_tree": true}, {"command": "c", "forced": "c", "kind": "lint", "name": "a", "whole_tree": true}]}`,
		"a check with neither reads nor whole_tree": `{"checks": [{"command": "c", "forced": "c", "kind": "lint", "name": "a"}]}`,
		"a check with reads and whole_tree":         `{"checks": [{"command": "c", "forced": "c", "kind": "lint", "name": "a", "reads": ["*.go"], "whole_tree": true}]}`,
		"a check without a forced form":             `{"checks": [{"command": "c", "kind": "lint", "name": "a", "whole_tree": true}]}`,
		"a file outside the root":                   `{"checks": [], "files": ["../ci.yml"]}`,
		"a name holding a space":                    `{"checks": [{"command": "c", "forced": "c", "kind": "lint", "name": "ele plan check", "whole_tree": true}]}`,
		"a per-package form with no placeholder":    `{"checks": [{"command": "c", "forced": "c", "kind": "test", "name": "a", "per_package": "go test", "whole_tree": true}]}`,
		"an unknown kind":                           `{"checks": [{"command": "c", "forced": "c", "kind": "vet", "name": "a", "whole_tree": true}]}`,
		"hashes the binary writes":                  `{"checks": [], "hashes": [{"hash": "x", "path": "y"}]}`,
	} {
		_, err := StoreManifest(context.Background(), root, strings.NewReader(input), time.Now())
		require.ErrorContains(t, err, "refused", name)
	}
}
