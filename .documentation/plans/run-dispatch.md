---
kind: plan
created: 2026-12-30
spec: .documentation/specs/super-agent.md
programme: claude-ephant:.documentation/specs/ele-direction.md
---

# run-dispatch

## Why

Super-agent runs opened 1,133 alignment tabs against 306 item tabs as of
2026-12-27, and 92% of the verdicts were holds; the coordinator reloads a
Judge of about 2,210 words on every wake, and the run family's fix rate was
41%. This plan moves dispatch into the binary, `ele run wait` printing each
event's next `ele run` command and the message for the user, with
auto-pilot's eligibility as tested code; runs alignment only at boundaries;
replays the recorded verdicts to measure a pre-filter that records holds
without a session; and builds that pre-filter only on the user's ruling.

## Requirements

- R3: super-agent spends its sessions on outcomes, not on re-reading plans
  - done when a live run opens alignment only at boundaries, and
    `ele run wait` prints each event's next `ele run` command and message
    for the user; the replay of the recorded verdicts has its hit rate,
    and how many of the 184 misaligned verdicts the rule would have held,
    written in the plan, and the user ruled on building the pre-filter
    with both in hand

## Context

- As of 2026-12-30: cmd/ele `waitRun` prints internal/run `Attention`'s
  lines, one per event kind (`misaligned:`, `commit:`, `refused:`,
  `gone:`, `permission:`, `question`, `report from`) and per tab condition
  (`stale:`, `idle:`), plus `closed:` lines and a `Notes:` block. No line
  carries a next `ele run` command or a message for the user. Some kinds
  have no `ele run` step: a `permission:` line is the user's to answer in
  the tab, and `gone:` and the stale lines end in a question to the user
- As of 2026-12-30: the Judge is `plugin/skills/super-agent/SKILL.md`
  `## 3. Judge`, about 2,213 words of the skill's 6,362. Its auto-pilot
  eligibility is a paragraph and nine bullets there; cmd/ele `autoPilotMay`
  already refuses a commit question, a multi-select, an answer without a
  recommendation or `--cite`, a non-recommended answer without `--cite`, an
  answer no option holds, a `--cite` naming no requirement or decision, and
  any answer once the spec's hash differs from `ModeHash`. Prose only: the
  bullets on push or deploy, evidence, a refused commit, staying inside the
  item, ambiguity, a question asking leave to skip a test, gate or review,
  and that no timeout, error or silence is an answer
- As of 2026-12-30: alignment is per commit. internal/run `State.Alignment`
  with `State.Overtook` makes a tied plan due on any landed commit until a
  holds or ruled verdict answers for it, a verdict answering for every
  commit recorded before it; cmd/ele `alignRun` opens a read-only tab per
  checkout for a due plan and an `align-<n>` tab for a misaligned one;
  `SKILL.md` `## 4. Align` runs `ele run align` at every wake. Readers of
  `due` beside `alignRun`: cmd/ele `free`'s refusal, runhook's misaligned
  delivery, `ele run status`'s Alignment section and `ele run queue`
  through `owedAlignments`, `alignedRun`'s ruled path, which refuses a
  plan not due and takes its commit from what is owed, and `Attention`'s
  `misaligned:` line; `alignedRun` reads `State.Overtook` too. cmd/ele
  `doneRun` checks no alignment, and `alignRun` refuses an ended run
  (`liveRun`). internal/run parses no plan file:
  cmd/ele records ties as an `EventTies` event (`planTies`, `recordTies`),
  and internal/run `Landed` keeps only checkout, plan and sha
