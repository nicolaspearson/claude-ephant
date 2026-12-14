package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	ledger "github.com/nicolaspearson/claude-ephant/internal/run"
)

func TestGuardVerdict(t *testing.T) {
	checkout, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	elsewhere, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	linked := filepath.Join(elsewhere, "link")
	require.NoError(t, os.Symlink(checkout, linked))
	const git = guardGit
	denies := guardRules{deny: []string{"./deploy.sh*", "task deploy*", "terraform apply"}}
	reads := guardRules{checkout: checkout, directory: checkout, readOnly: true}
	writes := guardRules{checkout: checkout, directory: checkout}
	spec := func(glob string) string { return "the spec denies " + glob + " in this repository" }
	tests := []struct {
		command  string
		decision string
		name     string
		reason   string
		rules    guardRules
	}{
		{command: "git commit -m x", decision: guardDeny, name: "a bare git commit", reason: git},
		{command: "command -V git", name: "a command that only describes git"},
		{command: "command -v git", name: "a command that only names git"},
		{command: "export XDG_CONFIG_HOME=/tmp/h", decision: guardDeny, name: "a config home exported", reason: guardGitEnv},
		{command: "git push $(ls >&f)", decision: guardDeny, name: "a denial beside a substitution that does not parse", reason: git},
		{command: "task deploy prod", decision: guardDeny, name: "a denied command", reason: spec("task deploy*"), rules: denies},
		{command: "FORCE=1 task deploy prod", decision: guardDeny, name: "a denied command after an assignment", reason: spec("task deploy*"), rules: denies},
		{command: "/usr/local/bin/task deploy prod", decision: guardDeny, name: "a denied command by its path", reason: spec("task deploy*"), rules: denies},
		{command: `sh -c "task deploy prod"`, decision: guardDeny, name: "a denied command handed to a shell", reason: spec("task deploy*"), rules: denies},
		{command: "./deploy.sh prod", decision: guardDeny, name: "a denied script", reason: spec("./deploy.sh*"), rules: denies},
		{command: "terraform apply -auto-approve", name: "a deny glob with no star against a longer command", rules: denies},
		{command: "./deployXsh prod", name: "a deny glob's dot against another character", rules: denies},
		{command: "find . -name '*.go' -execdir git add {} +", decision: guardDeny, name: "a git add under find -execdir", reason: git},
		{command: "git archive -o f HEAD", decision: guardDeny, name: "a git archive writing a file", reason: git},
		{command: "git branch feature", decision: guardDeny, name: "a git branch creating", reason: git},
		{command: "git branch --format --list feature", decision: guardDeny, name: "a git branch creating behind --format's value", reason: git},
		{command: "git branch -d old", decision: guardDeny, name: "a git branch deleting", reason: git},
		{command: "git branch -f feature HEAD", decision: guardDeny, name: "a git branch forcing", reason: git},
		{command: "git branch -m old new", decision: guardDeny, name: "a git branch renaming", reason: git},
		{command: `MSG='fix: x' bash -c 'git commit -am "$MSG"'`, decision: guardDeny, name: "a git commit handed to a shell after a quoted assignment holding a space", reason: guardGitEnv},
		{command: "find . -exec git commit -am x \\;", decision: guardDeny, name: "a git commit under find -exec", reason: git},
		{command: "find . -name x -print -ok git commit -am x ';'", decision: guardDeny, name: "a git commit under find -ok after another action", reason: git},
		{command: "nice -n 5 git commit -am x", decision: guardDeny, name: "a git commit under nice", reason: git},
		{command: "nice -5 git commit -am x", decision: guardDeny, name: "a git commit under nice's old adjustment", reason: git},
		{command: "stdbuf -oL git commit -am x", decision: guardDeny, name: "a git commit under stdbuf", reason: git},
		{command: "timeout 30 git commit -am x", decision: guardDeny, name: "a git commit under timeout", reason: git},
		{command: "git grep -O x", decision: guardDeny, name: "a git grep opening files in a pager", reason: git},
		{command: "git grep --open x", decision: guardDeny, name: "a git grep opening files in a pager by an abbreviation", reason: git},
		{command: "git grep --open-files-in-pager x", decision: guardDeny, name: "a git grep opening files in a pager by its long name", reason: git},
		{command: "git grep -nO x", decision: guardDeny, name: "a git grep opening files in a pager in a cluster", reason: git},
		{command: "git push", decision: guardDeny, name: "a git push", reason: git},
		{command: "GIT_SSH_COMMAND=x git push", decision: guardDeny, name: "a git push after an assignment", reason: guardGitEnv},
		{command: `git push; eval "$command"`, decision: guardDeny, name: "a git push before an eval", reason: git},
		{command: "/usr/bin/git push", decision: guardDeny, name: "a git push by its path", reason: git},
		{command: `sh -c "git push"`, decision: guardDeny, name: "a git push handed to a shell", reason: git},
		{command: `sh -c -- "git push"`, decision: guardDeny, name: "a git push handed to a shell after --", reason: git},
		{command: `FOO='a b' sh -c 'git push'`, decision: guardDeny, name: "a git push handed to a shell after a quoted assignment", reason: guardGitEnv},
		{command: `bash -lc "git push"`, decision: guardDeny, name: "a git push handed to a shell in a flag cluster", reason: git},
		{command: `bash +o posix -c "git push"`, decision: guardDeny, name: "a git push handed to a shell past +o and its value", reason: git},
		{command: `bash --init-file x -c "git push"`, decision: guardDeny, name: "a git push handed to a shell past --init-file and its value", reason: git},
		{command: `bash --rcfile x -c "git push"`, decision: guardDeny, name: "a git push handed to a shell past --rcfile and its value", reason: git},
		{command: `bash -O extglob -c "git push"`, decision: guardDeny, name: "a git push handed to a shell past -O and its value", reason: git},
		{command: `bash -eo pipefail -c 'git push'`, decision: guardDeny, name: "a git push handed to a shell past -eo and its value", reason: git},
		{command: `bash -euo pipefail -c "git push"`, decision: guardDeny, name: "a git push handed to a shell past -euo and its value", reason: git},
		{command: `bash -oOc pipefail extglob "git push"`, decision: guardDeny, name: "a git push handed to a shell past -oOc and its two values", reason: git},
		{command: `bash -oc pipefail "git push"`, decision: guardDeny, name: "a git push handed to a shell past -oc and its value", reason: git},
		{command: `bash --norc -c "git push"`, decision: guardDeny, name: "a git push handed to a shell past a long option", reason: git},
		{command: `bash -o pipefail -c "git push"`, decision: guardDeny, name: "a git push handed to a shell past an option with a value", reason: git},
		{command: `dash -c "git push"`, decision: guardDeny, name: "a git push handed to dash", reason: git},
		{command: `zsh -c "git push"`, decision: guardDeny, name: "a git push handed to zsh", reason: git},
		{command: "for remote in a b; do git push $remote; done", decision: guardDeny, name: "a git push in a loop", reason: git},
		{command: "diff <(git push) a", decision: guardDeny, name: "a git push in a process substitution", reason: git},
		{command: "echo a>(git push)", decision: guardDeny, name: "a git push in a process substitution inside a word", reason: git},
		{command: "echo $(git push)", decision: guardDeny, name: "a git push in a substitution", reason: git},
		{command: "cat <<EOF\n$(git push)\nEOF", decision: guardDeny, name: "a git push in an unquoted heredoc", reason: git},
		{command: "git -C x push", decision: guardDeny, name: "a git push in another directory", reason: git},
		{command: `env --split-string "git push"`, decision: guardDeny, name: "a git push in env's --split-string", reason: git},
		{command: `env --split-string="git push"`, decision: guardDeny, name: "a git push in env's --split-string=", reason: git},
		{command: `env -S "git push"`, decision: guardDeny, name: "a git push in env's -S", reason: git},
		{command: `env -S "git" push`, decision: guardDeny, name: "a git push in env's -S and the words after it", reason: git},
		{command: `env -iS "git push"`, decision: guardDeny, name: "a git push in env's -S at the end of a cluster", reason: git},
		{command: `env -S"git push"`, decision: guardDeny, name: "a git push in env's -S with no space", reason: git},
		{command: `env -iS"git push"`, decision: guardDeny, name: "a git push in env's -S with no space in a cluster", reason: git},
		{command: "command git push", decision: guardDeny, name: "a git push under command", reason: git},
		{command: "env -u HOME GIT_TRACE=1 git push", decision: guardDeny, name: "a git push under env after an assignment", reason: guardGitEnv},
		{command: "env -iu X git push", decision: guardDeny, name: "a git push under env past a cluster's value", reason: git},
		{command: "env -uX git push", decision: guardDeny, name: "a git push under env past an attached value", reason: git},
		{command: "exec git push", decision: guardDeny, name: "a git push under exec", reason: git},
		{command: "find . -exec git push \\; -exec cat {} \\;", decision: guardDeny, name: "a git push under find's first -exec", reason: git},
		{command: "find . -exec cat {} \\; -exec git push \\;", decision: guardDeny, name: "a git push under find's second -exec", reason: git},
		{command: "nohup git push", decision: guardDeny, name: "a git push under nohup", reason: git},
		{command: "stdbuf -o L -e 0 git push", decision: guardDeny, name: "a git push under stdbuf past its values", reason: git},
		{command: "time -p git push", decision: guardDeny, name: "a git push under time", reason: git},
		{command: "timeout --signal=KILL 30 git push", decision: guardDeny, name: "a git push under timeout past a long option", reason: git},
		{command: "timeout -k 5 -s KILL 30s git push", decision: guardDeny, name: "a git push under timeout past its valued options", reason: git},
		{command: "xargs -n 1 git push", decision: guardDeny, name: "a git push under xargs", reason: git},
		{command: "xargs -0n 1 git push", decision: guardDeny, name: "a git push under xargs past a cluster's value", reason: git},
		{command: "GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=diff.external GIT_CONFIG_VALUE_0=./x.sh git log -p", decision: guardDeny, name: "a git read after GIT_CONFIG_ assignments", reason: guardGitEnv},
		{command: "GIT_EXTERNAL_DIFF=./x.sh git diff", decision: guardDeny, name: "a git read after GIT_EXTERNAL_DIFF", reason: guardGitEnv},
		{command: "LC_ALL=C git status", decision: guardDeny, name: "a git read after LC_ALL", reason: guardGitEnv},
		{command: "GIT_EXTERNAL_DIFF+=./x.sh git diff", decision: guardDeny, name: "a git read after an append to GIT_EXTERNAL_DIFF", reason: guardGitEnv},
		{command: `sh -c "GIT_PAGER=./x.sh git log"`, decision: guardDeny, name: "a git read handed to a shell after an assignment", reason: guardGitEnv},
		{command: `LC_ALL=C sh -c "git status"`, decision: guardDeny, name: "a git read handed to a shell after an assignment before it", reason: guardGitEnv},
		{command: `LC_ALL=C sh -c "true; git status"`, decision: guardDeny, name: "a git read second in a shell string after an assignment", reason: guardGitEnv},
		{command: "env GIT_TRACE=/tmp/trace git status", decision: guardDeny, name: "a git read under env after an assignment", reason: guardGitEnv},
		{command: "GIT_PAGER=./x.sh nice git log", decision: guardDeny, name: "a git read under nice after a git variable before it", reason: guardGitEnv},
		{command: "git archive HEAD | tar -x -C /tmp/ele-head", name: "a git read: archive to stdout"},
		{command: "git branch --contains abc1234", name: "a git read: branch --contains"},
		{command: "git branch --list 'release/*'", name: "a git read: branch --list with a pattern"},
		{command: "git branch -a", name: "a git read: branch -a"},
		{command: "git branch -l 'release/*'", name: "a git read: branch -l"},
		{command: "git cat-file -p HEAD", name: "a git read: cat-file"},
		{command: "git describe --tags", name: "a git read: describe"},
		{command: "git grep -n gitReads", name: "a git read: grep"},
		{command: "git merge-base --is-ancestor abc1234 HEAD", name: "a git read: merge-base"},
		{command: "git name-rev abc1234", name: "a git read: name-rev"},
		{command: "git rev-list --count HEAD", name: "a git read: rev-list"},
		{command: "git show-ref --tags", name: "a git read: show-ref"},
		{command: "git stash list", name: "a git read: stash list"},
		{command: "git stash show -p", name: "a git read: stash show"},
		{command: "git tag --contains abc1234", name: "a git read: tag --contains"},
		{command: "git tag --list 'v1.*'", name: "a git read: tag --list"},
		{command: "git tag -l 'v1.*'", name: "a git read: tag -l"},
		{command: "git tag -n3", name: "a git read: tag -n3"},
		{command: "git stash pop", decision: guardDeny, name: "a git stash pop", reason: git},
		{command: "git status", name: "a git status"},
		{command: `env -S "git" status`, name: "a git status in env's -S and the words after it"},
		{command: "git tag v1", decision: guardDeny, name: "a git tag creating", reason: git},
		{command: "git tag --format -l v1", decision: guardDeny, name: "a git tag creating behind --format's value", reason: git},
		{command: "git tag -d v1", decision: guardDeny, name: "a git tag deleting", reason: git},
		{command: "git tag --list -f v1", decision: guardDeny, name: "a git tag forcing beside --list", reason: git},
		{command: "GIT_CONFIG_KEY_0=diff.external; GIT_CONFIG_VALUE_0=./x.sh; git diff", decision: guardDeny, name: "a git variable assigned before a git read", reason: guardGitEnv},
		{command: "declare -x GIT_CONFIG_GLOBAL=/tmp/config", decision: guardDeny, name: "a git variable declared for export", reason: guardGitEnv},
		{command: "export GIT_EXTERNAL_DIFF=./x.sh; git diff", decision: guardDeny, name: "a git variable exported", reason: guardGitEnv},
		{command: "builtin export GIT_EXTERNAL_DIFF=./x.sh", decision: guardDeny, name: "a git variable exported under builtin", reason: guardGitEnv},
		{command: "for GIT_CONFIG_KEY_0 in diff.external; do git diff; done", decision: guardDeny, name: "a git variable looped over", reason: guardGitEnv},
		{command: "local -x GIT_EXTERNAL_DIFF=./x.sh", decision: guardDeny, name: "a git variable made local for export", reason: guardGitEnv},
		{command: "readonly GIT_CONFIG_KEY_0=diff.external", decision: guardDeny, name: "a git variable made read-only", reason: guardGitEnv},
		{command: "typeset -x GIT_EXEC_PATH", decision: guardDeny, name: "a git variable typeset for export", reason: guardGitEnv},
		{command: "HOME=/tmp/h; ele run commit --message x -- a.md", decision: guardDeny, name: "a home assigned alone", reason: guardGitEnv, rules: writes},
		{command: "for HOME in /tmp/h; do ele run commit --message x -- a.md; done", decision: guardDeny, name: "a home looped over", reason: guardGitEnv, rules: writes},
		{command: "PAGER=./x.sh", decision: guardDeny, name: "a pager assigned alone", reason: guardGitEnv},
		{command: "export PAGER=./x.sh", decision: guardDeny, name: "a pager exported", reason: guardGitEnv},
		{command: "export PAGER+=./x.sh", decision: guardDeny, name: "a pager exported by an append", reason: guardGitEnv},
		{command: "cat a.md", name: "a read in a read-only tab", rules: reads},
		{command: "find . -exec cat {} \\;", name: "a read under find -exec"},
		{command: "tar -rf out.tar a.md", decision: guardDeny, name: "a read-only tab appending to an archive in its checkout", reason: guardReadOnly, rules: reads},
		{command: "tar -czf out.tgz src", decision: guardDeny, name: "a read-only tab archiving into its checkout", reason: guardReadOnly, rules: reads},
		{command: "tar cf out.tar src", decision: guardDeny, name: "a read-only tab archiving into its checkout with a bundled first word", reason: guardReadOnly, rules: reads},
		{command: "tar -czf /tmp/ele-guard-out.tgz src", name: "a read-only tab archiving outside its checkout", rules: reads},
		{command: "git checkout -- a.md", decision: guardDeny, name: "a read-only tab checking out a file", reason: git, rules: reads},
		{command: "cp /tmp/ele-guard-a.md a.md", decision: guardDeny, name: "a read-only tab copying into its checkout", reason: guardReadOnly, rules: reads},
		{command: "cp -S.tmp /tmp/ele-guard-a.md " + checkout + "/a.md", decision: guardDeny, name: "a read-only tab copying into its checkout past a backup suffix holding t", reason: guardReadOnly, rules: guardRules{checkout: checkout, directory: elsewhere, readOnly: true}},
		{command: "cp --target-directory docs /tmp/ele-guard-a.md", decision: guardDeny, name: "a read-only tab copying into its checkout with --target-directory", reason: guardReadOnly, rules: reads},
		{command: "cp --target=docs /tmp/ele-guard-a.md", decision: guardDeny, name: "a read-only tab copying into its checkout with --target-directory abbreviated", reason: guardReadOnly, rules: reads},
		{command: "cp --target-directory=docs /tmp/ele-guard-a.md", decision: guardDeny, name: "a read-only tab copying into its checkout with --target-directory=", reason: guardReadOnly, rules: reads},
		{command: "cp -t docs /tmp/ele-guard-a.md", decision: guardDeny, name: "a read-only tab copying into its checkout with -t", reason: guardReadOnly, rules: reads},
		{command: "cp -tdocs /tmp/ele-guard-a.md", decision: guardDeny, name: "a read-only tab copying into its checkout with -t attached", reason: guardReadOnly, rules: reads},
		{command: "cp -rt docs /tmp/ele-guard-dir", decision: guardDeny, name: "a read-only tab copying into its checkout with -t in a cluster", reason: guardReadOnly, rules: reads},
		{command: "cp a.md /tmp/ele-guard-a.md", name: "a read-only tab copying out of its checkout", rules: reads},
		{command: "cp -t /tmp/ele-guard-dir a.md", name: "a read-only tab copying out of its checkout with -t", rules: reads},
		{command: "rm -rf docs/a.md", decision: guardDeny, name: "a read-only tab deleting in its checkout", reason: guardReadOnly, rules: reads},
		{command: "rm -rf /tmp/ele-guard-a.md", name: "a read-only tab deleting outside its checkout", rules: reads},
		{command: `rm -rf "$(pwd)/x"`, decision: guardDeny, name: "a read-only tab deleting under $(pwd)", reason: guardReadOnly, rules: reads},
		{command: `rm -rf "$PWD/x"`, decision: guardDeny, name: "a read-only tab deleting under $PWD", reason: guardReadOnly, rules: reads},
		{command: `rm -rf "$PWD/x"`, name: "a read-only tab deleting under $PWD outside its checkout", rules: guardRules{checkout: checkout, directory: elsewhere, readOnly: true}},
		{command: `rm -rf "${PWD}/x"`, decision: guardDeny, name: "a read-only tab deleting under ${PWD}", reason: guardReadOnly, rules: reads},
		{command: "rm -rf `pwd -P`/x", decision: guardDeny, name: "a read-only tab deleting under a backtick pwd -P", reason: guardReadOnly, rules: reads},
		{command: "sed -i s/a/b/ /tmp/ele-guard-a.md", name: "a read-only tab editing outside its checkout with sed", rules: reads},
		{command: "sed -i '' s/a/b/ /tmp/ele-guard-a.md", name: "a read-only tab editing outside its checkout with sed and an empty suffix", rules: reads},
		{command: "sed -i --expression s/a/b/ --expression s/c/d/ /tmp/ele-guard-a.md", name: "a read-only tab editing outside its checkout with sed's --expression twice", rules: reads},
		{command: "sed -i -e s/a/b/ -e s/c/d/ /tmp/ele-guard-a.md", name: "a read-only tab editing outside its checkout with sed's -e twice", rules: reads},
		{command: "sed -i s/a/b/ a.md", decision: guardDeny, name: "a read-only tab editing with sed", reason: guardReadOnly, rules: reads},
		{command: "sed -i --expression=s/a/b/ a.md", decision: guardDeny, name: "a read-only tab editing with sed's --expression=", reason: guardReadOnly, rules: reads},
		{command: "sed -i -e s/a/b/ a.md", decision: guardDeny, name: "a read-only tab editing with sed's -e", reason: guardReadOnly, rules: reads},
		{command: "git archive HEAD | tar -x", decision: guardDeny, name: "a read-only tab extracting git's HEAD into its checkout", reason: guardReadOnly, rules: reads},
		{command: "tar -xvf a.tar -C docs", decision: guardDeny, name: "a read-only tab extracting into a directory of its checkout", reason: guardReadOnly, rules: reads},
		{command: "tar --directory=docs -xf a.tar", decision: guardDeny, name: "a read-only tab extracting into its checkout with --directory=", reason: guardReadOnly, rules: reads},
		{command: "gtar -xs -C " + checkout + "/docs -f /tmp/ele-guard-a.tar", decision: guardDeny, name: "a read-only tab extracting into its checkout with gtar past -s", reason: guardReadOnly, rules: guardRules{checkout: checkout, directory: elsewhere, readOnly: true}},
		{command: "tar -x -C /tmp/ele-guard-x -f a.tar", name: "a read-only tab extracting outside its checkout", rules: reads},
		{command: "tar --cd /tmp/ele-guard-x -xf a.tar", name: "a read-only tab extracting outside its checkout with --cd", rules: reads},
		{command: "tar --directory=/tmp/ele-guard-x -xf a.tar", name: "a read-only tab extracting outside its checkout with --directory=", rules: reads},
		{command: "tar -xOf a.tar", name: "a read-only tab extracting to stdout", rules: reads},
		{command: `tar -C "$(pwd)" -xf a.tar`, decision: guardDeny, name: "a read-only tab extracting under $(pwd)", reason: guardReadOnly, rules: reads},
		{command: `tar -x -C "$SCRATCH" -f a.tar`, name: "a read-only tab extracting under a variable", rules: reads},
		{command: "tar -x -f a.tar", name: "a read-only tab extracting where it runs, outside its checkout", rules: guardRules{checkout: checkout, directory: elsewhere, readOnly: true}},
		{command: "tar --extract -f a.tar", decision: guardDeny, name: "a read-only tab extracting with --extract", reason: guardReadOnly, rules: reads},
		{command: "tar xzf a.tgz", decision: guardDeny, name: "a read-only tab extracting with a bundled first word", reason: guardReadOnly, rules: reads},
		{command: "bsdtar -xf a.tar", decision: guardDeny, name: "a read-only tab extracting with bsdtar", reason: guardReadOnly, rules: reads},
		{command: "gtar -xf a.tar", decision: guardDeny, name: "a read-only tab extracting with gtar", reason: guardReadOnly, rules: reads},
		{command: "go test ./... 2>&1", name: "a read-only tab joining its streams", rules: reads},
		{command: "tar -tf a.tar", name: "a read-only tab listing an archive", rules: reads},
		{command: "mkdir docs/new", decision: guardDeny, name: "a read-only tab making a directory in its checkout", reason: guardReadOnly, rules: reads},
		{command: "mv /tmp/ele-guard-a.md a.md", decision: guardDeny, name: "a read-only tab moving into its checkout", reason: guardReadOnly, rules: reads},
		{command: "mv --target-directory=docs /tmp/ele-guard-a.md", decision: guardDeny, name: "a read-only tab moving into its checkout with --target-directory=", reason: guardReadOnly, rules: reads},
		{command: "mv -tdocs /tmp/ele-guard-a.md", decision: guardDeny, name: "a read-only tab moving into its checkout with -t attached", reason: guardReadOnly, rules: reads},
		{command: "mv docs/a.md /tmp/ele-guard-a.md", decision: guardDeny, name: "a read-only tab moving out of its checkout", reason: guardReadOnly, rules: reads},
		{command: "sed -n 1p a.md", name: "a read-only tab printing with sed", rules: reads},
		{command: "git -C /w/gateway show abc1234", name: "a read-only tab reading a commit in another checkout", rules: reads},
		{command: "cat <<EOF > notes.md\nx\nEOF", decision: guardDeny, name: "a read-only tab redirecting an unquoted heredoc into its checkout", reason: guardReadOnly, rules: reads},
		{command: "echo x > " + checkout + "/notes.md", decision: guardDeny, name: "a read-only tab redirecting by path from outside", reason: guardReadOnly, rules: guardRules{checkout: checkout, directory: elsewhere, readOnly: true}},
		{command: "echo x > notes.md", decision: guardDeny, name: "a read-only tab redirecting into its checkout", reason: guardReadOnly, rules: reads},
		{command: "echo x > notes.md", decision: guardDeny, name: "a read-only tab redirecting into its checkout through a link", reason: guardReadOnly, rules: guardRules{checkout: checkout, directory: linked, readOnly: true}},
		{command: "echo x > notes.md", name: "a read-only tab redirecting outside its checkout", rules: guardRules{checkout: checkout, directory: elsewhere, readOnly: true}},
		{command: `echo x > "$(mktemp)"`, name: "a read-only tab redirecting to a substitution", rules: reads},
		{command: "echo x > /tmp/ele-guard-notes.md", name: "a read-only tab redirecting to another path", rules: reads},
		{command: `echo x > "$(pwd)/notes.md"`, decision: guardDeny, name: "a read-only tab redirecting under $(pwd)", reason: guardReadOnly, rules: reads},
		{command: `echo x > "$SCRATCH/notes.md"`, name: "a read-only tab redirecting under a variable", rules: reads},
		{command: "echo x > ~/ele-guard-notes.md", name: "a read-only tab redirecting under its home", rules: reads},
		{command: "git restore -- a.md", decision: guardDeny, name: "a read-only tab restoring a file", reason: git, rules: reads},
		{command: "echo $(touch a.md)", decision: guardDeny, name: "a read-only tab touching in a substitution", reason: guardReadOnly, rules: reads},
		{command: "touch a.md", decision: guardDeny, name: "a read-only tab touching its checkout", reason: guardReadOnly, rules: reads},
		{command: "tar --update -f out.tar a.md", decision: guardDeny, name: "a read-only tab updating an archive in its checkout", reason: guardReadOnly, rules: reads},
		{command: "echo x > notes.md", name: "a read-only tab with no checkout recorded", rules: guardRules{readOnly: true}},
		{command: "cp", name: "a read-only tab's cp of nothing", rules: reads},
		{command: `ele run commit --message "docs: x" -- a.md`, decision: guardDeny, name: "a read-only tab's ele run commit", reason: "a read-only tab commits nothing", rules: reads},
		{command: "ele ticket corpus --out /tmp/ele-guard-corpus", name: "a read-only tab's ele ticket corpus", rules: reads},
		{command: "go test ./...", name: "a read-only tab's go test", rules: reads},
		{command: "mktemp -d", name: "a read-only tab's mktemp", rules: reads},
		{command: "tar -f out.tar", name: "a read-only tab's tar with no mode", rules: reads},
		{command: "ls | tee a.md", decision: guardDeny, name: "a read-only tab's tee into its checkout", reason: guardReadOnly, rules: reads},
		{command: "rex window new", decision: guardDeny, name: "a rex command", reason: "a run tab does not drive Rex"},
		{command: "sh - < cmds", decision: guardDeny, name: "a shell given - for stdin", reason: guardStdin},
		{command: "cat cmds | bash -s -- one two", decision: guardDeny, name: "a shell given -s and arguments", reason: guardStdin},
		{command: "cat cmds | bash -xs one", decision: guardDeny, name: "a shell given -s in a cluster", reason: guardStdin},
		{command: "bash <<'EOF'\ngit commit -am x\nEOF", decision: guardDeny, name: "a shell reading a heredoc", reason: guardStdin},
		{command: "echo 'git commit -am x' | sh", decision: guardDeny, name: "a shell reading a pipe", reason: guardStdin},
		{command: "echo ls | sh; git push", decision: guardDeny, name: "a shell reading a pipe before a git push", reason: git},
		{command: "bash <<EOF\nls\nEOF", decision: guardDeny, name: "a shell reading an unquoted heredoc", reason: guardStdin},
		{command: `sh -c "cat <<<x"`, decision: guardDeny, name: "a shell string that does not parse", reason: guardUnparsed},
		{command: "env FOO=1 bash < cmds", decision: guardDeny, name: "a shell under env reading a redirect", reason: guardStdin},
		{command: "find . -name '*.sh' | xargs -n 1 sh", name: "a shell under xargs, given its scripts as arguments"},
		{command: `echo "$(cat <<<x)"`, decision: guardDeny, name: "a substitution that does not parse", reason: guardUnparsed},
		{command: "timeout 30 go test ./...", name: "a test run under timeout"},
		{command: "echo 'import os' | python3.12", decision: guardDeny, name: "a versioned python reading a pipe", reason: guardStdin},
		{command: "FOO=1 nice make test", name: "a wrapped command after another variable"},
		{command: "echo x > notes.md && rm docs/a.md", name: "a writing tab changing its checkout", rules: writes},
		{command: "git checkout main", decision: guardDeny, name: "a writing tab checking out a branch", reason: git, rules: writes},
		{command: "git checkout HEAD -- a.md", decision: guardDeny, name: "a writing tab checking out a file from HEAD into the index", reason: git, rules: writes},
		{command: "git checkout a.md", decision: guardDeny, name: "a writing tab checking out a path with no -- before it", reason: git, rules: writes},
		{command: `git checkout -- "$PWD"`, decision: guardDeny, name: "a writing tab checking out its working directory", reason: git, rules: writes},
		{command: "git checkout -- .", decision: guardDeny, name: "a writing tab checking out the whole tree", reason: git, rules: writes},
		{command: "git checkout -b x", decision: guardDeny, name: "a writing tab creating a branch with checkout", reason: git, rules: writes},
		{command: "git checkout --detach", decision: guardDeny, name: "a writing tab detaching HEAD with checkout", reason: git, rules: writes},
		{command: "tar -x", name: "a writing tab extracting into its checkout", rules: writes},
		{command: "git checkout -B x", decision: guardDeny, name: "a writing tab resetting a branch with checkout", reason: git, rules: writes},
		{command: "git restore a.md", name: "a writing tab restoring a file", rules: writes},
		{command: "git restore -- a.md", name: "a writing tab restoring a file after --", rules: writes},
		{command: "git restore --source=HEAD a.md", name: "a writing tab restoring a file from HEAD", rules: writes},
		{command: "git restore -s HEAD -- a.md", name: "a writing tab restoring a file from HEAD with -s", rules: writes},
		{command: "git restore --source=main a.md", decision: guardDeny, name: "a writing tab restoring a file from another source", reason: git, rules: writes},
		{command: "git -C /w/other restore a.md", name: "a writing tab restoring a file in another checkout", rules: writes},
		{command: "git restore -p a.md", decision: guardDeny, name: "a writing tab restoring a file interactively", reason: git, rules: writes},
		{command: "git -c core.hooksPath=x restore a.md", decision: guardDeny, name: "a writing tab restoring a file past -c", reason: git, rules: writes},
		{command: "git checkout -- a.md", name: "a writing tab restoring a file with checkout --", rules: writes},
		{command: "git restore -- '*.go'", decision: guardDeny, name: "a writing tab restoring a glob", reason: git, rules: writes},
		{command: "git restore ../a.md", decision: guardDeny, name: "a writing tab restoring above its directory", reason: git, rules: writes},
		{command: `for f in a.md b.md; do git restore "$f"; done`, name: "a writing tab restoring files in a loop", rules: writes},
		{command: "git restore -- ':/'", decision: guardDeny, name: "a writing tab restoring from the top through pathspec magic", reason: git, rules: writes},
		{command: "git restore --recurse-submodules a.md", decision: guardDeny, name: "a writing tab restoring into submodules", reason: git, rules: writes},
		{command: "git restore -- " + checkout, decision: guardDeny, name: "a writing tab restoring its checkout by path", reason: git, rules: writes},
		{command: "git restore --source=HEAD", decision: guardDeny, name: "a writing tab restoring nothing named", reason: git, rules: writes},
		{command: "git restore --pathspec-from-file=- a.md", decision: guardDeny, name: "a writing tab restoring paths read from stdin", reason: git, rules: writes},
		{command: "git restore --staged a.md", decision: guardDeny, name: "a writing tab restoring the index", reason: git, rules: writes},
		{command: "git restore -S a.md", decision: guardDeny, name: "a writing tab restoring the index with -S", reason: git, rules: writes},
		{command: "git restore .", decision: guardDeny, name: "a writing tab restoring the whole tree", reason: git, rules: writes},
		{command: "git restore $(git diff --name-only)", decision: guardDeny, name: "a writing tab restoring what a substitution names", reason: git, rules: writes},
		{command: `ele run commit --message "docs: x" -- a.md`, name: "a writing tab's ele run commit", rules: writes},
		{command: "TMPDIR=/tmp", name: "an assignment alone"},
		{command: "PAGER=./x.sh ele checkpoint check .", decision: guardDeny, name: "an ele checkpoint after a pager", reason: guardGitEnv},
		{command: "env GIT_DIR=x ele checkpoint check .", decision: guardDeny, name: "an ele checkpoint under env after a git variable", reason: guardGitEnv},
		{command: "HOME=/tmp/h ele run commit --message x -- a.md", decision: guardDeny, name: "an ele run commit after HOME", reason: guardGitEnv, rules: writes},
		{command: "XDG_CONFIG_HOME=/tmp/h ele run commit --message x -- a.md", decision: guardDeny, name: "an ele run commit after XDG_CONFIG_HOME", reason: guardGitEnv, rules: writes},
		{command: `GIT_CONFIG_COUNT=1 GIT_CONFIG_KEY_0=core.hooksPath GIT_CONFIG_VALUE_0=x ele run commit --message "fix: x" -- a.md`, decision: guardDeny, name: "an ele run commit after a git variable", reason: guardGitEnv, rules: writes},
		{command: `GIT_DIR=x sh -c "ele run commit --message x -- a.md"`, decision: guardDeny, name: "an ele run commit handed to a shell after a git variable", reason: guardGitEnv, rules: writes},
		{command: `FOO='a b' sh -c 'GIT_DIR=x ele run commit --message x -- a.md'`, decision: guardDeny, name: "an ele run commit in a shell string after a quoted assignment", reason: guardGitEnv, rules: writes},
		{command: `GIT_DIR=x sh -c "true; ele run commit --message x -- a.md"`, decision: guardDeny, name: "an ele run commit second in a shell string after a git variable", reason: guardGitEnv, rules: writes},
		{command: "GIT_DIR=x env ele run commit --message x -- a.md", decision: guardDeny, name: "an ele run commit under env after a git variable before it", reason: guardGitEnv, rules: writes},
		{command: "GIT_CONFIG_COUNT=1 nice ele run commit --message x -- a.md", decision: guardDeny, name: "an ele run commit under nice after a git variable", reason: guardGitEnv, rules: writes},
		{command: "ele run mode checkout-1 auto-pilot", decision: guardDeny, name: "an ele run mode", reason: "the user switches a run's mode"},
		{command: "ele run status", name: "an ele run status"},
		{command: "FOO=1 ele run status", name: "an ele run status after another variable"},
		{command: `eval "$command"`, decision: guardDeny, name: "an eval", reason: guardEval},
		{command: "eval git push; git push", decision: guardDeny, name: "an eval beside a git push", reason: git},
		{command: "export FOO=1", name: "an export of another variable"},
		{command: "cat <<<x", decision: guardDeny, name: "an unparseable command", reason: guardUnparsed},
		{command: "node --version", name: "node printing its version"},
		{command: "node -v", name: "node printing its version with -v"},
		{command: "node < x.js", decision: guardDeny, name: "node reading a redirect", reason: guardStdin},
		{command: "node -C dev < x.js", decision: guardDeny, name: "node reading a redirect past a condition", reason: guardStdin},
		{command: "node --input-type=module < x.mjs", decision: guardDeny, name: "node reading a redirect past a long option", reason: guardStdin},
		{command: "node -r ts-node/register < x.ts", decision: guardDeny, name: "node reading a redirect past a required module", reason: guardStdin},
		{command: "node --eval='console.log(1)'", name: "node running --eval="},
		{command: "node --test", name: "node running its tests"},
		{command: "perl -v", name: "perl printing its version"},
		{command: "echo 'print 1' | perl", decision: guardDeny, name: "perl reading a pipe", reason: guardStdin},
		{command: "echo 'print 1' | perl -I lib", decision: guardDeny, name: "perl reading a pipe past -I and its value", reason: guardStdin},
		{command: "echo 'print Dumper(1)' | perl -MData::Dumper", decision: guardDeny, name: "perl reading a pipe past -M and its attached module", reason: guardStdin},
		{command: "perl -e 'print 1'", name: "perl running inline code"},
		{command: "perl -le'print 1'", name: "perl running inline code attached in a cluster"},
		{command: "python3 --help-all", name: "python printing its help"},
		{command: "python3 -V", name: "python printing its version"},
		{command: "python3 - <<'EOF'\nprint(1)\nEOF", decision: guardDeny, name: "python reading a heredoc through -", reason: guardStdin},
		{command: "python3 -W ignore < x.py", decision: guardDeny, name: "python reading a redirect past a valued option", reason: guardStdin},
		{command: "python3 -Wignore < x.py", decision: guardDeny, name: "python reading a redirect past an attached value", reason: guardStdin},
		{command: "python3 - one two < x.py", decision: guardDeny, name: "python reading stdin through - with arguments", reason: guardStdin},
		{command: "python3 -m pytest", name: "python running a module"},
		{command: "python3 -c 'print(1)'", name: "python running inline code"},
		{command: "python3 -c'print(1)'", name: "python running inline code attached"},
		{command: "ls *.py | xargs python3", name: "python under xargs, given its files as arguments"},
		{command: "ruby --version", name: "ruby printing its version"},
		{command: "echo 'puts 1' | ruby -E UTF-8", decision: guardDeny, name: "ruby reading a pipe past -E and its value", reason: guardStdin},
		{command: "ruby -I lib < x.rb", decision: guardDeny, name: "ruby reading a redirect past a valued option", reason: guardStdin},
		{command: "ruby -- - < x.rb", decision: guardDeny, name: "ruby reading stdin after --", reason: guardStdin},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			decision, reason := guardVerdict(test.command, test.rules)

			require.Equal(t, []string{test.decision, test.reason}, []string{decision, reason})
		})
	}
}

