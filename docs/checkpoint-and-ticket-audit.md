# Checkpoint and ticket-audit

## Checkpoint

The session that wrote a change knows what every line was meant to do, so it
reads its own diff as confirmation. `/ele:checkpoint` hands the change to
reviewers in subagents that have seen only a brief, before the work is reported
done or committed.

Ask for one, or let Claude run it before saying the work is done. A run:

1. **Scopes** the change: uncommitted work by default, only what changed since
   a checkpoint reviewed part of it, or the whole branch when you
   ask
2. **Reviews** it. A small change to tracked files in one repository, up to 40
   changed lines or 100 in Markdown or text, gets one reviewer. Any other change
   gets a bugs reviewer and a conventions and prose reviewer in parallel, as
   does one in a repository with over 200 dirty paths, past what the checkpoint
   can fingerprint, and its fixes are always re-reviewed. When the brief quotes
   a plan item, a ticket, or a done-when you confirmed in the session with the
   task and the chosen design, a spec reviewer checks the change against what it asked for. From
   `/ele:dev`, the brief quotes its mini plan, and each of your answers there
   gets its own verdict
3. **Verifies** each finding against the code before fixing it, and breaks the
   code each new or changed test covers to watch the test fail. `ele mutate`
   makes each break: it runs the tests unmutated first, restores the file
   whatever the result, and counts only a failure of the test named as red,
   telling a build failure, a time-out or another test's failure apart. A red
   given its test files is credited later in the session, not rerun, while
   each call names the same test files and neither they nor the mutated file
   change. The log's `mutations` come from the run; mutations made by hand
   are counted apart
4. **Runs the project's checks**, the ones its CI runs, beside the reviews.
   The first checkpoint in a repository reads its CI config and stores the
   check list with `ele checkpoint ci`; later ones read the list back until a
   CI or task file changes. Beside the checks, the list holds the commands
   ele's edit-time checks, which the `edit_checks` option turns on, run on
   edited files, each one form: a fixing form that rewrites the files given, a
   file form that checks them, or a package form that checks their packages,
   with the file suffixes it takes and, for a fixing form, the exit statuses
   that mean it ran. A list stored without the forms number saying it was
   derived with them is printed as unused by those checks, and
   `ele checkpoint ci` asks for it to be derived again where the repository's
   owner has `edit_checks` set. `ele checkpoint gate-run` runs the CI checks,
   each with its own pass or fail in the log, so one failed check is never
   hidden behind a
   later passing one. Fixes start without waiting for that run to end, and afterwards only the
   checks that read a file the fixes or mutations touched run again, past any
   test cache, with any the first run never reached: `ele checkpoint regate`
   works out which, a Go file through its package and every package depending
   on it. A fix to Go comments alone reruns no test that compiles or runs the
   code, unless the compiler or
   test runner reads the comment, as it does `//go:build` or an example's
   `// Output:`; a comment in another language counts as code. A fix
   to a file that
   decides what the build or the checks do, such as `go.mod`, CI config or a
   task file, runs them all again. A red test is fixed in the code, never
   changed to pass; what a test asserts changes only for a behaviour change the
   work sets out to make, and the report names it
5. **Re-reviews** the fixes from a diff of what moved since the review, a file
   a fix returned to `HEAD` or deleted included, and proposes a plan tick or
   progress line. Changes you ask for after the report are a rework: a new
   checkpoint whose reviewers read only what moved since the one before
