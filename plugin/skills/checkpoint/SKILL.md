---
description: Review work in subagents before it is reported finished. Use when about to say work is done or ready to commit, or when the user asks for a checkpoint or pre-commit review.
name: checkpoint
---

The session that wrote the code does not review it. It knows what every line was
meant to do, so it reads the diff as confirmation and finds what it intended
rather than what is there. Reviews run in subagents that have seen only the
brief. Tool and path names follow `reference/harness.md` in the plugin root.

Every review runs fresh: no pass is credited from earlier in the session but as
§1 says and where `ele mutate` prints `credited`.

## 1. Scope

Per repository the change touches, first; for a branch review read
`references/BRANCH.md` first and pass its base:

```sh
ele checkpoint scope <root> [--base <base>]
```

Against HEAD with anything changed, its first line says whether a checkpoint
covers the change. Covered in every repository: a checkpoint reviewed these
exact bytes, and staging or committing part of them since does not change that.
Say so, repeat its commit commands if its report is in view, and stop. Run
anyway only when the user asks for a fresh review — the record does not see a
changed convention file or ticket — or for a branch review, which the record
never covers.

The rest is the change list, headed by its path and line counts, untracked files
marked `?` and expanded to their files, each rename by both paths; then the
paths staged differently from the working tree, for the brief, and the
renames. It refuses unmerged paths, from a conflict still being resolved: stop
and say so; this is not a checkpoint.

Nothing changed: say so and stop, this is not a checkpoint — unless it counts
commits ahead of its base, in which case offer a branch review (below), or the
caller named a branch-scope base. **Outside git**: a change editing a file in a
symlinked or unversioned directory, which git never reports, is a checkpoint on
a clean tree too; read `references/OUTSIDE-GIT.md` first.

**Branch scope**, when the user asks for a review of the branch or accepts the
offer, or `/ele:plan` pickup runs it over work already committed with a base it
names: read `references/BRANCH.md` first; it changes what the sections below
mean.

The change list is `ele checkpoint scope`'s, plus every changed file outside git
(`references/OUTSIDE-GIT.md`), less uncommitted work unrelated to this change.
Keep its untracked files: the files a change adds usually carry its logic.

Run the repository's formatter over the paths on the change list, so work off
the list keeps its bytes. Run its linter over the packages (or directories)
holding them, with no fix flag, since a fixing run over a package rewrites
siblings off the list; in a Go repository, read `references/GO-LINT.md` first.
Fix by hand what it reports on lines the change touched; anything else is
pre-existing, left, and named in §10. What these catch never reaches a reviewer
as a finding. Then run `ele checkpoint scope` again: a staged file the formatter
rewrote joins its staged-differently list, and a path it returned to HEAD leaves
the change list.

Freeze each repository's diff into the session scratchpad directory, naming every
path on the change list as its own argument, relative to the root:

```sh
ele checkpoint freeze <root> <scratchpad> [--base <base>] --start -- <path> <path> ...
```

The command writes `checkpoint-<repo>.diff` and the fingerprint
`checkpoint-<repo>.hash` for §8, `<repo>` being the basename of git's root for
it. It refuses a path with no change and prints the line count and the mode this
root alone implies. A freeze printing `unfingerprinted` is capped: read
`references/OUTSIDE-GIT.md`.

**The run.** This freeze opens the run, and the Stop hook treats this session's
checkpoint as in progress while it is open. Only this freeze passes `--start`:
it starts the clock, which an earlier abandoned run would otherwise keep; a
later freeze, one after `record` included, keeps it until §12's log unless two
hours passed since the last. Never chain this freeze with `log`, which times it
0. Each freeze keeps the run open for two hours; `record` or `close` ends it.
Another session's checkpoint of the same repository neither ends nor times it.
`record` refuses without an open run of this session: none frozen, closed, a
last freeze over two hours old, or the session id unset.

**Delta scope**: when the freeze prints `changed since the last checkpoint`,
read `references/DELTA.md`; it can end the checkpoint here.

§1 is done when every repository the change touches is frozen, its freeze naming
every path on the change list, and the staged-differently and rename lists exist
or are stated empty.

## 2. Gather

Work out the gate §4 starts: what CI runs. `ele checkpoint ci <root>` prints the
check list an earlier checkpoint stored; where it prints `re-derive`, read
`references/CI.md` and store it. The repository's local gate is often narrower,
and as of 2026-10-15 that gap was the commonest way a defect got past a
checkpoint. A check that cannot run here is reported as unverified, never as
passing.

With a file under `.documentation/plans/` on the change list, read
`references/PLAN-GATE.md`; it adds to the gate.

