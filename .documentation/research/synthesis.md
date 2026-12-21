# Synthesis: a second pass over the three reports

Written 2026-12-16 against ele at `main` 380e5de; the measurements began at
32ce8cf, with 380e5de's change still uncommitted in the tree. It checks
`pstack.md`, `determinism.md` and `consolidation.md` against their primary
sources, says what they missed and where they disagree, ranks their ideas in
one list, and merges their open questions.
The goal it ranks against: ele as the one tool replacing the separate
plugins and skill packs, beginning with Matt Pocock's skills, with code more
deterministic and precise, less time and fewer tokens, and no drop in
quality.

Every figure from ele's data was re-measured on 2026-12-16, unless a report
is named beside it, and describes the data as it was then. Re-measure before
building on one.

## How this pass was done

- **ele's data, re-measured by me.** `ele checkpoint stats --since 90d`; a
  script over `logs/checkpoints.jsonl` (2,832 records, 23,944 findings,
  2026-10-15 to 2026-12-16; the log grew by one record since
  `determinism.md` read it); `ele events --kind tokens --since 2026-11-16`
  with and without `--during checkpoint`; `ele events --kind skill`,
  `--kind command`, `--kind agent` and `--kind injection --name skills`;
  `ele usage --since 60d`; the user's guard-hook logs.
- **ele's code and plans, read by me.** `plugin/hooks/hooks.json`, the
  checkpoint skill and its reviewer files, `internal/skilllint`,
  `internal/checkpoint`, `.documentation/plans/`, the plan candidates in
  `ele context`, and each "ele lacks" grep re-run.
- **The three source repositories, read by one agent each**, briefed to
  treat the reports as possibly wrong: pstack at 65f7ce60 (0.15.51), the
  Matt Pocock skills at 4cf254e against the installed 1.3.1, and
  claude-code-best-practice at 9d8d16f9. I spot-checked each agent's
  sharpest findings against the files before using them.
- **Claude Code's own documentation**, read by an agent at
  `code.claude.com/docs/en/` (hooks, skills, sub-agents, memory,
  tools-reference, prompt-caching, costs, monitoring-usage,
  plugins/components), with Claude Code 2.1.345 installed. It read about two
  thirds of the hooks page, so an item it did not find is "not seen", not
  "not documented".
- **Flavio Copes's post**, fetched once.

What this pass did not check is listed at the end.

One limit applies to every figure taken with `ele events --during
checkpoint`. A window opens only at a main-thread skill call or typed
command named checkpoint, and since 2026-11-16 there are 504 of those (328
in the `claude` profile, 156 in `hyve`, 20 in `omp`) against 1,172
checkpoints logged. A probe by this pass's own reviewer put 486 of the
1,127 logged checkpoints it could match to a main-thread call inside a
window (43%). The rest open no window, and their tokens are not counted as
checkpoint's. Of the 641 matched outside a window, 585 fall in a session
that had already called checkpoint once, so most are later runs started
without a fresh skill call; what starts each is not measured.

## 1. Verdicts on the load-bearing claims

### Measured numbers

