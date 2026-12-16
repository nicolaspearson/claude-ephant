# Consolidation: bringing Matt Pocock's skills, pstack and best-practice into ele

Read on 2026-12-16. Versions:

- **ele:** `main` at 32ce8cf, with uncommitted changes in the tree. `ele --version` prints
  `v1.6.1-0.20261216030734-32ce8cf9751d+dirty`.
- **mattpocock-skills:** the repo at `/Users/nicpearson/Work/External/github/skills`, 4cf254e
  (2026-12-15), whose `.claude-plugin/plugin.json` says 1.3.2. The installed copy is 1.3.1, at
  `~/.claude/plugins/cache/claude-plugins-official/mattpocock-skills/1.3.1`.
- **pstack:** 0.15.51, as recorded in `.documentation/research/pstack.md`.
- **claude-code-best-practice:** 9d8d16f9 (2026-12-15).

This report builds on `.documentation/research/pstack.md` and
`.documentation/research/determinism.md` and does not repeat them.

## How usage was measured

- **Source.** `ele events --kind skill --limit 0 --no-sync` and
  `ele events --kind command --limit 0 --no-sync`, run 2026-12-16. Together these cover every
  `Skill` tool call and every `<command-name>` tag in the profiles `claude` (`~/.claude`),
  `hyve` (`~/.claude-hyve`) and `omp`.
- **Date range.** Events run from 2026-09-09 to 2026-12-16. No archived transcript is older
  than that, so the plugin's use between its install on 2026-08-08
  (`~/.claude/plugins/installed_plugins.json`) and 2026-09-09 is not counted.
- **Cross-check.** A separate script read `~/.claude/projects/**/*.jsonl` directly,
  de-duplicating by message `uuid`. For the `claude` profile it agreed with `ele events`
  exactly: `ele:checkpoint` came to 742 Skill calls by both methods. The `hyve` profile holds
  most of the events, so `ele events` is the figure used throughout.
- **Columns.** "Events" is Skill calls plus typed commands. "Sessions" counts distinct
  sessions.
- **Unprefixed names.** Names with no plugin prefix (`grilling`, `tdd`, `research`,
  `diagnosing-bugs`, `codebase-design`, `code-review`, `improve-codebase-architecture`,
  `setup-matt-pocock-skills`) appear only between 2026-09-10 and 2026-10-17. They match
  Matt Pocock skill names, so they are counted with them. This is probably an earlier install
  without the namespace, but that is not checked.
- **Not measured.** How often an ele skill calls `grilling` itself. `ele events --during`
  closes its window at the next skill call, so a nested call can't be seen.

## 1. Inventory

### Matt Pocock skills

The plugin manifest registers 27 skills, and they are the same 27 in 1.3.1 and 1.3.2. The
"Listed" column shows whether a skill's description is in every session's skill list: "model"
means it has no `disable-model-invocation`, and "typed" means it can only be typed. This
session's own skill list (2026-12-16) shows exactly the 11 "model" skills.