Gather what is settled, for the brief:

- The project's live notes — decisions, dated facts and open questions — and
  earlier sessions on the area the change touches, per the `ele:recall` skill's
  Project context section, `<name>` being the repository's basename and
  `<topic>` the area. Where that skill is not listed, run
  `ele recall --project <name> "<topic>"`, then `ele context --project <name>`.
  A failure there goes in the brief.
- Rulings the user made this session.
- Findings an earlier round left on purpose, with the reason.
- Failures already known to happen at HEAD, each proved in a HEAD export
  (`references/HEAD-EXPORT.md`), not assumed.

The convention paths, which the reviewers read, are what `ele checkpoint
conventions <root> -- <changed path under root>...` prints, under omp with the
agent folder's `AGENTS.md`, and whatever those files point at in prose or say to
read for the changed code: `PATTERNS.md`, `CONTRIBUTING.md`, an ADR index, a
style guide.

If the work came from a ticket, fetch it; from a plan item, or a pickup's batch
of them, read each from the plan file; from a done-when the user confirmed, with
their task and chosen design, or `/ele:dev`'s mini plan less its inbox. A
checkpoint that cannot say what was asked cannot say whether it was delivered.

§2 is done when `ele checkpoint ci` prints the check list and every brief field
it gathers has a value or is stated empty.

## 3. Brief

One brief, shared by every reviewer, every path absolute:

- Each repository root and its frozen diff.
- The scope. Delta: as `references/DELTA.md` says.
- The change list, untracked files marked as such.
- The paths §1 found staged differently from the working tree.
- The convention file paths.
- What was asked — the ticket, or the user's request in their words. Each item
  is quoted whole: a plan item's line and body, a fetched ticket's body and
  comments, or a confirmed done-when with the task in the user's words and the
  chosen design, without which every file the design touches reads as unasked;
  `/ele:dev`'s mini plan holds all three and the user's answers. Per item, say
  which of its requirements the change sets out to deliver.
- **Observed**: with a quoted item, what was run or measured toward it — a
  real-session run, a measurement — and where its output is. This is evidence,
  not the author's case, and the spec reviewer has no other way to see it.
- **Settled — do not re-raise**: what §2 gathered, each with its reason.
  Settled items are context: a reviewer contradicting one reports it only as a
  question carrying evidence the reason did not have.
- **Report only**: reviewers edit nothing and run no gate, test suite or build.
  The parent runs the gate; its log is at `<path>`, each check's status on its
  `== <check> exit` line, finished once it ends in `gate exit`.
- **Errors**: `<absolute path of the plugin root's reference/errors.md>`, read
  when a call fails; report an error it does not clear under Questions.
- **Attack surfaces**: what the author is least sure of. State combinations that
  were never enumerated, paths never exercised, what a user sees when the new
  error fires, a trap the codebase documents. Specific beats thorough — "every
  combination of these four fields present or absent, against where each
  resumes" finds what "check edge cases" does not.

The brief carries facts, quotes and doubts; the reviewer builds its own case for
the code.

§3 is done when every field above has a value or is stated empty, every path is
absolute, and Attack surfaces names at least one specific input, state or path.

## 4. Review

**Mode.** The freeze prints the mode each root alone implies. A second
repository, a capped freeze or a file outside git (`references/OUTSIDE-GIT.md`)
makes the change full, whatever each freeze printed. Small runs one fresh
reviewer — `ele:session-reviewer`, passing no effort, or the fallback below — that reads the
reviewer files and reports under each of their labels; full runs one reviewer per file.

**Spec.** The spec reviewer runs only when the brief quotes a plan item, a
fetched ticket, a confirmed done-when or `/ele:dev`'s mini plan: in full mode as a third reviewer,
launched with the other two; in small mode its file, `reviewers/spec.md`,
joins the single reviewer's, which then also reports under §10's Spec reviewer
label.

**Launch.** Full mode: launch them all in one message so they run in parallel,
each as the subagent type below, passing no effort.
Each prompt is the brief plus one line: read the reviewer file below, by
absolute path, first and follow it; the files are under `reviewers/` here.

| Reviewer              | Subagent type             | Effort      | Instructions                     |
| --------------------- | ------------------------- | ----------- | -------------------------------- |
| Bugs                  | `ele:session-reviewer`    | the agent's | `reviewers/bugs.md`              |
| Conventions and prose | `ele:checkpoint-reviewer` | the agent's | `reviewers/conventions-prose.md` |
| Spec                  | `ele:checkpoint-reviewer` | the agent's | `reviewers/spec.md`              |

Where ele's agents are not listed, use the general agent for each reviewer, small mode's reviewer included, passing `effort: high`.