- As of 2026-12-30: cmd/ele `alignedRun` appends an `EventAligned` event
  with `Plan`, `Verdict` (`VerdictHolds`, `VerdictMisaligned`,
  `VerdictRuled`), `Text`, `Commit`, `Checkout` (the judging tab's, or the
  plan's for a ruling), `Path`
  and `Hash` to `<data>/runs/<id>/events.jsonl` (internal/run `ledgerName`,
  `Directory`). A commit event holds its sha, subject and checkout but no
  paths. The counts 2,189 and 184 are the spec's, as of 2026-12-27; not
  checked here
- As of 2026-12-30: `.documentation/specs/super-agent.md` has no
  `## Alignment` heading: alignment is the `**Alignment.**` paragraph under
  `## Push queue`, ending "Nothing narrower is safe to derive: which of the
  tied plans a commit touches is what the pass is for". internal/doclint
  `Code` extracts paths and `pkg.Ident` citations from docs and specs

## Decisions

- D6: `ele run align` records holds without a session when a commit
  touches nothing the plan cites: paths, `blocked:` targets, identifiers.
  Alignment runs only at boundaries: when an item other plans wait on is
  ticked, once per batch, or when `ele run done` is tried. The pre-filter
  is built only once a replay of the 2,189 recorded verdicts has measured
  its hit rate and how many of the 184 misaligned it would have held, and
  the user has ruled on building it.
  Reason: 92% of verdicts were holds, and fixing misalignments fed more
  plan commits
  - rejected: the super-agent spec's Alignment rule, "Nothing narrower is
    safe to derive", and that only a read-only session records a verdict,
    because the verdicts show most passes were derivable
  - rejected: dropping alignment tabs, because drift between plans would
    go unseen until pickup
- D7: super-agent's Judge dispatch moves into the binary. `ele run wait`
  prints each event's next `ele run` command and the message for the user,
  and the auto-pilot eligibility rule becomes tested code. The skill keeps
  only judgement calls. Reason: the run family's fix rate was 41% (30 of 73
  commits) as of 2026-12-27, the Judge is about 2,210 words loaded on every
  coordinator wake, and dispatch in the binary is a prerequisite for a
  coordinator that is not Claude
  - rejected: keeping the prose Judge, because its drift shows in that fix
    rate
- D13: run-dispatch's D7 and D6 items come before super-agent/two-repo-run
  runs again. When this spec's plans are started, `/ele:spec plans`
  proposes a `blocked:` line on two-repo-run naming those run-dispatch
  items, written on the user's approval. The user rewords the super-agent
  plan's Requirement 11 and two-repo-run's done-when when D6 lands. Reason:
  a run before them tests a dispatch and an alignment rule about to change
  - rejected: finishing super-agent's open items first, because their tests
    of the prose Judge and per-commit alignment would go stale
- D17: each item's done-when asserts behaviour at a boundary. The
  programme's time effect is measured once, at R7, by the method
  `.documentation/research/ele-direction.md` records; no new measuring
  command is built. Reason: D8 moves self-measurement out of plan work, and
  none of the outcome measures has an ele command today
  - rejected: building measuring commands (a paths field in the checkpoint
    log, a fix-kind field, a run statistics command), because
    self-measuring code is what D8 trims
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
  `.documentation/specs/super-agent.md`, `docs/commands.md`,
  `docs/plans.md`, `docs/super-agent.md`
- A batch is a plan group: alignment runs when a group's last item is
  ticked, and for a plan without groups when every action but the closing
  one is ticked (ruled 2026-12-30, at the convert). Super-agent already
  treats a group as a package and stops at its end for the user's pass. The
  run's end is a boundary too, so no commit goes unaligned: `ele run done`
  refuses while a tied plan has commits no verdict answers for, recording
  that the end was tried so `ele run align` opens their passes, and an
  abort leaves them listed in `ele run status --run <id>`. A plan whose
  misaligned verdict stands stays due between boundaries, so the user can
  rule it at any time (ruled 2026-12-30, in the review loop)
  - rejected: once per `ele run wait` wake, because a busy run wakes often
    and the count would stay near today's
  - rejected: at each push-queue flush, because a run that pushes rarely
    would drift unseen
- A pass at a boundary answers for every commit landed for the plan since
  its last answering verdict, and its prompt and plan-audit's alignment
  text name that range, not the last commit alone. A run whose ledger
  predates the change has its unanswered commits fall due at the first
  boundary `ele run commit` marks, a waited-on tick counting once
  `ele run align` or `spawn` has recorded the waited-on items with the
  ties, or when `ele run done` is tried
