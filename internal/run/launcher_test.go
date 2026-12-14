package run

import (
	"cmp"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestClearsPushURL(t *testing.T) {
	tests := []struct {
		clears  bool
		version string
	}{
		{version: "git version 2.39.5 (Apple Git-154)\n"},
		{version: "git version 2.45.2\n"},
		{clears: true, version: "git version 2.46.0\n"},
		{clears: true, version: "git version 2.56.1\n"},
		{clears: true, version: "git version 3.0.0\n"},
		{version: "not git\n"},
	}
	for _, test := range tests {
		require.Equal(t, test.clears, clearsPushURL(test.version), test.version)
	}
}

func TestGitBlockFailsAPushFromAScript(t *testing.T) {
	clearGitBlock(t)
	root := t.TempDir()
	origin, work, script := filepath.Join(root, "origin.git"), filepath.Join(root, "work"), filepath.Join(root, "push.sh")
	require.NoError(t, os.WriteFile(script, []byte("git push \"$1\" HEAD:refs/heads/main\n"), 0o600))
	// A pushurl the script sets itself, after the tab's block was built, taken out again for the next case.
	later := filepath.Join(root, "later.sh")
	require.NoError(t, os.WriteFile(later, []byte("git config remote.origin.pushurl \"$1\"\ngit push origin HEAD:refs/heads/main\nstatus=$?\ngit config --unset remote.origin.pushurl\nexit $status\n"), 0o600))
	require.NoError(t, os.Mkdir(work, 0o700))
	runGit(t, work, "init", "-q")
	require.NoError(t, os.WriteFile(filepath.Join(work, "a.md"), []byte("a\n"), 0o600))
	runGit(t, work, "add", "a.md")
	runGit(t, work, "commit", "-q", "-m", "feat: add a")
	runGit(t, work, "remote", "add", "origin", origin)
	// A fork's layout: fetch from upstream, push to the pushurl.
	runGit(t, work, "remote", "add", "fork", filepath.Join(root, "upstream.git"))
	runGit(t, work, "remote", "set-url", "--push", "fork", origin)
	remotes, listErr := Remotes(context.Background(), work)
	require.NoError(t, listErr)
	require.Equal(t, []string{"fork", "origin"}, remotes)
	in := func(directory string, environment []string, name string, args ...string) (string, error) {
		command := exec.Command(name, args...)
		command.Dir, command.Env = directory, append(os.Environ(), environment...)
		output, err := command.CombinedOutput()
		return string(output), err
	}
	refs := func() string {
		listed, err := in(origin, nil, "git", "for-each-ref")
		require.NoError(t, err, listed)
		return listed
	}
	tests := []struct {
		name   string
		script string
		target string
	}{
		{name: "by a file URL", target: "file://" + origin},
		{name: "by a pushurl the script sets", script: later, target: origin},
		{name: "by a remote whose pushurl names it", target: "fork"},
		{name: "by path", target: origin},
		{name: "by remote name", target: "origin"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.NoError(t, os.RemoveAll(origin))
			output, err := in(root, nil, "git", "init", "-q", "--bare", origin)
			require.NoError(t, err, output)

			output, err = in(work, GitBlock(remotes...), "sh", cmp.Or(test.script, script), test.target)
			require.Error(t, err, output)
			require.Contains(t, output, "ele-run-no-push")
			require.Empty(t, refs(), "a push the block failed left a ref behind")

			output, err = in(work, nil, "sh", cmp.Or(test.script, script), test.target)
			require.NoError(t, err, "with no block the same push lands: %s", output)
			require.Contains(t, refs(), "refs/heads/main")
		})
	}

	output, err := in(work, GitBlock(remotes...), "git", "fetch", "origin")
	require.NoError(t, err, "a tab still fetches: %s", output)
}

