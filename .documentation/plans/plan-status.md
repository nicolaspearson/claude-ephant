---
kind: plan
created: 2026-12-30
spec: .documentation/specs/design.md
programme: claude-ephant:.documentation/specs/ele-direction.md
---

# plan-status

## Why

Plan bookkeeping and its review take more of a pickup than the work it
tracks: as of 2026-12-27 a plan item's cycle took a median 28.7 minutes of
agent time, the work 34% of it, and 128 of 128 tick, reword and
blocker-removal questions in the 30 days before took the recommendation.
This plan gives plan status lines to the binary, `ele plan
tick|progress|inbox|block` writing them in a format `ele plan check`
validates; drafts the tick before the checkpoint's first review, so the
spec reviewer judges code and claim together and no second read of the
tick follows where freeze stored a fix kind; applies ticks, progress
lines, rewords and blocker removals
and lists them with a veto in place of asking each; drops the prose style
review of plan files; then has `ele plan tick` write the tick from the
recorded verdict. Last, it re-runs the baseline's method to show the
programme's effect, and reads the docs against that release.

## Requirements

- R1: cut the effort and time after writing a progress line or ticking an
  action
  - done when a live pickup's checkpoint drafts the tick before its first
    review, asks no tick, progress, reword or blocker-removal question but
    lists each in its final report or commit question with a veto, writes
    every status line through an `ele plan` subcommand, and raises no style
    finding on a plan file; and `ele plan tick` writes the tick line from
    the spec reviewer's recorded verdict and the commit, the model drafting
    only the claim
- R7: the optimisation is shown, not assumed
  - done when the method in `.documentation/research/ele-direction.md`, its
    phase markers restated for the new flow before the re-run and a skipped
    re-review counted as zero, re-run on at least 24 item cycles from
    sessions on a release carrying R1, R2 and R3, reports the cycle's median
    agent time and each phase's median beside the baseline's in the plan,
    with alignment tabs per item tab and the plan-only share of commits
    beside 1,133 to 306 and 40%; a figure not lower goes to the user, who
    rules keep, revert or follow-up; and one read of `docs/`, `README.md`,
    `CONTRIBUTING.md`, `.documentation/specs/` and `plugin/reference/`
    against that release finds no page still describing behaviour R1 to R3
    replaced, the pages read and fixed listed in the plan

## Context

- As of 2026-12-30: `ele plan` has the subcommands `audit-gate`, `check`,
  `done`, `list`, `show` and `start` (cmd/ele `planCommand` dispatch, and
  `ele plan --help`); `tick`, `progress`, `inbox` and `block` print
  `ele: unknown plan subcommand`. `ele plan tick` and
  `ele plan tick|progress|inbox|block` are listed in cmd/ele
  `unbuiltCommands`, so `TestDocsCiteOnlyUsage` lets the spec cite them
- As of 2026-12-30: `ele plan check` (cmd/ele `checkPlan`, then
  internal/plan `Parse`, `Plan.Resolve` and `Plan.Check`) checks no tick or
  progress line's spelling. A tick is only the checkbox (`checkbox` regexp
  into `Item.Done`), its `asserted in the <name> commit:` line plain
  `Item.Body`; `Plan.claim` reads every `as of <date>` outside done items
  and Out of scope for staleness (`claimAge`, 14 days) and nothing reads
  `next:`. It does warn on an Inbox line without a leading date
  (`inboxDate`) or older than `inboxAge`, 7 days, and on a `blocked:` line
  that names nothing or is not a list. internal/plan `Inboxed` already
  appends an entry under `## Inbox`, and cmd/ele `overturnRun` calls it
- As of 2026-12-30: the checkpoint drafts the tick in `SKILL.md` §7, after
  §4's review and §5's fixes. Its `references/PLAN.md` asks each tick or
  progress line as its own question, writes it on approval and makes the
  write a fix §8 re-reviews, a held tick re-reviewed even with every
  fingerprint unmoved; the tick of a commit closing several items names
  its first item's commit. `references/RUN-TAB.md` words the tick at §7
  and asks `Commit <item>:` at §9, then lets §8 re-review the write, under
  auto-pilot too. §5 fixes every confirmed finding, nits included
- As of 2026-12-30: a tick written after the reviewed freeze moves the plan
  file, and internal/checkpoint `RunProblems` (log version 3) refuses
  `rereview: skipped` once a path moved since that freeze