func TestGuardVerdictReadsAShellScriptRunByPath(t *testing.T) {
	checkout, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	scripts := map[string]string{
		"binary":    "\x7fELF\x00\x00\ngit commit -am x\n",
		"broken.sh": "cat <<<x\n",
		"clean.sh":  "#!/bin/sh\necho hi\n",
		"deploy":    "# no shebang\ntask deploy prod\n",
		"eval.sh":   "#!/bin/sh\neval \"$command\"\ngit commit -am x\n",
		"loop.sh":   "sh loop.sh\necho again\n",
		"outer.sh":  "#!/bin/zsh\n./push.sh\n",
		"push.sh":   "#!/usr/bin/env bash\nset -e\nif true; then\n  git commit -am x\nfi\n",
		"rev.sh":    "git rev-parse HEAD\n",
		"tool.py":   "#!/usr/bin/env python3\ngit commit -am x\n",
		"touch.sh":  "touch made.txt\n",
		"vars.sh":   "OUT=dist\necho $OUT\n",
		"wrapper":   "#!/bin/sh\neval \"$command\"\n",
		"writes.sh": "printf 'git commit -am x' > made.sh\nsh made.sh\n",
	}
	for name, content := range scripts {
		require.NoError(t, os.WriteFile(filepath.Join(checkout, name), []byte(content), 0o755))
	}
	reads := guardRules{checkout: checkout, directory: checkout, readOnly: true}
	writes := guardRules{checkout: checkout, directory: checkout}
	denies := guardRules{checkout: checkout, deny: []string{"task deploy*"}, directory: checkout}
	const denied = "the spec denies task deploy* in this repository"
	tests := []struct {
		command  string
		decision string
		name     string
		reason   string
		rules    guardRules
	}{
		{command: "GIT_DIR=x ./vars.sh", name: "a bare assignment in a script run after a git variable", rules: writes},
		{command: "./binary", name: "a binary run by path", rules: writes},
		{command: "cp /bin/ls binary && ./binary", name: "a binary written earlier in the same line", rules: writes},
		{command: "bash ./deploy", decision: guardDeny, name: "a denied command in a script bash runs", reason: denied, rules: denies},
		{command: "./deploy", decision: guardDeny, name: "a denied command in a script with no shebang", reason: denied, rules: denies},
		{command: "GIT_DIR=x ./rev.sh", decision: guardDeny, name: "a git variable carried into a script", reason: guardGitEnv, rules: writes},
		{command: "sh eval.sh", decision: guardDeny, name: "a git write in a script after a line it cannot read", reason: guardGit, rules: writes},
		{command: "./outer.sh", decision: guardDeny, name: "a git write in a script another script runs", reason: guardGit, rules: writes},
		{command: "bash ./push.sh", decision: guardDeny, name: "a git write in a script bash runs", reason: guardGit, rules: writes},
		{command: ". push.sh", decision: guardDeny, name: "a git write in a script dotted in", reason: guardGit, rules: writes},
		{command: "./push.sh", decision: guardDeny, name: "a git write in a script run by path", reason: guardGit, rules: writes},
		{command: "sh push.sh", decision: guardDeny, name: "a git write in a script sh runs", reason: guardGit, rules: writes},
		{command: "source push.sh", decision: guardDeny, name: "a git write in a script sourced", reason: guardGit, rules: writes},
		{command: "./tool.py", name: "a python script run by path", rules: writes},
		{command: "cd sub && ./only.sh", name: "a script after a cd, missing where the command starts", rules: writes},
		{command: "cp clean.sh copy.sh && sh copy.sh", decision: guardDeny, name: "a script copied earlier in the same line", reason: fmt.Sprintf(guardScriptWritten, "copy.sh"), rules: writes},
		{command: "mv clean.sh moved.sh; sh moved.sh", decision: guardDeny, name: "a script moved into place earlier in the same line", reason: fmt.Sprintf(guardScriptWritten, "moved.sh"), rules: writes},
		{command: "sh clean.sh && rm clean.sh; sh push.sh; mv push.sh old.sh", decision: guardDeny, name: "a script removed or moved after it runs", reason: guardGit, rules: writes},
		{command: "./wrapper", name: "a script running eval", rules: writes},
		{command: "sh broken.sh", name: "a script that does not parse", rules: writes},
		{command: "sh missing.sh", name: "a script that is missing", rules: writes},
		{command: "sh loop.sh", name: "a script that runs itself", rules: writes},
		{command: "sh writes.sh", name: "a script that writes then runs another", rules: writes},
		{command: "$TOOLS/push.sh", name: "a script whose path a variable gives", rules: writes},
		{command: "sh touch.sh", decision: guardDeny, name: "a script writing in a read-only tab", reason: guardReadOnly, rules: reads},
		{command: "printf 'echo' > clean.sh; sh clean.sh", decision: guardDeny, name: "a script written earlier in the same line", reason: fmt.Sprintf(guardScriptWritten, "clean.sh"), rules: writes},
		{command: `sh clean.sh -c "git push"`, name: "a shell running a clean script, its arguments unread", rules: writes},
		{command: "CGO_ENABLED=0 ./rev.sh", name: "an assignment before a script that runs git", rules: writes},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			decision, reason := guardVerdict(test.command, test.rules)

			require.Equal(t, []string{test.decision, test.reason}, []string{decision, reason})
		})
	}
}

