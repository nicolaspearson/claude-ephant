package checkpoint

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const session = "this-session"

func TestCloseEndsOnlyThisSessionsRun(t *testing.T) {
	root := project(t)
	writeFile(t, root, "main.go", "package main // one\n")
	freeze(t, root, FreezeOptions{}, "main.go")
	freeze(t, root, FreezeOptions{Session: "another-session"}, "main.go")

	require.NoError(t, Close(context.Background(), root, session))

	require.False(t, Open(context.Background(), root, session))
	require.True(t, Open(context.Background(), root, "another-session"))
	require.Error(t, Close(context.Background(), root, ""))
}

func TestFingerprintHashesASymlinkByItsLinkText(t *testing.T) {
	root := project(t)
	writeFile(t, root, "a.txt", "same\n")
	writeFile(t, root, "b.txt", "same\n")
	require.NoError(t, os.Symlink("a.txt", filepath.Join(root, "link")))
	runGit(t, root, "add", "a.txt", "b.txt", "link")
	runGit(t, root, "commit", "-qm", "link")
	require.NoError(t, os.Remove(filepath.Join(root, "link")))
	require.NoError(t, os.Symlink("b.txt", filepath.Join(root, "link")))
	runGit(t, root, "add", "link")
	require.Equal(t, []StatePath{{Hash: strings.TrimSpace(gitOutput(t, root, "rev-parse", ":link")), Path: "link"}}, state(t, root).Paths, "the link's blob, as git hashes it")

	require.NoError(t, os.Symlink("nowhere", filepath.Join(root, "dangling")))
	before := fingerprint(t, root)
	require.NoError(t, os.Remove(filepath.Join(root, "dangling")))
	require.NoError(t, os.Symlink("elsewhere", filepath.Join(root, "dangling")))
	require.NotEqual(t, before, fingerprint(t, root), "a dangling link retargeted")
}

func TestFingerprintHoldsAPathWithANewline(t *testing.T) {
	root := project(t)
	names := []string{"\"quoted.txt", "Icon\r", "new\nline.txt"}
	for index, name := range names {
		writeFile(t, root, name, fmt.Sprintf("%d\n", index))
	}

	now := state(t, root)

	var want []StatePath
	for _, name := range names {
		want = append(want, StatePath{Hash: strings.TrimSpace(gitOutput(t, root, "hash-object", "--", name)), Path: name})
	}
	require.Equal(t, want, now.Paths)
	require.Equal(t, now, parseState(string(now.Bytes())))
}

func TestFingerprintSeesStagedFilesBeforeTheFirstCommit(t *testing.T) {
	root, _ := repository(t)
	runGit(t, root, "update-ref", "-d", "HEAD")
	writeFile(t, root, "staged.go", "package staged\n")
	runGit(t, root, "add", "staged.go")

	paths, _ := DirtyPaths(context.Background(), root)

	require.Equal(t, []string{"staged.go"}, paths)
}

func TestFingerprintSurvivesStagingAndMovesOnAnEdit(t *testing.T) {
	root := project(t)
	writeFile(t, root, "main.go", "package main // one\n")
	before := fingerprint(t, root)

	runGit(t, root, "add", "main.go")
	require.Equal(t, before, fingerprint(t, root))

	writeFile(t, root, "main.go", "package main // two\n")
	require.NotEqual(t, before, fingerprint(t, root))
}

func TestMatchGlobMatchesAsBashDoes(t *testing.T) {
	for glob, cases := range map[string]map[string]bool{
		"*":           {"": true, "a/b": true},
		"**x":         {"ax": true, "x": true, "xa": false},
		"*.md":        {"a.go": false, "a.md": true, "deck/a.md": true},
		"*a*b":        {"ab": true, "ba": false, "xaybz": false, "xaybzb": true},
		"?*?":         {"a": false, "ab": true, "abc": true},
		"[!]]":        {"]": false, "x": true},
		"[!q]*":       {"q": false, "x": true},
		"[[:digit:]]": {"7": true, "x": false},
		"[]a]":        {"]": true, "a": true, "b": false},
		"[a-c]?":      {"b": false, "bz": true, "dz": false},
		"[x":          {"[x": true, "x": false},
		`\*`:          {"*": true, "x": false},
	} {
		for text, want := range cases {
			require.Equal(t, want, MatchGlob(glob, text), "%q against %q", glob, text)
		}
	}
}

