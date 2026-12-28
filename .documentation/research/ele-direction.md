# Where ele goes next: the decisions

Written 2026-12-27 from four investigations run that day:

- the item lifecycle, timed from transcripts;
- complexity against value;
- harness coupling in the code;
- the harness landscape ([harness-landscape.md](harness-landscape.md)).

It also draws on [ele-improvements.md](ele-improvements.md). Every figure is as of that date. Unless a line says otherwise, a figure covers the 30 days before it in claude-ephant, or 60 days across every project where a line says "all projects". Re-measure before building on one.

## What the evidence says

### 1. The cost is review and asking, not writing

Twelve pickup sessions, covering 24 item cycles from 2026-12-23 to 2026-12-27, took a median of 28.7 minutes of agent time per cycle:

| Phase                       | Share of agent time |
| --------------------------- | ------------------- |
| Actual work                 | 34%                 |
| Re-review (§8)              | 23%                 |
| First review (§1–§6)        | 20%                 |
| Premise check               | 8%                  |
| Pickup, tick, close, after  | 15%                 |

Plan-file edits took 5% of agent time, although a cycle makes 15.8 of them. The checkpoint that writes a tick runs a median 8.3 minutes to the tick question, then the user takes a median 3.5 minutes to answer. Another 7.9 minutes run from the answer to the log.

How it was measured, so a later run can repeat it:

- **Sessions:** every main transcript of claude-ephant started 2026-12-23 to 2026-12-27 with a typed `/ele:plan` that had no `new`, `convert` or `run tab` argument and ran at least one `ele checkpoint log`, excluding sessions still live while measuring. A cycle runs from a typed `/ele:plan` to the next typed `/ele:` command other than `/ele:checkpoint`, and only cycles reaching a checkpoint count: 24 cycles in 12 sessions.
- **Agent time:** each gap between main-thread timestamps gets one label. A gap with a question pending is ask wait. A gap ending at a typed prompt, or after a turn end, is idle. A gap with a tool pending is that tool's execution. A gap ending at a subagent's notification while the main thread waits is agent wait. Anything else is model generation, charged to the tool call it produced. Ask wait and idle are left out.
- **Phases:** run in order, each marker counting only from the phases named here, so pickup's own `ele plan show` starts no tick phase. Premise starts only from pickup, work only from pickup or premise, tick only from first review, re-review only from first review or tick, close only from first review, tick or re-review; a first-review marker after the log starts a new first review, and a typed `/ele:checkpoint` starts one from any phase. Two markers go back during close: a plan-file edit returns to tick, a re-review launch to re-review. The markers:
  - pickup: the typed `/ele:plan`;
  - premise: the first explorer launch;
  - work: the first edit to a non-plan file, or a test;
  - first review: the checkpoint skill, `ele checkpoint scope` or `freeze --start`;
  - tick: `ele plan list` or `show`, `ele run tab`, or a tick question;
  - re-review: `ele checkpoint hash`, a second freeze or a re-review launch;
  - close: `ele checkpoint commits` or `record`, or `ele run report`;
  - after: `ele checkpoint log`.
- **Corrections:** shell runs inside checkpoint phases, such as the live runs a done-when asks for, count as work. Subagent transcripts' own timestamps were unreliable as durations, so agent time comes from the main thread's waits. Waits are counted whole in each session, not divided between sessions run in parallel.

The baseline's median minutes per cycle, by phase: pickup 0.9, premise 2.7, work 4.8, first review 6.4, tick 0.3, re-review 7.3, close 0.5, after 0.6.

Section 2's two run baselines:

- **Plan-only commits:** `git log --since=60.days --no-merges --name-only`, run on 2026-12-27, in each checkout a run ledger's `spawn` event names, 10 repositories; a commit is plan-only when every path it changes is under `.documentation/plans/`.
- **Alignment tabs:** every `spawn` event the run ledgers held, 2026-12-12 to 2026-12-27; one carrying a `plans` key counts as an alignment tab, any other as an item tab.

A re-run counts the same things from the release's date: the commits since it and the spawn events since it.

### 2. ele's own machinery produces much of the docs work