| Claim | Verdict | Evidence |
| --- | --- | --- |
| Checkpoint takes 24% of output tokens (determinism §1) | Confirmed as a floor | 33.2M of 136.3M output tokens since 2026-11-16 (24.3%); cache-write 22.2%, cache-read 18.6%, model calls 23.4%. The query sees about 43% of logged checkpoints (see above), so the true share is higher and not known |
| 18.9% of findings were introduced by a fix | Confirmed, with a caveat on what it measures | 4,522 of 23,944 carry `origin: fix`. Of those, 2,228 are nits, 1,821 quality, 356 defects and 30 blockers. `origin` and `severity` are written by the session that made the fix |
| The re-review raised 5,019 findings, 84% fix-made | Confirmed | 5,027 at stage `rereview`, 4,222 fix-origin (84.0%) |
| 4,653 distinct categories, 3,111 used once, top 25 cover 38%; 124 gate names | Confirmed | 4,660, 3,117, 37.8%; 124 |
| Class counts: ordering 957, format and wrap 568, pointers 231, lint 114 | Confirmed within the report's own ±20% | My patterns give 1,014, 562, 231 and 93. Read by hand, 5 of a sample of 25 ordering findings were not about alphabetical order at all (a SQL `ORDER BY` bug, step order in prose), which puts the checkable count nearer 810 |
| 2,771 plan-line findings, 1,007 at re-review | Roughly confirmed | 2,407 and 935 by my pattern over `summary`; the pattern is a judgment call either way |
| Size table: 13% of checkpoints of 10 lines or fewer confirm a blocker or defect | Confirmed | 20 of 153. Sixteen of the 25 such findings came from the bugs reviewer at first review; the 12 sampled were mostly wrong claims in plans and docs, not code |
| Small-mode re-review ran in 74% and "found confirmed work in 71%" | Confirmed, and it overstates the stake | Ran in 323 of 440; found something confirmed in 1,730 of 2,437 runs overall. A confirmed blocker or defect came from 272 of those 2,437 (11%), and from 27 of the 323 small ones (8%). Half of all re-review findings are nits |
| Mutations: 14,023 run, 518 inconclusive; 7,483 in 30 days | Confirmed | 14,069 and 518; 7,523 and 219 |
| `ele mutate` saves "about 15–20k tool calls per 30 days" | Unsupported | `determinism.md`'s own parent breakdown has 7.0 edits and 3.1 test runs per checkpoint, against a mean of 6.4 mutations over all logged checkpoints. The two are counted over different sets of runs, but together they suggest mutations do not cost 3-4 calls each today and are batched, as the user's `mutation-batch` recipe does. What the command would save in calls is not measured |
| Subagent role table; "328 runs"; "242 main sessions, 38,320 Bash calls, no streak of three failures" | Undercounted | The scripts read `~/.claude/projects` only. `~/.claude-hyve/projects` holds 1,018 more subagent transcripts since 2026-11-16 beside the 3,692 in `~/.claude/projects`, and `ele events --kind agent` counts 5,525 launches in the window against the role table's roughly 3,600. Shares may hold; counts do not. For the 328 checkpoint runs found against 1,164 logged, the second profile adds 156 and omp 20; most of the rest are later runs in a session that had already called checkpoint (see "How this pass was done") |
| Guard-hook decisions, deny or ask: `cd` chain 878, slow pipe 622, pointer 136, mock 46 | Confirmed | 880, 622, 136, 46. Not mentioned: 787 denials by the git rule, the second largest, which a reviewer's read of the log put mostly at `git branch`, `git tag` and `git init` |
| `ele version` 0.01 s, `ele checkpoint check` 0.11 s | Confirmed | 0.00 to 0.02 s and 0.07 s |
| The skill listing sits at a 30 KB ceiling (consolidation §5) | Confirmed as an observation; the token figure is low | 2,082 injections since 2026-12-01, median 30,015 bytes, maximum 30,156. Claude Code's docs give the budget as 1% of the context window; the best-practice repo's settings table gives the same default. On a 1M window that is 10k tokens, which matches recipe-scope's `/context` reading, so the listing is nearer 10k tokens than the report's 7.5k |
| "Removing descriptions lets the cut ones back in" | Confirmed in kind, with a rule the report lacked | The docs say overflow drops descriptions "starting with the least-invoked skills"; `recipe-scope.md` records that rule as not checked. Which descriptions return depends on usage rank |
| Skill usage counts (consolidation §1) | Confirmed | Every count and date re-measured the same except two session counts, each off by one (grilling 112, research 16) |
| "137 of 138 grilling events are model calls", so it needs a description | Confirmed | And the report's "not measured" worry is settled: the event before a grilling call was `ele:wrap` or `ele:plan` in 6 of 92 cases since 2026-10-17, so ele's skills rarely call it. Use continues but is not steady: 63 in October, 30 in November, 23 in the first half of December |
| "The `hyve` profile holds most of the events" | Wrong | By profile: claude 3,584, hyve 1,772. It is the hyve owner that holds most |
| Description characters: Matt Pocock 2,156, ele 2,992, figma 7,140, recipes 17,604 | Confirmed | 2,156, 2,992, 7,114, 17,604 |

### "ele lacks X"

| Claim | Verdict | Evidence |
| --- | --- | --- |
| ele has no `PostToolUse` hook (determinism §2) | Confirmed | `plugin/hooks/hooks.json` |
| "Its PreToolUse hooks act only in run tabs" | Wrong in one case | `ele subagent-model` on `Agent\|Task` has no `ELE_RUN` guard and runs in every session |
| Checkpoint reviewers "run nothing" (pstack §2, §3.5) | Wrong | `plugin/skills/checkpoint/reviewers/bugs.md` says "Run only a targeted probe the gate does not cover — a scratch reproduction, one test under a mutation", and `plugin/agents/checkpoint-reviewer.md` allows a scratch probe. What is missing is the obligation and the record, not the ability |
| No router, hillclimb, benchmark rules, ablation, `ele why`, help skill, formal verification | Confirmed | Greps over `plugin`, `cmd`, `internal`, `docs` and `.documentation/specs`: none |
| `ele mine` judges only `checkpoint-runs` and `review-cycles` | Confirmed | `ele mine --help` |
| "An option changes a subagent's model, not its effort" | Confirmed | `docs/data-and-privacy.md`; 380e5de does not touch effort |
| Recipe Find skips what "is not already a skill"; audit runs nothing | Confirmed | `plugin/skills/recipe/SKILL.md` `## 1. Find`; `references/AUDIT.md` |
| No "design tree", hypothesis, bisect, tautological, mock drift, prototype, context pointer or leading word in `plugin/` | Confirmed | Each grep re-run: none |
| `gate-sessions.md` rejected a hook-written claims ledger "at a cost not measured" | Confirmed | Now a `Not doing:` line under the gate in `.documentation/specs/checkpoint-and-ticket-audit.md`. The cost of an ele process on every edit is still not measured |
| Only `run-tab-checkpoint` evals checkpoint | Confirmed | `plugin/evals/` holds it and `run-tab-pickup` |

### Per-skill decisions and source descriptions