func TestMatchGlobStaysFastOnManyStars(t *testing.T) {
	done := make(chan bool, 1)
	go func() { done <- MatchGlob("*a*a*a*a*a*a*b", strings.Repeat("a", 200)) }()
	select {
	case matched := <-done:
		require.False(t, matched)
	case <-time.After(time.Second):
		t.Fatal("MatchGlob took over a second")
	}
}

func TestMovedPathsIgnoresTheUsersGitActionsAndSeesTheTurnsEdits(t *testing.T) {
	for name, test := range map[string]struct {
		before func(root string)
		during func(root string)
		moved  []string
	}{
		"agent reverted a dirty file": {
			before: func(root string) { writeFile(t, root, "main.go", "package main // dirty\n") },
			during: func(root string) { runGit(t, root, "checkout", "-q", "--", "main.go") },
			moved:  []string{"main.go"},
		},
		"untracked file content changed": {
			before: func(root string) { writeFile(t, root, "notes.txt", "one\n") },
			during: func(root string) { writeFile(t, root, "notes.txt", "two\n") },
			moved:  []string{"notes.txt"},
		},
		"user committed a dirty file": {
			before: func(root string) { writeFile(t, root, "main.go", "package main // dirty\n") },
			during: func(root string) { runGit(t, root, "commit", "-qam", "wip") },
		},
		"user staged a dirty file": {
			before: func(root string) { writeFile(t, root, "main.go", "package main // dirty\n") },
			during: func(root string) { runGit(t, root, "add", "main.go") },
		},
		"user staged an untracked file": {
			before: func(root string) { writeFile(t, root, "new.go", "new\n") },
			during: func(root string) { runGit(t, root, "add", "new.go") },
		},
	} {
		t.Run(name, func(t *testing.T) {
			root := project(t)
			test.before(root)
			baseline := state(t, root)
			test.during(root)

			require.Equal(t, test.moved, MovedPaths(baseline, state(t, root)))
		})
	}
}

func TestOpenHoldsTheRunForTheWholeWindow(t *testing.T) {
	root := project(t)
	writeFile(t, root, "main.go", "package main // one\n")
	freeze(t, root, FreezeOptions{}, "main.go")
	run, err := RunFile(context.Background(), root, session)
	require.NoError(t, err)

	inside := time.Now().Add(-119*time.Minute - 30*time.Second)
	require.NoError(t, os.Chtimes(run+".open", inside, inside))
	require.True(t, Open(context.Background(), root, session), "119.5 minutes into a 120-minute window")

	past := time.Now().Add(-120 * time.Minute)
	require.NoError(t, os.Chtimes(run+".open", past, past))
	require.False(t, Open(context.Background(), root, session))
}

func TestOptedOutNeedsEveryMovedPathExempted(t *testing.T) {
	root := project(t)
	require.NoError(t, Optout(context.Background(), root, session, []string{"deck/*"}))

	require.True(t, OptedOut(context.Background(), root, session, []string{"deck/one.md", "deck/two/three.md"}))
	require.False(t, OptedOut(context.Background(), root, session, []string{"deck/one.md", "main.go"}))
	require.False(t, OptedOut(context.Background(), root, "another-session", []string{"deck/one.md"}))
	require.ErrorContains(t, Optout(context.Background(), root, "", []string{"deck/*"}), "CLAUDE_CODE_SESSION_ID is unset")
}

func TestRecordCarriesAReviewedDeletion(t *testing.T) {
	root := project(t)
	require.NoError(t, os.Remove(filepath.Join(root, "main.go")))
	freeze(t, root, FreezeOptions{}, "main.go")
	require.NoError(t, Record(context.Background(), root, session))
	writeFile(t, root, "b.go", "package main // b\n")
	freeze(t, root, FreezeOptions{Session: "another-session"}, "b.go")

	require.NoError(t, Record(context.Background(), root, "another-session"))

	require.True(t, Covered(context.Background(), root, state(t, root), []string{"main.go"}))
	require.True(t, Reviewed(context.Background(), root))
	copied, ok := ReviewedBytes(context.Background(), root, "main.go")
	require.True(t, ok)
	require.Equal(t, devNull, copied)
}