6. **Reports** each reviewer's findings, fixed, refuted or left, and prints the
   commit commands for you to run, from
   [`ele checkpoint commits`](commands.md#used-by-the-skills-and-hooks): the
   change's paths still uncommitted, each in one commit and a
   rename by both names, split by glob where the change splits cleanly. It
   never commits. At or past
   [`compact_hint_at`](handoffs-and-reminders.md#when-to-hand-off), its last
   line proposes `/clear` once you commit, with `/ele:handoff` first only
   where the change leaves work no plan line carries

In a run tab, a session a [run](commands.md#specs-and-runs) opened for one
plan item, the checkpoint prints no commit command: it records the item's
report, and sends the tick and the commit up as one question for the run's
coordinator to ask you. On your yes the tab writes the tick and commits the
item itself, with
[`ele run commit`](commands.md#used-by-the-skills-and-hooks). Under auto-pilot
it asks no commit question: it reports, writes the tick, or the progress line
of an item short of done, and commits, unless the work rests on evidence or a
ruling only you give or on a reword you must accept, or the change names an
agent's or CI's own configuration, such as `CLAUDE.md` or a `.github`
workflow, which it asks about before writing the tick or progress line.

The conventions reviewer reads your `CLAUDE.md`, under `$CLAUDE_CONFIG_DIR` or
`~/.claude`, and the repository's.
[`ele checkpoint conventions`](commands.md#used-by-the-skills-and-hooks) lists
them: your `CLAUDE.md` and the files it imports, each `CLAUDE.md` and
`AGENTS.md` from the repository root down to each changed file's directory with
their imports, and the linter, formatter and `.editorconfig` files it knows by
name. The checkpoint adds what those files point to in prose, such as a style
guide. When the change holds a skill, an agent file, a slash command, a
reference file a skill points at, a `CLAUDE.md` or an `AGENTS.md`, it also
reads ele's guide to writing for agents,
`plugin/reference/writing-for-agents.md`, and reports what breaks it as
possible findings, each naming its evidence, its reviewer opening its findings
by naming the file as read.

The same reviewer flags code smells in the change as possible findings, each
naming the evidence it points at, such as feature envy with the fields it
reaches for, a data clump with each place it travels, or a mysterious name
with what it holds. A smell your convention files endorse is dropped, and
`/ele:review` leaves smells out.

### The Stop hook gate

When a turn changed files and claims the work is done, but no checkpoint was
reported, ele's Stop hook keeps the turn going once and points Claude at
`/ele:checkpoint`. A checkpoint run still open, a turn that ran the checkpoint
skill, or a reply naming both a quality and a prose pass also lets the turn
end. It goes out the same way as the notes ask, which your terminal shows as
`Stop hook feedback:`, not as a hook error. The block names the reply line it
read as the done claim on a `Claim:` line, so a block that looks wrong shows
which words drew it.
Mid-task work, an investigation or a turn waiting on you is not a checkpoint,
and Claude says so rather than running one.

The gate weighs only what the turn itself wrote, so another session editing
the same checkout does not block a turn that edited files. A turn that edited files is judged on
those files alone, and passes once a checkpoint has recorded them as they
stand. A turn that edited nothing is judged on everything that moved only when
it ran a Bash command that may write, except in a run's coordinator while one
of its tabs writes in the same checkout: what moved there is the tab's. Judged
on everything that moved, a turn still leaves out files another open session
edited through its edit tools: each session keeps a list of those until it
ends. What can still block it includes another session's Bash or subagent
writes, a file another session first edited in a turn still running, or whose
edit fell out of its transcript's last 400 lines before that session's next
stop, files of a session with the gate off, and an ended session's uncommitted
files. The gate never weighs ele's own data directory, even when `ELE_HOME`
puts it inside the checkout. Offering a commit counts as saying the work is
done, `git -C <dir> commit` included, unless the commit is offered for later,
as in "once the suite passes, you can commit". So does a one-word "Done." or
"Fixed.". "Now done; two are left" reports progress, not done work. Done words
that claim nothing draw no block: "it isn't ready to commit", "an item which
is now done", "tell me when that's done", "how far its data is complete", or
done words in double quotes or inline backticks. "That's now done" still
blocks, since it reads the same as "the parser step is now done". The other
way, a real claim with "before", "when", "which" or "how" in its own clause
can pass: "the fix you asked for before lunch is complete" reads the same as
"once the work is done". So that such a pass can be found, a reply the gate
weighs and finds no done claim in leaves each line it cleared in
`logs/gate-cleared.jsonl` in the [data directory](data-and-privacy.md#storage),
with the causes that cleared it, redacted and cut to 300 characters;
`ele checkpoint cleared` lists the last 30 days. A reply holding a done claim
that the gate lets end, because the checkpoint skill ran or the reply names both
a quality and a prose pass, leaves none, and so does a turn that changed no
files or that a checkpoint already covers, which is never weighed.

When you say a change needs no checkpoint, Claude exempts its paths for the
session with `ele checkpoint optout`. To turn the gate off entirely, in a
terminal outside Claude Code, since `config set` refuses inside a session:

```sh
ele config set checkpoint_gate false
```

### What checkpoints found

Each run is logged to `logs/checkpoints.jsonl` in the
[data directory](data-and-privacy.md#storage), next to the ticket-audit ledger.
The copies of reviewed files stay under `~/.claude/cache/`, whatever
`CLAUDE_CONFIG_DIR` says.
`/ele:checkpoint-stats [YYYY-MM-DD|Nd]` reports from it: which reviewer found
what, how much was refuted, what the re-review and the checks caught, which
checks each re-gate reran and which reviewer files the re-review read, how long
runs took, those with a rework apart, and what each cost by mode: the main
thread's tool calls and the main thread's and subagents' tokens, from the
checkpoint run in your sessions that logged it, found by the session each line
records, or by repository and time for a line from before ele recorded one.
Use it to tune the skill, not to judge the code. `ele checkpoint stats
--project <name>` keeps one project's runs, and `--classes` counts instead the
findings an edit-time check could catch, format and wrap, lint and ordering,
by stage, origin and mode, to compare a window before `edit_checks` with one
after; [commands](commands.md) says how a finding is placed. A run over a
repository under `$TMPDIR`, `/tmp` or `/private/tmp`, such as a test fixture
in a session scratchpad, is logged but left out of the report, which says how
many it left out, only that project's under `--project`. A log line that
stats cannot read, or one missing a field the report reads, is skipped, and
counted over the whole log whatever the window or project. Reviews of a merge
request or branch are logged there too and reported in a section of their own,
with how often you skipped what the reviewers found and how many anchored
comments each forge kept, moved, refused or gave no position back for. A review
logged again after a later finding is counted once, from the later line.

Checkpoints from before the log started are counted by `/ele:mine` and
`ele mine --report` instead, and a report of either can help tune the shipped
reviewers if you share it; see [Improving ele](improving-ele.md).

## Ticket-audit

`/ele:ticket-audit` audits a tracker's ticket map, a parent ticket and its
children on GitHub or GitLab, against the code and against itself:

- premises the code no longer bears out
- tickets that contradict each other
- something one ticket produces that nothing reads, or reads that nothing
  produces
- blockers on closed or missing tickets, and cycles
- decisions recorded in two places, or in a comment while the body still asks
- status claims the open tickets contradict, and a map granting itself licence
  to act

It needs `gh` or `glab`, logged in, and `jq` for GitLab. Run it before picking
up a ticket or closing a map. It drafts every tracker change and hands it to you
to run: nothing is written to the tracker by the audit itself.

Each check above runs in an explorer subagent of its own, so your session
holds each check's findings rather than every ticket and file it opened. Where
ele's agents are not listed, as in a session started before a plugin update,
the audit launches `general-purpose` with the same brief at the explorer's
effort, medium.

Every question it asks you, the scope to approve, whether a repository's clone
is current, a ruling to confirm, is a picker with its recommended answer first.
Until your next typed message, its questions raise no
[notes ask](notes-and-recall.md) of their own.

Your rulings on its findings go in a ledger, `logs/ticket-audits.jsonl` in the
data directory.
A later audit of the same map raises a ruled finding again with your ruling
beside it, and says whether the ticket's text changed since. A plan item's
rulings are keyed on its repository's origin, so a worktree or another clone
of it sees them too; rulings recorded under the folder's name before then
still show, and move to the new key at the next record.

For ele plans, use [`/ele:plan-audit`](plans.md#auditing-plans), which runs the
same methods over plans.

### Ticket claims

`/ele:ticket-claims` is for a GitHub tracker that labels its parent tickets
`wayfinder:map` and its work tickets `wayfinder:task`; on a tracker without those
labels it finds nothing. Of the first 500 open tickets, or the ones you number,
it flags a map granting itself execution and a task naming a source path. It
warns when the list reaches 500, and names each numbered ticket that is not
open or could not be read, rather than leave it out unsaid. Each flag is a judgement for you
to confirm, not a defect.