- **Plan-only commits:** across the 10 repositories super-agent runs touch, 803 of 2,025 non-merge commits (40%) changed only `.documentation/plans/`. Of the 615 commits run tabs made, 329 (53%) were plan-only.
- **Alignment tabs:** runs spawned 1,133 read-only alignment tabs against 306 item spawns. Their verdicts were 2,005 holds and 184 misaligned (8.4%). The misaligned ones sampled were plan text conflicting with other plan text. 63 `align-<n>` tabs then edited plans, and those edits made more plans due for alignment.
- **plan-audit is mostly machine-run:** 86–96% of its invocations were these alignment tabs.
- **Plan-only checkpoints:** 39 checkpoints in claude-ephant covered plan files alone, a median 11.7 minutes each.

### 3. The checkpoint is both the largest cost and the largest value

Across all projects it ran 2,632 times, at a median of 9.3 minutes. It takes 30% of main-thread model calls and 40% of subagent calls. Its bugs reviewer confirmed 103 blockers and 2,016 defects, and 81 bug defects were found at re-review in 30 days.

The prose reviewer is the volume. Its confirmed findings were 5,439 quality and 5,139 nit, against 398 defects. Re-reviews logged 4,803 findings "broken by a fix", and 87% of re-review findings are about the fixer's own edits.

The tick line is judged twice:

1. The spec reviewer gives a per-requirement verdict.
2. The tick line restates that verdict.
3. The re-review checks the restatement against the same evidence.

Since 2026-12-23 that second check found 1 defect in 35 checkpoints, a wrong date. The rule in `checkpoint/references/PLAN.md` makes a written tick a fix that §8 re-reviews. In practice that rule alone started only 8 of 219 re-reviews; fixes started the rest. Dropping the rule saves the spec lens and a regate, not the round.

### 4. Questions almost always take the recommendation

95% of 983 answered questions took the recommended option. Every tick (62/62), reword (58/58) and blocker removal (8/8) did. Bookkeeping questions were 36% of all questions, about 1,360 minutes of waiting in 30 days.

### 5. Prose outweighs code, and much of it describes ele

Active plans hold 116k words, specs 94k, skills 64k and user docs 42k, against 37.8k lines of Go. About 75% of the plan words are in plans about ele's own process. 19 of the 34 plan candidates are ele measuring or testing itself, and seven open items are pure re-measurements.

### 6. Some features see little use

- `/ele:mine` and `internal/mining`: 2.3k Go lines and 2.6k words, last run 2026-10-17.
- `ele ticket claims` and `/ele:ticket-claims`: no calls in 60 days.
- `/ele:checkpoint-stats`: typed 3 times.
- ticket-audit: invoked 12 times ever, while plan-audit loads all of it plus a 536-word translation layer.
- pr and write-report share a skeleton, a reviewer and a voice, with 11 and 34 uses.

### 7. The core is mostly harness-neutral, but it speaks Claude Code's dialect

**The Go core.** Of 23.2k lines in `internal/`:

- About 31% is fully neutral: store, notes, plan, spec, ticket, config and archive.
- About 54% is neutral logic that reads Claude Code's transcript or hook shapes: index, checkpoint, editcheck and mining.
- About 15% faces the harness directly: transcript, profile, harness and run.

**How omp works.** omp runs through adapters, not an interface:

- `transcript.Format` rewrites omp lines into Claude Code lines.
- A 292-line TypeScript shim covers 7 of the 17 hook commands.
- 11 sites in `cmd/ele` branch on the harness.

**The three hardest couplings:**

1. **Turn-end enforcement.** The checkpoint gate, the notes ask, run idle detection and commit consent each need two things together: a Stop hook that can continue the turn, and a live transcript ele can read.
2. **The transcript format.** ele's internal format is Claude Code's undocumented JSONL line.
3. **super-agent.** About 5.5k Go lines plus a 6.3k-word skill, tied to Rex, SendMessage, Claude's question tool and its permission hooks.

**Skill text.** About 85–90% of skill text is procedure any capable agent could follow; super-agent is the exception, at about half. The harness-specific parts are few but load-bearing: the question tool, which has no fallback; named parallel subagents, which have one; and background waits.

### 8. The harness landscape splits two ways

