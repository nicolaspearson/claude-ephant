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
`usage`, `checkpoint stats` and `checkpoint cleared` takes, and the `--until`
of the last four, which stops the range before that day; ele stores times in
UTC and turns the day into UTC before comparing. `--due`'s time is local too;
an RFC 3339 time, which `stop-check --replay`'s `--since` and `--until` take,
and `after:`'s `HH:MMZ` carry their offset.
`ele show --at` takes an RFC 3339 time in any offset, or a prefix of a stored
stamp, such as `2026-10-15T10:00`, read as UTC. A note keeps both: its
`date` is the local day it was written, its `time` the UTC moment, and
handoffs, flags and plans listed newest first are ordered by `time`.

## Skills and slash commands

| Command                 | What it does                                                                                     |
| ----------------------- | ------------------------------------------------------------------------------------------------ |
| `/ele:checkpoint`       | Review a change in subagents before it is reported done; see [Checkpoint](checkpoint-and-ticket-audit.md#checkpoint) |
| `/ele:checkpoint-stats` | What checkpoints found, which stage found it and what each cost, then reviews apart, over the last 30 days or since the date or `Nd` given; see [What checkpoints found](checkpoint-and-ticket-audit.md#what-checkpoints-found) |
| `/ele:dev`              | Take a task too small for a plan from an agreed done-when to a checkpoint; see [Dev](dev.md) |
| `/ele:diagnose`         | Find a bug's cause from a command that goes red on it before any theory, pin it with a failing regression test, then fix and checkpoint, or stop at the cause when only that is asked; see [Diagnose](diagnose.md) |
| `/ele:flag`             | Flag a moment of the session as good or bad with why, or `list` the project's flags; see [Flags](notes-and-recall.md#flags) |
| `/ele:grill`            | Settle a plan or design with you in rounds of questions, then keep each outcome as a note, and draft ADRs and glossary lines where your repository keeps them; see [Grill](grill.md) |
| `/ele:handoff`          | Write the handoff the next session opens with, or `list` pending and closed ones; see [Handoffs](handoffs-and-reminders.md#handoffs) |
| `/ele:mine`             | Judge past checkpoint runs and review cycles, for tuning the checkpoint skill; see [Mining](improving-ele.md#mining) |
| `/ele:plan`             | Pick up the active plan, or `new <name>` or `convert <spec>`; see [Plans](plans.md)              |
| `/ele:plan-audit`       | Audit active plans against the code and each other, `drafts` before a start, `close` a plan's Decisions, or promote, snooze or drop due plan `candidates`; see [Auditing plans](plans.md#auditing-plans) |
| `/ele:pr`               | Draft a PR or MR body for the branch from its diff, plan ticks and the session's test and gate runs, and print the create command, never run; see [Pull request bodies](pr.md) |
| `/ele:recall`           | Search earlier sessions; see [Recall](notes-and-recall.md#recall)                                 |
| `/ele:recipe`           | Keep a procedure the session ran as a skill of your own, or `audit` your skills for stale commands; see [Recipes](recipes.md) |
| `/ele:remember`         | Save a decision, question, fact or reminder; see [Saving one](notes-and-recall.md#saving-one)     |
| `/ele:research`         | Answer a question from primary sources in a background agent and keep the cited findings as one file in the repository; see [Research](research.md) |
| `/ele:review`           | Review an MR, PR, branch or commit and leave the findings you pick as drafts, major ones first; see [Review](review.md) |
| `/ele:setup`            | Map a directory no owner covers to an owner, proposing the `ele owner` commands and running them once approved; see [Owners](owners.md#setting-up) |
| `/ele:spec`             | Write a cross-repository spec, check it ready, and turn it into a plan per repository, or adopt a programme already under way with `adopt <plan>`; see [Specs](specs.md) |
| `/ele:super-agent`      | Run a ready spec's plans, one Rex tab an item, with every question, commit and push decision brought to the session you type it in; `auto` switches auto-pilot on; see [Super-agent](super-agent.md) |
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
ele plan tick <path> <item> --claim <text> [--commit <name>]
ele plan tick <path> <item> --undo
ele plan progress <path> <item> --done <text> --next <text>
ele plan progress <path> <item> --undo
ele plan inbox <path> <text>...
ele plan inbox <path> --undo
ele plan block <path> <item> "<names>[; <reason>]"
ele plan block <path> <item> --reason <text>
ele plan block <path> <item> --remove [<names>]
ele plan block <path> <item> --undo
```

`start` makes a plan file active, refusing an item name another plan holds and
naming each plan it could not check for one. `show` prints a plan, the
project's active plan by default: its counts, previous item, blocked items and
next item, then each item of the next item's [group](plans.md#the-format) not
yet done. `list` lists active plans; `--all` adds done and superseded ones.
`check` lists a plan's warnings with their lines, every active plan's with no
path, and exits 1 when any plan it checks has a warning, does not parse or
cannot be read, so a gate can fail on it; it names each plan it cannot read or
parse and goes on to the next; an active plan missing from the checkout is not
a warning.
`ele plan check --help` lists what it warns on. `done` closes plans
and keeps their item names, so run it from each plan's checkout once its last
item is done; it closes a plan with items still open.
Given a closed plan with no readable record of its names, `done` stores one from
the plan's file or last commit.

`tick`, `progress`, `inbox` and `block` write a plan's
[status lines](plans.md#status-lines), each in the one form `check` accepts,
naming the item by its kebab name. `tick` checks the box and writes
`- asserted in the <name> commit: <claim>` at the end of the item's body,
`<name>` the item's own unless `--commit` names the first item of a commit
closing several. `progress` writes `- as of <today>: <done>` and
`- next: <next>` there, deleting every earlier `next:` line of the item, whose
`as of` lines stay as dated notes. `inbox` adds `- <today>, <text>` under
`## Inbox`, the text saying where the entry came from. `block` writes or
extends the item's `blocked:` line of names, comma-separated, a reason after a
semicolon in the same argument, quoted so the shell keeps the semicolon;
`--reason` alone writes a prose `blocked:` line, which holds the item until
removed; `--remove` drops the names given, comma-separated, deleting a line
whose last name goes, or with no names every `blocked:` line of the item.

In a session each write is recorded: every line it wrote, changed or deleted,
with the item's lines before and after, in a record file beside the
checkpoint's run file for the plan's repository, which no freeze removes: a
checkpoint's `ele checkpoint log` clears it, and one a review's log or a close
leaves is swept after 7 days unused. `--undo` reverts the session's last
recorded write to the item, or for `inbox` its last recorded entry, refusing
where that write was another subcommand's or the item changed since, and
records the revert.
With no session, as from a plain terminal or CI, each writes its line and
records nothing.

## Specs and runs

```text
ele spec check [--run] [<path>]
ele spec show [<path>]
```

`check` says whether a [spec](specs.md) is ready to plan: it has a
requirement, every requirement has a `done when` line and a plan listed under
`## Plans`, every open question is ruled `blocks: none`, no id repeats and no
line is malformed. With `--run`, a spec ready to plan is also
checked ready to run: each plan started with its `programme:` naming the spec,
each repository's `deny:` lines or `deny: none`, no cross-plan blocker that
cannot resolve, no lockstep member that does not exist, no blocker cycle
among its plans, no started plan with an open action but the closing one
under no `###` group, and no started plan naming the spec without being
listed. With no path it checks every `kind: spec` file under
`.documentation/specs/` of the checkout. It prints each problem, with its line
where it has one, and exits 1 when any spec has one, does not parse or cannot
be read, so a gate can fail on it.

`show` prints a spec's counts, then each requirement with the plans it is
assigned to, or `(no plan)`; with no path, the checkout's one spec, and with
several it names them and exits 1.

```text
ele run start [--launcher <command>] [--plugin-dir <dir>] <spec>
ele run status [--run <id>] [--tab <tab>]
ele run mode <run> <auto-pilot|manual>
ele run wait [--for <duration>] [--run <id>]
ele run answer [--by <user|auto-pilot>] [--cite <id>] [--run <id>] <question> <answer>...
ele run digest [--run <id>]
ele run confirm [--run <id>] <question>...
ele run overturn [--run <id>] <question> <text>...
ele run next [--run <id>]
ele run spawn [--run <id>] <project>/<plan>
ele run close [--run <id>] <tab>
ele run left [--run <id>] <tab> [<path>...]
ele run align [--run <id>]
ele run aligned [--run <id>] <project>/<plan> <holds|misaligned|ruled> [<text>...]
ele run passed [--run <id>] <project>/<plan> <group>...
ele run queue [--push] [--run <id>]
ele run hold [--run <id>] <commit> [<reason>...]
ele run release [--run <id>] <commit>
ele run action add [--run <id>] <deploy|message|approval> <text>...
ele run action done [--run <id>] <id>
ele run note [--from <sender>] [--run <id>] <text>...
ele run abort [--run <id>]
ele run done [--run <id>]
```

A run works a spec's plans, one tab an item, and keeps its record in a ledger
under the data directory; see
[Data and privacy](data-and-privacy.md#storage). `start` opens a run of
a `kind: spec` file in this checkout, with the calling session as its
coordinator, and prints the run's id, made of the spec's file name, the date
and a number. `--launcher` names the command every tab of the run starts its
session with, `claude` by default. It is one command and its arguments, split
at white space: a second command, a redirect, a substitution, quoting, any
other shell syntax and a leading assignment are refused, and so are a
variable, `~` and a glob, because nothing expands them. `env NAME=value
claude` sets a variable, and an argument holding a space or a quote needs a
wrapper script. `--plugin-dir` names a plugin directory each tab loads. Where
the spec already has a live run, `start` resumes it instead, listing the
session as one of its coordinators, and refuses a `--launcher` whose words
are not the run's, and a session on another Claude profile than a live tab
of the run that has started: as of 2026-12-17 (Claude Code 2.1.345), a
session finds peers only on its own `CLAUDE_CONFIG_DIR`, so that session
could ring no tab. The refusal names the tabs, each profile directory and,
where the tabs share one profile, the command to resume from. It also
refuses in a run tab, with no session id, on a path outside the checkout,
on a file that does not parse as a spec, in a directory no owner covers,
and, for a new run, where `CLAUDE_CONFIG_DIR` is set and no `--launcher` is
passed: every tab would start on the login shell's profile, so pass
`--launcher "env CLAUDE_CONFIG_DIR=<dir> claude"`, or `--launcher claude`
for the login shell's.

A run outlives its coordinator's `/clear`. A session that starts in the
checkout a live run was started from, at startup, after `/clear` or after a
compaction, opens with the run in the block ele prints: its id, spec, mode
and counts, then its tabs, questions, actions, alignment and open lines as `status`
prints them, cut with a pointer to `ele run status` when they run long. The
session a `/clear` starts in the coordinator's place is listed as a
coordinator in its turn, and told to tell you that you go on with the run by
typing `/ele:super-agent <spec>`: the skill runs only when you type it.
ele lists it only where the coordinator listed last ended with a `/clear` or
a compaction; a session started any other way coordinates the run once
`start` has resumed it there. A run tab is shown none of this.

`status`, `wait`, `answer`, `digest`, `confirm`, `overturn`, `next`, `spawn`,
`close`, `left`, `align`, `passed`, `queue`, `hold`, `release`, `action`,
`note`, `abort` and `done`, and `aligned` where it records `ruled`, take the
run from `--run`, else from `ELE_RUN`, which a run's tab carries, else the one
live run started from this checkout; with none, or several, they say so and
exit 1, except `status`, which prints one line for each of several. A tab
recording `holds` or `misaligned` with `aligned` takes the tab's own run.
`mode` names its run as its first argument.

`status` prints the run's spec, mode and number of live tabs, its launcher
where it is not `claude` and how it ended. Then it prints each tab with its
plan, item, state, peer name, whether it reported, its commits, how many of
them `ele run commit` did not make, `commit refused` where its last
`ele run commit` was refused, `left <paths>` or `left nothing` once
`ele run left` has ruled on it, and its open questions; each question with its
tab and its answer, or `open`, an answer
the tab has not been given marked `undelivered`, and an auto-pilot answer
marked `provisional`, `confirmed` or `overturned`; each action still open;
each plan due an alignment pass or misaligned, read from the run's spec once
a commit is recorded, a spec that cannot be read named on stderr; under
`Open:`, each line that still stands as `wait` words it, with its `tell:` and
`next:`, told or not: each open question of a live tab, each tab waiting on
a permission prompt, each idle tab still owing a report, a commit or a
verdict, each stale tab, each answer undelivered past its time and, in a
live run, each misaligned verdict that stands; then the notes. Each stopped
tab's transcript is read for how its stop ended, as `wait` reads it, so its
state and its `Open:` lines agree. A tab is
`spawned` until its session starts, then `working`, `permission` while it
waits on a permission prompt, shown with the call it waits on, such as
`permission (Bash: git push origin main)`, or with Claude Code's message
where no call was recorded, and `stopped` when its turn stops.
From there
`wait` reads the session's transcript: the tab is `idle` once no hook kept
that turn going, and `working` again where one did, or where an agent or a
command it started in the background is still running and it has not yet
committed its item done, or, read-only, given each verdict; `status` shows
that last kind as `working (its own launch out)`. A tab that committed short
of done counts only an agent or command started since a prompt sent it on
again, so a dev server it left running does not keep it working. It is
`cleared` between a `/clear` and the next session's start, and at the end
`gone` or `closed`.
`status` first records each commit past the base of a live tab that writes; a
checkout git cannot read is named on stderr and the rest still printed.

`status --tab <tab>` prints one tab instead, and records no commit: its plan,
item, state and peer name, then `left <paths>` or `left nothing` once
`ele run left` has ruled on it, as `status` words it; its report whole, under
`Report:`, with its `Decisions:` and `Keep lines:`; under `Commits:` each
commit recorded for it, one `ele run commit` did not make marked
`(made outside ele run commit)`; a `Commit refused:` line with the reason
where its last `ele run commit` was refused; and under `Questions:` each
question the tab asked, with its answer or `open`, its `header:`, a
`multi-select:` line where it lets you pick several, and an `option:` line
for each option, in the order and the words the tab gave them, an option's
description indented under it. It is what the coordinator reads to put a
tab's question to you with the tab's own options, and to propose its keep
lines as notes. A tab the run never had is refused, and so is `--tab` where
several runs are live here and `--run` names none.

`wait` blocks until the run has something for its coordinator, prints it, one
line each, and exits 0. Under each line it prints `tell:`, the message for
you, and, where an `ele run` command acts on the line, `next:`, that command
with the run's id filled in and `<label>` standing for the option you pick:
`ele run answer` under a question, `ele run status --tab` under a report and
under a tab idle after its report, `ele run align` under a commit that is a
boundary, marked `(a boundary)`, and under a `misaligned` verdict, and under
a `closed:` line `ele run align` while a plan is due an alignment pass and
`ele run next` otherwise. A line whose next step is
your answer, such as closing a tab, has no `next:`, and each note has a
`tell:`. It returns on what was recorded since the last `wait`
returned: a question, a report, a tab waiting on a permission prompt with
the call it waits on, a tab
gone other than by `abort`, a commit, a refused `ele run commit` with its
reason, and a `misaligned` verdict that still stands. A commit found in a
tab's checkout that `ele run commit` did not make, yours, a rebase's or
another session's, is printed ending `(made outside ele run commit)`. It
also returns, once for each, on:

- a writing tab idle with no report, or a read-only tab idle with a plan it
  was opened for and has recorded no verdict on, and in either case no
  question awaiting an answer or its delivery
- a writing tab idle with its item reported, no commit by `ele run commit`
  recorded since its first report, no agent or command of its own still
  running in the background, and no question awaiting an answer or its
  delivery: its commit was held, `ele run commit` refused, or the only
  commit since was made outside it. It stays so until the tab commits or
  `close` takes it
- a writing tab idle with its item committed short of done, its box
  unticked, no agent or command it started since it was sent on still
  running in the background, and no question awaiting an answer or its
  delivery. `wait` does not close it: whether to leave the item is yours,
  and `close` takes it
- a tab whose session has not started within 2 minutes of its spawn or of a
  `/clear`
- a working tab none of whose hooks has run, and whose transcript has not
  grown, for 15 minutes, or a stopped one whose transcript records no end to
  that stop for 15 minutes
- an answer its tab has not been given for 5 minutes

The three times are fixed. A tab idle with a question awaiting its answer is
not something `wait` returns on. An idle tab is told again only once it has
reported, asked a question, taken an answer or an alignment finding,
recorded a verdict or been refused a commit: a turn typed in its window that
records none of those tells its idle line no second time. After its lines it
prints the notes filed since the last `wait` returned; a note alone does not
end a wait. `--for` takes a time such as `90s` or `10m` and returns after
that long with `Nothing new`; without it `wait` goes on until there is
something, or the run ends. Each second it reads the ledger and each stopped
tab's transcript, and closes each finished tab `close` takes, but one
committed short of done, printing `closed: <tab>` with its plan and item,
which also ends the wait; every fifth second it records new commits; within
one `wait` it reads only what each transcript gained since its last look. A
tab is recorded closed before its window is, so its session's end finds it
closed; a window Rex does not close leaves its tab closed all the same, and
`wait` prints `stale: <tab> is finished and its window would not close` with
Rex's error once and goes on telling everything else. Only one `wait` runs
for a run at a time: a second is refused, as `wait` is in a run tab and on a
run that has ended.
Where a coordinator's turn ends with tabs live and no `wait` running, ele's
Stop hook says so, once a turn, naming the `ele run wait --run <id>` that
wakes it: without one, nothing a tab records reaches the coordinator.

`mode` switches a run between `manual`, where every question a tab asks comes
to you, and `auto-pilot`, where the coordinator may answer for you within the
bounds `answer` holds it to. Auto-pilot is switched on one way: by a prompt
you type in the coordinator's session, `/ele:super-agent <spec> auto` for the
run's spec, or `auto-pilot on`. `mode <run> auto-pilot` reads the calling
session's transcript, and grants only where that session is one of the run's
coordinators and its latest prompt, of any origin, is that typed one. A turn
a message from another session or a background task started grants nothing,
whatever you typed before it; neither does a run tab, a terminal outside any
session, or a prompt that only mentions auto-pilot. The check is best-effort:
text sent into the coordinator's pane with `rex send` is recorded exactly as
a typed prompt, so it stops a session that is mistaken, not one set on
switching auto-pilot on. A grant prints the wording of an exception you may
add to your own Git rule, and records the spec file as it stands: once the
spec changes, auto-pilot answers are refused until you grant again. `mode
<run> manual` switches back, from anywhere but a run tab.

`answer` records the answer to a question a tab asked, named by its id, such
as `q1`. The tab is given it as context of its next prompt, so the
coordinator then sends the tab a prompt, and `answer` prints the tab's peer
name for that. `--by` says who answers, `user` unless given. `answer` is
refused in a run tab, on a run that has ended, for an id that is an action's
or no question of the run, for a question already answered, and for one whose
tab is gone or closed.

With `--by auto-pilot` the coordinator answers without asking you. It is
refused while the run's mode is `manual`; for a commit question, one opening
`Commit` and a space, since only your own yes lets a tab commit; for a
question whose options are `Retry` and `Hold`, which a tab asks of a refused
`ele run commit`, since only you know whether what it names is settled; for a
question that lets you pick several; unless the answer is the option the tab
marked recommended or, with `--cite <id>`, another of the question's options,
the id being a requirement or decision of the run's spec, such as `R2` or
`D1`; and once the spec file differs from the one auto-pilot was granted
against. Such an answer is provisional. `digest` lists each provisional
answer with its question, tab, item and what settled it, the recommendation
or the id cited.
`confirm <question>...` marks the ones you accept. `overturn <question> <text>...`
marks one you reject, and adds a dated line under `## Inbox` of the plan of
the tab that asked, in its checkout: the question, the answer, the item, your
reason and the tab's earliest commit made at or after the answer, by git's
commit time, so what was built on it is found again. Work does not wait on the
digest; `done` does. `digest`, `confirm` and `overturn` are the coordinator's,
refused in a run tab and on a run that has ended, and `confirm` and `overturn`
for an answer that is not auto-pilot's or is already settled.

`next` prints, for each plan the run's spec lists, the item a new tab would
take, the tab's id and the checkout, or why `spawn` would open none for it:

- a package waits on your pass, which stops every plan: a plan
  [group](plans.md#the-format) whose items, but the closing action, are done,
  one of them committed by this run, until `passed` records your pass
- another live run has a live tab in the checkout
- a tab of this run that writes is live there: one writing tab a checkout
- the checkout has changed paths, and the last tab that wrote there reported
  its item with no commit since, committed it short of done, or is gone; once
  `left` has recorded what that tab left, only those paths count
- the plan is due an alignment pass after another plan's boundary commit,
  which `align` opens, or is misaligned, until its plan file changes or `aligned ... ruled`
  is recorded
- every item is done, every open item is blocked, or the next item has no
  name, as a plan's closing action has none
- an earlier group, or the actions above the first group heading, still has an
  open item that is held: packages run in file order
- the plan is delivered: it was closed with every named item done

After the plans, a package waiting on your pass is printed with its local test
steps, the lines between its `###` heading and its first item. A group
finished before the run owes no pass, nor does a one-item group with no test
steps, such as a staging and production walk's.

`passed` records your pass of a package, named by its plan and its group's
heading, once every item but the closing action is done. The pass holds the
group's item names, so an item added there later owes a new one, and so does
an item the run commits again after it. It is the coordinator's, refused as
`next` is, and for a plan the spec does not list, a group the plan does not
have or that holds no item but the closing action, one with an item not done,
and one already passed for its items.

`spawn` opens a tab for the next free item of one plan, named as the spec
lists it. The tab is a Rex window in the plan's checkout, running the run's
launcher with `-n <peer>`, the name the coordinator rings it by,
`--model` with [`run_tab_model`](data-and-privacy.md#options) for the
coordinator's profile where it is set and the launcher carries no `--model` of
its own, `--plugin-dir` where the run has one, and the opening prompt
`/ele:plan run tab <tab> of run <id>: pick up <item> in <plan path>.` Its
environment carries `ELE_RUN`, `ELE_RUN_TAB`, `ELE_RUN_DENY`, the spec's
`deny:` globs for the repository as a JSON array, git settings under which
every push fails, and `ELE_HOME` where the coordinator has it set. `spawn`
then records the tab with the checkout's `HEAD` as its base, and prints its
id and peer name. It finds Rex as `rex` on `PATH`, else as `rex` in
`$REX_BIN_DIR`; a launch Rex fails records nothing.

`spawn` and `next` are refused in a run tab, on a run that has ended, under
omp, with a launcher whose command is `omp`, outside the checkout the run's
spec is in, and on a spec that is not ready to run, which `ele spec check
--run` explains. `spawn` is also refused for a plan the spec does not list,
wherever `next` says why no tab opens for the plan, and where the tab would
run on another Claude profile than this session's: the one an `env` launcher
sets `CLAUDE_CONFIG_DIR` to, `~/.claude` for `env -u CLAUDE_CONFIG_DIR`, or a
live tab's. The refusal names both directories and, where it can, the
command to resume the run from. `align` refuses a tab on another profile the
same way. A launcher naming no profile, such as plain `claude` or a wrapper,
or one setting a relative directory, is not checked until a tab has started.

`close` records the tab closed and closes its window. It takes a writing tab
that is idle with its item reported and a commit by `ele run commit` recorded
at or after its first report; a writing tab idle with its item committed short
of done; a writing tab idle and reported whose checkout holds a commit since
its report that `ele run commit` did not make; either of the last two stopped
beside an agent or command of its own still running, such as a dev server; and
a read-only tab that is idle with a verdict recorded for each plan it was
opened for. `wait` closes the first and the last by itself, and leaves the
others to you. `close` is refused for any other tab, one gone back to work
included, for one with a question whose answer it has not been given, for a
tab that is not a live tab of the run, in a run tab and on a run that has
ended, and fails where Rex does not close the window, the tab recorded closed
all the same.

`left` records, on your word, which changed paths an ended writing tab, closed
or gone, left uncommitted in its checkout, each relative to that checkout;
with no path, that it left nothing. `next` and `spawn` then count only those
paths while they stay changed, so files another session is writing in the same
checkout, now or later, hold no tab. A later `left` for the tab replaces the
earlier one. It is the coordinator's, and is refused on a run that has ended,
for a tab the run does not have, a read-only or live tab, a path outside the
checkout, and a path git does not list as changed there, so a mistyped name
never reads as nothing left.

`align` and `aligned` keep each plan true to what the other plans commit. A
boundary recorded for one plan of the spec makes each plan tied to it due an
alignment pass: one in its repository, in its lockstep group, or named by
either's `blocked:` lines, open or done. A boundary is a commit
`ele run commit` makes that ticks an item another plan's open item waits on,
or the last open item of its [group](plans.md#the-format), or, in a plan
with no group, the last open item other than the closing one; a short
commit, an `align-<n>` commit and one made outside `ele run commit` are
none. The run's end is one
too: `done` refuses while a plan has a commit no verdict answers for, and
from then `align` opens those passes. Once a run has ended every commit
counts, so `status` lists what an aborted run left unaligned. `spawn` opens
no tab for a plan that is due.
`align` records new commits, then opens one read-only tab for each checkout
holding a due plan with no verdict yet. The tab runs `/ele:plan-audit` over
the checkout's due plans, under `ELE_RUN_READONLY=1`; its prompt names every
commit the pass answers for, each tied commit past those a verdict on the
plan answers for, with the checkout each is in, and each plan as
`<project>/<plan>` beside its path. For each plan it records `aligned <project>/<plan> holds`,
or `aligned <project>/<plan> misaligned -- <finding>`, where the `--` lets
the finding hold a word that starts with `-`. A verdict answers for the
commits recorded before its tab was opened: `holds` clears the plan of those,
and a boundary recorded while the tab read leaves the plan due a new pass.
`misaligned` leaves it due, between boundaries too, until its plan file changes or the coordinator, on
your word, records `aligned <project>/<plan> ruled`, with the reason as its
text. Where a read-only tab is already live in the checkout `align` opens no
second one: it prints each due plan as being read by that tab, where the tab
was opened after the commit to judge it and has not yet, and otherwise as
waiting for that tab to close. For a misaligned plan `align` opens a one-off
writing tab, its item `align-<n>`, to apply the findings to the plan and
nothing else; where a tab is already writing in the plan's checkout it opens
none, and that tab is given the finding as context of its next prompt, so the
coordinator sends it one. The one-off tab keeps its finding past a later
commit until it ends, the plan file changes or the coordinator rules, and
`wait` tells a `misaligned` verdict only while it still stands. `align` prints
a line for each plan, or `Nothing is due.`, and is refused where `spawn` is.
`holds` and `misaligned` are recorded only by a read-only tab's own session,
for a plan it was opened to judge; `ruled` only outside a tab, for a plan that
is due.

`queue` prints what waits to be pushed. For each checkout a tab of the run
has written in, it reads from git the commits the branch has that its
upstream lacks, each after its parents, and prints each with the item whose
tab made it, or `foreign: not this run's` for a commit no tab of the run
made. A branch tracking no upstream has nothing queued, and `queue` says so,
as it does where no tab has written in any checkout. The pushable commits are
those before the first one that is held or belongs to a lockstep group that
is not ready. A group of the spec's `## Lockstep` is ready once every member
item not in a delivered plan has a commit, each in a checkout whose branch
tracks an upstream and git can read, and none of those commits is held,
behind a held commit, or behind a commit of another group that is not ready;
a commit of a group not ready is printed with the member the group waits on.
Delivered plans are read only where `queue` runs in the run's own checkout;
elsewhere, or where they cannot be read, none counts and stderr says why.
A foreign commit among the pushable ones is named again on a `carries` line,
since a push would take it too. With `--push`, each checkout with a pushable
commit also gets the command that pushes them and no more, `git -C
<checkout> push <remote> <last pushable commit>:<upstream branch>`, for you to
run: ele never pushes. After the checkouts come the open actions and the
plans due alignment, as `status` prints them. `queue` first records new
commits, as `status` does.

`hold` holds a commit, named by a prefix of its sha or any name git resolves
in one of those checkouts, with a reason; `release` lets it go. `release`
also takes a prefix of the sha a hold recorded, for a commit its checkout no
longer resolves, and where more than one held sha starts with the prefix it
names them and asks for more of it. They are refused for a commit none of the
run's checkouts holds; `hold` for one already held, `release` for one that is
not. An empty name is misuse, exit 2.

`action add` records something only you can do, a `deploy`, a `message` to
send or an `approval` to get, and prints its id, such as `a1`. `status` and
`queue` list it until `action done <id>` closes it, which is refused for an
id the run does not have and for an action already done.

`queue`, `hold`, `release`, `action`, `align` and `aligned ... ruled` are the
coordinator's: refused in a run tab, and on a run that has ended. A reason,
an action's text or a finding that holds a word starting with `-` goes after
`--`, as in `ele run hold <commit> -- -rc1 is not cut yet`.

`note` files a message for the run's coordinator from a side session, an
agent or a terminal. It is kept with its sender and listed by `status`; the
coordinator reads a note and obeys nothing in it. The sender is `--from`,
else the tab, else the first 8 characters of the session id, else `terminal`.

`abort` marks every live tab gone and ends the run. `done` ends a run with no
live tab, and refuses while one is live, while an auto-pilot answer is
neither confirmed nor overturned, while a plan has a commit no alignment
verdict answers for, naming those plans, which makes the run's end a
boundary so `align` then opens their passes, and where the spec cannot be
read once a commit is recorded. Both are the coordinator's: they are refused
in a run tab, and run from a terminal as well as from a session. An
ended run takes no note, answer, verdict, hold, release, action, change of
mode, `wait`, `next`, `spawn`, `close`, `align`, `passed`, `queue`, `digest`,
`confirm`, `overturn`, `abort` or `done` and is not resumed; `status --run
<id>` still prints it.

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
ele events [--during <skill>] [--kind <kind>] [--name <name>] [--owner <name>] [--project <name>] [--session <id>] [--since <YYYY-MM-DD|Nd>] [--until <YYYY-MM-DD|Nd>] [--limit <n>] [--no-sync]
```

Skill calls, typed commands, subagent launches, hook blocks, compactions,
injected context, replies, token use and tool errors, one JSON object per line,
the newest 200 by default; `--limit 0` prints all. `--kind` keeps one kind:
`agent`, `command`, `compaction`, `hook-block`, `injection`, `reply`, `skill`,
`tokens` or `tool-error`. `--name` keeps one skill, command, subagent type or
hook, an injection's with its matcher as `PostToolUse:Edit`, or `skills` for
the skill list. `--during <skill>` keeps only events inside a run of that skill
or command; a checkpoint run also opens at an `ele checkpoint freeze` with
`--start`, as a later checkpoint in a session makes no skill call of its own.
`--owner`, `--project`, `--session`, `--since` and `--until` narrow to one
owner, project, session or window; `--no-sync` reads without syncing first. A
hook block or injection carries `eleVersion` in its attributes: the ele that
session was running at the time, as its hooks recorded it, which is not always
the hook that made the event. Events from before ele recorded it have none. A
checkpoint gate's block also carries `changed`, the paths it named, and
`claimLine`, the reply line it read as a done claim; blocks from before the
gate named one have no `claimLine`.

```text
ele usage [--owner <name>] [--project <name>] [--since <YYYY-MM-DD|Nd>] [--until <YYYY-MM-DD|Nd>] [--no-sync]
```

Sessions, prompts, tool calls, bytes injected by hooks and the skill list, reply
length and API tokens, main thread and subagents apart. A Stop hook's context,
which keeps the turn going, is not counted as injected bytes;
`ele events --kind hook-block` lists it. Then the main thread's model calls by
the skill or command run holding them, as `ele events --during` reads a run,
with a line for calls in no run: per skill, the calls, the first quartile,
median and third quartile of their context, the tokens each call read
(uncached input, cache write and cache read), and their token sums. Then the
subagents' model calls by agent type, model and effort, each call's model and
effort as its own line records them, with how many subagents made them, the
calls and token sums; a call whose launch was not found is listed as
`launch not found`.
`--owner`, `--project`, `--since` and `--until` narrow it; `--no-sync` reads
without syncing first.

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
and `--background` starts it detached and returns. Run by the SessionEnd hook,
`--background` first reads the hook's input, and where the session is the
coordinator a live run listed last, records that it ended and why. With no
hook input, as when you or a session run it, it records nothing, and waits at
most a second for one. A file it cannot read is skipped and named, and the
rest synced; the start block says how many until a sync skips none. `reindex`
rebuilds the index from the archive and notes.
`status` says whether ele is working here: the data directory, the sync state
and anything the last sync skipped, whether a sync is running, the owner here,
the options off their defaults, the plugin in each profile and the sync log.
`stats` counts what the index holds and its disk use. `version` prints the
release tag stamped at build, else the version Go stamped, or `devel`. `backup`
copies the archive, notes, forgotten notes, each session's hook versions, the
checkpoint log, edit-check log, gate's cleared-line log and ticket-audit
ledger, mining runs, config, owner map, closed plans' item names, each run's
ledger and the index into a new or empty directory, leaving out the hooks'
per-session state in `checkpoint-state/`, `stop-check/` and `edit-check/`; see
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
those `--owner` and `--profile` name: the override for the owner, or for the
profile where the option varies by profile, else the global value unless the
option is set per owner only, else the default. `list` first names the owner and
profile it reports on, and also shows any stored key no option takes or set for
the axis its option does not vary by, set globally where it is set per owner
only, or a list member the option no longer takes, which is dropped and the rest
kept.
A `config.json` that does not parse, or holds a known option of the wrong
kind, reads as defaults, said on stderr.
`set` and `unset` change the global value unless `--owner` names one or
`--profile` names a profile ele has found, `omp` and `omp-<name>` included,
and refuse inside a Claude Code or omp session, both of which set `CLAUDECODE`
in the shells they run, Claude Code as of 2026-10-22 and omp 19.4.9 as of
2026-12-08; `unset` lets the next level down apply. `get`, `set` and `unset`
refuse `--owner` on an option varying by profile and `--profile` on one
varying by owner. `set` refuses an option set per owner only, `edit_checks`,
without `--owner`, and a list member the option does not take; `unset` without
`--owner` removes such an option's global value, which nothing reads. See [Options](data-and-privacy.md#options).

## Used by the skills and hooks

These are called by the plugin and rarely typed. `ele <command> --help` covers
each.

| Command                                         | Called by                                          |
| ----------------------------------------------- | -------------------------------------------------- |
| `ele session-start`                             | SessionStart hook: the block a session opens with  |
| `ele stop-check`                                | Stop hook: the notes ask, the context size hint and a run coordinator's unarmed `wait`; `--replay` replays it, under [History](#history) |
| `ele checkpoint gate`, `ele checkpoint snapshot`, `ele checkpoint end` | Stop, UserPromptSubmit and SessionEnd hooks: the checkpoint gate |
| `ele edit-check`                                | PostToolBatch hook: formats and lints the batch's edited files and checks their Go declaration order and Markdown wrap, for an owner with `edit_checks` set |
| `ele subagent-model`                            | PreToolUse hook: an ele subagent's model from its `model_` option |
| `ele plan audit-gate`                           | PreToolUse hook: refuses a plan reviewer's launch where the review loop's previous pass ran no `ele:plan-audit` with `settled` |
| `ele run hook start`, `prompt`, `question`, `permission-request`, `permission`, `stop`, `end` | SessionStart, UserPromptSubmit, PreToolUse, PermissionRequest, Notification, Stop and SessionEnd hooks, in a run tab only: the run's ledger |
| `ele run hook bash`, `edit`                     | PreToolUse hooks, in a run tab only: the guard on its Bash calls and its file edits |
| `ele run report`                                | a run tab's session, before it stops               |
| `ele run commit`                                | `/ele:checkpoint` in a run tab: the item's one commit |
| `ele run tab`                                   | `/ele:plan`, `/ele:plan-audit` and `/ele:checkpoint`: whether the session is a run tab |
| `ele run aligned`                               | `/ele:plan-audit` in a read-only run tab: its verdict on each plan |
| `ele spec check`                                | `/ele:spec`, for both readiness levels; `/ele:super-agent`, with `--run`, before it starts or resumes a run |
| `ele run start`, `status`, `mode`, `wait`, `answer`, `digest`, `confirm`, `overturn`, `next`, `spawn`, `close`, `align`, `aligned` for `ruled`, `passed`, `queue`, `hold`, `release`, `action`, `abort`, `done` | `/ele:super-agent`, in the run's coordinator; each is under [Specs and runs](#specs-and-runs) |
| `ele checkpoint base`                           | `/ele:checkpoint` and `/ele:pr`                    |
| `ele checkpoint check`                          | `/ele:pr`, `/ele:wrap` and `/ele:write-report` |
| `ele checkpoint ci`, `close`, `commits`, `conventions`, `density`, `freeze`, `gate-run`, `hash`, `optout`, `record`, `regate`, `scope` | `/ele:checkpoint` |
| `ele checkpoint log`                            | `/ele:checkpoint` and `/ele:review`                |
| `ele checkpoint stats`                          | `/ele:checkpoint-stats`                            |
| `ele mutate`                                    | `/ele:checkpoint`: each new or changed test seen red |
| `ele ticket corpus`, `ele ticket ledger`        | `/ele:ticket-audit` and `/ele:plan-audit`          |
| `ele ticket claims`                             | `/ele:ticket-claims`                               |
| `ele mine`                                      | `/ele:mine`; `ele mine --report` reports what it stored |

```text
ele session-start [--no-sync]
ele stop-check
ele subagent-model
ele plan audit-gate
ele edit-check < <post-tool-batch-hook.json>
ele edit-check stats [--owner <name>] [--project <name>] [--since <YYYY-MM-DD|Nd>] [--until <YYYY-MM-DD|Nd>]
ele run hook bash < <pre-tool-use-hook.json>
ele run hook edit < <pre-tool-use-hook.json>
ele run hook end < <session-end-hook.json>
ele run hook permission < <notification-hook.json>
ele run hook permission-request < <permission-request-hook.json>
ele run hook prompt < <prompt-hook.json>
ele run hook question < <pre-tool-use-hook.json>
ele run hook start < <session-start-hook.json>
ele run hook stop < <stop-hook.json>
ele run report [--decision <text>]... [--keep <line>]... [--short] <summary>...
ele run commit --message <subject> -- <path>...
ele run tab
ele checkpoint base [<root>]
ele checkpoint check [<root>]
ele checkpoint ci [--refresh] [--store <file>] [<root>]
ele checkpoint cleared [--since <YYYY-MM-DD|Nd>] [--until <YYYY-MM-DD|Nd>] [--project <name>]
ele checkpoint close [<root>]
ele checkpoint commits <root> --subject <subject> [--split <glob=subject>...]
ele checkpoint conventions <root> -- <path>...
ele checkpoint density [--ref <ref>] [<root>]
ele checkpoint end < <session-end-hook.json>
ele checkpoint freeze <root> <dir> [--base <commit>] [--start] -- <path>...
ele checkpoint gate < <stop-hook.json>
ele checkpoint gate-run <root> <scratchpad> [--only <check[=packages]>... | --reads <path>...] [--plan <path>]...
ele checkpoint hash [<root>]
ele checkpoint log [<root>] < <record.json>
ele checkpoint optout <root> <glob>...
ele checkpoint record [<root>]
ele checkpoint regate <root> <scratchpad>
ele checkpoint scope <root> [--base <commit>]
ele checkpoint snapshot < <prompt-hook.json>
ele checkpoint stats [--since <YYYY-MM-DD|Nd>] [--until <YYYY-MM-DD|Nd>] [--project <name>] [--join session|time] [--no-sync] [--classes]
ele mutate --batch <file> [--timeout <duration>] [--log <file>] -- <test command>...
ele mutate --discard
ele mutate --file <path> --old <text> --new <text> --expect <test> [--test <path>]... [--timeout <duration>] [--log <file>] -- <test command>...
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
sync, which `--no-sync` skips. `stop-check` is the Stop hook's notes ask,
context size hint and a run coordinator's unarmed `wait`. `subagent-model` is
the PreToolUse hook before a subagent launch: for an `ele:` agent whose
`model_` option is set for the session's profile, it prints the launch's
input with that model, and nothing otherwise.
It sets a model only on a launch naming none, but for `ele:review-reader` only
on one naming a model, as `/ele:review`'s Conventions and Spec reviewers do;
its Bugs reviewer follows the session's model.

`plan audit-gate` is a second PreToolUse hook before a subagent launch. On an
`ele:plan-reviewer` launch whose brief names `reviewers/plan.md`, it reads the
session's transcript from its latest `/ele:plan` or `/ele:spec`, and refuses
the launch where the previous pass of plan reviewers has no `ele:plan-audit`
Skill call after it whose args start `drafts` and carry `settled`, the call
the [review loop](plans.md#the-review-loop)'s Audit step makes from pass 2.
A pass is one message's launches; a launch with no result naming its subagent,
refused or not yet run, is none. plan-audit's own subagents, whose briefs name
`reviewers/plan.md` from pass 2, are no pass, and a `general-purpose` stand-in
is not gated. `/ele:spec new`'s reviewers, briefed with `reviewers/spec.md`,
are never refused, since that loop runs no plan-audit. The refusal's reason
names the call, and says a call made moments ago may not be in the transcript
yet, so launching again passes. A hook that fails, or cannot read the
transcript in 3 seconds, lets the launch go ahead. omp has no such gate: its
spawn event carries neither the brief nor the transcript.

`edit-check` is the PostToolBatch hook. For each file an Edit or Write call of
the batch changed, in a repository whose owner has `edit_checks` set and whose
CI manifest is current and stored with the edit hook's forms, it runs the
manifest's edit entries over it. With `format`, a fixing entry rewrites the
files its suffixes take; its result is kept only where every hunk it changed
touches or adjoins a line changed since `HEAD`, or git lists the file as
untracked or added, and is otherwise put back, the file named where its diffs
ran; a run that fails or is stopped puts every file back. With `lint`, each file
and package entry runs with no fix, and the lines naming an edited file reach
the model as one `additionalContext`, cut at 9,500 UTF-16 units. Each check
stops at 5 seconds, and none runs past 10 seconds from the first's start.

With `ordering`, ele's own check, each edited Go file's top-level functions, a
type's methods, a struct's fields and an interface's methods are read with
`go/ast`, and a list that was in byte order in the file's `HEAD` version and is
not after the batch is hinted, naming the first element out of place. A list
`HEAD` lacks counts as ordered, so a new file's lists are checked whole; a list
already out of order at `HEAD`, a file that does not parse, a generated file
and an embedded field or interface are left alone. It is the early copy of a
rule the repository's own lint should hold where a team wants it, and runs only
where the manifest is current, as the other checks do. It runs inside ele
rather than as a command, so it has no 5-second limit of its own and stops,
cut short, at the call's 10 seconds.

With `wrap`, ele's own check, each edited `.md` file's width is taken from its
prose lines at `HEAD`: the longest once the longest tenth are set aside, the
cut, rounded up to a multiple of 10, so a cut of 80 stays 80. Front matter,
code blocks, headings, lines opening with `|`, `>` or `<` (tables, quotes and
HTML), HTML comments and link definitions are not prose. Where the cut is at
least 60 and the width at most 100, a prose line added or changed since `HEAD`
that runs past the width is hinted, unless it holds one unbreakable word, code
span or link; so is a ragged line, added or changed or the one before such a
line: at least 10 columns short of the cut, with the next line of its paragraph
starting with a word, code span or link that would fit within the cut. A line
ending in a hard break, or followed by a new list item, is not ragged. A file
`HEAD` lacks, a file of short lines that was never wrapped, a file wider than
100 and a long line already there at `HEAD` are left alone. Like `ordering`, it
runs inside ele and stops, cut short, at the call's 10 seconds.

A finding is hinted once to the session and once to each subagent, whose batch
carries the session's id with its own `agent_id`: its fingerprint, a hash of the
check, its message and the text of the line it names, never the line's number,
is held for its agent and file in the data directory's
`edit-check/<session>.json`, and leaves it only at a later batch of that agent
editing the file where its check ran to its end, its output was read and the
finding is gone. A file left unformatted is held the same way. A check that runs
over its own 5 seconds is not run again in the session; one cut short by the
call's 10 is run again at the next batch. `ele session-start` forgets the held
findings at a compaction and keeps the stopped checks, and a sync removes a
state file after 7 days.

Each batch past the option appends to `logs/edit-checks.jsonl`: a line per
repository with its session, root, project, owner, profile, edited files and how
it ended, and a line per finding hinted, repeated or cut from the hint, file
formatted, file left unformatted with its reason, and check left out, not
started, cut short, over its time, unread or failed, by fingerprint and with no
source text. A batch ends `hinted` where a line reached the model, `held` where
all it reported was repeated or cut from the hint, `clean` where every check
ran, was read and reported nothing, `untaken` where no check took its files,
`incomplete` where it reported nothing and some check was not read, and
`no-manifest`, `stale-manifest` or `no-state` where its checks never ran. A
batch stopped before any file is placed, `no-owner-map`, `unreadable-input` or
`run-tab`, is logged with no root under the working directory's owner, or with
none where no owner covers it or the owner map is unreadable, which `stats`
never shows. A `run-tab` line comes only from a hand-run `ele edit-check`,
since the plugin's entry skips a run tab.

With no owner opted in it leaves before reading its input, and in a run tab it
logs the batch and does nothing else; past its flags it exits 0 on any error of
its own, and the plugin's entry turns any other exit into 0, since as of
2026-12-16 (Claude Code 2.1.345) a PostToolBatch hook's exit 2 ends the turn.

`edit-check stats` reads that log for an owner, the working directory's unless
`--owner` names one, and for `--project` alone where given, from `--since` to
`--until`, every batch by default. Per repository it prints the batches by how
they ended, and per check the hints, those whose file a later batch of the
session edited, those still standing at the session's last such batch where the
check ran and was read, and their share, the hints whose file was never edited
again, findings held back as repeated, files formatted, files left unformatted
by reason, and checks left out, not started, cut short, over their time, unread
or failed. Batches stopped before any file was placed print under
`(stopped before any repository)`, and a range with no batch prints
`No edit-check batches logged in the range.`

The `run hook` commands are a run tab's hooks. The plugin starts none of them
unless `ELE_RUN` is set, and each exits 0 having done nothing where
`ELE_RUN_TAB` is unset, or the run or the tab is unknown.

Six keep the run's ledger for the tab `ELE_RUN_TAB` names. They also do
nothing where their input names no session, the run has ended, or the tab is
gone or closed, and all but `start` do nothing in a session other than the
one the tab is bound to, such as a nested session.

- `start` binds the tab to its first session, and after `/clear` to the
  session that follows the cleared one, each with its transcript path, which
  `wait` reads to tell a quiet turn from a stalled one. After `/clear` it
  waits up to 2 seconds for the cleared session's end to be recorded. It
  waits as long for a tab `ele run spawn` has not recorded yet
- `prompt` records the prompt, and prints each answer the tab has not been
  given as context for the prompt, marking it delivered. A tab that writes is
  given the same way each `misaligned` verdict that still stands on a plan in
  its checkout
- `question` records each question an `AskUserQuestion` call asks, with its
  header, its options and whether it lets the user pick several, and refuses
  the call, so no dialog opens in a tab: the coordinator asks the user. A
  question the tab already has unanswered is not recorded twice. A commit
  question must open `Commit <item>:` with the tab's item name alone, since
  `ele run commit` finds your yes by it: a call holding a question that opens
  `Commit` and a space but not `Commit <item>:` is refused with the opening
  to use, none of its questions recorded. Where the hook fails or times out
  the call is refused too
- `permission-request` records the tool call a permission dialog asks about,
  as the tool's name and its command, path or other main input, or its whole
  input as JSON where it has none, redacted and cut at 300 characters. It
  prints nothing, so the dialog is yours
- `permission` records that the tab waits on a permission prompt, as of
  2026-12-11 (Claude Code 2.1.332) 6 seconds after the dialog opens, with the
  call `permission-request` recorded
  in this turn, or Claude Code's message where none was. A dialog you answer
  sooner wakes no coordinator
- `stop` records the stop and the session's transcript path. Once for a tab,
  where the stop is not itself a continuation, the item has no report, the
  tab has no question awaiting an answer or its delivery, and no agent or
  command it started in the background is still running, it instead keeps
  the turn going with a line asking for a report or a question. A read-only
  tab owes no report: it is asked once, the same way, for the verdict it has
  not recorded on a plan it was opened for
- `end` records the tab's session cleared after `/clear`, and the tab gone
  with the reason after any other end

Two guard the tab's tool calls. They record nothing, judge every session in
the tab, a nested one too, and still judge once the tab is gone or closed or
the run has ended. Neither ever allows a call: what they pass is left to your
own permission rules. Where either fails or times out, the call does not run.

- `bash`, before a Bash call, refuses a git write, `rex`, `ele run mode` and
  a command matching one of the spec's `deny:` globs for the repository, in
  which `*` stands for any run of characters. A git write is any git command
  but `blame`, `cat-file`, `describe`, `diff`, `for-each-ref`, `grep`, `log`,
  `ls-files`, `merge-base`, `name-rev`, `rev-list`, `rev-parse`, `show`,
  `show-ref`, `status`, `branch` and `tag` listing, `stash list` and `stash
  show`, and `archive` to stdout; any of those given `-c` or an `--output`
  argument, `grep` opening files in a pager, and `archive` writing a file or
  reaching a remote, through `-o`, `--output`, `--remote` or `--exec`, an
  abbreviation or a cluster included. A `branch` or `tag` lists only with
  no flag outside its listing ones, such as `--list`, `--contains` and
  `--sort`, and a name beside them only with one that implies `--list`, so
  `git tag v1` and `git branch -a x` are writes; `--format`, `--sort`, and
  `branch`'s `--points-at` and `--forked`, given no `=`, take the next word
  as their value, so `git branch --format --list x` is one too. It also
  refuses any git command behind a variable assignment, as
  `GIT_EXTERNAL_DIFF=x git diff` or `LC_ALL=C git status`, an `export`,
  `declare`, `local`, `readonly` or `typeset` of a `GIT_` variable or
  `PAGER`, a `for` over one and a bare assignment to one, since such a
  variable can make a read run a command or write a file, and tells the tab
  to run git and ele without it; an `ele` command behind a `GIT_`, `PAGER`,
  `HOME` or `XDG_CONFIG_HOME` assignment is refused too, since ele runs git
  with the environment it gets, and an assignment before a wrapper or a
  shell's `-c` string counts for every command it runs. In a writing tab it
  lets `git restore` with no option but a `HEAD` source (`--source=HEAD`,
  `-s HEAD`) and at least one path, and `git checkout -- <paths>`, through,
  so a tab can undo its own edit; a path of `.`, `..`, `$PWD` or the
  checkout, one opening with `:` or holding a glob, a dropped substitution,
  and `git checkout` without `--` first or with `HEAD --`, stay refused. It
  reads the string
  handed to `sh`, `bash`, `zsh` or `dash` with `-c` among its options, the
  command under `env`, `command`, `exec`, `nice`, `nohup`, `stdbuf`, `time`,
  `timeout` and `xargs`, the command line in `env -S`, the command each
  `find -exec`, `-execdir`, `-ok` or `-okdir` runs, a command or process
  substitution, and each substitution in an unquoted heredoc's body. It
  reads a shell script too, judging each line of one it can parse: one a
  shell runs, as `sh x.sh`, one `source` or `.` names, and one run by path,
  as `./x.sh`, whose `#!` names a shell or that has none. A script the same
  command writes is refused: write it first, then run it. A missing script,
  one it cannot parse, and what it cannot read inside one, such as
  `gradlew`'s `eval`, pass. On a command line it refuses what it cannot read
  rather than prompting in a tab nobody may be watching: a command it cannot parse, an `eval`, and a shell or `node`,
  `perl`, `python` or `ruby` reading its commands on stdin, as `echo … | sh`
  or `python3 - <<'EOF'` does, each with a reason saying how to rewrite it:
  in a script file, with the Edit tool for an edit, as simpler commands
  where it does not parse, or written out in place of an `eval`
- In a read-only tab `bash` also refuses `ele run commit`, and a write it can
  place inside the tab's checkout: an output redirect, `rm`, `touch`, `mkdir`,
  `tee`, a `sed` that writes, a `mv` from or to it, and the destination of
  `cp`, the directory `-t` or `--target-directory` names included, a `tar`,
  `bsdtar` or `gtar` extract into it through `-C`, `--cd`, `--directory` or
  the directory it runs in, unless `-O` sends it to stdout, and a `tar -c`,
  `-r` or `-u` whose `-f` archive is in it. A path under `$PWD` or `$(pwd)`
  is placed in the directory the command runs in; one that starts with any
  other variable is not placed, and a write elsewhere passes
- `edit`, before an Edit, MultiEdit, NotebookEdit or Write, refuses a file
  inside a read-only tab's checkout, and nothing else

The guard reads the command line and the shell scripts it runs, no further:
an interpreter's inline code or script, a script after a `cd`, which it
looks for where the command started, an alias, a wrapper it does not list,
such as `sudo`, and a command or script whose name a variable supplies pass
unread. A push from
one of those fails on the git settings `ele run spawn` gives the tab, a
remote's `pushurl` included, unless the command unsets them first: the guard
and the settings stop a session that errs, not one set on pushing. A checkout
whose remote sets a `pushurl` needs git 2.46 or later, which can clear it for
the tab; under an older git no tab opens there, from `ele run spawn` or
`ele run align`.

A coordinator's own `ele run` commands are bookkeeping: none of them but
`overturn`, which writes a plan's inbox, raises the notes ask or the
checkpoint gate. While one of the run's tabs writes in the coordinator's
checkout, the gate holds the coordinator only to the files its own edits name.

`run report` is how a tab's session says what it did, before it stops: the
summary, each `--decision` it took and each `--keep` line worth a note, and
`--short` where its item stops short of done. `ele run wait` then tells the
coordinator. It is refused anywhere but in the session a live tab of a live
run is bound to.

`run commit` is how a tab's session commits its item, since nobody types a
commit in a tab. It makes one commit of the named paths as they stand, and
leaves out everything else that is staged. A named path git does not track
yet, and does not ignore, is added first, and unstaged again where the commit
fails, as on a hook. It pushes nothing. It is refused anywhere but in the
session a live tab is bound to. From there each refusal is recorded with its
reason for the run's coordinator, whose `wait` prints it as a `refused:`
line: for a read-only tab, and then, in this order:

- while the `run_commits` option is off; see
  [Options](data-and-privacy.md#options)
- for a message that is not a conventional commit subject, such as
  `feat(checkout): add the endpoint`
- for a path outside the tab's checkout, for a directory, and for a path
  whose bytes the checkpoint's record does not cover, so a change edited
  after its review is not committed. Before any path's coverage is read, a
  checkout holding more dirty files than the checkpoint's 200-path cap,
  other sessions' included, is refused with the count and the cap, since a
  checkpoint there covers nothing: bring it to 200 dirty files or fewer,
  then run the checkpoint again
- unless the tab's plan file is among the paths and, against the plan as
  last committed, ticks the tab's item and flips no other box. The commit of
  an `align-<n>` tab, whose item is in no plan, changes the plan and flips
  none. A change that flips no box, the plan file among the paths or not, is
  taken from a tab whose report is `--short`, leaving its item unticked, and
  from a tab whose item is already ticked, as for an alignment fix after its
  commit. A short commit does not close the tab: `wait` tells the
  coordinator, and `close` takes it
- for a tab that has not recorded its report with `ele run report`
- while the run's mode is `manual`, unless you said yes: a picker answer that
  is one of the commit question's own options starting `Commit`, to a
  question holding `[<qid>` of the tab's commit question and the item's name,
  in the transcript of a session the run lists as a coordinator, written at
  or after the tab's report and its last commit through `ele run commit`. An
  answer in your own words that starts `Commit` is not a yes, and neither is
  an answer recorded with `ele run answer` by itself
- under auto-pilot, for a change naming a control path, an agent's or CI's
  own configuration (a path with a `.claude`, `.claude-plugin`, `.github` or
  `.husky` component, a file under `.gitlab/ci/` ending `.yml`, or a file
  named `.gitlab-ci.yml`, `.mcp.json`, `.pre-commit-config.yaml`,
  `AGENTS.md`, `CLAUDE.md`, `CLAUDE.local.md`, `GNUmakefile`, `Makefile`,
  `Taskfile.yml`, `Taskfile.yaml`, `Taskfile.<name>.yml` or
  `Taskfile.<name>.yaml`, at any depth and in any letter case), unless you
  said yes as above
- under auto-pilot, for a tab that asked its commit question at or after its
  report and its last commit through `ele run commit`, unless you said yes
  as above

Under auto-pilot the yes is not needed for a commit that ticks the item, nor
for one short of done or after the item's tick. It is needed for work that
rests on evidence or a ruling only you give, such as a check you run or a gap
you accept: the tab asks for it in its commit question, and having asked, it
needs your yes. So does a change to a control path, which the tab asks about
before writing its tick or progress line; the refusal stops a tab that does
not. Where it is needed, it is read from the coordinator's transcript, a file
of yours that a session's shell can write to, so the check stops a session
that is mistaken, not one that forges an answer; a commit is local and can be
undone.

Before it commits, `run commit` records the commit it is about to make; where
it cannot, it refuses and commits nothing. Where git's commit lands but
recording it fails, the commit stands and the call exits 1 naming it; the next
`run status`, `wait` or other command that records commits gives it to the
tab, so the tab can still close. A
commit time git cannot read is recorded as the time of the call instead.

`run tab` prints the tab's assignment, `Run <id> tab <tab>: item <item> of
<plan path>; <mode>`, and exits 0. A read-only tab, one that changes nothing
in its checkout, prints the plan paths it was opened for, space-separated, in
the plan path's place, and `; read-only` after the mode. In any other session it
prints `ele: not a run tab` and exits 1: one with `ELE_RUN` or `ELE_RUN_TAB`
unset, an unknown or ended run, a tab that is not a live one of the run, or a
session the tab is not bound to.
`/ele:plan` and `/ele:checkpoint` read from the exit code whether they run in a
run tab.

Where a `checkpoint` command's `<root>` is optional, it defaults to the working
directory's repository. `base` prints the merge-base a branch checkpoint diffs
against. `check` exits 0 when every changed path is what a checkpoint
recorded, and 1 when anything changed since, none ran, nothing is changed, or
over 200 paths are changed, past the fingerprint's cap.

`scope` prints `check`'s line against `HEAD` with anything changed, then the
change list against `HEAD`, or against `--base` as a branch freeze takes it,
headed by its path and line counts: tracked and untracked paths, untracked ones
marked `?` and expanded to their files, a rename by both paths, ele's data
directory left off. Then the paths staged differently from the working tree, and
the renames. On a clean tree against `HEAD` it prints the commits ahead of the
upstream, else `origin/HEAD`, instead, and any path staged differently. With `--base` it prints
no coverage line, since a record never covers a branch review. It refuses
unmerged paths, exit 1, naming each, and a `--base` that is not a commit.

`freeze` writes each path's diff against `HEAD`, or `--base`, into `<dir>` with
a fingerprint, says how many dirty paths past 200 went unfingerprinted, and
opens or extends the session's run for two hours; `--start`, or a freeze two
hours after the last, restarts its clock. A freeze that starts a run keeps
copies of its paths for the session, which outlast `record` until `log` or
`close`; each later freeze in the run writes `checkpoint-<repo>.fixes.diff`,
what moved since those copies over the paths of both freezes, a path returned to
`HEAD` or deleted included, or, where nothing moved, says so and writes none.
Beside the fixes diff it prints `fixes: wording` or `fixes: behaviour` and
stores the kind with the moved paths: `wording` only where every moved path is
Markdown under `docs/` or `.documentation/`, or the root `README.md` or
`CONTRIBUTING.md`, none a symlink, and no `kind: plan` or `kind: spec` file
among them changed its front matter, a checkbox, an item's name, order or group,
a `###` group heading, a `blocked:` or `after:` line, a `## Plans` entry, an id,
a `plans:`, `deny:` or `blocks:` line, a Lockstep group or a line its parser
reports as malformed, beyond what this session's `ele plan tick`, `progress`,
`inbox` and `block` recorded since the copies were kept. A plan or spec added, deleted, renamed, left unparsable or with its
`kind:` removed or broken is `behaviour`. A `--base` freeze, or one past 200
dirty paths, keeps no copies and writes no fixes diff. It takes each path
literally, never as a glob, diffs its bytes, never a textconv, and refuses a
root that is not a repository, a `--base` that is not a commit, a path with no
change, an untracked path that is not a file, a directory or an untracked
symlink to one, an untracked path inside a nested
repository, a path inside `.git`, a path not relative to the root as git prints
it, one holding a newline, a repository with no commit yet, and a `<dir>`
holding another root's checkpoint files. A file git's attributes mark binary
still diffs as binary. A call missing its root, `<dir>`, `--base` commit or
paths prints the reason before the synopsis. `hash` prints the fingerprint of
the changed paths, a symlink hashed by its link text as git does, for comparing
with a freeze's.
`record` marks what the run froze as reviewed, as its last freeze saw it, and
ends the run, refusing when a frozen path moved since that freeze; it keeps
the previous record's other paths that are still dirty, each at the bytes that
were reviewed.
`close` ends it without a record, saying so when this session had no run
there. `log` appends a checkpoint's or review's record, read on stdin.
`cleared` lists what the gate keeps in `logs/gate-cleared.jsonl`: each line on
which a rule cleared every done phrase, in a reply it weighed and found no done
claim in, from `--since`, by default 30 days back from `--until` or from
today, to before `--until`, with its local time, project, session and the
causes that cleared it, the line redacted and cut to 300 characters.
`--project <name>` keeps one project's lines, and a range with none prints
`No cleared lines logged in the range.`
`optout` exempts paths matching each glob from the gate for the session,
refusing an absolute glob, one with a `.`, `..` or empty segment, one matching
any path such as `*` or `**`, and one matching over half the repository's
tracked and untracked paths.
Every freeze sweeps abandoned runs' files and copies, crashed records' tmp
files, and sessions' opt-outs, baselines and edited-path lists, once untouched
for 7 days; a record stays. `density` measures the comment share of the diff
since `--ref`. `gate`, `snapshot` and `end` read their hook's input on stdin,
and run by hand on a terminal they say so and exit 1, rather than wait. `end`
deletes the ending session's lists of edited paths, which keep its uncommitted
files out of other sessions' gates, except when it ended by `/clear` or
`/resume`, whose process carries on. `stats` reports what checkpoints
found from `--since`, by default 30 days back from `--until` or from today, to
before `--until`, then what
each cost: it syncs first, unless `--no-sync`, and joins each logged checkpoint
to the checkpoint run in the session index that logged it, by the session
`log` writes into the line, and by its repository and time where the line has
none, or for every line with `--join time`. By mode, it prints the medians of
the main thread's tool calls and of the main thread's and subagents' tokens,
with the share joined each way and the share not joined. `--project <name>`
keeps the lines of one project, its main repository's folder name; with none,
`stats` covers every project. `--classes` prints instead, over checkpoints
only and with no sync, the checkpoints by mode, the table placing a finding in
a class, and for each of format and wrap, lint and ordering, its findings by
stage, origin and mode; then the count in none and the count unplaced. A
finding is placed by its category, a gate finding by the `kind` `log` wrote
from the CI manifest, a plan-file check's in none; a gate finding with no
kind, logged before `log` wrote one or by an older skill, is unplaced.
`log` adds the date, `HEAD`, the repository, the session where the harness
names one and, for a checkpoint, the duration and, unless an older skill's
record sent its own, `mutations`: the counts `mutate` kept in every run of this
session, summed and then cleared, zeros where none ran. From version 4 it
writes onto each gate finding the `kind` its check has in the CI manifest, a
plan-file check's none; at any version it drops a `kind` the record sent. A
record carrying `version` is held to that version's rules, one above this ele's
refused with a line to upgrade; from version 1, a sent `mutations` is refused,
while `hand_mutations` keeps a count of mutations made by hand apart. From
version 2 a checkpoint names `rework`, whether it reviewed a change asked for
after the report of a checkpoint the session had just recorded; `regate`, each
re-gate round's check names; and, where the re-review ran, `rereview_files`,
the reviewer files it read. `stats` counts them over the lines that carry them,
with the duration of runs with a rework and without apart. From version 3 a
skipped re-review is refused where the run's last freeze found a path moved
since the reviewed freeze. A record with no `version` is an older skill's.

`mutate` breaks the code a test covers and reads what the tests make of it.
Each mutation, `--file`'s `--old` anchor replaced by `--new`, or each line of
`--batch`, a JSON object with `expect`, `file`, `new`, `old` and optionally
`name` and `test`, must name a file, an anchor and an expected test, all in one
repository, and each `--test` an existing test file. Holding a lock on that
repository for the life of the call, which the system releases when the call
ends, it runs the command after `--` once unmutated, refusing where that fails
or runs past `--timeout`, 10 minutes by default, and skipping it where every
mutation is credited. Then per mutation it writes the file's bytes to a
journal, then the mutation, runs the command with its output captured to
`--log`, kills the command's whole process group, restores the bytes and clears
the journal. It prints `red` with the failing line naming `--expect`, read from
Go's, vitest's, jest's, bun's, pytest's and cargo's output, each on its own
name separator; `green`; `other` where only another test failed; or
`inconclusive` for a build failure, a time-out, a failure it cannot read, or an
anchor that does not occur exactly once, a mutation it never writes. An
interrupt kills the command and restores the file. With this session's
checkpoint run open in the file's repository, each result goes into that run's
counts as it lands, every result in `run`, a red in `failed` and an
inconclusive in `inconclusive`; the counts outlast `record` and are cleared by
`log` or a freeze that starts a run. With none open it says the results are not
counted. A red counted in a run, given `--test`, is credited later in the
session: a later call with the same file, anchor, replacement, expected test
and test files prints `credited` without running it, counted in `credited` and
not in `run`, while the mutated file and each test file hash as they did then;
an edit to any of them runs it again. The credits outlast `record`, `log` and
the next run's start, until a freeze sweeps them a week after the last one was
added. A journal left by a killed call makes the next call restore the file
where it still holds the mutation, clear the journal where the file holds its
original bytes, and refuse where it was edited since, until `--discard`, run in
that repository, clears the journal; `checkpoint freeze` refuses while a
journal is there or a call holds the lock.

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
