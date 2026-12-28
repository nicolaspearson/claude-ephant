# Specs

A spec is the level above a [plan](plans.md). A plan is a list of work in one
repository; a spec says what a programme must deliver across several, and
which plan in which repository delivers each part. It is a Markdown file in
the repository the programme is planned from, the coordinating repository,
under `.documentation/specs/`, so it is reviewed and versioned like a plan.

`ele spec check` says whether a spec is ready, at two levels: ready to plan,
before any plan is written from it, and ready to run, once its plans are
started. Readiness is the command's exit code, never a session's judgement.

Work in one repository needs no spec to be planned: write a plan.
`/ele:spec adopt` gives a single plan a spec of its own, which
`ele spec check --run` can then call ready to run.

## The format

```markdown
---
kind: spec
created: 2026-12-11
---

# Checkout

## Why

Orders are taken by the gateway and shown in the notes app; both ship this
quarter.

## Requirements

- R1: The gateway takes a checkout
  - done when a checkout call returns an order id
  - plans: gateway/checkout-flow
- R2: The notes app shows the order
  - done when the order page lists it
  - plans: notes/order-page

## Decisions

- D1: One token service, because two drift apart
  - rejected: a token per app, because the gateway would verify both

## Plans

- gateway/checkout-flow: the checkout endpoint
  - deny: task deploy*
- notes/order-page: the order page
  - deny: none

## Lockstep

- release: gateway/checkout-flow/add-endpoint, notes/order-page/show-order

## Open questions

- Q1: Which colour is the pay button?
  - blocks: none; no requirement names a colour
```

- **Front matter** holds `kind: spec` and `created`. An unknown key is
  ignored and reported with its line
- **`## Requirements`** lists what must be delivered, in your words, each
  with an id, `R1:`, a `done when` line saying what will be observable, and a
  `plans:` line naming the plans that deliver it
- **`## Decisions`** lists what the plans rely on, each with an id, `D1:`, its
  reason, and a `rejected:` line for each option turned down
- **`## Plans`** lists one entry a plan, as `<project>/<plan>`: the
  repository's folder name and the plan's file name without `.md`, the same
  names a plan's `blocked:` uses for a plan in another repository. Under it,
  `deny:` lines are command globs that must not run in that repository, such
  as `task deploy*`; a repository with nothing to deny says `deny: none`
  under one of its plans. A reason may follow a `;`, and a glob written in
  backticks is read without them
- **`## Lockstep`** groups items that must ship together, one group a line,
  `<group>: <project>/<plan>/<item>, <project>/<plan>/<item>`. It may be
  empty or left out
- **`## Open questions`** lists what is still open, each with an id, `Q1:`,
  and a `blocks:` line naming the ids its answer could change, or `none` with
  the reason after a `;`. It may be empty or left out
- **An item** is a `-` line at the left margin, with its `done when`,
  `plans:`, `deny:` or `blocks:` lines indented under it. A list item written
  any other way under these sections, with `*`, `+` or a number, or indented
  under nothing, is reported with its line, since ele does not read it
- **A file ele cannot parse** is refused whole: a first line that is not
  `---`, front matter that never closes, holds a key twice or holds a line
  that is not `key: value`, a `kind` other than `spec`, or no
  `## Requirements`

Each plan a spec lists points back at it in its own front matter:

```markdown
---
kind: plan
programme: gateway:.documentation/specs/checkout.md
---
```

`programme` is the coordinating repository's folder name, a colon, and the
spec's path there. A plan keeps `spec` for a spec in its own repository, and
may hold both.

## Ready to plan

```text
ele spec check [--run] [<path>]
```

`ele spec check <path>` reads the spec alone and prints
`Spec <path>: ready to plan.`, exiting 0, or `not ready to plan` and each
problem, with its line where it has one, exiting 1:

- no requirement under `## Requirements`
- an item with no id, an id under the wrong heading, or an id on two lines
- a list item that is not a `-` line at the left margin
- a requirement with no `done when` line
- a requirement with no `plans:` line, or one naming a plan that is not under
  `## Plans`
- an open question with no `blocks:` line, or one that blocks an id: answer
  it, or rule that it blocks `none` and say why
- a `blocks:` naming an id the spec does not hold
- a plan not written `<project>/<plan>`, a lockstep line not written
  `<group>: <project>/<plan>/<item>, …`, or a lockstep member not written
  `<project>/<plan>/<item>`

```text
Spec .documentation/specs/checkout.md: not ready to plan, 1 problem.
- line 18: R2: assigned to no plan; add a plans: line naming one under ## Plans
```

