---
allowed-tools: Bash(ele checkpoint stats:*)
description: What checkpoints found, which stage found it and what each cost, to tune the ele:checkpoint skill
disable-model-invocation: true
---

Argument given: `$ARGUMENTS` (blank means none). Run the measurement and read
it back. With none, the last 30 days:

```bash
ele checkpoint stats
```

With one, a date `YYYY-MM-DD` or a number of days back `Nd`, a bare number `N`
passed as `Nd`; any other form, ask the user for one of those:

```bash
ele checkpoint stats --since '<argument>'
```

The checkpoints from before
the log starts are not in it: `ele mine --report` reports them, from the
judgments `/ele:mine` stored. Runs over a repository under a temp directory,
fixtures rather than work, are left out, and the report counts them.

Report what each section says about the skill, not the code:

- **Who found what.** A reviewer whose findings are often refuted has guidance
  that misleads it; name it and the categories it gets wrong. A reviewer that
  finds little across many full-mode rows may not earn its cost. This table
  credits only a finding's source; read a reviewer's yield from the severity
  table, which credits merged duplicates too.
- **By source and severity.** A reviewer whose confirmed findings are mostly
  nits costs a full pass for wording; one that finds the blockers earns it.
  `shared` counts findings another source also raised: a reviewer whose findings
  are nearly all shared adds little the others did not find. Records logged
  before severity existed show as unrated.
- **Re-reviews.** Counted only where the round ran. Findings broken by a fix are
  its reason to exist; findings missed by the first review say the first pass
  has a gap. Few of either over many rounds is the case for dropping or
  narrowing it.
- **Caught after review.** Gate catches are what reviewers leave to tools, which
  is fine for formatting and lint and a gap for anything else. Mutation and user
  catches are what the whole review missed.
- **Older than the change.** Recurring categories here are what earlier work let
  through, and what the skill does not look for yet.
- **Mutations.** A high inconclusive share means mutations that do not compile
  or whose anchors miss, a suite past `--timeout`, or a failure `ele mutate`
  cannot read. Weak tests show as mutation-stage findings instead.
- **Duration.** From the freeze that opened the run to the log line, so it
  includes the reviewers, the fixes, the re-review, and any wait for the user's
  reply before the log line is written. A freeze starts the clock when given
  `--start`, when its session has no clock yet, or when it comes two hours or
  more after the previous freeze; a freeze with no session id starts none.
  Durations of 0 seconds or less are left out of the median and counted on
  their own line. Full mode's median beside small's is the cost to weigh
  against what the extra reviewers find. Runs logged before duration existed,
  or with no freeze behind them, carry none; say how many.
- **Cost.** Each checkpoint joined to the checkpoint run in the session index
  that logged it, by the line's session, else by its repository and time. The
  medians of the main thread's tool calls and of its and the subagents' tokens,
  by mode, are what a checkpoint costs a session; full beside small is the cost
  of the extra reviewers. Say the shares joined and not joined: the medians
  stand only for the joined checkpoints.
- **Reviews.** `/ele:review` runs, apart from the checkpoints above. The skip rate is the share of
  answered findings the user skipped: the reviewers' precision on other
  people's changes, which checkpoint cannot measure because it acts on what it
  confirms rather than offering it. A source with a high skip rate reports what users do not
  want said; name it. High dropped counts say the filter, not the user, is
  doing the work; `already raised` counts findings a discussion had made first.
  Anchors count each sent comment by forge and kind: `moved` or `refused`
  ranges on GitLab say its `line_range` is not stored as sent on the draft
  (whether the submitted note keeps it is not read; rows from a skill that
  published read the published note), and a kind with
  no sends yet is unsettled, not working. A call refused without naming the
  anchor at fault counts every anchor in it as refused, so read a `refused`
  count as calls refused, not anchors. `unread` counts sends whose position the
  forge did not give back, chiefly GitHub pending comments: it says nothing
  about whether the anchor held. `drafted` findings went to the forge as drafts
  the user submits; `published`, from a review skill before drafts, were
  published by the run.
  A review logged again after a later
  finding replaces its earlier line, so each finding counts once, at its latest
  outcome. Reviews logged before anchors carry
  none.
- **Categories and evidence.** Over checkpoints and reviews together. A large
  `other` share says ele's category list misses what the reviewers find, or,
  in records before log rules 4, that ele's table could not map their free
  labels. Gate findings by check say which tools catch what review leaves.
  Plan-line `claim` findings outnumbering `form` say plan lines assert more than was
  observed. A source whose findings sit mostly at `read`, over records of log
  rules 4, seldom traces or runs what it reports. Records an
  older skill wrote since the first of log rules 4 mean a session runs an older
  plugin.

A finding the user raised after a report is logged with the next checkpoint, so
it carries that run's mode. Say how many checkpoints the window holds. Under ten, call every pattern a
guess. A window reaching back before the date the log starts, which the report
prints, is short by that much.
