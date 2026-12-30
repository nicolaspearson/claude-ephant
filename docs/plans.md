# Plans

A plan is a fixed list of work, done one item, or one group's batch, a session,
with ele carrying your place across `/clear`. It is a Markdown file in the
repository it changes, under `.documentation/plans/`, so it is reviewed and
versioned with the code. The file is the list and its checkboxes are the
state: ele stores only which plans are active, and, once one closes, its item
names and which were ticked.

A plan is not a tracker. It has no assignees, and ele writes no tickets.

## Starting one

`/ele:plan new <name>` writes a plan with you. Claude first reads the
repository's accepted ADRs, which settle what they decide, and has up to three
`ele:explorer` agents look up the facts each question rests on, in the code
and in earlier sessions, however small the repository. It then asks what the
conversation has not settled, in rounds, each question a picker with its
recommended answer as the first option, so accepting it takes one choice, not
typed words. Before a design question that is hard to reverse, surprising
without context and the result of a real trade-off, two `ele:architect` agents
each design it under a different constraint, dropping any module, type,
interface or seam the deletion test finds only a pass-through, and you pick one
of their designs or another answer; each design not chosen goes in the plan as
a `rejected:` line. It writes the file, with what the plan must deliver as
`## Requirements` in your words, then runs the review loop, and on your
approval starts the plan.