- As of 2026-12-30: other skills write status lines by hand: `/ele:wrap`
  step 3 appends inbox items and progress lines, plan-audit §9 writes a
  `next:` line and its inbox triage moves items, `/ele:plan` Pickup step 4
  unticks a closing action ticked while another is open and step 6 writes a
  stopping session's progress line, and `/ele:spec plans` writes a
  `blocked:` line on a started plan on approval. Pickup step 4 also writes
  dated findings, which are dated notes. super-agent writes none itself:
  its tab writes the progress line, and `ele run overturn` writes its inbox
  line through `Inboxed`. dev writes inbox lines only into its scratchpad
  mini plan, which has no front matter and sits outside the checkout, so is
  no ele plan
- As of 2026-12-30, over the nine active plans: 134 `asserted in` lines,
  34 spelled `commit,` and 44 not of the form `asserted in the <name>
  commit:` (a sha, a batch's or several repositories' commit, a
  `plan/item`, "this item's commit"); 563 `as of` lines in item bodies
  against 12 `next:` lines, of which 2 follow an `as of <date>:` line, 5
  an `as of <date>,` or `as of <date> (…)` line, 2 a `blocked:` line and 3
  the checkbox. `plan/SKILL.md`'s format allows `as of <date>: …` or
  `next: …` alone
- As of 2026-12-30: `plan/SKILL.md` Pickup step 4 proposes each settled
  blocker's removal "a question each" and each reword "as its own
  question … The yes to start is not approval for it"
- As of 2026-12-30: `checkpoint/reviewers/conventions-prose.md` reviews
  every doc the change adds or alters over every file on the change list,
  plan files included; nothing exempts them. §2 adds
  `references/PLAN-GATE.md` when a plan file is on the change list
- As of 2026-12-30: the checkpoint records no per-item spec verdict. The
  spec reviewer gives a verdict per requirement at §4; log findings carry
  `source`, `verdict` and `stage` (internal/checkpoint `findingProblems`)
  but no plan path or item, and no `reason`; §12 writes the log after §7
  and §9. internal/checkpoint `State` is the working-tree fingerprint
  (`Capped`, `Head`, `Paths`); the per-session store is the checkpoint run
  file's copies directory (internal/checkpoint `RunFile`, `keepCopies`,
  `keepMoved`, `readMoved`), replaced whole at each freeze `startsRun`
  takes for a run's start, one more than two hours after the last
  included, removed by `freezeCopies` on a branch-scope or capped freeze
  and by `ele checkpoint log`, and `RunFile` errors with no session
  variable set. `/ele:plan` Pickup step 2's checkpoint, over work found
  since the plan's last tick, runs in branch scope, and step 6's against
  HEAD; checkpoint `SKILL.md` runs §10's report and §12's log in one turn
- As of 2026-12-30: the baseline and its method are in
  `.documentation/research/ele-direction.md`: phase markers under "How it
  was measured", counting only typed `/ele:plan` pickups, and medians per
  phase of pickup 0.9, premise 2.7, work 4.8, first review 6.4, tick 0.3,
  re-review 7.3, close 0.5, after 0.6 minutes

## Decisions

- D1: plan status lines (tick, progress, inbox entry, blocker) are written
  only by `ele plan tick|progress|inbox|block`, in a fixed format
  `ele plan check` validates; their format and spelling stay out of model
  review, while the spec lens still judges what a tick claims (D2, D5).
  Intent (Requirements, Decisions, done-whens) stays reviewed prose in the
  plan file. Reason: status stays diffable in git and visible to teammates,
  and the binary owns the mechanical part
  - rejected: status in ele's store with the plan holding intent only,
    because status would leave git, teammates and other machines
  - rejected: design.md Plans' "The binary parses and reports; every
    judgement is in the skill", because a status line's spelling is not a
    judgement
- D2: claim first. The tick line is drafted before checkpoint §4, so the
  spec reviewer judges code and claim together, and a written tick no
  longer counts as a fix checkpoint §8 must re-review. The binary
  generating the tick from recorded verdicts follows once D1's subcommands
  exist. Reason: the checkpoint §8 second check of tick lines found 1
  defect in 35 checkpoints from 2026-12-23 to 2026-12-27, and a reviewer
  other than the author still judges the claim
  - rejected: keeping the tick as a checkpoint §8 fix, as design.md's
    checkpoint Plans bullet and checkpoint-and-ticket-audit.md's Plans
    bullets have it, because the second read restates a verdict already
    given