func TestRecordCarriesAnotherSessionsEntryUntilItsBytesMove(t *testing.T) {
	root := project(t)
	writeFile(t, root, "a.go", "package main // a\n")
	freeze(t, root, FreezeOptions{}, "a.go")
	require.NoError(t, Record(context.Background(), root, session))
	writeFile(t, root, "b.go", "package main // b\n")
	freeze(t, root, FreezeOptions{Session: "another-session"}, "b.go")

	require.NoError(t, Record(context.Background(), root, "another-session"))

	require.True(t, Covered(context.Background(), root, state(t, root), []string{"a.go"}), "another session's record keeps this session's reviewed path")
	require.True(t, Reviewed(context.Background(), root))
	copied, ok := ReviewedBytes(context.Background(), root, "a.go")
	require.True(t, ok)
	content, err := os.ReadFile(copied)
	require.NoError(t, err)
	require.Equal(t, "package main // a\n", string(content))

	writeFile(t, root, "a.go", "package main // a, edited\n")
	require.False(t, Covered(context.Background(), root, state(t, root), []string{"a.go"}), "bytes no reviewer saw")
	copied, ok = ReviewedBytes(context.Background(), root, "a.go")
	require.True(t, ok, "the next freeze's delta base")
	content, err = os.ReadFile(copied)
	require.NoError(t, err)
	require.Equal(t, "package main // a\n", string(content))
}

func TestRecordCopiesOnlyWhatTheRunFroze(t *testing.T) {
	root := project(t)
	writeFile(t, root, "main.go", "package main // one\n")
	writeFile(t, root, "other.go", "off the list\n")
	freeze(t, root, FreezeOptions{}, "main.go")

	require.NoError(t, Record(context.Background(), root, session))

	file := reviewedFile(t, root)
	require.FileExists(t, filepath.Join(file+".d", "main.go"))
	require.NoFileExists(t, filepath.Join(file+".d", "other.go"))
	_, ok := ReviewedBytes(context.Background(), root, "other.go")
	require.False(t, ok, "a dirty path no run froze is no record")
	require.False(t, Reviewed(context.Background(), root), "dirt no reviewer saw")
	require.False(t, Covered(context.Background(), root, state(t, root), []string{"other.go"}), "dirt no reviewer saw")

	require.NoError(t, os.Remove(filepath.Join(root, "other.go")))
	require.True(t, Reviewed(context.Background(), root))
}

func TestRecordCoversTheFrozenBytesUntilTheyMove(t *testing.T) {
	root := project(t)
	require.False(t, Reviewed(context.Background(), root), "no checkpoint ever recorded")
	writeFile(t, root, "main.go", "package main // one\n")
	writeFile(t, root, "other.go", "package main\n")
	freeze(t, root, FreezeOptions{}, "main.go", "other.go")
	require.NoError(t, Record(context.Background(), root, session))
	require.True(t, Reviewed(context.Background(), root))

	runGit(t, root, "add", "other.go")
	runGit(t, root, "commit", "-qm", "partial")
	require.True(t, Reviewed(context.Background(), root), "user committed part of the reviewed work")

	writeFile(t, root, "main.go", "package main // two\n")
	require.False(t, Reviewed(context.Background(), root), "edited after the record")

	runGit(t, root, "checkout", "-q", "--", ".")
	require.False(t, Reviewed(context.Background(), root), "clean tree")
}

func TestRecordDoesNotCoverAPathDirtiedAfterIt(t *testing.T) {
	root := project(t)
	writeFile(t, root, "main.go", "package main // one\n")
	freeze(t, root, FreezeOptions{}, "main.go")
	require.NoError(t, Record(context.Background(), root, session))
	require.True(t, Reviewed(context.Background(), root))

	writeFile(t, root, "new.go", "package main\n")

	require.False(t, Reviewed(context.Background(), root), "a path no run froze, dirtied after the record")
	require.False(t, Covered(context.Background(), root, state(t, root), []string{"new.go"}))
}