- The pre-filter judges at a boundary, over every commit a verdict there
  would answer for: those landed for tied plans since the plan's last
  answering verdict. It records holds only when none of them touches what
  the plan cites, as the plan stood at each commit. An identifier is what
  internal/doclint `Code` would extract. `Code` reads only Go under `cmd/`
  and `internal/` and errors where either is missing, so a checkout where
  `Code` errors, or a plan with a backticked identifier-shaped span `Code`
  does not read, is not pre-filtered: its tab opens. The replay measures
  the same rule, from a script outside the repository, as D17 has no
  command built for it
- A coordinator meeting an older `ele` knows it by a wait line with no
  message under it, since every line prints one after judge-dispatch and a
  message-only line such as `permission:` prints no command by design; the
  skill names the upgrade and stops. It raises no plugin minimum:
  trim's handshake covers hook calls only, and the skill's own Bash `ele`
  carries no handshake variable (ruled 2026-12-30, in the review loop)

## Actions

### Dispatch and boundaries

Run `go test -count=1 ./internal/run/... ./cmd/ele/...`. With `dist/ele`
from `task build`, load a fixture ledger, with no end event, into a
scratch `ELE_HOME` and run `dist/ele run wait --for 1s`: each line prints
its message, and its next `ele run` command where it has one. Feed the
ledger a commit ticking no waited-on item and ending no group, then one
ticking a waited-on item, then a group's last tick: `dist/ele run status`
shows no plan due, the waiting plans due, the tied plans due; `dist/ele
run done` then refuses while a plan has unanswered commits, and
`dist/ele run align` after it opens each such plan's pass.

- [x] judge-dispatch: `ele run wait` prints, under each line, the message
      for the user and the next `ele run` command where the line has one,
      and cmd/ele `autoPilotMay` takes each eligibility bullet a rule can
      decide; the Judge keeps only the judgement calls, each named
  - The skill meets an older `ele` as this plan's older-`ele` decision
    says; `ele run status` prints each open line's message and next
    command too, so a coordinator resuming after `/clear` reads them there
  - Pages: `plugin/skills/super-agent/SKILL.md` `## 1. Start or resume`,
    `## 2. Wait` and `## 3. Judge`, `.documentation/specs/super-agent.md`
    Tab hooks,
    Coordinator, Auto-pilot and In the plugin, `docs/commands.md`
    (`ele run wait`, `ele run answer`), `docs/super-agent.md`
  - done when `task check FORCE=1` and `task audit` pass with a test per
    line kind `Attention` prints, tab conditions, `closed:` lines and the
    `Notes:` block included, each seen red, that `ele run wait` prints its
    message and its next command where it has one, a test, seen red, that
    `ele run status` prints the same for each open line, and a test per
    eligibility rule moved into `autoPilotMay`,
    each seen red; the plan lists each line kind as command printed,
    message only or judgement kept, and each of the nine eligibility
    bullets as moved or kept, with the reason for each kept; the Judge
    section holds no dispatch an event's printed command already gives,
    and the skill names a wait line with no message as an older `ele`; and
    the pages listed describe it
  - as of 2026-12-30, premise check: the Context's wait lines omit one,
    `stale: <tab> is finished and its window would not close`, from
    internal/run `Unclosed`, which cmd/ele `waitRun` prints; and
    cmd/ele `autoPilotMay` also refuses, with `--cite`, a spec `readSpec`
    cannot read, and any answer where `fileHash` finds no spec
  - as of 2026-12-30, line kinds: command printed for `question`
    (`ele run answer --run <id> <qid> -- "<label>"`), `report from` and the
    `idle:` lines reported and not committed or committed short of done
    (`ele run status --run <id> --tab <tab>`), `misaligned:`
    (`ele run align --run <id>`) and `closed:` (`ele run next --run <id>`);
    message only for `commit:` in its three forms, `refused:`, `gone:`,
    `permission:`, the `idle:` lines with neither a report nor a question
    and with no verdict, each `stale:` line, the window that would not close
    included, and each note under `Notes:`. Judgement kept in the Judge,
    each under its line: whether auto-pilot answers a question; a report's
    keep lines and steps only the user can take; whether a tab whose commit
    was made outside can close; what a refusal asks of the user; what to ask
    at each `idle:`, `gone:` and `stale:` line, since `ele run close`,
    `ele run abort` or a reopened item runs only on the user's answer; and
    the second ring of an undelivered answer, which is `SendMessage`
  - as of 2026-12-30, the nine eligibility bullets: moved, the multi-select
    and commit-question bullets, already in `autoPilotMay`; moved, a
    refused commit's question, which `autoPilotMay` now refuses by its
    options `Retry` and `Hold`; moved, no timeout, error or silence as an
    answer, which `ele run answer` already holds by needing an open
    question and an answer's text. Kept, because each turns on what the
    question means, which no rule over its text and options reads: no push,
    deploy, tracker write, live infrastructure or requirement change, its
    permission-prompt clause dropped since no question reaches a permission
    prompt; no question asking for evidence, an acceptance or a ruling only
    the user gives; no leave to skip a test, a gate or a review; the step
    inside the tab's item; and no ambiguity that changes the result
  - asserted in the judge-dispatch commit: at the command boundary: cmd/ele
    `TestRunWaitReturnsOnEachCallForTheCoordinator` has a row per line kind
    `Attention` prints, each printing its `tell:` and, for a question, a
    report and the misaligned line, its `next:`, the `Notes:` block's
    `tell:` included; `TestRunWaitClosesAFinishedTabAndNoOther` shows
    `closed:` for a writing and a read-only tab with `next: ele run next`
    and the idle no-verdict line,
    `TestRunWaitTellsOnceOfAWindowThatWouldNotClose` the unclosed window and
    `TestRunCloseClosesATabThatCommittedShortOfDoneWhichWaitLeaves` the
    short-commit line with its `--tab` next;
    `TestRunStatusPrintsEachTabFromTheLedgerAlone` shows `ele run status`'s
    `Open:` with each open question, permission wait, idle and stale line,
    told or not, a stopped tab read as idle from its transcript under both
    `Tabs:` and `Open:` and a gone tab's question left out, and
    `TestRunSpawnRefusesAMisalignedPlanUntilItChangesOrTheUserRules` the
    standing misaligned line with `next: ele run align`, gone once the plan
    changes or the run ends; `TestRunAnswerByAutoPilotRefuses` refuses the
    `Retry`/`Hold` question and
    `TestRunAnswerByAutoPilotTakesAQuestionWithAnOptionBesideRetryAndHold`
    takes one with a third option; each seen red under a mutation of the
    code it covers. `task check FORCE=1` and `task audit` pass
