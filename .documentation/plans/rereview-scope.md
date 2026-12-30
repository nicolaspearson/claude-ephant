---
kind: plan
created: 2026-12-30
spec: .documentation/specs/checkpoint-and-ticket-audit.md
programme: claude-ephant:.documentation/specs/ele-direction.md
---

# rereview-scope

## Why

The checkpoint's re-review took 23% of a plan item's cycle as of
2026-12-27, and 87% of its findings were about the fixer's own edits, most
of those prose nits or quality notes, while bug defects were still found
there. This plan keeps the re-review where it buys safety: the binary
classifies each round's fixes as wording or behaviour from the paths and
the plan and spec fields they change, §8 runs only on a behaviour fix, nits
are reported unfixed, and a new log rule version records a skipped
re-review with its reason.

## Requirements

- R2: review where it buys safety, not the fixer's own wording
  - done when a live checkpoint whose fixes are all wording-only skips the
    re-review with its reason logged under a new log rule version, and
    reports its nits unfixed. A live checkpoint with a code fix still runs
    the re-review. A test of the fix classifier, seen red, places a
    docs-only wording fix as wording, and a fix to code, skill text, a
    machine-read plan or spec line, or both kinds together as behaviour

## Context

- As of 2026-12-30: the fixed paths exist at freeze. internal/checkpoint
  `writeFixes`, called from `freezeCopies`, writes
  `checkpoint-<repo>.fixes.diff` against the reviewed freeze's kept copy and
  returns the moved paths, which `keepMoved` stores and `readMoved` reads
  back. `freezeCopies` writes neither in branch scope, on a capped freeze
  or with no session. No code classifies a path as docs or code; the
  nearest relatives are `checkpoint.Freeze`'s Markdown-or-text size flag,
  internal/editcheck's Markdown filter, regate's plan-path test and cmd/ele
  `controlPath`
- As of 2026-12-30: internal/spec `Parse` refuses a file whose first line
  is not `---` or whose kind is not `spec`; 2 of the 11 files under
  `.documentation/specs/` carry `kind: spec`, and the design specs, such as
  `checkpoint-and-ticket-audit.md`, carry no front matter
- As of 2026-12-30: the fields D4 compares are parsed already: internal/plan
  `Parse` into `Plan.Created`, `Plan.Programme`, `Plan.Spec`, `Item.Done`,
  `Item.Name`, `Group.Name`, `Item.Blocked`, `Item.Edges`, `Item.After`;
  internal/spec `Parse` into `Spec.Created`, `Plan.Name`, `Plan.Project`,
  `Requirement.ID`, `Decision.ID`, `Question.ID`, `Requirement.Plans`,
  `Plan.Deny`, `Plan.DenyNone`, `Question.Blocks`, `Question.BlocksNone`
  and `Group.Members`. cmd/ele
  `flips` diffs checkbox state between two parsed plans
- As of 2026-12-30: the log is at rule version 4 (internal/checkpoint
  `recordVersion = vocabularyVersion`). Version 3's rule,
  `checkpoint.RunProblems`, refuses `rereview: skipped` where `readMoved`
  finds a path moved since the reviewed freeze; `rereview` takes only `ran`
  or `skipped` (`checkpoint.Problems`), with no field for a reason; a
  finding's `verdict` takes `deliberate`, `fixed`, `open` or `refuted`
  (`findingProblems`). `checkpoint/references/LOG.md` names version 4 the
  latest. internal/checkpoint's stats print "Re-reviews: ran in … (skipped
  when nothing changed after the first review)"
- As of 2026-12-30: `checkpoint/SKILL.md` §8 skips only with `0` moved in
  every repository, no capped freeze, nothing outside git touched and no
  held tick, and picks its reviewer files by kind of fix; §5 fixes every
  confirmed finding, nits included

## Decisions