func TestRecordDropsACarryItCannotCopy(t *testing.T) {
	root := project(t)
	writeFile(t, root, "pkg", "one\n")
	runGit(t, root, "add", "pkg")
	runGit(t, root, "commit", "-qm", "pkg")
	writeFile(t, root, "pkg", "two\n")
	freeze(t, root, FreezeOptions{}, "pkg")
	require.NoError(t, Record(context.Background(), root, session))
	require.NoError(t, os.Remove(filepath.Join(root, "pkg")))
	writeFile(t, root, "pkg/x.go", "package pkg\n")
	freeze(t, root, FreezeOptions{Session: "another-session"}, "pkg/x.go")

	require.NoError(t, Record(context.Background(), root, "another-session"), "a file entry where this run copies a directory")

	record, err := ReadState(reviewedFile(t, root))
	require.NoError(t, err)
	require.NotContains(t, record.hashes(), "pkg")
	require.Contains(t, record.hashes(), "pkg/x.go")
}

func TestRecordDropsACommittedEntry(t *testing.T) {
	root := project(t)
	writeFile(t, root, "a.go", "package main // a\n")
	freeze(t, root, FreezeOptions{}, "a.go")
	require.NoError(t, Record(context.Background(), root, session))
	runGit(t, root, "add", "a.go")
	runGit(t, root, "commit", "-qm", "a")
	writeFile(t, root, "b.go", "package main // b\n")
	freeze(t, root, FreezeOptions{Session: "another-session"}, "b.go")

	require.NoError(t, Record(context.Background(), root, "another-session"))

	file := reviewedFile(t, root)
	record, err := ReadState(file)
	require.NoError(t, err)
	require.NotContains(t, record.hashes(), "a.go")
	require.NoFileExists(t, filepath.Join(file+".d", "a.go"))
	paths, err := readLines(file + ".paths")
	require.NoError(t, err)
	require.Equal(t, []string{"b.go"}, paths)
}

func TestRecordDropsAnEntryWhoseCopyIsMissingOrAltered(t *testing.T) {
	for name, spoil := range map[string]func(t *testing.T, copied string){
		"altered": func(t *testing.T, copied string) {
			require.NoError(t, os.WriteFile(copied, []byte("never reviewed\n"), 0o600))
		},
		"missing": func(t *testing.T, copied string) { require.NoError(t, os.Remove(copied)) },
	} {
		t.Run(name, func(t *testing.T) {
			root := project(t)
			writeFile(t, root, "a.go", "package main // a\n")
			freeze(t, root, FreezeOptions{}, "a.go")
			require.NoError(t, Record(context.Background(), root, session))
			spoil(t, filepath.Join(reviewedFile(t, root)+".d", "a.go"))
			writeFile(t, root, "b.go", "package main // b\n")
			freeze(t, root, FreezeOptions{Session: "another-session"}, "b.go")

			require.NoError(t, Record(context.Background(), root, "another-session"))

			record, err := ReadState(reviewedFile(t, root))
			require.NoError(t, err)
			require.NotContains(t, record.hashes(), "a.go")
			require.False(t, Covered(context.Background(), root, state(t, root), []string{"a.go"}))
		})
	}
}

func TestRecordRefusesARunThatIsNotThisSessionsOpenOne(t *testing.T) {
	root := project(t)
	writeFile(t, root, "main.go", "package main // abandoned\n")
	freeze(t, root, FreezeOptions{}, "main.go")
	run, err := RunFile(context.Background(), root, session)
	require.NoError(t, err)
	old := time.Now().Add(-3 * time.Hour)
	require.NoError(t, os.Chtimes(run+".open", old, old))

	err = Record(context.Background(), root, session)
	require.ErrorContains(t, err, "freeze again, then record")
	require.False(t, Reviewed(context.Background(), root), "the abandoned run's tree")

	freeze(t, root, FreezeOptions{Session: "another-session"}, "main.go")
	require.ErrorContains(t, Record(context.Background(), root, session), "no open run of this session")
	require.False(t, Reviewed(context.Background(), root), "another session's tree")
	require.True(t, Open(context.Background(), root, "another-session"), "the refused record leaves the other run open")

	require.ErrorContains(t, Record(context.Background(), root, ""), "CLAUDE_CODE_SESSION_ID unset")
}

