# Determinism: catching defects at the edit, and moving mechanical steps into `ele`

Measured 2026-12-16 against ele at `main` 32ce8cf, with the installed release's
data directory (`ele status`: `~/Library/Application Support/claude-ephant`).
This follows `.documentation/research/pstack.md` and does not repeat it. Where
an idea touches one of its ideas, the section number is given.

## How the numbers were measured

Every figure below comes from one of these sources, read on 2026-12-16:

- **Checkpoint log.** `ele checkpoint stats --since 90d`, and a script that
  read `logs/checkpoints.jsonl` directly: 2,831 records, 2026-10-15 to
  2026-12-16, holding 23,915 findings. The log's `category` field is free
  text, so findings were grouped by regular expression over `category`
  ("ordering" matches `ordering`, `order`, `unsorted`, …), and a second pass
  matched the `summary` field. Each group's pattern is a judgment call. Treat
  the counts as accurate to roughly ±20%.
- **Tokens by skill.** `ele events --kind tokens --since 2026-11-16 --limit 0`,
  once unfiltered and once per skill with `--during <skill>`, summed by the
  event's `subagent` flag. A `--during checkpoint` window runs from the skill's
  call to the next prompt, another skill, or two hours later, so it also counts
  the fixes made inside a checkpoint.
- **Subagents by role.** A script that read every
  `~/.claude/projects/*/*/subagents/agent-*.meta.json` (for `agentType` and
  `description`) and its `.jsonl` (for usage and tool calls), files changed
  since 2026-11-16, `/private/tmp` projects excluded. A launch whose
  description contains "checkpoint" or "re-review" counts as a checkpoint role.
  Many bugs reviewers launch as `general-purpose` with a description that
  doesn't say "checkpoint", so checkpoint's share here is a lower bound.
- **Main-thread calls inside a checkpoint.** A script over main transcripts
  since 2026-11-16. A run starts at a `Skill` call to checkpoint or a typed
  `/ele:checkpoint`, and ends at `ele checkpoint log` or the next real prompt.
  It found 328 runs, against 1,164 logged in the same window: runs started
  some other way (a Stop-hook continuation, a run tab) are missed. Each call
  was classified by its tool and its command text.
- **The user's own guard hooks.** `~/.claude/logs/hooks-2026-*.log`, written
  by `~/.claude/hooks/hook-log.sh`, 2026-09-29 to 2026-12-16.
- **`ele usage --since 60d`** (from 2026-10-17: 1,492 sessions, 12,336
  prompts).

## 1. Where the cost is today

### Checkpoint is the largest single sink

In the 30 days from 2026-11-16, measured by `ele events --during checkpoint`:

| Measure | Inside checkpoint | All sessions | Share |
| --- | --- | --- | --- |
| Output tokens | 33.1M | 135.9M | 24% |
| Cache-write tokens | 161.6M | 728.0M | 22% |
| Cache-read tokens | 6.25B | 33.60B | 19% |
| Model calls | 41,333 | 176,299 | 23% |

The log holds 1,164 checkpoints in that window. That is about 28k output
tokens, 5.4M cache-read tokens and 35 model calls per checkpoint. The skills
that follow checkpoint are plan-audit (10.6M output, 8%), plan (10.2M, 8%) and
dev (2.3M).

Wall time, from `ele checkpoint stats --since 90d`: median 7.7 min per
checkpoint (full 13.0, small 3.5). Over the whole log, with each run capped at
2 h, the total is 664 h. By change size, 2026-11-16 to 2026-12-16:

| Lines changed | Runs | Median min | Confirmed findings per run | Blocker or defect per run | Runs with ≥1 blocker or defect |
| --- | --- | --- | --- | --- | --- |
| 0–10 | 153 | 2.3 | 2.2 | 0.16 | 20 (13%) |
| 11–30 | 155 | 4.4 | 4.2 | 0.32 | 27 (17%) |
| 31–100 | 238 | 7.7 | 6.2 | 0.61 | 79 (33%) |
| 101–300 | 269 | 13.9 | 9.5 | 1.10 | 146 (54%) |
| 301+ | 349 | 21.6 | 14.9 | 2.08 | 268 (77%) |

Ceremony already scales with size. The freeze picks small mode at ≤40 lines,
or ≤100 for docs (`internal/checkpoint` `smallLines`, `smallDocLines`), and
small mode runs one reviewer. Even so, the re-review ran in 322 of 438 small
checkpoints (74%). A diff of 10 lines or fewer still turns up a confirmed
blocker or defect in 13% of runs, so dropping review on small diffs would cost
real defects. This bears on the blog post's advice to skip the workflow for
small edits.