Without a tool to launch agents — when this skill itself runs in a subagent, for instance —
run every review in this file inline, one after another, each from its reviewer
file, and say in the report that the author reviewed its own work.

**Gate.** Start `ele checkpoint gate-run <root> <scratchpad>` in the background
as the reviewers launch, against the tree they read: it writes the mark
`gate.start`, runs §2's checks into `gate.log`, each with its own exit status,
and ends the log in `gate exit`, non-zero naming each failed check. Fixes and
mutations need not wait for it: §6 reruns each check reading a file edited after
it started. Read the log with `grep -nE 'FAIL|panic|Error|timed out|exit [1-9]|gate exit'`.

§4 is done when every reviewer the mode and the spec rule call for has reported
— bugs and conventions-prose each with a Verdicts list naming every file on the
change list, spec with a verdict per requirement — and the gate log exists.

## 5. Verify

Before fixing a bugs finding, check it against the code: trace the input it
names to the wrong output, or reproduce it. A prose or conventions finding needs
only the cited line read — as of 2026-10-15 under 3% of them were refuted. A
not-reused finding also needs the existing code it names read. A spec finding is
checked against the item's quoted words and the diff: a missing requirement by a
search of the code for it, or of the brief's Observed field where it needs
something observed; an unasked change by naming the requirement that needed it,
if any.

Give each finding one of these verdicts:

- **`deliberate`** — confirmed, and a missing or partial requirement the brief
  says this change does not set out to deliver: left to §7's `next:` line, or
  with no plan to §10's deliberately-left list.
- **`fixed`** — confirmed, and fixed below.
- **`open`** — neither confirmed nor refuted: reported as a question. A
  confirmed unasked change, or a finding against a settled item, goes to the
  user and stays `open` until they rule: fixing an unasked change means
  reverting work they may want kept, and a settled item is not overturned on a
  reviewer's word.
- **`refuted`** — listed in the report with the reason.

Reviewers overlap. Merge a finding two of them raised before verifying it, and
log it once.

Keep a running list for §12 of every finding — from a reviewer, the gate, a
mutation or the user — with the fields §12 logs, their values in
`references/LOG.md`. A finding counts once, at the first stage that caught it.

Then, in the parent, fix the confirmed findings. As of 2026-10-15 three in four
re-review findings were something a fix broke, mostly comments and ordering, so:

- A rewritten comment or doc passes `reviewers/conventions-prose.md`'s
  per-comment tests, and the same claim is searched for elsewhere in the change.
- An appended entry goes where the ordering puts it.
- The formatter and linter run as §1 runs them.

Then:

- **Every new or changed test goes red once**, through `ele mutate`, its forms
  in `references/LOG.md`, counted only in a run open in that repository: `red`,
  or `credited` if its files are unchanged; `green` a finding, stage `mutation`;
  `inconclusive` and `other` to sharpen and rerun. A call past 2 minutes runs
  in the background; a mutation it cannot make goes in `hand_mutations`.
- **A red test is fixed in the code.** Never rewrite an expected value to what
  the code returns, weaken an assertion, widen a tolerance, or skip or delete a
  case to make it pass. What a test asserts changes only for a behaviour change
  this change sets out to make, which §10 names; a rename or signature change
  edits a test without changing what it asserts.
- **Every scripted edit landed.** Grep for the new string, not the old one.

§5 is done when every finding on the running list has a verdict, every confirmed
one is fixed or routed as above, every new or changed test is `red` or
`credited` in this run, each changed assertion follows a behaviour change this
change sets out to make, and every scripted edit's new string is found.

## 6. Gate

Once §5's fixes and mutations are done and §4's gate has ended, run the round
`ele checkpoint regate` prints, per `references/REGATE.md`: the checks reading
a file edited since it started or never reached, or the full gate; none: say so.

A red check is pre-existing only once it fails the same way at HEAD: read
`references/HEAD-EXPORT.md` for the export and for when such a check
counts as green. A test this change turns red: §5, **A red test is fixed in the
code**. Any check that neither passes nor counts as green, and is not being
fixed in this run: see Stopping early.

§6 is done when each gate log round ends in `gate exit` and every §2 check's
latest run is passing, counted green per `references/HEAD-EXPORT.md`,
unverified, or handed to Stopping early.

## 7. Plan

Per repository the change touches, `ele plan list --project <name>` names its
active plans; if it fails, say so and go on. `(cd <root> && ele plan show <path>)`
gives each one's next item, `<path>` as the listing prints it — `ele plan show`
refuses a path outside the cwd's checkout. Read each item the change worked on
from the plan file: usually the next one, never assumed to be. No active plan,
or none the change worked on: say so and go on. A plan in a repository the
change does not touch is out of scope: name it, write nothing.