- D4: checkpoint §8 runs only when a fix changes behaviour, a recorded
  spec verdict fails, there is a held tick that no `ele plan` subcommand
  recorded, or a file outside git changed, and then covers every fix: code,
  tests and skill text are behaviour, since skill text is behaviour in this
  repository. Nits are reported, not fixed inside
  the loop. The binary classifies a fix from the paths its fixes diff
  touches: wording-only when every path is Markdown under `docs/` or
  `.documentation/`, or `README.md` or `CONTRIBUTING.md`; anything else,
  skill, agent and reference text, `CLAUDE.md` and `AGENTS.md` included, is
  behaviour, as is a fix touching both kinds. In a plan or spec, a fix is
  behaviour when it changes one of these fields as `ele plan check` and
  `ele spec check` parse them, compared before and after the fix: front
  matter, a checkbox's state, an item's kebab name, a `###` group heading,
  a `blocked:` or `after:` line, a `## Plans` entry, an id, a `plans:`,
  `deny:` or `blocks:` line, or a Lockstep member. Text fields, an item's
  title and body, a requirement's, decision's or question's words, and the
  paths and identifiers a plan cites, are wording. A line written by
  `ele plan tick|progress|inbox|block` is no fix for the classifier, since
  the binary records each write it makes. The classifier is proved by a
  test seen red on each case, not by a seeded eval. Reason: 87% of re-review
  findings, 860 of 992, were about the fixer's own edits, and 490 of those
  were prose nits or quality notes, while the 81 bug defects a month found
  at re-review are kept
  - rejected: checkpoint-cost's ruling of 2026-12-16 against thinning
    review, because it weighed thinning by diff size, not by kind of fix
  - rejected: a seeded eval comparing the old and new rules, because with
    a path classifier both rules re-review every fix outside the docs
    alike, so the eval could differ only on where its seeds sit
  - rejected: edit-time-checks' Out of scope wait on the checkpoint's
    fix-loop lines, because D4 sends wording fixes nowhere, not to the edit
    checks (D18)
- D12: items that change the checkpoint's flow carry `after: 2027-01-07`.
  Reason: checkpoint-cost/cost-after reads re-review rounds until
  2027-01-06, and edit-time-checks/edit-trial-result reads them until
  2027-01-01
  - rejected: landing them now and naming them in cost-after, because
    edit-trial-result's figures would be muddied
- D18: a wording-only fix gets no second review unless one of D4's
  exceptions holds, and a new checkpoint log
  rule version records the skip with its reason. Reason: the edit-time
  checks cover only format, lint, ordering and wrap, are off by default and
  never run in a run tab, so they cannot take wording; the cost is about 4
  prose defects a month as of 2026-12-27
  - rejected: checkpoint-and-ticket-audit.md's log version 3 rule refusing
    a skipped re-review once any path moved, because a wording-only fix is
    the case it was not written for
  - rejected: waiting for edit-time-checks/edit-trial-result and
    default-on edit checks, because D4 would wait weeks and grow
  - rejected: re-reviewing wording fixes to user docs only, because specs
    and plans carry the same wording risk as user docs
- D20: each item updates the spec, the `docs/` page and any
  `plugin/reference/` file that describe its behaviour in the same change,
  each command or flag checked against `ele <command> --help`, as the
  repository's CLAUDE.md requires; each plan under `## Plans` names its
  pages, which the plan's draft carries into the items that change them.
  Each plan's last item reads its pages, and `docs/` for any command it
  changes, against a release carrying it, and lists the pages read and
  fixed in the plan, catching a page an item missed; plan-status's read is
  R7's, over R1 to R3. Reason: the same-change rule holds only where an
  item knows which pages describe its behaviour
  - rejected: a documentation item at the end of the programme, because
    the docs would describe replaced behaviour for as long as D12 and
    harness-pick hold items back, and items would leave their own updates
    to it
- This plan's pages, from the spec's Plans line:
  `.documentation/specs/checkpoint-and-ticket-audit.md`,
  `.documentation/specs/super-agent.md`, `README.md`,
  `docs/checkpoint-and-ticket-audit.md`, `docs/commands.md`,
  `docs/improving-ele.md`
- The classifier's verdict surfaces in `ele checkpoint freeze`: it prints
  `fixes: wording` or `fixes: behaviour` beside the fixes diff and stores
  the kind as it stores the moved paths, §8 reads that line, and `log`
  checks a skipped re-review against the stored kind (ruled 2026-12-30, at
  the convert)
  - rejected: a new `ele checkpoint fixes` subcommand, because log would
    still need the kind stored, and it adds a command to document and keep
    in the lint rows
- The classifier compares each plan or spec against the reviewed freeze's
  kept copy, or against HEAD's where the reviewed freeze did not name the
  file, as `writeFixes` takes its before. A file is a plan or spec to it
  only where its front matter, before or after the fix, names
  `kind: plan` or `kind: spec`; any other Markdown under
  `.documentation/`, such as the design specs that carry no front matter,
  is text. A plan or spec that its `Parse` refuses, before or after, or
  that the fixes add, delete or rename, or whose `kind:` front matter they
  remove or break, is behaviour