With no path it checks every `kind: spec` file under `.documentation/specs/`
of the checkout.

## Ready to run

`ele spec check --run <path>` goes on, for a spec ready to plan, to the plans
themselves, reading each where it is started: in this checkout, or in the
other repository's checkout, found as a cross-repository `blocked:` finds it
(see [the plan format](plans.md#the-format)). It prints
`Spec <path>: ready to run.`, exiting 0, or `not ready to run` and each
problem, exiting 1:

- a plan not started, or one whose file is missing or does not parse; a
  plan closed with every named item done, its `programme:` this spec, is
  delivered and passes, and one closed with a named item undone is a problem
  naming them
- a plan with no `programme:` line, or one naming another spec
- a started plan with an action but the closing one open under no `###` group:
  a run works a plan group by group, each group's walk in a group of its own
  after it, as [the plan format](plans.md#the-format) says
- a started plan in one of the spec's repositories whose `programme:` names
  this spec, which does not list it
- a repository with neither `deny:` lines nor `deny: none`
- an open item blocked on another plan's item that does not exist, is in no
  started or closed plan, was left undone by a closed plan, or cannot be
  reached
- a lockstep member whose plan is not listed or whose item does not exist
- open items blocked in a cycle, within a plan or across the spec's plans

## Reading one

```text
ele spec show [<path>]
```

prints a spec's counts, then each requirement with the plans it is assigned
to; with no path, the checkout's one spec.

```text
Spec .documentation/specs/checkout.md: 2 requirements, 2 plans, 1 open question.
R1: The gateway takes a checkout
  gateway/checkout-flow
R2: The notes app shows the order
  notes/order-page
```

## Writing and planning one

`/ele:spec` writes a spec with you, turns it into plans, checks it, and
adopts plans already under way. Only you start it. It asks as `/ele:plan new`
does, in rounds, each question with its recommended answer first, and it
never decides readiness itself: it runs `ele spec check` and reports what the
command printed. As with `/ele:plan`, until your next typed message its
questions raise no [notes ask](notes-and-recall.md) of their own; its edits
and other changes still do.

- `/ele:spec new <name>` settles with you the why, the requirements and their
  done-whens, the decisions, one plan a repository, which plans deliver each
  requirement, each repository's `deny:` lines, the lockstep groups and the
  open questions, then writes `.documentation/specs/<name>.md`. A reviewer
  agent reads the draft before you see it, as one reads a draft plan. A
  question `ele spec check` names as blocking is put to you: answer it, or
  rule that it blocks nothing and say why. Leave it open and `new` stops,
  saying the spec is not finished and which question holds it
- `/ele:spec plans <spec>` needs a spec that is ready to plan, and stops with
  the problems when it is not. It then drafts each plan under `## Plans` as
  [`/ele:plan convert`](plans.md#starting-one) drafts plans from a spec, each
  in its own repository's checkout with its `programme:` line, and shows them
  for approval. Approved plans in this repository are started; for another
  repository it prints the `ele plan start` command to run there. It ends on
  `ele spec check --run`
- `/ele:spec` alone picks up a spec, as `/ele:plan` does a plan: it takes the
  repository's only spec or asks which, checks it, and asks what next,
  offering `/ele:super-agent <spec>` once the spec is ready to run. The
  session opens with each spec's path beside the active plans
- `/ele:spec check [<spec>]` runs both levels, over every spec without a
  path, and gives each problem with a proposed fix, editing only what you
  approve; a spec ready to run is named with `/ele:super-agent <spec>` as its
  next step
- `/ele:spec adopt <plan>` is for a programme already under way: a
  coordinating plan in this repository whose items wait, through `blocked:`,
  on plans in other repositories. It lists those plans, draws the
  requirements and decisions from all of them, confirms each with you and
  asks each repository's `deny:` lines, then writes the spec and proposes it.
  Once you approve, it adds the `programme:` line to each plan and changes
  nothing else in them: no plan is rewritten or restarted. A plan already
  pointed at another spec is named to you and adopt stops before writing
  anything; and it never writes over a file already at the spec's path, such
  as a design spec of the same name, but asks you for another name. A plan
  that names no other repository's plan adopts the same way, as a spec with
  that one plan, which is how a single plan in one repository becomes ready
  to run

A spec that is ready to run is worked by [`/ele:super-agent <spec>`](super-agent.md),
which runs its plans in Rex tabs, one an item, and brings every question,
commit and push decision to one session.