- **Skills port.** Agent Skills (`SKILL.md`) is a shared standard: Claude Code, Codex, Gemini CLI and OpenCode follow it, and omp reads the same folders.
- **`AGENTS.md`** is read natively by Codex, OpenCode and omp. Claude Code reads it only without a `CLAUDE.md`.
- **Hooks split into two families.** Claude Code, Codex and Gemini CLI run a command with stdin JSON and exit code 2 to block, each with its own event names. omp and OpenCode run hooks as in-process TypeScript.
- **Prompting guides.** Neither vendor claims its models follow long procedures better. Both say current models follow instructions literally, and both warn against emphatic wording. OpenAI warns that contradictions hurt GPT models most.
- **Gemini CLI** was replaced by Antigravity CLI on 2026-06-18.

## The pattern underneath

**ele keeps state in prose and pays models to keep that prose true.**

Plans hold both intent and status as prose. Models write it, models review it, models re-read it to check one plan against another, and models re-measure the claims in it. The cost scales with words written times model reads:

- alignment tabs re-reading plans after every commit;
- the prose reviewer polishing lines that the plan's close deletes;
- re-reviews checking the fixer's rewording.

The same pattern is what ties ele to one harness and one model family. A state machine written as prose, such as super-agent's 2,210-word Judge, works only as well as one model follows it under one harness's tools. The same logic in the binary works under any harness.

One principle would cover most of the decisions below:

- **The binary owns state and decides what is mechanical.** Ticks, progress lines, inbox entries, blockers, verdicts, run event dispatch, alignment relevance.
- **The model judges.** Design, does this code meet this requirement, is this claim true.
- **The user consents once per unit of work, not once per bookkeeping line.**

Two smaller patterns sit beside it:

- **The review loop reviews itself.** A fix triggers a re-review, which finds the fix's wording, which triggers a fix. Bounding it to behaviour-changing fixes keeps the 81 bug defects a month and drops most of the rest.
- **ele measures itself through plan items.** Self-measurement is valuable as a tool run on demand (`self-audit`). As plan items it is work that feeds more plan work.

## Decisions

Each decision gives its options, a recommendation, and what it means for other harnesses.

### D1. Where plan status lives

- **a.** As now: status is prose in the plan, written by the model and reviewed.
- **b.** Status lines (tick, progress, inbox entry, blocker) are written only by `ele plan tick|progress|inbox|block` in a fixed format. `ele plan check` validates them, and they are excluded from model review. Requirements, decisions and done-whens stay reviewed prose.
- **c.** Status leaves the plan file for ele's store, and the plan holds intent only.

Recommendation: **b**. It keeps status diffable in git and visible to teammates, which c gives up. Harness-neutral, since the binary writes the lines.

### D2. Who authors the tick

- **a.** As now: the main session words it after the review, and §8 re-reviews it.
- **b.** Claim first: the tick is drafted before §4, the spec reviewer judges code and claim together, and a written tick stops counting as a fix.
- **c.** The binary generates the tick line from the recorded spec verdicts and gate result.

Recommendation: **b now, c with D1**. b keeps the rule that a closure does not rest on its author's word, because an independent reviewer judges the claim. Harness-neutral.

### D3. Consent for bookkeeping

- **a.** One question per tick, reword, blocker and inbox decision.
- **b.** The recommended option is applied and listed in the final report or the commit question, where the user can veto it. Questions stay for design, scope and commit.
- **c.** A setting per kind of question.

Recommendation: **b**. 95% of these took the recommendation, and the tick veto was used 0 times in 62. It also removes most dependence on the question tool, which Codex does not document and the other harnesses shape differently. The user's git and tracker rules are untouched.

### D4. What the re-review covers

- **a.** As now: any fix re-reviewed by every lens that applies.
- **b.** Only fixes that change behaviour are re-reviewed: code, tests and skill text, since skill text is behaviour in this repository. Wording-only fixes go to the edit-time checks.
- **c.** b, and nits are reported but not fixed inside the loop.

Recommendation: **c**, after one eval comparing a seeded checkpoint under both rules. It keeps the 81 bug defects a month found at re-review and gives up about 4 prose defects a month. The inline fallback makes it harness-neutral.

### D5. Prose review of plan files

- **a.** As now.
- **b.** Plan files get `ele plan check`, the docs lint and the spec lens on claims, but no style review.

Recommendation: **b**. A plan is deleted at close, so polishing its wording buys nothing that lasts.

### D6. Super-agent alignment

- **a.** As now: an alignment tab after commits, 92% holds.
- **b.** A binary pre-filter in `ele run align` records holds without a session when a commit touches nothing the plan cites: paths, `blocked:` targets, identifiers.
- **c.** Align at boundaries only: when an item other plans wait on is ticked, or once per batch.
- **d.** Drop alignment tabs.