### Subagent roles (30 days, by transcript)

| Role | Runs | Median min | Tool calls per run | Output per run | Share of subagent output | Share of subagent cache-read |
| --- | --- | --- | --- | --- | --- | --- |
| general-purpose (includes unnamed bugs reviewers) | 659 | 3.1 | 29.3 | 19.3k | 27.0% | 43.0% |
| ele:explorer | 505 | 2.3 | 34.0 | 13.9k | 14.9% | 17.2% |
| checkpoint re-review | 813 | 1.0 | 15.7 | 9.1k | 15.7% | 9.6% |
| checkpoint conventions-prose | 507 | 1.3 | 18.4 | 10.7k | 11.6% | 8.1% |
| checkpoint spec | 478 | 0.9 | 12.9 | 6.7k | 6.8% | 4.2% |
| checkpoint bugs (named) | 153 | 2.7 | 23.8 | 14.8k | 4.8% | 7.0% |
| checkpoint small, other | 261 | 1.3 | 12.9 | 8.5k | 4.7% | 3.5% |
| ele:plan-reviewer | 167 | 2.6 | 20.3 | 20.2k | 7.2% | 1.7% |
| ele:architect | 63 | 7.4 | 54.1 | 39.7k | 5.3% | 3.2% |

Named checkpoint roles alone account for 44% of subagent output. The re-review
is the most-launched agent of all (813 in 30 days). Reviewers' Bash calls are
mostly reads: the conventions-prose reviewer ran `grep` 1,650 times and
`ele checkpoint density` 294 times.

### What the reviewers find, by class

All 23,915 findings, 2026-10-15 to 2026-12-16 (category grouping; ±20%):

| Class | Findings | Share | Mechanically checkable? |
| --- | --- | --- | --- |
| Bugs: logic, edge cases, races and the rest | 7,179 | 30.1% | No |
| Claims: overclaim, wrong, false, unverified | 3,311 | 13.9% | No |
| Stale claims, comments, docs | 2,157 | 9.0% | Rarely (149 name a removed identifier, flag or path, by `summary`) |
| Tests: coverage, untested, weak, vacuous | 2,103 | 8.8% | Partly (mutation finds them) |
| Wording, prose, voice | 1,936 | 8.1% | No |
| Spec: missing requirement, unasked change | 1,278 | 5.4% | No |
| Comments: wrong, inaccurate, misplaced | 1,031 | 4.3% | No |
| Duplication, not reused | 984 | 4.1% | No |
| **Ordering** | **957** | **4.0%** | **Yes** |
| Restating, redundant or verbose comments | 652 | 2.7% | Partly ("restates its name" is) |
| **Format and wrap (line width, ragged wrap)** | **568** | **2.4%** | **Yes** |
| Naming, abbreviations | 451 | 1.9% | Partly (177 summaries name an abbreviation) |
| Undated claims | 273 | 1.1% | Partly |
| **Document and code pointers in comments** | **231** | **1.0%** | **Mostly** |
| Lint | 114 | 0.5% | Yes |

Ordering, format and pointers, the fully mechanical classes, add up to 1,756
findings (7.3%). The partly mechanical classes add up to another 1,376 (5.8%).
Every one of those findings cost a reviewer's read, a parent's verdict, an edit
and a log entry.

Matching the `summary` field instead finds 2,771 findings (11.6%) about plan
lines: ticks, progress lines, done-whens, `next:` lines. 1,007 of them were
raised at re-review.

### Fixes are where defects are born

- 4,515 findings (18.9%) carry `origin: fix`: a fix made during the same
  checkpoint introduced them.
- The re-review raised 5,019 findings, 84% of them fix-origin. Ranked by
  class: claims 1,039, wording 657, stale 420, tests 380, format and wrap 226,
  comments 205, ordering 149.
- `ele checkpoint stats` agrees: the re-review ran in 2,432 of 2,806
  checkpoints and found something confirmed in 1,727, with 3,839 findings
  "broken by a fix" against 594 "missed by the first review".
- Format and wrap is the class fixes break most, relative to its size: 241 of
  568 findings are fix-origin.

The skill already knows this. `plugin/skills/checkpoint/SKILL.md` §5 says
"three in four re-review findings were something a fix broke, mostly comments
and ordering". Its remedy is three prose bullets the parent must remember.