| Claim | Verdict | Evidence |
| --- | --- | --- |
| "Port from this 1.3.2 repo" | Wrong framing | `git describe` gives `v1.3.2-65-g4cf254e`: the tree is 65 commits past the 1.3.2 tag. Mock drift in tdd and the grilling changes are unreleased. Ruled by the user on 2026-12-16: port from the latest commit, improving on the source or fixing its problems, each credit naming the commit read |
| 27 skills, 11 model-invoked, the same in both versions | Confirmed | Both manifests |
| `/ele:research` on "an `ele:explorer`-type agent" | Cannot work | `plugin/agents/explorer.md` has Bash, Glob, Grep and Read: no web tool and no write. `ele:report-reviewer` cannot open a web citation either |
| `/ele:research` typed-only | Against its own data | 10 of 18 uses were model-invoked, and the report's own principle is typed-only "unless the model must reach it" |
| Diagnosis as a typed-only `/ele:dev` branch | Two conflicts the report did not see | Dev says "Edit and Write nothing before step 5 but the mini plan", and a repro loop writes and runs code in phase 1. The user's `glitchtip-triage` recipe runs `/mattpocock-skills:diagnosing-bugs` by name, and a typed-only skill cannot be reached from another skill |
| The asking rules are "written three times"; moving them is "no behaviour change" | Undercount, and not behaviour-neutral | The core rules appear in plan, dev, wrap, super-agent, review, remember and `checkpoint/references/RUN-TAB.md`. Dev has no four-question cap today, so a shared file changes dev |
| tdd's "confirm seams with the user" duplicates dev's done-when round | Wrong | Dev's done-when "names the outcome, never the mechanism"; nothing in ele asks where a test goes |
| "The smell baseline is already in `## Shape`"; "nothing to take" from code-review | Partly wrong | Shape has 4 items; 3 of code-review's 12 smells map to them |
| retro "adds nothing beyond `/ele:correct`" | Wrong | retro also covers tool economy, navigation, information access and no-op steering lines, none of which is a repeated correction |
| "15 in, 15 out" (consolidation §7) | Cannot pass as written | §3's table has no row for resolving-merge-conflicts, so 14 of the 15 used skills have a recorded decision |
| A "typed-only check" in `internal/skilllint` | Circular | The flag is the only thing that marks a skill typed |
| A 1,536-character "hard cap" lint | Not binding | It is a setting, `skillListingMaxDescChars`, and ele's descriptions are 143 to 436 characters. The binding limit is the 1% budget |
| `ele usage --skills` as a new command | Partly a rebuild | Claude Code ships `/skill-doctor` ("what each of your skills costs in context and how often it gets used"), and `/usage` attributes use to skills, subagents and plugins. ele's version would add only the view across profiles |
| wizard conflicts with the `av` rule | Overstated | Its script takes secrets by hidden input in the user's own terminal; only the plaintext `.env` destination differs |
| pstack: version, 22 playbooks, 24 principles, the quotes in §3 | Confirmed | The pstack repository |
| pstack §4: the router "adds a layer every prompt pays for" | Wrong | `poteto-mode` and 58 other skills of 60 set `disable-model-invocation: true`. The rejection still stands on other grounds: ele's skills are chosen by description and a router duplicates that |
| pstack §3.1: "pstack mines one workspace's chats" | Wrong for `correct` | `correct` reads commits, reverts, review comments and instruction files; chat mining is `automate-me` |
| pstack §3.3: a number failing one question is "inconclusive" | Wrong in part | benchmark-checklist gives "inconclusive" for three cases only; failing the repeat question gives "no measurable difference" |
| pstack §1: Comment Sicko is read-only; every playbook ends in a PR | Wrong | It deletes comments; investigation, the forensics pair, prototype, eval and others open no PR |
| pstack §4: "the user's global CLAUDE.md is their principles file" | Overstated | 14 of the 24 principles have no counterpart in ele's reviewer or reference files; the global CLAUDE.md covers process, not design |
| pstack §6 on the blog post | Confirmed, wording aside | The post says "tokens go faster than in a normal chat", gives no measurement, and relays the 9,000 runs as a count of the author's "internal skills", run "in a single week" |
| best-practice citations (consolidation §4) | Confirmed, two slips | Dated "Learnings" do not conflict with "claims are dated"; the conflict is an agent rewriting its own definition. Boris's formatter hook is `bun run format \|\| true`, which returns nothing to the model, so "the same idea" as `ele edit-check` overstates it |

## 2. What all three reports missed

### The cost model: context re-read, not output

`determinism.md` ranks by output tokens and tool calls. The token events
say the cost sits elsewhere. Weighting by Anthropic's usual price ratios
(cache read 0.1, cache write 1.25, output 5, each against uncached input;
an assumption, and on a subscription these are usage limits, not money),
the 30 days from 2026-11-16 come to:

| Part | Tokens | Weighted share |
| --- | --- | --- |
| Cache read | 33.66B | 68% |
| Cache write | 729.9M | 18% |
| Output | 136.3M | 14% |

- **The main thread is 78% of cache reads** (26.2B of 33.7B). Its median
  model call carries 244k tokens of context (quartiles 151k and 389k; a
  tenth are above 579k). 75% of main calls run above 150k, ele's
  `compact_hint_at` default, and those calls hold 91% of main cache reads.