func TestGitBlockKeepsTheCallersOwnEntries(t *testing.T) {
	block := []string{"GIT_CONFIG_COUNT=1", "GIT_CONFIG_KEY_0=url.ele-run-no-push://.pushInsteadOf", "GIT_CONFIG_VALUE_0="}
	for _, count := range []string{"", "-1", "0", "several"} {
		t.Setenv("GIT_CONFIG_COUNT", count)
		require.Equal(t, block, GitBlock(), "a count of %q", count)
	}
	require.Equal(t, []string{
		"GIT_CONFIG_COUNT=3", "GIT_CONFIG_KEY_0=remote.fork.pushurl", "GIT_CONFIG_VALUE_0=", "GIT_CONFIG_KEY_1=remote.origin.pushurl", "GIT_CONFIG_VALUE_1=",
		"GIT_CONFIG_KEY_2=url.ele-run-no-push://.pushInsteadOf", "GIT_CONFIG_VALUE_2=",
	}, GitBlock("fork", "origin"))

	t.Setenv("GIT_CONFIG_COUNT", "2")
	t.Setenv("GIT_CONFIG_KEY_0", "user.name")
	t.Setenv("GIT_CONFIG_VALUE_0", "ele-test")
	t.Setenv("GIT_CONFIG_KEY_1", "core.pager")
	t.Setenv("GIT_CONFIG_VALUE_1", "")
	require.Equal(t, []string{
		"GIT_CONFIG_COUNT=4", "GIT_CONFIG_KEY_0=user.name", "GIT_CONFIG_VALUE_0=ele-test", "GIT_CONFIG_KEY_1=core.pager", "GIT_CONFIG_VALUE_1=",
		"GIT_CONFIG_KEY_2=remote.origin.pushurl", "GIT_CONFIG_VALUE_2=", "GIT_CONFIG_KEY_3=url.ele-run-no-push://.pushInsteadOf", "GIT_CONFIG_VALUE_3=",
	}, GitBlock("origin"))

	// A tab's environment is the login shell's, with none of the caller's entries, plus the block.
	command := exec.Command("git", "config", "--get-regexp", `^(user\.name|url\..*)$`)
	command.Dir, command.Env = t.TempDir(), append([]string{"PATH=" + os.Getenv("PATH"), "HOME=" + t.TempDir(), "GIT_CONFIG_NOSYSTEM=1"}, GitBlock()...)
	output, err := command.CombinedOutput()
	require.NoError(t, err, string(output))
	require.Equal(t, "user.name ele-test\nurl.ele-run-no-push://.pushinsteadof \n", string(output))
}

func TestRemotesRefusesAPushURLAnOlderGitCannotClear(t *testing.T) {
	clearGitBlock(t)
	work := t.TempDir()
	runGit(t, work, "init", "-q")
	runGit(t, work, "remote", "add", "origin", "/w/upstream.git")
	// git itself, but for git version, which names one too old to clear a pushurl.
	bin := t.TempDir()
	gitPath, err := exec.LookPath("git")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(bin, "git"), []byte("#!/bin/sh\n[ \"$3\" = version ] && { echo 'git version 2.45.2'; exit 0; }\nexec "+gitPath+" \"$@\"\n"), 0o700))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))

	remotes, err := Remotes(context.Background(), work)
	require.NoError(t, err, "with no pushurl the version is not asked")
	require.Equal(t, []string{"origin"}, remotes)

	runGit(t, work, "remote", "set-url", "--push", "origin", "/w/fork.git")
	_, err = Remotes(context.Background(), work)
	require.EqualError(t, err, work+" sets remote.origin.pushurl; git version 2.45.2 cannot clear a pushurl for a tab, so a tab's push would land; git 2.46 or later can")

	runGit(t, work, "config", "--add", "remote.origin.pushurl", "/w/mirror.git")
	runGit(t, work, "remote", "add", "fork", "/w/fork.git")
	runGit(t, work, "remote", "set-url", "--push", "fork", "/w/fork-push.git")
	_, err = Remotes(context.Background(), work)
	require.EqualError(t, err, work+" sets remote.fork.pushurl, remote.origin.pushurl; git version 2.45.2 cannot clear a pushurl for a tab, so a tab's push would land; git 2.46 or later can", "a key with two values is named once")
}

