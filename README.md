# claude-ephant

Memory and a review workflow for Claude Code and omp, kept on your own machine.

Every Claude Code session starts from nothing, and Claude Code deletes old
transcripts. `ele` archives them, indexes them for search, and opens each
session with the decisions, open questions and handoffs of its project. The
`ele` plugin adds the skills that plan work across sessions and review it
before it is called done.

## Why ele

### It remembers, so you never re-explain

- **Every session starts briefed.** Each one opens with its project's due
  reminders, open questions and newest decisions, so Claude knows what was
  settled before you type a word
- **Everything you discuss, searchable.** Ask "did we already decide how
  retries work?" and `/ele:recall` searches every session of the work: what
  you typed, Claude's replies and the commands it ran. Then it opens the
  discussion that settled it, even months after Claude Code's
  `cleanupPeriodDays` deleted the transcript, since ele copies each one as it
  grows
- **Every account, one memory.** Run Claude Code under several accounts or
  profiles (`~/.claude`, `~/.claude-work`, `CLAUDE_CONFIG_DIR`), or omp under
  its own (`~/.omp`, its profiles, `PI_CONFIG_DIR`), and ele archives them all
  into one store. A note, handoff or plan made under one is there when you
  open the same project under another, and recall searches them together
- **`/clear` without losing your place.** A handoff carries where the work
  stands into the next session: type `continue` and it picks up. With several
  streams of work, none is dropped
- **Reminders that find you.** "Remind me on Friday" shows at every session
  start from Friday until you close it; a nudge comes back on its interval
- **It watches your context.** By default, past 150k tokens it suggests
  `/compact` or `/ele:wrap`, before a long context costs you on every turn
- **Clients and your own work kept apart.** A client's sessions never surface in
  your personal recall, and their notes never reach your sessions
- **Procedures become skills.** `/ele:recipe` keeps a procedure a session
  worked out as a skill of your own, and audits your skills for commands that
  no longer exist

### It plans and reviews, so done means done

- **A fresh-eyes review before work is called done.** `/ele:checkpoint` hands
  the change to subagents that never saw it written, for bugs, conventions and
  prose, and the spec when there is a ticket or plan item. It works out what
  your CI runs and runs it, makes every new test fail once to prove it can,
  and re-reviews its own fixes. A Stop hook holds a "done" claimed over
  changed files without one
- **Plans that survive `/clear`.** `/ele:plan` works a plan one item, or one
  group's batch, a session, ele keeping your place, and `/ele:plan-audit` finds
  the premises the code has since moved past
- **Small tasks, agreed and checked.** `/ele:dev` agrees what done looks like,
  explores the code in subagents before asking you anything, weighs designs
  from separate architects where there is a real choice, and ends in a
  checkpoint
- **Merge requests reviewed in your voice.** `/ele:review`, experimental, runs
  the same reviewers over someone else's MR or PR, major findings first, and
  posts only what you pick
- **Reports shaped to where they go.** `/ele:write-report` drafts one report of
  a session's work for one reader, in your voice, for Slack, WhatsApp or a
  Markdown, HTML or PDF file, every claim checked against the session's
  evidence first; it never sends. Asked for a PR or MR body, it drafts one the
  same way, from the branch's diff and the session's test and gate runs
- **Tickets checked against the code.** `/ele:ticket-audit` finds the tickets
  whose premises the code no longer holds, before you pick one up

### It is yours