- **A main-thread model call re-reads about 266k cached tokens** inside a
  checkpoint window and writes 773 output tokens. By the weights above,
  about four fifths of its cost is the re-read. A subagent's model call
  carries 78k.
- **So the levers are, in order:** how large the main context is when work
  happens, how many main-thread model calls a skill makes, and only then
  how long a prompt or reply is. None of the three reports ranks the first.
- **Checkpoint's parent side:** the main calls inside checkpoint windows
  re-read 4.28B tokens, 12.7% of all cache reads, over the about 43% of
  checkpoints a window sees. That is a floor for what the parent's calls
  cost, and what bookkeeping in the binary would save of it is not
  measured.
- **Skill body size is a small lever.** The checkpoint skill is 4,390
  words, about 5.9k tokens of the 266k a call re-reads: roughly 2%. Its
  length matters for instruction-following (below), not for tokens.
- **The cache-write weight is the five-minute price.** The token events
  suggest the main thread's cache already lives about an hour (a reviewer's
  probe: calls after a 5 to 55 minute pause rewrite about 2% of their
  context). With the main thread's writes at the one-hour price and
  subagents' left at five minutes, the shares become roughly 65, 22 and
  13; with every write repriced, 61, 27 and 12. The order of the levers
  does not change either way.

### Costs the reports did not see