- D3: in a checkpoint and in `/ele:plan` pickup's premise check, ticks,
  progress lines, rewords and blocker removals are applied and listed in
  the final report or commit question, with a veto, not asked one by one;
  `/ele:wrap`'s questions are unchanged, since there the user chooses what
  to keep before `/clear`. Inbox items and an added blocker keep their
  question. Reason: 128 of 128 tick, reword and blocker-removal questions
  took the recommendation in the 30 days to 2026-12-27, a progress line is
  dated and corrected by the next one, while inbox items were changed 5 of
  58 times, and the user's global rule that deferred work is asked before
  it is written stays as written
  - rejected: design.md Pickup's "Pickup asks each approval as its own
    question" and the checkpoint's "written on approval", because the veto
    keeps the user's say at a fraction of the waiting
  - rejected: applying inbox items too, because it would need the user's
    global deferring rule changed
  - When plan-status's D3 item lands, the user rewords omp-support's
    Requirement 3 with omp-support/plan-todos where they rest on a question
    D3 removes; `/ele:spec plans` proposes a `blocked:` line on each naming
    that item, written on the user's approval. rex-mode/rex-ask-checkpoint,
    whose done-when showed a tick as a picker, is out of scope and needs no
    reword
- D5: plan files get no prose style review in a checkpoint. They keep
  `ele plan check`, the docs lint and the spec lens on whether their claims
  hold. Reason: a plan is deleted at close, so wording polish buys nothing
  lasting
  - rejected: no model review of plans at all, because tick-line
    overclaims came through the spec lens
  - rejected: design.md's "A plan change keeps the checkpoint's reviewers
    as small or full mode sets them", because the reviewer set stays and
    only the style lens goes
- D12: items that change the checkpoint's flow carry `after: 2027-01-07`.
  Reason: checkpoint-cost/cost-after reads re-review rounds until
  2027-01-06, and edit-time-checks/edit-trial-result reads them until
  2027-01-01
  - rejected: landing them now and naming them in cost-after, because
    edit-trial-result's figures would be muddied
- D17: each item's done-when asserts behaviour at a boundary. The
  programme's time effect is measured once, at R7, by the method
  `.documentation/research/ele-direction.md` records; no new measuring
  command is built. Reason: D8 moves self-measurement out of plan work, and
  none of the outcome measures has an ele command today
  - rejected: building measuring commands (a paths field in the checkpoint
    log, a fix-kind field, a run statistics command), because
    self-measuring code is what D8 trims
- D19: D5 applies to checkpoint review only; `/ele:plan new`'s review loop
  is unchanged. Reason: that loop reviews a draft's design, not its style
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
  `.documentation/specs/design.md`, `.documentation/specs/super-agent.md`,
  `docs/checkpoint-and-ticket-audit.md`, `docs/commands.md`,
  `docs/plans.md`, `docs/super-agent.md`; and, for the writers status-writers
  moves, `plugin/skills/plan-audit/SKILL.md`, `plugin/skills/plan/SKILL.md`,
  `plugin/skills/spec/SKILL.md`, `plugin/skills/wrap/SKILL.md`
- A tick `ele plan tick` recorded lets the checkpoint skip §8 only where
  freeze stored a fix kind, which needs at least a freeze against HEAD,
  uncapped, with a session, within the run's open window and from an `ele`
  printing a `fixes:` line. Elsewhere
  rereview-scope's fallback runs §8 by today's rule, tick included, as in
  `/ele:plan` Pickup step 2's branch-scope checkpoint, which runs only when
  work is found since the plan's last tick (ruled 2026-12-30, at the plans
  checkpoint)
  - rejected: classifying in branch scope against the base copy, because
    it adds a freeze path for branch scope alone
