---
kind: plan
created: 2026-12-30
spec: .documentation/specs/design.md
programme: claude-ephant:.documentation/specs/ele-direction.md
---

# skill-budget

## Why

Only SKILL.md is capped today, at 500 lines, and under that cap
super-agent grew to 6.3k words and checkpoint to 12.7k; both vendors'
prompting guides say current models follow instructions literally and that
contradictions and emphasis hurt. Once the deterministic steps move into
the binary, this plan sets a word budget per skill folder and a cap on
`plugin/reference/` in the skill lint, writes one style rule into the
agent-writing reference, and checks every skill against it once.

## Requirements

- R6: skills any capable model can follow
  - done when the skill lint fails a skill folder over its word budget and
    `plugin/reference/` over its cap, the style rule is in the
    agent-writing reference, and each skill folder passes the lint at its
    budget, with the style rule's four points checked once over every
    skill by the plan's review

## Context

- As of 2026-12-30: internal/skilllint `checkSkill` caps SKILL.md at
  `maxSkillLines`, 500, and nothing else; `walkMarkdown` already walks a
  skill folder's Markdown for `checkLinks`. `TestPluginSkills` runs `Check`
  over `plugin/skills` inside `task test`; nothing in the lint covers
  `plugin/reference/` but `CheckSections`
- As of 2026-12-30, words by whitespace token over each folder's Markdown:
  checkpoint 12,655, super-agent 6,362, review 5,651, plan 5,245,
  write-report 4,120, spec 3,671, plan-audit 3,670, ticket-audit 3,478,
  pr 3,375, diagnose 3,344, mine 2,576, recipe 2,181, dev 1,589, wrap
  1,579, remember 1,157, grill 1,087, research 923, setup 752, handoff
  505, recall 435, flag 359; `plugin/reference/` 10,176 over 11 files
- As of 2026-12-30: `plugin/reference/writing-for-agents.md` has the
  headings Context pointers, The two loads, The ladder, A completion
  criterion for every step, Leading words, Stating the positive, One
  source of truth, Sentences that change nothing and Credit. One source of
  truth says "Each meaning lives in one place", near one rule per concern;
  Stating the positive asks for the positive target beside any limit;
  Sentences that change nothing ends on a stronger word as the fix. None
  states scope, contradictions or shouted emphasis.
  `checkpoint/reviewers/conventions-prose.md` and `recipe/SKILL.md` read it

## Decisions

- D10: the skill lint caps each skill's total words, with budgets set from
  each skill's size after the deterministic steps move into the binary
  (D1, D3, D7), then held. All skill text follows one style rule: one rule
  per concern, scope stated, no contradictions, no shouted emphasis.
  Reason: only SKILL.md is capped today, at 500 lines, and super-agent grew
  to 6.3k words and checkpoint to 12.7k under that cap; both vendors'
  prompting guides say current models follow instructions literally and
  that contradictions and emphasis hurt
  - rejected: moving the steps with no budget, because size creeps back
    under a line cap alone
- D16: the word budget counts each skill's own folder, every Markdown file
  in it, and one total cap counts `plugin/reference/`.
  Reason: the skill lint already walks a skill's folder, and ticket-audit's
  cross-skill load goes with D8's merge
  - rejected: counting every file a skill loads, because the lint would
    have to resolve cross-skill paths
  - rejected: the folder only, because the shared reference files, 10,176
    words as of 2026-12-28, would grow unseen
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
- This plan's pages, from the spec's Plans line: `CONTRIBUTING.md`,
  `plugin/reference/writing-for-agents.md`; and
  `.documentation/specs/design.md` Doc checks, which word-budget changes
- The style sweep is the plan's review R6 names: style-findings reads every
  skill folder and `plugin/reference/` against the four points, and
  style-fixes fixes them, each contradiction's resolution asked of the
  user, since choosing which of two rules wins changes behaviour. The
  sweep is sized by the whole plugin, so each folder is read by a fresh
  reader and fixed in a change of its own