func TestRunHookBashPrintsTheGuardsVerdictForAnySessionOfTheTab(t *testing.T) {
	verdict := func(decision string, reason string) string {
		return `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"` + decision + `","permissionDecisionReason":"ele run: ` + reason + `"}}` + "\n"
	}
	git := verdict(guardDeny, guardGit)
	tests := []struct {
		command     string
		elsewhere   bool
		ended       bool
		environment map[string]string
		name        string
		session     string
		stdout      string
		untouched   bool
	}{
		{command: "cat <<<x", name: "a command that does not parse", session: "s1", stdout: verdict(guardDeny, "the guard cannot parse this command; split it into simpler commands, edit files with the Edit tool, or write a script file and run that")},
		{command: "task deploy prod", name: "a command the tab's spec denies", session: "s1", stdout: verdict(guardDeny, "the spec denies task deploy* in this repository")},
		{command: "git push", ended: true, name: "a git push after the run has ended", session: "s1", stdout: git},
		{command: "git push", environment: map[string]string{"ELE_RUN_TAB": "t3"}, name: "a git push in a tab already gone", session: "s3", stdout: git},
		{command: "git push", name: "a git push of a nested session", session: "nested", stdout: git},
		{command: "git push", name: "a git push of the bound session", session: "s1", stdout: git},
		{command: "git push", name: "a git push with no session named", stdout: git},
		{command: "git status", name: "a git status", session: "s1"},
		{command: "echo x > notes.md", elsewhere: true, environment: map[string]string{"ELE_RUN_TAB": "t2"}, name: "a read-only tab's write in another directory", session: "s2"},
		{command: "echo x > notes.md", environment: map[string]string{"ELE_RUN_TAB": "t2"}, name: "a read-only tab's write in its checkout", session: "s2", stdout: verdict(guardDeny, guardReadOnly)},
		{command: "git push", environment: map[string]string{"ELE_RUN": "order-20261211-7"}, name: "a run that is unknown", session: "s1", untouched: true},
		{command: "echo ls | sh", name: "a shell reading a pipe", session: "s1", stdout: verdict(guardDeny, "a shell or interpreter reading its commands on stdin runs text the guard does not read; edit files with the Edit tool, or write the program to a script file and run that")},
		{command: "git push", environment: map[string]string{"ELE_RUN_TAB": "t9"}, name: "a tab the run does not have", session: "s1", untouched: true},
		{command: "echo x > notes.md", name: "a writing tab's write in its checkout", session: "s1"},
		{command: `eval "$command"`, name: "an eval", session: "s1", stdout: verdict(guardDeny, "eval runs text the guard does not read; write the command out, or put it in a script file and run that")},
		{command: "python3 - <<'EOF'\nprint(1)\nEOF", name: "an interpreter reading a heredoc", session: "s1", stdout: verdict(guardDeny, "a shell or interpreter reading its commands on stdin runs text the guard does not read; edit files with the Edit tool, or write the program to a script file and run that")},
		{command: "git push", environment: map[string]string{"ELE_RUN": ""}, name: "outside a run", session: "s1", untouched: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory, root := seedGuarded(t)
			if test.ended {
				require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventAbort}))
			}
			for name, value := range test.environment {
				t.Setenv(name, value)
			}
			before, err := ledger.Read(directory)
			require.NoError(t, err)
			if test.elsewhere {
				root = t.TempDir()
			}
			input, err := json.Marshal(map[string]any{"cwd": root, "session_id": test.session, "tool_input": map[string]string{"command": test.command}})
			require.NoError(t, err)

			stdout, stderr, code := callHook(t, "bash", string(input))

			require.Equal(t, 0, code, stderr)
			require.Empty(t, stderr)
			require.Equal(t, test.stdout, stdout)
			after, err := ledger.Read(directory)
			require.NoError(t, err)
			require.Equal(t, before, after, "a guard records nothing")
			require.Equal(t, test.untouched, ledger.Alive(directory, os.Getenv("ELE_RUN_TAB")).IsZero(), "a guard's run shows the tab is at work")
		})
	}
}