func TestRecordRefusesATreeThatMovedSinceTheFreeze(t *testing.T) {
	root := project(t)
	writeFile(t, root, "main.go", "package main // reviewed\n")
	freeze(t, root, FreezeOptions{}, "main.go")
	writeFile(t, root, "main.go", "package main // unreviewed\n")

	require.ErrorContains(t, Record(context.Background(), root, session), "changed since the last freeze, so no reviewer saw it; have the change re-reviewed")
	require.False(t, Reviewed(context.Background(), root))

	run, err := RunFile(context.Background(), root, session)
	require.NoError(t, err)
	require.NoError(t, os.Remove(run+".state"))
	require.ErrorContains(t, Record(context.Background(), root, session), "has no frozen fingerprint, as one opened before ele saved it, so no reviewer is known to have seen the tree; have the change re-reviewed")

	writeFile(t, root, "other.go", "another session's work\n")
	freeze(t, root, FreezeOptions{}, "main.go")
	writeFile(t, root, "other.go", "another session's work, moved\n")
	require.NoError(t, Record(context.Background(), root, session), "a path off the change list moving is not this run's")
}

func TestRecordWritesThroughTmpNamesOfItsOwn(t *testing.T) {
	root := project(t)
	file := reviewedFile(t, root)
	for _, stale := range []string{file + ".d.tmp", file + ".tmp", file + ".paths.tmp"} {
		require.NoError(t, os.MkdirAll(stale, 0o700), "another record's leftover, in the way of a fixed name")
	}
	writeFile(t, root, "main.go", "package main // one\n")
	freeze(t, root, FreezeOptions{}, "main.go")

	require.NoError(t, Record(context.Background(), root, session))

	require.True(t, Reviewed(context.Background(), root))
	_, ok := ReviewedBytes(context.Background(), root, "main.go")
	require.True(t, ok)
	matches, err := filepath.Glob(file + "*tmp-*")
	require.NoError(t, err)
	require.Empty(t, matches, "nothing of this record's left behind")
}

func TestRunsOfTwoSessionsOnOneRepositoryKeepTheirOwnStateAndClock(t *testing.T) {
	root := project(t)
	writeFile(t, root, "main.go", "package main // one\n")
	freeze(t, root, FreezeOptions{StartsRun: true}, "main.go")
	ours, err := RunFile(context.Background(), root, session)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(ours+".started", []byte("1\n"), 0o600))

	freeze(t, root, FreezeOptions{Session: "another-session", StartsRun: true}, "main.go")
	require.True(t, Open(context.Background(), root, session), "another session's freeze leaves this run open")
	freeze(t, root, FreezeOptions{}, "main.go")
	requireStarted(t, ours, "1")

	require.NoError(t, Record(context.Background(), root, "another-session"))
	require.True(t, Open(context.Background(), root, session), "another session's record leaves this run open")
}

func TestStateFileLivesUnderTheDataDirectory(t *testing.T) {
	data := t.TempDir()
	t.Setenv("ELE_HOME", data)

	path, err := StateFile(session, t.TempDir())

	require.NoError(t, err)
	require.Equal(t, filepath.Join(data, "checkpoint-state"), filepath.Dir(path), "not a shared temp directory another user could create first")
	info, err := os.Stat(filepath.Dir(path))
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o700), info.Mode().Perm())
}

func TestStatePastThePathCapCoversNothing(t *testing.T) {
	root := project(t)
	for index := range pathCap {
		writeFile(t, root, fmt.Sprintf("a/%03d.txt", index), "x\n")
	}
	under := make([]string, 0, pathCap)
	for index := range pathCap {
		under = append(under, fmt.Sprintf("a/%03d.txt", index))
	}
	freeze(t, root, FreezeOptions{}, under...)
	require.NoError(t, Record(context.Background(), root, session))
	require.True(t, Reviewed(context.Background(), root), "every dirty path reviewed, none past the cap")

	writeFile(t, root, "main.go", "package main // past the cap\n")
	summary := freeze(t, root, FreezeOptions{}, append(under, "main.go")...)
	require.Contains(t, summary, "dirty paths past 200, unfingerprinted: 1")
	require.NoError(t, Record(context.Background(), root, session))

	now := state(t, root)
	require.Equal(t, 1, now.Capped)
	require.Equal(t, now, parseState(string(now.Bytes())), "the cap survives a baseline on disk")
	require.False(t, Reviewed(context.Background(), root), "main.go reviewed too, but past the cap no hash says so")
	require.False(t, Covered(context.Background(), root, now, []string{"main.go"}))
}