### Prose rules the model keeps breaking (user hook logs, 2026-09-29 to 2026-12-16)

| Rule (global CLAUDE.md) | Hook decision | Count |
| --- | --- | --- |
| Never chain `cd` with an edit | deny | 878 |
| Capture output to a file, never pipe to `tail`/`head` | deny 255, ask 367 | 622 |
| No document pointers in comments | ask | 136 |
| No `mock.Anything` | deny | 46 |

Each of these is a rule the model reads every session in CLAUDE.md and still
broke at that rate. Each denial cost a model round trip. A hook placed before
the call is what holds these rules today, not the prose.

The opposite case: the two-attempts rule and the never-rerun rule hold without
any tool. In the 30 days from 2026-11-16, 242 main sessions made 38,320 Bash
calls. Not one streak of three or more identical failing calls appeared, and
only 103 calls repeated the previous call exactly (14 of those piped to
`tail` or `head`).

### Mechanical work in the parent during checkpoint (328 runs, 30 days)

35.9 tool calls per run:

- 7.0 code or doc edits (fixes, mutations and restores)
- 3.9 `ele checkpoint` bookkeeping (`check`, `freeze`, `hash`, `record`)
- 3.7 reads (`grep`, `sed`, `cat`)
- 3.6 plan-file edits
- 3.6 reviewer launches
- 3.1 gate, test or lint runs
- 2.1 `ele plan`, `recall`, `context` or `run`
- 1.3 git status or diff
- 1.0 CI or task config reads
- 0.7 `ele checkpoint log`
- 0.7 scratchpad writes

### Mutations

From the log:

- **Since 2026-10-15:** 14,023 mutations, 518 of them "did not compile or did
  not land" (3.7%).
- **Since 2026-11-16:** 7,483 mutations over 1,169 checkpoints, 620 of which
  mutated at least once (median 2 per checkpoint, mean 6.4), and 219 of which
  were inconclusive.

Each mutation is three tool calls or more: apply, run, restore. Checking that
the mutation landed is a fourth, and §5 requires it.

### Variance the log itself shows

- `category` holds 4,653 distinct values across 23,915 findings. 3,111 of them
  occur exactly once, and the top 25 cover 38% of findings.
- Gate findings name their source 124 different ways (`gate`, `task check`,
  `backend-lint shadow`, `backend-lint (shadow)`, `lint (shadow)`, …).

So the same defect class gets a different label on each run, and the same
gate gets described differently from one run to the next. That makes
`ele checkpoint stats`, `/ele:mine` and this report less exact than they could
be.

### Context injected without being asked for

`ele usage --since 60d`:

- The skill list: 50.9 MiB in main sessions and 90.0 MiB in subagents, about
  24.8k tokens per session.
- `PostToolUse:Edit` output: 3.3 MiB, 588 tokens per session. This is the
  user's `~/.claude/scripts/file-density.py` hook, already shifted left from
  checkpoint's density step.

The skill-list cost is the subject of `.documentation/plans/recipe-scope.md`
(items `recipe-scope-skill`, `recipe-desc-cap`, `start-block-budget`). It is
not proposed again here.

## 2. Shift left: catch each class at the edit

The pieces exist already:

- **ele hooks.** ele has no `PostToolUse` hook of its own, and its PreToolUse
  hooks act only in run tabs (`plugin/hooks/hooks.json`).
- **The user's hooks.** PreToolUse guards in `~/.claude/hooks/guard-edits.sh`
  (generated files, hand-written migrations, mock matchers, document pointers)
  and `guard-bash-habits.sh` (`cd` chains, slow pipes), plus a PostToolUse
  density hook.
- **Speed.** `ele version` starts in 0.01 s and `ele checkpoint check` takes
  0.11 s (timed 2026-12-16), so an ele process per edit is affordable.
- **A past decision.** `.documentation/specs/checkpoint-and-ticket-audit.md`,
  a `Not doing:` line under the gate, rejects a PostToolUse claims ledger "at a
  cost not measured". That design hashed the whole dirty tree on every call.
  The checks below read one file and hash nothing.

### 2.1 Run the repository's own formatter and linter on the edited file, at the edit

- **What.** A `PostToolUse` hook on `Edit|MultiEdit|Write` runs
  `ele edit-check <path>`. It formats the file with the repository's formatter
  for that suffix (`gofmt`, `rumdl fmt`, `biome`, `prettier`) and lints the
  file's package or the file itself without fixing. It returns what the linter
  reported on lines the edit touched as `additionalContext`, and nothing when
  the file is clean.