- A budget, and the cap, is the folder's word count when word-budget lands
  plus 10%, rounded up to the next 100. It is raised only in a change whose
  commit states the reason, and style-fixes lowers each folder's to its new
  count plus 10%, rounded the same way. The figures live in
  internal/skilllint, and `CONTRIBUTING.md` states the rule and names the
  identifier holding them, restating no figure (ruled 2026-12-30, in the
  review loop)
  - rejected: the exact count with no headroom, because every edit adding
    a sentence would touch the budget
- style-rule carries `after: 2027-01-07`: checkpoint's
  `reviewers/conventions-prose.md` reads `writing-for-agents.md`, so the
  rule changes the checkpoint's review inside the window D12 protects

## Actions

### Style rule

Run `task check FORCE=1`. Read `plugin/reference/writing-for-agents.md`:
each of the four points is a positive target with its limit beside it, and
none repeats One source of truth or contradicts Sentences that change
nothing.

- [ ] style-rule: write the style rule into
      `plugin/reference/writing-for-agents.md`: one rule per concern, scope
      stated, no contradictions, no shouted emphasis
  - One rule per concern extends One source of truth; each point is worded
    as the target to reach, its limit beside it, as Stating the positive
    asks
  - Pages: `plugin/reference/writing-for-agents.md`
  - after: 2027-01-07
  - done when the reference holds the four points, each a positive target
    with what it rules out beside it, and `task check FORCE=1` and
    `task audit` pass

### Budgets and sweep

Run `go test -count=1 ./internal/skilllint/...`. Read this plan's lists of
findings and fixes against every skill folder and `plugin/reference/`.

- [ ] word-budget: the skill lint fails a skill folder over its word
      budget and `plugin/reference/` over its cap, the budgets set as this
      plan's budget decision says once the deterministic steps have moved
  - A budget counts whitespace-separated tokens over every Markdown file
    in the folder, `assets/` included
  - Pages: `CONTRIBUTING.md` (the rule, and the internal/skilllint
    identifier holding the budgets), `.documentation/specs/design.md` Doc
    checks
  - blocked: plan-status/binary-tick, run-dispatch/boundary-align,
    run-dispatch/align-prefilter, trim/cuts, trim/launch-auto-mode
  - done when `task check FORCE=1` and `task audit` pass with
    internal/skilllint tests, each seen red, failing a folder one word over
    its budget, Markdown under `assets/` counting, `plugin/reference/` one
    word over its cap, a skill folder with no budget and a budget naming no
    folder; every skill folder and the real `plugin/reference/` pass at
    their budget and cap inside `task test`; and the pages listed describe
    the rule, restating no figure
- [ ] style-findings: read every skill folder and `plugin/reference/`
      against the style rule's four points once, and list each finding here
  - Contradictions are looked for within a folder, and between a folder
    and each `plugin/reference/` file it reads, listed under the skill;
    each finding whose fix changes behaviour, each contradiction included,
    names the spec and `docs/` page that describe the behaviour, or none.
    Each folder is read by a fresh reader. Two skills are not read against
    each other, since no single skill controls which others share its session
  - blocked: style-rule, word-budget
  - done when each skill folder and `plugin/reference/` is listed here with
    its findings, or none
- [ ] style-fixes: fix each finding style-findings listed, asking the user
      which rule wins for each contradiction, one folder a change
  - Pages: the spec and `docs/` pages style-findings names beside each
    finding
  - blocked: style-findings
  - done when each finding is listed here as fixed, or kept on the user's
    ruling with its reason, with the user's ruling for each contradiction
    and each named page updated in the same change; each budget is lowered
    as this plan's budget decision says and every skill folder passes it;
    the user was asked whether
    to run `task eval` over the swept plugin, its result or the decline
    listed here and any failing case fixed or ruled on; and
    `task check FORCE=1` and `task audit` pass

### Docs read

- [ ] budget-docs-read: read this plan's pages, and the pages style-fixes
      named, against a release carrying every item of this plan, and fix
      each page an item missed
  - blocked: style-fixes
  - done when the release read and the pages read and fixed are listed here

### Close

- [ ] Fold each Decision through
      `/ele:plan-audit close .documentation/plans/skill-budget.md`, then
      what this plan built and its out-of-scope lines as `Not doing:` into
      the spec, run `ele plan done .documentation/plans/skill-budget.md`,
      and delete this plan

## Inbox

## Out of scope