- **Your data stays yours.** The archive, index and notes live in one
  directory on your machine, the archive and index readable only by you. ele
  has no server, no account and no telemetry, and sends nothing to its
  maintainers. What a skill reads into your session reaches Anthropic, as
  anything in a Claude Code session does; see
  [What leaves your machine](docs/data-and-privacy.md#what-leaves-your-machine)
- **No background model.** Archiving, indexing and search are plain code. A
  model runs only when a skill does, inside the session you already have open
- **Secrets redacted.** Known token formats, bearer tokens, passwords in URLs
  and secret-looking values are redacted before anything is indexed or shown;
  see [Secrets](docs/data-and-privacy.md#secrets)
- **You can help improve it, if you choose.** `/ele:mine` and
  `/ele:checkpoint-stats` measure, on your machine, how well the reviewers do.
  The reports are mostly counts; you read one, cut what you would rather keep,
  and decide whether to share it; see [Improving ele](docs/improving-ele.md)

### In the author's own use

As of 2026-12-16, on the author's own work across two Claude Code accounts and
omp:

- 1,678 sessions and 4,617 notes since 2026-09-09, kept apart under four owners
- 2,818 checkpoints in the two months since the checkpoint log began on
  2026-10-15, fixing 19,066 findings before the work was called done, with
  1,317 more checked and refuted
- Re-reviews of those fixes caught 3,893 problems a fix had introduced, and 595
  the first review missed
- 14,107 mutations of code under new tests, 13,437 of which made the test fail
  as it should

## Skills at a glance

### Memory

| Skill           | What it does                                                                         | Guide                                                     |
| --------------- | ------------------------------------------------------------------------------------ | --------------------------------------------------------- |
| `/ele:flag`     | Mark a moment as good or bad, with why, for later study                              | [Flags](docs/notes-and-recall.md#flags)                   |
| `/ele:handoff`  | Write the note the session after `/clear` opens with                                 | [Handoffs](docs/handoffs-and-reminders.md#handoffs)       |
| `/ele:recall`   | Search what earlier sessions discussed                                               | [Recall](docs/notes-and-recall.md#recall)                 |
| `/ele:remember` | Save a decision, open question, dated fact or reminder                               | [Notes](docs/notes-and-recall.md#saving-one)              |
| `/ele:setup`    | Map a directory to an owner, after installing or in a new repository                 | [Owners](docs/owners.md#setting-up)                       |
| `/ele:wrap`     | At a session's end, ask what to keep, which reminders to close, whether to hand off  | [Wrapping up](docs/handoffs-and-reminders.md#wrapping-up) |

### Planning and building

| Skill              | What it does                                                                     | Guide                                          |
| ------------------ | -------------------------------------------------------------------------------- | ---------------------------------------------- |
| `/ele:dev`         | Take a task too small for a plan from an agreed done-when to a checkpoint        | [Dev](docs/dev.md)                             |
| `/ele:diagnose`    | Find a bug's cause from a loop that goes red on it, pinned by a failing regression test | [Diagnose](docs/diagnose.md)               |
| `/ele:grill`       | Settle a plan or design in rounds of questions, each outcome kept as a note, with ADR and glossary drafts where kept | [Grill](docs/grill.md)                         |
| `/ele:plan`        | Work a plan one item, or one group's batch, a session, or write a new one        | [Plans](docs/plans.md)                         |
| `/ele:plan-audit`  | Find stale premises, contradictions and stuck waits; review due candidates       | [Auditing plans](docs/plans.md#auditing-plans) |
| `/ele:recipe`      | Keep a procedure you will run again as a skill of your own, or audit your skills | [Recipes](docs/recipes.md)                     |
| `/ele:research`    | Answer a question from primary sources in the background, kept as one cited file | [Research](docs/research.md)                   |
| `/ele:spec`        | Write a cross-repository spec, gate it ready, and plan each repository from it   | [Specs](docs/specs.md)                         |
| `/ele:super-agent` | Run a ready spec's plans in Rex tabs, each question and commit brought to you    | [Super-agent](docs/super-agent.md)             |

### Review

| Skill                | What it does                                                                       | Guide                                                              |
| -------------------- | ---------------------------------------------------------------------------------- | ------------------------------------------------------------------ |
| `/ele:checkpoint`    | Review a change in subagents before it is reported done                            | [Checkpoint](docs/checkpoint-and-ticket-audit.md#checkpoint)       |
| `/ele:review`        | Review an MR, PR, branch or commit and leave the findings you pick as drafts; experimental | [Review](docs/review.md)                                           |
| `/ele:ticket-audit`  | Check a tracker's tickets against the code                                         | [Ticket-audit](docs/checkpoint-and-ticket-audit.md#ticket-audit)   |
| `/ele:ticket-claims` | Find open GitHub tickets mistyped as a task                                        | [Ticket claims](docs/checkpoint-and-ticket-audit.md#ticket-claims) |

### Reporting

| Skill               | What it does                                                                    | Guide                      |
| ------------------- | ------------------------------------------------------------------------------- | -------------------------- |
| `/ele:write-report` | Draft one report of a session's work for one reader, shaped to where it is sent, or a PR or MR body from the branch's diff | [Reports](docs/reports.md) |

### Improving ele

| Skill                   | What it does                                                           | Guide                                                                                |
| ----------------------- | ---------------------------------------------------------------------- | ------------------------------------------------------------------------------------ |
| `/ele:checkpoint-stats` | Report what checkpoints found, which stage found it and what each cost | [What checkpoints found](docs/checkpoint-and-ticket-audit.md#what-checkpoints-found) |
| `/ele:mine`             | Judge past checkpoint runs and review cycles                           | [Mining](docs/improving-ele.md#mining)                                               |

Claude starts most of these when what you say calls for one. `/ele:plan`,
`/ele:spec`, `/ele:super-agent`, `/ele:dev`, `/ele:review`,
`/ele:ticket-claims`, `/ele:write-report`, `/ele:checkpoint-stats` and
`/ele:mine` run only when you type them; Claude starts `/ele:write-report`
itself only when you ask for a PR or MR body.

## Prerequisites

- Claude Code 2.1.295 or later, the release that added a hook's
  `"onFailure": "block"`, which keeps a run tab's guards and question hook
  blocking when they time out. The edit checks, turned on by `edit_checks`,
  run from the `PostToolBatch` hook: seen running on 2.1.345, and present in
  2.1.295's code
- Or omp (oh-my-pi) 19.4.9 or later, the release tested as of 2026-12-08
- `gh` or `glab`, for `/ele:ticket-audit` and `/ele:review`;
  `/ele:ticket-claims` needs `gh`.
  Log in with `gh auth login` or `glab auth login` first
- `git`
- Go, at the version in `go.mod`, only to install with `go install`
- `jq`, for `/ele:ticket-audit` against GitLab
- `pandoc`, and Chrome or `weasyprint`, for `/ele:write-report`'s HTML and PDF
  files and the text of the web pages it cites. Without pandoc it writes the
  HTML by hand and keeps a page's HTML as downloaded; without either printer it
  delivers the HTML in place of a PDF
- `curl`, `tar` and `sha256sum` or `shasum`, for the install script; `curl`
  also for the web pages `/ele:write-report` cites

## Install

1. Install the binary. The plugin's hooks call `ele` from `PATH`, so it must be
   on `PATH` before the plugin is enabled. Releases carry binaries for the
   platforms under [Compatibility](#compatibility). With Homebrew, on macOS or
   Linux:

   ```sh
   brew install nicolaspearson/tap/ele
   ```

   Or with the install script, which checks the download against the release's
   `checksums.txt` and puts `ele` in `~/.local/bin`, saying so if that is not
   on `PATH`. `ELE_INSTALL_DIR` picks another directory, `ELE_VERSION` a
   release tag, its `v` optional:

   ```sh
   curl -fsSL https://raw.githubusercontent.com/nicolaspearson/claude-ephant/main/install.sh | sh
   ```

   Or with Go, whose bin directory (`go env GOBIN`, else `bin` under the first
   entry of `go env GOPATH`) must be on `PATH`, `<tag>` being the tag of the
   release marked Latest on the
   [Releases page](https://github.com/nicolaspearson/claude-ephant/releases):

   ```sh
   go install github.com/nicolaspearson/claude-ephant/cmd/ele@<tag>
   ```

   Not `@latest`: a release's tag is pushed while it is still a draft, so
   `@latest` can install a draft.

2. In Claude Code, add the marketplace and install the plugin:

   ```text
   /plugin marketplace add nicolaspearson/claude-ephant
   /plugin install ele@claude-ephant
   ```

   In omp, from a shell, then restart omp, which as of 2026-12-08 (omp 19.4.9)
   loads the plugin's hooks only at start:

   ```sh
   omp plugin marketplace add nicolaspearson/claude-ephant
   omp plugin install ele@claude-ephant
   ```

## Quick start

1. Name an owner and the directories whose sessions are theirs. A session in no
   owner's directory starts with a line saying so, and only the notes made
   with `--everywhere`; run `/ele:setup` there, which proposes the `ele owner`
   commands that map it and runs them once you approve. See
   [Owners](docs/owners.md)
2. Work in a session under that directory. When a decision is made, say
   "remember that…", or approve a note ele proposes after a stretch of work; see
   [Notes](docs/notes-and-recall.md#notes)
3. A later session in that project starts with the note. To find something no
   note kept, ask "did we already…" or run `/ele:recall <words>`; see
   [Recall](docs/notes-and-recall.md#recall)
4. Before `/clear`, run `/ele:handoff`; after it, type `continue` and the new
   session picks up where the last stopped; see
   [Handoffs](docs/handoffs-and-reminders.md#handoffs)

## Guides

- [Owners](docs/owners.md): which sessions and notes belong to which project
- [Notes and recall](docs/notes-and-recall.md): saving, changing and finding
  what was decided
- [Handoffs and reminders](docs/handoffs-and-reminders.md): carrying work
  across `/clear`, and dated reminders
- [Plans](docs/plans.md): work that spans sessions
- [Specs](docs/specs.md): what a programme across repositories must deliver,
  checked ready before its plans are written and before they run
- [Super-agent](docs/super-agent.md): a spec's plans run in Rex tabs, one an
  item, with every question, commit and push decision in one session
- [Dev](docs/dev.md): one task from done-when to checkpoint
- [Diagnose](docs/diagnose.md): a bug's cause found from a loop that goes red
  on it
- [Grill](docs/grill.md): a plan or design settled in rounds of questions
  before it is built
- [Research](docs/research.md): a question answered from primary sources and
  kept as one cited file
- [Recipes](docs/recipes.md): procedures kept as your own skills
- [Checkpoint and ticket-audit](docs/checkpoint-and-ticket-audit.md): review
  before done, and tickets checked against the code
- [Review](docs/review.md): merge requests and pull requests, experimental
- [Reports](docs/reports.md): one report of a session's work for one reader,
  shaped to where it is sent, and
  [pull request bodies](docs/reports.md#pull-request-bodies) drafted from the
  branch and the session's evidence
- [Data and privacy](docs/data-and-privacy.md): what is stored, where, what is
  redacted, what leaves your machine, and which models the subagents run on
- [Improving ele](docs/improving-ele.md): measuring the skills on your own data,
  and sharing it if you choose
- [Command reference](docs/commands.md): every command and flag

## Options

`ele config list` shows each option, its value here and where that value comes
from; `ele config set <key> <value>` sets one, typed in a terminal. See
[Options](docs/data-and-privacy.md#options) for `--owner` and `--profile`
overrides and what each does.

- **`auto_note_writes`**, off: writes the notes ele proposes without asking,
  except a plan candidate, a decision superseding one and `/ele:wrap`'s open
  questions
- **`checkpoint_gate`**, on: stops a turn that changed files and claims done
  without a checkpoint, once per turn, to ask for `/ele:checkpoint`
- **`colour`**, on: highlights the messages ele shows you; `NO_COLOR` turns it
  off
- **`compact_hint_at`**, 150000: context tokens from which ele suggests
  `/compact` or `/ele:wrap`, and a checkpoint proposes `/clear`; 0 turns both
  off
- **`edit_checks`**, empty: per owner only, set with `--owner`, a list of
  `format`, `lint`, `ordering` and `wrap` separated by commas. After each
  batch of edits, `format` runs the repository's formatter over the files it
  changed and `lint` its linters, and the model is told what they found;
  `ordering` tells it of Go functions, methods or fields left out of the byte
  order they kept at `HEAD`, and `wrap` of prose lines in `.md` files changed
  since `HEAD` that run past the file's width or leave a line ragged. Needs a
  CI manifest stored by `/ele:checkpoint` with the edit hook's forms
- **`lone_handoff_pending`**, off: keeps a lone handoff pending until you pick
  or drop it, instead of showing it once
- **`model_architect`**, **`model_checkpoint_reviewer`**,
  **`model_explorer`**, **`model_plan_reviewer`**, **`model_report_reviewer`**,
  **`model_researcher`**, **`model_review_reader`**,
  **`model_session_reviewer`**, empty: the model each ele subagent runs on,
  per profile with `--profile`: `fable`, `haiku`, `opus` or `sonnet`. An alias
  your account cannot use fails that agent's launches until `ele config unset`
  reverts it; `CLAUDE_CODE_SUBAGENT_MODEL` with
  `CLAUDE_CODE_SUBAGENT_MODEL_FORCE=1` overrides them
- **`notes_ask`**, on: asks for notes once per stretch of work, and again an
  hour after asking if work has happened since
- **`recipe_dir`**, empty: a folder an approved recipe is written to once,
  linked from each profile
- **`recipes`**, on: `/ele:wrap` offers a procedure the session ran as a skill
- **`reminders`**, on: shows due reminders at session start
- **`report_voice`**, empty: your own voice file for `/ele:write-report`'s
  reports and PR bodies
- **`review_voice`**, empty: your own voice file for `/ele:review`'s comments
- **`run_commits`**, off: lets a run's tab commit its item with
  `ele run commit`, after its checkpoint and on your yes or under auto-pilot
- **`run_tab_model`**, empty: the model a run's tabs start on, read in the
  coordinator's profile; empty, or a launcher with its own `--model`, keeps
  the launcher's

## Update

An `ele` older than the plugin answers the subcommands it lacks with its usage
text, so update the binary first, the way it was installed:
`brew upgrade nicolaspearson/tap/ele`, the install script again, or
`go install …/cmd/ele@<tag>` with the latest release's tag. Then:

```text
/plugin marketplace update claude-ephant
/reload-plugins
```

In omp, then restart omp:

```sh
omp plugin marketplace update claude-ephant
omp plugin upgrade ele@claude-ephant
```

`ele version` prints a released binary's tag, to check against the
latest release.

## Compatibility

`ele` runs on macOS and Linux, on amd64 and arm64. There is no Windows build.

From 1.0.0, `ele` follows semantic versioning. Within a major version, a
release does not break:

- its commands and flags
- the data directory and the note format; a later version migrates them
  forward itself
- the behaviour of the `ele` commands the plugin's hooks call

The hook log under `~/.claude/logs`, shared with your own hooks, and
`/ele:checkpoint`'s review state, a cache, live outside the data directory and
outside this promise.

The plugin is not covered: it installs from `main`, so `hooks.json` and the
skills' wording change with any commit. Keep `ele` at least as new as the
plugin; see [Update](#update).

## Contributing

Code: see [CONTRIBUTING.md](CONTRIBUTING.md). Without writing any, a report of
how the checkpoint reviewers did on your own work helps tune them for
everyone; [Improving ele](docs/improving-ele.md) says how to make one, what it
holds, and how to share it.

## Licence

GPL-3.0-or-later: see [LICENSE](LICENSE). The text of `/ele:write-report`'s
pull request format is adapted from Matt Pocock's MIT-licensed
mattpocock-skills; its notice is in
[plugin/skills/write-report/references/CREDITS.md](plugin/skills/write-report/references/CREDITS.md).
Parts of three of the checkpoint bugs reviewer's test hunts, nine of the
conventions reviewer's Shape smells and `/ele:dev`'s test seams and slices are
adapted from the same source; their notice is in
[plugin/skills/checkpoint/references/CREDITS.md](plugin/skills/checkpoint/references/CREDITS.md).
The architect's three tests of a design's shape are adapted from the same
source; their notice is in the last section of
[plugin/reference/architect.md](plugin/reference/architect.md). The guide
to writing for agents is adapted from the same source; its notice is in the
last section of
[plugin/reference/writing-for-agents.md](plugin/reference/writing-for-agents.md).
The `/ele:grill` skill is adapted from the same source; its notice is in
[plugin/skills/grill/references/CREDITS.md](plugin/skills/grill/references/CREDITS.md).
The `/ele:diagnose` skill is adapted from the same source; its notice is in
[plugin/skills/diagnose/references/CREDITS.md](plugin/skills/diagnose/references/CREDITS.md).
The `/ele:research` skill is adapted from the same source; its notice is in
[plugin/skills/research/references/CREDITS.md](plugin/skills/research/references/CREDITS.md).