- The fixed format is the spelling checkpoint's `references/PLAN.md` gives
  a tick's `asserted in the <name> commit: …` line and a progress pair
  `as of <date>: …` and `next: …`, and the one `plan/SKILL.md` gives a
  dated Inbox entry and a `blocked:` line of names or prose.
  `ele plan check` validates every such line in every plan, a tick line to
  the looser form the rewrite bullet gives, and status-subcommands rewrites
  the active plans' lines that fail in the same change (ruled 2026-12-30,
  at the convert): one rule, and no warnings left standing on old lines
  - A status line is one of four: the tick line under a checked box, a
    `next:` line, which must follow an `as of <date>:` line, a dated Inbox
    entry, and a `blocked:` line. A lone `as of <date>:` line is a dated
    note, aged as today and not otherwise validated; `ele plan progress`
    writes the `as of` and `next:` pair (ruled 2026-12-30, in the review
    loop)
  - The rewrite turns `commit,` into `commit:`, an `as of <date>,` or
    `as of <date> (…)` before a `next:` into `as of <date>:`, and puts an
    `as of <date>:` line, dated from the plan file's last commit, before a
    `next:` that follows none. `ele plan tick` writes
    `asserted in the <name> commit:`, while `ele plan check` holds a tick
    line to `asserted <text>:`, the text saying where the claim was
    asserted and possibly wrapping onto the next line, so a tick naming a
    sha, a batch's or several repositories' commits, a `plan/item`, "this
    item's commit" or a run keeps its words, as `asserted in commit
    1d669ab:` in matt-pocock-port and `asserted at 148dbb6, and observed
    in …:` and `asserted on the user's runs …:` in checkpoint-cost do
  - rejected: every `as of` line a progress line needing a `next:`, because
    it would rewrite about 550 evidence lines into pairs
  - rejected: a marker such as `progress <date>:`, because it is a new
    spelling for users and skills to learn
  - rejected: validating only lines changed since the file's last commit,
    because in CI the file equals its commit and nothing would be checked
  - rejected: validating only plans created after the release, because the
    subcommands write into long-lived plans whose lines would go unchecked
- Each `ele plan tick|progress|inbox|block` call records the plan path and
  each field it changed, the item, the line before and the line after, in
  a per-session record file beside the checkpoint run file of the plan's
  repository, which no freeze removes or replaces, branch scope and a
  capped freeze included, and which `ele checkpoint log` clears (ruled
  2026-12-30, in the review loop). rereview-scope's classifier decision
  says how the record is read. With no session, as from a plain terminal
  or CI, a subcommand still writes the line and records nothing; `tick`
  does so until binary-tick, after which it refuses outside a checkpoint
  - rejected: the checkpoint run file's copies directory, because
    `freezeCopies` removes it on a branch-scope or capped freeze, which
    Pickup step 2's checkpoint is, and a start freeze replaces it
  - rejected: asking the vetoes before §12, because it puts back the
    question before the log that D3 removes
- Authoring a plan, in `/ele:plan new`, `convert` or `/ele:spec plans`'s
  drafts, writes no status line: a draft's `blocked:` lines are part of
  its design, reviewed by the loop. `--undo` reverts only a write the
  record file holds, so a veto given before the log; a veto given after
  it, as one answering §10's report is, reverts the listed line by hand
  from the before-text the list shows, as a reword's does (ruled
  2026-12-30, in the review loop)
- Hand edits that are not status writes stay by hand: dated notes,
  `/ele:plan` Pickup's untick of a closing action ticked early, which
  corrects an `ele plan check` warning and has no kebab name to address,
  and inbox triage's moves and deletes, which keep the entry's date and
  age (ruled 2026-12-30, in the review loop). `ele plan inbox` writes only
  a new entry
- `ele plan tick` reads the spec reviewer's per-item verdict, recorded
  through `ele checkpoint verdict` as the reviewer reports it at §4, only
  for an item whose tick claim was drafted, and refuses an item without a
  passing verdict. A claim or item the reviewer faults is fixed and goes
  back through §8's spec re-review, which a failing verdict always runs,
  as rereview-scope's decision says, and which records again; such an
  item is ticked in a step after §8's re-record, before §9, or §10 in a
  run tab, while the rest are ticked at §7 (ruled 2026-12-30, in the
  review loop). An item left short after a refusal takes
  `ele plan progress`, which supersedes its failing record.
  §12's log stays where it is (ruled 2026-12-30, at the convert). The
  record holds the claim's words with the verdict, a later record for the
  item replacing the earlier, and `tick` writes the recorded claim,
  refusing a `--claim` that differs from it. A verdict record stays out of
  the status-write replay, in its own file or under a `Kind` that
  internal/checkpoint `planFixKind` and `LastWrite` skip, every record
  keeping its `Sequence`, so a recorded verdict leaves a tick-only round
  wording
  - rejected: ticking a faulted item in the next checkpoint, because every
    faulted claim would cost a second pickup
  - rejected: moving the log write before §7 and reading the record,
    because it reorders §12 and needs a log rule version for a record
    written mid-run
  - rejected: settling the design at pickup, because the plan would start
    with a design question open
  - rejected: recording the verdict after §5's fixes, because the author's
    view of its own fix would stand in for the reviewer's
- A skill that calls a command an older `ele` lacks says what the older
  `ele` prints, a line starting `ele: unknown plan subcommand` or
  `ele: unknown checkpoint subcommand`, names the upgrade and stops. It
  raises no plugin minimum: trim's handshake covers hook calls only, and a
  skill's own Bash `ele` carries no handshake variable (ruled 2026-12-30,
  in the review loop)