- **What catches these today.** Checkpoint §1's formatter and linter pass,
  §5's "The formatter and linter run as §1 runs them" after fixes, and §6's
  regate.
- **Evidence.** 568 format and wrap findings, 241 of them introduced by fixes
  and 226 raised only at re-review. 114 lint findings, 82 of them at the gate
  stage. "Caught after review" in `ele checkpoint stats` lists gate lint 69,
  formatting 16 and format 11, typecheck 11. Every one of these needed a review
  round or a gate run.
- **Where the commands come from.** The per-repository manifest in 3.2. The
  hook doesn't guess: with no manifest it does nothing.
- **Limits.** Line width in prose that no formatter owns (plan files wrapped
  at 80 or 100 columns) needs the width rule in 2.2.

### 2.2 `ele` convention checks for the user's rules that no linter holds

- **What.** The same hook also checks the added lines against the user's rules
  that no off-the-shelf tool enforces:
  - **Ordering.** In Go, through `go/ast`: top-level `Test` functions, methods
    of one receiver, struct fields, and keyed entries of a test-table
    composite literal, in byte order, with `New` first allowed. In YAML, the
    keys of a mapping. The global CLAUDE.md's `## Ordering` defines the rule.
    The user's `go-test-sort` skill exists because this is done by hand.
  - **Wrap.** In a Markdown file, an added or changed line wider than the
    file's own wrap. The wrap is the 95th-percentile line width of the
    unchanged lines, or the repository's `rumdl`/`markdownlint` MD013 setting.
  - **Pointers.** A comment naming a code file (`*.go`, `*.ts`, `*.tsx`,
    `*.py`), an identifier declared in another file, or a plan item by bare
    name. The user's `guard-edits.sh` catches only `.md`, ADR, RFC, issue and
    ticket references, which explains 231 pointer findings still reaching
    checkpoint beside 136 hook asks. Sample summaries: "llms.ts comment named
    app/routes/service.tsx", "Docstring pointed at
    CommandPaletteVisitTracker", "Plan line named stopreplay.go".
  - **Restates the name.** A Go doc comment whose content words, stopwords
    removed, are all words of the identifier it documents. Sample: "Agreement
    test's leading comment restated its name", "Three layout doc comments
    restated the names".
  - **Abbreviations.** A new Go identifier, parameter or field named in a
    configured list (`repo`, `svc`, `cfg`, `q`, …), with the idioms the global
    CLAUDE.md allows (`ctx`, `err`, `tx`, `db`, `r`, `w`, loop indices,
    receivers).
