package checkpoint

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestReadScopeAgainstABaseListsTheCommitsAndTheWorkingTree(t *testing.T) {
	root := project(t)
	pushed := head(t, root)
	writeFile(t, root, "committed.go", "package main\n")
	runGit(t, root, "add", "committed.go")
	runGit(t, root, "commit", "-qm", "committed")
	writeFile(t, root, "main.go", "package main // edited\n")

	scope := readScope(t, root, pushed)
	require.Equal(t, []string{"committed.go", "main.go"}, scope.Paths)
	require.Equal(t, "change list against "+pushed+", 2 paths, 3 lines, untracked marked ?:\n  committed.go\n  main.go\nstaged differently: none\nrenamed: none\n", written(scope, root))
}

func TestReadScopeKeepsAPathStagedDifferentlyWhoseWorkingCopyIsBackAtHEAD(t *testing.T) {
	root := project(t)
	writeFile(t, root, "main.go", "package main // staged\n")
	runGit(t, root, "add", "main.go")
	writeFile(t, root, "main.go", "package main\n")

	scope := readScope(t, root, "HEAD")
	require.Empty(t, scope.Paths)
	require.Equal(t, []string{"main.go"}, scope.Staged)
	require.Contains(t, written(scope, root), "\nstaged differently: main.go\n", "a clean change list still names the staged copy no commit of it would take")
}

func TestReadScopeLeavesOffElesDataDirectory(t *testing.T) {
	root := project(t)
	t.Setenv("ELE_HOME", filepath.Join(root, "data"))
	writeFile(t, root, "data/notes/one.md", "note\n")
	writeFile(t, root, "new.go", "package main\n")

	require.Equal(t, []string{"new.go"}, readScope(t, root, "HEAD").Paths)
}

func TestReadScopeListsRenamesUntrackedFilesAndPathsStagedDifferently(t *testing.T) {
	root := project(t)
	// Read as an entry, the old path would refuse as unmerged.
	writeFile(t, root, "UU.go", "package main\n\nfunc old() {}\n")
	writeFile(t, root, "staged.go", "package main\n")
	runGit(t, root, "add", "UU.go", "staged.go")
	runGit(t, root, "commit", "-qm", "two")
	runGit(t, root, "mv", "UU.go", "renamed.go")
	writeFile(t, root, "staged.go", "package main // staged\n")
	runGit(t, root, "add", "staged.go")
	writeFile(t, root, "staged.go", "package main // then edited\n")
	writeFile(t, root, "fresh/inner/one.go", "package inner\n")
	writeFile(t, root, "fresh/two.go", "package fresh\n")

	scope := readScope(t, root, "HEAD")
	require.Equal(t, []string{"UU.go", "fresh/inner/one.go", "fresh/two.go", "renamed.go", "staged.go"}, scope.Paths)
	require.Equal(t, []string{"staged.go"}, scope.Staged)
	require.Equal(t, [][2]string{{"UU.go", "renamed.go"}}, scope.Renamed)
	require.Equal(t, "change list against HEAD, 5 paths, 4 lines, untracked marked ?:\n  UU.go\n? fresh/inner/one.go\n? fresh/two.go\n  renamed.go\n  staged.go\nstaged differently: staged.go\nrenamed: UU.go -> renamed.go\n", written(scope, root))
}

func TestReadScopeOnACleanTreeCountsTheCommitsAheadOfItsBase(t *testing.T) {
	root := project(t)
	require.Equal(t, "nothing changed in "+root+"; commits ahead unknown: no upstream or origin/HEAD shares history with HEAD\n", written(readScope(t, root, "HEAD"), root))

	runGit(t, root, "update-ref", "refs/remotes/origin/main", head(t, root))
	runGit(t, root, "symbolic-ref", "refs/remotes/origin/HEAD", "refs/remotes/origin/main")
	runGit(t, root, "commit", "-q", "--allow-empty", "-m", "one")
	runGit(t, root, "commit", "-q", "--allow-empty", "-m", "two")
	require.Equal(t, "nothing changed in "+root+"; 2 commits ahead of the upstream, else origin/HEAD\n", written(readScope(t, root, "HEAD"), root))
	require.Equal(t, "nothing changed in "+root+" against HEAD~2\n", written(readScope(t, root, "HEAD~2"), root))
}

func TestReadScopeRefusesABaseThatIsNotACommit(t *testing.T) {
	root := project(t)
	for _, against := range []string{"main.go", "--cached", "missing"} {
		_, err := ReadScope(context.Background(), root, against)
		require.EqualError(t, err, against+" is not a commit in "+root)
	}
}

func TestReadScopeRefusesATreeMidMerge(t *testing.T) {
	root := project(t)
	branch := strings.TrimSpace(gitOutput(t, root, "branch", "--show-current"))
	runGit(t, root, "checkout", "-qb", "other")
	writeFile(t, root, "main.go", "package main // other\n")
	runGit(t, root, "commit", "-qam", "other")
	runGit(t, root, "checkout", "-q", branch)
	writeFile(t, root, "main.go", "package main // ours\n")
	runGit(t, root, "commit", "-qam", "ours")
	// Without an identity, merge refuses before it conflicts.
	_, err := git(context.Background(), root, "-c", "user.name=t", "-c", "user.email=t@example.com", "merge", "-q", "other")
	require.Error(t, err)
	require.NotEmpty(t, gitOutput(t, root, "ls-files", "-u"), "the merge conflicts")

	_, err = ReadScope(context.Background(), root, "HEAD")
	require.EqualError(t, err, root+" has unmerged paths, a conflict still being resolved: main.go; this is not a checkpoint")
}

func TestReadScopeSkipsTheOldPathOfARenameInTheWorkingTree(t *testing.T) {
	root := project(t)
	writeFile(t, root, "README.md", "# readme\n\nsome text that stays the same\n")
	runGit(t, root, "add", "README.md")
	runGit(t, root, "commit", "-qm", "readme")
	require.NoError(t, os.Rename(filepath.Join(root, "README.md"), filepath.Join(root, "moved.md")))
	runGit(t, root, "add", "-N", "moved.md")
	writeFile(t, root, "zz.go", "package main\n")

	scope := readScope(t, root, "HEAD")
	require.True(t, scope.Untracked["zz.go"], "the entry after the rename's old path is read, not skipped")
	require.Contains(t, scope.Paths, "zz.go")
}

func readScope(t *testing.T, root string, against string) Scope {
	t.Helper()
	scope, err := ReadScope(context.Background(), root, against)
	require.NoError(t, err)
	return scope
}

func written(scope Scope, root string) string {
	var output bytes.Buffer
	scope.Write(&output, root)
	return output.String()
}