func TestRexFindsRexOnPATHElseInREXBINDIR(t *testing.T) {
	onPath, inBinDirectory, neither, withDirectory := fakeRex(t), fakeRex(t), t.TempDir(), t.TempDir()
	require.NoError(t, os.Mkdir(filepath.Join(withDirectory, "rex"), 0o700))
	missing := "rex is not on PATH and REX_BIN_DIR names none; a run needs Rex"
	tests := []struct {
		binDirectory string
		failure      string
		name         string
		path         string
		ran          string
	}{
		{binDirectory: withDirectory, failure: missing, name: "a directory named rex in REX_BIN_DIR", path: neither},
		{failure: missing, name: "neither", path: neither},
		{binDirectory: neither, failure: missing, name: "no rex in REX_BIN_DIR either", path: neither},
		{binDirectory: inBinDirectory, name: "only in REX_BIN_DIR", path: neither, ran: inBinDirectory},
		{binDirectory: inBinDirectory, name: "the one on PATH first", path: onPath, ran: onPath},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for _, directory := range []string{onPath, inBinDirectory} {
				require.NoError(t, os.RemoveAll(filepath.Join(directory, "args")))
			}
			// A rex in the working directory is not one REX_BIN_DIR names.
			t.Chdir(onPath)
			t.Setenv("PATH", test.path)
			t.Setenv("REX_BIN_DIR", test.binDirectory)
			t.Setenv("REX_FAKE_ARGS", filepath.Join(test.ran, "args"))

			err := Rex{}.Close(context.Background(), "w-7")
			if test.failure != "" {
				require.EqualError(t, err, test.failure)
				return
			}
			require.NoError(t, err)
			require.Equal(t, []string{"window", "close", "w-7"}, rexArguments(t, test.ran))
		})
	}
}

func TestRexOpenStartsAWindowAndReadsItsIDs(t *testing.T) {
	directory := fakeRex(t)
	t.Setenv("PATH", directory)
	t.Setenv("REX_FAKE_ARGS", filepath.Join(directory, "args"))
	launch := Launch{
		Arguments:   []string{"hclaude", "--model", "x", "-n", "ele-checkout-1-t1", "--", "/ele:plan run tab t1 of run checkout-1: pick up add-endpoint in plan.md."},
		Directory:   "/w/gateway",
		Environment: []string{"ELE_RUN=checkout-1", "GIT_CONFIG_VALUE_0="},
		Label:       "ele-checkout-1-t1",
	}
	tests := []struct {
		failure  string
		launched Launched
		name     string
		output   string
		reason   string
	}{
		{failure: "rex window new: exit status 3: no Rex session", name: "a rex that fails", output: `{"window_id":"w-7"}`, reason: "no Rex session"},
		{failure: "rex window new printed no window_id: {}; a window named ele-checkout-1-t1 may be open", name: "an answer naming no window", output: "{}"},
		{failure: "rex window new printed no window_id: opened; a window named ele-checkout-1-t1 may be open", name: "an answer that is not JSON", output: "opened"},
		{launched: Launched{Block: "3400000034", Window: "1200000012"}, name: "ids printed as numbers", output: `{"block_ids":[3400000034],"window_id":1200000012}`},
		{launched: Launched{Block: "b-3", Window: "w-7"}, name: "ids printed as strings", output: `{"block_ids":["b-3","b-4"],"window_id":"w-7"}`},
		{launched: Launched{Window: "w-7"}, name: "no block named", output: `{"window_id":"w-7"}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("REX_FAKE_FAILURE", test.reason)
			t.Setenv("REX_FAKE_OUTPUT", test.output)

			launched, err := Rex{}.Open(context.Background(), launch)
			if test.failure != "" {
				require.EqualError(t, err, test.failure)
			} else {
				require.NoError(t, err)
			}
			require.Equal(t, test.launched, launched)
			require.Equal(t, []string{
				"window", "new", "ele-checkout-1-t1", "-c", "/w/gateway", "--focus=false", "--json", "--env", "ELE_RUN=checkout-1", "--env", "GIT_CONFIG_VALUE_0=", "--",
				"hclaude", "--model", "x", "-n", "ele-checkout-1-t1", "--", "/ele:plan run tab t1 of run checkout-1: pick up add-endpoint in plan.md.",
			}, rexArguments(t, directory))
		})
	}
}

func clearGitBlock(t *testing.T) {
	t.Helper()
	t.Setenv("GIT_CONFIG_COUNT", "0")
}

func fakeRex(t *testing.T) string {
	t.Helper()
	binary, err := os.Executable()
	require.NoError(t, err)
	directory := t.TempDir()
	require.NoError(t, os.Symlink(binary, filepath.Join(directory, "rex")))
	return directory
}

func rexArguments(t *testing.T, directory string) []string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(directory, "args"))
	require.NoError(t, err)
	return strings.Split(strings.TrimSuffix(string(content), "\n"), "\n")
}
