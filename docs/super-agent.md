# Super-agent

`/ele:super-agent <spec>` runs the plans of a [spec](specs.md) for you. The
session you type it in becomes the run's coordinator. It opens one fresh Rex
tab for each plan item, each tab a Claude Code session that picks the item up
with `/ele:plan` in its plan's repository. Every question a tab asks, every
commit it wants to make and every push comes to you in the coordinator, so
you watch one session, not one for each repository.

```text
/ele:super-agent <spec> [auto]
```

It runs only when you type it.

## Three levels

- [`/ele:dev`](dev.md) is for a task one session finishes, with one
  done-when and no plan file
- [`/ele:plan`](plans.md) is for work in one repository that spans sessions:
  a plan file worked one item, or one group's batch, a session
- [`/ele:spec`](specs.md) and `/ele:super-agent` are for a programme: a spec
  that says what must be delivered and which plan delivers each part, and a
  run that works those plans in tabs. The plans are usually in several
  repositories, but one plan in one repository can have a spec too:
  [`/ele:spec adopt <plan>`](specs.md#writing-and-planning-one) writes it

Each level names the one above when the work outgrows it: `/ele:dev` stops a
task that needs a plan and points you at `/ele:plan new`, and `/ele:plan new`
asks, for work that spans repositories, whether you want `/ele:spec new`
instead.

## From a spec to a run

A run takes a spec that is ready to run: every plan it lists is started and
points back at it, as [`ele spec check --run`](specs.md#ready-to-run) checks.
`/ele:spec plans <spec>` gets a new spec there, and `/ele:spec adopt <plan>`
a programme already under way.

Type `/ele:super-agent <spec>` in a Claude Code session in Rex, in the
repository that holds the spec. The coordinator:

1. Runs `ele spec check --run <spec>`. A spec that is not ready stops it
   there: it names the problems, starts no run and opens no tab
2. Starts the run, or resumes the spec's live one
3. Opens a tab for the next free item of each plan, one tab writing in a
   repository at a time, so two repositories are worked side by side and two
   items of one repository in turn
4. Waits. It runs `ele run wait` in the background and ends its turn; the
   command exits when a tab has recorded something, which starts the
   coordinator's next turn
5. Acts on what was recorded: asks you a tab's question, proposes a tab's
   notes, opens the next tab, and goes back to waiting
6. Stops at each package's end for you to test it locally, where a plan's
   items are grouped: see [Packages](#packages)

A tab is closed once its item is reported and committed, without you asking.
The run's record is a ledger under ele's
[data directory](data-and-privacy.md#storage), written by the tabs' own
hooks. `ele run status` prints it at any time, from any terminal in the
repository, and `ele run status --tab <tab>` prints one tab's report and
questions whole. [The command reference](commands.md#specs-and-runs) has
every `ele run` command.

The coordinator survives `/clear`. The session that follows opens with the
run in its start block and tells you how to go on: type
`/ele:super-agent <spec>` there, since the skill runs only when you type it.
It resumes the run from its ledger, where the tabs' questions and your
answers are kept, and works each line `ele run status` lists under `Open:`,
what still waits on it.

Each line `ele run wait` prints has under it the message the coordinator
gives you and, where one acts on the line, the next `ele run` command, so
what to run is the binary's and what to ask you is the coordinator's. Where
the lines come with no message, the `ele` on your `PATH` is older than the
plugin: the coordinator says so and stops, and
[updating](../README.md#update) the binary first fixes it.

## What a tab does, and never does

A tab works one item, never a batch, as `/ele:plan` pickup works an item
anywhere, with these differences:

- It asks you nothing in its own window. A question it would ask is recorded
  for the coordinator and no dialog opens; the answer reaches the tab with
  its next prompt. Its window shows the hand-off as
  `PreToolUse:AskUserQuestion hook error: ele run: sent to the coordinator as
  q3…`: the label is Claude Code's, and the line means the question was
  delivered, not that it failed. It is not asked whether to start, since
  opening the tab was the start
- It reports before it commits: what it did, each decision it took, and each
  line worth keeping as a note. The coordinator proposes those lines to you
  as [notes](notes-and-recall.md); the tab is not asked for notes itself
- It commits only its own item, through `ele run commit`, after its
  checkpoint
- It never pushes. Its window is started with git settings under which every
  push fails, through a remote's `pushurl` too, and a guard on its shell
  commands refuses every other git write but a writing tab's restore of files
  it names, `rex`, `ele run mode` and each command the spec's `deny:` lines
  name for its repository. The guard reads
  the command line it is given and the shell scripts that line runs, so a
  git write or a denied command it can read inside one is refused too; a
  push from anything it does not read, such as a task target, fails on the
  git settings. A
  checkout whose remote sets a `pushurl` needs git 2.46 or later: under an
  older one no tab opens there
- It takes no second item. The next item gets a new tab, so each starts with
  a context that holds only its own work

At each boundary, every plan tied to the committing one, in its
repository, its lockstep group or a `blocked:` line either way, is re-read
against every commit no verdict on it answers for yet in a read-only tab, an alignment
pass, a plan whose items are all done included, before that plan's next item
starts. A boundary is a tick of an item another plan waits on, the last tick
of a group, which super-agent already runs as a package, or the run's end:
`ele run done` refuses until each commit has a pass. A plan the pass finds
misaligned gets its edits from a tab too; the coordinator tells you the
finding.

## Questions, commits and your yes

With auto-pilot off, which is how a run starts, every question a tab asks
comes to you in the coordinator's picker, marked with its id, plan and item,
with the options the tab gave.

A finished item comes as one question, `Commit <item>: …`, holding the tick,
the commit's subject and its paths. Pick `Commit` and the tab writes the
tick and makes the commit. You type no commit. An item short of done asks
the same question holding its progress line, and `Commit` commits the work
so far with the item left unticked; so does a change after the item's
tick, such as an alignment fix. On auto-pilot neither asks, as a finished
item does not.

Work that rests on something only you can give, a check you run such as
`task test` green or a ruling such as accepting a coverage gap, asks even on
auto-pilot, whether it ticks the item or not: the commit question says what
the work rests on, and your `Commit` counts for that item alone. An
acceptance you gave for one item is never taken for another. Where the tick
needs a reword of the item accepted, the same question shows the old text
beside the new, and the tab writes the reword only on `Commit`. The
coordinator never answers a commit question for you, and never sends you to a
tab's window to give evidence or a ruling.

A change to an agent's or CI's own configuration asks too, even on auto-pilot,
before the tab writes its tick or progress line: a path with a `.claude`,
`.claude-plugin`, `.github` or `.husky` folder or file in it, a `.yml` file
anywhere under a `.gitlab/ci` folder, or a file named `.gitlab-ci.yml`,
`.mcp.json`, `.pre-commit-config.yaml`, `AGENTS.md`, `CLAUDE.md`,
`CLAUDE.local.md`, `GNUmakefile`, `Makefile`, `Taskfile.yml`, `Taskfile.yaml`,
`Taskfile.<name>.yml` or `Taskfile.<name>.yaml`, in any folder and any letter
case. Such a change sets the rules the next change is held to, so auto-pilot
never commits it on its own.

Pick `Hold` and the tab writes a progress line and stops with nothing
committed. Answer in your own words and the tab does what you said; where
that leaves the commit open, it writes a progress line and stops the same
way. The item then waits on you: commit it yourself in that repository, or
go to the tab's window and carry on there. The run records your commit as
made outside `ele run commit` and closes no tab on it: the coordinator asks
whether it is the tab's item, and closes the tab on your yes. Until then no
other tab opens in that repository and the run cannot be ended. The
coordinator tells you once of a tab left like this, and again only when the
tab has reported, asked, taken an answer or an alignment finding, or been
refused a commit, however often you type in its window.

A commit a tab did not make never counts as its own. A rebase in a tab's
repository, or a commit another session makes there, is told to you as made
outside the run, and the tab stays open.

If your own commit does not carry the item's tick in the plan file, the item
stays open: the run opens a new tab on it, which finds the work already done
and asks you to commit the tick.

`ele run commit` checks your yes itself. It refuses unless
[`run_commits`](#letting-tabs-commit) is on, the message is a conventional
commit, the checkpoint's record covers the paths, the plan file ticks
exactly the tab's item, or nothing for an item short of done or already
ticked, the tab has reported, and, for any commit with auto-pilot off, or,
on auto-pilot, for a change to an agent's or CI's own configuration
or where the tab asked its commit question, the coordinator's own transcript
shows you picked `Commit` for that item in the picker. An answer the
coordinator only claims you gave is not enough.

That last check is best-effort. A transcript is a plain file of yours that a
session's shell can write, so the check stops a session that is mistaken,
not one set on forging your answer. A commit is local, and you can undo it.

## Auto-pilot

Auto-pilot is off until you switch it on, by typing one of these in the
coordinator:

```text
/ele:super-agent <spec> auto
auto-pilot on
```

With it on, the coordinator may answer a tab's question for you, and a tab
commits its item once its checkpoint passes, without the commit question,
whether the commit ticks the item, stops short of done or comes after the
item's tick, unless its work rests on evidence or a ruling only you give or
on a reword you must accept, or it changes an agent's or CI's own
configuration.

The coordinator answers only with the option the tab marked recommended, or
with another of the tab's options that a requirement or decision of the spec
settles, naming its id. `ele` refuses any other answer. And it answers only
inside these bounds; anything else still comes to you:

- never a push, a deploy, a tracker write, a change to live infrastructure
  or a change to a requirement
- never a commit question, nor a question asking for evidence, an acceptance
  or a ruling only you give, nor one asking whether a refused commit is
  settled, its options `Retry` and `Hold`
- not where the tab cannot prove its change or its gate cannot pass
- not a step outside the tab's item
- not a question ambiguous in a way that changes the result

`ele` checks the answer's form, the recommended option or a cited id, and
refuses a commit question, a question that lets you pick several and one
whose options are `Retry` and `Hold`. A permission prompt is answered only
in its tab's window, and a timeout, an error or silence records no answer.
The other bounds are the coordinator's to keep, since only reading the question tells them, which is
why each of its answers is provisional. The digest lists them: at each wake the coordinator shows
you the answers it gave, each with what settled it, and asks you to confirm
or overturn each, after a switch back to manual too. Tabs do not wait on the
digest. An answer you overturn
writes a dated line under `## Inbox` of the tab's plan, naming the commit
built on it, so the work is found again. A run cannot be ended while an
answer is neither confirmed nor overturned.

The grant has limits worth knowing:

- Your typed prompt can grant it only in the turn it starts. If something
  else starts a turn first, such as a tab's event arriving, the grant is
  refused and the coordinator tells you to type `auto-pilot on` again
- Once granted, it stays on until you switch it off. It is granted against
  the spec as it stands: once the spec file changes, the coordinator's
  answers are refused until you grant again, while a tab still commits its
  item without the commit question where auto-pilot lets it
- It is a best-effort check, like the commit's yes. ele reads the
  coordinator's transcript for a prompt you typed, and text sent into the
  coordinator's pane with `rex send` is recorded exactly as typed text. It
  stops a relayed message, a background task and a mistaken session from
  switching auto-pilot on, not a session set on doing so. A tab's guard
  refuses `rex`
- `ele run mode <run> manual` switches it off, from the coordinator or a
  terminal

## Packages

Where a plan's actions sit under `###` group headings, each
[group](plans.md#the-format) is a package: work you can test together on your
machine. The run takes a plan's items one group at a time, in file order, and
starts no later group while an item of an earlier one is open, even a held
one. Once every item of a group but the closing action is done, and the run
committed one of them, no tab opens in any plan until you pass it, so the live
tabs finish and nothing moves while you test. A group finished before the run
started owes no pass, and nor does a one-item group with no test steps, as a
group holding only the walk of the group before it on staging and production
is. That walk's tab opens once the group before it has passed and its push
questions are asked; you deploy, the run recording it as a `deploy` action,
and the walk item's tick on your evidence is its pass. Every plan a run takes
has its open work under groups, as [the plan format](plans.md#the-format)
says.

When the last tab has finished, the coordinator asks about the queue, then
shows the package's test steps, the lines under its `###` heading before its
first item, and asks whether it passed. On `Passed` it records your pass with
`ele run passed` and the run goes on. On `Not yet` it records nothing: tell it
what failed, and it adds the fix as an item of the group, which the run then
takes up; until then nothing moves. An item added to a passed group, or one
committed again after the pass, owes a new pass.

## The queue and holds

Tabs commit and nobody pushes but you. `ele run queue` prints, for each
repository a tab has written in, the commits its branch has that its
upstream lacks, and how many of them a push may carry: those before the
first commit that is held or belongs to a `## Lockstep` group of the spec
that is not ready. A commit no tab of the run made is marked `foreign`, and
named again when a push would carry it.

Commits batch in the queue: the coordinator tells you each one landed and
asks nothing about pushing until you ask for the queue, or what is waiting,
or, once, as the last tab of a package or of the run ends. Then, where a
repository has commits that may be pushed, it asks you whether it is safe,
once for the commits of a `## Lockstep` group that sit in several
repositories. Only on your yes does it show the push command, which carries
those commits and no more, for you to run:

```text
git -C <checkout> push <remote> <last pushable commit>:<upstream branch>
```

Tell the coordinator to hold a commit, with your reason, and nothing from
that commit on is offered until you tell it to release it. A step only you
can take, a deploy, a message to send or an approval to get, is kept as an
action, listed by `ele run status` and `ele run queue` until you say it is
done. The coordinator asks before a deploy as it asks before a push, and
never runs one.

## The launcher

A tab's session is started by the run's launcher, `claude` unless the run
was started with another:

```text
ele run start [--launcher <command>] [--plugin-dir <dir>] <spec>
```

Rex starts a tab from your login shell's environment, not the coordinator's.
So a profile the coordinator has from `CLAUDE_CONFIG_DIR` does not follow
into a tab: with the default launcher the tab runs on your login shell's
profile, and its account. Where the coordinator's `CLAUDE_CONFIG_DIR` is
set, `/ele:super-agent` asks you which command starts a tab before it starts
the run, offering `env CLAUDE_CONFIG_DIR=<dir> claude`, the coordinator's
own profile, and `ele run start` refuses a new run there that names no
`--launcher`.

A launcher is one command and its arguments, with no quoting, no variable,
no `~` and no glob, because no shell reads it: write a directory out in
full, and use a wrapper script for an argument that holds a space. It
belongs to the run: every tab of the run starts with it, and a resumed run
keeps the one it was started with.

Run the coordinator and its tabs on one Claude profile. As of 2026-12-17
(Claude Code 2.1.345), a session finds other sessions only on its own
`CLAUDE_CONFIG_DIR`, so a coordinator on another profile could ring no tab.
`ele run start` refuses that resume once a tab has started and, where the
tabs share one
profile, names the command to start the coordinator with, such as
`env CLAUDE_CONFIG_DIR=<dir> claude`. `ele run spawn` and `ele run align`
refuse to open a tab where the launcher names another profile than the
coordinator's, as `env CLAUDE_CONFIG_DIR=<dir> claude` does, or a started tab
runs on another, naming, where they can, the command to start the coordinator
with. A launcher naming no profile, such as plain `claude` or a wrapper, or
one setting a relative directory, is not checked until a tab has started.

A tab starts on the launcher's model unless you set
[`run_tab_model`](data-and-privacy.md#options), which ele passes to each
tab's launcher as `--model`, alignment tabs included. In a terminal:

```text
ele config set --profile <name> run_tab_model opus
```

It takes one of Claude Code's aliases, is read in the coordinator's profile
each time a tab opens, and gives way to a launcher that carries its own
`--model`. Where your launcher points a tab at another profile, set it in the
coordinator's.

## Letting tabs commit

`ele run commit` refuses until you turn the `run_commits`
[option](data-and-privacy.md#options) on, in a terminal:

```sh
ele config set run_commits true
```

It is your setting, and it is not a security boundary: `ele config set`
refuses only inside a coding session, and a session that drives Rex can run
it in a shell tab. What it records is that you mean tabs to commit on this
machine.

The option can be set for one [owner](owners.md) with `--owner <name>`, and
a tab reads it for the owner of the repository it works in. So where a
spec's plans sit under several owners, a tab commits only where its own
repository's owner has it on.

If your own rules tell the model that only you commit, add the exception
yourself; ele reads no rules file. Each time auto-pilot is granted, `ele`
prints this wording:

```text
For your own Git rule, if you want run tabs to commit: "Exception: in an ele run tab, where ELE_RUN is set, you may commit with ele run commit and nothing else. It refuses unless the change's checkpoint covers it, the message is a conventional commit, the plan ticks exactly the tab's item, or nothing where the item stops short or is already ticked, or the tab is an align-<n> one editing the plan, and I said yes in the coordinator or auto-pilot is on. Every other git write stays mine."
```

## What a run needs

- The coordinator is a Claude Code session in Rex, and so is every tab. Under
  omp `ele run spawn` refuses: a tab's commit reads your yes from Claude
  Code's picker record, and omp has no way to start a turn in a Claude Code
  tab. Tabs that run omp are not built
- `rex` on your `PATH`, or in the directory `REX_BIN_DIR` names
- Each plan started in its own repository, with its `programme:` line
- [`run_commits`](#letting-tabs-commit) on, for the owner of each repository
  the spec's plans are in. Where it is off no tab there can commit, and
  every item ends reported and held, as after a `Hold`. The coordinator reads
  the option for each owner before it opens a tab, and asks you before going
  on without it

## When something waits on you

- **A permission prompt in a tab.** No session may answer it. The
  coordinator tells you which tab waits, by the name of its window, and the
  tool call it waits on, such as `Bash: git push origin main`; answer it in
  that tab. A prompt you answer within 6 seconds of it opening, as of
  2026-12-11 (Claude Code 2.1.332), is not passed on
- **A tab that is gone.** Its window was closed or its session ended. The
  coordinator tells you what the ledger shows and asks whether to open its
  item again. Tell it to leave the item and it opens nothing for that plan
  until you resume the run with `/ele:super-agent <spec>`. Where changed
  files are left, see **Changed files where a tab ended**, below
- **A tab whose commit was refused.** The coordinator tells you why
  `ele run commit` refused. The tab fixes what it can and commits again,
  asks its commit question again where your yes is what is missing, or asks
  you a question naming the refusal, with `Retry` and `Hold`; you do not
  need its window
- **A tab that reported and did not commit.** You held its commit, its
  `ele run commit` was refused and it stopped there, or the only commit in
  its repository since is one made outside the run; the coordinator tells
  you which. Commit the item yourself in that repository, carry on in the
  tab, or, where a commit made outside is its item, have the coordinator
  close it
- **A tab that committed short of done.** The tab reported how far it got
  and, on your yes, which auto-pilot does not skip here, committed that
  work with the item left unticked. The
  coordinator tells you what is left and asks whether to close the tab and
  leave the item for now, or go on in it. Once you go on, the tab is at work
  again: while an agent or command it started since is still running, such
  as a poll of a deploy, it shows as `working (its own launch out)`, not
  idle
- **Changed files where a tab ended.** After a tab that is gone, committed
  short of done, or reported and never committed, no new tab opens in that
  repository while it has changed files the tab may have left. The
  coordinator shows you the changed files and asks once which the tab left.
  Say none, as for drafts another session is still writing there, and the
  next tab opens with every file as it is, however that session goes on.
  Name some, and it opens once you have committed or discarded those
- **A finished tab whose window would not close.** The tab is recorded
  closed already; the coordinator gives you Rex's error and the window's
  name. Close the window yourself
- **A tab that never started, or went quiet.** The coordinator hears of a
  tab that has not started within 2 minutes or has recorded nothing, its
  transcript not growing either, for 15, and no command of its own revives
  one. A tab stopped beside a command it started that never ends, such as a
  dev server, lands here too. Where it reported and the only commit since is
  one made outside the run, the coordinator asks whether that commit is its
  item and closes the tab on your yes. Where it committed short of done and
  you sent it on, the coordinator asks again whether to close it and leave
  the item. Look at the tab's window, which carries the name the coordinator
  gives you. A trust or login dialog there is yours to answer, and the tab
  then starts. Closing the window of a tab that had started records it gone,
  and its item can be opened again. A tab that never started is not recorded
  gone when you close its window: it leaves the run only through
  `ele run abort`, and a new `/ele:super-agent <spec>` then starts from the
  items the plans have ticked
- **An answer a tab was not given.** After 5 minutes the coordinator sends
  the tab its prompt once more and tells you, naming the tab's window. It is
  told of this once for each answer, so look at the tab if it stays quiet
- **A pass opens for a finished plan.** Every plan tied to the committing
  one is due an alignment pass at each boundary, one with nothing left to
  do included.
  The pass is read-only and closes by itself
- **A tab's first git command fails, in every tab.** The settings that stop
  a push end in a variable with an empty value. If Rex drops it, git refuses
  every command in the tab, reads included: end the run with `ele run abort`
  and report it
- **After `ele run abort`.** It marks every tab gone and ends the run, and
  closes no window. A session left open in one still has its git writes,
  `rex` and the spec's denied commands refused: close the window
- **A plan you close mid-run.** A plan closed with `ele plan done` and every
  named item done reads as delivered, and the run goes on with the others.
  One closed with a named item undone stops the spec being ready to run, and
  no further tab opens
- **A run with no coordinator.** `ele run status`, `ele run queue`,
  `ele run abort` and `ele run done` work from a terminal in the repository
  the run was started from
