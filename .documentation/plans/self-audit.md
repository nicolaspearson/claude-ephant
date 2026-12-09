---
kind: plan
created: 2026-11-22
---

# Self-audit

## Why

ele's own records show where ele misbehaves: Stop-hook blocks and the replies
to them, the notes ask the Stop hook would make, the checkpoint log, and the
mining judgments. Reading them is spread over separate commands and the
maintainer's private recipes, so it happens rarely and its findings stay in
chat. A skill in this repository reads them together over a window and turns
what it finds into plan candidates.

## Requirements

1. A skill in this repository, run by contributors from the checkout, reading
   ele's records through the ele CLI only, never transcript or log files
   directly
2. It reads Stop-hook blocks with their replies and disputes, the notes-ask
   replay, the checkpoint log, and the stored mining report with its age
3. It proposes only plan candidates, through `/ele:remember`, skipping a
   finding whose cause an open plan candidate, an active plan's item or an
   inbox line already names, read from `ele context` and the plan files; each
   skip listed with what held it
4. It takes a window, by default the last 7 days
5. It judges checkpoint-gate false blocks, moved in from the
   checkpoint-block-attribution recipe, and that recipe is then retired

## Context

- As of 2026-12-08: `ele events --kind hook-block` returns each Stop-hook
  block, attachment and user-text forms alike, of two kinds: a checkpoint-gate
  block with `reason`, `changed`, and from internal/index `followBlock` the
  `reply`, `replyAt`, `checkpointed` and `disputed` attributes; a notes-ask
  block with `noted`, `notedOnReply`, `work` and `subagentEdits` from
  internal/index `followNotesAsk`. 2,386 blocks indexed, all on Stop, 456 in
  the last 7 days; `--limit` defaults to 200
- As of 2026-12-08: `ele stop-check --replay --since <t>` prints one JSON line
  per Stop with `asked`, `asks`, and `trigger` and `whyNot` when not empty;
  3,763 Stops since 2026-12-01, 407 of them asking, read in 89 seconds
- As of 2026-12-08: `ele checkpoint stats [--since]` aggregates
  `logs/checkpoints.jsonl`, 1,147 checkpoints in the 30 days to that date
- As of 2026-12-08: `ele mine --report` reads the mining cache, last mined to
  a 2026-10-16 watermark, which it does not print, and takes 56 seconds;
  `ele mine --no-sync <analysis>` lists the unjudged units past the
  watermark without model calls, and names the watermark on stderr only when
  unjudged units sit at or before it; `/ele:mine` is typed only and costs
  model calls
- As of 2026-12-08: the replies to a notes ask are not an event, though each
  notes-ask block records whether `ele remember` ran before the next prompt
  or after the reply; no ele command reads `~/.claude/logs/hooks-*.log`, whose
  only ele-written rows are the checkpoint gate's (internal/checkpoint
  `HookLog`); no flag exists
