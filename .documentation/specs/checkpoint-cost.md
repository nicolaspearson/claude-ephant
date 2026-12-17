---
kind: spec
created: 2026-12-17
---

# Checkpoint: lower cost, exact mechanical steps, quality held

## Why

Checkpoint is the largest single cost in a session that the user can change:
at least 24% of output tokens, and a main-thread model call inside one
re-reads about 266k tokens of context. Its mechanical steps, the change list,
the regate set, the commit commands, the CI check list, the mutations and the
log record, are done by hand from prose, and the log shows the result:
thousands of free-text categories and over a hundred names for the gate. This
plan measures where the cost sits, moves the mechanical steps into the binary,
takes the skill listing off the reviewers that carry it, and shortens the fix
loop, with measures and an eval showing review quality held. The user's words
for it: "Cut what checkpoint costs and make its mechanical steps exact, with
quality held."

## Requirements

- R1: Main-thread context per call is reported by skill, and each subagent
  launch's model, effort and tokens are recorded, before any hint changes.
  - done when `ele usage` in a real project prints the per-skill lines with
    the no-window line, and tokens by agent type with the model and effort of
    each, before hint-decision's rulings
  - plans: claude-ephant/checkpoint-cost
- R2: Against a baseline dated before the first change and read through the
  same window, a checkpoint's median parent tool calls, median main-thread
  tokens and median subagent tokens, by mode, are lower.
  - done when cost-after's measures, taken by checkpoint-baseline's commands
    over the 14 days after the release carrying the last of its blockers and
    joined by repository and time as the baseline was, show each of the three
    medians lower than the baseline's, for full and for small checkpoints
  - plans: claude-ephant/checkpoint-cost
- R3: Scope, the regate set, the commit commands, the convention paths,
  mutation results and the log's categories and gate-check names come from the
  binary or are refused by it, and the CI check list is kept and replayed by
  the binary once a session derives it.
  - done when a real checkpoint's Scope makes no git call and its printed
    commit commands come from `ele checkpoint commits`; a second checkpoint in
    a repository reads the CI manifest with no CI file read; `ele checkpoint
    regate` and `ele checkpoint conventions` print the rerun set and the
    convention files; and `ele checkpoint log`, at its record version, takes
    the run's mutation counts from `ele mutate` and refuses a category off the
    fixed list and a gate finding whose check the manifest does not hold
  - plans: claude-ephant/checkpoint-cost
- R4: Quality is held: confirmed blocker and defect findings per full
  checkpoint at the first review are not lower than the baseline by more than
  a margin, and the refuted share is not higher by more than a margin, both
  margins set at the baseline; and the seeded-defect eval misses after no
  defect it caught before.
  - done when cost-after reads at least 1.10 confirmed blocker and defect
    findings at stage `review` per full checkpoint and at most 3.2% refuted at
    stage `review` in full checkpoints, the margins ruled at
    checkpoint-baseline, and eval-after's verdicts miss no defect eval-seeded
    caught
  - plans: claude-ephant/checkpoint-cost

## Decisions

- D1: Measure before changing any hint. The lower `compact_hint_at` and earlier
  handoffs are ruled by the user at hint-decision, with the by-skill figures
  in hand
- D2: `compact_hint_at` stays 150000 (ruled 2026-12-17; no change, so nothing for
  cost-after to read apart): over 2026-12-09 to before 2026-12-17, 196 of the
  734 sessions with a main-thread call passed 150k, where the hint applies
  when an owner covers the directory (how many hints were shown is not
  counted), and sessions compacted at a median of 334k and handed off at a
  median of 333k, so the threshold is not what holds a session back. Calls
  above 150k were 69.3% of main-thread calls and held 88.5% of its cache
  reads
  - rejected: 100000, because it moves only when the hint first speaks, to
    the 315 sessions that passed 100k where an owner covers the directory,
    not whether it is acted on
  - rejected: 100000 with a 50k band, because it speaks from 100k and every
    50k after, 5 times by the 334k median against 2 now, for the same reason