- **Output.** `additionalContext` only, never a deny. These are quality rules,
  and `hook-log.sh` already separates quality rules from permission rules for
  that reason ("a quality rule's false positive teaches its reader to dismiss
  the next one").
- **Scope.** Opt-in per owner. These are the user's conventions, not ele's,
  so they need a new config option, such as
  `edit_checks ordering,wrap,pointers,restate,abbrev`, settable per owner and
  per profile like the `model_*` options (`README.md`, `## Options`).
- **Evidence it would have caught past findings.** Ordering 957 (4.0%, 149 at
  re-review), wrap within the 568 above, pointers 231, restating comments
  within 652, abbreviations about 177. In the samples read, ordering and wrap
  findings were all of the checkable form ("New test placed first, out of
  alphabetical order", "14 lines over 100 columns").
- **Placement.** Under the global CLAUDE.md's `## Tooling placement`, a check
  a teammate or CI must run belongs in the repository. These run in the
  agent's loop, so they are agent tooling and belong in ele. A team that
  adopts a rule puts it in its own CI, through 4.2.

### 2.3 Context injected before the edit

- **What.** A `PreToolUse` hook on `Edit|Write` for a code file whose
  directory holds a `CLAUDE.md` or `AGENTS.md` the session has not read yet.
  The hook injects that file's path once per session as `additionalContext`,
  so the directory's rules reach the edit and not only checkpoint §2.
- **Evidence.** Only indirect. Convention findings (3,890 by source
  `conventions`) are raised against rules the author's session could have
  read before writing. Which of them came from a directory-level file that
  the session never read is not in the log.
- **Value.** Unmeasured. Measure it before building: count convention
  findings whose rule file is a subdirectory's `CLAUDE.md`. The log would need
  the rule's file recorded per finding; see 3.1.

### 2.4 The fix loop, specifically

Checkpoint §5's three bullets ("A rewritten comment passes the per-comment
tests", "An appended entry goes where the ordering puts it", "The formatter
and linter run") are prose standing in for 2.1 and 2.2. With the hook on,
every fix is checked as it lands, and the bullets shrink to "act on what the
edit hook reports". The prose rule fails at the measured rates above: format
and wrap 226 and ordering 149 at re-review.

## 3. Prompt to binary: mechanical steps `ele` could do exactly

| # | Skill and step | Mechanical part | Proposed command | Saves (estimate) |
| --- | --- | --- | --- | --- |
| 3.1 | checkpoint §12 Log, `references/LOG.md` | Choosing a `category` string, a `source` name for a gate check | A closed category list and a gate-check name list (from 3.2) that `ele checkpoint log` validates, refusing anything else with the list printed | Little in tokens. 4,653 categories collapse to a few dozen, and 124 gate names to each repository's own check names. That makes stats, `/ele:mine` and every measure in §5 exact |
| 3.2 | checkpoint §2 Gather | Reading `.gitlab-ci.yml`, `.github/workflows/` and the task targets they call to list the CI checks, on every run | `ele checkpoint ci <root>`: derive the check list once, store it keyed by the hash of the CI files, and print it. Re-derive only when the hash changes. A repository recipe (such as the user's `hag-full-gate`) can be named as the gate | 1.0 config read per run measured, plus the reasoning around it. The same checks every time, under the same names |
| 3.3 | checkpoint §1 Scope | Reading `git status --porcelain` columns: unmerged, staged-differently, renames, untracked expansion; building the change list; freezing | `ele checkpoint scope <root> <scratchpad>`: prints the change list, the staged-differently and rename lists, refuses unmerged paths, then freezes with `--start` | About 2–3 calls per run (`check`, `status`, `diff --stat`, `freeze`), and the freeze errors in §1's Errors table (directory paths, a missing untracked path) become impossible |
| 3.4 | checkpoint §6 and `references/REGATE.md` | Listing files newer than the mark, telling a comment-only edit by parser, mapping each file to the checks that read it | `ele checkpoint regate <root>`: prints the checks to rerun, using 3.2's manifest and Go's and tree-sitter's comment detection | REGATE.md's 71 lines of rules leave the prompt. One call replaces `find -newer` plus a judgment per file |
| 3.5 | checkpoint §5 mutations, user skill `mutation-batch` | Apply a mutation, confirm it landed, run the test, read red or green, restore | `ele mutate --file <f> --old <s> --new <s> -- <test cmd>`: refuses when the anchor does not match once, runs the test, restores the bytes, prints red or green with the test's failure line, and adds the result to the open run so §12's `mutations` counts are written by the binary | 7,483 mutations in 30 days at 3–4 calls each, down to 1: about 15–20k tool calls per 30 days. Ends "did not land" (219 per 30 days) and the risk of a forgotten restore |
| 3.6 | checkpoint §4 and §10 completeness | "Every file on the change list carries a verdict from each reviewer", "every entry on §5's running list appears in the report" | Reviewers write `verdicts-<reviewer>.json` to the scratchpad. `ele checkpoint verdicts <scratchpad>` names any file with no verdict and any finding with no outcome | Replaces a self-assessed done-when with a check. Small token saving |
| 3.7 | checkpoint §5 running list → §12 | Keeping a running list in context and hand-writing one JSON record of about 8.45 findings with 7 fields each | `ele checkpoint finding add …` per verdict (validated against 3.1), then `ele checkpoint log` assembles the record | About 500 output tokens per checkpoint, plus a refused log line retried |
| 3.8 | checkpoint §9 Commit message | Printing `add` and `commit -- <paths>` per commit; "every path appears in exactly one printed commit" | `ele checkpoint commits <root> [--split <glob>…]` prints the commands from the frozen change list, renames by both paths, and refuses a split that drops or repeats a path | One completeness check per run, which a binary does exactly |
| 3.9 | checkpoint §7 with `references/PLAN.md`; plan pickup | Tick and progress line form: `- [x]`, `asserted in the <name> commit:`, `as of <date>:`, `next:`; no ele data; then `ele plan check` | `ele plan tick <path> <item> --asserted <text>` and `ele plan progress <path> <item> --done <text> --next <text>`: write the line in canonical form at the file's wrap, run the plan check on it, print the diff | 3.6 plan-file edits per run were measured. Plan-line findings 2,771 (11.6%), 1,007 at re-review. Only the form is mechanical, and how many of those findings are about form is not measured; the claim stays the model's |
| 3.10 | plan-audit `## Inbox triage`, `## Closing` | Each inbox item's age from its leading date; counting active plans against 3 | Extend `ele plan check` or `ele plan show` to print each inbox item's age, and the active count with the over-3 flag | Small. plan-audit used 10.6M output tokens in 30 days, but nearly all of it is judgment (premises, contradictions) |
| 3.11 | checkpoint §2, the convention-path list | Walking the changed paths' ancestor directories for `CLAUDE.md` and `AGENTS.md`, plus the global file and its imports, linter and `.editorconfig` | `ele checkpoint conventions <root> -- <paths>` prints the list | One or two calls, and a list that never misses a subdirectory file |

ele already moves steps like this into the binary: `ele plan check` ("Its
warnings … are mechanical and already found", `plugin/skills/plan-audit/SKILL.md`,
`## Which plans`), `ele checkpoint hash`, `ele checkpoint density`,
`ele ticket corpus`. The table extends the same pattern.

On the router question the blog post raises: ele has no router. pstack.md §4
rejects one. ele's deterministic routes are `/ele:dev`'s seven numbered steps,
plan pickup, and checkpoint's twelve sections, each with a "done when"
sentence. The gap is not routing but that those done-whens are self-assessed.
3.3, 3.6 and 3.8 turn three of them into checks the binary makes.

## 4. Prose rules to enforced rules

### 4.1 The global CLAUDE.md

| Rule | Enforced today by | Proposed form |
| --- | --- | --- |
| Naming: full names, short only for idioms | Conventions reviewer | 2.2 abbreviation check (Go AST, configured list) |
| Comments: default none, siblings uncommented | `file-density.py` PostToolUse hook; `ele checkpoint density` | Keep. "Siblings uncommented" is what density measures |
| Comments: no restatement | Prose reviewer | 2.2 "restates the name" for the doc-comment subset. Broader restatement stays judgment |
| Comments: no document pointers | `guard-edits.sh` ask (`.md`, ADR, RFC, issue, ticket) | 2.2 extends this to code paths and identifiers in other files |
| Comments: write for a teammate, match the file | Prose reviewer | Judgment |
| Claims: date what cannot be linked | Prose reviewer; `ele plan check` for plan lines | Partial: a check flagging a figure (a number followed by a count noun) in an added comment or doc line with no `as of`. Heuristic, so `additionalContext` only. 273 undated findings |
| Claims: never assert absence or completeness unchecked | Prose reviewer | Judgment. A check can only list the lines containing "all", "every", "only", "no", "never" for the reviewer to check. Not proposed |
| Ordering: alphabetise everything | Conventions reviewer; `go-test-sort` skill by hand | 2.2 ordering check |
| Tooling placement: no outlier language | `guard-outlier-language.sh` ask | Keep |
| Running commands: capture to file, no pipe to tail | `guard-bash-habits.sh` (deny 255, ask 367) | Keep |
| Never re-run to see more output; two attempts then stop | Prose | No tool needed: zero streaks of three or more identical failures in 38,320 calls |
| Editing: never chain `cd` with an edit | `guard-bash-habits.sh` (deny 878) | Keep. 878 denials means the prose has not taught it; the hook carries it |
| Editing: after a scripted edit, grep for the result | Prose; checkpoint §5 | A `PostToolUse` hook on `Bash` that, for a `sed -i` or `perl -pi` naming files, reports any named file whose bytes did not change. 3.5 covers the mutation case |
| A passing suite may not have run (cache) | Prose | A `PostToolUse` Bash hook seeing `(cached)` on every package of a `go test` run, adding "served from cache; add -count=1 if the cache is the suspect" |
| Testing: a test is verified once it has gone red | Checkpoint §5; mutation log | 3.5 `ele mutate` records it per test |
| Git read-only; trackers; cluster | `guard-writes.sh` | Keep |
| Secrets through `av` | Prose | Out of scope here |

### 4.2 `~/.claude/conventions/services.md` (Go services)

These rules belong in each service repository's lint config, in the repo's own
language, by the global `## Tooling placement` rule, and not in ele. The
linters named here are known golangci-lint linters, but their options were not
checked against their docs on 2026-12-16 (`golangci-lint` is not installed
here; one Hyve repository, `adops-tech-agent`, has a `.golangci.yml`). Check
the docs before relying on them.

| Rule | Proposed form |
| --- | --- |
| slog keys camelCase with an `Id` suffix; sentence-case messages; no package-scope logger | `sloglint` (key naming case, message style, no global logger), plus a `forbidigo` pattern for the `ID` suffix in key literals |
| Log calls collapsed to one line | A `go/analysis` check, or `sloglint`'s argument-layout option if it fits |
| No `mock.Anything` or `mock.AnythingOfType` | `forbidigo` in CI. `guard-edits.sh` already denies it at the edit (46 denials) |
| Storage shapes stop at the service layer | `depguard` rules: packages above the service layer may not import the generated row package or `database/sql` null types |
| Migrations through `task db-migration-create` | `guard-edits.sh` already denies it at the edit (3 denials); a CI check on filename timestamps |
| Never assert on logger calls | `forbidigo` on the test-logger mock's assertion methods in `_test.go` |
| Interfaces generic, structs domain-named; DTO placement; wire fields have a reader; one access line per request | Judgment, or an end-to-end test (the wire-field rule names its own test). Stays with the reviewer |

## 5. Keeping quality

Each idea, the judgment it must not take over, and how to show quality held.
`ele checkpoint stats` already reports most of the measures, and 3.1 makes
them exact.

| Idea | Judgment that stays with the model | How to show quality held |
| --- | --- | --- |
| 2.1 edit-time format and lint | None removed. The reviewers' "Skip what the linter and formatter settings already enforce" (`reviewers/conventions-prose.md`) already applies | Format, wrap and lint findings at review and re-review fall toward 0. Gate-stage "Caught after review" lint and formatting fall. Bugs-source confirmed findings per 100 lines unchanged |
| 2.2 convention checks | Which order a non-alphabetical list deliberately keeps (the user's `New()` exception); whether a pointer is the comment's subject. Hence `additionalContext`, not deny | Ordering, pointer and restate findings fall. A hook-log row per firing gives its false-positive rate: the model's reply overrode the hint, or a later reviewer marked it `deliberate`. Retire a check whose override rate passes a threshold the user sets |
| 2.3 pre-edit context | None | Convention findings against subdirectory files, before and after |
| 3.1 closed taxonomy | Which category a finding is. The list constrains the label, not the verdict | Every class count above re-measured with no regex. An `other` category whose share stays under a few percent |
| 3.2 CI manifest | Whether a check is relevant to this change, and what counts as green (`references/HEAD-EXPORT.md`) | "Escaped to user" findings (stage `user`) unchanged. No CI failure on a checkpointed commit that the manifest missed: needs a CI read, so the user's to fetch |
| 3.3, 3.4, 3.8 scope, regate, commits | None. Pure bookkeeping | Freeze and record refusals in `ele events --kind tool-error` fall. Regate reruns per checkpoint unchanged or lower, with no check skipped that later failed |
| 3.5 `ele mutate` | Which mutation tests the stated behaviour, and the stated reason a red must match | Mutation inconclusive rate (3.7%) toward 0. Mutation-stage findings (weak-test, vacuous-test, test-gap) per checkpoint unchanged: fewer would mean weaker mutations chosen, not better tests |
| 3.6, 3.7 verdict files and finding ledger | Every verdict | Reports naming a file "unreviewed" stay honest. A logged run's finding count equals the report's |
| 3.9 tick and progress commands | What was asserted and at which boundary: the claim, which the global CLAUDE.md's `## Closing a ticket` rule governs | Plan-line findings split into form and claim through 3.1. Form findings fall to 0, claim findings unchanged. The re-review still reads every tick (`references/PLAN.md`: "its author does not review it") |

Across all ideas:

- **Re-review findings per checkpoint, fix-origin share.** Now 18.9% of all
  findings and 84% of re-review findings. The shift-left ideas should lower
  both, while confirmed bugs-source findings per 100 changed lines hold.
- **Refuted rate per source.** It must not rise. A rise means reviewers fill
  the freed attention with weaker findings.
- **An eval case for checkpoint.** Only `run-tab-checkpoint` exists under
  `plugin/evals/`. Seeded defects, one per class (an ordering slip, an
  overlong line, a pointer, a logic bug), with graders asserting the logic bug
  is still found once the hook has fixed the rest. `task eval` runs only on
  the user's word (`CLAUDE.md`, `## Evals`).
- **A trial against a baseline.** Run with the edit hook on for one owner for
  two weeks and compare with the two weeks before, using
  `ele checkpoint stats --since`. The plan `dated-candidates.md` item
  `trial-verdict` is a precedent for a dated trial.

## 6. Ranked list

Value against cost. The top five first.

| Rank | Idea | Form | Size | Why this rank |
| --- | --- | --- | --- | --- |
| 1 | 3.1 Closed finding taxonomy and gate-check names in `ele checkpoint log` | ele command change, plus `references/LOG.md` | S | Cheap, and every other idea's evidence depends on it: 4,653 categories (3,111 used once) and 124 gate names make class counts a regex guess. Feeds pstack.md 3.7 (recurring refuted findings) |
| 2 | 3.5 `ele mutate` | ele command plus checkpoint §5 change | M | About 15–20k tool calls per 30 days. Ends 219 "did not land" per 30 days and the forgotten restore. Mutation is the stage that finds weak tests (stats: mutation test-coverage 38, untested 32, weak-test 28 caught after review) |
| 3 | 2.1 plus 3.2 Edit-time format and lint with the repository's own tools, from a cached CI manifest | `PostToolUse` hook plus `ele checkpoint ci` | M | Shifts 568 format and wrap and 114 lint findings to the edit. 241 of them were fix-made, and 226 reached the re-review. One manifest also fixes §2's per-run re-derivation and the gate's 124 names |
| 4 | 2.2 Convention checks per edit: ordering first (Go AST, YAML keys), then wrap, pointers, restates-the-name, abbreviations | `PostToolUse` hook, `ele edit-check`, owner opt-in | M for ordering and wrap, L for all | 957 ordering findings (149 at re-review) and 231 pointers, each a review round today. Hints, not denials |
| 5 | 3.3, 3.4, 3.8 Checkpoint bookkeeping in the binary: `scope`, `regate`, `commits` | ele commands plus checkpoint §1, §6, §9 changes | M | About 5 parent calls per run and REGATE.md's 71 lines of rules out of the prompt. Three self-assessed done-whens become checks |
| 6 | 3.9 `ele plan tick` / `ele plan progress` | ele command plus PLAN.md and plan pickup changes | S–M | 2,771 plan-line findings and 3.6 plan edits per run, but how much of that is form and not claim is unknown until 3.1 lands |
| 7 | 3.6, 3.7 Reviewer verdict files and finding ledger | ele command plus reviewer output change | M | Exact completeness, small token savings. Changes every reviewer file's Output section |
| 8 | 4.2 Service lint config (`sloglint`, `forbidigo`, `depguard`) | Linter config in each service repository | S per repo | Outside ele. Moves services.md rules to CI for every teammate. Needs each team's agreement |
| 9 | 4.1 Bash `PostToolUse` checks: a scripted edit changed nothing, a `go test` run served wholly from cache | User hook, or ele hook | S | Low measured volume. The "did not land" cases are mostly mutations, which 3.5 covers |
| 10 | 2.3 Pre-edit context injection | `PreToolUse` hook | S | Value unmeasured. Measure first, through 3.1 |

Not proposed:

- **Skipping or thinning review on tiny diffs.** 13% of ≤10-line checkpoints
  had a confirmed blocker or defect.
- **Dropping the re-review on small mode.** It found confirmed work in 71% of
  the runs where it ran.
- **Anything already in `recipe-scope.md`** (skill-list size) **or
  `gate-sessions.md`** (session attribution).

## 7. Open questions

1. 2.2: should the convention checks be on for every owner by default with a
   per-owner off, or off by default? They encode the global CLAUDE.md, which
   only some owners share. The work repositories under `hyve` and
   `bitgorilla` produced most of the ordering findings (horizon 196, HAG 153,
   claude-ephant 210).
2. 2.1: where should the edit hook get its commands when a repository has no
   CI config ele can parse: ask once and store, or do nothing?
3. 3.1: who owns the category list: a fixed list in ele, or a per-owner list
   that `ele checkpoint log` validates against? A fixed list keeps stats
   comparable across owners.
4. 3.5: should `ele mutate` run the test command itself (it then needs the
   gate's timeout and capture rules), or only apply and restore around a
   command the model runs? Running it gives the exact red or green, but puts
   a test runner in ele.
5. 2.2 and 4.2: for a rule a work team also wants (ordering in HAG, say),
   should it go into that repository's CI as well, as `## Tooling placement`
   asks, with ele's hook only the early copy?
6. 3.9: is the canonical tick line welcome when it constrains the wording the
   user approves through §7's question?
7. Would the user accept a checkpoint eval case with seeded defects (§5),
   given that `task eval` spends model calls on their account?