func TestValidateOptoutRefusesAGlobMatchingOverHalfThePaths(t *testing.T) {
	root := project(t)
	writeFile(t, root, "deck/slides.txt", "slides\n")
	writeFile(t, root, "notes.md", "notes\n")
	writeFile(t, root, "plan.md", "plan\n")
	require.NoError(t, ValidateOptout(context.Background(), root, "*.md"), "2 of 4 is half, not over")

	writeFile(t, root, "readme.md", "readme\n")
	err := ValidateOptout(context.Background(), root, "*.md")
	require.ErrorContains(t, err, "'*.md' matches 3 of the repository's 5 paths, over half; name the paths")
	require.ErrorContains(t, ValidateOptout(context.Background(), root, "*e*"), "over half")

	conflicted := project(t)
	writeFile(t, conflicted, "a.txt", "a\n")
	writeFile(t, conflicted, "b.txt", "b\n")
	writeFile(t, conflicted, "notes.md", "notes\n")
	runGit(t, conflicted, "add", "a.txt", "b.txt", "notes.md")
	blob, err := gitInput(context.Background(), conflicted, "x\n", "hash-object", "-w", "--stdin")
	require.NoError(t, err)
	var stages strings.Builder
	for stage := 1; stage <= 3; stage++ {
		fmt.Fprintf(&stages, "100644 %s %d\tx.md\n", strings.TrimSpace(blob), stage)
	}
	_, err = gitInput(context.Background(), conflicted, stages.String(), "update-index", "--index-info")
	require.NoError(t, err)
	require.NoError(t, ValidateOptout(context.Background(), conflicted, "*.md"), "an unmerged path counts once: 2 of 5")
}

func TestValidateOptoutRefusesAbsoluteDotSegmentAndArbitraryGlobs(t *testing.T) {
	root := project(t)
	for _, glob := range []string{"*", "**", "**/*", "*.*", "*/*", "?*", "[!q]*", "/repo/deck/*", "", "../deck/*", "./deck/*", "deck/", "deck/../x", "deck/./x", "deck//x"} {
		require.Error(t, ValidateOptout(context.Background(), root, glob), glob)
	}
	for _, glob := range []string{"*.md", ".github/*", "deck/*"} {
		require.NoError(t, ValidateOptout(context.Background(), root, glob), glob)
	}
}

func fingerprint(t *testing.T, root string) string {
	t.Helper()
	return state(t, root).Fingerprint()
}

func freeze(t *testing.T, root string, options FreezeOptions, paths ...string) string {
	t.Helper()
	options.Root, options.Paths = root, paths
	if options.Against == "" {
		options.Against = "HEAD"
	}
	if options.OutDir == "" {
		options.OutDir = t.TempDir()
	}
	if options.Session == "" {
		options.Session = session
	}
	summary, err := Freeze(context.Background(), options)
	require.NoError(t, err)
	return summary
}

// project is a repository holding a committed main.go, its run state kept under the test.
func project(t *testing.T) string {
	t.Helper()
	root, _ := repository(t)
	t.Setenv("TMPDIR", t.TempDir())
	t.Setenv("CHECKPOINT_OPEN_MINUTES", "")
	writeFile(t, root, "main.go", "package main\n")
	runGit(t, root, "add", "main.go")
	runGit(t, root, "commit", "-qm", "main")
	return root
}

func requireStarted(t *testing.T, run string, want string) {
	t.Helper()
	started, err := os.ReadFile(run + ".started")
	require.NoError(t, err)
	require.Equal(t, want+"\n", string(started))
}

func reviewedFile(t *testing.T, root string) string {
	t.Helper()
	file, err := ReviewedFile(context.Background(), root)
	require.NoError(t, err)
	return file
}

func state(t *testing.T, root string) State {
	t.Helper()
	current, err := WriteState(context.Background(), root)
	require.NoError(t, err)
	return current
}
