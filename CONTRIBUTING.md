# Contributing

## Setup

Working from a clone needs Go, at the version in `go.mod`, and
[Task](https://taskfile.dev). Every task needs Go, for the Taskfile's global
variables.

```sh
task setup
```

downloads the modules and installs the pinned Go tools the gates call
(`task setup-tools` alone reinstalls them). The gates check that each tool
loading Go packages was built with the Go in use, since one built by an older
Go reports nothing under a newer one; after a Go upgrade, run
`task setup-tools` again.

`task setup-rumdl` installs rumdl at the version `Taskfile.tools.yml` pins,
with pipx, as CI does; it needs pipx. Homebrew installs only the latest, so
remove a Homebrew rumdl, which would shadow pipx's on `PATH`. `task format` and
`task lint` refuse any other version, naming the pinned one, since another
rumdl's rules can fail a commit CI passes. `shellcheck` is installed by hand,
with Homebrew or your package manager; CI pins shellcheck 0.11.0 and Task
3.54.0. [Bun](https://bun.sh) runs the omp extension's tests, `task test-omp`,
which `task check` includes; CI pins Bun 1.4.5, the version omp 19.4.9 is built
on, as of 2026-12-08.

`task` with no target lists them all.

## Build and run

The plugin's hooks call `ele` from `PATH`, so the `ele` there must be at least
as new as the plugin.

- `task install` builds the clone into `~/.local/bin` (`ELE_INSTALL_DIR`
  overrides), the directory `install.sh` writes, and fails unless `PATH` finds
  that copy first. With the clone build in another directory, a release there
  shadowed it, so a feature could not be tried in sessions or evals before
  publishing. Whichever of `task install` and `task upgrade` ran last is the
  `ele` every session's hooks run; `ele version` prints a tag for a release and
  a pseudo-version for a clone build
- `task dev` runs `task install`, then starts `claude --plugin-dir ./plugin`;
  flags after `--` go to `claude`. As of 2026-10-22 that session loads the
  clone's plugin as `ele@inline` in place of the installed
  `ele@claude-ephant`, for that session only, its SessionStart, Stop and
  UserPromptSubmit hooks each running once; SessionEnd was not observed
- `task dev:omp` runs `task install`, then starts
  `omp --plugin-dir ./plugin`, which, as of 2026-12-08 with omp 19.4.9, adds
  the clone's plugin, its skills and its extension `hooks/pre/ele.ts`, to that
  session; flags after `--` go to `omp`
- `task install:local` runs `task install`, then updates the installed plugin
  to the last commit pushed to `main`, in Claude Code and, where omp has it
  installed, in omp
- `task upgrade` puts the release back: it runs `task release:script`, then
  updates the marketplace and the plugin, with `gh` and `claude`, and with
  `omp` where omp has the plugin installed. Sessions already open load the
  plugin after `/reload-plugins` in Claude Code, and after a restart in omp.
  omp's plugin is upgraded by name, `omp plugin upgrade ele@claude-ephant`:
  the catalog declares no version, and as of 2026-12-08 omp 19.4.9's upgrade
  of every plugin skips one without
- `task release:brew`, `task release:go` and `task release:script` each install
  the latest release one way: Homebrew, `go install …@<tag>`, or `install.sh`.
  Each fails unless that copy is first on `PATH` and `ele version` prints the
  release's tag, and names every copy behind it
- `task run -- <args>` runs `ele` from source; `task build` builds it into
  `dist/`

## Checks

- `task check` runs `lint`, `lint-docs`, `unused`, `tidy-check`, `test` and
  `test-omp`, which runs the omp extension's tests with `bun test ./omp`.
  `task test FORCE=1` and `task check FORCE=1` bypass the test cache
- `task audit` runs `govulncheck`. It needs the network, so `check` leaves it
  out
- `task format` formats Go, with `gofmt -s`, and Markdown; `task precommit`
  rewrites with `go fix`, formats, then runs `check`, so `check` passes the
  tree left to commit
- `lint` runs `gofmt -s`, `go vet`, `shadow`, `staticcheck`, `shellcheck` on
  `install.sh`, `actionlint` on the workflows, their `run:` blocks through
  shellcheck, and `rumdl`, which also fails a relative link to a missing file
  or heading. `lint-docs` fails a `.go` or `.html` line-number citation, or a
  note id, under `docs/` or `.documentation/`: cite a package and an
  identifier, and describe what was observed in place of a note id
- `test` includes the skill lint, `internal/skilllint`, over
  `plugin/skills/`: a skill the model can invoke has `Use when` in its
  description, each relative link resolves, each `SKILL.md` stays under 500
  lines, a skill keeps nothing beside `SKILL.md` but `references/`,
  `scripts/`, `assets/` and `reviewers/`, its front matter `name` equals its
  directory, the directory is in `[a-z0-9-]` and its `description` is one
  non-empty line, since omp's extension turns a typed `/ele:<skill>` into
  `/skill:<skill>` and describes the `ele:<skill>` row by it; no skill and
  command share a name; and each skill and each
  `plugin/commands/` slash command has a `/ele:<name>` row under
  `docs/commands.md`'s Skills and slash commands and under `README.md`'s
  Skills at a glance; a row in either, and a `/ele:<name>` in
  `docs/commands.md`'s Used by the skills and hooks table, naming no present
  skill or command fails too; it also holds `plugin.json`'s name and
  description equal to `marketplace.json`'s entry for `ele`
- `test` also includes the section lint, in `internal/skilllint`, over all
  Markdown under `plugin/` and `.documentation/specs`: every `§N` outside
  code spans and fences, fences read as `ele plan` reads them, resolves to a
  `## N.` heading, against the skill whose name is attached to it on its line
  or across one line break (`ticket-audit's §10`, `checkpoint §2`,
  `§7 of the checkpoint's SKILL.md`), else the file's declaration, "§ numbers
  below are `<skill>/SKILL.md`'s", else its own headings; a declaration naming
  no skill fails, and a spec `§N` must have its skill name attached, since
  specs carry no declaration
- `test` also includes the help check, in `cmd/ele`: every synopsis line of
  ele's help, cmd/ele's `usage`, is a whole line of `docs/commands.md`, and
  every `ele` line in that file's code fences is one of them, so a changed
  flag or command fails until both match; and `--help` is run for every
  command path `usage` names, so a new command or subcommand needs no other
  test edit
- `test` also includes the citation check over `docs/` and
  `.documentation/specs`, wrapped code spans joined and fences read as
  `ele plan` reads them. `internal/doclint` holds each code citation in prose
  to the tree: a repository path under an existing top-level directory,
  `pkg.Ident` naming a package under `internal/`, and a Go package beside an
  identifier; an identifier is read only when exported or declared, a span
  ending in a file extension is a file name unless the package declares the
  name, and a path under `.git` is not read. `cmd/ele`'s
  `TestDocsCiteOnlyUsage` holds each `ele` citation in prose, and each fenced
  `ele` line outside `docs/commands.md` up to the first `#` after a space, to
  `usage`: the longest command path, then its flags, a group only alone or
  before `--help`, `-h`, a `<placeholder>` or a bare `--`, `a|b` expanded,
  nothing read after a bare `--`, and a span holding `: <` left as a quoted
  message. Each test keeps two lists, one reason an entry: citations of code
  not yet built, which fail once they resolve, and spans not this
  repository's; an entry on either list that no document holds fails
- `test` also includes the options check, `internal/config`'s
  `TestDocsHoldEveryOption`: the README's Options list,
  `docs/data-and-privacy.md`'s Options table and the design spec's Options
  bullet each name exactly `config.Options`' keys, each with its `Default`,
  so a key added, renamed or removed, or a default changed, fails naming the
  key and the doc until all three match. It reads names and defaults only,
  not descriptions
- CI runs `task check FORCE=1` and `task audit` on every pull request, every
  push to `main` and weekly

## Evals

`task eval` runs the installed plugin's eval cases with `claude plugin eval`,
and `task eval -- ./plugin` the clone's. Each case is a directory under
`plugin/evals/` with `graders/` that score the session, and either a
`prompt.md` whose front matter sets its runs, turns and tools, or a `case.yaml`
that sets those and the prompt and can name a `scaffold.sh` that prepares the
sandbox first. `task eval` grants Bash, WebFetch, WebSearch and Write, which a
case gets only when its own tools list them, though as of 2026-12-23 (claude
2.1.352) a case without Bash in its tools still ran `ls` and `cat`, `ls`
outside its working directory too, and `mkdir -p` in it. Each run is a real
session on your account and costs model calls, so no gate runs it. The
`research-cited-file` case needs the network: it fetches `go.dev`. The
`recipe-audit` case needs Go on `PATH`: its `reports-stale-flag` grader wants
the audit to report `go build`'s missing `-fastlink`, found from Go's help,
and its `reports-stale-pin` grader wants the scaffold's `go1.21.0` reported as
older than the installed Go, which must be 1.22 or newer. The
`diagnose-loop-first` case needs Go 1.22 or newer on `PATH` too: its loop
runs the scaffold's planted bug with `go run` or `go test`. The
`write-report-whatsapp`, `write-report-pr` and `run-tab-checkpoint` cases need a
git that runs in the sandbox: as of 2026-11-17 (claude 2.1.311) `/usr/bin/git`
fails on its xcrun cache, and the `write-report-whatsapp` session passed with
Homebrew's git; a machine with no such git is not tried.

The `checkpoint-seeded-*` cases test checkpoint's reviewers against planted
defects. Each scaffold freezes the diff, or both diffs for the re-review, and
writes the reviewer's inputs. The session launches one reviewer as the
checkpoint skill does and prints its reply:

- `pipe-status`, `empty-input` and `unquoted-path` launch the full-mode Bugs
  reviewer, each over one planted defect
- `small-off-by-one` launches the small-mode reviewer over one planted defect
- `clean` launches the Bugs reviewer over a diff with no defect
- `rereview-cd` launches the re-reviewer over a defect that a fix introduced

Each case's graders check the agent type launched, the effort and the inputs
given. Each case runs three times, and a defect counts as caught when its
grader passes in two of them. The threshold below fails a case on any failed
run, so read the verdicts per grader and run from `--json`'s output.

A grader is deterministic wherever the trace or the reply allows: a judge's
verdict can flip between runs on the same reply, and `task eval`'s default
threshold of 1.0 fails a case on one failed grader in one run. Lowering the
threshold hides a real failure along with a flaky one.

- A fact the trace holds, a command run, a file written or a tool called, is a
  `tool_used` grader: the trace records it, so nothing needs judging
- A literal the reply must or must not hold, such as a path or a command name,
  is a `regex` grader on `last_message`: a literal needs no judge
- An `llm` grader judges one claim neither can check, and only a claim the case
  exists to test: each judge grader is another vote that can fail the case. A
  secondary claim, one a deterministic grader already makes unlikely to fail,
  is dropped, each claim of a grader reviewed first: trimming to the main claim
  unread drops checks the case was written for
- AskUserQuestion does not load in the eval sandbox (as of 2026-10-29, claude
  2.1.308), so an ask is graded on the reply, and its behaviour is also checked
  in a real session, the only place the tool is called
- A `max: 0` `tool_used` pattern must not match the command it guards where a
  quoted argument names it, such as `forge` in `grep -E "x|forge"`, or a case
  that only reads the command fails; and it must match the command however
  it is invoked, by path, through `env` or `sh -c`, or after a pipe, or a run
  slips past

## Self-audit

The repository's own skill `.claude/skills/self-audit/SKILL.md`, which Claude
Code lists as `/self-audit` in a session started at the checkout's root,
audits ele from its own records, through the `ele` CLI only. Over a window, by
default the last 7 days, it reads:

- the Stop-hook blocks, every owner's, giving each checkpoint-gate block the
  cause of the line it fired on, sorting each that no checkpoint followed into
  real or false by cause, and counting how many notes asks a note followed
- `reply` events per day, beside the gate blocks per day
- the lines `ele checkpoint cleared` lists, for a reader to judge whether a
  rule let a done claim through
- `ele stop-check --replay`, where the notes ask as built decides differently
  from the recorded one
- `ele checkpoint stats`, for a check or reviewer refuted a third of the time
  or more
- `ele flag list` for each owner and project with a Stop in the window, a bad
  flag on ele's own behaviour a finding
- the mining backlog's age, which it reports but never refreshes: `/ele:mine`
  is yours to run

It prints a report with each source's figures and proposes each fault it finds
as a plan candidate through `/ele:remember`, skipping one a live candidate or
an active plan already holds, and writes no other note. Run it weekly, and
after a release that changes a hook or the checkpoint gate, so a new fault
shows within a window. A run takes several minutes, more with many unchecked
gate blocks to read, and needs Go: it classifies a gate block's Bash commands
with `cmd/ele`'s own code in a throwaway test that `go test -overlay` reads
from a scratch directory, so nothing is written into the checkout.

## Repository layout

| Path                 | Holds                                                                                                                             |
| -------------------- | --------------------------------------------------------------------------------------------------------------------------------- |
| `cmd/ele/`           | the `ele` command and its subcommands                                                                                             |
| `internal/`          | the packages behind it                                                                                                            |
| `plugin/`            | the `ele` plugin: `skills/`, `commands/`, `agents/`, `hooks/hooks.json`, `evals/`, and `reference/` for files several skills read |
| `plugin/hooks/pre/ele.ts` | ele's hooks for omp, an extension omp loads from the plugin; Claude Code reads only `hooks.json` |
| `omp/`               | the omp extension's tests, kept out of `plugin/`: as of 2026-12-08, omp 19.4.9 loads every file in `hooks/pre/` as an extension, and every file under `plugin/` is copied into each install |
| `.claude-plugin/`    | the marketplace that serves `plugin/`                                                                                             |
| `.claude/skills/`    | the repository's own skills, run by contributors from the checkout: `self-audit` |
| `docs/`              | user guides, linked from the README                                                                                               |
| `.documentation/`    | `specs/` and `plans/`                                                                                                             |
| `.github/workflows/` | `ci.yml`, `release.yml` and `tap.yml`                                                                                             |
| `install.sh`         | the install script                                                                                                                |

`plugin/hooks/pre/ele.ts` and `omp/ele.test.ts` are the repository's only
TypeScript: as of 2026-12-08, omp 19.4.9 loads an extension only as TypeScript
or JavaScript. TypeScript stays limited to the omp extension and its tests;
everything else is Go or shell script.

## Specs and plans

The specs under [`.documentation/specs/`](.documentation/specs/) describe the
current design: behaviour, constraints and the reason for each decision. They
hold no history; git keeps it.

The plans under `.documentation/plans/` are ele plans, worked one item, or one
group's batch, a session with `/ele:plan`; [Plans](docs/plans.md) describes
the format.

### Agent models

Each agent under `plugin/agents/` names its model in its front matter's
`model:`, unless a skill passes one on launch, as `/ele:review` does in its
reviewer table. Use `sonnet`, `opus` or `inherit`, never a full model ID:
`sonnet` and `opus` move to the newest model of their family with Claude Code
and resolve to what each provider offers, where a pinned ID ages and fails on
providers that name models differently.

That model is the default: a user's `model_<agent>` option, the agent's file
name with hyphens as underscores, replaces it on a launch naming no model,
through the PreToolUse hook `ele subagent-model`; for `review-reader`, on a
launch naming one, as `/ele:review`'s Conventions and Spec reviewers do. A
new agent joins with its option in `Options` in `internal/config`, varying by
profile, a choice of the model aliases, default empty, and with the option
named in the row of each skill that launches it under
[Models](docs/data-and-privacy.md#models); a test in `cmd/ele` fails an agent
file with no option and an option with no agent file.

Each agent also names its `effort:`, with no option: `high` where the session
acts on its output as a gate (the architect's design built, the plan
reviewer's plan approved, the checkpoint and session reviewers' change called
done); `medium` where the session reads the output in full and judges it
itself (an explorer's findings, a report reviewer's, a researcher's cited
sources, another author's change reviewed). Name it even at `medium`: as of
2026-12-08 a subagent on a model other than the session's does not take the
session's level, so such an agent with none runs at a level ele does not
choose. A test in `cmd/ele` holds each agent's level and fails a file that
names another or none. A `general-purpose` launch has no agent file, so where
ele's agents are not listed each skill passes on launch the effort of the
agent its stand-in replaces. The researcher has no stand-in: the general agent
has a shell and would read fetched text.

Changing a model or an effort is a change to cost and to what the agent
catches. Change the `model:` or `effort:` line or the skill's reviewer table,
every sentence in the specs and skills that names the agent with its model
(`grep -rn '<agent>' .documentation plugin docs`), for a model the option's
description, for an effort the level in that test or the `effort:` a skill
passes on launch, this section and the Agents bullet in
`.documentation/specs/design.md`, and the table under
[Models](docs/data-and-privacy.md#models), in one commit.

## Commits

Commit subjects are [Conventional Commits](https://www.conventionalcommits.org),
`<type>(<scope>): <subject>`, with types such as `feat`, `fix`, `docs`,
`build`, `ci`, `refactor` and `style`. release-please reads them for the next
version and the changelog: below 1.0, a `fix` bumps the patch, and a `feat` or
a breaking change the minor. A breaking change puts `!` after the type and
scope, right before the colon: `feat(config)!: …`.

## Releases

Every push to `main` runs the check, then release-please opens or updates a
release PR with the next version and its changelog. The check runs there first
because a release PR opened with `GITHUB_TOKEN` triggers no checks; the
repository must allow Actions to create pull requests.

Merging the release PR creates a draft release with its tag. When the
release's commit is the one the run checked, one job cross-compiles macOS and
Linux for amd64 and arm64 with `CGO_ENABLED=0`, uploads unversioned tarballs,
each holding `ele`, `LICENSE` and the `LICENSE-PSF` that `internal/ticket`'s
port of difflib carries, and a `checksums.txt`, and publishes the release as
latest, so `releases/latest/download/<name>` is a stable URL. A release of any
other commit stays a draft for a person. There is no GoReleaser and no Windows
build.

To publish such a draft, run Release by hand with its tag. The run checks the
tag's commit and refuses a release that is not a draft. It refuses a draft
that is not a pre-release when its tag sorts below the latest release, since
publishing it would move `install.sh` and brew users back, and publishing it
as not latest would list an outdated build beside the current one; and when
its tag has a pre-release suffix such as `-rc.1`, which `sort -V` places above
the bare version. Then it builds, uploads and publishes it as a push would. A
pre-release is still published, since the throwaway dispatch below is one, but
never marked latest and never reaches the Tap job. `gh workflow
run` runs the workflow as it is on `main` unless `--ref` names another branch.
To try it without cutting a version, tag `main` with a throwaway tag, make a
draft pre-release on it and run Release:

```sh
git fetch origin && git tag v0.0.0-dispatch origin/main && git push origin v0.0.0-dispatch
gh release create v0.0.0-dispatch --draft --prerelease --verify-tag --title v0.0.0-dispatch --notes "Throwaway"
gh workflow run release.yml -f tag=v0.0.0-dispatch
```

`gh workflow run` only queues the run. Once it finishes, check the release is
published as a pre-release, not latest, and that its tarballs match its sums:

```sh
gh release list --limit 3
dir=$(mktemp -d) && gh release download v0.0.0-dispatch --dir "$dir" && (cd "$dir" && shasum -a 256 -c checksums.txt)
```

Then delete both and check they are gone, the last two commands each expected
to find nothing:

```sh
gh release delete v0.0.0-dispatch --cleanup-tag --yes && git tag -d v0.0.0-dispatch
gh release view v0.0.0-dispatch
git ls-remote --tags origin v0.0.0-dispatch
```

Run this only once the refusing workflows are on `main`, or pass `--ref` with
a pushed branch that holds them: a Release without the check publishes
`v0.0.0-old` as the latest and taps it, and a Tap without it moves brew back
to an older release. To see the refusals, make the throwaway draft without
`--prerelease`, so the age check applies to it, its tag sorting below the
latest release, and run Release with it; then run Tap with a published release
that is not the latest:

```sh
git fetch origin && git tag v0.0.0-old origin/main && git push origin v0.0.0-old
gh release create v0.0.0-old --draft --verify-tag --title v0.0.0-old --notes "Throwaway"
gh workflow run release.yml -f tag=v0.0.0-old
gh workflow run tap.yml -f tag="$(gh release list --exclude-drafts --exclude-pre-releases --json tagName,isLatest --jq 'map(select(.isLatest | not))[0].tagName')"
```

Once both finish, Release's Build and publish job fails at Find the draft
with `v0.0.0-old sorts below the latest release`, the release still a draft,
and Tap's Update the formula job fails at Refuse all but the latest, before it
checks out the tap. Then delete the throwaway as above, with `v0.0.0-old`.
Should Release publish it instead, it is the latest and Tap pushes it to brew:
delete it at once, then run Tap with the release that is latest again.

The plugin has no version: the marketplace serves `plugin/` from `main`, so a
plugin change reaches users at their next marketplace update after the push,
and the binary it needs only at the next release.

### Install script

`install.sh` is POSIX `sh` needing `curl`, `tar` and `sha256sum` or `shasum`,
not `gh`. It downloads the latest release, or `ELE_VERSION`'s, its `v`
optional, over https only, checks it against `checksums.txt`, and installs into
`~/.local/bin` (`ELE_INSTALL_DIR` overrides), warning rather than failing when
that is not on `PATH`. The binary is renamed into place, so a kill mid-install
leaves the old one and at most a stray `.ele.new` beside it, and the download
is removed on an interrupt as on exit.

### Homebrew tap

The formula is a binary one: each release tarball with its sum from
`checksums.txt`, and a `test do` running `ele version`, so it needs no Go and
covers Linuxbrew. The Tap workflow, `tap.yml`, renders it and pushes it to
`nicolaspearson/homebrew-tap`, then installs the release through `install.sh`
on macOS and Linux and through `brew` on macOS, failing unless `ele version`
prints the tag. Release calls it after publishing. Run it by hand with the
latest release's tag to re-render the formula; it refuses any other tag, so a
pre-release, a draft or an older release never reaches brew users.

It pushes with the `HOMEBREW_TAP_TOKEN` secret, a fine-grained token with write
access to that repository's contents alone. It expires 2027-10-21; after that
the Tap job fails at the tap checkout, once the release is already published.
To renew it, create a token with the same scope and run:

```sh
gh secret set HOMEBREW_TAP_TOKEN
```

If a release's Tap job already failed, run Tap by hand with that release's tag,
while it is still the latest.

### Installing from clean

The [Tap job](#homebrew-tap) checks the tag `install.sh` installs on macOS and
Linux and `brew` on macOS. A person checks the rest: `brew` on Linux, the
plugin's hooks running in a fresh session against each install, and `ele
status` naming the platform's data directory. Run it where ele has never been
installed, never on the `PATH` your own hooks call: an install there replaces
the binary every open session runs. Use a second Mac with its own Homebrew (a
second account shares the first's prefix) and Docker for Linux. Each `version`
line expects the latest release's tag.

On the Mac, run the blocks below in one terminal, since each builds on the
`PATH` the last set. First check nothing is left from an earlier install:

```sh
which -a ele                  # nothing
test ! -e ~/Library/Application\ Support/claude-ephant && echo clean
```

Install both ways:

```sh
curl -fsSL https://raw.githubusercontent.com/nicolaspearson/claude-ephant/main/install.sh | sh
~/.local/bin/ele version
~/.local/bin/ele status       # ~/Library/Application Support/claude-ephant

eval "$(/opt/homebrew/bin/brew shellenv 2>/dev/null || /usr/local/bin/brew shellenv)"
brew install nicolaspearson/tap/ele
"$(brew --prefix)/bin/ele" version
"$(brew --prefix)/bin/ele" status
```

Then a session against each. The hooks run the first `ele` on the `PATH`
`claude` starts with, so each `export` puts the install under test first. The
start block reaches only the model, so nothing on screen shows the hooks ran:
in each session, ask Claude to quote ele's session-start context verbatim. In a
directory no owner covers, it holds the line saying so, which names
`/ele:setup`, after a line saying no sync is recorded yet in the first session on
a new data directory; after setup, a new session's holds the notes header. The
SessionStart and SessionEnd hooks each start a sync, so `ele status`'s `Last
sync` after the session is later than its start; only the quote shows
SessionStart ran:

```sh
export PATH="$HOME/.local/bin:$PATH"
command -v claude || curl -fsSL https://claude.ai/install.sh | bash
claude plugin marketplace add nicolaspearson/claude-ephant
claude plugin install ele@claude-ephant

which -a ele                  # ~/.local/bin/ele first
claude                        # /login, ask for ele's start context; exit
ele status                    # Last sync after the session started

export PATH="$(brew --prefix)/bin:$PATH"
which -a ele                  # brew's first
claude                        # ask for ele's start context; exit
ele status                    # Last sync after the session started
```

On Linux, in Docker; on Apple Silicon this is arm64, and
`--platform linux/amd64` runs the other. `install.sh`, then a session:

```sh
docker run --rm -it ubuntu:24.04 bash
apt-get update && apt-get install -y curl ca-certificates git
curl -fsSL https://raw.githubusercontent.com/nicolaspearson/claude-ephant/main/install.sh | sh
export PATH="$HOME/.local/bin:$PATH"
ele version
ele status                    # /root/.local/share/claude-ephant
curl -fsSL https://claude.ai/install.sh | bash
claude plugin marketplace add nicolaspearson/claude-ephant
claude plugin install ele@claude-ephant
claude                        # /login, ask for ele's start context; exit
ele status                    # Last sync after the session started
```

`brew`, then a session:

```sh
docker run --rm -it homebrew/brew:latest bash
brew install nicolaspearson/tap/ele
ele version
ele status                    # /home/linuxbrew/.local/share/claude-ephant
curl -fsSL https://claude.ai/install.sh | bash && export PATH="$HOME/.local/bin:$PATH"
claude plugin marketplace add nicolaspearson/claude-ephant
claude plugin install ele@claude-ephant
claude                        # /login, ask for ele's start context; exit
ele status                    # Last sync after the session started
```