- The classifier knows a subcommand's write by provenance, not format: it
  drops exactly the field changes plan-status's subcommands recorded in
  the record file since the reviewed freeze, a line written, changed or
  deleted alike, and a hand edit to a checkbox, `blocked:` or `after:`
  line, well-formed or not, is behaviour (ruled 2026-12-30, in the review
  loop)
  - rejected: any line passing `ele plan check`'s status-line format counts
    as no fix, because a fixer's well-formed hand edit to a checkbox or
    `blocked:` line would skip review
- A round left with nothing once the recorded changes are dropped stores
  `wording`, so a round whose only change is a recorded tick may skip §8
  (ruled 2026-12-30, in the review loop)
  - rejected: a third kind, `none`, because it adds a value to freeze, the
    log and the docs for a case `wording` already lets skip
  - rejected: dropping the plan from the moved paths, because the moved
    list would no longer match the fixes diff
- A spec verdict recorded as failing makes §8 run with the spec reviewer
  whatever kind freeze stored, and its verdict is recorded again (ruled
  2026-12-30, in the review loop). Until plan-status/binary-tick records
  verdicts, the checkpoint skill text runs §8 on any claim or item the
  spec reviewer faulted at §4; binary-tick then raises the log to version
  6, whose rule refuses a skip while any item's recorded verdict fails
  (ruled 2026-12-30, in the review loop)
  - rejected: a separate step after §5 re-judging only the faulted items,
    because it adds a step to the checkpoint and its log beside §8
- Only a stored `wording` kind lets §8 skip, and only in place of its
  fingerprint test: every repository of the run is either unmoved or
  `wording`, at least one `wording`, and an edit outside git or a held tick
  still runs §8. A repository where nothing moved stores no kind and counts
  as unmoved. Where a repository that moved stores no kind, in branch
  scope, on a capped freeze, with no session, or from an older `ele` that
  prints no `fixes:` line, §8 runs by today's rule, and log version 3's
  refusal stands for that run
- A skipped re-review's reason is `nothing-moved` where no repository
  moved, and `wording` where one did; `log` checks `nothing-moved` against
  an empty moved list in every repository, and `wording` against the
  stored kinds of every repository of the run, whichever root the record
  is logged against. An unfixed nit is logged with verdict `deliberate`,
  its summary starting `nit, reported unfixed:`, which version 5 checks

## Actions

### Fix classifier and skip

Run `go test -count=1 ./internal/checkpoint/... ./cmd/ele/...`. With
`dist/ele` from `task build`, in a scratch repository, with
`CLAUDE_CODE_SESSION_ID` set to a scratch id, run two checkpoint runs. In
the first, freeze, make a docs-only fix, freeze again: freeze prints
`fixes: wording`; log a version 5 record with `rereview: skipped` and
reason `wording`: it is accepted. In the second, freeze, make a code fix,
freeze again: `fixes: behaviour`; the same record is refused. Read
checkpoint `SKILL.md` §5 and §8 and `references/LOG.md`, `PLAN.md`,
`RUN-TAB.md` and `OUTSIDE-GIT.md` against D4 and D18.