- **General-purpose reviewers carry the skill listing.** Since 2026-12-01,
  982 of the 2,082 listing injections were in subagents, and general-purpose
  launches in that time were 962; ele's own agent types, which lack the
  Skill tool, account for at most 21 of the injections by a reviewer's
  per-session count. Checkpoint launches its bugs reviewer and its
  small-mode reviewer as the general agent by design
  (`.documentation/specs/checkpoint-and-ticket-audit.md`: they "stay on the
  session's model"). Of the 1,409 general-purpose launches in 30 days,
  about 1,135 name a reviewer file. An agent file with `model: inherit`
  and no Skill tool, as `plugin/agents/review-reader.md` already is, keeps
  the session's model and drops the listing (about 30 KB) and the schemas
  of the tools it does not list. Still open: the bugs reviewer needs Bash
  for its probes, which review-reader lacks.
- **A plan candidate already asks for part of this:** ele's skills fall
  back to general-purpose for explorer and architect and lose the agent
  files' effort. Another asks for each launch's model, effort, tokens and
  duration to be recorded and joined to outcomes. Neither report cites
  either, though `determinism.md`'s role table had to be rebuilt by hand
  for want of that record.
- **The global config runs `explorer`, `checkpoint-reviewer` and
  `report-reviewer` on opus**, where their files name sonnet, and
  `/ele:review`'s Conventions and Spec reviewers on opus, where that skill
  names sonnet. Explorer is the second most launched of ele's own agent
  types (883 in 30 days). Whether opus earns it is the question the
  candidate above exists to answer.

### Constraints the reports did not see

- **omp.** ele supports omp as a second harness and
  `.documentation/plans/omp-support.md` is active. `determinism.md` never
  mentions it. Each new hook needs an omp counterpart or a stated decision
  that it is Claude Code only.
- **Plugin limits, from Claude Code's docs.** Frontmatter `hooks`,
  `permissionMode` and `mcpServers` on a plugin-shipped agent are ignored,
  so anything ele enforces inside its subagents goes in
  `hooks/hooks.json`. `skillOverrides` does not affect plugin skills, so
  no way to cut figma's listing cost short of disabling the plugin was
  seen. Hooks from plugins run inside subagents too, so an edit hook also
  fires for any subagent that edits.
- **The eval sandbox.** `determinism.md` §5 proposes a checkpoint eval with
  seeded defects and asks whether the user would accept it. A plan
  candidate already records why it was ruled out of v1 on 2026-11-12: the
  eval session could not run `/usr/bin/git`, which checkpoint's first step
  needs. A later candidate records that Homebrew's git does run there. The
  proposal needs that probe first.
- **Callers of the Matt Pocock skills.** `~/.claude/CLAUDE.md` and
  `~/.claude-hyve/CLAUDE.md` both say "mattpocock skills for grilling,
  research, prototyping, TDD, diagnosis and review", and the
  `glitchtip-triage` recipe calls diagnosing-bugs by name.
  `consolidation.md` §7 would find these only as tool errors after the
  uninstall.
- **Three plan candidates overlap `determinism.md`'s list** and are not
  cited: checkpoint correctness (the log accepts records it should refuse),
  the gate source named only `gate` being refuted more often than any other
  gate source, by count, and the remaining cost of the checkpoint fix loop
  (a rework mid-run starts a whole fresh checkpoint; the re-reviewer gets
  two whole diffs and no fixes-only diff). The last rests on one flagged
  run, 61 of 88 minutes in checkpoint steps. My estimate is that it saves
  more time than any bookkeeping command; the log holds no time per stage
  to show it. It belongs in the same plan.

### Harness capabilities that change the designs

From Claude Code's docs unless marked.

- **A subdirectory's `CLAUDE.md` and path-scoped rules already load** when
  Claude reads a file there. `determinism.md` §2.3 (inject the directory's
  rules before an edit) is mostly redundant, and an `InstructionsLoaded`
  hook could give the measurement §2.3 says it lacks.
- **Hook `if`.** A handler takes one permission-style rule, such as
  `Edit(*.go)`, and is not spawned otherwise. ele's run-tab hooks spawn a
  shell on every Bash, Edit and question call only to test `$ELE_RUN`.
- **`PostToolBatch`** fires once after a batch of parallel tool calls, so
  an edit check can run once per batch.
- **`async` and `asyncRewake`** let a check run in the background and wake
  the model only on a finding.
- **`PostToolUse` is advice only**, and the docs disagree with themselves
  on whether it fires for a failed call (`PostToolUseFailure` exists).
  A formatter that rewrites the file does not force a re-read: the next
  Edit goes through if its `old_string` still matches. Both want a live
  probe; the user's `hook-output-probe` recipe is the tool.
- **Skill frontmatter `hooks`** register a hook only while the skill runs
  (best-practice repo, Thariq's tip 9; the docs list the field). If it
  works in a plugin skill, the edit check could run only inside
  checkpoint's fix loop, where 84% of re-review findings are born. Not
  checked for plugin skills.
- **`` !`command` `` in a skill body** runs at invocation and the model
  sees only the output. Checkpoint's scope step could arrive with the
  skill at no round trip. ele uses it once, in
  `plugin/commands/ticket-claims.md`.
- **Agent `maxTurns`, `skills` preload, `disallowedTools`.** `maxTurns`
  bounds an explorer run; a preloaded skill puts the reviewer file in
  context with no Read to skip. A skill with `disable-model-invocation`
  cannot be preloaded.
- **Skill `paths:`** loads a skill only when matching files are in play:
  the native form of `consolidation.md`'s "references loaded by path".
- **Settings neither profile sets** (`~/.claude/settings.json` and
  `~/.claude-hyve/settings.json`, grepped): `promptCacheTtl` and
  `subagentPromptCacheTtl`, and `includeGitInstructions: false`, which
  drops built-in commit and PR instructions the user's read-only git rule
  makes dead weight. Both are from the best-practice repo's settings table
  and unverified against the docs. A main-thread cache setting has little
  to save: the token events suggest that cache already lives about an
  hour. Whether subagents' caches do is not measured, and whether either
  setting saves anything is a guess until it is.

### Ideas in the sources that no report took up

Ranked by what they would do for the goal.

1. **An instruction budget.** The best-practice repo's transcript of Dex
   Horthy's talk: a model follows "about 150 to 200 instructions" with
   consistency, a prompt of 85 had steps skipped, and "don't use prompts
   for control flow if you can use control flow for control flow". It is
   the outside case for `determinism.md` §3 and gives it a measure it
   lacks: instructions per skill. ele's `maxSkillLines` counts lines, so
   `super-agent` passes at 138 lines and 5,517 words. ele's 18 skills total
   37,819 words against the Matt Pocock pack's 20,386 for 27.
2. **retro's rule and categories** (Matt Pocock, `retro`): "a mechanical
   violation gets a deterministic check, full stop", an existing check
   that was never wired is itself the finding, and categories beyond
   corrections (tool economy, navigation, information access, no-op
   steering lines). With pstack `correct`'s mechanics that §3.1 left out:
   prove each new check fails on a real past mistake, ratchet a common
   pattern (fail only when a change adds more), give an exception a reason
   and an expiry.
3. **no-prose's inventory step** (pstack): classify each rule as restating
   code, mechanically enforceable or judgment; delete the first, turn the
   second into a check "whose error messages name the replacement", and
   never leave the prose beside the check. `determinism.md` §4.1 is this
   table for the global CLAUDE.md; nobody ran it over ele's own skills.
4. **diagnosing-bugs' completion criterion, whole** (Matt Pocock): one
   command, already run, able to go red, deterministic, fast,
   agent-runnable; then its phase 4 (instrument, with a performance
   branch), which `consolidation.md`'s phase map drops. With pstack
   bug-fix's "revert what a refuted hypothesis motivated" and
   attack-the-premise: after two fixes sharing a premise fail, write the
   premise down and test it.
5. **Refactoring's pinned contract** (pstack `playbooks/refactoring.md`):
   a characterisation test or equivalence harness before structure moves,
   "type check and lint are not a pin". The user's
   `template-render-baseline` and `go-test-sort` recipes are this done by
   hand.
6. **Fan-out contracts** (pstack `swarm` and `arena`): declare the
   selection rule before spawning, drop a result that does not state its
   method, a gap is not a pass, and wide divergence means the brief was
   under-specified. They apply to dev's architects, explorers and mine's
   batches.
7. **codebase-design's three heuristics** (Matt Pocock): the deletion
   test, "one adapter is a hypothetical seam, two a real one", and the
   interface as the test surface. Three lines for
   `plugin/reference/architect.md`. The nine code-review smells absent
   from `## Shape` belong beside them.
8. **tdd's other half:** a one-line seam note (what a test at this seam
   catches and misses) in dev's design step, and the
   implementation-coupled anti-pattern and boundary-only mocking beside
   tautological and mock drift in `reviewers/bugs.md`.
9. **A two-way coverage check for CLI docs** (Matt Pocock, `perfect-docs`,
   in progress). ele's `CLAUDE.md` asks that each flag be "checked against
   `ele <command> --help`" by hand; `task lint-docs` checks only line
   numbers and note ids.
10. **A model escalation rule** (pstack `poteto-mode` `## Subagents`): the
    costly model only when named, or after two runs of the same brief on
    the cheaper one failed its check.
11. **A challenge to ele's own cost** (pstack guide, "Polishing an abstract
    plan"): "Adversarial review of a plan with no code behind it invents
    risks that will never happen." ele runs a plan reviewer on every draft
    (191 launches in 30 days). A claim to test against the plan-review
    record, not a finding.
12. **Smaller:** research citation rules ("only cite URLs you have opened
    this session", from `teach`); the handoff's "true then, check before
    acting" line; to-questionnaire for a wrap question that waits on a
    person; the phase-boundary decision tree in `ask-matt` for
    `ele stop-check`'s compact-or-wrap advice; `eval-builder`, a bundled
    Claude Code skill that tests a reviewer on the repository's past bugs,
    as an alternative to hand-seeded defects.

## 3. Conflicts between the recommendations

- **More model calls against fewer tokens.** `pstack.md` ranks
  `/ele:correct` (L, model calls per run), a proof subagent per open bugs
  finding and a doubled eval in its top nine, with no cost estimate on any.
  `determinism.md` exists to cut that spend. The proof lane would add
  about 146 subagent launches in 30 days (open bugs findings in full mode
  since 2026-11-16).
- **Typed-only by default** (consolidation §5) **against reach.** Research
  is reached by the model in 10 of 18 uses, and the diagnosis skill is
  called from a user recipe. The listing budget argues one way and the
  usage data the other; usage should win where it exists.
- **"Agent tooling belongs in ele"** (determinism §2.2) **against the
  global CLAUDE.md's Tooling placement**, which the same report cites in
  its own open question 5. An ordering rule a work repository wants is
  that repository's lint. ele's copy is only the early warning, and a rule
  kept in two places drifts.
- **An ele hook on every edit against two things already there:** the
  user's own `file-density.py` and guard hooks, and gate-sessions' ruling
  against hook work whose cost was not measured. The narrower shapes under
  "Harness capabilities that change the designs" above were not weighed.
- **"A second rule set would compete"** (pstack §4, rejecting the
  principles) **against** taking benchmark-checklist's rules (pstack §3.3)
  and writing-for-agents (consolidation §3). The working rule is narrower:
  take a rule set where ele's reviewers have none.
- **The uninstall against recipe-scope's baseline.** `consolidation.md`
  §7 sees this. It did not see that the listing drops least-invoked
  descriptions first, so the measurement after removal moves with usage as
  well as with size.
- **A canonical tick line** (determinism §3.9) **against** the wording the
  user approves in checkpoint §7, and against `consolidation.md`'s credit
  rule if ported text keeps its own form.
- **`ele usage --skills`** (consolidation §4) **against** the reports'
  shared rule not to rebuild what the harness has.
- **Skip review on small edits** (the blog post) **against the data.**
  `determinism.md` is right to keep it, but the 13% rests on plan and doc
  claims more than code, so the case for a lighter path on a small
  code-only diff is open, not closed.

## 4. One ranked list

Judged on determinism (D), tokens and time (T) and quality held (Q). The
order is mine; "Rests on" names what must exist first. The Matt Pocock
port is independent of the rest and can run first or beside them.

| # | Idea | D | T | Q | Size | Rests on |
| --- | --- | --- | --- | --- | --- | --- |
| 1 | **Measure and cut main-thread context.** Report context per call by skill; then decide on a lower `compact_hint_at`, an earlier handoff, and which skills could do their work in a subagent | No effect | Largest: 91% of main cache reads come from calls above 150k | Risk: a fresh context loses what the session knew | S to measure; unknown after | Nothing. The record of each launch's model, effort and tokens (an existing candidate) belongs here |
| 2 | **Closed category list and gate-check names in `ele checkpoint log`**, with a form-or-claim mark on plan-line findings and the evidence level of each verdict (pstack §3.5b) | High: stats, mining and every later measure stop being regex guesses | Small | Makes "quality held" measurable | S | The checkpoint-correctness candidate touches the same code |
| 3 | **Port the used Matt Pocock skills**: `/ele:grill`; a diagnosis skill with the whole completion criterion; `/ele:research` on an agent that can browse and write; the writing-for-agents reference; tdd's four anti-patterns and the seam note; codebase-design's heuristics and the missing smells; the shared asking reference, which changes dev, and a `grill docs` mode | Medium: rounds through the question tool, outcomes kept as notes, the user's rules applied | About 7% of a capped listing; small | Held only if the ports keep items 4, 7 and 8 of "Ideas in the sources that no report took up" | M in all | Credit commit 4cf254e. Update both global CLAUDE.md files and `glitchtip-triage` before the uninstall |
| 4 | **An agent file for the bugs and small-mode reviewers** (`model: inherit`, no Skill tool), and named agents where skills fall back to general-purpose | Medium: effort and tools fixed by the file | About 30 KB and the unlisted tools' schemas off each of about 1,135 launches in 30 days | Same model, same brief | S | `review-reader` as the precedent for `inherit`; Bash for the bugs reviewer's probes; an omp counterpart |
| 5 | **Cut the checkpoint fix loop** (the existing candidate): keep the open run across a rework, give the re-reviewer a fixes-only diff, stop re-running mutations already run | Medium | Large in time, by estimate: the log holds no time per stage | Re-review still reads every fix | M to L | A log field for what the re-gate and re-review covered, with 2 |
| 6 | **Edit-time checks, narrowed**: the repository's formatter and linter, then ordering and wrap, run once per batch and only for matching files, as advice | High for the about 8% of findings in the four mechanical classes of §1 (ordering, format and wrap, pointers, lint), and for fix-made ones | Fewer fix rounds; each hint costs context | Hints, never denials; retire a check the model overrides | M | A CI manifest; probes of `PostToolBatch`, `if` and a formatter rewrite; 2; a two-week trial against a baseline; an omp decision |
| 7 | **`ele mutate`**, one call for a file of mutations | High: ends "did not land" (3.7%) and the forgotten restore; counts written by the binary | Not measured; the claimed 15-20k calls has no support | Which mutation to make stays the model's | M | The answer to whether ele runs the test itself |
| 8 | **Checkpoint bookkeeping in the binary**: scope (or `` !`command` `` at load), regate, commits, the convention-path list, the CI manifest | High: three self-assessed done-whens become checks | About 5 of the parent's 36 tool calls a checkpoint, by `determinism.md`'s breakdown | None lost | M | 2 for gate names |
| 9 | **A skill diet**: a word or instruction cap in `internal/skilllint` in place of the line cap; split checkpoint and super-agent by branch; run no-prose's inventory over ele's own skills | Medium to high, by the instruction-budget claim | About 2% | Needs an eval per skill changed | M | 13 |
| 10 | **`ele plan tick` and `ele plan progress`** | Medium | 3.6 plan edits a checkpoint | The claim stays the model's | S to M | 2, to learn how many of the 2,407 are form |
| 11 | **Measured-number rules** for the spec, PR and report reviewers (pstack §3.3, with the ballpark riders it dropped) | Medium | None | Raises it | S | Nothing |
| 12 | **Recipe amend at wrap** (pstack §3.2) | Medium | Small | Raises recipe quality | S to M | Nothing |
| 13 | **Eval a skill change against its control**, and a checkpoint case with seeded defects or `eval-builder` | No effect | Costs model calls | The proof that 5, 6, 8 and 9 held quality | M | A probe that the eval sandbox runs git |
| 14 | **Recurring refuted findings into the checkpoint brief's Settled field** (pstack §3.7), with a Gotchas section per reviewer | Medium | Small: 5.6% of findings are refuted | Risk of hiding a real finding | M | 2 |
| 15 | **`/ele:correct`** with retro's categories and correct's ratchet and proof | High in the long run: prose rules become checks | Costs model calls | Not judged | L | 2; do the inventory in 9 by hand first |
| 16 | **Verdict files and a finding ledger** (determinism §3.6, §3.7) | Medium | Small | Exact completeness | M | 2 |
| 17 | **Settings to try**: `includeGitInstructions: false`, a subagent cache lifetime, disabling figma and feature-dev | No effect | Unknown until measured | None | S each, the user's to set | 1, to measure before and after |
| 18 | **Refactoring's pinned contract and the fan-out contracts** into dev and the explorer and architect references | Medium | None | Raises it | S | Nothing |
| 19 | **Service lint config** (determinism §4.2) | High in those repositories | None | Not judged | S a repository | Each team's agreement; outside ele |
| 20 | **`ele why`, a recall brief, catchup's rules, `ele worktrees`, hillclimb, effort options; a verification shape for recipes that drive an app (pstack §3.10); Bash checks for a scripted edit that changed nothing or a test run served wholly from cache (determinism §4.1); inbox age in `ele plan check` (determinism §3.10); path-scoped rules suggested by `ele setup` (consolidation §4)** | Low | Low | Not judged | S to M each | Catchup is an inbox line on rex-mode |

Not doing, with the reason:

- **Pre-edit context injection** (determinism §2.3): Claude Code already
  loads a directory's rules on a read.
- **A router and playbooks:** ele's skills are chosen by description. The
  reason is not the per-prompt cost `pstack.md` gave.
- **The 1,536-character lint and the typed-only check:** not binding, and
  circular.
- **`ele usage --skills`:** try `/skill-doctor` first.
- **A proof subagent per open bugs finding:** reviewers can already probe;
  record the evidence level (in 2) and look again with data.
- **Dropping the re-review or thinning review on small diffs:** not on
  this evidence. Item 2 makes a small code-only path measurable.
- **Anything already owned by `recipe-scope.md`, `gate-sessions.md` or
  `rex-mode.md`.**

## 5. Open questions, merged

Each with its source (P pstack §5, D determinism §7, C consolidation §8,
N new from this pass) and my recommendation.

Ruled by the user on 2026-12-16, in answer to these questions: every
recommendation below is accepted as written, so each "Recommend" is now the
decision. The reply left two things unsettled: which active plans pause,
which question 1 leaves to the user, and the lower hint and earlier
handoffs, which question 2 decides only after its measurement. Ruled
earlier the same day: the Matt Pocock ports start from the latest commit
of the local skills repository, not from a release, and may improve on the
source or fix its problems.

1. **Where to start, and how many plans** (N). Seven plans are active, and
   plan-audit asks which to close once more than three are. Recommend one
   plan for the Matt Pocock port, as asked, and a second for items 1, 2,
   4, 5, 7 and 8 (checkpoint cost and determinism), with item 6 a third
   once its probes are in. Which active plans pause is yours to say.
2. **Main-thread context** (N). Is running sessions to 250k and beyond a
   choice? Recommend measuring by skill first (item 1), then deciding on a
   lower hint and earlier handoffs.
3. **omp** (N). Must each new hook ship with its omp counterpart?
   Recommend Claude Code first, with the omp half as a blocked item in the
   same plan.
4. **`/ele:grill`: model-invoked or typed?** (C1). Recommend
   model-invoked: 137 of 138 uses came through the model.
5. **Diagnosis: a dev branch or its own skill?** (C2). Recommend its own
   model-invoked skill that dev hands a bug to, since dev forbids writes
   before its build step and a recipe calls it by name.
6. **`/ele:research`: typed, and reviewed every time?** (C3). Recommend
   model-invoked, on a general agent that can browse and write, with the
   report reviewer run only when asked, since it cannot open a web source.
7. **prototype and wizard** (C4). Recommend dropping both from ele: 4 uses
   ending in October, and none.
8. **The uninstall against recipe-scope's baseline** (C5). Recommend not
   holding recipe-scope: record the removal date in its Context and
   re-measure then.
9. **Plugins outside ele** (C6). Recommend disabling feature-dev (unused
   since 2026-11-11), enabling figma only for design work (no way to list
   a plugin's skills by name only was seen), and making `/ele:setup` typed.
10. **`ele usage --skills`** (C7). Recommend not building it; try
    `/skill-doctor`, and write a recipe-scope inbox line only if it cannot
    see across profiles.
11. **Edit checks: on by default?** (D1). Recommend off, opted into per
    owner.
12. **No CI config to read** (D2). Recommend the hook does nothing.
13. **Who owns the category list?** (D3). Recommend a fixed list in ele
    with an `other`, so stats compare across owners.
14. **Does `ele mutate` run the test?** (D4). Recommend yes: the command
    after `--`, with a timeout and captured output, and a batch file.
15. **A rule a team also wants** (D5). Recommend the repository's CI owns
    it and ele's hook is the early copy, for repositories you own; for
    work repositories, propose it to the team.
16. **A canonical tick line** (D6). Recommend the binary fixes the form
    and the claim stays free text you approve.
17. **A checkpoint eval with seeded defects** (D7, P for §3.9).
    Recommend yes, small: first a probe that the sandbox runs git, then
    reviewer-only cases over a frozen diff.
18. **`/ele:correct`: scope, and where its rule table lives** (P1, P2).
    Recommend deferring it behind item 2; when built, one owner across
    projects, the table in the skill's report only.
19. **Recipe amendments outside wrap** (P3). Recommend wrap only.
20. **A proof subagent per open bugs finding** (P4). Recommend no; record
    the evidence level and revisit. It would be about 146 launches in 30
    days.
21. **`/ele:catchup`'s five-line cap** (P5). Recommend the cap covers what
    happened, never what waits on you.
22. **`ele why` and worktree sessions** (P6). Recommend deferring the
    command; if built, count them.

## Not checked

- `determinism.md`'s subagent role table and parent-call breakdown were
  not rebuilt across both profiles; only their totals were compared with
  `ele events`.
- The price weights are Anthropic's usual ratios, not this account's
  bills.
- How much of all token use checkpoint takes: the `--during` query sees
  about 43% of logged checkpoints.
- The Claude Code features in §2 come from one agent's read of about two
  thirds of the hooks page and most of the skills page: hook `if`, `async`
  and `asyncRewake`, `PostToolBatch`, `maxTurns`, `paths:`,
  `skillOverrides` and the least-invoked rule. Each name exists in the
  installed 2.1.345 binary; that shows existence only.
- Nothing was run under Claude Code to test a hook, skill-scoped hooks in
  a plugin skill, `PostToolBatch`, or the cache and git settings.
- The instruction-budget figures are one talk's claim, as the
  best-practice repo transcribes it.
- "14 of the 24 principles have no counterpart" is one agent's reading of
  ele's reviewer and reference files.
- Whether `hitl-loop.template.sh` runs under the Bash tool (it reads from
  a terminal).
- The golangci-lint options in `determinism.md` §4.2.
- pstack's statechart and formal-verification skills, the best-practice
  repo's videos beyond two transcripts, and the Matt Pocock repo's `docs/`
  pages.
- The licences of pstack and claude-code-best-practice were read by the
  earlier report, not again.