- [x] boundary-align: a tied plan falls due only when an item other plans
      wait on is ticked, a batch ends or `ele run done` is tried, and
      `ele run align` runs at those boundaries over the commits each pass
      answers for, `ele run wait` printing it as the next command only
      there
  - asserted in the boundary-align commit: `task check FORCE=1` and
    `task audit` green at the working tree; fold, `ele run commit`, `wait`,
    `align`, `aligned` and `done` tests each seen red by `ele mutate` (41
    mutations) at internal/run `State.Alignment` and `Alignment.Ruled` and
    the cmd/ele command boundaries; no live run made
  - cmd/ele records on the `ties` event the items other plans wait on, and
    `ele run commit` marks a tick that is a boundary, judged from the plan
    file it commits, on its `commit-pending` and `commit` events and
    internal/run `Landed`, so a short commit or an `align-<n>` commit ticks
    nothing; `State.Alignment` changes and `State.Overtook` does not, and
    every reader of `due` follows (`alignRun`, `free`, runhook,
    `owedAlignments` for `ele run status` and `ele run queue`,
    `alignedRun`'s ruled path and its `Overtook` read, `Attention`);
    `ele run done` refuses as this plan's batch decision says; the super-agent
    spec's `**Alignment.**` paragraph is rewritten, its "Nothing narrower is
    safe to derive" sentence gone
  - Pages: `plugin/skills/super-agent/SKILL.md` `## 4. Align` and
    `## 8. End`, `plugin/skills/plan-audit/SKILL.md` (the alignment pass's
    range), `.documentation/specs/super-agent.md` Push queue, Run ledger
    and In the plugin, `docs/commands.md` (Specs and runs, `ele run done`),
    `docs/plans.md` (groups as alignment boundaries), `docs/super-agent.md`
  - done when `task check FORCE=1` and `task audit` pass with tests, each
    seen red, that a commit ticking no waited-on item and ending no batch
    makes no plan due, a short commit on a waited-on item makes none due,
    a tick of a waited-on item makes each waiting plan due, a group's last
    tick makes the tied plans due, the last open action of an ungrouped
    plan's ticking does the same, a short commit recorded before its
    `ele run commit` event ticks nothing, `ele run done` refuses while a
    plan has unanswered commits and `ele run align` then opens each such
    plan's pass, `ele run aligned … ruled` between boundaries is refused
    for a plan with no standing misaligned verdict and accepted for one
    whose misaligned verdict stands, `ele run wait` prints `ele run align`
    under a boundary `commit:` line, a `misaligned:` line and a `closed:`
    line and under no other `commit:` line, a pass's prompt names the
    range of commits it answers for, and a ledger written before the change
    folds with its unanswered commits due at the first boundary; the
    spec's Alignment paragraph no
    longer says nothing narrower is safe to derive; the pages listed
    describe it; and the user has reworded the super-agent plan's
    Requirement 11 and two-repo-run's done-when (D13)
  - as of 2026-12-30, premise check at 068cfa7: the commit logic is in
    internal/run `State.applyToTab`, not `Fold`, which only applies each
    event; a commit event carries no item, and `Short` alone cannot tell a
    tick from a non-tick, since a second commit of an item already ticked is
    not short and a commit made outside `ele run commit` has no `By`; a
    group's end turns on items ticked before the run, which no ledger event
    holds; an ungrouped plan with open items is refused by internal/spec
    `Spec.ReadyToRun`, so that case is reachable only below `openGate`;
    `closed:` printed only `ele run next`; the pass prompt named one commit
    in one checkout; readers of `due` the body does not name: cmd/ele
    `nextRun` through `free`, and `writeRunOpen` and session start through
    `owedAlignments`
  - as of 2026-12-30, the build, which the body was reworded to at the
    tick: cmd/ele `tickRefusal` decides the boundary from the plan file
    `ele run commit` commits, the group's last open action or, with no
    group, the last open action other than the closing one, or an item in
    internal/run `State.Waits`, which cmd/ele `planWaits` records on the
    `ties` event; the mark rides on the
    `commit-pending` and `commit` events as `Boundary` and on
    internal/run `Landed`, so `Landed` gains no item or short mark and
    `State.Overtook` is unchanged; `State.Alignment` names the last tied
    boundary and gives `Alignment.Range`, the tied commits past those a
    verdict on the plan answers for, and `Alignment.Ruled`, what a ruling
    answers for; `ele run done` appends `end-tried`
    (`State.EndTried`); an ended run counts every commit as a boundary, so
    `ele run status` lists what an abort left; `closed:` names `ele run
    align` while a plan is due (internal/run `Closed`)

### Replay

- [x] verdict-replay: replay the recorded alignment verdicts against the
      reference pre-filter, as this plan's pre-filter decision words it,
      and bring the figures to the user for a ruling on building it
  - From a script in the session scratchpad over
    `<data>/runs/*/events.jsonl`, diffing each commit a verdict answered
    for in the commit event's checkout, against the plan as of that commit;
    nothing is added to the repository. The script matches identifiers by
    a copy of internal/doclint `Code`'s rule, since a script outside the
    module cannot import it; a verdict whose checkout makes `Code` error,
    or whose plan holds an identifier-shaped span `Code` does not read,
    counts as unreplayable. The hit rate is the share of the recorded holds
    verdicts the rule would have recorded without a session. The recorded
    verdicts answered for the commits landed before each tab opened,
    usually fewer than a group's batch the rule will judge, so the hit rate
    is an upper bound
  - done when the replay's verdict count, its hit rate with the upper-bound
    caveat beside it, how many of the misaligned verdicts the rule would
    have recorded as holds, what was observed in them, with the full list
    by commit and plan shown to the user from the scratchpad, how many
    verdicts and how many of the misaligned could not be replayed, and the
    rule as replayed (how a path, a `blocked:` target and an identifier are
    matched) are written here, dated, and the user has ruled on building
    the pre-filter with them in hand
  - as of 2026-12-30, the replay: 3,200 verdicts from the 8 of 11 runs'
    ledgers holding any, 2026-12-12 to 2026-12-30, 2,905 holds and 295
    misaligned (to 2026-12-27 UTC, 2,200 verdicts and 185 misaligned,
    against the spec's 2,189 and 184), each over the commits it answered
    for: those the run recorded for a tied plan between the plan's last
    holds or ruled verdict and the tab's spawn, ties as they stood at the
    verdict. The rule as decided records 0 holds, since
    no verdict is replayable: `Code` errors for 1,839 (1,649 holds, 190
    misaligned), each in a checkout without both `cmd/` and `internal/`, and
    the plan of every other but 14 holds an identifier-shaped span `Code`
    does not read, 1,347 (1,248, 99), each holding at least 7 such spans
    (median 96), such as an identifier named without its package, `decision`
    from the closing action ele writes (in 1,240), a file name with no `/`,
    a `pkg.Ident` from a package `Code` does not index, a table, column or
    config name, or an identifier wrapped onto the line after its package;
    13 (7, 6) name a plan file not in history at a commit, and 1 holds
    verdict answered for no commit, an earlier verdict having answered for
    its range
  - as of 2026-12-30, two looser variants, measured for the ruling: with
    the unread-span exclusion waived, 987 of the 2,905 holds (34.0%) are
    recorded without a session, and 28 of the 99 replayable misaligned are
    recorded as holds; with `Code`'s error waived too, matching paths,
    `blocked:` targets and the plan's own file alone where it errors, 2,002
    (68.9%), and 90 of the 289 replayable misaligned. Each hit rate is an
    upper bound: 2,700 verdicts answered for one commit, fewer than the
    batch a boundary judges. 1,405 holds and 104 misaligned answered only
    for commits in another checkout, where no path or identifier can match
  - as of 2026-12-30, the misaligned the variants would have held, read by
    hand: 20 of the first variant's 28 are a premise the plan's text states,
    changed by a commit touching nothing it cites: a deploy another plan
    records as done, a decision or measurement recorded in another plan's
    file, a `blocked:` line dropped elsewhere, or code the plan names by
    `file:line` or in prose rather than in a form `Code` reads; the other 8
    are a standing defect the judged commit did not touch, such as a
    contradicted ruling or a rule misstated against the code. The second
    variant's other 62 hold both kinds, 5 of them a `blocked:` line naming a
    done item, which `ele plan check` flags
  - as of 2026-12-30, the rule as replayed, from a test overlaid into
    internal/doclint with `go test -overlay`, so it calls `Code` and
    internal/run `Fold` themselves, nothing added to the repository: a path
    matches a changed file equal to it or under it, in the plan's own
    checkout; a `blocked:` target matches a commit in the target's checkout
    whose diff of the target plan's file changes a line of the named item,
    old or new; an identifier matches a changed line of a Go file directly
    in its package (for a `pkg.Ident`, any `internal/` directory with the
    package's name) that names any part of its dotted name after the
    package, or falls inside the declaration of the first such part or a
    method on it; a commit changing the plan's own file always matches. The
    plan is read as of the commit in its own checkout, and otherwise as of
    its checkout's last commit before the commit's time
  - asserted in the verdict-replay commit: the figures above, from a
    scratchpad replay of the 3,200 recorded verdicts through the real `Code`
    and `Fold`, each recomputed from its output by two reviewers; the user
    ruled on 2026-12-31 against building the pre-filter with them and the
    held list's path in hand

### Dispatch, live

- [ ] dispatch-live: a live super-agent run, with the clone's plugin and
      build installed by the user, the coordinator loading the clone's
      plugin, shows R3
  - blocked: this run cannot show it; the user starts a new super-agent
    run under task dev with the clone's plugin once this run ends, or
    rewords the done-when
  - done when, in one live run over a spec the user names with two tied
    plans, read back from its ledger and the coordinator's transcript, at
    least one alignment pass opened
    at a boundary and none elsewhere, and `ele run wait` printed each
    recorded event's message and its next command where it has one
  - as of 2026-12-31: the run started 2026-12-30 over
    `.documentation/specs/ele-direction.md` cannot show it: its hooks call
    `ele` v1.11.0 from `PATH` and its coordinator loads the plugin at
    v1.11.0's commit, both older than judge-dispatch and boundary-align.
    That plugin's super-agent skill names no `tell:` line; addf269,
    boundary-align's commit, which ended its group, carries no boundary
    mark in the run's ledger; and an alignment tab opened after each of the
    run's 8 commits, including 068cfa7, judge-dispatch's, which ends no
    group and which no plan of the run waits on
  - as of 2026-12-31: this run still cannot show it, though its later part
    runs the new build: `ele` on `PATH` is 1976437 since 03:30Z, and the
    coordinator restarted at 03:49Z in a session loading the plugin at
    1976437. Since then `ele run wait` printed a `tell:` under each line the
    coordinator read, and a `next:` under the report of the tab working
    trim's pr-merge, its commit question and the idle line for its commit
    short of done (`ele run status --tab <tab>`, `ele run answer …`); the
    commit line, no boundary, carried none. That tab's commits 7c7bdc0 and
    83b412a, made outside `ele run commit`, and bac5b8d, committed short of
    done, carry no `boundary` mark, and no alignment tab opened after any of
    them. No boundary fell after 03:30Z, so no pass opened at one, and
    the run's earlier part opened a pass after each commit, so none
    elsewhere fails for the run as a whole. Premise check at bac5b8d:
    `Taskfile.yml` `dev` installs the clone's `ele` and runs
    `claude --plugin-dir ./plugin`; cmd/ele `startRun` records
    `--plugin-dir` and `tabLaunch`, through `tabGate.openTab`, hands it to
    every tab; internal/run `Event.Boundary` is the `boundary` key on both
    commit events; internal/run `Line` prints `tell:` and `next:`;
    `plugin/skills/super-agent/SKILL.md` reads a line with no `tell:` as an
    older `ele`; cmd/ele `alignRun` opens a read-only pass only for a plan
    `due` finds due, and, for one a standing misaligned verdict keeps due,
    between boundaries too, an `align-<n>` tab that edits the plan, unless a
    writing tab is live in its checkout
  - as of 2026-12-31: once this run ends, the user runs `task dev`, then
    `/ele:super-agent` over a spec they name with two tied plans, naming
    the clone's `plugin/` as the tabs' plugin directory so
    `ele run start --plugin-dir` hands it to every tab, and the ledger and
    the coordinator's transcript are read back against the done-when; or
    the user rewords the done-when to read this run from the coordinator's
    03:49Z restart, where trying `ele run done` once no tab is live makes
    every commit before it a boundary, and the `ele run align` its refusal
    names opens the passes they owe. That window has had no tick that
    another plan waits on or that ends its batch, so it would show the
    run's end as a boundary but not cmd/ele `commitRun`'s boundary mark:
    whether that shows R3 is the user's ruling
  - as of 2026-12-31: t21 found nothing new: a107a4a, t20's commit short
    of done, carries no boundary mark and no alignment tab opened after it;
    no code changed since the premise check at bac5b8d
  - next: once a new run starts on the clone's build, remove the blocked:
    line and read its ledger and the coordinator's transcript against the
    done-when

### Docs read

- [ ] dispatch-docs-read: read this plan's pages, and `docs/commands.md`
      for every `ele run` command the items changed (`wait`, `align`,
      `aligned`, `answer`, `done`, `status`, `queue`), against a release
      carrying dispatch-live's build, and fix each page an item missed
  - blocked: dispatch-live
  - done when the release read and the pages read and fixed are listed here

### Close

- [ ] Fold each Decision through
      `/ele:plan-audit close .documentation/plans/run-dispatch.md`, then
      what this plan built and its out-of-scope lines as `Not doing:` into
      the spec, run `ele plan done .documentation/plans/run-dispatch.md`,
      and delete this plan

## Inbox

## Out of scope

- align-prefilter, `ele run align` recording a holds verdict at a boundary
  without a tab when no commit it answers for touches anything a tied plan
  cites: the replay found the decided rule records no holds, and its looser
  forms record as holds about 30% of the misaligned verdicts each could
  replay (28 of 99, 90 of 289) (ruled 2026-12-31, from verdict-replay)