For work that spans repositories it first names the level above,
[`/ele:spec new <name>`](specs.md#writing-and-planning-one), and asks whether
you want a plan here all the same: a spec says which plan in which
repository delivers each part, and [`/ele:super-agent`](super-agent.md) can
then run those plans together.

`/ele:plan convert <spec>` turns a spec's open items into plans: it checks each
item against the code, drafts plans grouped by what ships together, runs the
review loop over the drafts and proposes them. Its check of the items, and the
facts its questions rest on, also come from `ele:explorer` agents. It asks the
items' design questions in rounds before drafting, and they get
`ele:architect` designs as `new`'s do. A design question raised once a draft
exists, by the review loop or by `convert`'s re-audit after you change a draft,
is asked without architects.

### The review loop

Before you are asked to approve a draft, it goes through 2 or 3 passes. Each
pass audits the drafts with `/ele:plan-audit drafts` and has a fresh
`ele:plan-reviewer` agent review each one (see
[Auditing plans](#auditing-plans)). Every finding gets an id, such as `A1.2`
from the audit or `R2.1` from a reviewer, and a verdict before anything is
edited:

- `fixed`, with the revision that fixes it
- `refuted`, with the evidence that it is wrong
- `deliberate`, with why the plan keeps it
- `open`, a question for you

From pass 2, the audit and each reviewer get the earlier findings with their
levels and verdicts, and raise one again only with new evidence. A finding
against a requirement is always `open`: the loop never edits your requirements.

From pass 2, a hook holds each pass to its audit. In Claude Code,
`ele plan audit-gate` refuses a pass's plan reviewers when the previous pass
has no `ele:plan-audit` Skill call as `drafts … settled …` after it, and the
session runs the audit and launches them again; see
[Used by the skills and hooks](commands.md#used-by-the-skills-and-hooks).

After passes 1 and 2, the loop asks you each open blocker or major straight
away, showing that pass's findings and a diff of each draft from its first
version, so the next pass reviews your answer. Each answer is recorded as
the finding's latest verdict: `fixed` where it changed the draft,
`deliberate` where you kept the text. One you leave unanswered is
`deferred` and comes back at the end. The loop stops after pass 2 if no
blocker or major is still open and pass 2 neither made a fix for one nor
applied an answer that changed the draft; otherwise, so that change is itself
reviewed, it runs a third and last pass. A deferred finding does not keep
it running. Its last questions then show you every finding with its id,
level and latest verdict, minors listed without blocking, and a diff of each
draft from its first version, and ask you the deferred ones, the open
minors and whatever pass 3 left open.

Each diff sits in the question itself: every changed part of the draft since
its first version, with unchanged lines cut to `...`, then the path of the
whole diff, never the path or a summary alone.

To adopt a plan you wrote yourself:

```sh
ele plan start .documentation/plans/<name>.md
```

It refuses a file without `kind: plan` in its front matter and a checkbox under
`## Actions`, and an item name another active or closed plan holds. It starts
the plan but names what it could not check for that clash: an active plan
missing from the checkout, unreadable or not parsing, and a closed plan with no
readable record of its names, which `ele plan done <id>` stores from its file or
last commit.

## The format

```markdown
---
kind: plan
created: 2026-10-23
---

# Faster sync

## Why

## Requirements

1. A sync of 1,000 transcripts finishes in under 10 seconds

## Context

## Decisions

## Actions

### Index writes

Sync 1,000 transcripts with `time ele sync` and check it reports each one.

- [ ] batch-writes: Write index rows in one transaction per file
  - done when a sync of 1,000 transcripts takes under 10 seconds
- [ ] drop-rescans: Skip files whose size has not changed
  - blocked: batch-writes
  - done when …

### Close

- [ ] Fold each Decision through `/ele:plan-audit close .documentation/plans/faster-sync.md`, propose each out-of-scope line as a `decision` through `/ele:remember`, run `ele plan done .documentation/plans/faster-sync.md`, and delete this plan

## Inbox

## Out of scope
```

- **Front matter** holds `kind: plan`, `created`, `spec` when the plan
  implements a spec in the same repository, and `programme: <project>:<path>`
  when it delivers part of a [cross-repository spec](specs.md), naming that
  spec's repository folder and its path there. An unknown key, a `created`
  that is not `YYYY-MM-DD`, or a `programme` that is not `<project>:<path>`,
  is ignored and drawn as an `ele plan check` warning naming its line, so one
  typo hides no item
- **`## Requirements`**, optional, lists what the plan must deliver, numbered,
  in your words; the review loop checks the items against it and never edits
  it
- **`## Context`** holds dated facts; one not checked against the code says
  "not checked". A **Decision** that is architectural, meaning hard to
  reverse, surprising without context and the result of a real trade-off, all
  three, lists each option it turned down as `rejected: <option>, because …`
- **Items** are `- [ ]` lines with an indented body. Each but the last leads
  with a short kebab-case name, written once and never changed, and carries a
  `done when` line saying what will be observable once it is done
- **Groups** gather items worked together: a `###` heading inside
  `## Actions` starts one, holding the items under it down to the next `###`
  or `##` heading, a deeper heading starting none. `ele plan show` follows the
  next item with each item of its group not yet done, in file order, a held
  one with what holds it and the closing action marked as waiting until
  every other action is done. Once a plan has a group, `ele plan check` warns
  on an action under no group heading and on a group whose heading comes again
  after another group; the closing action sits in the last group. A group's
  test steps go between its heading and its first item: how to try its work
  locally. A [run](super-agent.md#packages) treats each group as a package,
  stops once the run has finished one, and shows you these steps before asking
  whether it passed; a group's last tick is also an alignment boundary, where
  the plans tied to this one are re-read against the commits no verdict on
  them answers for yet. `ele plan check` warns on a group without them, unless it
  holds no action but the closing one, or a single item. A spec's lockstep
  group is another thing. Groups are optional in a plan you work by hand, and
  required in one with a `programme:` line, which a run takes: `ele spec check
  --run` refuses such a plan while an action but the closing one is open
  under no group. There each item's done-when is provable locally, against the
  local stack, a fake or a recorded fixture, and each group's staging and
  production walks, a real upstream's check included, go in one item, in a
  group of its own right after it, with no test steps: the run asks no pass
  for that group, since you deploy and walk it and its item's tick on your
  evidence is the pass. A plan with nothing to walk has one group
- **`blocked:`** names the items an item waits on, in this plan,
  `<plan>/<name>` in another of the same project, or `<project>/<plan>/<name>`
  in another repository's plan, `<plan>` being that plan's file name without
  `.md` and `<project>` that repository's folder name; a reason may follow a
  `;`. `ele plan check` flags a `<plan>/<name>` naming a plan this project has
  neither started nor closed: start a draft it names, or give the repository
  holding it. A plan in another repository counts once this machine's ele has
  started it there, under any owner, and a session in that checkout has
  synced; ele reads its file in that checkout, so a tick there frees the item
  once saved, and a closed plan from what `ele plan done` stored. Where ele
  cannot reach it, such as a checkout moved or deleted, or a plan never
  started there, the item stays held and `ele plan show` and `ele plan check`
  say why. A repository whose folder name holds a character other than
  letters, digits, `.`, `_` or `-` cannot be named: write its wait as prose,
  with no comma before its `;`, deleting the line once the wait is over.
  **`after: <date>`** holds an item until then: `YYYY-MM-DD` is
  local midnight, and `YYYY-MM-DD HH:MMZ` a UTC time. An `after:` in neither
  form holds its item
  and draws an `ele plan check` warning until fixed. Either matches in any
  case, and a `blocked:` list ending in a comma, before any `;`, carries on to
  the next indented line that is not a list item or a fence, holds no `:` and
  does not start `done when`
- **Lines ele cannot read** each draw an `ele plan check` warning naming the
  line, so no edit hides an item in silence: an empty or malformed `blocked:`
  list, item names with no commas between them, a blocker cycle or an item
  blocking itself, a ticked item that lists an open blocker, a checkbox
  written with `*`, `+` or a number or after other text on its line, and an
  inbox line starting `*`, `+` or a number. A fence indented four spaces or more
  past the text of the bullet it sits under, a tab counting to the next
  multiple of four, is no fence, as CommonMark has it. `ele plan show` lists a malformed `after:` as written under
  its blocked item
- **A file ele cannot parse** is refused whole by `start`, `show` and
  `check`: a first line that is not `---`, front matter that never closes,
  holds `created`, `kind`, `programme` or `spec` twice or a line that is not
  `key: value`, a `kind` other than `plan`, no `## Actions`, one name on two
  items, or two `after:` lines on one item
- **Progress** goes in the item's body as dated lines, an `as of <date>: …`
  line and a `next: …` line after it, so a session stopping mid-item needs no
  handoff. A tick carries one line saying what was asserted, at which boundary
  and at which commit. Both are [status lines](#status-lines), written by
  `ele plan` subcommands
- **No ele data**: a note or session id resolves only in its author's data
  directory, so a plan line describes what was observed, and a note the plan
  depends on moves into it; `ele plan check` warns on a note id, a session
  UUID or an `ele show` of an id that ele resolves, a saved note or a
  session indexed or still only a transcript, so a commit or a repository's
  own UUID passes; with the index unreadable it warns on every such line
- **`## Inbox`** takes work found mid-session, each line dated with where it came
  from. **`## Out of scope`** keeps what was ruled out, and why
- **The last action** closes the plan: fold each Decision where it outlives the
  plan, as [Closing one](#closing-one) sorts it; then, with a spec, fold what
  the plan built into it, and its out-of-scope lines as a `Not doing:` list;
  without one, propose each out-of-scope line as a decision note. Then
  `ele plan done`, and delete the file. Git history is its archive

### Status lines

A status line is one of four, each with one form `ele plan check` accepts and
one `ele plan` subcommand that writes it:

| Line                                 | Form                                                     | Written by          |
| ------------------------------------ | -------------------------------------------------------- | ------------------- |
| The tick line under a checked box    | `- asserted <where>: <claim>`, possibly wrapped          | `ele plan tick`     |
| A progress pair in an item's body    | `- as of <date>: <done>` then `- next: <next>`           | `ele plan progress` |
| An entry under `## Inbox`            | `- <date>, <text>`, the text saying where it came from   | `ele plan inbox`    |
| A wait in an item's body             | `- blocked: <names>[; <reason>]`, or `- blocked: <prose>` | `ele plan block`    |

`ele plan tick` writes `asserted in the <name> commit: <claim>`, while
`ele plan check` takes any `asserted <where>:` with a claim after the colon,
so a tick naming a sha, several items' commit or a run keeps its words. A
`next:` line must follow an `as of <date>:` line; an `as of` line alone is a
dated note, aged as any other and not otherwise checked. Intent stays prose
you write and review: requirements, decisions and done-whens.

A plan written before these forms draws a warning on each line it must change,
with the line's number. Hand edits that are not status writes stay by hand:
dated notes, unticking a closing action ticked early, and inbox triage's moves
and deletes. Authoring a plan writes no status line through a subcommand: a
draft's `blocked:` lines are part of its design.

Four skills write their status lines through the subcommands, each still
asking you first: `/ele:wrap`'s inbox items and progress pairs,
`/ele:plan-audit`'s `next:` rulings, its `blocked:` fixes and the inbox
entries it writes for a promoted candidate or an open question, `/ele:plan`
pickup's blocker removals and a stopping session's progress pair, and
`/ele:spec`'s `blocked:` fixes on a started plan. The checkpoint still writes
its ticks and progress lines by hand. Under an `ele` older than the
subcommands, which answers `ele: unknown plan subcommand`, a skill says so,
writes no more status lines and names updating `ele`.

In a session each subcommand records its write beside the checkpoint's run file,
and `--undo` reverts the last one to an item; [commands.md](commands.md#plans)
has the flags.

## Working through one

At startup and after `/clear`, the session opens with each active plan and its
next item: the first open item nothing blocks, the closing action only once
every other action is done. Claude asks before starting anything.

`ele plan show` also names the previous item: the last box ticked, from git,
followed across a rename, a tick since reverted left out and a title reworded
as it was ticked still matched by its name. Outside git or before the first
commit there is none; any other git failure takes the previous item's place
as a line naming the error, and the rest of the plan shows as usual.

`/ele:plan` with no argument picks up where you left off. It checks whether the
next item, and the items of its group startable now, are already done in the
commits and uncommitted changes since the last tick, since a batch stopped
before its checkpoint leaves work for several, and if so runs
`/ele:checkpoint` over them to propose the ticks. Once a tick is written it
waits for you to commit it before checking the next item; if no tick is
proposed, or you decline it, that item is the one in hand. Then it
shows the item with related notes, and asks to start. Where other items of its
[group](#the-format) are startable now, not done, not held and not the closing
action, it offers them with the item as one batch first, the item alone second
and another item third. Once you say yes, an `ele:explorer` agent re-checks
what the items claim about the code before anything is built on them, and
Claude triages the inbox. In a run tab, a session a
[run](commands.md#specs-and-runs) opened for one item, it takes the plan and
item `ele run tab` prints and asks no start question, and it does not wait for
your commit: its checkpoint sends the tick and the commit up as one question
for the run's coordinator to ask you, and on your yes, or under auto-pilot
without asking unless the work rests on evidence or a ruling only you give or
on a reword you must accept, or the change names an agent's or CI's own
configuration, commits the item itself. It is not asked for notes either:
they go into the item's report, which the coordinator reads and proposes from.

Every question `/ele:plan` asks, which plan, whether to start, a reword, a
settled blocker, is a picker with its recommended answer first, and what you
answer from, a task card, a table or a diff, is inside the question. Until
your next typed message, its questions raise no notes ask of their own; its
edits and other changes still do.

Once the work is done, `/ele:plan` runs `/ele:checkpoint` once, over a batch's
items too. For each item the change completes, the checkpoint proposes the tick
with its evidence line; otherwise a dated progress line, so an item that
stalled stays open while the rest are ticked. Each is a question of its own,
written only on your approval.

```sh
ele plan show               # the active plan: counts, previous item, blocked items, next item and its group
ele plan list               # every active plan of the project
ele plan check              # warnings: stale dates, blockers done or missing, cycles, ticked over an open blocker, old or undated inbox items, missing name or done-when, actions outside a group or a group's heading repeated, groups without test steps, name clashes, ele data cited, ready to close, closing ticked early, status lines out of form, lines it cannot read
```

## Auditing plans

`/ele:plan-audit` checks every active plan against the code and against each
other: premises that no longer hold, items that contradict, waits nothing will
end, inbox items to triage, and plans ready to close. Run it before picking up a
plan after time away, or when plans feel stuck. The checks it shares with
[`/ele:ticket-audit`](checkpoint-and-ticket-audit.md#ticket-audit) each run in
an explorer subagent; the waits, inbox triage, candidates and closing checks
stay in your session.

Every proposal the audit puts to you is a picker with its recommended answer
first. Inbox triage asks one question an item: its options are the recommended
disposition and the three likeliest of the rest, and the question names the
other three for you to give under Other. Until your next typed message, the
audit's questions raise no [notes ask](notes-and-recall.md) of their own; its
edits and other changes still do.

In a read-only run tab, which [`ele run align`](commands.md#specs-and-runs)
opens at a boundary, such as another plan's group ending, it is an alignment
pass: it judges only whether each plan it was given still holds against the
commits named, those past what a verdict on it answers for, asks nothing,
edits nothing, and records `holds` or `misaligned` with its finding through
`ele run aligned`. A tab the run opens for an item named `align-<n>` then
writes a misaligned plan's edits.

`/ele:plan-audit close <path>` runs no audit: it sorts a closing plan's
Decisions, as [Closing one](#closing-one) says.

`/ele:plan-audit candidates` runs no audit either: it takes each plan candidate
that has come due, as `ele context` lists them, and asks you to promote it, to
an active plan's inbox or a new plan; snooze it, with `ele reminder snooze`,
which stops after three snoozes; or drop it, with a decision giving why, or
`Done: <where>; <gist>` where the work is already done. It splits a candidate
that holds several ideas, merges candidates that are one decision, and
recommends one disposition for each. A candidate promoted to a new plan stays
due until you run `/ele:plan new <name>`, which supersedes it once the plan
starts. Give a plan file named `candidates` as `./candidates`. The default
audit also groups every live candidate by theme and proposes a disposition for
each due one.

`/ele:plan-audit drafts <path>... [settled <path>]` audits plans not yet
started, for a review before `ele plan start`, adding every active plan itself;
the review loop runs it on each pass, from pass 2 with `settled` and the file of
earlier findings, which the audit raises again only with new evidence. It
reports each finding with a level, blocker, major or minor, and the line it
rests on, and returns its questions in the report: it asks you nothing, edits
no plan and records nothing in the audit ledger.

The `ele:plan-reviewer` agent reviews a draft plan before it starts, launched
by the review loop on each pass. It never sees the session that wrote the
draft. It reads the draft, its spec, your and the repository's `CLAUDE.md`,
the repository's accepted ADRs and ele's planning-practices reference, and
reports:

- each requirement against the items that deliver it
- a requirement that is ambiguous, untestable or names an implementation, as a
  question for you
- an item no requirement asks for, or one going past what its requirement asks
- an item contradicting the spec or an accepted ADR, or breaking a `CLAUDE.md`
  rule
- a done-when line that cannot be observed, cannot be met, or could pass while
  its requirement fails
- a practice the plan is missing

Each finding is a blocker (the plan would build the wrong thing or cannot
finish), a major (a requirement could go undelivered, or an item cannot be
ticked as written) or a minor. ADRs are looked for under `docs/adr`,
`.documentation/adr` or `docs/decisions`, or the directory the repository's
`CLAUDE.md` names. An ADR with no status line counts as accepted, and a
partially accepted one binds for the part it says is in force.

## Closing one

Once the last action is the only one open and the inbox is empty, do the last
action. It first runs `/ele:plan-audit close <path>`, which Claude can start
itself, so the sort runs however the closing action is reached. It sorts each
Decision into one of three kinds, asks you one picker question a Decision with
its kind and fold drafted, and writes what you approve:

- **Architectural**: hard to reverse, surprising without context, and the
  result of a real trade-off, all three. In a repository that keeps ADRs it is
  drafted as the next ADR in its series, in that series' format, its
  `rejected:` lines as the options considered. One that goes against an
  accepted ADR asks whether to supersede it; when you approve the new ADR,
  the old record is kept with its status set to "Superseded by" the new
  one, which names it. An ADR you decline, or a Decision in a repository
  with no ADRs, is folded as design: ele never starts an ADR series unasked
- **Design**: why what was built behaves as it does. Its reason goes into the
  spec beside that behaviour; with no spec, it is proposed as a decision note
- **Process**: how the plan was run, such as its order. It goes with the plan

`ele plan done <path>`, run from the plan's checkout, closes the plan
and keeps its item names, so a `blocked:` line in another plan still resolves
and names stay unique after the file is deleted. It closes whatever it is given,
so check the inbox is empty first; `ele plan check` says when only the last
action is left, and warns when it is ticked while another action is open.