## Actions

### Status lines

Run `go test -count=1 ./internal/plan/... ./cmd/ele/...`. Build the clone
with `task build`; on a scratch copy of an active plan, run each of
`dist/ele plan tick`, `progress`, `inbox` and `block`, with and without
`--undo` and `--remove`, and read the file back; `dist/ele plan check` on
it lists no status-line warning, and a hand-broken tick line, `next:` line,
Inbox date or `blocked:` list each draws one. Grep the skills
status-writers names for an instruction to hand-write a `next:` line, a
new Inbox entry, a `blocked:` line or a checkbox: none is left but Pickup's
untick of a closing action.

- [x] status-subcommands: build `ele plan tick`, `ele plan progress`,
      `ele plan inbox` and `ele plan block`, each writing its line in the
      fixed format and recording its write as this plan's provenance
      decision says, and `ele plan check` warning on a status line that
      does not match the format; rewrite the active plans' failing lines in
      the same change
  - `tick <path> <item> --claim <text> [--commit <name>]` checks the box
    and writes the `asserted in the <name> commit:` line, `<name>` the
    item's own unless a commit closing several items names its first;
    `progress <path> <item> --done <text> --next <text>` writes the dated
    pair; `inbox <path> <text>` writes `- <today>, <text>` through
    internal/plan `Inboxed`, the caller passing `from <source>: <words>`;
    `block <path> <item> <names>[; reason]` or `block <path> <item>
    --reason <text>` writes or extends the `blocked:` line, `--remove
    <names>` drops names, deleting the line when its last goes, and
    `--remove` with no names deletes the line. Each takes `--undo`,
    reverting the record file's last write to that item, or for `inbox`
    that entry
  - Pages: `.documentation/specs/design.md` Plans (the parse-and-report
    bullet D1 rejects), `docs/commands.md` (the four commands, and
    `ele plan check`'s warnings), `docs/plans.md` (the format, and that
    `ele plan check` names each line an old plan must change),
    `plugin/skills/plan/SKILL.md`'s format line; drop the two entries from
    cmd/ele `unbuiltCommands`
  - done when `task check FORCE=1` and `task audit` pass with a test per
    subcommand, `--remove`, `--reason` and `--undo` form, and per malformed
    line kind, each seen red, a test that a lone dated `as of` line draws
    no format warning, a test that each subcommand's field change is read
    back from the record file after a branch-scope freeze and a start
    freeze, a test that `ele checkpoint log` clears it, and a test that
    with no session each subcommand writes the line and records nothing;
    `dist/ele plan check` over every active plan lists no status-line
    warning after the rewrite; and `docs/commands.md`,
    `docs/plans.md` and design.md Plans describe the commands and format,
    each command's flags matching `dist/ele plan <command> --help`
  - as of 2026-12-30: premise check, read in the session since auto mode
    refused the explorer launch a hook rewrote: cmd/ele `planCommand`,
    `unbuiltCommands`, internal/plan `Inboxed` and its cmd/ele
    `overturnRun` caller, internal/checkpoint `RunFile` (an error with the
    session variable unset), `freezeCopies`, `startsRun` and `Append`'s run
    cleanup held as the Context gives them. The active plans held 33 tick
    lines spelled `commit,`, not 34, and 11 `next:` lines, not 12, 8 of them
    after no `as of <date>:` line
  - as of 2026-12-30: the record file is internal/checkpoint `WritesFile`,
    the run file plus `.writes`, swept with the run's other files after 7
    days unused. The looser tick form passes any tick entry with a colon
    after a word following `asserted`, so a hand break that leaves a colon in
    the claim draws no warning: seen on a scratch copy of rex-mode.md, where
    `asserted each sub-question …` passed on a later colon and
    `asserted: …` warned
  - asserted in the status-subcommands commit: the gate's audit, lint, lint-docs, test, test-omp, tidy-check and unused checks exit 0 over the change; cmd/ele tests per subcommand and per --remove, --reason and --undo form, and internal/plan tests per malformed status line kind and for a lone as of line, each seen red by mutation; the record file is read back after a branch-scope and a start freeze and is empty after ele checkpoint log; with no session each subcommand writes its line and records nothing; dist/ele plan check over every active plan lists no status-line warning; docs/commands.md and design.md Plans name each command's flags as dist/ele plan <command> --help prints them, and docs/plans.md gives the format and links them
