package checkpoint

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestConventionsFollowsImportsFourHopsDeep(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "CLAUDE.md", "@one.md\n")
	writeFile(t, root, "one.md", "@two.md\n")
	writeFile(t, root, "two.md", "@three.md\n")
	writeFile(t, root, "three.md", "@four.md\n")
	writeFile(t, root, "four.md", "@five.md\n")
	writeFile(t, root, "five.md", "\n")

	files, err := Conventions(root, "", nil)

	require.NoError(t, err)
	require.Equal(t, inRoot(root, "CLAUDE.md", "one.md", "two.md", "three.md", "four.md"), files)
}

func TestConventionsFollowsImportsReachedAgainByAShorterRoute(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "CLAUDE.md", "@one.md @four.md\n")
	writeFile(t, root, "one.md", "@two.md\n")
	writeFile(t, root, "two.md", "@three.md\n")
	writeFile(t, root, "three.md", "@four.md\n")
	writeFile(t, root, "four.md", "@five.md\n")
	writeFile(t, root, "five.md", "\n")

	files, err := Conventions(root, "", nil)

	require.NoError(t, err)
	require.Equal(t, inRoot(root, "CLAUDE.md", "one.md", "two.md", "three.md", "four.md", "five.md"), files)
}

func TestConventionsListsEachDirectoryFromTheRootDownWithItsLintFiles(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, ".golangci.yml", "\n")
	writeFile(t, root, "a/AGENTS.md", "\n")
	writeFile(t, root, "a/b/.editorconfig", "\n")
	writeFile(t, root, "c/CLAUDE.md", "\n")
	writeFile(t, root, "d/CLAUDE.md", "\n")

	files, err := Conventions(root, "", []string{"a/b/deleted.go", filepath.Join(root, "c/x.go")})

	require.NoError(t, err)
	require.Equal(t, inRoot(root, ".golangci.yml", "a/AGENTS.md", "a/b/.editorconfig", "c/CLAUDE.md"), files)
}

func TestConventionsRefusesAPathOutsideTheRoot(t *testing.T) {
	root := t.TempDir()

	_, err := Conventions(root, "", []string{"../elsewhere.go"})

	require.ErrorContains(t, err, "is not under")
}

func TestConventionsSkipsImportsInCodeSpansFencesAndMissingFiles(t *testing.T) {
	root := t.TempDir()
	writeFile(t, root, "CLAUDE.md", "Mention `see @span.md here` and @missing.md, mail a@fenced.md today.\n```\n~~~\n@fenced.md\n```\n- @sub/listed.md\n")
	writeFile(t, root, "span.md", "\n")
	writeFile(t, root, "fenced.md", "\n")
	writeFile(t, root, "sub/listed.md", "@../span.md\n")

	files, err := Conventions(root, "", nil)

	require.NoError(t, err)
	require.Equal(t, inRoot(root, "CLAUDE.md", "sub/listed.md", "span.md"), files)
}

func inRoot(root string, files ...string) []string {
	var paths []string
	for _, file := range files {
		paths = append(paths, filepath.Join(root, file))
	}
	return paths
}