When the change worked on an active plan's item: read `references/PLAN.md`;
it proposes each item's tick or progress line, writes each on approval, makes
the write a fix §8 re-reviews, and says what a held tick is. Run `ele run tab`: where it exits 0 this is a run tab, so read `references/RUN-TAB.md` first; its exit 1, `ele: not a run tab`, is an expected answer, not a failure.

§7 is done when each touched repository's plan state is reported — no active
plan, no item worked on, each item worked on with a proposed tick or progress
line, or already ticked — and any approved write is in the file, with
`ele plan check` and any CI check reading `.documentation/` run since and no
warning on its line left open.

## 8. Re-review the fixes

This step gates the report. Compare each repository's fingerprint with the one §1
saved:

```sh
S=<scratchpad>; ele checkpoint hash <root> | cmp -s - "$S/checkpoint-<repo>.hash"; echo $?
```

`0` in every repository, no capped freeze, no file outside git touched since §1,
and no held tick from §7: skip to §9. Anything else runs this step — a different
fingerprint whatever moved it, a missing saved one, a capped freeze or an edit to
a file outside git (`references/OUTSIDE-GIT.md`), or a held tick, which no fix
moves. With no fix made, the second freeze below repeats the first and only the
Spec bullet applies.

Freeze again into a second directory, created first, naming the change list plus
every file a fix created, less any path a fix returned to HEAD and any untracked
file it deleted — the freeze refuses a path with nothing to diff. It writes
`checkpoint-<repo>.fixes.diff`, what moved since the reviewed freeze, such paths
included; where a freeze wrote none, or a file outside git changed, the
re-reviewer gets both directories' frozen diffs. Launch one fresh
`ele:checkpoint-reviewer`, Bugs included on purpose, or, where that type is not
listed, the general agent passing `effort: high`, with:

- The fixes diffs, the files the fixes touched and the findings they fixed
- The brief's Settled, Report only and Errors fields, Report only also naming `regate.log` where §6 wrote one
- When the spec reviewer ran, §7 wrote a line or held a tick: each such item
  quoted whole as the brief quotes it, what the change sets out to deliver and the
  brief's Observed field; for a held tick, also the commits holding its work
  where any are committed

Its prompt names, by absolute path, the reviewer files that apply to the fixes:

- **Bugs**, if any code changed: what did the fixes break or fail to close?
- **Conventions**, if anything was renamed, moved or reordered, or a fix closed
  a Shape finding.
- **Prose**, if any comment, string or doc changed.
- **Spec**, if a fix closed a spec finding or touched what the item names, §7
  wrote a line or held a tick: does each requirement it reached still hold? For
  §7's line or held tick: does each claim it makes hold against the item's
  done-when, the diff, those commits and the Observed field?

One round: anything it finds is verified and then fixed or reported.

§8 is done when its skip rule above held, or the re-reviewer reported on each
reviewer file that applied and each finding has a verdict, and each check reading
a file a fix or mutation touched has run since, ending as §6 requires.

## 9. Commit message

One line, subject only, in the repo's own style. More than one commit where the
change splits cleanly, and say why it splits. Run `ele run tab`: where it exits 0 this is a run tab, so read `references/RUN-TAB.md` first; its exit 1, `ele: not a run tab`, is an expected answer, not a failure.

Print, for the user to run, what `ele checkpoint commits <root> --subject
<subject> [--split <glob=subject>...]` prints over the last freeze: a path no
split's glob takes, `*` crossing `/`, goes in the `--subject` commit. Fix what
a refusal names and rerun it.

§9 is done when the printed commands are that output, verbatim.

## 10. Report

Label sections by reviewer — **Bugs reviewer**, **Conventions reviewer**,
**Prose reviewer**, the last two splitting the merged reviewer's report, and
**Spec reviewer** when it ran. Keep the labels: the Stop hook matches the Bugs
and Prose ones when the skill call has scrolled out of its view.

- The mode, small or full, the scope, and how many reviewers §4 launched.
- Per reviewer: findings confirmed and fixed, refuted with reason, left open.
- Which files each reviewer gave a verdict on, and spec's verdict per
  requirement. A file on the change list with no verdict was not reviewed, and
  is named as such.
- Convention violations, naming the rule and the file it came from.
- Any file marked denser than its peers whose comments were not swept.
- Tests mutated, and whether each failed.
- Tests whose assertions changed, each with the behaviour change it follows.
- **Re-review:** what it found, or that it did not run.
- **Plan:** §7's plan state, and any line it wrote or held, as it stands after
  §8's re-review.