- [x] status-writers: the skills that write a status line by hand write it
      through `ele plan tick|progress|inbox|block`, their questions kept:
      `/ele:wrap`'s inbox items and progress lines, plan-audit's `next:`
      line, `/ele:plan` Pickup's stopping progress line, and
      `/ele:spec plans`' `blocked:` line on a started plan. The hand edits
      this plan's decision keeps by hand stay so; the checkpoint's writes
      are veto-list's
  - Each skill says what an older `ele` prints, as this plan's older-`ele`
    decision words it, names the upgrade and stops
  - Pages: `plugin/skills/plan-audit/SKILL.md` and its references,
    `plugin/skills/plan/SKILL.md`, `plugin/skills/spec/SKILL.md`,
    `plugin/skills/wrap/SKILL.md`, `.documentation/specs/design.md` Plans,
    `docs/plans.md`
  - done when `task check FORCE=1` and `task audit` pass; a grep of the
    four skill folders finds no instruction to hand-write a `next:` line,
    a new Inbox entry, a `blocked:` line on a started plan or a checkbox,
    Pickup's untick of a closing action excepted; each skill calling a
    subcommand names what an older `ele` prints; and `docs/plans.md` and
    design.md Plans name the subcommands as the writers and the hand edits
    that stay
  - as of 2026-12-30: premise check: the writers the item names hold, but
    `/ele:spec plans`' started-plan `blocked:` write is implicit, in plans
    step 3's fix "with the user's approval". The four folders also held
    writers the item does not name, which the done-when's grep reaches and
    this item converts: plan-audit references/CANDIDATES.md Promote and
    plan-audit Open questions (new Inbox entries), plan-audit §9's
    `blocked:` fixes and spec `check` step 3. Pickup step 4's blocker
    removals go through `ele plan block --remove` too, their question kept
    for veto-list. wrap's and plan-audit §9's one-line progress and
    `next:` become `ele plan progress` pairs. Reword left as a note: the
    Context line on other skills' writers lists none of these. The closing
    action has no name, so `ele plan tick` cannot tick it
  - asserted in the status-writers commit: the gate's audit, lint, lint-docs, test (forced), test-omp, tidy-check and unused checks exit 0 over the final tree, the review's fixes included; a grep of plugin/skills/wrap, plan-audit, plan and spec finds no instruction to hand-write a next: line, a new Inbox entry, a blocked: line on a started plan or a checkbox but Pickup's untick of a closing action; wrap, plan-audit and its CANDIDATES.md, plan and spec call ele plan inbox, progress or block from the plan's checkout, in the forms dist/ele plan <command> --help prints, each naming the ele: unknown plan subcommand line an older ele prints; docs/plans.md and design.md Plans name these callers beside the hand edits that stay; skill text read, not run in a live session

### Checkpoint flow

Run `go test -count=1 ./internal/checkpoint/... ./cmd/ele/...` and the skill
lint. With `dist/ele` from `task build`, record a passing and a failing
verdict with `dist/ele checkpoint verdict` in a scratch session,
`CLAUDE_CODE_SESSION_ID` set, after a branch-scope freeze, then
`dist/ele plan tick` each item on a scratch plan: the failing one is
refused, the passing one written, and a `--claim` differing from the
recorded one refused. Read the checkpoint skill's §2, §4, §5, §7, §8, §9
and §10 and its PLAN.md and RUN-TAB.md against D2, D3 and D5: the tick
drafted before §4, no tick, progress, reword or blocker-removal question,
each listed with a veto, and no style lens on a plan file.

- [ ] claim-first: the checkpoint drafts each item's tick line before §4,
      the spec reviewer judging code and claim together, writes the tick
      through `ele plan tick`, and a tick so written is no fix §8
      re-reviews where freeze stored a fix kind
  - Pages: `plugin/skills/checkpoint/SKILL.md` §4, §7 and §8,
    `references/PLAN.md`, `references/RUN-TAB.md`,
    `.documentation/specs/checkpoint-and-ticket-audit.md` Checkpoint,
    `.documentation/specs/design.md` Checkpoint and ticket-audit,
    `docs/checkpoint-and-ticket-audit.md`
  - blocked: rereview-scope/wording-skip
  - after: 2027-01-07
  - A held tick, in `references/PLAN.md`, becomes one no `ele plan`
    subcommand recorded this session, so a tick written through
    `ele plan tick` is not held; the skill says what an older `ele`
    prints, as this plan's older-`ele` decision words it
  - done when `task check FORCE=1` and `task audit` pass; the checkpoint
    skill briefs the spec reviewer with the drafted tick line at §4,
    writes the tick through `ele plan tick` and, where freeze stored a
    kind, runs no §8 re-review for a tick alone; `references/PLAN.md`
    defines a held tick as above; and the spec and docs pages describe the
    tick drafted before review