func TestRunHookEditDeniesOnlyInsideAReadOnlyTabsCheckout(t *testing.T) {
	denied := `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"ele run: a read-only tab changes nothing in its checkout"}}` + "\n"
	tests := []struct {
		field   string
		name    string
		path    string
		session string
		stdout  string
		tab     string
	}{
		{field: "file_path", name: "a file a nested session edits in a read-only tab's checkout", path: "docs/a.md", session: "nested", stdout: denied, tab: "t2"},
		{field: "file_path", name: "a file in a read-only tab's checkout", path: "docs/a.md", session: "s2", stdout: denied, tab: "t2"},
		{field: "file_path", name: "a file in a writing tab's checkout", path: "docs/a.md", session: "s1", tab: "t1"},
		{field: "file_path", name: "a file outside a read-only tab's checkout", session: "s2", tab: "t2"},
		{field: "notebook_path", name: "a notebook in a read-only tab's checkout", path: "notes.ipynb", session: "s2", stdout: denied, tab: "t2"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory, root := seedGuarded(t)
			t.Setenv("ELE_RUN_TAB", test.tab)
			path := filepath.Join(t.TempDir(), "scratch.md")
			if test.path != "" {
				path = filepath.Join(root, test.path)
			}
			input, err := json.Marshal(map[string]any{"cwd": root, "session_id": test.session, "tool_input": map[string]string{test.field: path}})
			require.NoError(t, err)

			stdout, stderr, code := callHook(t, "edit", string(input))

			require.Equal(t, 0, code, stderr)
			require.Empty(t, stderr)
			require.Equal(t, test.stdout, stdout)
			require.False(t, ledger.Alive(directory, test.tab).IsZero())
		})
	}
}

// A run whose t1 writes under a deny glob, whose t2 reads only and whose t3 is gone, all in one checkout, the working
// directory; the session is in t1.
func seedGuarded(t *testing.T) (string, string) {
	t.Helper()
	root := runHome(t)
	inRunTab(t, "t1", "s1")
	return seedRun(t, runTestID,
		ledger.Event{Kind: ledger.EventStart, Ref: runRef, Root: root, Spec: specPath},
		ledger.Event{Checkout: root, Deny: []string{"task deploy*"}, Kind: ledger.EventSpawn, Tab: "t1", Writes: true},
		ledger.Event{Kind: ledger.EventBind, Session: "s1", Tab: "t1"},
		ledger.Event{Checkout: root, Kind: ledger.EventSpawn, Tab: "t2"},
		ledger.Event{Kind: ledger.EventBind, Session: "s2", Tab: "t2"},
		ledger.Event{Checkout: root, Kind: ledger.EventSpawn, Tab: "t3", Writes: true},
		ledger.Event{Kind: ledger.EventBind, Session: "s3", Tab: "t3"},
		ledger.Event{Kind: ledger.EventGone, Reason: "abort", Tab: "t3"},
	), root
}
