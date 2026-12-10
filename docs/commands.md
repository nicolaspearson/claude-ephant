# Command reference

`ele --help` lists every command with its flags; `ele <command> --help`, or
`ele help <command>`, says what each flag does, though not always its default.
`ele --version` and `ele -v` are `ele version`. A misused command prints
its own help and exits 2.

Where a command resolves an owner or project, it takes them from the working
directory. `--owner <name>` and `--project <name>` name others, so the command
works from any directory; see [Owners](owners.md). A `--project` with sessions
or notes under several owners takes the working directory's owner where it is
one of them, and otherwise needs `--owner`.

A `YYYY-MM-DD` you type to `--since`, `--until` or `--due`, or write in a
plan's `after:`, is a day on your clock, from its local midnight, as is a
number of days back such as `7d`, which the `--since` of `recall`, `events`,
`usage` and `checkpoint stats` takes; ele stores times in UTC and turns the day
into UTC before comparing. `--due`'s time is local too; an RFC 3339 time, which
`stop-check --replay`'s `--since` and `--until` take, and `after:`'s `HH:MMZ`
carry their offset.
`ele show --at` takes an RFC 3339 time in any offset, or a prefix of a stored
stamp, such as `2026-10-15T10:00`, read as UTC. A note keeps both: its
`date` is the local day it was written, its `time` the UTC moment, and
handoffs, flags and plans listed newest first are ordered by `time`.

## Skills and slash commands