- D3: Handoffs come earlier at a checkpoint's end (ruled 2026-12-17; in effect
  from the release carrying the Inbox item it calls for): once its commit
  lands above `compact_hint_at`, checkpoint proposes `/clear`, with
  `/ele:handoff` only where no plan progress line covers what comes next. The
  item is ticked there, a natural break; the range's 129 handoffs came at a
  median of 333k, 77 of them above 300k
  - rejected: the mid-task hint naming `/ele:handoff` from its second band,
    because a hint lands mid-work, not at a break
  - rejected: no change, because handoffs came late
- D4: Work moves to a subagent in plan-audit and ticket-audit only (ruled
  2026-12-17; in effect from the release carrying audit-agents): their
  methods always run in `ele:explorer`, not only the premises method split
  across subagents above about fifteen open tickets (ticket-audit §2) or the
  remaining methods after a compaction (its Methods, §3 to §8), the range's
  81 plan-audit runs having made 53 main-thread calls each. checkpoint moves
  no more of its work into a subagent: its parent owns verification and
  fixes, and the planned scope, regate, commits and conventions commands are
  what cuts its cost, though its 247 runs held 3.40B of the main thread's
  10.54B cache reads
  - rejected: wrap gathering its state in a subagent, at 46 calls a run over
    16 runs, because its figure is small beside the audits'
  - rejected: mutation-batch running its batch in a subagent, because it is
    a user skill outside this repository
- D5: The baseline is taken after the two measurement items and before every item
  that changes what a checkpoint or a session does, so both sides are read
  through the same window and by the same commands over fixed date ranges.
  cost-after reads them again 14 days after the release carrying the last of
  its blockers. matt-pocock-port's three reviewer items change what reviewers
  hunt in the same window, so the baseline names them and their effect is read
  apart
- D6: The baseline's range starts 2026-12-09, the day after f697ef2 and 53bdf2d
  moved the reviewers to effort high, and runs to before checkpoint-baseline's
  date, 2026-12-17 (ruled 2026-12-17): findings per checkpoint went from about
  8 on 2026-12-08, the day v1.6.0 shipped the change, to 14 on 2026-12-09, and
  the full checkpoint's median subagent tokens more than doubled, so a range
  across it judges requirements 2 and 4 against neither period. Requirement
  4's margins, set at the baseline the same day, are under checkpoint-baseline
  - rejected: the 30 days before the item's date, because it mixes the two
    periods
  - rejected: waiting until 2026-12-23 for 14 days after the change, because
    421 checkpoints already give the figures and the item would wait 6 days
- D7: Quality is judged three ways: confirmed findings per checkpoint by stage,
  the refuted share, and an eval with seeded defects that launches the
  reviewers as the skill does. The eval costs model calls and runs on the
  user's word
  - rejected: log measures alone, because the changed reviewers would be
    judged only by what they themselves report
- D8: A requirement cost-after finds unmet goes to the user, who rules keep,
  revert or follow-up before the plan closes. Each change reverts by its
  commit; the reviewer change alone reverts by pointing the skill's launch
  rows back at the general agent
- D9: The category list is fixed in ele with an `other`, so stats compare across
  owners. `ele checkpoint log` refuses a category off it and prints the list.
  Old records are not rewritten: stats maps them through a table in the
  binary, unmapped ones counting as `other`
  - rejected: storing an unknown category as `other`, because the model then
    has no reason to learn the list
  - rejected: a list per owner, because counts would not compare
- D10: One new agent, `ele:session-reviewer`, runs the bugs reviewer and the
  small-mode reviewer: `model: inherit`, effort high, Bash, Glob, Grep and
  Read, no Skill tool. Its option is `model_session_reviewer`, empty for the
  session's model. Where ele's agents are not listed, the general agent stays
  the fallback for every reviewer, since the new agent is missing there too
  - rejected: `ele:checkpoint-reviewer` with its model set to inherit, because
    the conventions reviewer would leave sonnet for the session's model
  - rejected: no typed agent for the bugs reviewer, the earlier ruling,
    because each general-agent launch carries the skill listing
- D11: ticket-audit's and plan-audit's method subagents launch `ele:explorer`, and
  plan's and dev's fallbacks pass an effort as checkpoint's do. mine's batch
  agents stay general, since they write digests