- As of 2026-12-09: the checkpoint-block-attribution recipe lived in
  `~/.agents/skills/`, which the `~/.agents` git repository tracks, linked
  from `~/.claude/skills/`, a folder `~/.claude-hyve/skills` links to whole.
  It pulled checkpoint blocks from `ele events`, but read each block's turn
  (the last reply before it, the turn's edits and Bash commands) from the
  transcript files under `~/.claude*/projects/`, and ran the Bash commands
  through cmd/ele `commandIsWork` in a throwaway `_test.go`
- As of 2026-12-09: `ele show <session> --at <time>` prints a session's
  entries with tool calls as `tool` lines, the kind column padded, such as
  `tool         Bash: <command>`, truncated; `--all` prints each entry whole
  but with its whitespace collapsed, line breaks included, and a tool line's
  input redacted and cut at 300 characters (internal/transcript `ToolLine`,
  `Truncate`), so a long Bash command shows cut; it shows a subagent's calls
  among the session's, unmarked
- As of 2026-12-08: a plan candidate is a reminder starting `Plan candidate:`,
  due 14 days out unless its reason gives another date, and `ele context`
  lists every live one, due or not, in its own `Plan candidates` list, where
  `/ele:plan-audit candidates` reads them

## Decisions

- A repository skill under `.claude/skills/`, not a shipped `/ele:` skill or
  a private recipe: it proposes fixes to ele into this repository's notes,
  where a user's project has no use for them, and contributors can run it
  from the checkout
- cmd/ele `commandIsWork` classifies a block's Bash commands in a throwaway
  test run through `go test -overlay` from a scratch file, so nothing is
  written into the checkout: it reads no record, only runs the checkout's
  own code over commands `ele show` printed. A command `ele show` cut, or a
  heredoc, is classified as printed and marked so, and a block whose cause
  rests on one reads "cause not certain"
  - rejected: an ele command exposing the classification, because it adds a
    command and its docs for one skill's use
  - rejected: a gate replay command printing, per Stop, the gate's decision
    as built, because it is a Go, spec and docs change for one skill, while
    as of 2026-12-09 the gate's path choice rested on Bash alone in at least
    5 of the 21 unchecked blocks of 2026-12-01 to 2026-12-08, the turns with
    no edit line
- Mining is reported with its age, never run by the audit: `/ele:mine` is
  typed only and costs model calls. The age is the oldest unjudged unit's,
  from `ele mine --no-sync <analysis>`, or the watermark where that command
  names it: `ele mine --report` does not print the watermark, `ele mine
  <analysis>` names it only while units sit behind it, and Requirement 1
  rules out reading the cache file
  - rejected: printing the watermark in `ele mine --report`, because it adds
    a Go, spec and docs change to a skill-only item, for a date the oldest
    unjudged unit follows closely: 2026-10-17 against 2026-10-16 as of
    2026-12-08
- Only the checkpoint gate's half of `/hook-stats` comes in, read from
  `ele events`; the guard-hook firings in `~/.claude/logs/hooks-*.log` are
  the maintainer's own hooks, not ele's
- Plan candidates only: eval cases have no proposing mechanism, and an
  ask-behaviour failure cannot be graded in the eval sandbox; a candidate can
  say an eval is needed

## Actions

- [x] audit-skill: write `.claude/skills/self-audit/SKILL.md`, taking a window
      (default the last 7 days), reading Stop-hook blocks, the checkpoint
      gate's with their replies and disputes and the notes ask's with whether
      a note followed, the notes-ask replay, checkpoint stats and the mining
      report with its oldest unjudged unit's age, and proposing each finding
      as a plan candidate through `/ele:remember`, skipping one a live
      candidate in `ele context`'s `Plan candidates` list or an active plan's
      item or inbox already holds. It prints `ele version` with its report,
      passes `ele events` `--limit 0`, and gives `ele stop-check --replay
      --since` the window's first day as a date, which that flag takes in
      place of `Nd`. A source that returns nothing or fails is named with its
      command's output, and the others still reported
  - asserted in the audit-skill commit: two real runs of the skill in the
    maintainer's session over 2026-12-01 to 2026-12-08, each with a figure
    from all four sources (456 blocks, 21 gate blocks unchecked and 9
    disputed with their replies, 3,770 then 3,771 replayed Stops, 363
    checkpoints, mining 52 days old by its oldest unjudged unit); the first
    proposed three plan candidates, written on approval, and the second
    proposed none of them again, naming each as skipped with the candidate
    holding it; neither wrote another note; task format, task check FORCE=1
    and task audit pass
  - done when a real run in the maintainer's session over the last 7 days
    prints a figure from each of the four sources, the blocks' replies and
    disputed count, and the mining age, and proposes candidates, the window
    widened until at least one is proposed and written; a second
    run over the same window, once the first run's candidates are written,
    proposes none of them again and names each as skipped; neither run
    writes a note but plan candidates; and
    `task format`, `task check FORCE=1` and `task audit` pass
  - as of 2026-12-08: `ele events --kind hook-block` holds two kinds of Stop
    block: a checkpoint-gate block, with `changed`, carries `reply`,
    `replyAt`, `checkpointed` and `disputed` (internal/index `followBlock`); a
    notes-ask block carries `noted`, `notedOnReply`, `work`, `subagentEdits`
    and sometimes `skill` (internal/index `followNotesAsk`); both may carry
    `eleVersion`. `--limit` defaults to 200 (cmd/ele `events`), and the last
    7 days held 456 blocks, 408 notes-ask and 48 gate, so the skill passes
    `--limit 0`. `--since 7d` starts at local midnight 7 days back (cmd/ele
    `parseSince`), 8 calendar days with today
  - as of 2026-12-08: `ele stop-check --replay --since` takes `YYYY-MM-DD` or
    an RFC 3339 time and refuses `7d` (cmd/ele `replayTime`); `--until` is
    exclusive, default now; 8 days took 89 seconds. `ele checkpoint stats
    --since` takes `YYYY-MM-DD` or `Nd` and refuses RFC 3339
  - as of 2026-12-08: `ele mine --report` does not print the mining watermark
    (cmd/ele `reportJudgments`, internal/mining `Report`); `ele mine
    <analysis>` names it on stderr only when unjudged units sit at or before
    it, which none did, and the watermark (2026-10-16) is otherwise only in
    the data directory's `mining/cache/watermarks.json`, which Requirement 1
    rules out. `ele mine --no-sync checkpoint-runs` and `review-cycles` list
    the unjudged units, no model calls, oldest 2026-10-17; `ele mine
    --report` took 56 seconds
  - as of 2026-12-08: a plan candidate is a reminder starting
    `Plan candidate:` with `--due` and no `--every`, cmd/ele `remember`
    refusing any other form; `ele context` lists every live one, due or not,
    under "Plan candidates, oldest by chain age first:" as `- due <date>,
    <kind> <id>: since <date>, <n> snoozes: <body>` (cmd/ele
    `candidateEntry`). `ele remember` refuses only a note with the same words
    (cmd/ele `sayingTheSame`), so the skip check stays the skill's judgement.
    `ele plan list` gives the active plans' paths; their items and inbox lines
    come from the files. `ele version` prints the release tag, or a Go
    pseudo-version for a build from a commit, as both runs' did
- [x] gate-blocks: add the checkpoint-gate false-block judging from the
      checkpoint-block-attribution recipe to the skill, its turns read through
      `ele show --all` and their Bash commands classified by cmd/ele
      `commandIsWork` through `go test -overlay`, run the recipe and the skill
      over the same window, then delete the recipe from `~/.agents/skills/`
      and its `~/.claude/skills/` link
  - asserted in the gate-blocks commit: the skill, reading turns through
    `ele show --all` and Bash through `commandIsWork` under `go test
    -overlay`, and the recipe, reading transcripts, sorted the 21 unchecked
    gate blocks of 2026-12-01 to 2026-12-08 into the same 13 real and 7
    false over the 20 the recipe could read, on 19 of them for the same
    cause, and the skill alone read the omp block, false; every false cause
    named as skipped, held by a live candidate; `git status` listed no test
    file; the recipe and its link are gone; `task format`, `task check
    FORCE=1` and `task audit` pass
  - done when a real run sorts each checkpoint block with `checkpointed`
    false in the window into real or false by cause, at least one, the
    window widened until there is one, and each false block is proposed as a
    plan candidate or named as skipped as already held; the recipe sorts the
    same window the same way before it is deleted; the throwaway `_test.go`
    is gone from `git status` afterwards; neither recipe path exists; and
    `task format`, `task check FORCE=1` and `task audit` pass
  - as of 2026-12-08: the recipe over 2026-12-01 to 2026-12-08 found 43
    checkpoint blocks, 23 followed by a checkpoint and 20 not, 9 of those
    disputed. 13 real: a `git commit` command printed for the turn's own
    edits, 12 of them plan-file edits whose next reply declined or deferred
    checkpointing them, 1 a do-not-merge staging patch. 7 false: 3 where
    internal/checkpoint `doneClaim` matched text claiming nothing ("isn't
    ready to commit", "which is now done" about another item, "when a
    booking is complete" describing the page); 4 where another session's
    file stayed among the blocked paths, because a read counted as Bash work
    (`git merge-base` in one), Bash-only edits named no path, or a long turn
    likely lost its start to the 400-line transcript tail, three of them
    after the session had recorded a checkpoint
  - as of 2026-12-09: 48 gate blocks over 2026-12-01 to 2026-12-08, 21
    unchecked, 9 of them disputed; the 2026-12-08 count of 43 was taken at
    about 14:45 UTC that day, before the 5 gate blocks stamped 14:46 and
    later. The recipe read turns only under `~/.claude*/projects/`, so it
    missed the one from an omp session. The gate judges the turn's last
    assistant text block alone (internal/checkpoint `Gate`, `finalText`),
    line by line: a line matching `doneClaim` claims done unless `stillLeft`
    matches without `nothingLeft`, and one holding `git commit` claims only
    where no `laterCommit` phrase appears (`claimsDone`); `ele show` joins
    lines, so these rules are judged by reading. The gate keeps only the
    parent's own edit paths inside the repository, every changed path when
    the turn has none and a Bash command is work, or when its start fell
    outside the 400-line tail (`lastTurn`, `ownPaths`). Of the 21 turns, 8
    launched subagents, 5 have no edit line, and 4 of those hold a Bash
    command `ele show` cut, 21 of their 58. `ele events --kind reply` gives
    only a reply's length and time
  - as of 2026-12-09: the skill and the recipe sorted the 21 unchecked blocks
    of 2026-12-01 to 2026-12-08. Both: 13 real, a commit command for the
    turn's own work, 12 of them plan files and 1 a do-not-merge staging
    patch; 7 false among the 20 the recipe could read, 3 on words claiming
    nothing and 3 on another session's files kept through Bash work, and
    agreeing on all 20 and on 19 causes. On the 7th, 2026-12-05, the
    checkpoint had run and the block named another session's file outside
    the turn's edits: the skill reads a turn start the gate lost, cause not
    certain, the recipe a reply without the reviewer labels. The omp
    block, which only the skill read, is false: "ready to commit" inside a
    quoted table, with another session's files kept through reads. Every
    false cause is held by a live candidate; one candidate was written, for
    ele's 300-character cut of indexed commands. The recipe and its link are
    deleted
- [x] contributor-docs: say in CONTRIBUTING.md what the self-audit skill reads
      and proposes and when to run it
  - asserted in the contributor-docs commit: CONTRIBUTING.md's Self-audit
    section names the skill and how it is listed, its 7-day default window,
    what it reads, its report and plan candidates as its only output, and
    when to run it, each claim checked against the skill and the ele CLI by
    review, with a Repository layout row for `.claude/skills/`; `task
    format`, `task check FORCE=1` and `task audit` pass
  - done when CONTRIBUTING.md names the skill, its window and its output, and
    `task format`, `task check FORCE=1` and `task audit` pass
- [ ] Fold each Decision through
      `/ele:plan-audit close .documentation/plans/self-audit.md`, then propose
      each out-of-scope line as a `decision` through `/ele:remember`, run
      `ele plan done .documentation/plans/self-audit.md`, and delete this plan

## Inbox

## Out of scope

- Shipping the self-audit as an `/ele:` skill: its plan candidates are about
  ele, of no use in a user's project (ruled 2026-11-22, from
  `/ele:plan new self-audit`)
- Eval-case proposals: no mechanism proposes them, and an ask failure cannot
  be graded in the sandbox (ruled 2026-11-22, from `/ele:plan new self-audit`)
- Flags and heads-ups as sources: no flag exists, and a heads-up is text with
  no record of what the receiver did (ruled 2026-11-22, from
  `/ele:plan new self-audit`)
- The guard-hook half of `/hook-stats`: the maintainer's own hooks, not ele's
  (ruled 2026-11-22, from `/ele:plan new self-audit`)
- Removing the checkpoint-block counts from `/hook-stats`: it is the
  maintainer's own tooling, whose checkpoint count also feeds its check
  against the hooks log (ruled 2026-11-22, from `/ele:plan new self-audit`)
- The skill lint over `.claude/skills/`: one maintainer-run file, and a
  second root would need a rule exempting it from docs rows (ruled
  2026-11-22, from `/ele:plan new self-audit`)
