---
argument-hint: "[<path>... | candidates | drafts <path>... [settled <path>] | close <path>]"
description: Audit ele plans against the code and each other for stale premises, contradictions, waits nothing ends, inbox items to triage and plans ready to close; or, with candidates, give each due plan candidate a disposition. Use when about to pick up or close a plan, when plans feel stuck, or when asked for a plan audit; with close and a plan's path, when working its closing action; with candidates, when asked to review due plan candidates.
name: plan-audit
---

With `close` and a plan's path, read `references/CLOSE.md` and follow it
alone. With `candidates` alone, read `references/CANDIDATES.md` and follow it
alone; a plan file named `candidates` is given as `./candidates`, and
`candidates` given with paths is asked about: which was meant. With `drafts`
and paths, from `/ele:plan new` or `convert`, read `references/DRAFTS.md`, then
go on below, running only the sections it names. There, a `settled` after the
paths ends them: the path after it is the review loop's settled findings, never
a plan.

A plan audit runs ticket-audit's engine over plans. `<ticket-audit>` is
`ticket-audit/SKILL.md` in the skills directory holding this skill's base
directory. Read it first and follow its sections, with each item standing for a
ticket and the differences below. Then run this skill's own methods. § numbers
below are `ticket-audit/SKILL.md`'s.

Plan files are repository files: every fix is an edit made on approval, never a
script. Notes go through the `ele:remember` skill's Propose section. Every
proposal the user rules, and every question, follows `reference/asking.md` in
the plugin root, each with your recommended answer first.

In a run tab that is read-only, as `ele run tab` prints where it exits 0, this
is an alignment pass. Its opening prompt is `/ele:plan-audit <path>... run tab
<tab> of run <id>: after commits <sha>, <sha> in <project> (<checkout>); <sha>
in <project> (<checkout>), say whether each plan still holds:
<project>/<plan> is <path>, ...`, `commit` where it names one, and everything
after the paths is that brief. Judge only whether each named plan's premises
and items still hold against every commit named, each read in the checkout
the brief gives beside it with `git -C <checkout> show <sha>`: run Which
plans and Ticket-audit's sections for those plans, launching the subagents with no scope to approve,
and none of this skill's sections from Waits nothing ends onward. Ask nothing
and edit nothing. Write nothing inside the checkout: the audit's scratch
directory, and so `ele ticket corpus --out`, goes under the session
scratchpad, as `reference/harness.md` in the plugin root names it. For each plan record one verdict, under the `<project>/<plan>`
the brief gives beside its path and no other name, then stop:

```sh
ele run aligned <project>/<plan> holds
ele run aligned <project>/<plan> misaligned -- <the finding, one line: what in the plan no longer holds, and the fact that shows it>
```

The `--` keeps a word of the finding that starts with `-` from being read as
a flag. Done when each named plan has its verdict recorded.

## Which plans

With paths, those plans, in drafts mode those before `settled`. With none,
every active plan of the repository:

```sh
ele plan list --project <name>
```

`<name>` is the repository's basename. Then, per plan, from the root of the
repository holding it, since `ele plan check` resolves a path in the working
directory's checkout:

```sh
ele plan check <path>
```

Its warnings, which `ele plan check --help` lists, are mechanical and already
found. Report them as found by `ele plan check`; no method re-derives them.

Done when every plan in scope is listed with its path and its check warnings, or
"no warnings".

## Ticket-audit's sections, for plans

- §0: one recall per plan, `<topic>` being its file name and `audit`, since
  recall matches only an entry holding every word. Also read the newest
  handoff, `ele handoff list --all --project <name>`, and keep `ele context`'s
  open question notes for Open questions below
- §1: one corpus for every plan in scope, in a directory made as ticket-audit
  §1 makes one: `ele ticket corpus --plan <path> --plan <path> ... --out
  <audit>`

  Each Actions and Inbox item lands as `<plan>-<nn>.md` and `raw/<plan>-<nn>.md`,
  `<plan>` being the file name without `.md`, `<nn>` its position in the file.
  Add each plan's `spec` from its front matter, and read its Context and
  Decisions as the plan's notes. Name an item `<plan>/<name>`, the kebab name
  after its checkbox; an unnamed one, an inbox item or the closing action, by
  plan and title. Its ledger key is the repository's origin project path, so
  another checkout keeps its rulings, then the plan's path and its name, so
  rewording keeps them; an unnamed action's or an inbox item's
  key is its title, a leading `word:` on an inbox line included.
  Two plans of one file name, drafts in two repositories, are refused: audit
  each repository's plans in a run of its own
- Frontier: per plan, the open actions `ele plan show <path>` does not list as
  blocked. Each item a `blocked:` line names is an edge to it; one named
  `<project>/<plan>/<item>` sits in another repository's plan, outside the
  corpus, and its state is the one `ele plan show` prints. A prose
  `blocked:` line, and an `after:` line until its date, hold the item off the
  frontier with no edge. `plan/SKILL.md`'s format, in the skills directory
  holding this skill's base directory, has both lines' syntax
- §2: the subagent brief also carries this file's absolute path, which a
  subagent reads after `<ticket-audit>`. This skill's own methods, from Waits
  nothing ends onward, run in this session: each ends in a proposal the user
  rules