- D12: A freeze that starts a run replaces any earlier run's copies with copies of
  what it froze, and a later freeze in the run prints a fixes-only diff
  against them, so bytes from a run no reviewer finished are never a basis. A
  mutation `ele mutate` saw go red is credited later in the session while the
  test files it was given and the mutated file are byte-identical to then
  - rejected: a fixes-only diff with every mutation rerun, because the rerun
    was about five minutes of the run that prompted this
  - rejected: measuring time per stage first, because the copies are needed
    either way and the log gains what each re-gate and re-review covered
- D13: `ele mutate` runs the test command itself, under a time limit with its
  output captured to a file, and takes a batch file. It never writes a
  mutation whose anchor does not occur exactly once, keeps the original bytes
  in a journal until restored, and writes its counts into the open run, from
  which `ele checkpoint log` takes them. A mutation is red only where a
  failing test's line names the test the call expects to fail, and the command
  passed unmutated first; an unmatched anchor, a build failure, a time-out or
  a failure it cannot read is inconclusive, a failure of another test alone is
  reported as its own result, and only a red is ever credited. A lock the
  system releases when the process ends, held for the life of a call, tells a
  running mutation's journal from a killed one's
- D14: The CI check list is derived by the first checkpoint in a repository, as
  now, and kept by `ele checkpoint ci` with a hash of the CI and task files;
  later checkpoints read it back until a hash moves. Each check is stored with
  what it reads, as the session derives it, since the binary cannot tell that
  from a command; the gate checks ele itself adds for plan files are known to
  the binary by name
  - rejected: the binary parsing GitLab, GitHub and Taskfile configuration,
    because it is a parser for three formats and their includes, anchors and
    matrices
- D15: `ele checkpoint scope` lists and refuses; the freeze stays its own call,
  after the formatter and with unrelated work left off
  - rejected: one call that lists and freezes, because the formatter's edits
    would land after the freeze and another session's files on the change list
- D16: freeze-copies and scope-command wait on gate-sessions' record-merge and
  foreign-edits, which change the same code
- D17: A gate finding's `source` is `gate` and its `check` the check's name, because a gate check's name can today sit only in `source`, which gave 124 names for a gate source
- D18: The skills send a record version, a number each item that adds a log rule
  raises by one. `ele checkpoint log` holds a record to the rules of its
  number and no later, takes a record without one as an older skill's, and
  refuses a number above its own with a line saying to upgrade ele, so an
  older skill still logs against a newer binary and leaving a field out dodges
  no rule
- D19: Each new `ele checkpoint` subcommand that reads, or writes only ele's
  manifest, joins `eleNotWork`, because the Stop gate counts an `ele checkpoint` subcommand as work unless `eleNotWork` lists it
- D20: Every item that edits the checkpoint skill removes at least as many lines as
  it adds, because the checkpoint skill is 499 lines against the skill lint's limit of under 500, and rex-mode's and matt-pocock-port's items edit it too
- D21: Claude Code first; each omp counterpart is its own blocked item, because omp-support's Decisions count only a result from its live-check runbook, so each omp counterpart needs its own live run

## Plans

- claude-ephant/checkpoint-cost: every requirement. Measures checkpoint's
  cost by skill and by launch against a baseline from 2026-12-09, moves its
  mechanical steps into the binary, runs the bugs and small-mode reviewers as
  `ele:session-reviewer`, shortens the fix loop with fixes-only re-review and
  carried mutation credit, and shows quality held by log measures and a
  seeded-defect eval
  - deny: task install*; replaces the ele on PATH that every session's hooks
    call
  - deny: task uninstall*
  - deny: task upgrade*
  - deny: task release*
  - deny: task plugin*; installs the plugin into omp
  - deny: task eval*; real sessions on the user's account, run on the user's
    word only
  - deny: gh release*
  - deny: gh workflow run*

## Lockstep

## Open questions

- Q1: Does a typed agent without the Skill tool, such as
  `ele:checkpoint-reviewer`, still receive the skill listing? The checkpoint
  spec dates the fact 2026-10-16 and it has not been re-checked; a yes removes
  D10's reason.
  - blocks: none; session-reviewer reads a recent `ele:checkpoint-reviewer`
    transcript for it before the agent is built and puts a finding to the user