- [x] fix-classifier: `ele checkpoint freeze` classifies the round's fixes
      as wording or behaviour by D4 and this plan's decisions, prints
      `fixes: wording` or `fixes: behaviour`, and stores the kind beside
      the moved paths
  - Pages: `docs/commands.md` (freeze's output),
    `.documentation/specs/checkpoint-and-ticket-audit.md` Checkpoint
  - done when `task check FORCE=1` and `task audit` pass with a table test,
    each row seen red, placing as wording a `docs/` page fix, a root
    `README.md` fix, a `CONTRIBUTING.md` fix, a design spec with no front
    matter, a plan item's body or done-when text, a path a plan cites and a
    spec decision's words; as behaviour a code fix, a skill text fix, an
    agent or reference file fix, a `CLAUDE.md` fix, an `AGENTS.md` fix, a
    non-Markdown file under `docs/` or `.documentation/`, a root
    `CHANGELOG.md` fix, a nested `README.md` fix, a plan's checkbox, kebab
    name, group heading, `blocked:`, `after:` or front matter change, a
    spec's `plans:`, `deny:`, `blocks:`, Plans entry, id or Lockstep change,
    an unparsable, added, deleted or renamed plan or spec, a removed or
    broken `kind:` front matter, and a fix touching both kinds; as no fix a
    tick, a `blocked:` line, a `block --remove` and a tick followed by its
    `--undo` that a subcommand recorded, and as behaviour the same changes
    made by hand; a round whose only change is a recorded tick as wording,
    on a plan the reviewed freeze named and on one it did not; and a test,
    seen red, that a second
    freeze over a fixture run prints the line and its stored kind reads
    back
  - asserted in the fix-classifier commit: go test over internal/checkpoint: TestPathFixKind places each wording, behaviour and recorded-write path the done-when lists, each row seen red under ele mutate or the batch and combination runs; TestFreezePrintsTheFixKindAndStoresIt shows a second freeze over a fixture run printing fixes: wording or behaviour, readFixKind reading it back, and a round touching both kinds as behaviour in either sort order; TestFreezeTakesARecordedTickAsWordingOnlyAfterTheReviewedFreeze shows a recorded tick as wording on a plan the reviewed freeze named and on one it did not; task check FORCE=1 and task audit pass
- [ ] wording-skip: §8 runs only on a behaviour fix, nits are reported
      unfixed, and log rule version 5 records a skipped re-review with its
      reason, refusing a skip the stored kind does not allow
  - Version 3's refusal of a skip once a path moved stands for a behaviour
    fix or no stored kind and lifts for a wording one; `ele checkpoint
    stats`' re-review line counts `wording` skips apart from
    `nothing-moved` ones
  - Pages: `plugin/skills/checkpoint/SKILL.md` §5, §7, §8, §10, §11 and
    §12 and its Errors table,
    `references/LOG.md`, `references/OUTSIDE-GIT.md`, `references/PLAN.md`,
    `references/RUN-TAB.md`,
    `.documentation/specs/checkpoint-and-ticket-audit.md`,
    `.documentation/specs/super-agent.md`, `README.md`,
    `docs/checkpoint-and-ticket-audit.md`, `docs/commands.md`,
    `docs/improving-ele.md`
  - blocked: fix-classifier
  - after: 2027-01-07
  - done when `task check FORCE=1` and `task audit` pass with log tests,
    each seen red, accepting a version 5 skip with a wording kind and
    reason `wording`, refusing one with a behaviour kind, one with no
    stored kind where a path moved, one with no reason and one whose reason
    does not match the stored kind, accepting a `wording` skip where only a
    plan changed by recorded lines moved, accepting a `nothing-moved` skip
    where no repository moved and refusing one where a path moved,
    accepting a `wording` skip over two repositories, one `wording` and one
    unmoved, logged against either root, and refusing one where the second
    moved with a behaviour kind, and refusing a `deliberate` nit without
    the `nit, reported unfixed:` summary; a stats test, seen red, counting
    the two skips apart; the checkpoint skill text lets every repository
    unmoved or `wording`, at least one `wording`, stand in only for §8's
    fingerprint test, runs §8 on a claim or item the spec reviewer faulted
    at §4, and reports nits unfixed; and the pages listed describe the skip

### Wording skip, live

- [ ] wording-live: two live checkpoints, with the clone's plugin and build
      installed by the user, show R2
  - blocked: wording-skip
  - done when a live checkpoint over a change that ticks no plan item, with
    a seeded wrong claim in a `docs/` page and a seeded nit, fixes the
    claim, skips the re-review, its reason `wording` read back from its
    version 5 log record, and reports the nit unfixed; and a live
    checkpoint over a change with a seeded code defect fixes it and runs
    the re-review

### Docs read

- [ ] rereview-docs-read: read this plan's pages, and `docs/commands.md`
      for `ele checkpoint freeze`, `log` and `stats`, against a release
      carrying wording-skip, and fix each page an item missed
  - blocked: wording-live
  - done when the release read and the pages read and fixed are listed here

### Close

- [ ] Fold each Decision through
      `/ele:plan-audit close .documentation/plans/rereview-scope.md`, then
      what this plan built and its out-of-scope lines as `Not doing:` into
      the spec, run `ele plan done .documentation/plans/rereview-scope.md`,
      and delete this plan

## Inbox

## Out of scope