- What was deliberately left, and why, linter findings off the change's lines
  included.
- The gate result, per CI check, naming any that could not run here, any not run
  because the change list is plan files alone, and any red only on failures
  proven at HEAD; `ele plan check` warnings with no line, or off the change's
  lines.

Then compare `ele context --size` with `ele config get compact_hint_at`, 0
meaning off; a refusal from either leaves the line out, and the report says
so. At or past the threshold, the report's last line proposes `/clear` once
the commit lands, a checkpoint's end being a natural break: `/ele:handoff`
first only where the change leaves work no plan line carries, no active plan
holding it or the user declining §7's line.

§10 is done when every file on the change list carries a verdict from the bugs
and conventions-prose reviewers, or is named unreviewed, every requirement the
brief quotes carries one from the spec reviewer when it ran, and every entry on
§5's running list appears in the report, under its reviewer's label where a reviewer raised it, and, at or past `compact_hint_at`, the report's last line proposes `/clear`.

## 11. Record

Once every check passes or counts as green under §6, §8 has run or its skip
rule held, and every finding is fixed or reported, per repository:

```sh
ele checkpoint record <root>
```

A record taken before the fixes marks unreviewed bytes as reviewed, and the next
checkpoint stops on it.

It refuses without an open run of this session (§1, The run). Check §8's
fingerprint first, since a new freeze overwrites it; then freeze again, naming
§8's second freeze's paths, or the change list if §8 skipped, and record.

§11 is done when `record` prints `recorded: <root>` for every repository.

## 12. Log

Log the run, once per checkpoint, against the repository the change is
mostly in. `/ele:checkpoint-stats` tunes this skill from the log, so a finding
left out is a gap the stats cannot show:

```sh
ele checkpoint log <root> <<'EOF'
{"change": {"files": 4, "lines": 120},
 "findings": [{"also_raised_by": ["bugs"], "category": "stale-claim", "evidence": "read",
   "origin": "fix", "severity": "quality", "source": "prose", "stage": "rereview",
   "summary": "Comment still names the old flag.", "verdict": "fixed"}],
 "mode": "full", "regate": [["test"]], "rereview": "ran", "rereview_files": ["bugs"],
 "rework": false, "scope": "uncommitted", "version": 4}
EOF
```

Each field's values are in `references/LOG.md`, a category from its list.

`ele checkpoint log` adds `duration` from the freeze that opened the run, where
one did, and `mutations`, `ele mutate`'s counts in this session's runs; it refuses a
record the stats would misread, naming the field, and a `skipped` re-review where
the last freeze found a path moved since the reviewed one: launch §8's re-review
over `checkpoint-<repo>.fixes.diff` whatever its skip rule says, then freeze
again, record and log `rereview: ran`.

§12 is done when `ele checkpoint log` prints `logged: <root>` with one finding
per entry on the running list.

## Errors

When a call fails, follow `reference/errors.md` in the plugin root, the
directory holding `skills/`, with the rows below added; stop and report in the
running conversation. A red gate check or mutated test is a result, not an
error here: §5, §6 and Stopping early handle it.

| Error contains | Class | One fix |
| --- | --- | --- |
| `<path> is a directory`, `is inside the repository at` or `is neither tracked nor a file` from `freeze` | A directory, or an untracked path missing | Replace a directory with its files from §1's change list, checkpointing a submodule or clone as its own repository; drop a missing one |
| The harness reports the agent type `…checkpoint-reviewer` or `…session-reviewer` unknown | Plugin agent not loaded | Launch the general agent with the same prompt and `effort: high` |
| `command not found: <tool>` in a §2 check | The check cannot run here | Report it unverified; no retry |
| `have the change re-reviewed` from `record` | An edit after the last freeze, or a run with no saved fingerprint, unreviewed | Re-review it per §8, then freeze and record; never freeze and record alone |
| `holds the checkpoint files of` from `freeze` | Two repositories share a basename | Freeze this one into its own subdirectory of the scratchpad, and use that directory for its §8 hash |

## Stopping early

A checkpoint that stops without a record — a red check §6 does not count as
green, the user calling it off — ends the run (§1, The run):

```sh
ele checkpoint close <root>
```

When the user says this work needs no checkpoint, exempt its paths for the
session. It refuses a glob matching an arbitrary path, such as `*` or `**`, or
over half the repository's paths:

```sh
ele checkpoint optout <root> "<glob>" ...
```

Stopping early is done when `close` prints `closed: <root>` per repository, or,
for an opt-out, `optout` prints `opted out for this session:` with every glob.