- [ ] veto-list: the checkpoint and `/ele:plan` pickup's premise check
      apply ticks, progress lines, rewords and blocker removals and list
      each in the final report or commit question with a veto, writing
      every status line through `ele plan tick|progress|block`; inbox items
      and an added blocker keep their question, and `/ele:wrap` is
      unchanged
  - A veto reverts a status line as this plan's `--undo` decision says,
    through `--undo` before the log and by hand from the before-text the
    list shows after it, and a reword by hand from its before-text; pickup
    lists its premise-check writes in its start message too, before the
    work builds on them; under auto-pilot a reword still raises the commit
    question. The skill says what an older `ele` prints, as this plan's
    older-`ele` decision words it
  - Pages: `plugin/skills/checkpoint/SKILL.md` §7, §9 and §10,
    `references/PLAN.md`, `references/RUN-TAB.md`,
    `plugin/skills/plan/SKILL.md` Pickup step 4,
    `plugin/skills/super-agent/SKILL.md`,
    `.documentation/specs/checkpoint-and-ticket-audit.md`,
    `.documentation/specs/design.md` Plans,
    `.documentation/specs/super-agent.md` Tabs and the git gate,
    `docs/checkpoint-and-ticket-audit.md`, `docs/plans.md`,
    `docs/super-agent.md`
  - blocked: status-writers, claim-first
  - after: 2027-01-07
  - done when `task check FORCE=1` and `task audit` pass; the checkpoint
    and pickup skill text asks none of the four questions, lists each write
    with its veto and names its subcommand; a grep of `plugin/skills/`
    finds no instruction to hand-write a tick, a `next:` line, a new Inbox
    entry or a `blocked:` line on a started plan into an ele plan, dev's
    scratchpad mini plan being none; the spec and docs pages
    listed describe the veto list; and the user has reworded omp-support's
    Requirement 3 and omp-support/plan-todos where they rest on the
    progress-line question D3 removes
- [ ] plan-style-lens: the checkpoint's prose style lens skips plan files;
      `ele plan check`, the docs lint and the spec reviewer's judgement of
      plan items' claims still apply, and `/ele:plan new`'s review loop is
      unchanged
  - Pages: `plugin/skills/checkpoint/reviewers/conventions-prose.md`,
    `plugin/skills/checkpoint/SKILL.md` §2, §4 and §10,
    `.documentation/specs/checkpoint-and-ticket-audit.md`,
    `.documentation/specs/design.md` Plans,
    `docs/checkpoint-and-ticket-audit.md`
  - after: 2027-01-07
  - done when `task check FORCE=1` and `task audit` pass; the prose
    reviewer's file leaves plan files out of its Verdicts, and §4's and
    §10's done-whens accept a plan file with no prose verdict; and the
    spec and docs pages listed say plan files get no style review
- [ ] binary-tick: build `ele checkpoint verdict`, recording the spec
      reviewer's per-item verdict and claim at §4, and have `ele plan tick`
      write the tick line from that record and the item-name commit, the
      model drafting only the claim, as this plan's verdict decision says
  - as of 2026-12-30: since 1b1ba70, internal/checkpoint `planFixKind`
    replays every record in the `.writes` file since the reviewed freeze
    naming the plan and an item, whatever its `Kind`, and a record with no
    item lines fails `lonePlanItem` and makes the round behaviour, so a
    verdict recorded there would make each ticked round behaviour and
    claim-first's §8 skip never happen; `LastWrite` would pick a verdict as
    an item's last write for `--undo`. `keepCopies` stores the count of
    every record and `writesSince` drops each whose `Sequence` is at or
    below that count, so a `Sequence` skipping verdicts would drop a later
    tick from the replay
  - On a refusal the session writes a progress line through
    `ele plan progress`. Once this lands, `docs/commands.md` says
    `ele plan tick` works only inside a checkpoint
  - The verdict record is kept out of the status-write replay, as the
    verdict decision says
  - The log rises to version 6, whose rule refuses a skipped re-review
    while an item's recorded verdict fails in any repository the session
    froze; `verdict` joins cmd/ele `eleNotWork`, as checkpoint-cost's
    Decision has each `ele checkpoint` subcommand that writes only ele's own
    data do; the skill says what an older `ele` prints, as this plan's
    older-`ele` decision words it
  - Pages: `plugin/skills/checkpoint/SKILL.md` §4, §5, §7 and §8,
    `references/LOG.md`, `references/PLAN.md`, `references/RUN-TAB.md`,
    `.documentation/specs/checkpoint-and-ticket-audit.md`,
    `docs/checkpoint-and-ticket-audit.md`, `docs/commands.md`
    (`ele checkpoint verdict`, `ele plan tick`)
  - blocked: veto-list
  - after: 2027-01-07
  - done when `task check FORCE=1` and `task audit` pass with tests, each
    seen red, that `ele checkpoint verdict` stores a per-item verdict and
    claim in a branch-scope checkpoint and a later record replaces it, that
    `ele plan tick` refuses an item with no recorded verdict, with a
    failing one, with a `--claim` differing from the recorded one and with
    no session, and writes the line from a passing one, that
    `ele plan progress` on a refused item supersedes its failing record,
    that `ele checkpoint verdict` is not work to cmd/ele `eleNotWork`, that
    a recorded verdict leaves a round whose only change is a tick written
    through `ele plan tick` wording, that `ele plan tick --undo` after a
    recorded verdict reverts the tick, that with verdicts in the status-write
    record file a tick recorded after a verdict an earlier freeze counted
    still replays, and log tests that version 6 refuses a skipped re-review
    while an item's recorded verdict fails and version 5 does not; the
    checkpoint skill text records at §4 only for a drafted
    claim, records again after a spec re-review, and ticks a
    faulted-then-fixed item after §8 in its own checkpoint; the pages
    listed describe it; and `ele checkpoint verdict`'s flags in
    `docs/commands.md` match its `--help`