| Skill | Listed | Events (sessions) | First..last | Nearest ele equivalent |
| --- | --- | --- | --- | --- |
| grilling | model | 138 (113) | 09-10..12-15 | Rounds inside `plugin/skills/plan/SKILL.md` `## Asking in rounds`, `plugin/skills/wrap/SKILL.md` `## 4. Grill`, `plugin/skills/dev/SKILL.md` `## 3. Questions`. No standalone grill skill (`grep -ri "design tree"` in `plugin/`: none) |
| wayfinder | typed | 37 (29) | 09-10..10-29 | `/ele:plan`, `/ele:spec` (first `/ele:plan` 10-17). ele reads its `wayfinder:map`/`wayfinder:task` labels (`plugin/commands/ticket-claims.md`; `plugin/skills/ticket-audit/SKILL.md`) |
| diagnosing-bugs | model | 27 (27); 25 typed, 2 by the model | 09-25..12-12 | None. `plugin/skills/dev/SKILL.md` has no reproduce or hypothesis step (`grep -ri "feedback loop\|hypothes\|bisect"` in `plugin/`: none) |
| research | model | 18 (17) | 09-26..12-16 | None. `ele:explorer` answers questions about the code (`plugin/reference/explorer.md`); `/ele:write-report` reports a session's work and does not research |
| writing-for-agents | model | 18 (18) | 10-15..11-13 | Partly: `/ele:recipe` `## 2. Draft` rules; `internal/skilllint` (`checkDescription` requires "Use when", line cap `maxSkillLines`). No `context pointer` or `leading word` guidance (grep: none) |
| tdd | model | 7 (7) | 10-08..11-25 | `plugin/skills/checkpoint/SKILL.md` §5 (every new test goes red once); `reviewers/bugs.md` ("Vacuous tests", "Tests changed to pass"). Tautological tests and mock drift are not covered (grep `tautolog`: none) |
| pr | model | 5 (5) | 10-23..11-24 | `/ele:pr` adapts it (`plugin/skills/pr/references/CREDITS.md`); first `/ele:pr` 11-25 |
| code-review | model | 4 (4) | 09-28..10-23 | `/ele:checkpoint` conventions and spec reviewers; `/ele:review`. `plugin/reference/plan-practices.md` says the two axes are "Already" covered |
| prototype | model | 4 (4) | 10-01..10-15 | None (grep `prototype`, `throwaway` in `plugin/`: none) |
| domain-modeling | model | 3 (3) | 10-21..10-25 | ADR criteria adopted in `plugin/reference/plan-practices.md` (ADRs section) and plan-audit Close; `/ele:pr` reads `GLOSSARY.md`. No glossary upkeep |
| codebase-design | model | 2 (2) | 10-06..10-08 | `ele:architect` (`plugin/reference/architect.md`: "a seam the repository already has") |
| improve-codebase-architecture | typed | 1 (1) | 10-06 | None |
| setup-matt-pocock-skills | typed | 1 (1) | 09-10 | n/a (tracker config for the other skills) |
| grill-me | typed | 1 (1) | 11-06 | As grilling |
| resolving-merge-conflicts | (not in 1.3.1) | 1 (1) | 10-09 | n/a; removed from the plugin before 1.3.1 |
| wizard | model | 0 | — | None |
| grill-with-docs | typed | 0 | — | As grilling plus domain-modeling |
| to-spec | typed | 0 | — | `/ele:spec`, `/ele:plan new` |
| to-tickets | typed | 0 | — | `/ele:plan` actions with `blocked:` lines |
| implement | typed | 0 | — | `/ele:plan` pickup, `/ele:dev` |
| implement-spec | typed | 0 | — | `/ele:super-agent`, `ele run` |
| triage | typed | 0 | — | `/ele:ticket-audit`, `/ele:plan-audit` inbox triage |
| handoff | typed | 0 | — | `/ele:handoff` |
| retro | typed | 0 | — | `/ele:recipe`, `/ele:wrap`, `/ele:mine`; pstack.md §3.1 proposes `/ele:correct` |
| teach | typed | 0 | — | None (the user's recipe `walkthrough` is closest) |
| to-questionnaire | typed | 0 | — | None |
| wait-what | typed | 0 | — | None |
| ask-matt | typed | 0 | — | `docs/commands.md` |

The repo also holds skills that are not in the manifest, so they are not loaded:

- `in-progress/`: claude-handoff, ea, loop-me, perfect-docs, setup-ts-deep-modules,
  software-factory, writing-beats, writing-fragments, writing-shape. The installed 1.3.1 has
  chief-of-staff in place of ea, perfect-docs and software-factory.
- `misc/`: git-guardrails-claude-code, migrate-to-shoehorn, scaffold-exercises. The
  installed copy also has setup-pre-commit.

None of these were used (0 events).

### Installed 1.3.1 against the repo's 1.3.2

These differences touch skills this report ports:

- **grilling.** 1.3.1 has "Don't block on it: a running exploration is an unsettled
  prerequisite… ask the rest of the frontier now". 1.3.2 drops that and adds "with a fresh
  context window" and "every fact looked up".
- **research.** 1.3.2 adds "Start it with a fresh context window."
- **tdd.** 1.3.2 adds the **Mock drift** anti-pattern.
- **writing-for-agents, diagnosing-bugs, pr.** Identical in both (`diff -rq`).

Port from 1.3.2.

### pstack

Not installed: it is not in `enabledPlugins` in `~/.claude/settings.json` or
`~/.claude-hyve/settings.json`. It has 0 events (grep for poteto, arena, swarm, interrogate,
blast, unslop, ketchup, reflect: none). Its skills and their nearest ele equivalents are
mapped in `.documentation/research/pstack.md` `## 2. Side-by-side map`, and this report does
not repeat that map. Only its overlaps with the Matt Pocock skills are used below.

### claude-code-best-practice

Not installed, and it is not a plugin. It ships demo skills (`weather-fetcher`,
`weather-svg-creator`, `time-skill`, `agent-browser`, `presentation/*`), agents and commands
under `.claude/`. None appear in the events (0). Its practices are covered in §4.

### Other installed plugins and skills

These are suggestions only. None is in scope to remove.

| Item | Listing cost | Events | Note |
| --- | --- | --- | --- |
| `feature-dev@claude-plugins-official` | 1 command, 3 agents (`code-architect`, `code-explorer`, `code-reviewer`) | 37 (37), 09-22..11-11 | Unused since `/ele:dev` arrived (first use 11-13). ele's explorer, architect and checkpoint cover the same ground. Suggest disabling |
| `figma@claude-plugins-official` | 17 listed skills, 7,140 description characters | 4 (4), 09-16..12-09 | The largest plugin share of the listing, about 24% of its ~30 KB. Suggest turning it on only for design work |
| `gopls-lsp@claude-plugins-official` | none (LSP) | n/a | Keep |
| `cc-plugin-you-should-know@builtin` | not inspected | n/a | — |
| claude.ai `anthropic-skills:*` | 13 in this session's listing | `chrome-browser` 32, `docs` 2 | Managed by claude.ai, not a plugin |
| User recipes, `~/.agents/skills` | 60 folders, 18,271 description characters (17,604 for the model) | see `ele events` | Scoped by `.documentation/plans/recipe-scope.md` |

Both profiles enable the same six plugins.

## 2. Overlap map

| Ground | Matt Pocock | pstack | best-practice | ele | Best, and why |
| --- | --- | --- | --- | --- | --- |
| Interview to settle a design | `grilling` (frontier rounds, a recommendation per question, facts found by subagent) | `figure-it-out`; `playbooks/multi-phase-plan.md` | README "Planning/Specs": "have Claude interview you with AskUserQuestion" | Plan, dev and wrap rounds (see §1) | **ele's rounds, with grilling's frame.** ele asks through AskUserQuestion with the recommendation as the first option, at most 4 a call (`plugin/skills/plan/SKILL.md` `## Asking`), which works on Rex and in run tabs (`ele run hook question`). It also writes what was settled as decision notes (`wrap` §4). grilling's prose rounds with emoji do neither. grilling adds the standalone trigger and the "design tree / frontier" framing |
| Plan a large effort | `wayfinder`, `to-spec`, `to-tickets`, `implement-spec` | `poteto-mode` playbooks, `swarm` | README "Planning/Specs" (phase-gated plans, vertical slices) | `/ele:plan`, `/ele:spec`, `/ele:super-agent` | **ele.** Local plan files with `blocked:` edges and `ele plan check`. wayfinder writes tracker issues, which the user's "Issue trackers" rule makes a write per ticket |
| Debug a bug | `diagnosing-bugs` (feedback loop, minimise, 3-5 falsifiable hypotheses, tagged instrumentation, regression test at a correct seam) | `playbooks/bug-fix.md` (reproduce, binary-search, "revert what a refuted hypothesis motivated") | "Give Claude a way to verify" (`tips/claude-boris-13-tips-03-jan-26.md` "13/") | None | **diagnosing-bugs**, the most complete loop discipline. Take one line from pstack's bug-fix: revert what a refuted hypothesis motivated |
| Test discipline | `tdd` (seams, tautological, mock drift, vertical slices) | `tdd` (failing test first only when cheap) | — | checkpoint §5 red rule, `reviewers/bugs.md` | **ele's red rule** is stricter (pstack.md §4 says the same). Take tdd's tautological and mock-drift anti-patterns into `reviewers/bugs.md` |
| Two-axis review | `code-review` (Standards and Spec subagents, Fowler smell baseline) | `interrogate` | `/code-review` | `/ele:checkpoint`, `/ele:review` | **ele.** Conventions, spec and bugs reviewers, the "Shape" smells (`reviewers/conventions-prose.md` `## Shape`), and a re-review. Nothing to take |
| PR body | `pr` | `playbooks/opening-a-pr.md` | `/commit-push-pr` | `/ele:pr` | **ele**, already adapted from `pr`. Drafts only, each claim reviewed |
| Handoff | `handoff` (temp file) | `pause-safely`, `session-pickup` | "summarize from here" (`tips/claude-thariq-tips-16-apr-26.md`) | `/ele:handoff` | **ele.** Opens the next session from the start block |
| Research a question | `research` (background agent, primary sources, one cited Markdown file) | `how`, `why`, `recall` | Research workflows: "read-then-report… act only on approval" (`.claude/commands/workflows/best-practice/workflow-claude-skills.md`) | None outside the code (`ele:explorer`) | **research**, plus ele's claim checking (`ele:report-reviewer`) and `task lint-docs` |
| Writing agent docs | `writing-for-agents` (context pointers, the two loads, information ladder, completion criteria, leading words, pruning no-ops) | `no-prose`, `technical-writing` | `tips/claude-thariq-tips-17-mar-26.md` Tips 1-9 | `/ele:recipe` Draft, `internal/skilllint` | **writing-for-agents** for the prose; **ele's lint** for what can be checked |
| Domain language and ADRs | `domain-modeling`, `grill-with-docs` | `principle-model-the-domain` | — | plan-practices ADRs, plan-audit Close | **ele** for ADRs. domain-modeling's glossary challenge has no ele equivalent and only 3 uses |
| Module design | `codebase-design`, `improve-codebase-architecture` | `architect`, `arena` | — | `ele:architect` ×2 under different constraints (`plugin/skills/dev/SKILL.md` `## 4. Design`) | **ele.** Under 4 uses of the alternatives |
| Retro and self-improvement | `retro` | `reflect`, `correct`, `no-prose` | Boris "update your CLAUDE.md after every correction" | `/ele:recipe`, `/ele:mine`, `/ele:flag` | **pstack.md §3.1 `/ele:correct`** already plans this. retro adds nothing beyond it |
| Prototype | `prototype` | `playbooks/prototype.md` | README "Planning/Specs": "prototype rather than write a PRD" | None | No port; only 4 uses (§3) |

## 3. Per-skill decisions

Every decision is shaped by three principles, each cited:

- **Own words.** "ele's skills put an idea taken from another plugin in their own words
  rather than call that plugin's skill" (`.documentation/specs/design.md` `## Principles`).
- **Mechanical steps go into the binary or a hook**, and only judgment stays in a skill
  (`.documentation/research/determinism.md` §2, §3).
- **Every model-visible description costs listing room**, and that room is already full (§5).
  So a new skill is typed-only unless the model must reach it.

| Skill | Decision | Size |
| --- | --- | --- |
| grilling, grill-me, grill-with-docs | **Bring in as `/ele:grill`**, model-invoked, and pull the round rules into one shared reference | S–M |
| diagnosing-bugs | **Merge into `/ele:dev`** as a bug branch (`references/DIAGNOSE.md`), typed-only | M |
| research | **Bring in as `/ele:research`**, typed-only | M |
| writing-for-agents | **Merge** as `plugin/reference/writing-for-agents.md`, loaded by `/ele:recipe` and by checkpoint when the diff touches agent docs; add a description cap to `internal/skilllint` | S |
| tdd | **Merge** its tautological and mock-drift anti-patterns into `plugin/skills/checkpoint/reviewers/bugs.md`; drop the skill | S |
| pr | **Drop**: already `/ele:pr` | — |
| code-review | **Drop**: `/ele:checkpoint`, `/ele:review` | — |
| wayfinder | **Drop**: `/ele:plan`, `/ele:spec`. Keep ele's `wayfinder:` label checks, which depend on labels, not on the skill | — |
| domain-modeling | **Drop**, folding its glossary challenge into `/ele:grill` as a mode (`grill docs`) | (in grill) |
| prototype, codebase-design, improve-codebase-architecture, setup-matt-pocock-skills | **Drop**: fewer than 5 uses each, the last on 2026-10-15 | — |
| wizard, to-spec, to-tickets, implement, implement-spec, triage, handoff, retro, teach, to-questionnaire, wait-what, ask-matt | **Drop**: 0 uses | — |
| in-progress/*, misc/* | **Drop**: not loaded, 0 uses | — |

### `/ele:grill` (grilling, grill-me, grill-with-docs)

- **Why bring it in.** It is the most-used skill outside ele: 138 events in 113 sessions,
  through 2026-12-15. Users reach it through the "grill" trigger phrase: 137 of the 138 events
  are model Skill calls, and 1 was typed. That needs a description, so it stays model-invoked.
- **Shared reference.** Move the round rules into one reference, `plugin/reference/asking.md`.
  Today they are written three times: plan `## Asking` and `## Asking in rounds`, dev §3 and
  wrap §4. After the move, plan, dev, wrap and grill all point at the one file.
- **What changes from the original:**
  - **Rounds go through the question tool.** The recommended answer comes first, labelled
    `(Recommended)`, with at most 4 questions a call and the evidence in each option.
    grilling's prose and emoji format is dropped, because it does not reach Rex for iOS
    (`plugin/skills/plan/SKILL.md` `## Asking`) or a run tab's coordinator.
  - **Facts come from `ele:explorer` agents**, at most 3 and run with recall
    (`plugin/skills/plan/SKILL.md` `## Grounding`), not from a general subagent.
  - **The end is ele's.** A settled outcome is proposed as a `decision` note through
    `/ele:remember`. An unsettled one becomes a `Note`, `Candidate` or `Skip`, as wrap §4
    does now. grilling ends at "the user confirms" and keeps nothing.
  - **Keep grilling's "word each question so yes accepts the recommendation"** (1.3.2) and
    "do not act until the user confirms".
  - **`grill docs` mode.** Replaces grill-with-docs and domain-modeling: it challenges terms
    against `GLOSSARY.md` and offers an ADR only on plan-practices' three-part test.
- **Description.** Kept under 150 characters, leading with "grill".

### `/ele:dev` bug branch (diagnosing-bugs)

- **Why typed-only.** 25 of its 27 events were typed, so it costs no listing room.
- **Phase map:**
  - **Intake.** A bug or slow path picks the branch.
  - **Phase 1 (loop) and Phase 2 (reproduce, minimise).** These replace Explore for a bug.
  - **Phase 3 (hypotheses).** Goes to the user as a Questions round.
  - **Phase 5 (regression test, fix).** This is Build.
  - **Phase 6 (cleanup).** Goes to Checkpoint, whose §5 already makes the test go red.
- **Conflicts with the user's conventions** (`~/.claude/CLAUDE.md`), each resolved for the
  user:
  - **Persistence.** "Refuse to give up" and "Loop the trigger 100×" conflict with "Two
    attempts, then stop and report" and "Never loop to reproduce an intermittent failure."
    Keep the loop-building drive; a flaky repro becomes one captured run and a report.
  - **Asking.** "Don't block on it; proceed with your ranking if the user is AFK" conflicts
    with dev's rule that three approvals come before the build. Hypotheses go through the
    question tool.
  - **Live infrastructure.** "Permission to add temporary production instrumentation" and
    "access to whatever environment reproduces it" belong to the user ("Cluster access"). The
    skill prints the commands for the user to run.
  - **Git.** "Stated in the commit / PR message" conflicts with "Git is read-only for you".
    The correct hypothesis goes into the mini plan's Decisions and the `/ele:pr` draft.
  - **Secrets.** "Redact" and "build loops against env vars" meet the `av` rule: a loop
    needing a secret runs as `av inject +<KEY> -- <cmd>`.
  - **Output.** Every loop run is captured to `$SCRATCH` ("Running commands").
- **Mechanical parts, from `determinism.md`:**
  - Ship `hitl-loop.template.sh` as a plugin file. The repo already lints shell with
    shellcheck (`Taskfile.yml` `lint`).
  - Prove that Phase 5's mutation landed with `ele mutate` (`determinism.md` §3.5) once that
    exists, or a `diff` until then.
  - Record the `[DEBUG-<tag>]` prefix in the mini plan, so checkpoint can grep it as a scope
    step.
- **Not taken.** The 100× parallel stress loop, for the reason under Persistence above.
- **Alternative.** A standalone typed `/ele:diagnose`, for a diagnosis that ends without a
  fix, such as a performance investigation. Dev's size stop then proposes a plan. See §8.

### `/ele:research` (research)

- **Why bring it in.** 18 events, the last on 2026-12-16. This report and its two siblings in
  `.documentation/research/` were written this way.
- **Why typed-only.** 8 of the 16 namespaced events were model calls, so the model's own
  reach is lost; see §8.
- **What changes from the original:**
  - **The agent.** A background `ele:explorer`-type agent with a new
    `reference/researcher.md`, not a general agent.
  - **The output.** One file at the repository's research path (here
    `.documentation/research/<slug>.md`) or the place the user names.
  - **Claims.** Each claim cites a path with a heading or identifier (never a line number),
    is dated `as of`, and has any absence grepped and any completeness diffed (the user's
    "Claims about code").
  - **Review.** `ele:report-reviewer` checks the draft against its sources before the user
    sees it.
- **Mechanical parts.** `task lint-docs` already fails a line number under `.documentation/`
  (`CLAUDE.md` `## Docs`), so citation form is checked by CI and not by prose.
- **Dropped.** wayfinder's `research/<name>` branch push, which is a git write.

### `plugin/reference/writing-for-agents.md` (writing-for-agents)

- **Why a reference, not a skill.** 18 events, the last on 2026-11-13. It is used when
  editing skills or a `CLAUDE.md`, and that can be detected from the paths in a diff. Loading
  it by path rather than by description is the determinism report's point: a path check is
  exact, a description trigger is not.
- **Who loads it:**
  - `/ele:recipe` Draft and `references/AUDIT.md` read it.
  - Checkpoint §2 adds it to the conventions-prose reviewer's brief when the change list holds
    a `SKILL.md`, `AGENTS.md` or `CLAUDE.md`.
- **What changes from the original:**
  - **Pointers.** Its "context pointer" guidance is for agent documents. It is not a licence
    for document pointers in code comments, which the user forbids.
  - **Prose to lint.** Its checkable rules move into `internal/skilllint`:
    - a description length cap for model-invoked skills (claude-code-best-practice
      `best-practice/claude-skills.md`, "Frontmatter Fields (20)": a 1,536-character hard
      cap; recipe-scope's `recipe-desc-cap` sets the working cap);
    - the existing "Use when" rule;
    - a check that each typed skill sets `disable-model-invocation`, which its
      SKILL-MECHANICS "Invocation" argues for.

### Into `reviewers/bugs.md` (tdd)

- **Add two anti-patterns** that ele lacks (grep `tautolog`: none):
  - **Tautological:** the expected value is recomputed the way the code computes it.
  - **Mock drift:** a boundary mock does what the real dependency never does.
- **Drop the rest:**
  - "Confirm seams with the user before any test" duplicates dev's done-when round.
  - "Red before green" is checkpoint §5.
- **No conflict.** Its mocking guidance matches `~/.claude/conventions/services.md` (no
  `mock.Anything`).

### Drops, with what covers each

- **pr.** `/ele:pr` replaced it on 2026-11-25; `mp:pr` was last used on 2026-11-24.
- **code-review.** The checkpoint reviewers and `/ele:review`. The smell baseline is already
  in `reviewers/conventions-prose.md` `## Shape`.
- **wayfinder.** Last used 2026-10-29, after `/ele:plan` arrived on 2026-10-17. Its ticket
  writes conflict with "Issue trackers". `/ele:ticket-audit` still audits existing
  `wayfinder:` maps.
- **prototype and wizard.** No equivalent, but 4 and 0 uses. wizard writes `.env` files and
  `gh secret`, which conflicts with the `av` rule. If either is wanted, `/ele:recipe` can
  keep it as a user skill.
- **The 0-use skills.** Covered as the table in §1 shows, or not wanted.

## 4. claude-code-best-practice

### Already enforced by ele

- **Verify before done.** A Stop hook verifies the work (README "Hooks"; Boris 13 tips "12/")
  through `ele checkpoint gate` and `/ele:checkpoint`. "Give Claude a way to verify" is
  dev's done-when.
- **Plan before building, with an interview.** CLAUDE.md "Workflow Best Practices"; README
  "Planning/Specs". Covered by `/ele:plan` and `/ele:spec`, which ask through AskUserQuestion,
  and by the phase-gated items with done-whens.
- **Subagents for isolation.** Uncorrelated reviewers (`tips/claude-boris-2-tips-10-mar-26.md`
  "2/") are the explorer, architect and reviewers, each with a reference file. This is the
  Command → Agent → Skill shape (`reports/claude-agent-command-skill.md`).
- **Context hygiene.** "/clear plus a brief" over compaction for high-stakes work
  (`tips/claude-thariq-tips-16-apr-26.md` "Compacting vs. Fresh Sessions") is
  `/ele:handoff`. `ele stop-check` suggests `/compact` or `/ele:wrap` as context grows.
- **Measure skill use.** Thariq "Measuring Skills" is `ele events --kind skill` and
  `ele usage`.
- **Deterministic rules go in hooks.** `reports/why-harness-is-important.md` "Takeaways" is
  `determinism.md` and the user's guard hooks.
- **Progressive disclosure.** Thariq Tip 3: ele skills keep `references/` and `reviewers/`.
- **The description is a trigger.** Thariq Tip 6 is `internal/skilllint` `checkDescription`
  ("Use when").

### Take up

1. **A skill-cost report** (a command). `ele usage --skills` prints each listed skill's
   description characters beside its invocation count over a window, and flags the
   model-visible skills never invoked. This is best-practice's `/skill-doctor` idea
   (`best-practice/claude-skills.md`, official skill #18) built from ele's own events.
   ele has every input: injection bytes and skill events. On the counts above it would flag
   `/ele:setup` (266 characters, 0 events), wizard, and 4 of figma's 17 skills.
2. **Edit-time format and lint** (a hook). A PostToolUse formatter hook (Boris 13 tips "9/")
   is the same idea as `determinism.md` §2.1, `ele edit-check`. That ranks it third there, and
   this corroborates it, but it is not a new item.
3. **A description cap and typed-only check in `internal/skilllint`** (a project check, not a
   skill). It enforces "key use case first; truncated at 1,536"
   (`best-practice/claude-commands.md`, "Frontmatter Fields (20)") in CI, so every skill
   ele adds is held to it.

Also worth a look, smaller:

- **Lazy rules.** `.claude/rules/*.md` with `paths:` load only for matching files (CLAUDE.md
  "Workflow Best Practices"). `ele setup` could suggest it for `~/.claude/conventions/services.md`,
  which is reached today by a pointer line.
- **A Gotchas section per skill** (Thariq Tip 2), fed from the checkpoint log's recurring
  refuted findings (pstack.md §3.7).

### Conflicts with the user's conventions

- **Git read-only:**
  - one commit per file (CLAUDE.md "Git Commit Rules");
  - `/commit-push-pr` (Boris 13 tips "7/");
  - a `/go` skill that opens a PR (Boris 6 tips "6/");
  - `/loop /babysit` auto-rebasing (Boris 15 tips "3/").
- **Tracker writes need approval each time:**
  - loops that open or close PRs (Boris 15 tips "3/");
  - Claude posting to Slack (Boris 13 tips "11/").
- **No auto-approval:**
  - `.claude/settings.json` allows `Bash(*)`, `Edit(*)`, `Write(*)`;
  - `permissionMode: bypassPermissions` in `.claude/agents/development-workflows-research-agent.md`;
  - permission requests routed to a model for approval (README "Hooks"; Boris 10 tips "8c").
- **Cluster access:**
  - `kubectl`, `docker` and `gcloud` set to `ask` rather than denied, in `.claude/settings.json`;
  - pointing Claude at docker logs and BigQuery (Boris 10 tips "5/" and "9/").
- **Two attempts, then stop:**
  - "poke Claude to keep going" (Boris 15 tips "4/");
  - Ralph loops;
  - `/goal` running "nonstop" (`implementation/claude-goal-implementation.md`).
- **Claims are linked or dated:**
  - agents appending dated "Learnings" to their own definitions (`.claude/agents/presentation-*.md`);
  - an ever-growing, agent-written CLAUDE.md (Boris 10 tips "3/").
- **Secrets through `av`:** pasting an API key at a prompt (`tutorial/day0/README.md`
  "Method 2b").

## 5. Cost of the result

**What a session carries today.** Since 2026-12-01, `ele events --kind injection --name skills`
shows 2,076 skill-list injections:

- main sessions: median 30,015 bytes, maximum 30,156;
- subagents: median 30,028 bytes.

At about 4 bytes a token, that is about 7.5k tokens each. The near-constant maximum says the
listing sits at its budget: Claude Code's `skillListingBudgetFraction`, as
`.documentation/plans/recipe-scope.md` `## Context` records it. Past the budget, descriptions
are cut to names. That matches recipe-scope's `/context` reading of 2026-12-15, which found
"2 mattpocock skills listed by name only". So removing descriptions will not shrink the
listing below the cap. It lets the descriptions that are cut today back in.

Model-visible description characters, before and after:

| Source | Before | After |
| --- | --- | --- |
| mattpocock-skills (11 of 27 model-visible) | 2,156 description characters, plus about 300 of names | 0 |
| ele (11 of 18 model-visible) | 2,992 | 2,992 + `/ele:grill` (≤150) = about 3,140; about 2,870 if `/ele:setup` goes typed-only |
| `/ele:dev` bug branch, `/ele:research`, writing-for-agents reference, bugs.md additions | — | 0 (typed-only or reference) |
| **Net** | | **about −2,300 characters (about −580 tokens) of descriptions returned to the cut ones** |

The token figures are estimates at 4 characters a token. For scale:

- figma's 7,140 characters are three times the Matt Pocock plugin's share.
- The user's recipes take 17,604 characters, which recipe-scope addresses.

**Keeping ele's skill count from growing:**

- **Modes before skills.** A new ability is a mode or reference of an existing skill unless it
  needs its own trigger word. ele already does this: `plan new|convert`, `recipe audit`,
  `plan-audit candidates|close`. Here that means the dev bug branch, `grill docs`, and
  writing-for-agents as a reference.
- **Typed-only by default.** `disable-model-invocation: true` costs no listing room
  (SKILL-MECHANICS "Invocation"; confirmed by this session's listing). A skill is
  model-invoked only when the user reaches it in prose (grill) or another skill must reach
  it.
- **References loaded by path, not by description.** A checkpoint brief that adds a
  reference when the change list matches a path costs nothing until it fires, and fires
  exactly.
- **Measure, then prune.** The `ele usage --skills` report above. Make a model-visible skill
  with no events over 60 days typed-only.
- **A lint gate.** The description cap and typed-only check in `internal/skilllint`.

## 6. Licensing and attribution

| Source | Licence | Holder | Copying or adapting requires |
| --- | --- | --- | --- |
| mattpocock-skills (`LICENSE`) | MIT | © 2026 Matt Pocock | Its copyright and permission notice in "all copies or substantial portions" |
| pstack (`LICENSE`) | MIT | © 2026 Lauren Tan | The same. Nothing is copied from pstack here; the bug-fix line is an idea restated |
| claude-code-best-practice (`LICENSE`) | MIT | © 2025-2026 Shayan Rais | The same, for the repository's own text. `tips/` and `videos/` summarise and transcribe third parties (Boris Cherny, Thariq and others), whose text the MIT grant does not cover: take ideas, not wording |
| ele (`LICENSE`) | GPL-3.0-or-later | — | MIT text can be combined into a GPL-3.0 work if its notice is kept |

What this means for the ports:

- **Precedent.** `plugin/skills/pr/references/CREDITS.md` names the source, version and path,
  says what was adapted, and carries the MIT notice. `README.md` `## Licence` points at it.
  Each ported skill gets the same: `/ele:grill`, the dev bug branch, `/ele:research`,
  `reference/writing-for-agents.md` and the bugs.md additions.
- **Own words.** The design principle above already asks for this. Ideas are not
  copyrightable, so notices are strictly needed only where wording or the script survives.
  `hitl-loop.template.sh` would be copied nearly as is, so its notice is required. Keeping a
  CREDITS entry for each adaptation regardless matches the pr precedent and costs nothing.
- **Third-party material.** Matt Pocock's `pr/CREDITS.md` credits Dex Horthy's `show-me`
  (humanlayer), whose licence ele does not carry. None of the skills ported here draws on it.

## 7. Migration order

Each step leaves the plugin installed until step 7.

1. **Baseline.**
   - Overlap: recipe-scope's `skill-link-probe` takes a `/context` baseline and
     `recipe-desc-measure` compares against it. Removing the plugin between them would
     confound that comparison, so either remove the plugin before `skill-link-probe`, or
     record the removal date in recipe-scope's `## Context`.
   - Date these counts in the plan this becomes.
2. **Shared asking reference** (S). Move the round rules into `plugin/reference/asking.md`
   and point plan, dev and wrap at it. No behaviour change. Checkpoint, plus the existing
   eval cases on the user's word (`CLAUDE.md` `## Evals`).
3. **`/ele:grill`** (S–M), with `grill docs`. Credits. Rows in `docs/commands.md` and
   `README.md` (the skill lint fails without them), and the design spec `## Names`.
4. **The dev bug branch** (M). `references/DIAGNOSE.md`, `hitl-loop.template.sh`, credits,
   and a docs/dev.md section.
5. **`/ele:research`** (M). `reference/researcher.md`, report-reviewer wiring, credits and
   docs rows.
6. **writing-for-agents reference and tdd anti-patterns** (S). Wire them into recipe and
   checkpoint, and add the skilllint description cap and typed-only check with a test seen
   red.
7. **Disable, then uninstall.**
   - The user disables `mattpocock-skills@claude-plugins-official` in both profiles
     (`/plugin`, or `claude plugin disable`; check `claude plugin --help` first) for two weeks.
   - Then the user uninstalls it. Settings and plugin state are the user's to change.
8. **Check nothing was lost:**
   - **Every used skill has a home.** Each of the 15 skills with an event in §1 maps to an
     ele destination or a recorded drop. Diff the two lists: 15 in, 15 out.
   - **The new homes are reached.**
     `ele events --kind skill --since <disable date> --limit 0 --no-sync` shows `ele:grill`
     and the dev bug branch where `mattpocock-skills:*` used to appear.
   - **Nothing still calls the old names.** A grep of
     `ele events --kind tool-error --since <disable date>` finds no `mattpocock-skills`
     skill call.
   - **The plugin is gone.** `~/.claude/settings.json` `enabledPlugins` has no
     `mattpocock-skills` key, `~/.claude/plugins/cache/claude-plugins-official/mattpocock-skills`
     is absent, and a fresh session's `/context` lists no `mattpocock-skills:` skill.
   - **Old links still resolve.** `plugin/reference/plan-practices.md` and `docs/pr.md` link
     to github.com/mattpocock/skills, which an uninstall does not break.

## 8. Open questions

1. **`/ele:grill`.** Model-invoked, so "grill me" in prose still triggers it (about 150
   characters in every listing)? Or typed-only, with the user typing `/ele:grill`?
2. **Diagnosis.** Inside `/ele:dev` as a bug branch, which ends in checkpoint and wrap? Or a
   standalone typed `/ele:diagnose`, for diagnoses that end with no fix?
3. **`/ele:research`.** Typed-only, losing the model's own reach (8 of 16 namespaced events
   were model calls)? Should `ele:report-reviewer` check every research file, at a subagent
   run each?
4. **prototype and wizard.** Kept as user recipes through `/ele:recipe`, or dropped
   outright?
5. **Order against recipe-scope.** Should the uninstall come before recipe-scope's
   `skill-link-probe` baseline, so the baseline is the post-removal listing?
6. **Suggestions outside scope.** Disable `feature-dev`, unused since 2026-11-11? Turn
   `figma` on only for design work? Make `/ele:setup` typed-only (0 events)?
7. **`ele usage --skills`.** Its own plan, or an inbox item on recipe-scope, whose why
   (listing room) it serves?