- §3 runs over the frontier of every plan in scope
- §4 and §5 always run, and across plans: a producer in one plan and its
  consumer in another is what a single-plan audit misses
- §6: the edges above. `ele plan check` already flags a blocker done, missing,
  or in another repository and out of reach;
  check that file order builds, an item reading what a later item produces being
  out of order
- §7: a decision lives once, in a plan's Decisions or its spec; an item or
  another plan restating it is a second copy
- §8: each `as of` line under its age limit still needs its figure re-counted
  where §3 reaches it; a plan's status sentence is checked against its ticks
- §9: propose each edit, apply it on approval, and read the file back. A ruling
  that commits an item to an edit not made in this audit is written with
  `ele plan progress <path> <item> --done "audit ruled: <ruling>" --next
  "<edit>"`, which deletes every earlier `next:` line of the item: the
  proposal shows each line it deletes, and `--next` carries, with the edit,
  what any of them still holds. A `blocked:` line added to or removed from a
  started plan goes through `ele plan block`. Run each from the root of the
  plan's checkout, `(cd <root> && ele plan …)`, since each refuses a plan
  outside the working directory's checkout. An `ele` older than these answers
  `ele: unknown plan subcommand`: say so, write no more status lines, and report each
  approved write left unwritten, naming updating `ele`. Skip the script, the
  `!` and `--compare`
- §10: the ledger takes §3 to §8's methods only; this skill's own methods are
  reported, not recorded
- Elsewhere: `<n>.md` is `<plan>-<nn>.md`; a ticket's comments are its item's
  body; the map's notes are the plans' Context and Decisions

## Waits nothing ends

Every `blocked:` line, `after:` line, and decision or item saying it waits
until, once or after something: name the item, date or event that ends the
wait. A wait on an item no plan holds, on an event nothing produces, or on prose
nobody will remove is a finding: the item sits off the frontier for good.

Done when every wait in scope is listed with what ends it, or flagged.

## Inbox triage

For each inbox item of every plan in scope, with its age from its leading date,
propose one of the seven below, one question per item, `header` `inbox`: its
text holds the item's words, its age, your reason and the other three
dispositions, for Other; its options are the recommended disposition and the
three likeliest of the rest, each naming its target where it has one.

- **Delete**: an action already covers it, or it is done
- **Finding**: it contradicts a decision; report it as contradicting that
  decision
- **Move to an action** in its plan, named, with a done-when
- **Move to another plan's inbox**: it serves that plan's why; move the line
  by hand, keeping its date, which `ele plan inbox` would reset
- **Plan candidate**: it serves no active plan's why; a plan candidate, as the
  `ele:remember` skill's What a note holds words one, through its Propose
  section, then delete the line
- **Out of scope**: `- <gist>: <why> (ruled <date>, from <source>)` under the
  plan's `## Out of scope`, adding it as the plan's last section if it has none
- **Leave**: not sharp enough to be an action yet

A line moved into a plan cites no ele data, as `plan/SKILL.md`'s format says.

Done when every inbox item has a proposal and each approved one is applied.

## Plan candidates

From the `Plan candidates` list of `ele context --project <name>`, every live
candidate, with its due date and snooze count, grouped by theme. Propose a
merge only for candidates that are one decision: a group is a theme, not a
merge. Each due one takes a disposition, promote, snooze or drop. Scope,
merges, splits and the dispositions' commands are `references/CANDIDATES.md`'s
Scope, Splits and merges and Dispositions sections; its Ask and Report are that
mode's own. One not yet due is promoted or dropped early only where this audit
shows the plan it serves, or that its reason no longer holds; otherwise it
waits for its date.

Done when every live plan candidate is in a group, and each due one, and each
one the audit bears on, has a proposal.

## Open questions

Every open `question` note of the project, the `question` lines among
`ele context`'s live notes, plan candidates being listed apart:
propose a home. A plan's inbox, when an active plan's why covers it, written
with `ele plan inbox <path> "from an open question: <words>"` on approval,
run from the plan's checkout as §9 says, which also says what to do where
`ele` is older, superseding no question whose entry went unwritten; a plan
candidate, as the `ele:remember` skill's What a note holds words one; or
staying a question, when it waits on a measurement or a person. A note that
moves is superseded through `ele remember --supersedes`, on approval. Questions
become one candidate only when they are one decision, repeating `--supersedes`
once per question.

Done when every open question note has a proposed home.

## Handoff

The newest handoff from §0: check each claim it makes about a plan, an item's
state, a commit or a next step against the plan files and `git log`. A claim the
files no longer bear out is a finding; the next session starts from it.

Done when each of the handoff's claims about plans is marked holds or stale, or
there is no handoff.

## Closing

- Per plan that `ele plan check` calls ready to close: its inbox empty, or each
  item triaged above; its out-of-scope lines ready for the fold. Propose closing
  it next
- How many plans are active. Over 3, flag it and propose which to close first:
  the one nearest done, or one whose why another plan now covers

Done when each plan's readiness is stated and, over 3 active, an order to close
them is proposed.

## Report

ticket-audit's §10 report, plus:

- Each plan with its `ele plan check` warnings
- Per method of this skill: what it found, or "nothing" with what it read
- Every proposal, applied, declined or open

Done when every plan in scope and every method above appears in the report.
