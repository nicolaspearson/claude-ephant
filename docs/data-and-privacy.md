# Data and privacy

## What leaves your machine

ele has no server, no account and no telemetry. Your archive, index, notes and
ele's own logs stay in one [data directory](#storage) on your machine, the
archive and index readable only by you, and ele uploads, syncs or sends none of
it to its maintainers or anyone else.

Four things do cross the network, each one you already use:

- **Your Claude Code session.** A skill runs inside the session you have open,
  so what it reads into that session, such as a recall result, a note, a diff
  for `/ele:checkpoint`'s reviewers or a digest for `/ele:mine`'s classifiers, goes to
  Anthropic on your account, as anything else in the session does
- **Your tracker, through `gh` or `glab`.** The binary's ticket commands only
  read tickets; the `/ele:review` skill sends the comments you pick as drafts
  only you see, once you approve, and you publish them on the forge
- **The web pages ele reads.** The `ele:researcher` agent searches and
  fetches through your session's web tools, and `/ele:write-report` downloads
  each page it cites with `curl`, so search terms and addresses reach the
  search provider and those sites. The researcher can also read your files,
  so a page written to steer it could have a file's contents sent out in an
  address or search; its rules treat every page as data, which nothing in ele
  enforces. The researcher runs when `/ele:research` launches it, or when you
  ask your session to
- **What you share yourself.** A report from
  [Improving ele](improving-ele.md) leaves your machine only if you attach it
  to an issue

## No background model

ele runs no model of its own. Archiving, indexing and search are plain code on
your machine, and the only network calls `ele` makes are the ticket commands'
reads through `gh` or `glab`. The only model calls come from skills you or
Claude invoke, such as `/ele:remember` wording a note or `/ele:checkpoint`'s
reviewers, and they run inside the session already open, on its account.

## Models

Skills that launch subagents run each on the model its job needs: reading and
rule-checking on Sonnet, a design or a plan's review on Opus, and the bugs
review on the model your session uses.

| Skill               | Subagent                                                 | Model          | Effort         | Option                      |
| ------------------- | -------------------------------------------------------- | -------------- | -------------- | --------------------------- |
| `/ele:checkpoint`   | Bugs reviewer, and the single reviewer in small mode     | your session's | High           | `model_session_reviewer`    |
| `/ele:checkpoint`   | Conventions and prose, spec, and the re-review           | Sonnet         | High           | `model_checkpoint_reviewer` |
| `/ele:dev`          | Architects, two per real design choice                   | Opus           | High           | `model_architect`           |
| `/ele:dev`          | Explorers                                                | Sonnet         | Medium         | `model_explorer`            |
| `/ele:mine`         | Classifiers                                              | your session's | your session's |                             |
| `/ele:plan`         | Architects                                               | Opus           | High           | `model_architect`           |
| `/ele:plan`         | The draft's reviewer                                     | Opus           | High           | `model_plan_reviewer`       |
| `/ele:plan`         | Explorers                                                | Sonnet         | Medium         | `model_explorer`            |
| `/ele:plan-audit`   | Explorers, one or more per method                        | Sonnet         | Medium         | `model_explorer`            |
| `/ele:pr`           | Report reviewer                                          | Sonnet         | Medium         | `model_report_reviewer`     |
| `/ele:research`     | Researcher                                               | Sonnet         | Medium         | `model_researcher`          |
| `/ele:review`       | Bugs reviewer                                            | your session's | Medium         |                             |
| `/ele:review`       | Conventions and spec reviewers                           | Sonnet         | Medium         | `model_review_reader`       |
| `/ele:ticket-audit` | Explorers, one or more per method                        | Sonnet         | Medium         | `model_explorer`            |
| `/ele:write-report` | Report reviewer                                          | Sonnet         | Medium         | `model_report_reviewer`     |

Effort is fixed in each agent's file, or, for the `general-purpose` stand-ins
a skill launches where ele's agents are not listed, passed on launch at the
level of the agent it stands in for: high where your session acts on the
subagent's output as a gate, the design it builds, the plan it approves or the
change it calls done; medium where your session reads the output in full and
judges it itself. An option changes a subagent's model, not its effort, and
`CLAUDE_CODE_EFFORT_LEVEL` overrides every level above. As of 2026-12-08, omp
19.4.9 ignores a Claude Code plugin's agent models and efforts, so ele's omp
extension sets each ele agent's model and effort as it spawns, from its option or its file; an agent whose file names `inherit` and
whose option is empty spawns on your session's model at its file's effort,
where omp tells ele that model, and otherwise on omp's own choice.

