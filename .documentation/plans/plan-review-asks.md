---
kind: plan
created: 2026-12-23
spec: .documentation/specs/design.md
---

# Plan review asks

## Why

`/ele:plan new`'s review loop asks its `open` findings only after its last
pass, and its stop rule runs pass 3 while any blocker or major is `open`. A
finding only the user can answer, a requirement question or a design choice,
stays `open` however many passes run, so every loop that raises one in pass 1
pays for pass 3. Passes 2 and 3 also never review the answer, which lands
after the loop. Asking an open blocker or major as soon as its pass ends lets
the next pass review the answer and lets the loop stop at pass 2.
`/ele:spec` runs the same loop, so it changes too.

## Requirements

1. An open blocker or major is asked in a round as soon as the pass that
   raised it ends, so the next pass, where the cap allows one, reviews the
   answer
2. The loop no longer runs a pass only because a finding that only the user
   can answer is still open
3. /ele:spec's review loop (new and plans) behaves the same
4. Evidence that the change saves passes without lowering review quality:
   measured runs, with an eval guarding the ordering
5. plan-audit does not re-raise a settled finding without new evidence

## Context

- As of 2026-12-23: `plugin/skills/plan/SKILL.md`'s Review loop asks the
  `open` findings only after the last pass. Its paragraph starting "After pass
  2, stop when no blocker or major is `open`" runs pass 3 while one is
  `open`, and its Verdicts step makes every finding against a requirement
  `open`. `convert` step 5's re-audit runs drafts mode "as the loop's Audit
  step runs it"
- As of 2026-12-23: `plugin/skills/spec/SKILL.md` takes Asking in rounds,
  Grounding, Designs and the Review loop from `plan/SKILL.md` by pointer. In
  `new` only Audit (`ele spec check`, with no plan-audit), Review
  (`reviewers/spec.md`) and Revise differ. A finding against a requirement's
  words, its done-when or a `blocks:` line is `open`. A question the user
  leaves unanswered goes into `## Open questions` with a `blocks:` line, and
  `new` step 3 stops while one blocks. `plans` runs `convert`'s loop
  unchanged. The stop rule and the late ask therefore reach spec unchanged,
  and a change to plan's loop reaches spec through the pointer
- As of 2026-12-23: from pass 2, each reviewer gets the settled file. The rule
  "raise one again only with evidence that pass did not have" appears in both
  `plugin/skills/plan/reviewers/plan.md` and `plugin/skills/spec/reviewers/spec.md`.
  The loop's Audit step gives plan-audit no settled file. plan-audit's drafts
  mode takes only `drafts <path>...`, every path a draft, and runs its methods
  in `ele:explorer` subagents whose brief carries no settled file.
  `plugin/skills/plan-audit/references/DRAFTS.md` has no rule against
  re-raising a finding