Recommendation: **b and c**, and first replay the 2,189 recorded verdicts against b's rule to measure its hit rate. Harness-neutral, and alignment refuses to run under omp today.

### D7. Super-agent's Judge in the binary

- **a.** As now: the 2,210-word Judge section dispatches each `ele run wait` event in prose.
- **b.** `ele run wait` prints each event's next command and the message for the user. The skill shrinks to judgement calls.

Recommendation: **b**. The run family has the highest fix rate: 30 of 73 commits, 41%. b is also a prerequisite for any coordinator that is not Claude.

### D8. Cuts and merges

Each is a separate yes or no:

- Cut `/ele:mine` and `internal/mining`.
- Cut `ele ticket claims` and `/ele:ticket-claims`.
- Cut the `/ele:checkpoint-stats` command, keeping `ele checkpoint stats`.
- Merge ticket-audit into plan-audit.
- Merge pr into write-report as a format.
- Prune the plan candidates that are ele measuring itself, moving the measurements to `self-audit`.

Recommendation: all, each asked separately.

### D9. Harness strategy

- **a.** Claude Code first; other harnesses best effort through adapters, as omp is now.
- **b.** ele-owned contracts first, adapters after:
  - a documented ele hook protocol, Claude Code's shape as its first version;
  - an ele transcript event format, building on `transcript.Entry`;
  - one Go harness descriptor with capability flags in place of the 11 branch sites and direct `CLAUDE_*` reads;
  - a text fallback for the question tool.
- **c.** Parity across harnesses now.

Recommendation: **b**. Order it: descriptor and capability flags, then the transcript format, then a Codex adapter once a GPT need is real.

This decision also needs a product ruling: under a harness that cannot continue a turn from a Stop hook, does ele degrade to memory only (notes, recall, start block) or refuse to install? The recommendation is memory only. Settle omp-support's nesting-probe and harness-pick first, since harness detection under nesting gets harder with a third harness.

### D10. Skill shape

- **a.** As now.
- **b.** The skill diet:
  - each skill follows the Agent Skills core plus ele's extensions;
  - the deterministic steps move into the binary, per D1, D3 and D7;
  - a word cap per skill (the spec recommends a `SKILL.md` body under 500 lines);
  - one rule per concern, scope stated, and no contradictions or shouted emphasis, per both vendors' guides.

  super-agent stays Claude Code and Rex only for now.

Recommendation: **b**. It was recommended once before and not done; super-agent has since grown to 6.3k words.

### D11. Distribution

- **a.** As now: `ele` on `PATH`, with no version floor in the manifest.
- **b.** An `engines.claude-code` floor and a `version` in `plugin/.claude-plugin/plugin.json`, plus a version handshake from hooks to `ele` (`internal/hookversion` exists).
- **c.** Ship `ele` in the plugin's `bin/`.

Recommendation: **b**. `bin/` is Claude Code's alone, while a binary on `PATH` serves every harness.

## Suggested order

1. **Cheap, high certainty:** D2b, D3b, D5b, D8, D11b.
2. **Measured first:** D4c (one eval) and D6 (verdict replay).
3. **Binary work:** D1b with D2c, D6b and c, D7b.
4. **Portability:** D9b and D10b.

The lifecycle investigation guessed D1, D2 and D3 together bring a cycle from 28.7 to about 20–22 minutes of agent time. If D6b's replay shows most holds are predictable, it removes most of the 1,133 alignment sessions. Both are guesses until measured.

These decisions touch active plans:

- D2 and D4 touch checkpoint-cost.
- D3 touches plan-review-asks.
- D4 touches edit-time-checks.
- D9 touches omp-support.
- D6 and D7 touch super-agent.

## Not checked

- **Subagent relaunches:** 195 of 799 subagent launches since 2026-12-10 were refused once by a hook and relaunched. The cause is unknown and cheap to diagnose.
- **Run tabs vs interactive sessions:** model calls are not split between them per skill, since `ele usage` has no session filter.
- **Codex:** every claim about it is unconfirmed. No `codex` binary is on this machine, and its transcript format and ask tool were not found.
- **Hook latency:** unmeasured.
- **Item spawns:** 306 by the ledger's spawn events against 252 counted another way; the difference was not traced.