### Checkpoint flow, live

- [ ] status-live: a live pickup, with the clone's plugin and build
      installed by the user, shows R1 end to end
  - blocked: binary-tick, plan-style-lens
  - done when, in one live pickup whose plan holds a tick, a progress
    line, a reword and a settled blocker due, and whose plan file carries a
    seeded style fault, the checkpoint drafts the tick before its first
    review, asks none of the four questions, lists each in its final report
    with a veto, writes each status line through an `ele plan` subcommand
    and the tick through `ele plan tick` from its recorded verdict, and
    raises no style finding on the plan file; one listed write, vetoed
    after the checkpoint has logged, is reverted; and a live run tab's
    commit question lists its tick or its progress line, and any reword or
    blocker removal, each with its veto

### Remeasure

- [ ] remeasure: re-run the baseline's method and read the docs against
      the release R7 names
  - Waits on a release carrying R1, R2 and R3 and on 24 typed `/ele:plan`
    pickup cycles on it, run-tab cycles not counting. Restate the method's
    phase markers in `.documentation/research/ele-direction.md` for the new
    flow before the re-run, a skipped re-review counted as zero; run it
    from a script outside the repository; write the cycle's median agent
    time and each phase's median beside the baseline's here, with
    alignment tabs per item tab beside 1,133 to 306 and the plan-only share
    of commits beside 40%. A figure not lower goes to the user, who rules
    keep, revert or follow-up
  - Read `docs/`, `README.md`, `CONTRIBUTING.md`, `.documentation/specs/`
    and `plugin/reference/` against that release, and fix each page still
    describing behaviour R1 to R3 replaced
  - blocked: status-live, rereview-scope/wording-live,
    run-dispatch/dispatch-live
  - done when the figures sit here beside the baseline's with the number
    of cycles they rest on, at least 24, the restated phase markers are in
    the research file, the user has ruled on any figure not lower, and the
    release read and the pages read and fixed are listed here
  - as of 2026-12-31: R3's done-when, in
    `.documentation/plans/run-dispatch.md` and
    `.documentation/specs/ele-direction.md`, still asks that a live run
    record holds without opening a tab, the pre-filter the user ruled out
    of scope on 2026-12-31, so no release carries R3 as written, and the
    release this item and R7 wait on exists only once the user rewords R3;
    dispatch-live carries that reword as the user's

### Close

- [ ] Fold each Decision through
      `/ele:plan-audit close .documentation/plans/plan-status.md`, then what
      this plan built and its out-of-scope lines as `Not doing:` into the
      spec, run `ele plan done .documentation/plans/plan-status.md`, and
      delete this plan

## Inbox

- 2026-12-30, from ele-direction's plans checkpoint: spec D2 says a tick
  written through `ele plan tick` never needs a §8 re-review, and D4's
  "only when" list leaves out rereview-scope's fallback where freeze stores
  no fix kind; plan-status' decision on stored fix kinds narrows both, so
  fold that narrowing into D2 and D4 when the plan closes

## Out of scope