Every other skill runs in your session, on its model. Sonnet and Opus are
Claude Code's `sonnet` and `opus` aliases, so a Claude Code update that moves
an alias to a newer model moves ele with it. Off the Anthropic API, on Bedrock, Google
Cloud or Foundry, the aliases resolve to the models that provider offers,
which can be older ones.

To run them on other models without changing the plugin:

- `ele config set --profile <name> <option> <alias>` runs one subagent on
  `fable`, `haiku`, `opus` or `sonnet` in one Claude Code profile, or without
  `--profile` in every profile, through the PreToolUse hook `ele
  subagent-model`. A row with no option follows your session's model. See
  [Options](#options)
- `ANTHROPIC_DEFAULT_SONNET_MODEL` and `ANTHROPIC_DEFAULT_OPUS_MODEL` set the
  model each alias resolves to, for every agent that names it
- `CLAUDE_CODE_SUBAGENT_MODEL` with `CLAUDE_CODE_SUBAGENT_MODEL_FORCE=1` runs
  every subagent on one model, ignoring the model an agent names or a skill
  passes. Without `FORCE`, it reaches only the subagents that name none, the
  rows above whose Model is `your session's`, except `/ele:checkpoint`'s bugs
  and small-mode reviewers and `/ele:review`'s bugs reviewer, whose agents
  name `inherit`. With `FORCE` it overrides every option above too

Set these variables in your shell or in the `env` block of Claude Code's
`settings.json`. `CLAUDE_CODE_SUBAGENT_MODEL_FORCE` needs Claude Code 2.1.257
or later; see Claude Code's
[model configuration](https://code.claude.com/docs/en/model-config) and
[subagent](https://code.claude.com/docs/en/sub-agents) docs.

## Storage

Everything lives in one data directory: by default
`~/Library/Application Support/claude-ephant/` on macOS, and on Linux
`$XDG_DATA_HOME/claude-ephant/`, or `~/.local/share/claude-ephant/` when
`XDG_DATA_HOME` is unset. `ELE_HOME` moves it; `ele status` prints where it is.
`ELE_HOME` must be an absolute path or start with `~/`. ele refuses any other
relative value, and every command and hook fails with an error naming it until
you fix it, because hooks run in each project's directory and a relative value
would give each project its own store.

Earlier releases kept Linux data under the macOS path too. The first
`ele` command after upgrading moves that directory to the new one, once, when
the new one does not exist yet, and the next session start tells you. If the
move fails, for example because the two paths are on different filesystems,
ele keeps using the old path and says so at each session start until you move it
by hand or set `ELE_HOME` to it. To run an older `ele` after the move, set
`ELE_HOME` to the new path: an older binary looks only in the old one. Set
`XDG_DATA_HOME` the same way in your shell and in Claude Code, or leave it
unset in both: each looks only where its own value points. A command that
started just before the move can still write to the old path; ele does not
guard that moment, so anything that command wrote stays in the recreated old
directory, unused.

```text
claude-ephant/
  archive/         transcripts, copied verbatim and compressed
  checkpoint-state/ each session's checkpoint baseline, opt-outs and edited paths, swept after 7 days
  config.json      options
  config.json.lock held while ele config sets or unsets an option
  edit-check/      the PostToolBatch hook's state per session: findings hinted and checks stopped, removed after 7 days
  ele.db           the search index
  forgotten/       notes ele forget moved out
  forgotten.lock   held while ele moves a forgotten note or backs them up
  hook-versions/   the ele version each session's hooks ran, one file a session
  last-sync        when the last sync succeeded
  logs/            checkpoints.jsonl, edit-checks.jsonl, gate-cleared.jsonl and
                   ticket-audits.jsonl, with ticket-audits.jsonl.lock held
                   while ele records an audit
  mining/          mining judgments of checkpoint runs and review cycles
  move-notice      the data directory and log moves' outcomes, until a session shows them
  notes/           notes, one Markdown file each, by owner
  notes.lock       held while ele rewrites, moves or backs up a note
  owner-map.json   owners, path rules and project entries
  plans/           item names and programme of closed plans
  runs/            each run's ledger, events.jsonl, its lock files, tabs/<tab>.alive, touched when a tab's hook runs, and ended, left once the run has ended
  stop-check/      the Stop hook's state per session
  sync-skipped     files and profiles the last sync could not archive or index, until it skips none
  sync.log         output of background syncs; at 1 MiB it moves to sync.log.1, one kept
```

An `archive/claude-mem/` folder, left by earlier releases, is neither read nor
backed up, and you can delete it.

ele never writes its data into a repository. Plans are the exception by design:
they are files you keep in the repository they describe.

A run's ledger, `runs/<run id>/events.jsonl`, holds one line an event of the
run: the spec and checkout it was started from, its launcher command and
plugin directory, the session ids that coordinate it, each with the reason
its session ended once that is recorded, the text and sender of
each note filed with `ele run note`, the kind and text of each action added
with `ele run action add`, each held commit with its reason, each alignment
verdict, a tab's with its finding and the coordinator's ruling with its
reason, with the commit it answers for and the plan file's place and sha256,
and its end. For each tab it holds the plan, item, checkout, peer name and
session id, the hash and subject of each commit, each question the tab asked
with its options and its answer, the tab's report with its decisions and keep
lines, the tool call each permission dialog asked about, as its command,
path or other main input, or its whole input as JSON for a tool with none,
redacted and cut at 300 characters, or Claude Code's message where no call
was recorded, and the path of its transcript at each stop. It copies no line
from a transcript; what a session said reaches it only as the notes,
actions, hold reasons, verdicts, questions, answers, report and permission
calls above. The file is `0600` and its directories `0700`, and ele only
appends to it. Beside it are lock files, which hold nothing,
`tabs/<tab>.alive`, an empty file whose time is when a hook of the tab last
ran, and `ended`, an empty file `ele run abort` and `ele run done` leave so
that later sessions pass the run by without reading its ledger; a backup
copies it with the ledger. `runs/.lock` is held while `ele run start` opens a
run. `ele run wait` reads a stopped tab's transcript, in place, for the line
Claude Code writes when a stop's hooks end.

The checkpoint log and the ticket-audit ledger live in `logs/`. Releases before
1.0 kept them in `~/.claude/logs/`; the first `ele` command after upgrading
moves each one, once, when the new one does not exist yet, and the next session
start tells you. With `ELE_HOME` set, ele does not move them; each session
start names the old file until you move it to `logs/` yourself. When both the
old and the new file exist, ele merges neither: each session start names both
until you merge the old one into the new one and delete it. `CHECKPOINT_LOG`
skips the checkpoint log's move. A symlinked `logs/ticket-audits.jsonl` stays a
link, and its target gets each record.

The PostToolBatch hook, where an owner has `edit_checks` set, appends to
`logs/edit-checks.jsonl` a line per batch and repository, naming the session,
the repository's root, project, owner and profile, and the files the batch
edited, and a line per finding, file formatted, file left unformatted and check
not run to its end. A finding is logged by its check, its file and a
fingerprint, a hash of the check, its message and the text of the line it names,
so the log holds paths but no source text. What the hook hinted in a session is
kept in `edit-check/<session>.json`, removed after 7 days.

The Stop hook's checkpoint gate, where it weighs a reply and finds no done
claim in it, appends to `logs/gate-cleared.jsonl` a line for each reply line on
which a rule found every done phrase claimed nothing, such as "it isn't ready to
commit": the repository's root, the session, the time, the causes, and the reply
line itself, redacted and cut to 300 characters, so that a real claim the gate
let through can be found and judged later; `ele checkpoint cleared` lists it.

The Stop hook reads each session's transcript from where it last stopped, kept
in `stop-check/`. It stops reading after about 10 seconds a stop, a third of
the hook's 30-second timeout, so a long transcript it has no state for is read
over several stops. Until it catches up, it does not ask for notes and does not
read subagent transcripts, which it reads once it has caught up; the context
size hint still shows.

Outside the data directory, and outside `ele backup`: the hook log,
`~/.claude/logs/hooks-<month>.log`, shared with your own hooks, and the copies
of reviewed files in `~/.claude/cache/checkpoint-reviewed/`.

### The archive

Claude Code deletes old transcripts after its `cleanupPeriodDays` setting. ele
copies every profile's transcripts, under `~/.claude`, `~/.claude-*` and
`CLAUDE_CONFIG_DIR`, into `archive/` as they grow, so it keeps what Claude Code
deletes. It syncs in the background when a session starts, clears, compacts
and ends, and in the foreground before each recall.

omp sessions are archived the same way, each omp sessions folder a profile of
its own: `~/.omp/agent/sessions` as `omp`, a profile under `~/.omp/profiles/`
as `omp-<name>`, and omp's XDG data folder, when it has sessions, as `omp-xdg`.
ele follows omp's own variables: `PI_CONFIG_DIR` replaces `.omp` in those
paths, always under your home folder, since omp 19.4.9 joins it there even
when absolute as of 2026-12-08, and a `PI_CODING_AGENT_DIR` folder's
`sessions` is archived as `omp-<its folder name>`. ele reads omp's lines as it
reads Claude Code's, so recall, `ele show`, the stop hooks and the stats cover
both.

A profile elsewhere, such as a temporary `CLAUDE_CONFIG_DIR`, is archived by
the syncs that run under it: its own sessions' hooks, or a shell exporting the
variable. It is named after its folder, and `ele status` lists its plugin state
there too. A sync without the variable leaves what was archived in place. One
whose folder name another profile already has, such as `/elsewhere/.claude-work`
beside `~/.claude-work`, is skipped, and `ele status` lists it. A note written while
`CLAUDE_CONFIG_DIR` names a folder whose name another profile has, skipped or
not yet holding sessions, names its profile by the folder's full path, so it
never reads as the other profile's; one written through a symlink to a profile
names that profile.

A `~/.claude-*` that links to another profile, such as `~/.claude-work` linking
to `~/.claude`, is the same profile, archived once under the folder that is not
a link, or under `~/.claude` when it is one of them. Transcripts an earlier
release archived twice under the link's name stay. A folder whose name another
profile already has, `~/.claude-claude` or a bare `~/.claude-` beside
`~/.claude`, is skipped, and `ele status` lists it.

### The index

`ele.db` is disposable. `ele reindex` rebuilds it from `archive/`, `notes/` and
`owner-map.json`, and a new version of ele that indexes differently rebuilds it
at its first sync.

```sh
ele status    # is ele working here: last sync, owner, plugin enabled per profile
ele stats     # what ele holds: entries, notes, sessions, disk use
```

## Secrets

The archive is a verbatim copy, so it holds whatever the transcripts hold. Its
directory is readable only by you (`0700`, files `0600`). The index, `ele.db`
with its `-wal` and `-shm`, holds conversation text too and is `0600` whatever
the data directory's mode, an `ELE_HOME` you made `0755` included. A file ele
cannot change the mode of, such as one another user owns, is left as it is.

Text is redacted before it is indexed or printed, and that covers a session
title recall reads from its transcript, so neither recall nor the start block
shows a secret:

- Known token formats become `[redacted:<kind>]`: Anthropic and OpenAI keys,
  GitHub tokens, GitLab tokens (`glpat-`, `glrt-`, `gldt-`, `glptt-`,
  `glcbt-`, `glft-`, `gloas-`), AWS access key IDs, Slack tokens (`xoxb-` and
  the like), Stripe secret and restricted keys (`sk_` and `rk_`, live and
  test), Google API keys (`AIza…`), npm tokens (`npm_`), JWTs and PEM private
  keys, one cut off before its `END` line included
- A bearer token, `Bearer <token>`, becomes `Bearer [redacted:bearer]`, and a
  password in a URL, `scheme://user:pass@host`, becomes
  `scheme://user:[redacted:url]@host`
- The value of any `key=value` or `key: value` whose key looks secret becomes
  `[redacted:assignment]`: JSON keys, escaped JSON inside a quoted command
  (`\"password\":\"…\"`) and hyphenated header names such as `X-Api-Key`
  included. A key looks secret when it holds `secret`, `token`, `password`,
  `passwd`, `passphrase`, `credential`, `api_key`, `private_key` or
  `access_key`. A quoted value runs to its closing quote up to 4 KiB away,
  across lines; one never closed in that span is redacted to the end of its
  line
- The value after a command-line flag whose name looks secret, as in
  `--password hunter2`, becomes `[redacted:flag]`; a flag naming the secret
  or where it lives, such as `--secret-id` or `--password-file`, and a
  `--no-` flag keep what follows
- A count of tokens stays: a key ending in `tokens` with a number alone, such
  as `"max_tokens": 4096` or `--max-tokens 4096`, is not redacted

`ele mine --digests` writes each unit's digest, an excerpt of its transcript
redacted as above (prompts, earlier asks, subagent briefs, Bash commands, edited
paths), as a `.txt` file in the directory it is given. `/ele:mine` gives it
`<scratchpad>/mine/<analysis>` in the session scratchpad and hands the files to
its classifier subagents. It deletes only the previous run's
`<analysis>-*.out.jsonl` batch files, so the digests stay there, each rerun
overwriting them, until the scratchpad goes.

Redaction is pattern matching, so a secret in an unknown format gets through,
notes included. Keep secrets out of notes.

`/ele:write-report` writes its evidence into a new directory in the session
scratchpad: each commit a claim points to as `git show` prints it, the diff with
new files included, the text of each command output and note it rests on, and
the text of each web page it cites, with the core and the renders beside them.
It downloads those pages with `curl` from your machine, so an internal URL is
fetched with your network's access; a page it cannot download as text is saved
as the fetch tool's quotes instead, marked as a model's. It cuts a token, key or password before
saving, naming it only by its shape, but it does not run the redaction above,
so a secret in an unknown format can reach those files. They stay until the
scratchpad goes. A file report is written where you confirm, by default
`~/Downloads/<slug>-<date>.<ext>`, outside the data directory and outside
`ele backup`.

`/ele:pr` writes its evidence the same way, into a new directory in the session
scratchpad: the branch's diff and log, the working tree's diff, the plan diff,
each test and gate run, and the steps your CI config runs, with the body beside
them. It cuts a token, key or password before saving, as `/ele:write-report`
does, and fetches nothing. The files stay until the scratchpad goes.

## Backup

```sh
ele backup <dir>
```

Copies the archive, notes, forgotten notes, each session's hook versions, the
checkpoint log, edit-check log, gate's cleared-line log and ticket-audit ledger,
mining data, config, owner map, closed plans' item names, each run's ledger and
a consistent copy of the index into `<dir>`, which must be empty or not exist.
To read a backup, point `ELE_HOME` at it: `ele run status --run <id>` then
prints a run it carries. It refuses a directory inside the data directory or
inside a git checkout. The index copy is `0600`, as the index is. The hooks'
per-session state, in `checkpoint-state/`, `stop-check/` and `edit-check/`, is
not copied.

## Options

```sh
ele config list                       # each option, its value here and where it comes from
ele config set <key> <value>          # for every project and profile
ele config set --owner <name> <key> <value>
ele config set --profile <name> <key> <value>
ele config unset [--owner <name> | --profile <name>] <key>
```

`set` and `unset` refuse inside a Claude Code or omp session, `!` commands included, so
type them in a terminal. Open sessions read a change at their next hook. The
block a session starts with names any option set away from its default.

Each option varies by owner, set per owner with `--owner`, or by profile, set
per profile with `--profile`, for a choice tied to the account rather than the
work. `--profile` takes a name `ele status` lists, such as `claude` for
`~/.claude`, `hyve` for `~/.claude-hyve` or `omp` for omp's; a profile whose
name another holds cannot be set apart. A terminal, or a Claude Code session,
reads the profile from `CLAUDE_CONFIG_DIR`; an omp session, from
`PI_SESSION_FILE`, which omp sets in every shell it runs as of 2026-12-08,
omp 19.4.9. `ele config list` names the profile it reports on: pass
`--profile` to see another's values.

| Option             | Default | What it does                                                                                                                |
| ------------------ | ------- | --------------------------------------------------------------------------------------------------------------------------- |
| `auto_note_writes` | `false` | On, notes ele proposes are written without asking, each reported with its id; a plan candidate, a decision superseding one and `/ele:wrap`'s open questions are still asked |
| `checkpoint_gate`  | `true`  | Off, a turn that changed files and claims done is not held for `/ele:checkpoint`                                          |
| `colour`           | `true`  | Off, the messages ele shows you are plain text, for a client that does not render ANSI colour. `NO_COLOR` turns it off too |
| `compact_hint_at`  | `150000` | Context tokens from which the Stop hook suggests `/compact` or `/ele:wrap`, again every 100k past it, and a checkpoint's report proposes `/clear`; `0` turns both off |
| `edit_checks` | empty | Set per owner only, with `--owner`: any of `format`, `lint`, `ordering` and `wrap`, separated by commas. After each batch of edits in that owner's repositories, `format` runs the repository's formatter over the files the batch changed, keeping its result only where it touched the lines changed since `HEAD`, and `lint` runs its linters and tells the model the lines naming those files; `ordering`, ele's own, tells it of a Go file's top-level functions, a type's methods, a struct's fields or an interface's methods left out of the byte order they kept at `HEAD`; `wrap`, ele's own, tells it of a `.md` file's prose line changed since `HEAD` that runs past the file's width, or that leaves it or the line before it ragged, short of a next word that would fit. Runs only in a repository whose CI manifest `/ele:checkpoint` stored with the edit hook's forms, and never in a run tab. A global value is ignored, and `ele config list` names it |
| `lone_handoff_pending` | `false` | On, a lone handoff stays pending until you pick or drop it, as several do, instead of showing once |
| `model_architect` | empty | The model `ele:architect` runs on, set per profile with `--profile`: `fable`, `haiku`, `opus` or `sonnet`; empty for its agent file's, `opus` |
| `model_checkpoint_reviewer` | empty | The model `ele:checkpoint-reviewer` runs on, set per profile; empty for its agent file's, `sonnet` |
| `model_explorer` | empty | The model `ele:explorer` runs on, set per profile; empty for its agent file's, `sonnet` |
| `model_plan_reviewer` | empty | The model `ele:plan-reviewer` runs on, set per profile; empty for its agent file's, `opus` |
| `model_report_reviewer` | empty | The model `ele:report-reviewer` runs on, set per profile; empty for its agent file's, `sonnet` |
| `model_researcher` | empty | The model `ele:researcher` runs on, set per profile; empty for its agent file's, `sonnet` |
| `model_review_reader` | empty | The model `/ele:review`'s Conventions and Spec reviewers run on, set per profile; empty for `sonnet`. Its Bugs reviewer follows your session's model |
| `model_session_reviewer` | empty | The model `ele:session-reviewer`, `/ele:checkpoint`'s Bugs and small-mode reviewer, runs on, set per profile; empty for your session's |
| `notes_ask`        | `true`  | Off, the Stop hook never asks for notes; `/ele:remember` and `/ele:wrap` still propose them |
| `recipe_dir`       | empty   | An absolute or `~/` path to a folder an approved recipe is written to once, each profile's `skills/<name>` linked to it; empty writes a copy into each profile. `set` refuses a path that is not a folder |
| `recipes`          | `true`  | Off, `/ele:wrap` offers no recipe; a typed `/ele:recipe` still proposes one |
| `reminders`        | `true`  | Off, no reminder shows at session start except the candidate review nudge; due plan candidates still do                        |
| `report_voice` | empty | An absolute or `~/` path to your own voice file, which `/ele:write-report` and `/ele:pr` draft from in place of the shipped one; set per owner with `--owner`. `set` refuses a path naming no readable file, and `unset` returns to the shipped one |
| `review_voice`     | empty   | An absolute or `~/` path to your own voice file, which `/ele:review` drafts comments from in place of the shipped one; set per owner with `--owner`. `set` refuses a path naming no readable file, and `unset` returns to the shipped one |
| `run_commits`      | `false` | On, a [run](commands.md#specs-and-runs) tab may commit its item with `ele run commit`, after its checkpoint and on your yes in the coordinator or under auto-pilot; off, it refuses. It is your setting, not a security boundary: `set` refuses only where `CLAUDECODE` is set, and a session that drives Rex can run it in a shell tab. [Super-agent](super-agent.md#letting-tabs-commit) has the exception to add to your own Git rule |
| `run_tab_model` | empty | The model a [run](commands.md#specs-and-runs)'s tabs start on, passed as `--model` to each tab's launcher, read in the coordinator's profile when the tab opens; empty, or a launcher that carries its own `--model`, leaves the launcher's |

A `config.json` that does not parse reads as all defaults, so the checkpoint gate
stays on; `ele status` says so.

A list option, `edit_checks`, is stored as its members in the option's own
order, `set` refusing one it does not take; a stored member it no longer takes
is dropped on reading, the rest kept, and `ele config list` names it.

The `model_` options and `run_tab_model` take Claude Code's aliases only, never
a full model ID, and `set` refuses anything else; a full ID written into
`config.json` by hand reads as a broken file. An alias your account cannot use
fails a `model_` option's agent launches until
`ele config unset --profile <name> <key>` reverts it.
`CLAUDE_CODE_SUBAGENT_MODEL` with `CLAUDE_CODE_SUBAGENT_MODEL_FORCE=1` overrides
every `model_` option.