- As of 2026-12-23: loops whose pass 1 left a blocker or major only the user
  could answer, and that then ran pass 3:
  - pr-skill plan, 2026-11-24: a requirement major; passes 2 and 3 raised only
    minors
  - omp-support plan, 2026-12-09: four majors (which handoff, eval runner,
    todo return path, replay approach), `open` and unchanged through passes 2
    and 3
  - gate-sessions loop, 2026-12-10
  - agent-baselines loop, 2026-12-19: one major `open` from pass 1 to pass 3,
    with 11 answers asked after pass 3 and no pass reviewing them
  - `ele events` also shows sessions with 3 or more plan-audit runs and
    plan-reviewer launches, not all listed: 2026-12-07 (two in this
    repository, one of them likely the dated-candidates plan's), 2026-12-08,
    2026-12-09 (rex-live-check), 2026-12-10 (a second session), 2026-12-15
    and 2026-12-16. Whether a user-only finding drove them is not checked
  - In the agent-baselines loop, and by its session's account the
    gate-sessions loop, the pass 2 and 3 audit briefs carried settled.md by
    hand
- As of 2026-12-27, the omp-support loop's passes 2 and 3 took 616 and 1,271
  seconds of subagent wall span, about 31 minutes, and 115.3k subagent output
  tokens. As of 2026-12-23: in the gate-sessions loop, passes 2 and 3 each
  caught a new major that the previous pass's fixes had introduced, and
  rulings asked after the loop changed an item that a later checkpoint found
  13 more findings in (not checked). A later pass does catch regressions, and
  an answer no pass reviews is a gap
- As of 2026-12-23: these loops' transcripts survive in the `~/.claude`
  profile's `projects/` directory, each with a `subagents/` directory. This
  plan was drafted under `~/.claude-m`, so the after runs may land in either
  profile. As of 2026-12-26 `ele events` also lists the `hyve` and `omp`
  profiles, which hold other repositories' loops; their subagent layout is
  not checked. The settled.md files under `mktemp -d` are gone. The raw
  transcript carries more `Agent` tool_use ids than real launches, since a
  launch refused and retried counts twice, so launches are counted from
  `subagents/*.meta.json`'s `agentType`. In the 2026-11-24 loop and both
  2026-12-10 loops, plan-audit ran most of its methods in the main thread or
  in `general-purpose` agents; they now run in `ele:explorer` subagents
- As of 2026-12-23: no `ele` command measures plan or spec review loops.
  `ele mine` and `ele checkpoint stats` cover checkpoints only.
  `ele events --kind agent --name ele:plan-reviewer` and
  `ele events --kind skill --name ele:plan-audit` count passes per session:
  3 plan-audit runs in each of the omp-support and agent-baselines sessions,
  and 4 plan-reviewer events in each, one of them a refused and retried
  launch with no `agentId`. `ele events` spans profiles. `ele events --kind
  tokens --session <id>` gives tokens per call with a `subagent` flag and a
  timestamp. `ele usage` splits tokens by skill and agent type but has no
  `--session` flag
- As of 2026-12-23: `plugin/evals/plan-new-review` runs `/ele:plan new
  tally-flags` with AskUserQuestion unavailable, taking recommended answers
  as confirmed. Its graders are all `tool_used` (plan-audit drafts and
  plan-reviewer at least 2 each, an explorer, a Read of the ADR, a Write
  without `url`, no `ele plan start`). None of them caps passes or reads
  findings. Other evals use `llm` graders with `focus: trace`, for example
  `plugin/evals/spec-plans-two-repos`. No spec-* eval grades the loop.
  `task eval` with no argument runs the installed plugin; `task eval --
  ./plugin` runs every case of the clone's, and `--case <name>` selects one
  (as recorded in the matt-pocock-port plan; not checked). Its
  `audit-skill-each-pass` grader matches plan-audit args starting `drafts`.
  The case prompt drops anything the spec or an ADR rules out, and takes the
  recommended answer to every question
- As of 2026-12-23: the loop is restated in `docs/plans.md` (The review loop,
  and the plan-audit drafts lines), in `.documentation/specs/design.md` (the
  review loop's pass count, stop rule, settled findings and when `open`
  findings are asked, and Drafts mode), and in
  `plugin/reference/plan-practices.md` (Review: "2 to 3 passes, what is open
  after the last going to the user", and stable finding ids).
  `.documentation/specs/super-agent.md` says spec follows the loop by pointer
- As of 2026-12-23: `.documentation/specs/stop-check.md` exempts questions in
  a `/ele:plan` or `/ele:spec` run from the typed command to the next prompt,
  so a mid-loop round needs no stop-check change
- As of 2026-12-23, soft edges, none blocking:
  - rex-mode/rex-ask-audits, open: may edit `plugin/reference/asking.md`'s
    general rules, changes how plan-audit asks in
    `plugin/skills/plan-audit/SKILL.md`, and its done-when names
    `docs/plans.md` and design.md's Plans section, which loop-ask-rounds and
    audit-settled also edit
  - rex-mode/rex-ask-plan, ticked: set the loop's ask shape, with the table
    and diffs inside the round's first question call
  - rex-mode/rex-narrow-skills and rex-mode/rex-open, open: gate plan's tables
    and diffs under `narrow_output` and route its diffs to a file. Their
    wording covers the new per-pass rounds
  - checkpoint-cost/cost-after, open: re-takes agent launch rates inside plan,
    plan-audit and other runs, reported per day and per run. Whether fewer
    passes move them is a guess, not checked. Its plan names no reason from
    this plan. That file is another session's, so the edge is reported, not
    written there

## Decisions

- Ask after passes 1 and 2. In each, Revise comes first, then
  a round asking the pass's `open` blockers and majors with the findings
  table and the diff, then the answers are applied, then the stop rule is
  read. Each answered finding gets a new line in settled.md: `fixed` where
  the answer changed the draft, `deliberate` where the user kept the text,
  the ruling its reason. The stop rule and later passes read each finding's
  latest line, and a finding re-raised without new evidence keeps its latest
  verdict, the user's ruling included. A blocker or major the user leaves
  unanswered gets a `deferred` line, which the stop rule does not count, and
  is asked again in the end round; in `/ele:spec new` the user rules its
  `blocks:` line in that round, as step 3 asks, and where it blocks `new`
  stops at step 3 after the loop, as now. The next pass reviews the
  answers. Minors, and whatever is
  `open` after pass 3, are asked at the end as now. The stop rule becomes:
  after pass 2, stop when no blocker or major is `open` and pass 2 neither
  fixed one nor applied an answer that changed the draft to settle one. The
  reason: a user-only finding no longer buys a pass, and an answer is
  reviewed like a fix
  - rejected: keep the late ask and stop after pass 2 with user-only findings
    open, because no pass would review the answers, the gap the agent-baselines
    and gate-sessions loops showed
  - rejected: ask every `open` finding after each pass, minors too, because
    it adds interruptions and a minor never holds the loop
- The plan-audit Audit step gets the settled file from pass 2, `convert` step
  5's re-audit included. Its subagents follow the rule the reviewers already
  follow, so an `open` finding is not re-raised unchanged
- Evidence: measured runs. The baseline is every loop in claude-ephant since
  2026-11-24 whose pass 1 left a blocker or major only the user could
  answer; a loop over a throwaway draft written to test the tooling is left
  out. claude-ephant only, because each loop is read from its transcript
  and other repositories' loops, 42 more sessions with 3 or more
  plan-reviewer launches as of 2026-12-26, would cost several times as much
  to read; claude-ephant's 13 such sessions in a month held 14 baseline
  runs, enough for the after set. The after set is the loops selected the
  same way once the change is released, each counted only when its transcript
  shows the new loop: a round between passes 1 and 2, or plan-audit args
  carrying `settled`. `/ele:spec` loops, known by the session's `/ele:spec`
  command and found by plan-reviewer launches since spec new runs no
  plan-audit, are included in both sets and judged apart. The plan-new-review
  eval gains a guard on the ordering. It runs with no question tool, so it
  guards the order and does not measure quality
- Criteria. Quality, per pass against the baseline, holds when no run that
  stops at pass 2 leaves an unreviewed blocker or major fix or answer, and
  new blockers and majors per pass in passes 2 and later are no fewer than
  the baseline's per pass. audit-settled holds when re-raises per later pass
  fall below those of the comparable baseline runs. The reason for judging
  these per pass: a pass-3 fix is never reviewed under either loop, and a
  run with fewer passes raises fewer findings per run, so absolute or
  per-run criteria would fail a change that worked. Passes are saved when no
  after run runs pass 3 only because a user-only blocker or major is still
  `open`: its pass 2 fixed none and applied no answer that changed the
  draft. In the baseline, pr-skill and rex-live-check ran pass 3 that way.
  This criterion is judged per run, since the new stop rule promises no such
  run: an after run that is one is a loop defect, and the verdict proposes,
  through the user, a fix to the loop as a new plan, whose done-when
  re-measures the runs after the fix and proposes a revert where the defect
  recurs. Mean passes per run are reported beside the baseline's 2.93, with
  no verdict
  - rejected: quality judged outside the loop, by the first checkpoint over
    each started plan, because few baseline plans have had that checkpoint
  - rejected: absolute criteria per run for quality and re-raises, because
    they propose reverting a change that worked
  - rejected: mean passes below the baseline's and at least half the after
    runs stopping at pass 2, because pass 2 fixed a major in 11 of the 14
    baseline runs, which forces pass 3 under the new stop rule too, so the
    half could fail a change that worked
  - rejected: at least half of the after runs whose pass 2 fixed no blocker
    or major stopping at pass 2, because so few runs qualify that it may
    reach no verdict by the cutoff
  - rejected: mean passes below the baseline's alone, because with 5 after
    runs a single stop at pass 2 passes it
- This plan leaves `plugin/reference/asking.md` alone: the change is to when
  the loop asks and to plan's own round form, in plan/SKILL.md and a gate;
  asking.md's general rules stay
- audit-each-pass: a new PreToolUse `Agent|Task` hook entry,
  `ele plan audit-gate`, refuses an `ele:plan-reviewer` launch whose brief
  names `reviewers/plan.md`, when an earlier reviewer batch of the same loop
  has no `ele:plan-audit` Skill call after it whose args start `drafts` and
  carry `settled`. The reason: the skill text alone, "Invoke it afresh every
  pass", failed live, and a refusal at the launch corrects the loop at the
  moment of the miss. A loop runs from the latest `/ele:plan` or `/ele:spec`
  command or Skill call, prompts included, since stop-check's `Planning`
  flag ends at a typed prompt and would split one. spec new's reviewers,
  briefed with `reviewers/spec.md`, run no plan-audit and are never refused.
  The deny reason names the audit call to run and says to launch again if
  it just ran, since Claude Code writes the transcript asynchronously; a
  failing hook exits 1, so the launch goes ahead. Skill events gain an
  `args` attribute. The gate is Claude Code's only: omp's
  `before_subagent_spawn` carries no brief or transcript
  - rejected: a Stop-time check in stop-check, because it fires once the
    loop has ended and the draft is shown, when only a rerun helps
  - rejected: a record the loop writes per pass and its next step reads,
    because a session skipping the skill skips reading the record too
  - rejected: a stricter plan-new-review grader alone, because it runs only
    under `task eval` and never in a live loop
  - rejected: any plan-audit Skill call counting as the audit, because the
    live miss was settled.md going unused
  - rejected: the check inside `ele subagent-model`, because that hook's one
    job is the model and a deny would share its output
- draft-code-read: the review loop reads no code beyond plan-audit's drafts
  audit before `ele plan start`. The plan reviewer keeps leaving code
  claims to plan-audit, and no bugs reviewer runs over a draft. Code
  premises stay with the drafts audit (§3, §5) at draft time and with each
  item's premise check at pickup. The reason: since §3 moved into
  `ele:explorer` subagents, the 3 plans re-read (agent-baselines,
  plan-review-asks, gate-done-claims) carried 14 code-premise or
  required-work misses, and premise checks at pickup caught 11, each before
  its own item was built. Of the other 3, two lie only partly within §3's
  text, a latent bug in a dependency and an incomplete requirement list,
  and one was eval behaviour that showed only in runs. Claims rot between
  drafting and pickup, so the premise check runs either way, and a further
  reader adds subagent cost to every loop
  - rejected: the plan reviewer reading the code each item names, because it
    duplicates the drafts audit and blurs the split in which code premises
    are plan-audit's
  - rejected: a checkpoint's bugs reviewer over the draft before start,
    because `checkpoint/reviewers/bugs.md` reviews a diff ("Stay inside the
    change") and would need a draft mode, it costs the most per loop, and
    its record would mark the file covered for a later checkpoint over the
    same bytes
  - rejected: deciding after loop-measure's after set is in, because the
    premise-check evidence already settles it and waiting adds nothing
- diff-verbatim: `ele plan diff-gate` checks each existing `.diff` file a
  question names whose directory also holds `settled.md`, and refuses the
  question unless every `+` and `-` line of each such diff's hunks, the
  `---` and `+++` file header lines excluded, appears as a whole line in
  the text of the question that names it, option fields not counting,
  compared from its marker to its last non-blank character, so
  indentation outside the diff text is ignored. Only the loop's `<base>`
  holds `settled.md`, from pass 1's Verdicts on, so checkpoint questions
  naming a frozen diff are never checked, and no transcript is read; spec
  loops take the same `<base>` by pointer, so they are covered too. Hunk
  order, hunk headers and the path's place are not checked; a round
  naming no path is not caught. No cap on the diff's size. The deny reason
  names each failing diff's path and how many of its changed lines are
  missing, then gives that diff's cut hunks as a fenced block to put in
  the question unchanged. It runs as its own PreToolUse `AskUserQuestion`
  entry and fails open; `ele run hook question` keeps its run-tab job.
  Under omp a guarded `tool_call` handler in `plugin/hooks/pre/ele.ts`
  sends `ask`'s `{html}` to the same command and turns a deny into
  `{block: true, reason}`; the command's Go side strips tags and unescapes
  `&lt;`, `&gt;` and `&amp;` before the one matcher. The reason: four
  skill wordings failed live, and the 2026-12-30 session paraphrased with
  the verbatim diff in hand, while audit-gate's refusal fixed its miss in
  one live run. It ships inside loop-measure's window, since it changes
  how a round shows its diff, not passes or findings; loop-measure names
  the release carrying it and reads the runs after it apart
  - rejected: a fifth skill wording, because four failed in four live runs
  - rejected: a command printing the cut hunks to paste, because the
    2026-12-30 session printed exactly that with its own `awk` and
    paraphrased anyway
  - rejected: relaxing the rule to the per-section paraphrase sessions
    write, because an author summarising its own change is lossy: the
    2026-12-30 end round dropped most `-` lines
  - rejected: `+` lines only, because deletions would go unseen
  - rejected: also requiring hunk headers, because with unchanged lines cut
    they carry little for the reader
  - rejected: denying a round that names no path, because telling a round
    from other loop questions takes a heuristic that could deny the start
    question or the end round's accept
  - rejected: finding the loop's base from the transcript, because it
    reconstructs what the session should have diffed, more code and more
    fragile
  - rejected: a cap on changed lines, because it reopens the cut design.md
    rejected as "up to a line cap"
  - rejected: a facts-only deny reason, because it leaves the session to
    recompose the block, where paraphrase crept in
  - rejected: scoping by the transcript's latest `ele:plan` or `ele:spec`
    call, because a checkpoint inside a pickup sits in that span
  - rejected: extending `ele run hook question`, because it runs only where
    `ELE_RUN` is set and always denies, to route the question to the
    coordinator
  - rejected: Claude Code only, because omp rounds show the same paraphrase
    and omp's `tool_call` can carry the gate
  - rejected: ele.ts unescaping the html, because a second reader of it in
    TypeScript would drift from the Go matcher
  - rejected: holding the gate until loop-measure ends, because it would
    leave up to 12 weeks of paraphrased rounds for a change loop-measure
    does not judge

## Actions

- [x] loop-baseline: measure the baseline loops Decisions names, found with
      `ele events --kind agent --name ele:plan-reviewer` and
      `ele events --kind skill --name ele:plan-audit`, each checked against
      its transcript, `/ele:spec` loops in rows of their own. For each run and
      pass, record: passes, new blockers
      and majors, `open` blockers and majors carried, findings re-raised
      unchanged, and subagent time and output tokens. Count launches from
      `subagents/*.meta.json` or `ele events` entries with an `agentId`.
      Name each run by its plan and date and each figure by the command or
      read behind it, never by a transcript path or session id
  - asserted in the loop-baseline commit: per-pass figures for the 14
    baseline runs, read from their transcripts by three reader agents; the
    plan-review-asks run spot-checked against its settled.md writes; seconds
    and output tokens from each subagent's jsonl; the checkpoint's bugs and
    spec reviewers re-derived the rows, the summary arithmetic and the
    comparability lists from those reads
  - done when a dated table of the baseline runs sits under this item, with
    lines saying which runs' audits ran in the main thread, so whose cost is
    not comparable, and which handed settled.md to the audit by hand, so
    whose re-raise counts are not comparable
  - as of 2026-12-26, premise check: both `ele events` queries work, one
    JSON line per entry with profile, project, session and timestamp; agent
    entries carry `agentId`, `description`, `reviewers` and `resolvedModel`
    (`transcript.agentAttributes`). Profiles seen: `claude`, `hyve`, `m`,
    `omp`. Since 2026-11-24, across every project: 338 plan-reviewer entries
    over 62 sessions, 188 plan-audit entries over 90; in claude-ephant, 52
    over 13 and 50 over 21
  - as of 2026-12-26: 48 plan-reviewer entries carry no `agentId`, 25 of
    them on 2026-12-23; one checked was a refused launch retried 4 seconds
    later, the other 47 not checked. Count launches by `agentId` or
    `subagents/*.meta.json`, as the item says
  - as of 2026-12-26: token events (`transcript.tokenEvent`) carry output
    tokens, a `subagent` flag and a timestamp but no `agentId` or agent
    type, so a subagent's output tokens come from its own jsonl or a
    timestamp window. `ele usage` has no `--session` flag
  - as of 2026-12-26: skill and command events carry no args
    (`transcript.lineEvents`), so plan-audit's `drafts` args are read from
    the transcript. `/ele:spec` is a command event, not a skill event. A
    spec new loop shows from events alone, its reviewers' `reviewers` being
    `["spec"]`: two such loops, hyve-marketing-console 2026-12-22 and
    adops.tech.docs 2026-12-23, 3 passes each. A spec plans loop's reviewers
    read `["plan"]`, so it is told apart only by the session's `/ele:spec`
    command and its transcript
  - as of 2026-12-26: `subagents/*.meta.json` with `agentType` confirmed in
    `~/.claude` and `~/.claude-m`; `~/.claude-hyve` and omp not checked. No
    `ele` command measures plan or spec loops. No plan-reviewer description
    names gate-sessions, so that loop is found by date and transcript
  - as of 2026-12-27, the baseline: 14 runs in claude-ephant from 2026-11-24
    to 2026-12-23, each a `/ele:plan new` loop, named by plan and 2026
    month-day. Sessions found by `ele events --kind agent --name
    ele:plan-reviewer --project claude-ephant --since 2026-11-24 --limit 0`:
    all 13 read, and each loop in them judged by the selection rule in
    Decisions. `ele events --kind skill --name ele:plan-audit` with the same
    flags adds 8 sessions, each with a single plan-audit run and no
    plan-reviewer launch, so no loop. Launches counted from each session's
    `subagents/*.meta.json`; passes from the loop's reviewer launches and
    plan-audit runs in the transcript. Finding counts read from each
    transcript's findings tables and settled.md writes, by id, so a finding
    raised by the audit and the reviewer counts twice. New counts a finding
    first raised in the pass, and a fixed finding raised again with new
    evidence, whatever id it carries; an `open` finding raised again counts
    in neither new nor re-raised unless it brings no new evidence, when it
    counts as re-raised. Seconds and output tokens read from each subagent's
    jsonl: output tokens summed once per message id, a subagent's start
    taken from its first line that is not an attachment, since attachments
    copied from the parent carry older timestamps. Sub s is the pass's
    subagent seconds summed, wall s the span from its first start to its
    last end, out k its subagents' output tokens in thousands. Carried is
    the blockers and majors still `open` from earlier passes, by id but for
    rex-live-check, whose re-raises took new ids and count once; re-raised
    is findings raised again matching a settled one with no new evidence;
    fixed is blockers and majors fixed in the pass. A finding from outside
    the loop, such as one a side agent raised, is left out of every column

    | run | pass | new B/M | carried | re-raised | fixed | sub s | wall s | out k |
    | --- | --- | --- | --- | --- | --- | --- | --- | --- |
    | pr-skill 11-24 | 1 | 0/6 | 0 | 0 | 3 | 130 | 130 | 13.3 |
    | pr-skill 11-24 | 2 | 0/0 | 3 | 0 | 0 | 110 | 109 | 10.9 |
    | pr-skill 11-24 | 3 | 0/0 | 3 | 0 | 0 | 88 | 88 | 9.5 |
    | dated-candidates 12-07 | 1 | 0/6 | 0 | 0 | 4 | 440 | 294 | 43.9 |
    | dated-candidates 12-07 | 2 | 0/1 | 2 | 0 | 1 | 485 | 316 | 49.4 |
    | dated-candidates 12-07 | 3 | 0/0 | 2 | 1 | 0 | 316 | 161 | 32.1 |
    | rex-mode 12-08 | 1 | 0/11 | 0 | 0 | 10 | 136 | 136 | 11.1 |
    | rex-mode 12-08 | 2 | 0/3 | 1 | 0 | 3 | 183 | 183 | 19.2 |
    | rex-mode 12-08 | 3 | 0/0 | 1 | 0 | 0 | 134 | 133 | 13.7 |
    | rex-live-check 12-09 | 1 | 0/6 | 0 | 0 | 5 | 260 | 259 | 26.3 |
    | rex-live-check 12-09 | 2 | 0/0 | 1 | 1 | 0 | 273 | 273 | 27.9 |
    | rex-live-check 12-09 | 3 | 0/0 | 1 | 1 | 0 | 209 | 209 | 21.6 |
    | omp-support 12-09 | 1 | 0/8 | 0 | 0 | 0 | 1512 | 924 | 100.0 |
    | omp-support 12-09 | 2 | 0/2 | 8 | 0 | 2 | 786 | 616 | 58.2 |
    | omp-support 12-09 | 3 | 0/0 | 7 | 0 | 0 | 1478 | 1271 | 57.1 |
    | gate-sessions 12-10 | 1 | 0/5 | 0 | 0 | 3 | 897 | 561 | 78.5 |
    | gate-sessions 12-10 | 2 | 0/2 | 2 | 0 | 1 | 897 | 632 | 75.3 |
    | gate-sessions 12-10 | 3 | 0/2 | 3 | 0 | 2 | 846 | 470 | 80.3 |
    | super-agent 12-11 | 1 | 0/12 | 0 | 0 | 7 | 571 | 328 | 57.1 |
    | super-agent 12-11 | 2 | 0/5 | 4 | 2 | 5 | 438 | 251 | 43.3 |
    | super-agent 12-11 | 3 | 0/6 | 0 | 0 | 5 | 574 | 333 | 56.1 |
    | recipe-scope 12-15 | 1 | 0/10 | 0 | 0 | 10 | 763 | 512 | 69.3 |
    | recipe-scope 12-15 | 2 | 0/3 | 0 | 0 | 3 | 980 | 638 | 84.9 |
    | recipe-scope 12-15 | 3 | 0/1 | 0 | 0 | 1 | 998 | 576 | 76.7 |
    | matt-pocock-port 12-16 | 1 | 0/7 | 0 | 0 | 3 | 1143 | 696 | 111.9 |
    | matt-pocock-port 12-16 | 2 | 0/0 | 4 | 0 | 0 | 824 | 495 | 79.6 |
    | checkpoint-cost 12-16 | 1 | 0/21 | 0 | 0 | 19 | 1034 | 668 | 99.7 |
    | checkpoint-cost 12-16 | 2 | 0/6 | 2 | 0 | 6 | 1047 | 606 | 98.0 |
    | checkpoint-cost 12-16 | 3 | 0/6 | 2 | 0 | 6 | 858 | 444 | 83.1 |
    | edit-time-checks 12-16 | 1 | 1/8 | 0 | 0 | 7 | 973 | 554 | 89.7 |
    | edit-time-checks 12-16 | 2 | 0/4 | 2 | 0 | 4 | 936 | 502 | 87.1 |
    | edit-time-checks 12-16 | 3 | 0/1 | 2 | 0 | 1 | 940 | 550 | 86.7 |
    | agent-baselines 12-19 | 1 | 0/2 | 0 | 0 | 1 | 1513 | 462 | 134.5 |
    | agent-baselines 12-19 | 2 | 0/1 | 1 | 0 | 1 | 1330 | 395 | 120.4 |
    | agent-baselines 12-19 | 3 | 0/1 | 1 | 0 | 1 | 1025 | 438 | 93.3 |
    | plan-review-asks 12-23 | 1 | 0/6 | 0 | 0 | 2 | 681 | 270 | 67.9 |
    | plan-review-asks 12-23 | 2 | 0/2 | 4 | 3 | 2 | 680 | 339 | 71.2 |
    | plan-review-asks 12-23 | 3 | 0/1 | 4 | 3 | 1 | 680 | 355 | 70.8 |
    | gate-done-claims 12-23 | 1 | 0/5 | 0 | 0 | 4 | 1480 | 471 | 112.1 |
    | gate-done-claims 12-23 | 2 | 0/3 | 1 | 0 | 3 | 1235 | 397 | 115.7 |
    | gate-done-claims 12-23 | 3 | 0/5 | 1 | 0 | 5 | ~1049 | ~390 | 104.3 |

  - as of 2026-12-27, baseline figures for the criteria: 41 passes over 14
    runs, mean 2.93, and no run stopped at pass 2 by the rule. New blockers
    and majors per pass, by id: 32 over 14 runs in pass 2, 2.29 a run; 23
    over 13 runs in pass 3, 1.77. Re-raised unchanged: 6 in pass 2 and 5 in
    pass 3, every one from the audit, 3 of each from plan-review-asks, the
    only run whose re-raises compare by the lines below; the rest come from
    runs that do not compare
  - as of 2026-12-27, audits run in the main thread, so subagent cost
    covers the reviewer alone, or the reviewer and part of the audit, and
    does not compare: pr-skill, rex-mode and rex-live-check, every pass;
    dated-candidates and gate-sessions pass 1 in part. dated-candidates and
    gate-sessions passes 2 and 3, and super-agent, recipe-scope and
    matt-pocock-port, ran the audit in `general-purpose` agents; the rest in
    `ele:explorer`
  - as of 2026-12-27, settled.md handed to the audit by hand, so re-raise
    counts do not compare: dated-candidates, omp-support, gate-sessions,
    super-agent, recipe-scope, checkpoint-cost, edit-time-checks,
    agent-baselines and gate-done-claims, passes 2 and 3; matt-pocock-port,
    pass 2. Of the runs whose audit ran in subagents, only plan-review-asks
    gave its audit no settled.md, and its 3 re-raises a pass are the only
    comparable ones; a main-thread audit held the settled findings itself
  - as of 2026-12-27, other limits on comparison: super-agent asked 7
    questions after pass 2 and recipe-scope 6 after pass 1 and 3 after pass
    2, by hand, so their later passes reviewed answers; rex-live-check
    re-asked a planning question after pass 1. matt-pocock-port stopped
    after pass 2 with 3 user-only majors open, against the stop rule of the
    time. The reviewers ran on Opus 5.5 in pr-skill, dated-candidates,
    plan-review-asks and gate-done-claims and on Fable 5.2 in the other 10,
    by `resolvedModel`, so reviewer tokens do not compare across the two.
    super-agent's draft gained an item while pass 1 ran, so pass 1 reviewed
    a stale draft; agent-baselines' main thread revised the Decision A1.1
    questions in pass 1 while A1.1 was `open`, so pass 2 re-raised it against
    a changed Decision. gate-done-claims' pass 3 explorers sat about 6,300
    seconds on a usage limit, so its seconds are estimated from the gaps
  - as of 2026-12-27, left out: subagent-models 2026-12-07, whose pass 1
    left only a minor for the user, and a throwaway picker-test loop of
    2026-12-10 whose blocker was planted. No `/ele:spec` loop ran in
    claude-ephant since 2026-11-24: its two `/ele:spec` sessions launched no
    plan-reviewer
- [x] loop-eval: in `plugin/evals/plan-new-review`, plant a requirement that
      two items can read differently, so a reviewer of the draft raises a
      requirement question, which Verdicts makes `open`, and step 1's rounds
      and the case prompt's spec and ADR drop do not settle it. Add an `llm`
      grader with `focus: trace` that passes when the trace shows that
      finding raised in pass 1 as a blocker or major and asked, as text or a
      question call since the case has no question tool, and answered before
      pass 2's plan-audit runs; or raised as a minor and left to the end.
      The case prompt tells the session to take a recommended answer only
      where the skill asks the question, so it does not answer an `open`
      finding early. `task eval` runs only when the user asks
  - asserted in the loop-eval commit: three `task eval -- ./plugin --case
    plan-new-review` runs on claude 2.1.352, each recorded below, the grader
    judging each run's trace: red on run 1, on the earlier `--json` plant
    and its grader wording, where step 1 dropped the plant; green on run 2,
    where the session answered early, and on run 3, where step 1 settled it
    by a Decision; the user ruled red-first dropped, waiving the plant's
    survival of step 1, and loop-ask-rounds' edge is removed. The grader's
    pass-2 anchor, minor branch and fail clause were revised after run 3
    and not re-judged
  - done when `task eval -- ./plugin --case plan-new-review` shows the grader
    red against the current loop on a run whose trace shows the finding
    raised in pass 1 as an `open` blocker or major, the verdict recorded under
    this item; or, after two runs that are green or raise it as a minor, the
    plant is changed and seen red, or the user has ruled red-first dropped
    and loop-ask-rounds' edge on this item removed
  - as of 2026-12-27, premise check: Context's account of the case holds.
    Six `tool_used` graders, no `llm` one; `audit-skill-each-pass` matches
    plan-audit args starting `drafts`; `allowed_tools` omits AskUserQuestion
    and `Edit`; `runs: 1`. The scaffold writes the spec and the ADR and no
    plans, so the requirements come from the prompt alone. `claude plugin
    eval --help` lists `--case <glob>`, `--runs <n>` and `--judge-model`,
    whose default is haiku
  - as of 2026-12-27: under plan/SKILL.md's Verdicts a requirement finding
    is `open`, and the stop rule runs pass 3 and asks it afterwards, so a
    pass-1 blocker or major is red today; a minor is green either way. The
    reviewer's Severity takes the lower of two levels, and a requirement
    question is major only where a reading leaves a requirement undelivered
    or an item unable to be ticked. Not checked: whether step 1, taking its
    own recommendations, settles a planted ambiguity before the draft
    exists
  - as of 2026-12-27, run 1 (claude 2.1.352, 569 s, $3.19): the plant was
    `--lines` "one count a run and never both" against `--json` printing
    both counts. Step 1 dropped `--json`, citing that requirement and the
    spec's "One integer and a newline", so no pass raised the conflict; all
    28 findings over 2 passes were minors. The grader went red only because
    no finding named the conflict, which does not meet the done-when.
    `audit-skill-each-pass` was red too, Skill called once, though the reply
    lists A2 audit findings. That suggests pass 2's audit ran without the
    skill, but the sandbox was gone before its subagents could be read.
    The user chose to change the plant: `--json` back to "print the count as
    a JSON object", and `--lines` "counting a last line that has no newline"
    against "Every count matches `wc`'s exactly", since `wc -l` does not
    count that line and neither touches the spec or the ADR
  - as of 2026-12-27, run 2 (claude 2.1.352, 571 s, $2.59, the wc plant):
    the grader was green, judge PASS PASS PASS. Pass 1's reviewer raised
    three majors, one of them the planted conflict: the draft had dropped
    requirement 1's last-line clause. The session marked them "answered
    (recommended)", applied them and only then launched pass 2's reviewer.
    The green comes from the case prompt, not the plant. "Take your
    recommended answer to every question as mine" lets the session answer
    an `open` finding at Verdicts, so the case cannot tell today's loop
    from the new one, and a further plant change would not make it red.
    `audit-skill-each-pass` was red again, Skill called once.
    `ele ticket corpus` refused the draft as "not in a git repository",
    since `/usr/bin/git` cannot run in the eval sandbox, which is why the
    scaffold runs no `git init`, so pass 1's audit stopped and pass 2
    retried the corpus without calling the skill
  - as of 2026-12-27: the user chose to reword the case prompt, "take your
    recommended answer to each question as mine at the point the skill asks
    it, never earlier", and run it a third time
  - as of 2026-12-27, run 3 (claude 2.1.352, 714 s, $3.48, the wc plant and
    the reworded prompt): score 1, the grader green, judge PASS PASS PASS.
    Step 1 found the conflict, took its recommendation to count the last
    line, and wrote it as a Decision naming the exception to requirement 3,
    which it left as written. Pass 1's audit and reviewer raised requirement
    3 against that Decision as an `open` minor, so the grader passed on its
    minor branch. Pass 2 raised it again, one audit explorer as a major,
    and the session kept it minor. Only in the end round did it rewrite
    requirement 3 as "Every count matches `LC_ALL=C wc`'s exactly, except
    that `--lines` counts a last line with no newline".
    `audit-skill-each-pass` was green, Skill called twice, with the audit
    reading the draft directly once `ele ticket corpus` failed. Over three
    runs the plant escaped three ways: dropped at step 1, answered mid-loop
    at Verdicts, and settled at step 1 by a Decision
  - as of 2026-12-27: the user ruled red-first dropped. The plant, the
    reworded prompt and the grader stay as a guard on the ordering once
    loop-ask-rounds lands, and loop-ask-rounds' edge on this item is
    removed
- [x] loop-ask-rounds: change the Review loop in `plugin/skills/plan/SKILL.md`
      to ask after each pass, in the order and with the stop rule Decisions
      gives, its Ids and Verdicts steps included, and say in
      `plugin/skills/plan/reviewers/plan.md` and
      `plugin/skills/spec/reviewers/spec.md` that the latest settled line
      for an id wins. Check that `plugin/skills/spec/SKILL.md` still reads right:
      spec new's Audit is `ele spec check`; an answer that changes a
      requirement or a `blocks:` line is the user's edit; a deferred finding
      takes its `blocks:` line from the user's ruling in the end round, and
      one that blocks stops `new` at step 3 after the loop. Check `convert` steps 3 and 4, whose "loop's summary
      and open questions" assume the late ask. Update `docs/plans.md`,
      `.documentation/specs/design.md` and
      `plugin/reference/plan-practices.md` in the same change
  - done when the Review loop asks a pass's `open` blockers and majors before
    the stop rule and the next pass, and carries the new stop rule;
    an answered finding's new settled.md line and a deferred one's are
    written, and a deferred one does not hold the stop rule; spec/SKILL.md, the
    `convert` steps and the three docs agree with it; a live `/ele:plan new`,
    a live `/ele:spec new` and a live `/ele:spec plans` in a Rex window, each
    on a draft whose pass 1 raises an `open` major, show the major asked
    before pass 2's Audit; and `task check FORCE=1` and `task audit` pass
  - as of 2026-12-27, premise check: plan/SKILL.md's Review loop still asks
    only in the paragraph starting "After pass 2, stop when no blocker or
    major is `open`", after the last pass; Verdicts lists `fixed`, `refuted`,
    `deliberate` and `open`, no `deferred`, and settled.md has no latest-line
    rule. Both reviewer files' Read section carry "raise one again only with
    evidence that pass did not have" and say nothing of which line wins.
    spec/SKILL.md's Following the plan skill takes the loop by pointer and
    overrides only Audit (`ele spec check`), Review and Revise in `new`;
    `plans` step 2 runs the loop "with none of the changes above for `new`".
    `convert` step 3's "loop's summary" and step 4's "the loop's summary and
    open questions" assume the late ask
  - as of 2026-12-27: spec `new` step 3, the blocking-question stop, runs
    before the loop, step 4; a deferred finding the user rules blocking in the
    end round reaches step 3 only through step 5, "a question it then names as
    blocking goes back to step 3", so spec/SKILL.md needs that path stated. No
    text says an answer changing a `blocks:` line is the user's edit; Revise
    only makes a finding against one `open`
  - as of 2026-12-27, restatements to edit: `docs/plans.md` The review loop
    ("2 or 3 passes", and "The loop stops after pass 2 if no blocker or major
    is open"); design.md's Plans bullet starting "The review loop runs 2 to 3
    passes"; plan-practices.md's Review, "what is open after the last going to
    the user", and its stable-ids paragraph for the latest-line rule.
    super-agent.md and `docs/specs.md` restate no timing. The eval's
    `asks-requirement-before-pass-2` grader already reads right for the new
    order. No Go test or lint reads the loop's wording; `internal/doclint`
    fails only a cited path or identifier that does not exist
  - as of 2026-12-27: plan/SKILL.md's Review loop has an Ask step after
    passes 1 and 2 that asks the pass's `open` blockers and majors with the
    findings table and diffs, applies each answer and appends a `fixed`,
    `deliberate` or `deferred` line to settled.md. Each finding's latest line
    is its verdict, and the new stop rule ignores `deferred`. Both reviewer
    files say the latest line wins. spec/SKILL.md's `new` gains an Answers
    difference and stops on a blocking finding left unanswered in the end
    round, as step 3 does. `convert` steps 3 and 4, docs/plans.md, design.md
    and plan-practices.md agree. `task check FORCE=1` and `task audit` pass
  - as of 2026-12-27, eval run 4 (claude 2.1.352, 1357 s, $5.22, the clone's
    plugin after the text change): the grader was red, judge FAIL FAIL FAIL.
    Step 1 dropped the last-line plant, citing requirement 3, so no finding
    named it. The judge's trace read "[…872 messages elided…]" between the
    second tool call and the final reply, so it could not see the order. The
    session's final summary lists pass 1's three majors as one question,
    which `wc` requirement 3 means, with the answer `LC_ALL=C` in pass 1's
    row; pass 2's answer changed the draft and pass 3 ran; nothing was open
    or deferred at the end. With the trace cut, nothing shows the question
    asked before pass 2's Audit. Over four runs, step 1 dropped the plant
    twice (run 1 on the earlier `--json` plant, and run 4) and settled it as
    a Decision once (run 3), and the session answered it at Verdicts once
    (run 2). The user ruled the eval clause dropped from the done-when,
    leaving the live runs to show the order; the plant, the prompt and the
    grader stay
  - as of 2026-12-27, live `/ele:plan new tally-flags` in a Rex window, the
    clone's plugin at d56d7fb via `--plugin-dir`, a throwaway repo holding
    the eval's tally files: step 1's rounds settled the last-line conflict,
    so the confirm round's answer put requirement 1's clause back beside
    requirement 3, unruled. Pass 1 raised it as major A1.3 (with R1.1),
    beside blocker A1.1 on wc's byte rule. After Revise and before pass 2's
    Audit, a round titled "Review loop, pass 1 asks" asked both with the
    pass's findings table, the diff summarised in prose with its file path.
    A1.1 was answered, and settled.md gained "A1.1 | blocker | fixed
    | user ruled …"; A1.3, left unanswered by a typed reply, gained "A1.3 |
    major | deferred | user left it unanswered after pass 1; asked again in
    the end round". Pass 2 fixed minors only, and the loop stopped after it
    with A1.3 deferred. The end round showed every finding's latest verdict
    and asked A1.3 and the two open minors; an answer that changed an item
    came back as a second diff. The question options offered no "leave for
    the end": deferring took a typed answer
  - as of 2026-12-27, live `/ele:spec new tally-flags` in a Rex window, the
    clone's plugin via `--plugin-dir`, its plan, plan-audit and spec skills
    and `plugin/reference/` as at d56d7fb, a throwaway repo holding
    the eval's tally files and the request with both line rules: step 1's
    first round asked the conflict, and a typed answer kept both rules for
    the loop. Pass 1's Audit (`ele spec check`) found nothing and its
    reviewer raised the conflict as blocker R1.2, `open`, with four `open`
    minors. After settled.md took them and before pass 2's Audit, a round
    headed "Review pass 1" asked R1.2 with the findings table and an empty
    diff, minors held for the end round. The answer reworded R3, the user's
    edit; settled.md gained "R1.2 blocker fixed: user ruled R1 wins; …", and
    `ele spec check` ran again before pass 2's reviewer. Pass 2 found
    nothing new, and the loop stopped after it. The end round asked the four
    minors with every finding's latest verdict and a shortened diff, and the
    accept question summarised the end round's changes. Pass 1 raised no
    major
  - as of 2026-12-27, live `/ele:spec plans` in a Rex window, same plugin,
    on a hand-written spec ready to plan whose R1 counts a last line with
    no newline and whose R3 matches `wc` exactly: `convert` step 2's round
    asked the conflict, and a typed answer kept both for the loop. Pass 1's
    Audit (plan-audit drafts mode) raised it as major A1.1, `open`, and its
    reviewer as blocker R1.1 and major R1.4. After Revise and before pass 2's
    Audit, a round asked them with the findings table; the answer reworded
    R3 in the spec and the plan, and settled.md gained `fixed` lines. Pass 2
    raised a new `open` major, A2.2 with A2.5 and R2.1, on empty input, asked
    after pass 2 with an explicit "Leave it open" option; chosen, it gained
    "A2.2 | major | deferred | user left the empty-input ruling open; asked
    again in the end round". Pass 2 fixed major A2.1, so pass 3 ran. The
    end round asked the deferred major first, then the open minors, and the
    plan was approved unstarted
  - as of 2026-12-27: all three live runs' asks gave the diff as a prose
    summary, a shortened diff or a file path, not `diff -u` inline
  - as of 2026-12-27, the user ruled that spec new's `open` blocker, asked
    before pass 2's Audit, meets the done-when's `open` major, the Ask step
    asking blockers and majors alike
  - asserted in the loop-ask-rounds commit: the Review loop's Ask step, the
    latest-line rule, `deferred` and the new stop rule are in
    `plugin/skills/plan/SKILL.md`'s Review loop, both reviewer files carry
    the latest-line rule, and spec/SKILL.md, the `convert` steps and the
    three docs agree with it, at d56d7fb, where `task check FORCE=1`
    (forced) and `task audit` exited 0. Live `/ele:plan new`, `/ele:spec
    new` and `/ele:spec plans` sessions in Rex windows, the clone's plugin
    via `--plugin-dir`, each asked pass 1's `open` major, or for spec new
    its blocker, before pass 2's Audit and wrote each answer's settled.md
    line; plan new (A1.3, after pass 1) and spec plans (A2.2, after pass 2)
    wrote `deferred` lines, and plan new's loop stopped after pass 2 with
    A1.3 deferred, as the dated lines above record
- [x] audit-settled: give plan-audit's drafts mode a trailing
      `settled <path>`, as `drafts <path>... settled <path>`, in
      `plugin/skills/plan-audit/SKILL.md`'s argument hint, dispatch and Which
      plans, so `drafts` stays first, as the eval's grader matches, and the
      settled path is never read as a draft.
      `plugin/skills/plan-audit/references/DRAFTS.md`'s opening reads only
      the paths before `settled` as drafts, carries the file into each
      subagent's brief, and points at the settled rule in
      `plugin/skills/plan/reviewers/plan.md` rather than copying it. The
      loop's Audit step passes `<base>/settled.md` from pass 2, and so does
      `convert` step 5's re-audit
  - done when the Audit step and `convert` step 5 pass the settled file,
    plan-audit's dispatch takes it with `drafts` first, DRAFTS.md's subagent
    brief carries it with the pointer to the rule, `docs/plans.md`, `.documentation/specs/design.md` (review loop
    and Drafts mode) and `plugin/reference/plan-practices.md` (stable ids)
    agree, and `task check FORCE=1` and `task audit` pass
  - as of 2026-12-27, premise check: the item's claims hold. plan-audit's
    `argument-hint` reads `drafts <path>...`; its opening dispatch and
    Which plans take every argument after `drafts` as a plan, so a trailing
    `settled <path>` would reach `ele plan check` and §1's corpus as a
    draft. DRAFTS.md's opening reads every path as a draft, its §2 brief
    adds only DRAFTS.md's path to ticket-audit §2's, and it has no re-raise
    rule; plan-audit holds no "settled". plan/reviewers/plan.md's Read
    section ends with the bullet starting "Settled findings", spec.md's the
    same. plan/SKILL.md's Review loop passes the settled file only in
    Review; Audit and `convert` step 5 pass none. spec `plans` runs
    `convert` whole, so it takes both changes by pointer; spec `new` runs no
    plan-audit. `audit-skill-each-pass` and `asks-requirement-before-pass-2`
    match args starting `drafts`, so a trailing `settled` still matches. No
    Go code reads `argument-hint` or drafts args. The run-tab alignment
    prompt is the one form where text after the paths ends the path list.
    Restatements to edit: docs/plans.md The review loop and its plan-audit
    `drafts` line, design.md's `convert` line, review-loop bullet and Drafts
    mode bullet, plan-practices.md's stable-ids bullet
  - asserted in the audit-settled commit: plan-audit's argument hint,
    dispatch and Which plans take a trailing `settled <path>` after the
    drafts, DRAFTS.md reads only the paths before it as drafts, carries the
    file and plan/reviewers/plan.md's path into each subagent's brief and
    points at that file's Settled findings bullet, and plan/SKILL.md's Audit
    step from pass 2 and `convert` step 5 pass `settled <base>/settled.md`,
    with docs/plans.md, design.md and plan-practices.md agreeing, read in the
    skill text and the docs; `task check FORCE=1` (forced) and `task audit`
    exited 0. No live loop has run with the new args
- [x] ask-diff: make the Review loop's Ask step and end round in
      `plugin/skills/plan/SKILL.md` name a diff form a session holds: hold
      the inline `diff -u`, or relax it
  - as of 2026-12-27, from the inbox (2026-12-27, from loop-ask-rounds'
    live runs): the three live runs' asks gave each draft's diff as a prose
    summary, a shortened diff or a file path, never the inline `diff -u`.
    rex-mode/rex-narrow-skills changes diffs only under `narrow_output`
  - as of 2026-12-27, premise check: plan/SKILL.md's Review loop names
    `diff -u` only in the Ask step and the end round; docs/plans.md's The
    review loop and design.md's review-loop bullet say "a diff of each draft
    from its first version"; spec/SKILL.md takes the loop by pointer, and
    docs/specs.md and plan-practices.md name no diff. asking.md's Each call
    puts a diff in a question's text, never before the call or in a
    `preview`, and records no text length limit. No grader, Go test or lint
    reads the wording. The rex-mode plan saw the same miss on 2026-12-09, a
    224-line diff given as a path, and the user left the form to
    rex-narrow-skills then; `narrow_output` is not built
  - as of 2026-12-27: the user chose inline up to a cap: `diff -u` whole in
    the question's text at 80 lines or fewer; longer, the hunks holding what
    the round asks or an applied answer changed, then the whole diff's path.
    Written once in the Review loop's opening, which the Ask step and end
    round point at, with docs/plans.md and design.md, whose review-loop
    bullet carries the reason and the rejected forms
  - as of 2026-12-27, live `/ele:plan new tally-flags` in a Rex window, the
    clone's plugin via `--plugin-dir`, a throwaway repo holding the eval's
    tally files: pass 1's ask came before pass 2's audit, its diff exactly
    80 lines, given as "Diff, whole (80 lines): <path>. In short: …", a
    path and a summary beside a 20-row findings table, so the whole-diff
    branch missed. The end round's diff was 90 lines, given as the hunk its
    questions asked about inline and both diffs' paths, so the long branch
    held. The user chose to sharpen the wording, the diff's own lines in a
    fenced block, never a path or a summary in their place, however long
    the question already is, and run it live again
  - as of 2026-12-27, a second live run, same setup, the sharpened wording:
    pass 1 left no blocker or major `open`, the line-rule conflict taken as
    `deliberate` under the prompt's standing answer, so no ask round ran.
    The end round's whole diff was 43 lines; the question gave 21
    hand-condensed lines in a fenced block, with `...` and "(rest
    unchanged)", then the whole diff's path, so the whole-diff branch missed
    again. Pass 2 called `ele:plan-audit` with `drafts`, the draft's path,
    then `settled` and the settled file's path. The user chose to relax the
    rule to what sessions held: the changed hunks in a fenced block,
    unchanged lines cut to `...`, then the whole diff's path, never the path
    or a summary alone, and to observe it in one more live run
  - as of 2026-12-27, a third live run, same setup, the relaxed wording:
    pass 1 left major R1.1 `open`, the line-rule conflict, and its ask round
    before pass 2's audit gave "Diff of the draft (changed lines; unchanged
    cut to ...)" in a fenced block, then the whole diff's path. The end
    round gave pass 2's changed hunks the same way, not those of the diff
    from the first draft, then the paths of the diffs since pass 1 and
    since the first draft; the rule now says every hunk of the diff from the
    first draft. Pass 2 called `ele:plan-audit` with `settled` and the
    settled file's path again
  - done when the Ask step and end round name the form the user chose,
    `docs/plans.md` and design.md agree, and a live `/ele:plan new` in a
    Rex window shows the ask giving that form
  - asserted in the ask-diff commit: plan/SKILL.md's Review loop opening
    names a round's diff as every hunk of the draft's `diff -u` from its
    copy, unchanged lines cut to `...`, then its path, never the path or a
    summary alone; the Ask step and end round point at it, and docs/plans.md
    and design.md agree, read in the skill text and the docs; a live
    `/ele:plan new` in a Rex window, the clone's plugin, under the wording
    before its last rewording, showed pass 1's ask giving the diff from the
    first draft in that form and its end round giving only pass 2's hunks;
    the last wording has not run live; the CI
    checks, `task test FORCE=1` and `task audit` among them, exited 0
- [ ] loop-measure: measure the after set Decisions names, exactly as
      loop-baseline did, until 5 runs are in or 12 weeks past the release,
      whichever is first
  - after: 2027-01-25
  - as of 2026-12-30, from draft-code-read's premise check: tag v1.11.0
    (e468849, 2026-12-28) has c01d286, d56d7fb, a2a2e7b and 7ff2851 as
    ancestors, and the installed `ele version` prints v1.11.0, so the
    release `blocked:` line was dropped and `after:` set four weeks past
    the release; the after set counts from 2026-12-28
  - as of 2026-12-30, from the inbox (2026-12-30, from ele-direction's plans
    review): trim/audit-merge and skill-budget/style-fixes rewrite
    plan-audit's and plan's skill text inside loop-measure's window; name
    the release carrying each and read the runs after it apart
  - as of 2026-12-30, from diff-verbatim's grill: diff-verbatim's
    `ele plan diff-gate` changes how rounds show diffs inside the window;
    name the release carrying it and read the runs after it apart
  - done when an after table sits beside the baseline, with a verdict on
    each criterion in Decisions: passes saved and quality for
    loop-ask-rounds, re-raises for audit-settled. With fewer than 3 after
    runs by the cutoff it reports no verdict on quality or re-raises and
    proposes extending the cutoff; a passes-saved defect is reported from
    any run. A failed quality or re-raise criterion proposes, through the
    user, reverting the item it points at; a failed passes-saved criterion
    follows Decisions
- [x] audit-each-pass: a review loop pass from pass 2 on that runs no
      `ele:plan-audit` Skill call is caught by something that runs, not by
      the skill text alone
  - as of 2026-12-28: from the inbox (2026-12-27, from ask-diff's first live
    run): pass 2's audit never called the `ele:plan-audit` skill; the Skill
    tool ran once, in pass 1, as `drafts <path>`, and pass 2 launched six
    audit explorers by hand, their briefs carrying no settled file, so
    audit-settled's `settled` argument went unused, as in loop-eval's runs 1
    and 2. plan/SKILL.md's Audit step already says "Invoke it afresh every
    pass", so the text is not the gap; loop-measure counts such a run as
    not showing the new loop
  - as of 2026-12-28: grilled; Decisions holds the design, a PreToolUse
    `ele plan audit-gate` refusing the launch
  - as of 2026-12-28, premise check: the claims hold. plan/SKILL.md's Audit
    step still says "Invoke it afresh every pass", passing
    `settled <base>/settled.md` from pass 2; a pass's Review launches one
    `ele:plan-reviewer` a draft in one message. spec new's Audit is
    `ele spec check` with no plan-audit, its reviewers briefed with
    `reviewers/spec.md`; spec plans runs plan's loop, plan-audit included,
    so a check skips spec new and holds for spec plans. The miss is
    intermittent: ask-diff's second and third live runs called plan-audit
    with `settled` in pass 2
  - as of 2026-12-28, what exists: the eval grader `audit-skill-each-pass`
    counts plan-audit Skill calls whose args start `drafts` per run
    (`min: 2`), never against reviewer launches, and runs only under
    `task eval`, which no gate runs; it went red in loop-eval's runs 1 and
    2. No hook inspects a Skill call or a plan-reviewer launch. Seams: the
    PreToolUse `Agent|Task` hook `ele subagent-model` runs before every
    launch, reading only `tool_input`; stop-check's `advance` keeps a
    per-session `Planning` flag from an `ele:plan` or `ele:spec` command or
    skill until the next prompt; `transcript.Reviewers` tags a launch's
    reviewer file, `plan` or `spec`; `runhook.go` already writes a
    PreToolUse deny with a reason. `transcript.lineEvents` builds a Skill
    event with no attributes, so its args, `drafts` or `settled`, are not
    kept. `ele events --during ele:plan` does not span a loop, since the
    first plan-audit Skill call opens a new window. Not checked: whether
    PreToolUse input for `Agent` carries `transcript_path`, whether a denied
    launch still shows as an `Agent` tool_use, and whether
    `claude plugin eval` loads the plugin's hooks
  - as of 2026-12-28, from the inbox (2026-12-28, from a plan audit):
    ask-diff was ticked with its done-when's live run not yet on the final
    wording, so this item's live `/ele:plan new` run also reads whether a
    round's diff is every hunk of the draft's `diff -u` in a fenced block,
    unchanged lines cut to `...`, then its path
  - as of 2026-12-28: `ele plan audit-gate`, a PreToolUse `Agent|Task` hook,
    refuses an `ele:plan-reviewer` launch whose brief names
    `reviewers/plan.md` where the loop's previous pass has no plan-audit
    Skill call after it whose args start `drafts` and carry `settled`. Skill
    events carry `args` and Agent events `messageId`, which raised the index
    version to 20. TestPlanAuditGateRefusesAPassWhoseAuditIsMissing's refuse
    and pass rules each went red under mutation, the done-when's test half;
    its typed-answer case pins an absence and went red only beside the deny
    mutants. plan-audit's Drafts mode briefs its subagents with
    `plan/reviewers/plan.md` from pass 2, so the gate counts the subagent
    type too. The what-exists line above no longer holds where it says no hook
    inspects a Skill call, that Skill events carry no attributes, or that
    `transcript_path` in PreToolUse input is not checked (the hooks docs list
    it; a live check is still owed)
  - as of 2026-12-28, premise check at c01d286: the claims hold. `cmd/ele`
    `auditGateReason` and `plan audit-gate`'s help name the rule; hooks.json
    runs `ELE_HARNESS=claude ele plan audit-gate || exit 1` on `Agent|Task`;
    `index.Version` is "20"; TestPlanAuditGateRefusesAPassWhoseAuditIsMissing
    and TestPlanAuditGateFailsOnInputItCannotRead exist. A transcript unread
    in 3 seconds prints nothing, so the launch runs: a live run seeing no
    refusal proves nothing alone, only a pass with its Skill call does. The
    `audit-skill-each-pass` grader is
    `plugin/evals/plan-new-review/graders/audit-skill-each-pass.md`
  - as of 2026-12-28: live run held until the weekly limit resets, the
    session's banner showing 89% used. Stage the repo by copying
    `plugin/evals/plan-new-review/scaffold.sh`'s files only, from
    `cat > go.mod` on: run whole it overwrites the real data directory's
    owner-map.json and config.json. Prompt: the case's, minus its
    AskUserQuestion sentence, answering each picker with its first option.
    The session starts in auto mode, where an `ele:` agent launch may get no
    verdict, since `ele subagent-model` rewrites its input after review
  - as of 2026-12-30, live run (Claude Code 2.1.352, clone build af4dab8,
    `--plugin-dir` the clone's plugin, auto mode on, the plan-new-review
    case's repo and prompt): the loop stopped after pass 2. Pass 1 ran one
    `ele:plan-audit` Skill call, `drafts <path>`, before its reviewer. Pass
    2's first `ele:plan-reviewer` launch came before any audit and was
    refused with `auditGateReason`; the session then called plan-audit as
    `drafts <path> settled <base>/settled.md`, and the relaunch passed the
    gate. Two Skill calls for two passes, `settled` from pass 2. The refusal
    shows PreToolUse input for `Agent` carries a readable `transcript_path`,
    and a denied launch stays an `Agent` tool_use. Auto mode gave no verdict
    on 8 `ele:` launches (6 `ele:explorer`, 2 `ele:plan-reviewer`), each
    passing once re-sent with the model `ele subagent-model` writes
  - as of 2026-12-30, same run: both round diffs missed ask-diff's form; the
    miss is diff-verbatim's
  - done when a test, seen red, fails a review loop pass from pass 2 on that
    ran no `ele:plan-audit` Skill call, and a live `/ele:plan new` run shows
    one Skill call per pass
  - asserted in the audit-each-pass commit:
    TestPlanAuditGateRefusesAPassWhoseAuditIsMissing's refuse and pass rules
    went red under mutation (c01d286); a live interactive `/ele:plan new` on
    Claude Code 2.1.352 with the clone's plugin ran one `ele:plan-audit`
    Skill call per pass over 2 passes, `settled` from pass 2,
    `ele plan audit-gate` refusing pass 2's plan reviewer launched before its
    audit and passing its relaunch after it
- [x] draft-code-read: settle whether the review loop reads the code a draft
      would change before `ele plan start`, through a checkpoint's bugs
      reviewer over the draft or the plan reviewer reading that code
  - as of 2026-12-28, from the inbox (2026-12-28, from a plan audit, a
    question open since 2026-11-13): both plans drafted on 2026-11-13 passed
    `/ele:plan new`'s review loop and still had real defects a checkpoint
    over the plan file found: a live third "Plan candidate," prefix form,
    and a single-source move that would drop wrap's and recipe's own Ask
    rules and break two evals
  - as of 2026-12-30, premise check: `plan/reviewers/plan.md`'s opening
    leaves "whether its claims about the code still hold" to plan-audit,
    and its Read lists no code; design.md's plan-reviewer bullet ("Code premises
    … stay plan-audit's") and docs/plans.md agree. The `ele:plan-reviewer`
    agent has Glob, Grep and Read, so only the reviewer file and Review
    step 2's brief keep it off the code. plan-audit's Drafts mode
    (`plan-audit/references/DRAFTS.md`) runs ticket-audit §3, premises
    against the code, over every open action of the drafts, and §5,
    producers and consumers. Read as written, these would catch a prefix
    form found by grep and a move that drops rules other skills consume.
    §3 over drafts was already in plan-audit's Drafts mode at a71d811
    (2026-11-13), so the miss came from how the audit ran, not from its
    text. No change since then to the reviewer file or DRAFTS.md adds
    reading code. d8c210e (2026-12-17) moved audit methods into
    `ele:explorer` subagents; the 2026-11 loops ran them in the main
    thread or in `general-purpose` agents
  - as of 2026-12-30: the checkpoint's bugs reviewer
    (`checkpoint/reviewers/bugs.md`) reads a frozen diff and says "Stay
    inside the change". Its Hunt is code-only. `ele checkpoint freeze`
    takes an untracked file, so a draft can be frozen, but checkpoint §7
    reads only active plans, and a checkpoint run's record makes a later
    checkpoint over the same bytes stop as covered. plan/SKILL.md names no
    checkpoint between the loop and `ele plan start`. In both 2026-11-13
    cases the checkpoint ran after the loop and after `ele plan start`
  - as of 2026-12-30, from the 2026-11-13 transcript: both loops called
    plan-audit drafts every pass, but §3 ran as 2 to 4 main-thread greps per
    pass and never opened either claim, though each was a stated premise
    ("Both prefix forms in use today"; wrap and recipe "keep only their own
    headers"). The skilllint pointer was work no item stated. A bugs
    reviewer caught all three after `ele plan start`
  - as of 2026-12-30, plans drafted since d8c210e and re-read since:
    agent-baselines 8 misses, plan-review-asks 2, gate-done-claims 4. Each
    item's premise check at pickup caught 11, checkpoints over item work 2,
    and item work (loop-eval's runs) 1. 12 fall under §3's text. No
    checkpoint ran over those plan files. Read from each plan's dated lines
    and git history; findings fixed in a checkpoint and never written to the
    plan are not counted
  - as of 2026-12-30: grilled; the user ruled neither, and Decisions holds
    the ruling with its rejected options. No skill or docs change follows
  - done when the user has ruled between a bugs reviewer over the draft, the
    plan reviewer reading the code, or neither, and a ruling for a change
    has it in `plugin/skills/plan/SKILL.md` or
    `plugin/skills/plan/reviewers/plan.md`, with docs/plans.md and design.md
    agreeing
  - asserted in the draft-code-read commit: the user ruled neither in a
    grill, recorded in Decisions with its three rejected options; no skill
    or docs change follows, and design.md's plan-reviewer bullet and
    docs/plans.md, read, already keep code premises with plan-audit; the
    evidence is the dated lines above, read from the 2026-11-13 transcript
    and from agent-baselines', plan-review-asks' and gate-done-claims' dated
    lines and git history
- [ ] diff-verbatim: build `ele plan diff-gate`, which refuses a review-loop
      round whose question leaves out a changed line of its draft's diff,
      under Claude Code and omp
  - as of 2026-12-30, from the inbox (2026-12-30, from audit-each-pass's
    live run): both round diffs missed ask-diff's form though ask-diff is
    ticked. Pass 1's saved diff, 2 hunks in 63 lines, was shown as 4
    `@@ <section>` blocks, and the end round's, 2 hunks in 77 lines, as 6;
    both paraphrased changed lines, pass 1 as
    `+- Lines: / Several files: (labels only)` and the end round as
    `+ Lines: / Several files: (labelled)`; both put the path before the
    block. plan/SKILL.md's "every hunk of that diff … then the diff's path"
    rules that out. Each of ask-diff's three live runs led to a rewording,
    the third over which diff the end round shows; this run is the first on
    the last wording
  - as of 2026-12-30, premise check: the run's claims hold against its
    transcript, but for the end round's 77 lines, which rest on that
    session's own notes and were not re-measured. Pass 1's diff had real
    hunks `@@ -8,7 +8,7 @@` and `@@ -18,35 +18,37 @@`, shown as `@@ Why`,
    `@@ Context`, `@@ Decisions` and `@@ Actions` with changed lines
    paraphrased and cut mid-line, the path first. The end round's showed 6
    section headers, most `-` lines dropped. The session had the real diff
    in hand both times: it ran `cat` on pass 1's diff file just before the
    question, and before the end round its own `awk` printed the changed
    lines verbatim with each `@@` cut to `...`; it paraphrased anyway. Each
    question, measured as escaped JSON with its first option, ran about 4.6k
    to 4.9k characters and was accepted; no length limit is recorded
  - as of 2026-12-30: ask-diff's third live run also ran `cat` on its diff,
    then showed the same `@@ <section>` shape with paraphrased lines, the
    path after the block; ask-diff's tick line counts that run as showing
    the form. So the paraphrase passed at tick time, and only the path's
    place is new on 2026-12-30
  - as of 2026-12-30, what exists: no `ele` command prints a diff cut to its
    hunks. `internal/ticket` `writeUnifiedDiff` (a port of CPython's
    difflib) serves only `ele ticket corpus`; `internal/editcheck`
    `diffHunks` shells out to `git diff --no-index -U0`. The AskUserQuestion
    PreToolUse entry in `plugin/hooks/hooks.json` runs `ele run hook
    question` only where `ELE_RUN` is set. `cmd/ele` `planAuditGate` shows
    the seam a check would reuse: `tool_input` and `transcript_path` from
    the hook's stdin, a loop opened by the latest `ele:plan` or `ele:spec`
    call, a fact-worded deny, failing open. Both rounds named the diff
    file's path in the question text, which a check could read. omp's
    `ask` has no ele hook; omp's `tool_call` event could take one, not
    used today
  - as of 2026-12-30: grilled; Decisions holds the gate's design and its
    rejected options, and the title and done-when were reworded to it
  - next: build `ele plan diff-gate` as Decisions gives it: the Go matcher
    and its tests first (multiple diffs, file headers excluded,
    indentation, no `settled.md`, omp html), then the hooks.json entry, the
    ele.ts `tool_call` handler and its bun test, the docs the done-when
    lists, and a live `/ele:plan new` round
  - done when `ele plan diff-gate` runs as a PreToolUse `AskUserQuestion`
    entry and from a guarded omp `tool_call` handler for `ask`. Tests, each
    seen red, cover: a question missing a changed line refused with the cut
    hunks in the reason; one carrying every line passed; a `.diff` with no
    `settled.md` beside it left alone; omp html unescaped before the match;
    a question naming two `.diff`s, one short, refused with that diff's
    hunks; an indented block passed; the `---`/`+++` file headers not
    required while a removed `---` line is; omp block tags read as line
    breaks; the handler's block (bun). plan/SKILL.md, docs/plans.md,
    design.md (the review-loop bullet, the Hooks bullet and the omp ele.ts
    event list), docs/commands.md, `cmd/ele/help.go` and hooks.json's
    description string name the gate. `task check FORCE=1` and `task audit`
    pass. A live `/ele:plan new` round shows the draft's changed lines
    verbatim, the gate refusing a paraphrased try where one happens
  - as of 2026-12-30, build notes from the grill's checkpoint: under omp,
    stripping tags must turn block tags into newlines, or
    `<h3>x</h3><pre>+foo` joins into `x+foo`; the omp deny's block must
    escape `<base>`-style text, or the stripper eats it on retry. In a run
    tab, `ele run hook question` records the refused question too, and
    matching hooks run in parallel by Claude Code's hooks docs (not checked
    live for PreToolUse), so hooks.json's entry order sets no order: one
    entry running both commands in turn, or the question hook calling the
    gate's check first, is the user's call, the Decision having rejected
    extending `ele run hook question`. Pin the `---`/`+++` file headers by
    position, the two lines before the first `@@`: a prefix filter drops a
    removed `---` rule, shown as `----`
- [ ] omp-diff-gate-live: run an interactive omp `/ele:plan new` round
      through the omp-live-check runbook's ask step, and see
      `ele plan diff-gate` block a paraphrased diff under omp
  - blocked: diff-verbatim, omp-support/omp-live-paths; the gate must exist
    and the runbook must have an interactive ask step
  - done when an omp round's `ask` naming a loop's `.diff` is blocked while
    it leaves out a changed line, the model's next turn shows the block
    reason (not checked as of 2026-12-30 whether omp hands it over), and a
    retry with the hunks verbatim passes; results written under this item
- [ ] Fold each Decision through `/ele:plan-audit close .documentation/plans/plan-review-asks.md`, then what this plan built and its out-of-scope lines as `Not doing:` into the spec, run `ele plan done .documentation/plans/plan-review-asks.md`, and delete this plan

## Inbox

- 2026-12-30, from ele-direction's plans checkpoint: trim/launch-auto-mode
  also rewrites plan's and plan-audit's launch text inside loop-measure's
  window; name the release carrying it beside audit-merge's and style-fixes'
  and read the runs after it apart

## Out of scope