| Command                 | What it does                                                                                     |
| ----------------------- | ------------------------------------------------------------------------------------------------ |
| `/ele:checkpoint`       | Review a change in subagents before it is reported done; see [Checkpoint](checkpoint-and-ticket-audit.md#checkpoint) |
| `/ele:checkpoint-stats` | What checkpoints found and which stage found it, then reviews apart, over the last 30 days or since the date or `Nd` given; see [What checkpoints found](checkpoint-and-ticket-audit.md#what-checkpoints-found) |
| `/ele:dev`              | Take a task too small for a plan from an agreed done-when to a checkpoint; see [Dev](dev.md) |
| `/ele:flag`             | Flag a moment of the session as good or bad with why, or `list` the project's flags; see [Flags](notes-and-recall.md#flags) |
| `/ele:handoff`          | Write the handoff the next session opens with, or `list` pending and closed ones; see [Handoffs](handoffs-and-reminders.md#handoffs) |
| `/ele:mine`             | Judge past checkpoint runs and review cycles, for tuning the checkpoint skill; see [Mining](improving-ele.md#mining) |
| `/ele:plan`             | Pick up the active plan, or `new <name>` or `convert <spec>`; see [Plans](plans.md)              |
| `/ele:plan-audit`       | Audit active plans against the code and each other, `drafts` before a start, `close` a plan's Decisions, or promote, snooze or drop due plan `candidates`; see [Auditing plans](plans.md#auditing-plans) |
| `/ele:pr`               | Draft a PR or MR body for the branch from its diff, plan ticks and the session's test and gate runs, and print the create command, never run; see [Pull request bodies](pr.md) |
| `/ele:recall`           | Search earlier sessions; see [Recall](notes-and-recall.md#recall)                                 |
| `/ele:recipe`           | Keep a procedure the session ran as a skill of your own, or `audit` your skills for stale commands; see [Recipes](recipes.md) |
| `/ele:remember`         | Save a decision, question, fact or reminder; see [Saving one](notes-and-recall.md#saving-one)     |
| `/ele:review`           | Review an MR, PR, branch or commit and publish the findings you pick, major ones first; see [Review](review.md) |
| `/ele:setup`            | Map a directory no owner covers to an owner, proposing the `ele owner` commands and running them once approved; see [Owners](owners.md#setting-up) |
| `/ele:ticket-audit`     | Audit a tracker's ticket map against the code; see [Ticket-audit](checkpoint-and-ticket-audit.md#ticket-audit) |
| `/ele:ticket-claims`    | Flag open GitHub tickets mistyped as a task or granting themselves execution; see [Ticket claims](checkpoint-and-ticket-audit.md#ticket-claims) |
| `/ele:wrap`             | At a session's end, ask what to keep, a recipe included, what to do with each open question, which reminders to close and whether to hand off; see [Wrapping up](handoffs-and-reminders.md#wrapping-up) |
| `/ele:write-report`     | Draft one report of a session's work for one reader, shaped to Slack, WhatsApp or a Markdown, HTML or PDF file, each claim checked against the evidence; see [Reports](reports.md) |

## Notes

```text
ele remember --kind decision|fact|handoff|question|reminder [--done-file <path>] [--due <YYYY-MM-DD[THH:MM]>] [--every <interval>] [--everywhere | --global] [--owner <name>] [--project <name>] [--session <id>] [--supersedes <id>...] <words>
```

Save a note of the `--kind` given. `--global` applies it to every project of
the owner; `--everywhere` to every session, whatever its owner, owners added
later included. `--supersedes` replaces an earlier note; repeat it for several.
`--session` records the session the note came from, by default the running one.
For a reminder, `--due` is the local date, or date and time, it first shows
from, today by default with `--every`; `--every <interval>` makes it a nudge,
hidden that long after each close: `5m`, `2h`, `7d`, or a bare number of days.
`--done-file`, which needs `--every`, ties the nudge to a file's last change. A
plan candidate, a note starting `Plan candidate` in any case, then `:`, `(` or
`,`, is saved only as a reminder with `--due` and no `--every`; any other form
is refused, naming the date 14 days from today.

```text
ele context [--owner <name>] [--project <name>]
ele context --size
```

Every live note and pending handoff for the project, with no budget, plan
candidates listed apart with their due dates and snooze counts. `--size`
prints the running session's context in tokens instead, read from the
transcript `PI_SESSION_FILE` names under omp.

```text
ele flag bad [--owner <name>] [--project <name>] [--session <id> [--at <time>]] <why>
ele flag good [--owner <name>] [--project <name>] [--session <id> [--at <time>]] <why>
ele flag list [--owner <name>] [--project <name>]
```

Flag the running session at this moment as good or bad, with why. `--session`
flags an earlier one by id, or by a prefix only one indexed session has, at its
last entry, or at `--at <time>`: an RFC 3339 time inside the session, such as
an entry's timestamp from `ele show`. `list` shows the project's flags, newest
first, each with the time `ele show <session> --at <time>` opens it at. The
start block never shows a flag.

```text
ele forget [--owner <name>] [--restore] <id>...
```

Move mistaken notes out of the index; `--restore` brings them back.

```text
ele handoff list [--all] [--owner <name>] [--project <name>]
ele handoff close [--owner <name>] [--project <name>] <id>...
ele handoff reopen [--owner <name>] [--project <name>] <id>...
```

Pending handoffs, newest first; `--all` adds closed and superseded ones. `close`
marks handoffs picked up or dropped; `reopen` makes them pending, so the next
startup or `/clear` shows them.

```text
ele reminder list [--all] [--colour] [--owner <name>] [--project <name>]
ele reminder close [--owner <name>] [--project <name>] <id>...
ele reminder reopen [--owner <name>] [--project <name>] <id>...
ele reminder snooze [--owner <name>] [--project <name>] <id> <date>
ele reminder convert-candidates [--all | --owner <name>] [--apply]
```

Open reminders for the project, the owner's global ones and the everywhere ones,
soonest due first; `--all` adds closed and superseded ones, and `--colour`
highlights the list, for `! ele reminder list --colour`, unless the colour
option is off or `NO_COLOR` is set. `close` marks reminders done, or re-arms a
nudge; it refuses a plan candidate, which is promoted, snoozed or dropped
instead, so it never goes without a reason. `reopen` opens them again, so the
start block shows them from their due date. `snooze` writes a reminder that
supersedes a live plan candidate, a question one included, due on `<date>`,
`YYYY-MM-DD` or `YYYY-MM-DDTHH:MM` after today; it refuses a candidate
snoozed 3 times, which is promoted or dropped instead.
`convert-candidates` shows each plan candidate still saved as a question, of
the current directory's owner and the everywhere notes, or of `--owner` or
every owner with `--all`, with the due it would get: oldest first, 5 a week in
each project, each owner's project-less candidates and the everywhere ones,
from today, or a week after the latest due of the group's earlier conversions
if later. `--apply` writes each as a reminder superseding its question,
keeping its words and date; `ele forget <id>` on a written reminder brings its
question back.

## Plans

```text
ele plan start <path>
ele plan show [<path>]
ele plan list [--all] [--owner <name>] [--project <name>]
ele plan check [<path>]
ele plan done [--owner <name>] [--project <name>] <path|id>...
```

`start` makes a plan file active, refusing an item name another plan holds and
naming each plan it could not check for one. `show` prints its counts, previous item,
blocked items and next item, the project's active plan by default. `list` lists
active plans; `--all` adds done and superseded ones. `check` lists a plan's
warnings with their lines, every active plan's with no path, and exits 1 when
any plan it checks has a warning, does not parse or cannot be read, so a gate
can fail on it; it names each plan it cannot read or parse and goes on to the
next;
an active plan missing from the checkout is not a warning.
`ele plan check --help` lists what it warns on. `done` closes plans
and keeps their item names, so run it from each plan's checkout once its last
item is done; it closes a plan with items still open.
Given a closed plan with no readable record of its names, `done` stores one from
the plan's file or last commit.

## History

```text
ele recall [--all | --owner <name>] [--kind <k,k>] [--project <name>] [--since <YYYY-MM-DD|Nd>] [--limit <n>] [--no-sync] <query>
```

Search past sessions and notes; every word must appear. `--owner` searches that
owner, `--all` every owner, and `--project` only that project, under its own
owner unless `--owner` or `--all` is given. `--kind` takes `note`, `prompt`,
`heads-up`, `conversation` and `tool`, comma-separated. `--since` takes a local
day or a number of days back, as `7d`. `--limit` caps the matches, 20 by
default, and takes a positive number. `--no-sync` searches without syncing
first. Each session's heading ends with its title, and a `resume` line under
it gives the command that resumes it, or says Claude Code no longer keeps its
transcript.

```text
ele show [--around <text> | --at <time>] [--context <n>] <session>
ele show [--all] [--from <n>] <session>
ele show --note <id> [--context <n>]
```

A session's entries, centred on the first containing `--around`'s text or at or
after `--at`'s time, with `--context` entries either side, 4 by default.
Without either, entries from the first, or from entry `--from` as the heading
numbers them, until the output limit, about 2k tokens; a cut-off line names
the `--from` that continues. `--all` prints every entry from there, whole and
with no limit, for reading a whole session or saving it to a file.
`--note` opens the session a note came from at its discussion, with 1 entry
either side of each part of it unless `--context` is set, and twice that many
before the note when nothing matches it.

```text
ele events [--during <skill>] [--kind <kind>] [--name <name>] [--owner <name>] [--project <name>] [--session <id>] [--since <YYYY-MM-DD|Nd>] [--limit <n>] [--no-sync]
```

Skill calls, typed commands, subagent launches, hook blocks, compactions,
injected context, replies, token use and tool errors, one JSON object per line,
the newest 200 by default; `--limit 0` prints all. `--kind` keeps one kind:
`agent`, `command`, `compaction`, `hook-block`, `injection`, `reply`, `skill`,
`tokens` or `tool-error`. `--name` keeps one skill, command, subagent type or
hook, an injection's with its matcher as `PostToolUse:Edit`, or `skills` for
the skill list. `--during <skill>` keeps only events inside a run of that skill
or command. `--owner`, `--project`, `--session` and `--since` narrow to one
owner, project, session or window; `--no-sync` reads without syncing first. A
hook block or injection carries `eleVersion` in its attributes: the ele that
session was running at the time, as its hooks recorded it, which is not always
the hook that made the event. Events from before ele recorded it have none.

```text
ele usage [--owner <name>] [--project <name>] [--since <YYYY-MM-DD|Nd>] [--no-sync]
```

Sessions, prompts, tool calls, bytes injected by hooks and the skill list, reply
length and API tokens, main thread and subagents apart. A Stop hook's context,
which keeps the turn going, is not counted as injected bytes;
`ele events --kind hook-block` lists it. `--owner`, `--project`
and `--since` narrow it; `--no-sync` reads without syncing first.

```text
ele stop-check --replay --since <time> [--until <time>]
```

Each Stop of the archived main transcripts with a line in the window, one JSON
object per line: whether the notes ask fired (`asked`), whether the hook as
built would ask (`asks`), and the work that set it pending (`trigger`) or why
not (`whyNot`: `hook-active`, `checkpoint`, `review`, `proposal`,
`nothing-pending` or `stretch`). `stop` is `recorded` where Claude Code wrote
the stop down and `placed`, approximately, where an older transcript leaves it
to be inferred. The window is `[--since, --until)`, each a local date or RFC 3339
time as `2026-10-20T04:42:00Z`; `--until` defaults to now. Syncs first.

## Index

```text
ele sync [--background]
ele reindex
ele status
ele stats
ele version
ele backup <dir>
```

`sync` archives new transcripts and updates the index; the plugin's hooks run it,
and `--background` starts it detached and returns. A file it cannot read is
skipped and named, and the rest synced; the start block says how many until a
sync skips none. `reindex` rebuilds the index from the archive and notes.
`status` says whether ele is working here: the data directory, the sync state
and anything the last sync skipped, whether a sync is running, the owner here,
the options off their defaults, the plugin in each profile and the sync log.
`stats` counts what the index holds and its disk use. `version` prints the
release tag stamped at build, else the version Go stamped, or `devel`. `backup`
copies the archive, notes, forgotten notes, each session's hook versions, the
checkpoint log and ticket-audit ledger, mining runs, config, owner map, closed
plans' item names and the index into a new or empty directory; see
[Data and privacy](data-and-privacy.md#backup).

```text
ele owner add [--move] [--move-to <owner>] [--no-sync] <name>
ele owner add-path [--move] [--move-to <owner>] [--no-sync] <dir> <owner>
ele owner add-project [--move] [--move-to <owner>] [--no-sync] <name> <owner>
ele owner remove-path [--move] [--move-to <owner>] [--no-sync] <dir>
ele owner remove-project [--move] [--move-to <owner>] [--no-sync] <name>
```

Edit the owner map, printing the projects that change owner. `add` lists a new
owner; `add-path` maps a directory and everything under it to an owner;
`add-project` maps a project ahead of any path rule; the `remove-` forms drop a
rule. `--move` refiles the notes of each project that changes owner
under its new owner; `--move-to` names the owner for notes no single owner would
cover. `--no-sync` writes the map without starting a background sync.

## Config

```text
ele config list [--owner <name>] [--profile <name>]
ele config get [--owner <name> | --profile <name>] <key>
ele config set [--owner <name> | --profile <name>] <key> <value>
ele config unset [--owner <name> | --profile <name>] <key>
```

`list` and `get` show values for the owner here and the running profile,
`CLAUDE_CONFIG_DIR`'s or, under omp, the omp profile holding the session, or
those `--owner` and `--profile` name: the override for
the owner, or for the profile where the option varies by profile, else the
global value, else the default. `list` first names the owner and profile it
reports on, and also shows any stored key no option takes or set for the axis
its option does not vary by. A `config.json` that does not parse, or holds a
known option of the wrong kind, reads as defaults, said on stderr.
`set` and `unset` change the global value unless `--owner` names one or
`--profile` names a profile ele has found, `omp` and `omp-<name>` included,
and refuse inside a Claude Code or omp session, both of which set `CLAUDECODE`
in the shells they run, Claude Code as of 2026-10-22 and omp 19.4.9 as of
2026-12-08; `unset` lets the next level down apply. `get`, `set` and `unset`
refuse `--owner` on an option varying by profile and `--profile` on one
varying by owner. See [Options](data-and-privacy.md#options).

## Used by the skills and hooks

These are called by the plugin and rarely typed. `ele <command> --help` covers
each.

| Command                                         | Called by                                          |
| ----------------------------------------------- | -------------------------------------------------- |
| `ele session-start`                             | SessionStart hook: the block a session opens with  |
| `ele stop-check`                                | Stop hook: the notes ask and the context size hint; `--replay` replays it, under [History](#history) |
| `ele checkpoint gate`, `ele checkpoint snapshot` | Stop and UserPromptSubmit hooks: the checkpoint gate |
| `ele subagent-model`                            | PreToolUse hook: an ele subagent's model from its `model_` option |
| `ele checkpoint base`                           | `/ele:checkpoint` and `/ele:pr`                    |
| `ele checkpoint check`                          | `/ele:checkpoint`, `/ele:pr`, `/ele:wrap` and `/ele:write-report` |
| `ele checkpoint close`, `density`, `freeze`, `hash`, `optout`, `record` | `/ele:checkpoint` |
| `ele checkpoint log`                            | `/ele:checkpoint` and `/ele:review`                |
| `ele checkpoint stats [--since <YYYY-MM-DD\|Nd>]` | `/ele:checkpoint-stats`                            |
| `ele ticket corpus`, `ele ticket ledger`        | `/ele:ticket-audit` and `/ele:plan-audit`          |
| `ele ticket claims`                             | `/ele:ticket-claims`                               |
| `ele mine`                                      | `/ele:mine`; `ele mine --report` reports what it stored |

```text
ele session-start [--no-sync]
ele stop-check
ele subagent-model
ele checkpoint base [<root>]
ele checkpoint check [<root>]
ele checkpoint close [<root>]
ele checkpoint density [--ref <ref>] [<root>]
ele checkpoint freeze <root> <dir> [--base <commit>] [--start] -- <path>...
ele checkpoint gate < <stop-hook.json>
ele checkpoint hash [<root>]
ele checkpoint log [<root>] < <record.json>
ele checkpoint optout <root> <glob>...
ele checkpoint record [<root>]
ele checkpoint snapshot < <prompt-hook.json>
ele checkpoint stats [--since <YYYY-MM-DD|Nd>]
ele ticket claims [--quiet] [<number>...]
ele ticket corpus --compare <number> --expect <file> [--note] [--cli glab|gh]
ele ticket corpus --map <number> [--tickets <numbers>] --out <directory> [--clean] [--cli glab|gh]
ele ticket corpus --plan <file> [--plan <file>...] --out <directory> [--clean]
ele ticket corpus --tickets <numbers> --out <directory> [--clean] [--cli glab|gh]
ele ticket ledger record --manifest <file> --records <file> [--ledger <file>]
ele ticket ledger rulings --manifest <file> [--ledger <file>]
ele mine [--digests <dir>] [--units <file>] [--no-sync] checkpoint-runs|review-cycles
ele mine --judgments <file> --prompt <file> --digests <dir> [--no-sync] checkpoint-runs|review-cycles
ele mine --report [--no-sync] [--share]
```

`session-start` prints the block a session opens with and starts a background
sync, which `--no-sync` skips. `stop-check` is the Stop hook's notes ask and
context size hint. `subagent-model` is the PreToolUse hook before a subagent
launch: for an `ele:` agent whose `model_` option is set for the session's
profile, it prints the launch's input with that model, and nothing otherwise.
It sets a model only on a launch naming none, but for `ele:review-reader` only
on one naming a model, as `/ele:review`'s Conventions and Spec reviewers do;
its Bugs reviewer follows the session's model.

Where a `checkpoint` command's `<root>` is optional, it defaults to the working
directory's repository. `base` prints the merge-base a branch checkpoint diffs
against. `check` exits 0 when every changed path is what the last checkpoint
recorded, and 1 when anything changed since, none ran, nothing is changed, or
over 200 paths are changed, past the fingerprint's cap.
`freeze` writes each path's diff against `HEAD`, or `--base`, into `<dir>` with
a fingerprint, says how many dirty paths past 200 went unfingerprinted, and
opens or extends the session's run for two hours; `--start`, or a freeze two
hours after the last, restarts its clock. It takes each path literally, never
as a glob, diffs its bytes, never a textconv, and refuses a root that is not a
repository, a `--base` that is not a commit, a path with no change, an
untracked path that is not a file, a directory or an untracked symlink to one,
an untracked path inside a nested repository, a path inside `.git`, a path not
relative to the root as git prints it, one holding a newline, a repository with
no commit yet, and a `<dir>` holding another root's checkpoint files. A file
git's attributes mark binary still diffs as binary. A call missing its root,
`<dir>`, `--base` commit or paths prints the reason before the synopsis. `hash`
prints the fingerprint of the changed paths, a symlink hashed by its link text
as git does, for comparing with a freeze's.
`record` marks what the run froze as reviewed, as its last freeze saw it, and
ends the run, refusing when a frozen path moved since that freeze;
`close` ends it without a record, saying so when this session had no run
there. `log` appends a checkpoint's or review's record, read on stdin.
`optout` exempts paths matching each glob from the gate for the session,
refusing an absolute glob, one with a `.`, `..` or empty segment, one matching
any path such as `*` or `**`, and one matching over half the repository's
tracked and untracked paths.
Every freeze sweeps abandoned runs' files, crashed records' tmp files, and
sessions' opt-outs and baselines, once untouched for 7 days; a record stays.
`density` measures the comment share of the diff since `--ref`. `gate` and
`snapshot` read their hook's input on stdin, and run by hand on a terminal they
say so and exit 1, rather than wait. `stats` reports what checkpoints
found since `--since`, 30 days back by default.
`ticket claims` flags open GitHub tickets labelled `wayfinder:map` that grant
themselves execution and `wayfinder:task` tickets naming a source path, only the
numbered ones when given; `--quiet` prints nothing when none is flagged. A
numbered ticket that is not open or could not be read, and an open list reaching its
500-ticket cap, draw a warning on stderr.

`ticket corpus` writes tickets into `--out`: a map's children with `--map`,
narrowed by `--tickets`; a list of tickets with `--tickets`, comma-separated; or
each Actions and Inbox item of the `--plan` files. `--clean` first removes the
files an earlier corpus's manifest there lists; any other `.md` in `--out` is
kept and refuses the run, since the corpus hash covers every `.md` there.
`--cli` picks `glab` or `gh` over the one the remote names, and is refused with
`--plan`, which reads no tracker. `--compare`
reads a ticket back after a write against the text in `--expect`, its body or,
with `--note`, a comment. `ticket corpus` warns on stderr when a ticket's
comments or a map's sub-issues reach 2,000, or a search reaches its cap: 2,000
hits on glab, 500 on gh.

`ticket ledger record` adds the audit's `--records` for the corpus's
`--manifest`, keeping one line per item and text, and replaces the file whole,
so an interrupted write leaves the old ledger, writing through a symlinked
ledger to its target; `rulings` prints each earlier ruling on the manifest's
items once, and whether its text changed since, and takes no `--records`;
`--ledger` names the ledger file, `logs/ticket-audits.jsonl` in the data
directory by default.

`mine` lists the unjudged units of an analysis, `checkpoint-runs` or
`review-cycles`, or the units `--units` names, judged or not, writing each
digest into `--digests`. With `--judgments`, a file of classifications, and
`--prompt`, the classifier prompt they were made with, it stores them, reading
the digests back from `--digests`. A unit whose session wrote in the last hour
is held until it goes quiet, as its judgment would be final. `--report`
reports figures from the last judgment stored per unit, both analyses
together. `--share` leaves out each user-reported problem's session, date and
summary, which are written from your conversation, keeping its counts and
labels; see [Improving ele](improving-ele.md#what-a-report-holds). `--no-sync`
reads without syncing first.
