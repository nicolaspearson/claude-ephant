---
kind: plan
created: 2026-12-16
spec: .documentation/specs/checkpoint-and-ticket-audit.md
programme: claude-ephant:.documentation/specs/checkpoint-cost.md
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

1. Main-thread context per call is reported by skill, and each subagent
   launch's model, effort and tokens are recorded, before any hint changes.
2. Against a baseline dated before the first change and read through the same
   window, a checkpoint's median parent tool calls, median main-thread tokens
   and median subagent tokens, by mode, are lower.
3. Scope, the regate set, the commit commands, the convention paths, mutation
   results and the log's categories and gate-check names come from the binary
   or are refused by it, and the CI check list is kept and replayed by the
   binary once a session derives it.
4. Quality is held: confirmed blocker and defect findings per full checkpoint
   at the first review are not lower than the baseline by more than a margin,
   and the refuted share is not higher by more than a margin, both margins set
   at the baseline; and the seeded-defect eval misses after no defect it
   caught before.

## Context

- As of 2026-12-16: [the research](../research/synthesis.md) ranked this work
  (its section 4, rows 1, 2, 4, 5, 7 and 8) and the user accepted every
  recommendation in its section 5. Its figures below are from that date and
  are not re-measured here
- As of 2026-12-16: over the 30 days from 2026-11-16, cache reads were 68% of
  weighted token cost, the main thread held 78% of them, and its median model
  call carried 244k tokens of context. Main calls inside checkpoint windows
  took 24.3% of output tokens, each re-reading about 266k cached tokens. `ele
  events --during checkpoint` opens a window only at a main-thread skill call
  or typed command named checkpoint, so it saw about 43% of logged checkpoints
  (486 of 1,127 matched); most of the rest were later checkpoints in a session
  that had already called it. Every checkpoint figure from it is a floor
- As of 2026-12-16: the weights behind "weighted" (cache read 0.1, cache write
  1.25, output 5) are an assumption, and on a subscription these are usage
  limits, not money
- As of 2026-12-16: each model call is stored as a `tokens` event with input,
  output, cache read and cache write, the model's name and a subagent flag
  (`internal/transcript`, `tokenEvent`). No event carries the skill that was
  active; `internal/index` `duringCondition` works a skill's window out at
  query time, one skill a query. `ele usage` sums tokens by main thread and
  subagent only (`internal/dto`, `Usage`). `ele usage`, `ele events` and `ele
  checkpoint stats` take `--since` and `--until` (as of 2026-12-17, from
  context-by-skill)
- As of 2026-12-16: the `agent` event carries the subagent type, a
  description, the background flag and the reviewer files, not the launch's
  model or effort (`internal/transcript`, `agentAttributes`), and nothing
  joins a subagent's tokens to its launch but a regex in `internal/mining`.
  The archive copies only `.jsonl` files (`internal/archive`, `Sync`). An
  observation of 2026-12-08, not re-checked: Claude Code writes a metadata
  file beside each subagent transcript with its agent type and model, an
  effort on each line, and the launch's totals in the parent's tool result.
  What omp writes is not checked
- As of 2026-12-16: `ele checkpoint log` checks severity, origin, stage and
  verdict against fixed lists, category only for kebab-case and source only
  for being non-empty (`internal/checkpoint`, `Problems` and
  `findingProblems`). A gate finding's check name can sit only in `source`,
  and `references/PLAN-GATE.md` names `ele plan check` as the `source` of a
  plan-file finding, tells the session to read the command's warnings from the
  log, its exit status being no red check, and gives a change list of plan
  files alone only that check and the CI checks reading `.documentation/`. It
  already refuses a checkpoint record without a `mutations` field and an
  `also_raised_by` that is an empty list. `/ele:review` logs its runs through
  the same command and launches checkpoint's reviewer files, having none of
  its own. A log line carries no session: `Append` adds the date, the head,
  the repository and the duration. `ele checkpoint stats` prints categories in
  two most-common lists only (`internal/checkpoint`, `Report`), and
  `internal/mining` counts findings by category
- As of 2026-12-16, counted afresh from the log and not the research's
  figures: 4,666 distinct categories, 3,122 of them used once, and 124 names
  for a gate source. 18.9% of findings carried `origin: fix` (4,547 of
  24,056), nine in ten of those nits or quality notes; `origin` and `severity`
  are written by the session that made the fix
- As of 2026-12-16: the bugs reviewer, the small-mode reviewer and the
  stand-in for a missing `ele:checkpoint-reviewer` launch as the general agent
  at `effort: high`, and the re-reviewer as `ele:checkpoint-reviewer`
  (checkpoint skill, Review and Re-review). About 1,135 general-agent launches
  in 30 days named a reviewer file. The spec's Cost bullets keep the first two
  "on the session's model" and say that an agent type without the Skill tool
  receives no skill list, a fact the spec dates 2026-10-16 and this plan has
  not re-checked
- As of 2026-12-16: ele's agents load together at session start, so a session
  missing `ele:checkpoint-reviewer` misses any other ele agent too
- As of 2026-12-16: `plugin/agents/review-reader.md` declares `model: inherit`
  with Glob, Grep and Read; `plugin/agents/checkpoint-reviewer.md` declares
  sonnet, effort high, with Bash, Glob, Grep and Read;
  `plugin/agents/explorer.md` declares sonnet, effort medium. A new agent
  needs a `model_<agent>` option in `internal/config`, an entry in `eleAgents`
  in `internal/transcript`, entries in the tests that hold those lists to the
  agent files (`cmd/ele`, `TestEveryAgentFileMapsToAModelOptionAndBack` and
  `TestEveryAgentFileNamesItsEffort`), and the lines CONTRIBUTING's Agent
  models lists. `ele subagent-model` does nothing for a general-agent launch
  (`cmd/ele`, `modelOption`)
- As of 2026-12-17: under omp the extension sends an agent's effort as a
  suffix on its model, the session's for `model: inherit` without a `model_`
  option where omp tells it that model, else neither
  (`plugin/hooks/pre/ele.ts`, `before_subagent_spawn`). omp 19.6.1 applied
  `ele:session-reviewer`'s `tools:`, adding its own `wait`. omp-support's
  Decisions count only a result from its live-check runbook
- As of 2026-12-16: plan and dev launch the general agent where `ele:explorer`
  or `ele:architect` is not listed, ticket-audit's and plan-audit's method
  subagents name no type and so run on the session's model, and mine launches
  a general agent a batch. How many launches each makes is not measured
- As of 2026-12-18, before freeze-copies: only `ele checkpoint record` keeps
  copies of reviewed bytes (gate-run's `gate.start.d` copies dirty Go files for
  the re-gate, not reviewed bytes), and it ends the run, deleting the run's
  markers but its start time; `checkpoint-<repo>.delta.diff` diffs against the
  last record (`internal/checkpoint`, `Record`, `Freeze` and `freezeDelta`).
  So inside a run the re-reviewer is given two whole diffs, and a rework
  before the record starts a whole-diff checkpoint. The skill's "goes red
  once, in this run" and "Every review runs fresh" make each mutation rerun in
  each checkpoint
- As of 2026-12-16: no Go code mutates source or runs a user's test command,
  and no ele command runs a subprocess under a timeout (`context.WithTimeout`
  appears in one test and no command's code). The log counts a mutation as
  failed when its test went red for the stated reason and as inconclusive when
  it did not compile or did not land. A checkpoint over two repositories logs
  once, against the one the change is mostly in. The user's `mutation-batch`
  recipe is the working model: a file of mutations, an anchor that must occur
  exactly once, a 600-second limit, the file restored whatever happens. Since
  2026-10-15, 518 of 14,069 logged mutations were inconclusive (3.7%). How
  many tool calls a mutation costs today is not measured; the research found
  the claimed saving unsupported. Not checked: the Bash tool stops a
  foreground command at its own limit, 2 minutes by default and 10 at most
- As of 2026-12-16: `ele checkpoint freeze` takes only the paths it is given.
  The skill's Scope makes two `ele checkpoint` calls and three git calls, and
  between the change list and the freeze it takes unrelated work off the list,
  runs the formatter and linter, and reads the status again for staged files
  the formatter rewrote. `internal/checkpoint` `DirtyPaths` already lists
  changed and untracked paths and `renamedPaths` the renames; nothing produces
  the staged-differently list. The binary reads no CI configuration and names
  no convention file outside `internal/mining`. Outside a run tab the commit
  commands are skill prose; inside one, `ele run commit` builds the commit
  (`internal/run`, `CommitPaths`)
- As of 2026-12-16: the checkpoint skill's gate capture ends in one `gate
  exit` line, the status of the last command in the group; on 2026-12-12 that
  hid a failed `task check` behind `gate exit 0`. The line is read by the
  brief's Report only field, the Review and Gate steps, the re-review brief,
  `reviewers/bugs.md` and `references/REGATE.md`, whose rounds each start from
  a mark file in the scratchpad and whose per-package commands and reading of
  which check reads which file are the session's
- As of 2026-12-16: the spec has a comment-only edit rerun the checks over the
  file's text and the tests naming it, a directive comment rerun its tool's
  checks and the tests where a compiler or test runner reads it, a coverage
  run over the whole module rerun whole on any other Go edit, each check the
  last full run never reached run, and a file whose readers cannot be bounded
  rerun the full gate. The Stop gate counts an `ele checkpoint` subcommand as
  work unless `cmd/ele`'s `eleNotWork` lists it, as it lists `base`, `check`,
  `density`, `hash`, `log`, `record` and `stats`, and not `freeze` or `close`
- As of 2026-12-18: `plugin/skills/checkpoint/SKILL.md` is 490 lines at HEAD
  against the skill lint's limit of under 500 (`internal/skilllint`,
  `maxSkillLines`). rex-mode's and matt-pocock-port's items edit the same file
- As of 2026-12-16: the research's parent breakdown put a checkpoint at about
  36 tool calls, some 5 of them the bookkeeping this plan moves; it read one
  profile's runs only and is an undercount of runs
- As of 2026-12-16: `plugin/evals/run-tab-checkpoint` already runs a
  checkpoint in the eval sandbox with Homebrew's git, `/usr/bin/git` failing
  there. `plugin/evals/plan-new-review` grades launches of `ele:explorer` and
  `ele:plan-reviewer` there, so ele's agents load and launch in the sandbox.
  Not checked: `ele:checkpoint-reviewer` over a frozen diff
- As of 2026-12-16: gate-sessions' record-merge and foreign-edits change
  `Record`, freeze, `references/DELTA.md` and the Stop gate's saved state;
  matt-pocock-port's test-antipatterns, design-heuristics and
  agent-writing-reference change what the reviewers hunt; rex-mode's
  rex-ask-checkpoint changes how the tick is asked

## Decisions

- Measure before changing any hint. The lower `compact_hint_at` and earlier
  handoffs are ruled by the user at hint-decision, with the by-skill figures
  in hand
- `compact_hint_at` stays 150000 (ruled 2026-12-17; no change, so nothing for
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
- Handoffs come earlier at a checkpoint's end (ruled 2026-12-17; in effect
  from the release carrying the Inbox item it calls for): once its commit
  lands above `compact_hint_at`, checkpoint proposes `/clear`, with
  `/ele:handoff` only where no plan progress line covers what comes next. The
  item is ticked there, a natural break; the range's 129 handoffs came at a
  median of 333k, 77 of them above 300k
  - rejected: the mid-task hint naming `/ele:handoff` from its second band,
    because a hint lands mid-work, not at a break
  - rejected: no change, because handoffs came late
- Work moves to a subagent in plan-audit and ticket-audit only (ruled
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
- The baseline is taken after the two measurement items and before every item
  that changes what a checkpoint or a session does, so both sides are read
  through the same window and by the same commands over fixed date ranges.
  cost-after reads them again 14 days after the release carrying the last of
  its blockers. matt-pocock-port's three reviewer items change what reviewers
  hunt in the same window, so the baseline names them and their effect is read
  apart
- The baseline's range starts 2026-12-09, the day after f697ef2 and 53bdf2d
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
- Quality is judged three ways: confirmed findings per checkpoint by stage,
  the refuted share, and an eval with seeded defects that launches the
  reviewers as the skill does. The eval costs model calls and runs on the
  user's word
  - rejected: log measures alone, because the changed reviewers would be
    judged only by what they themselves report
- A requirement cost-after finds unmet goes to the user, who rules keep,
  revert or follow-up before the plan closes. Each change reverts by its
  commit; the reviewer change alone reverts by pointing the skill's launch
  rows back at the general agent
- The category list is fixed in ele with an `other`, so stats compare across
  owners. `ele checkpoint log` refuses a category off it and prints the list.
  Old records are not rewritten: stats maps them through a table in the
  binary, unmapped ones counting as `other`
  - rejected: storing an unknown category as `other`, because the model then
    has no reason to learn the list
  - rejected: a list per owner, because counts would not compare
- One new agent, `ele:session-reviewer`, runs the bugs reviewer and the
  small-mode reviewer: `model: inherit`, effort high, Bash, Glob, Grep and
  Read, no Skill tool. Its option is `model_session_reviewer`, empty for the
  session's model. Where ele's agents are not listed, the general agent stays
  the fallback for every reviewer, since the new agent is missing there too
  - rejected: `ele:checkpoint-reviewer` with its model set to inherit, because
    the conventions reviewer would leave sonnet for the session's model
  - rejected: no typed agent for the bugs reviewer, the earlier ruling,
    because each general-agent launch carries the skill listing
- ticket-audit's and plan-audit's method subagents launch `ele:explorer`, and
  plan's and dev's fallbacks pass an effort as checkpoint's do. mine's batch
  agents stay general, since they write digests
- A freeze that starts a run replaces any earlier run's copies with copies of
  what it froze, and a later freeze in the run prints a fixes-only diff
  against them, so bytes from a run no reviewer finished are never a basis. A
  mutation `ele mutate` saw go red is credited later in the session while the
  test files it was given and the mutated file are byte-identical to then
  - rejected: a fixes-only diff with every mutation rerun, because the rerun
    was about five minutes of the run that prompted this
  - rejected: measuring time per stage first, because the copies are needed
    either way and the log gains what each re-gate and re-review covered
- `ele mutate` runs the test command itself, under a time limit with its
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
- The CI check list is derived by the first checkpoint in a repository, as
  now, and kept by `ele checkpoint ci` with a hash of the CI and task files;
  later checkpoints read it back until a hash moves. Each check is stored with
  what it reads, as the session derives it, since the binary cannot tell that
  from a command; the gate checks ele itself adds for plan files are known to
  the binary by name
  - rejected: the binary parsing GitLab, GitHub and Taskfile configuration,
    because it is a parser for three formats and their includes, anchors and
    matrices
- `ele checkpoint scope` lists and refuses; the freeze stays its own call,
  after the formatter and with unrelated work left off
  - rejected: one call that lists and freezes, because the formatter's edits
    would land after the freeze and another session's files on the change list
- A gate finding's `source` is `gate` and its `check` the check's name
- The skills send a record version, a number each item that adds a log rule
  raises by one. `ele checkpoint log` holds a record to the rules of its
  number and no later, takes a record without one as an older skill's, and
  refuses a number above its own with a line saying to upgrade ele, so an
  older skill still logs against a newer binary and leaving a field out dodges
  no rule
- Each new `ele checkpoint` subcommand that reads, or writes only ele's
  manifest, joins `eleNotWork`
- Every item that edits the checkpoint skill removes at least as many lines as
  it adds
- Claude Code first; each omp counterpart is its own blocked item

## Actions

- [x] context-by-skill: `ele usage` reports, per skill, the main-thread model
      calls inside its windows with the median and quartiles of their context
      and their token sums, and a line for calls in no window. A skill's
      window also opens at a later run of it in the same session, for
      checkpoint at a freeze that starts a run. `ele checkpoint log` writes
      the session into each line from now on, and `ele checkpoint stats` joins
      each logged checkpoint to its window, by session where the line has one
      and by repository and time where it has not, and prints by mode the
      medians of the parent's tool calls and of main-thread and subagent
      tokens, with the share joined each way and the share not joined; `--join
      time` joins every line by repository and time, so two ranges compare.
      `ele usage`, `ele events` and `ele checkpoint stats` take `--until`, a
      day the range stops before. design.md's Events and Usage report
      sections, the spec's Log bullet, `references/LOG.md`, `docs/commands.md`
      and each command's `--help` say so
  - done when a test over a fixture session with two checkpoint runs, one
    opened by a skill call and one only by a starting freeze, counts both and
    joins each to its log record, and has gone red once; tests for `--until`
    and for `--join time` over a line that carries a session have each gone
    red once; `ele usage` in a real project prints the per-skill lines and the
    no-window line; and the share of logged checkpoints joined is re-measured
    and written under this item
  - asserted in the context-by-skill commit: cmd/ele tests over a fixture
    session with a run its skill call opens and one a `--start` freeze
    opens, each joined to its own log line by session, and by repository and
    time under `--join time`; `--until` tests on usage, events and stats;
    each seen red under mutation; `ele usage` on this project printed 20
    skill and command lines and the `in no run` line; the joined share is
    re-measured and written under the item
  - as of 2026-12-16: premise check: the item's code claims hold.
    `internal/index` `duringCondition` opens a window only at a main-thread
    `skill` or `command` event of the name, one skill a query, and returns a
    condition on the `events` table, not a list of windows; a window closes at
    another skill or command, or at a prompt once checkpoint's closing call,
    a Bash `ele checkpoint log`, has run, or after 2 hours. `ele usage` groups
    `tokens` events by `subagent` alone (`internal/index` `Index.Usage`).
    `cmd/ele` `parseSince` is the one lower bound for `usage`, `events` and
    `checkpoint stats`, its error text naming `--since`; none takes an end
    date. `internal/checkpoint` `Append` adds `date`, `head`, `repository`
    and `duration`, and `checkpoint.Session()` already gives it the session;
    `ele checkpoint stats` reads only the log and imports no index
  - as of 2026-12-16: what the build meets. A freeze shows in the index only
    as an `entries` row's text, `Bash:` and the command cut at 300 runes
    (`internal/transcript` `ToolLine`). The index keeps a session's
    `project`, the main repository's folder name, not a path, while a log
    line's `repository` is the worktree's own top level. The 43% join of
    Context is recorded only as prose in the research, with no method to
    rerun. `internal/transcript` `ContextTokens` counts output beside input
    and cache reads and writes; no code computes quartiles
  - as of 2026-12-16: re-measured with this item's build, `ele checkpoint
    stats --since 2026-11-16 --until 2026-12-16 --join time --no-sync`: of
    1,161 logged checkpoints, 940 (80%) joined a checkpoint run by repository
    and time and 221 (19%) none; no line in the range carries a session, as
    `ele checkpoint log` wrote none before this item. Medians per joined
    checkpoint: full, 567 joined, 40 main-thread tool calls, 8,542,917
    main-thread and 3,016,795 subagent tokens; small, 373 joined, 16 tool
    calls, 3,358,279 and 910,773. The earlier floor was 486 of 1,127 (43%)
  - as of 2026-12-16: `ele usage --project claude-ephant --since 7d` with
    this item's build printed 20 skill and command lines, checkpoint first
    with 1,743 main-thread calls at a median context of 312,151 tokens, and
    an `in no run` line of 2,446 calls at a median of 266,824
- [x] launch-record: the `agent` event carries the launch's model and effort,
      and each subagent's `tokens` events join the launch that started them,
      so `ele usage` can total tokens by agent type. First a dated line under
      this item on what Claude Code and omp write for a launch, read from one
      real transcript of each; the archive keeps whatever extra file that
      needs. design.md's Events and Mining sections, `docs/commands.md`, `ele
      usage --help` and, where the archive copies a new file,
      `docs/data-and-privacy.md`'s account of the archive say so
  - done when `ele usage` in a real project prints tokens by agent type with
    the model and effort of each, a test over a fixture launch asserts the
    join and has gone red once, and what Claude Code or omp does not write is
    written under this item
  - asserted in the launch-record commit: cmd/ele tests over a Claude Code
    fixture launch and an omp one whose repeated task name omp renamed, each
    subagent's calls joined to its launch in `ele usage` by agent type, model
    and effort, a launch before `--since` included; seen red under mutation;
    a build reindexing 228 archived claude-ephant transcripts printed the
    table with no call under `launch not found`. By the user's ruling, a
    Claude Code launch that passed no effort keeps none on its event, as the
    parent's side records none
  - as of 2026-12-16 (Claude Code 2.1.345), read from two real sessions: the
    launch's `Agent` tool_use has an `id` and, when passed, `model` and
    `effort`; its tool result's `toolUseResult` has `agentId` and
    `resolvedModel`, and, for a foreground launch only, `totalTokens` and
    `usage`. The subagent's file is `<session>/subagents/agent-<agentId>.jsonl`;
    its assistant lines carry `agentId`, `effort`, `requestedModel` and
    `message.model`. The `.meta.json` beside it, which the archive does not
    copy, holds `agentType`, `model` and `toolUseId`, and `effort` only when
    the launch passed one
  - as of 2026-12-16 (omp 19.6.1), read from one real session: the `task`
    call has one id for all its tasks and no model or effort; each task's
    `name` is its subagent's file name, `<parent file>/<name>.jsonl`, whose
    header names `parentSession` and whose `session_init` holds
    `resolvedModel` as `provider/model:effort` and `parentToolCallId`. Each
    assistant message carries `model`, `usage` and `requestControls.effort`
    with `topLevel` and `tail`. A later `custom` `job_result` line in the
    parent gives each task's `index` in the call, `id`, `resolvedModel` and
    `resolvedThinkingLevel`; a name the session already used gets `-2` in
    its file and that `id`. The archive already copies the subagent files.
    Before this item `internal/transcript` read none of `job_result`,
    `session_init` or `requestControls`; it now reads `job_result` and
    `requestControls.effort.topLevel`
  - as of 2026-12-16: not written, so not recorded. Claude Code writes no
    effort on the parent's side for a launch that passed none, ele's agents
    included, so the `agent` event has no `effort` for them and the usage
    table takes each call's effort from the subagent's own line. omp's `task`
    call names no model or effort; they come from its later `job_result`'s
    `resolvedModel` and `resolvedThinkingLevel`, recorded as `resolvedModel`
    and `resolvedEffort`. What omp's `requestControls.effort` `tail`
    controls, beside the `topLevel` ele records, not checked
  - as of 2026-12-16: this item's build, reindexed in a throwaway data
    directory from 228 archived claude-ephant transcripts of the last few
    days, Claude Code's and omp's, printed `ele usage --project
    claude-ephant` with 13 rows by agent type, model and effort, such as
    `ele:checkpoint-reviewer` on claude-opus-5-5 at high, 93 subagents and
    2,149 calls, and `ele:explorer` at medium, 53 subagents and 1,708 calls,
    and no call under `launch not found`. Of 253 `agent` events,
    232 carried an `agentId`; 19 of the other 21 were launches the auto-mode
    classifier refused, whose results name no subagent
- [x] checkpoint-baseline: the measures cost-after will repeat, taken from
      2026-12-09, the day after the reviewers moved to effort high (f697ef2,
      53bdf2d), to this item's date with `--since` and `--until`, and
      written under this item with the commit and the commands: per
      checkpoint, by mode, the medians context-by-skill's stats print;
      confirmed findings by stage and severity; the refuted share by source;
      the fix-origin share; the inconclusive mutation share; median duration;
      and, each as a rate per checkpoint or per day, general-agent launches
      naming a reviewer file and audit-agents' count once it is taken. Each
      says which profiles it read and what share of logged checkpoints it
      joined. Confirmed findings are also cut by mode, requirement 4 being
      judged on full checkpoints. Every join here is by repository and time,
      with `--join time`, since few lines in the range carry a session. Beside
      the measures go a line naming matt-pocock-port's three reviewer items,
      whose effect is read apart, and the margins requirement 4 is judged by,
      as the user rules them
  - done when the measures are written with their commands and date range,
    each rerun once from its command gives the same figure, the user's margins
    for requirement 4 are written beside them, and the line naming
    matt-pocock-port's three reviewer items is there
  - asserted in the checkpoint-baseline commit: the stats, jq and events
    commands written under this item, run twice over a copy of the data
    directory with a build of 74c25c7, printed identical output, and the
    plan's two code blocks run verbatim printed the figures written; the
    range starts 2026-12-09 and requirement 4's margins are as the user
    ruled; audit-agents' count is left to that item
  - as of 2026-12-17, premise check at 74c25c7: `ele checkpoint stats`
    (`cmd/ele` `checkpointStats`) takes `--since`, `--until`, `--join
    session|time` and `--no-sync`, no `--project` or profile option, and
    reads the one log under the data directory, every repository's; it prints
    the cost medians by mode with the share joined each way (`WriteCost`), the
    inconclusive mutation share and median duration by mode (`Report`). The
    refuted share is printed per stage, source and mode row with no total per
    source; confirmed findings by severity only per source, crediting each
    `also_raised_by` source too. No command prints confirmed findings by stage
    and severity, the blocker and defect count at stage `review` per full
    checkpoint that requirement 4 is judged on, or the fix-origin share: those
    are taken by jq over the log, each finding counted once
  - as of 2026-12-17: general-agent launches naming a reviewer file are
    counted from `ele events --kind agent`, names `general-purpose` (Claude
    Code) and `task` (omp, `internal/transcript` `agentName`), keeping events
    whose `reviewers` attribute names a checkpoint reviewer file and no other
    skill's; no command counts them. No stats or usage output names a
    profile; `ele events` lines carry one. audit-agents is blocked on this
    item, so its count goes into the baseline when that item takes it, as its
    body says, not at this tick
  - as of 2026-12-17: the installed ele (f2c515c) predates `--until` and
    `--join time`, so the measures are taken with a build of HEAD over a
    clonefile copy of the data directory, leaving the installed index at
    version 17 untouched
  - baseline, taken 2026-12-17 with a build of 74c25c7 over a copy of the
    data directory synced that day, range 2026-12-09 to before 2026-12-17
    (local days), every repository in the log. Each command below was run
    twice and printed identical output. The index read profiles claude, hyve,
    omp and omp-hyve, whose checkpoint skill runs in the range were 108, 130,
    9 and 0 (`ele events --kind skill --name ele:checkpoint --since 2026-12-09
    --until 2026-12-17 --limit 0 --no-sync`, counted by profile); the log
    holds no profile, so the jq measures read every logged checkpoint in the
    range, all 421
    - `ele checkpoint stats --since 2026-12-09 --until 2026-12-17 --join time
      --no-sync`: 421 checkpoints, full 272 and small 149, median change 165
      lines; no review or temp-directory run in the range. Joined by repository
      and time 337 (80%), not joined 84 (19%). Medians per joined checkpoint,
      full (209 joined): 54 main-thread tool calls, 9,750,075 main-thread
      tokens, 5,623,315 subagent tokens; small (128 joined): 19, 3,100,982
      and 1,343,324. Mutations 3,973 run, 82 inconclusive (printed 2%, 2.06%
      computed). Median duration 13.5m over 420, full 20.5m, small 5.0m
    - the log measures, by jq over the log, each finding counted once under
      its own source. The range and filters are those `ele checkpoint stats`
      applies, which match while the range holds no `replaces` line, as this
      one does not:

      ```sh
      L="$HOME/Library/Application Support/claude-ephant/logs/checkpoints.jsonl"
      s=$(date -j -f '%Y-%m-%d %H:%M' '2026-12-09 00:00' +%s)
      u=$(date -j -f '%Y-%m-%d %H:%M' '2026-12-17 00:00' +%s)
      jq -n -r --argjson s "$s" --argjson u "$u" '
        [inputs | select((.date | fromdate) >= $s and (.date | fromdate) < $u
          and (.scope // "" | IN("local-branch", "mr") | not)
          and (.repository | test("^(/private)?/(tmp|var/folders)/") | not))] as $r
        | [$r[] | .mode as $m | .findings[]? | . + {m: $m}] as $f
        | def ok: .verdict | IN("deliberate", "fixed");
          def share(p): "\(map(select(p)) | length) of \(length)";
        ($r | group_by(.mode)[] | "checkpoints \(.[0].mode) \(length)"),
        ($f | map(select(ok)) | group_by([.m, .stage, .severity])[]
          | "confirmed \(.[0].m) \(.[0].stage) \(.[0].severity) \(length)"),
        "refuted all \($f | share(.verdict == "refuted"))",
        "refuted review full \($f | map(select(.stage == "review" and .m == "full"))
          | share(.verdict == "refuted"))",
        ($f | group_by(.source)[] | select(length >= 20)
          | "refuted \(.[0].source) \(share(.verdict == "refuted"))"),
        "fix-origin \($f | share(.origin == "fix"))"' "$L"
      ```

    - confirmed findings, blocker, defect, quality and nit, per full
      checkpoint: review 14, 360, 1,733, 1,163 (0.05, 1.32, 6.37, 4.28);
      rereview 3, 122, 516, 516; gate 16, 8, 27, 29; mutation 0, 4, 50, 7;
      user 0, 16, 18, 2. Per small checkpoint: review 2, 55, 277, 157 (0.01,
      0.37, 1.86, 1.05); rereview 1, 19, 130, 102; gate 0, 1, 6, 5; user 0,
      1, 0, 0
    - requirement 4's figure: 374 confirmed blocker and defect findings at
      stage `review` over 272 full checkpoints, 1.38 per full checkpoint; the
      range's two halves, the jq with `u` at 2026-12-13 and then `s` at
      2026-12-13, gave 1.53 and 1.14
    - refuted share: every finding 95 of 5,647 (1.7%); stage `review` in full
      checkpoints 58 of 3,428 (1.7%), the halves 2.1% and 1.0%. By source of
      20 findings or more:
      bugs 14 of 1,171 (1.2%), conventions 17 of 1,046 (1.6%), prose 12 of
      2,324 (0.5%), spec 36 of 845 (4.3%), mutation 2 of 55, user 1 of 45,
      ele plan check 0 of 27, rereview 0 of 28
    - fix-origin share: 1,373 of 5,647 findings (24.3%)
    - general-agent launches naming a checkpoint reviewer file: 502, 62.8 a
      day and 1.19 a checkpoint; claude 195, hyve 267, omp 40. An event keeps
      a reviewer file's base name only, and the spec skill's `spec.md` shares
      checkpoint's, so a launch naming another skill's reviewer file, `plan`,
      `pr` or `report`, is left out:

      ```sh
      for n in general-purpose task; do
        ele events --kind agent --name $n --since 2026-12-09 --until 2026-12-17 --limit 0 --no-sync
      done | jq -s -r '[.[] | select(any(.attributes.reviewers[]?;
          IN("bugs", "conventions-prose", "spec"))
        and all(.attributes.reviewers[]; IN("plan", "pr", "report") | not))]
        | length, (group_by(.profile)[] | "\(.[0].profile) \(length)")'
      ```

    - audit-agents' count, taken 2026-12-17 over 2026-11-17 to before
      2026-12-17, as that item's body gives it, every profile in the index,
      claude 83, hyve 43 and omp 2: 128 general-agent launches inside a
      plan, dev, ticket-audit, plan-audit or mine run, 4.27 a day, 3 passing
      an effort; plan 38, plan-audit 90 (0.51 a run over its 178 runs), dev,
      ticket-audit and mine 0
  - as of 2026-12-17: the 30 days before this date straddled 2026-12-08's
    move of the reviewers to effort high, after which findings per
    checkpoint went from 7.5 to 13.4 (the jq's findings over its checkpoints,
    each period) and rose in each of the 10 repositories with checkpoints in
    both periods (the jq's `$r` grouped by repository). Over 2026-11-17 to
    before 2026-12-08, by the commands above with those dates, the full
    median was 33 main-thread tool calls and 2,188,218 subagent tokens, 0.98
    confirmed blocker and defect findings per full checkpoint at first
    review, and a 6.9% refuted share at stage `review` in full checkpoints
  - requirement 4's margins, ruled by the user 2026-12-17: confirmed blocker
    and defect findings at stage `review` per full checkpoint no more than
    20% below the baseline, so at least 1.10; the refuted share at stage
    `review` in full checkpoints no more than 1.5 points above it, so at most
    3.2%
  - matt-pocock-port's three reviewer items, test-antipatterns
    (`reviewers/bugs.md`), design-heuristics (the Shape section of
    `reviewers/conventions-prose.md`) and agent-writing-reference (the
    conventions-prose reviewer reads `plugin/reference/writing-for-agents.md`),
    were all unticked at the baseline; cost-after reads the effect of each
    that lands before it apart, from the date its commit took effect
- [x] hint-decision: with context-by-skill's and launch-record's reports in
      hand, put to the user whether `compact_hint_at` drops, whether handoffs
      come earlier, and which skills should do their work in a subagent, each
      with the figure behind it; write the rulings into this plan's Decisions
      with the date each took effect, so cost-after reads its effect apart,
      and any work they call for into its Inbox
  - done when each of the three questions has a ruling written with its figure
  - asserted in the hint-decision commit: the user ruled the three questions
    on 2026-12-17 from figures over 2026-12-09 to before 2026-12-17; each
    ruling sits in Decisions with its figure, the date it was ruled, the
    release it takes effect from where it changes anything, and its rejected
    options, the handoff work in the Inbox and the audit work as a dated line
    under audit-agents
  - as of 2026-12-17: the figures behind the three rulings, over 2026-12-09
    to before 2026-12-17, every profile and project, came from `ele usage
    --since 2026-12-09 --until 2026-12-17 --no-sync` (per-skill calls and
    cache reads), `ele events --kind tokens` with the same range (40,871
    main-thread calls, those with no `subagent` field, in 734 sessions;
    context as input plus cache write plus cache read, each session's peak),
    `ele events --kind compaction` and the range's 129 handoff notes, each
    matched to its session's last main-thread call before it. The size hint
    (`cmd/ele` `sizeHint`) speaks to the user only, once per 100k band from
    `compact_hint_at`, says `/compact` mid-task and `/ele:wrap` then `/clear`
    otherwise, and never names `/ele:handoff`
- [x] eval-launch-probe: one eval case in which the session launches
      `ele:checkpoint-reviewer` over a frozen diff in the sandbox and prints
      its reply, to settle whether a case can launch a reviewer as the skill
      does. Where it cannot, the user rules before eval-seeded starts whether
      cases given to the session itself are proof enough for the new agent
  - done when, on the user's word, the case is run and what launched and what
    was refused is written under this item, with the user's ruling where the
    launch failed
  - asserted in the eval-launch-probe commit: on the user's word,
    `plugin/evals/checkpoint-reviewer-launch` ran once on Claude Code 2.1.345
    with all four graders passing, the two tightened after it matching its
    recorded Agent input; its kept trace shows one `ele:checkpoint-reviewer`
    launched as the skill launches its Spec reviewer, run on sonnet, its
    reply printed whole, and nothing refused, so eval-seeded can launch
    reviewers from cases
  - as of 2026-12-17 (Claude Code 2.1.345), on the user's word,
    `plugin/evals/checkpoint-reviewer-launch` ran once with `task eval --
    ./plugin --case checkpoint-reviewer-launch --keep-temp`, all four graders
    passing, $0.27 in all, $0.05 of it the reviewer's, over 5 main turns;
    names-spec-reviewer and passes-brief were then tied to the
    `ele:checkpoint-reviewer` launch, and passes-brief to the brief's last
    line, and both match the run's recorded Agent input, checked against it
    and not rerun. The scaffold freezes a `tally.sh` diff with `git diff` in
    the scaffold and writes a brief; the session loaded `ele:checkpoint` for
    its base directory, then launched one `ele:checkpoint-reviewer` with the
    brief plus the clone's `skills/checkpoint/reviewers/spec.md` by absolute
    path, as the skill's section 4 launches its Spec reviewer. The reviewer
    ran on claude-sonnet-5-5, its agent file's model, the sandbox config
    setting no `model_checkpoint_reviewer`; read the reviewer file, the frozen
    diff and `tally.sh` and globbed the working directory, Glob running
    though the case's tools (Agent, Read, Skill) did not list it; and
    reported the planted unasked `--chars` with a Verdict per requirement,
    which the session printed whole. Nothing was refused: the result's
    `permission_denials` was empty and its subagent stats counted 1 spawned,
    1 completed, 0 refused, in `dontAsk` permission mode. The reviewer called
    no Bash, which the case's tools did not list either, so whether a
    subagent's Bash runs in the sandbox is not seen, nor the effort it ran
    at, which the trace does not show
- [x] eval-seeded: `plugin/evals/checkpoint-seeded-*`, five to ten cases. Each
      first-review case is a frozen diff with one planted defect and a brief,
      launched as the checkpoint skill launches its bugs or small-mode
      reviewer at the commit under test, and graded on the reply naming the
      defect. One clean diff is graded on naming none. At least one re-review
      case plants its defect in a fix, with the inputs the skill gives its
      re-reviewer. Each case records the agent type launched and the inputs
      given. Each case runs three times, a defect counting as caught at two. A
      defect missed by the suite's run before session-reviewer lands goes to
      the user, to be replaced or kept as a known miss. CONTRIBUTING's Evals
      lists them
  - done when each defect case's grader has gone red on a reply that does not
    name its defect and the clean case's on a reply that names one, and, on
    the user's word, the suite is run at the commit that adds it, before
    session-reviewer and freeze-copies land, and its verdicts are written
    under this item
  - asserted in the eval-seeded commit: on the user's word, the suite ran in
    the user's shell at 489a798, the commit adding it, before session-reviewer
    and freeze-copies landed; 18 runs, every grader passed in every run (54 of
    54), each defect caught at three of three and the clean case naming none
    at three of three, this tick's checkpoint reviewer reading all 18 replies
    and finding each planted defect named as a finding and none in the clean
    ones; the graders' red checks are the six-cases line below
  - as of 2026-12-17, premise check: the checkpoint skill launches its Bugs
    reviewer and its small-mode reviewer as the general agent passing `effort:
    high` (its Review section's Mode paragraph and Launch table), and its
    re-reviewer as `ele:checkpoint-reviewer` passing no effort, given the
    inputs its Re-review the fixes section lists, both whole frozen diffs
    among them. `claude plugin eval` runs a case `runs` times and fails it on
    one failed grader in one run, the threshold being 1.0, so caught-at-two is
    tallied by hand from the `--json` output's graders per run. Each case has
    one prompt and its own scaffold. No lint or test reads `plugin/evals`, and
    `.rumdl.toml` excludes it. eval-launch-probe's case graded no planted
    defect, so this item's reply graders are new. Not checked: whether an
    Agent input in the sandbox carries the `effort` passed, and whether a
    subagent's Bash runs there
  - as of 2026-12-17: six cases built under `plugin/evals/checkpoint-seeded-*`:
    `pipe-status`, `empty-input` and `unquoted-path` (full-mode Bugs
    reviewer), `small-off-by-one` (small-mode reviewer), `clean`, and
    `rereview-cd` (re-reviewer, defect planted in a fix). Each scaffold ran
    and each planted defect reproduced by hand. Under a node probe of each
    grader's pattern, each defect grader went red on replies naming another
    finding, the clean case's went red on a reply naming one, and each launch
    grader went red on the wrong type, effort or inputs (93 checks).
    CONTRIBUTING's Evals lists them
  - as of 2026-12-17 (Claude Code 2.1.345), on the user's word, the suite
    ran in the user's shell with `task eval -- ./plugin --case
    'checkpoint-seeded-*' --keep-temp --json <file>` at 489a798, the commit
    adding it, before session-reviewer and freeze-copies: 18 runs, $6.72 in
    all ($0.31 to $0.47 a run), 910 s, no run errored. Every grader passed
    in every run, 54 of 54, so each defect is caught at three of three and
    the clean case names none at three of three; no miss goes to the user.
    The run could not start from the run tab: `ele run`'s hook refuses `task
    eval*` under the spec's run deny list, the user's word notwithstanding
  - as of 2026-12-17: an Agent input in the sandbox carries the `effort`
    passed. The five general-agent cases' launch graders, which require
    `"effort": "high"` in the Agent input, passed in all 15 runs, and each of
    those runs' kept traces records the Agent input as `subagent_type`
    general-purpose, `effort` high, and every model call in them on
    claude-opus-5-5.
    Whether the reviewer ran at that effort the trace does not show
- [x] session-reviewer: `plugin/agents/session-reviewer.md`, `model: inherit`,
      effort high, with Bash, Glob, Grep and Read; the checkpoint skill
      launches it for the bugs reviewer and the small-mode reviewer, the
      general agent staying the fallback where ele's agents are not listed.
      First, one recent `ele:checkpoint-reviewer` transcript is read for a
      skill-listing injection and the result written under this item; one
      found goes to the user before the agent is built, the item's reason
      being gone. `model_session_reviewer` in `internal/config`, `eleAgents`,
      the tests holding the agent lists, and the lines in design.md's Names
      and Integration, the spec's Cost bullets and its In the plugin list,
      CONTRIBUTING's Agent models, `docs/data-and-privacy.md`'s Models and
      Options and README's Options. A dated line in recipe-scope's Context
      while that plan is active, since subagent listing injections move its
      baseline
  - done when a real full checkpoint's bugs reviewer and a real small
    checkpoint's reviewer each run as `ele:session-reviewer` on the session's
    model at effort high, as launch-record reports them, with no skill-listing
    injection in the transcript, one of them running a scratch probe through
    Bash; and `task check FORCE=1` passes
  - as of 2026-12-17 (Claude Code 2.1.345): no skill listing reaches a typed
    agent without the Skill tool, so the item's reason stands. A recent
    `ele:checkpoint-reviewer` re-review transcript held no `skill_listing`
    attachment and no skill names; a `general-purpose` small-mode reviewer
    launched in the same session held one of 35,797 characters
  - as of 2026-12-17, premise check: every code claim holds. `cmd/ele`
    `modelOption` maps `ele:session-reviewer` to its option unchanged, and
    `plugin/hooks/pre/ele.ts` reads the agents directory. Beyond the item's
    list: `cmd/ele` `config_test.go` names every `model_*` option, design.md's
    Options bullet names them too, and `docs/data-and-privacy.md`'s effort and
    `CLAUDE_CODE_SUBAGENT_MODEL` paragraphs name checkpoint's general-agent
    reviewers. Ten graders in five `checkpoint-seeded-*` cases required a
    `general-purpose` launch, the five launch graders also `effort` high, so
    this change updates them; the re-review case's need no change.
    `plugin/skills/checkpoint/SKILL.md` is 499 lines against the lint's 500,
    so the edit must not grow it. Under omp,
    `before_subagent_spawn` chooses no model for `model: inherit` and so drops
    the effort, which session-reviewer-omp owns
  - as of 2026-12-17: built, short of the done-when's real runs.
    `plugin/agents/session-reviewer.md` (`model: inherit`, effort high, Bash,
    Glob, Grep and Read), `model_session_reviewer`, `eleAgents` and the
    agent-list tests; the checkpoint skill launches it for the Bugs and
    small-mode reviewers, the general agent passing `effort: high` where ele's
    agents are not listed; the ten `checkpoint-seeded-*` graders that required
    a `general-purpose` launch now require `ele:session-reviewer`, the five
    launch graders with no effort, each red on the old launch in a probe; the
    docs the item names. `task check FORCE=1` and `task audit` pass at the
    checkpoint
  - as of 2026-12-17 (Claude Code 2.1.345): a real full checkpoint, branch
    scope over 1643fe8, ran its Bugs reviewer as `ele:session-reviewer`. `ele
    usage` reports it on claude-opus-5-5, the session's model, at effort high;
    `ele events --kind agent --during checkpoint` lists its launch, while
    `--kind injection` in the same window lists no skill listing, only the
    session's own `UserPromptSubmit`; it ran a scratch probe through Bash. It
    was offered no Glob or Grep, the same as the main session, so not the agent
    file's doing. `task check FORCE=1` and `task audit` pass
  - next: one real small-mode checkpoint, its reviewer's model and effort read
    in `ele usage`'s subagent table, its launch in `ele events --kind agent
    --name ele:session-reviewer --session <id>`, and `ele events --kind
    injection --name skills --during checkpoint --session <id>` for no listing
  - as of 2026-12-17, premise check at 0484641: every code and doc claim
    holds; nothing after 1643fe8 touches the agent or `internal/config`, and
    e60677b rewords the checkpoint skill's small-mode and fallback sentences
    and scopes `docs/data-and-privacy.md`'s effort paragraph to checkpoint's
    stand-ins, both reviewers still launching `ele:session-reviewer`. The Cost
    bullet and the In the plugin list are the `spec:`'s,
    `checkpoint-and-ticket-audit.md`; CONTRIBUTING's Agent models covers the
    agent in prose only, naming neither `ele:session-reviewer` nor
    `model_session_reviewer`. `internal/checkpoint` `measure.mode` freezes
    small at up to `smallLines` 40 changed lines, or up to `smallDocLines` 100
    when every path is `.md` or `.txt`, with no untracked or binary path
  - asserted in the session-reviewer commit, with the work in 1643fe8: a real
    small-mode checkpoint, its freeze printing small mode, ran its one
    reviewer as `ele:session-reviewer`; `ele events --kind agent` records the
    launch on claude-opus-5-5, the session's model, `ele usage`'s subagent
    table, its only `ele:session-reviewer` row being the day's three launches,
    puts every call at effort high, `ele events --kind injection --during
    checkpoint` lists no injection in its window, and it ran Bash: git, grep
    and `ele checkpoint density`. The full checkpoint's bugs reviewer, on the
    same model and effort with no skill listing, ran the scratch probe, as the
    earlier dated line records. `task check FORCE=1` passes, forced
- [x] session-reviewer-omp: under omp the agent runs on the session's model at
      effort high with its tool list applied, or what omp cannot do is written
      under this item with the fallback the extension takes
  - done when the live omp runbook omp-support's Decisions require shows a
    checkpoint launching the agent, with the model and effort it ran at
  - asserted in this item's commit, at omp's spawn: a live omp 19.6.1
    checkpoint under the omp-live-check runbook, the clone's build and
    `plugin/` with the installed plugin hidden and a throwaway data directory,
    run in this clone over this change since the agent's git guard refuses the
    runbook's scratch repository, froze small mode and launched one reviewer;
    `ele events --kind agent` recorded it as `ele:session-reviewer` with
    resolvedModel `anthropic/claude-opus-5-5:high` and resolvedEffort `high`,
    the session's model, and its omp transcript's `session_init` offered bash,
    glob, grep, read and `wait`, the agent file's four tools plus omp's own.
    The session ran at thinking high too, but omp 19.6.1 records a spawn given
    no suffix with no level, and such spawns under an earlier session at high
    ran at medium, so the `:high` here is the extension's suffix, which `task
    test-omp` also holds, its new cases each seen red. `task check FORCE=1` and
    `task audit` pass
- [x] audit-agents: first count, over 30 days, the general-agent launches from
      plan's and dev's fallbacks, ticket-audit, plan-audit and mine, written
      under this item and in the baseline. Then ticket-audit's and
      plan-audit's method subagents launch `ele:explorer`, and every launch of
      `ele:explorer` or `ele:architect` in plan and dev, pickup's included,
      has a general-agent fallback that passes an effort. The skills,
      `reference/explorer.md` where its rules need a line for an audit, the
      checkpoint spec's Ticket-audit section and design.md's Agents bullet say
      so. A dated line in recipe-scope's Context while that plan is active
  - done when a drafts-mode plan-audit over one fixed corpus, run before and
    after, reports every method with its cites, and the after run raises
    every finding at major or above that the before run raised or says why
    not; and a fallback launch in a session without the ele agents carries an
    effort
  - as of 2026-12-17, from hint-decision's ruling: ticket-audit's and
    plan-audit's methods always run in `ele:explorer` subagents, not only the
    premises method split across subagents above about fifteen open tickets
    (§2) or the remaining methods after a compaction (Methods, §3 to §8) as
    ticket-audit says now; the done-when's after runs then show each method
    launched as `ele:explorer`, over a corpus under fifteen tickets with no
    compaction, as launch-record reports launches
  - as of 2026-12-17: the count, over 2026-11-17 to before 2026-12-17, every
    profile, with the installed ele at f2c515c: 128 general-agent launches
    inside a run of these skills, 4.27 a day, 3 passing an effort, plan-audit
    method passes a session sent at high unasked, since no skill named one. By
    window: plan 38, 32 of them described as a premise check; plan-audit 90 over its 178 runs, 0.51 a run,
    drafts-mode premises and method passes from plan's review loop among
    them; dev, ticket-audit (1 run) and mine (no run) 0. By profile claude
    83, hyve 43, omp 2. A launch event names no parent skill, and no
    reference file but a reviewer's (`transcript` `agentAttributes`), so each
    is counted by the skill run holding it, `--during`; a launch sits in one
    window only, no launch falling in two. Launches naming a reviewer file, 7
    checkpoint stand-ins nested in a window, are left out:

    ```sh
    for s in ele:plan ele:dev ele:ticket-audit ele:plan-audit ele:mine; do
      for n in general-purpose task; do
        ele events --kind agent --name $n --during $s --since 2026-11-17 \
          --until 2026-12-17 --limit 0 --no-sync | jq -c --arg s "$s" '. + {window: $s}'
      done
    done | jq -s -r 'map(select(any(.attributes.reviewers[]?;
        IN("bugs", "conventions-prose", "spec", "plan", "pr", "report")) | not))
      | unique_by(.attributes.toolUseId) | length,
        (group_by(.window)[] | "\(.[0].window) \(length)"),
        (group_by(.profile)[] | "\(.[0].profile) \(length)"),
        "with effort \(map(select(.attributes.effort)) | length)",
        "premise checks \(map(select(.window == "ele:plan"
          and (.attributes.description | startswith("Premise check")))) | length)"'
    ```

  - as of 2026-12-17: premise check, plan's pickup step 4 named no fallback
    of its own and no plan or dev fallback passed an effort; the audits'
    method subagents had no agent type; `reference/explorer.md`'s stop once
    answered, its Report and its Bash list did not fit an audit method, hence
    its In an audit section. A plan-audit or ticket-audit outside drafts mode
    gives its findings no level, so the done-when's "at major or above" reads
    on drafts-mode runs, or on levels given by hand to a normal run's
    findings from `reference/plan-practices.md`'s Severity
  - as of 2026-12-17, premise check at d8c210e, read in the session since the
    explorer launch was refused: ticket-audit §2 runs §3 to §8 each in an
    `ele:explorer`, the general agent at `effort: medium` where it is not
    listed, and plan-audit runs ticket-audit's sections; plan's Grounding,
    Designs and pickup step 4 and dev's explorer and architect launches each
    name a general-agent fallback passing `effort: medium` or `high`;
    `reference/explorer.md` has its In an audit section, and the
    checkpoint-and-ticket-audit spec's Methods line, design.md's Agents
    bullet and recipe-scope's Context say so. Drafts mode asks nothing, so
    the before and after runs use it in `claude -p`; this repository's GitHub
    tracker holds no issue, so a ticket-audit needs a map from another
    repository
  - asserted on the user's runs in their shell, from the session
    transcripts: `claude -p` drafts-mode plan-audits of rex-mode over clones
    of d8c210e, with the plugin at 4a1d133 and at d8c210e, both exit 0. The
    after run launched six `ele:explorer`s, one per method §3 to §8; the
    before run three, §3 split in two and §4 to §8 in one; each reported its
    methods with cites. Of the before run's three majors, the after run
    raised two and missed rex-narrow-skills' paths wider than 48 columns with
    no reason, a miss the user accepted on 2026-12-17. With `plugin/agents`
    removed, `/ele:dev` launched two `general-purpose` agents, each with
    `effort: medium`. `ele events` held no event for the two audit sessions.
    The ticket-audit run was waived by the user, since plan-audit runs
    ticket-audit's sections. `ele plan check` warns only on eval-after's
    `blocked:`; `task lint-docs` and rumdl pass
- [x] ci-manifest: `ele checkpoint ci <root>` stores the check list a session
      derives: per check a name, a command, its form forced past any cache,
      its kind (build, format, lint, test or other), what it reads (paths, or
      the whole tree), whether a coverage threshold makes it rerun whole, and
      a per-package form of the forced command where it has one. With it go a
      hash of every CI and task file the session read and of the listing of
      each CI directory, and it prints the list back until a hash moves or
      `--refresh` is given. `ele checkpoint gate-run <root> <scratchpad>
      [--only <check>[=<packages>]...] [--plan <path>...] [--reads <path>...]`
      prints each command before running it, runs the checks in the
      background, captures each with its own exit status, to the repository's
      gate log or with `--only` to its regate log, records the round's start
      mark, the path list as it stood then and the checks the round was to
      run, and still ends the log in the `gate exit` line, non-zero where any
      check failed. Without `--only` it starts a checkpoint's gate: it
      replaces the gate log, deletes the regate log, and runs every check, or
      with `--reads` only those whose stored paths take one of the paths
      given, a check stored as reading the whole tree left out, which is how a
      change list of plan files alone runs its narrower gate. With `--only` it
      is a rerun round: it appends to the regate log and runs each named
      check's forced form, per package where packages are given. With `--plan`
      it adds the plan-file checks `references/PLAN-GATE.md` names, which the
      binary knows by name and whose warnings it captures without their exit
      status turning the gate red. `ci` joins `eleNotWork`; `gate-run`,
      which runs the repository's own checks, stays work. The
      skill's Gather, Review, Gate and Re-review steps, the brief's Report
      only field, `reviewers/bugs.md`, `references/PLAN-GATE.md`,
      `references/REGATE.md`, the spec, `docs/checkpoint-and-ticket-audit.md`,
      `docs/commands.md` and each command's `--help` say so
  - done when a second checkpoint in a repository reads the manifest with no
    CI file read in its transcript; an edit to a CI file, and a workflow file
    added beside it, each make the next one re-derive it; a test with a
    failing first check and a passing last one ends in a non-zero `gate exit`
    naming the failed check; a test of `--only` appends each named check's
    status to the regate log, leaves the gate log alone, and runs the forced
    form, for the packages given where they are; a test of `--reads` over a
    plan file with `--plan`, in a fixture that also holds a whole-tree check,
    replaces the gate log, runs the docs check and the plan check alone,
    captures a plan warning and ends in `gate exit 0`; each test having gone
    red once
  - as of 2026-12-17, premise check at 12ea249: neither command exists
    (`cmd/ele`, `checkpointCommand`); `eleNotWork` holds checkpoint's
    `base`, `check`, `density`, `hash`, `log`, `record` and `stats`. The only
    per-repository store that outlives a session is `internal/checkpoint`
    `ReviewedFile`, keyed by the hash of the worktree root, whose
    `sweepStale` leaves a name ending other than in a run suffix alone; the
    `checkpoint-<repo>.*` files sit in the scratchpad. `PathState` hashes
    named paths. No Go code runs a shell string or a repository's own check command.
    `ele plan check` exits 1 on a warning and on a plan it cannot read alike
    (`cmd/ele`, `checkPlan`), so `--plan` runs `internal/plan` in-process.
    `references/PLAN-GATE.md` names one plan-file check, `ele plan check`.
    SKILL.md is 499 lines against the lint's 500
  - as of 2026-12-17, read as: "the spec" is the plan's `spec:`,
    `.documentation/specs/checkpoint-and-ticket-audit.md`; "runs the checks
    in the background" is the skill starting `gate-run` in the background,
    the checks' output going to the log, not a binary that detaches; every
    round, not only `--only`'s, runs each check's forced form; `--only` and
    `--reads` are refused together, since `--reads` narrows a checkpoint's
    first gate and `--only` names a rerun round
  - as of 2026-12-17: `ele checkpoint ci` stores and prints back the CI
    check list, and says re-derive where none is stored, a hashed file or
    listing moved, or `--refresh` is given; `ele checkpoint gate-run` runs it with
    each check's own exit status into gate.log or regate.log, with `--only`
    per package, `--reads`, and `--plan` in-process. The skill, its
    references, the bugs reviewer, the spec, docs and help say so. Every
    done-when test is in and went red under mutation. This repository's own
    gate ran through an earlier build of it: a failed lint before passing
    checks ended `gate exit 1: failed lint`; after the fixes, two `--only`
    rounds ended `gate exit 0`
  - as of 2026-12-17, premise check at 7ec5836: every claim about code holds.
    The done-when tests are `internal/checkpoint`
    `TestManifestMovesOnACIFileEditAndAWorkflowAddedBesideIt`,
    `TestGateRunEndsNonZeroNamingAFailedCheckBeforeAPassingOne`,
    `TestGateRunOnlyAppendsTheForcedFormPerPackageToTheRegateLog` and
    `TestGateRunReadsNarrowsTheGateAndAPlanWarningLeavesItGreen`, with
    `cmd/ele` `TestRunCheckpointCIStoresThenPrintsUntilACIFileMoves`. The
    skill re-derives on the printed `re-derive`, not on exit 1; `checkpointCI`
    also exits 1, an `ele:` error and no `re-derive` line, `--refresh`
    included, on a manifest it cannot read or parse, a CI file it cannot hash
    or a CI directory it cannot list; the skill's Errors has no row for it, so
    the checkpoint stops and reports, though `--store` would replace a
    manifest that only fails to read or parse. The installed ele is this
    commit's clone build
  - asserted in the ci-manifest commit: on the clone build of 7ec5836, which
    holds the work, this repository's second checkpoint read the stored
    seven-check manifest through `ele checkpoint ci` (exit 0) and its session
    read no CI or task file; its reviewer read Taskfile.yml once, unprompted,
    to place rumdl. Its gate-run over the plan file alone, with `--plan` and
    `--reads`, ran lint-docs and `ele plan check` only and ended `gate exit 0`
    with the plan's warnings captured. Re-deriving on a CI file edit and on a
    workflow added beside it, the failing-first `gate exit 1: failed
    lint`, `--only` and `--reads` with `--plan` are held by the tests the
    premise-check line names, at the `cmd/ele` and `internal/checkpoint`
    boundaries, each seen red under mutation when 7ec5836 was built. The user
    accepted the clone build in place of a release on 2026-12-17
- [x] log-vocabulary: `ele checkpoint log` holds a record of this item's
      version number to these rules. A category comes only from a fixed list
      with `other`, drawn from the log's commonest categories and from the
      named hunts in checkpoint's reviewer files, which review launches too. A
      finding at the gate stage has `source: gate` and names its check in a
      `check` field, refused where it is absent, or where the manifest of the
      repository the finding names, the logged one unless it says another, and
      the binary's plan-file checks do not hold the name. A finding on a
      plan's tick or progress line says so in a `plan_line` field, `form` or
      `claim`, which the list's plan-line categories require and no other
      takes. Each verdict says how far it got: read, traced or run. A record
      of an earlier number, or of none, is an older skill's: its categories
      are mapped as old records are and nothing of these rules refused in it.
      Stats and mining map old records through a table, an old gate-stage
      finding's source becoming `gate` and its old source the check, and stats
      prints gate findings by check, `other`'s share of all findings, the form
      and claim counts, the evidence levels by source, and how many records
      since this item were taken as older. The checkpoint skill's Log step and
      `references/LOG.md`, `references/PLAN-GATE.md`, the review skill's log
      step, the spec's Log bullet, the review spec's log lines,
      `docs/improving-ele.md` and design.md's Mining say what changed
  - next: when this item ticks, propose the correction skill as a plan
    candidate, the list it waited on being there
  - as of 2026-12-23, premise check at 78c3782: record version 3 was current
    (`internal/checkpoint` `skipVersion`); `findingProblems` took no version,
    checked category for kebab-case and source for being non-empty, and
    refused no unknown field, so one version-2 line already carried `check`.
    No category list, `check`, `plan_line` or evidence field existed.
    `internal/mining` reads the classifier's judgments, not the log, so its
    categories and gate sources are the classifier's. `gate-run` names its
    plan check `ele plan check <path>` (`planCheckName`) while
    `references/PLAN-GATE.md` logged the bare `ele plan check`. Both blockers
    were ticked, so the `blocked:` line was dropped
  - as of 2026-12-23, read as, under auto-pilot: this item's version is 4
    (`vocabularyVersion`); the list is `internal/checkpoint` `categoryList`,
    66 names with `other`, its plan-line categories `progress-line` and
    `tick-line`, and `references/LOG.md` holds the same names, a test holding
    the two equal; the evidence field is `evidence`; "the repository the
    finding names" is a `repository` field, gate findings only; a plan check
    matches `ele plan check` with or without a path; "mining maps old records"
    is mining mapping the classifier's categories through the same table
    (`MapCategory`), an exact alias first, then ordered word rules, and a
    gate finding's source to `gate`, keeping no check, since no mining table
    prints one; "since this item" is since the window's first version-4 record,
    no date in the binary marking this item; the evidence table counts
    version-4 records only, older ones carrying none
  - as of 2026-12-23: the unmapped share of the existing log's findings, by
    a clone build of `ele checkpoint stats --since 2026-10-01` over a copy of
    the log: 6,243 of 28,923 findings (21%) map to `other`
  - asserted in the log-vocabulary commit, at `internal/checkpoint`
    (`TestProblemsHoldsARecordOfThisVersionToTheList`,
    `TestProblemsTakesAnOlderRecordsFreeCategoryAndThisVersionsListedOne`,
    `TestGateProblemsHoldsAGateCheckToItsRepositorysManifestOrThePlanCheck`,
    `TestMapCategoryNamesEveryOldCategoryOnTheList`,
    `TestLogReferenceListsEveryCategoryTheBinaryHolds`,
    `TestWriteStatsPrintsPlanLinesEvidenceOldGateChecksAndOlderRecords`),
    `cmd/ele`
    (`TestRunCheckpointLogStoresAPlanFileGateFindingAndRefusesACheckNoManifestHolds`,
    `TestRunCheckpointLogStoresAnOlderRecordsFreeCategory`) and
    `internal/mining`
    (`TestReportMapsTheClassifiersCategoriesAndGateSourcesOntoTheLogsList`):
    a version-4 record is refused for a category off the list, the list
    printed, for a gate finding with no `check`, for a `check` no manifest
    holds, for a plan-line category with no `plan_line` and for a finding
    with no evidence; an older record's free category is stored through
    `ele checkpoint log` and stats count a record of an older skill's; a plan-file gate finding is
    stored through `ele checkpoint log`; stats print the form and claim
    counts and an old gate finding under its mapped check; each test went red
    under `ele mutate`. Not observed: a real checkpoint logging version 4,
    since the installed release ele refuses it until this ships
  - done when a log call of this item's version is refused for a category off
    the list, with the list printed, for a gate finding with no `check`, for
    one with a `check` off the manifest, for a plan-line category with no
    `plan_line`, and for a finding with no evidence level; a record of an
    earlier version with a free-text category is stored and counted as older;
    a plan-file gate finding is stored; stats over a fixture prints the form
    and claim counts and an old gate finding under its mapped check; a test
    for each has gone red once; and the unmapped share of the existing log's
    findings is written under this item
- [x] mutate-command: first, a dated line under this item on how many tool
      calls a mutation costs today, from one week of transcripts. Then `ele
      mutate --file <path> --old <text> --new <text> --expect <test> [--test
      <path>]... -- <test command>`, and `--batch <path>` for many. It holds a
      per-repository lock for the life of the call, one the system releases
      when the process ends, and refuses where another call holds it. Once per
      call or batch it runs the command unmutated, under a time limit with its
      output captured to a file, and refuses where that is not green. Then,
      per mutation, it writes the original bytes to a journal, then the
      mutation; runs the command the same way; restores the bytes and clears
      the journal; and prints one of: red, with the failing line that names
      the expected test, found by the patterns of the runners it knows; green;
      other, where only another test failed; or inconclusive, saying which of
      a build failure, a time-out, a failure it cannot read, or an anchor that
      does not occur exactly once, a mutation it never writes. With this
      session's run open in the file's repository, its last freeze under two
      hours old, it adds the result to that run's counts, counting an
      unmatched anchor as inconclusive, as the log does today; the counts
      outlast the record as the start time does and are cleared by the log or
      by a freeze that starts a run. With none it says the result is not
      counted, so a mutation before the checkpoint still does not count. The
      journal is per repository. One left with no lock held, by a killed run,
      makes the next `ele mutate` restore the file where it still holds the
      mutated bytes, clear the journal where it holds its original bytes, and
      refuse where it holds neither, naming the journal and `ele mutate
      --discard`, which clears it; `ele checkpoint freeze` refuses in
      any session while a journal is there or a call holds the lock. A batch
      longer than the Bash tool's limit runs in the background. `ele
      checkpoint log` takes the `mutations` counts of a record of this item's
      version number from every run of this session whose counts are not yet
      cleared, summed, no longer refusing one without the field, and refuses
      counts the session sends, except a count of mutations made by hand,
      which the log keeps apart; an older skill's own counts are kept as
      written. The checkpoint skill's Verify and Log steps,
      `references/LOG.md`, `docs/checkpoint-and-ticket-audit.md`,
      `docs/commands.md`, `ele mutate --help` and the spec, its sentence on
      which commands the skills run included, say so
  - done when a batch of six mutations prints, in turn, inconclusive for an
    anchor that occurs twice, inconclusive for one that does not compile,
    inconclusive for one whose test exceeds the limit, red, green, and other
    for one only another test catches, and leaves every file byte-identical; a
    command red before any mutation is refused; a second call, and a freeze,
    during a running one are each refused and the first still prints its true
    result; a run killed mid-test leaves a journal the next call restores
    from, a freeze refuses on, and a call refuses on where the file was edited
    since, until `--discard`; a logged line of this version carries the run's
    counts, those of a second repository's run included, with no `mutations`
    field sent; tests for the restore, each refusal, the lock, the build
    failure, the other-test failure and the journal have each gone red once;
    and the tool calls per mutation after are written beside the figure before
  - as of 2026-12-17, the figure before, over 2026-12-10 to before 2026-12-17
    (UTC), every profile: 457 main-thread tool calls in the session index
    matched mutation work, against 3,615 mutations logged by 212 checkpoints
    that ran any, of 374 logged: 2.2 calls a checkpoint that mutated, 0.13 a
    mutation, the median such checkpoint logging 11. A floor: a mutation made
    with the Edit tool and run by a plain test command matches no pattern. By
    a SQL count over a copy of the index, `entries` of kind `tool`, `subagent`
    0, in the range, leaving out AskUserQuestion, TodoWrite, `wait` and `ele
    checkpoint log` calls, whose text holds `mutat`, `run.py`, `-overlay`,
    `.orig` or `mut.bak`; the mutations by jq over the log's `mutations.run`
  - as of 2026-12-17, premise check at 9582073: the item's code claims hold.
    `internal/checkpoint` `Problems` refused a checkpoint record without
    `mutations`; `Record` ends the run and keeps `.started`, which `Append`
    clears; `openRun` is where a freeze starts a run; `internal/atomicfile`
    `TryLock` is a flock released when the process ends; no Go code read a
    test runner's output or ran a command under a time limit, and
    `checkpoint` `runCheck` sets no process group, so it was not reused. No
    record version existed, and log-vocabulary, not blocking this item, needs
    the same mechanism, so this item builds it as the Decisions describe.
    Not anticipated: `ele checkpoint stats` drops a checkpoint line without
    `mutations.run` (`checkpoint` `parseCounts`); the spec's subcommand list
    lacked `ci` and `gate-run`
  - as of 2026-12-17, read as, under auto-pilot: "this item's version number"
    is `version` 1 (`checkpoint` `recordVersion`); every result counts in
    `run`, a red in `failed`, an inconclusive in `inconclusive`, green and
    other in `run` alone, as LOG.md counted a green before; the hand count is
    `hand_mutations`, the same three counts; a line always carries
    `mutations`, zeros where no run holds counts, so stats keep it; an older
    skill's record without the field also takes the runs' counts; `close`
    leaves counts for the next starting freeze to clear; the repository is
    `--file`'s, one a call; a batch is JSON lines; the time limit is
    `--timeout`, 10 minutes by default; `ele mutate` stays work to the Stop
    gate, since it writes the repository's files
  - as of 2026-12-17, read as, under auto-pilot: a journal over a file holding
    its original bytes, as a kill between the journal and the mutation leaves
    it, is cleared with a line saying so, neither restored nor refused, since
    refusing it would hold every later call until `--discard`
  - as of 2026-12-17, after: this item's own checkpoint made 57 mutations in
    15 main-thread tool calls over five rounds, 8 writing or editing batch
    files and 7 running or reading `ele mutate`, so 0.26 calls per mutation
    against the 0.13 before and 15 calls against the 2.2 per mutating
    checkpoint before: higher on both. The before figure is a floor,
    counting only calls whose text named mutation work, and its median
    checkpoint made 11 mutations; a round needs a batch file and a run
    whatever its size, and rounds here took more, a batch file for each of
    two test commands and reads of the output
  - asserted in the mutate-command commit, at `cmd/ele`
    (`TestRunMutateRefusesACallItCannotRead`) and `internal/checkpoint` (the
    `TestMutate`, `TestDiscardJournal`, `TestClassify` and log `TestProblems`
    and `TestAppend` tests): the six-mutation batch prints inconclusive three
    times, red, green, other, in order, every byte restored; a red and a
    past-limit unmutated run are refused; a second call and a freeze are
    refused while one runs, which still prints its red; a SIGKILLed run's
    journal is restored, refused by a freeze, and refused over an edited file
    until `--discard`; a logged version-1 line carries both repositories'
    counts with no `mutations` sent. Each new or changed test went red under
    the clone's `ele mutate`, 57 mutations; `task check FORCE=1` and
    `task audit` green through `ele checkpoint gate-run`
- [x] freeze-copies: a freeze that starts a run, by `--start` or after the
      two-hour lapse, replaces any earlier copies with copies of what it froze,
      kept per session and repository beside the run's markers, outlasting a
      record as `.started` and `.mutations` do, removed by `ele checkpoint log`
      or `close` and swept with them, with the fingerprint of that freeze. A
      later freeze in the same run also writes a fixes-only diff against them,
      over the paths of both freezes so that a path a fix returned to HEAD or
      deleted still shows, and the re-reviewer is given it in place of the two
      whole diffs. A rework, a change asked for after the report, is a new
      checkpoint whose delta reviews only what moved since the record. Branch
      scope, a capped freeze and a file outside git keep no copies and the two
      whole diffs. The log gains whether the checkpoint was a rework, which
      checks each re-gate reran, by their manifest names, and which reviewer
      files the re-review read, and stats prints them, runs with a rework apart.
      The skill's Scope, Re-review and Log steps, `references/DELTA.md`,
      `references/LOG.md`, the spec's run and record bullets,
      `docs/checkpoint-and-ticket-audit.md`, `docs/commands.md` and `ele
      checkpoint freeze --help` say so
  - done when a test freezes, edits one path and freezes again, and the
    fixes-only diff holds that edit alone; a test returns a frozen path to
    HEAD and the diff shows its removal; a test starts a new run over the same
    paths and gets a whole diff; a branch-scope freeze writes no copies; a
    logged line with a rework and a re-gate is stored and printed by stats;
    each has gone red once; and a real checkpoint with a fix gives its
    re-reviewer that diff, its transcript showing a Read of each reviewer file
    that applied
  - as of 2026-12-18, premise check at f1d34f2: all three blockers are
    ticked. A run's markers are `internal/checkpoint` `RunFile`s per
    repository and session (`.started`, `.frozen`, `.state`, `.open`,
    `.mutations`); `Record`'s `endRun` removes `.frozen`, `.open` and
    `.state`, so the only per-run fingerprint, `.state`, is gone by the time
    `ele checkpoint log` runs, and log-faults and mutate-credit need the
    copies and fingerprint to outlast a record as `.started` and `.mutations`
    do, and `sweepStale` to know their suffix. `freezeDelta` diffs against
    the repository's record, which `carryReviewed` may fill from another
    session, not against this run's first freeze. `Freeze` refuses a path
    with no change, so the fixes-only diff takes the first freeze's paths
    from the stored copies, not its arguments. Branch scope is the `against
    == "HEAD"` test in `Freeze`; a capped freeze is `State.Capped`, which
    only labels the summary; a file outside git has no code, the skill never
    freezes one. `Problems` allows any unknown log field, so the new fields
    need rules. `GateRun` writes `== round:` lines into `regate.log`, which a
    full rerun deletes. The skill has no rework rule yet. The seeded eval
    `checkpoint-seeded-rereview-cd`'s grader `passes-inputs` requires both
    whole diffs in the re-reviewer's prompt
  - ruled by the user, 2026-12-18: a rework's freeze passes `--rework`,
    which writes the fixes-only diff against the stored copies and then
    replaces them and the fingerprint, keeping the run's clock and mutations,
    and refuses with `--start` or with no open run; a plain later freeze
    writes the fixes-only diff and replaces nothing. `passes-inputs` changes
    in this item to require the fixes-only diff
  - ruled by the user, 2026-12-19, superseding the `--rework` ruling above: the
    checkpoint's review found the skill records and logs in the turn it
    reports, so no run is open when a rework is asked and `--rework` could
    never run. `--rework` is dropped; a rework is a new `--start` checkpoint
    whose delta diffs against the bytes the record reviewed, logged with
    `rework` true
  - as of 2026-12-19: built: copies kept per run, the fixes-only diff,
    `rework`, `regate` and `rereview_files` in the log at version 2, stats,
    docs, spec, skill and the `passes-inputs` grader; 16 mutations of the new
    tests went red in a checkpoint run. Not observed: a real checkpoint whose
    re-reviewer reads the fixes diff, since that checkpoint's run lapsed while
    a ruling waited and its re-review got both whole diffs
  - asserted at 148dbb6, and observed in the scope-command checkpoint on the
    clone build of it: `internal/checkpoint` tests freeze, edit one path and
    freeze again for a fixes-only diff of that edit, return a frozen path to
    HEAD and see its removal, start a new run for a whole diff, keep no copies
    for a branch freeze, and store a rework and re-gate line that stats
    prints, each having gone red under `ele mutate`. That checkpoint's §8
    freeze wrote `checkpoint-claude-ephant.fixes.diff`, 10 paths moved, its
    re-review prompt named it, and the re-reviewer's transcript Reads it and
    bugs.md, conventions-prose.md and spec.md
- [x] mutate-credit: a mutation `ele mutate` recorded as red, with its
      `--test` files, is credited in a later checkpoint of the same session
      while those files and the mutated file hash as they did then; one given
      no `--test` file, and one not red, is never credited. The credits live
      per session and repository beside the run's markers, outlasting a
      record, a log and the next run's start, and swept with them. The
      skill's "in this run" rule, `references/LOG.md`, the spec,
      `docs/checkpoint-and-ticket-audit.md`, `docs/commands.md` and `ele
      mutate --help` say when a red is carried and when it reruns
  - done when a test records a red, changes neither file and sees it credited
    after a record; changes the test file, then the mutated file, and sees it
    rerun each time; records one with no `--test` file and sees it rerun; each
    having gone red once; a bun test mutation that turns its named test red
    is read as red; and the log's mutation counts say how many were credited
  - as of 2026-12-18, from gate-sessions' checkpoint: `ele mutate` reads only
    go test output, so a bun test mutation (`bun test ./omp`) that turned its
    test red printed `inconclusive: a failure it cannot read (exit 1)` though
    its log showed `(fail)` on the named test; omp extension mutations are
    read by hand and not counted red
  - as of 2026-12-19, premise check at 49cb13d: `checkpoint` `failures` reads
    go, vitest, `[×✗✕]`, jest, pytest and cargo lines, not go alone; no
    pattern reads bun's `(fail) <describe> > <test> [0.50ms]`, and `duration`
    strips `(…ms)` and bare `…ms` but not `[…ms]` (bun's format not checked).
    `omp/ele.test.ts` is the bun suite to try it on
  - as of 2026-12-19: `--test` lands in `checkpoint` `Mutation.Tests`, read by
    nothing; `mutationRoot` neither checks the paths nor makes them absolute.
    No credit code exists. `checkpoint` `mutate` reads `original` and
    `restore` writes it back, so `sha1Hex(original)` is the mutated file's
    hash after the call; the planning review's "hashes a test file it is never
    told about" is answered by mutate-command's `--test`
  - as of 2026-12-19: `Record` ends `.frozen`, `.open` and `.state` only, but
    `Append` deletes the session's `.mutations`, `.started` and copies, and a
    starting `openRun` deletes `.mutations`, so a credits file must outlast
    `Append`, `openRun`, `Close` and `Record`. `sweepStale` matches by
    `filepath.Ext` against a fixed list, so it takes a one-dot suffix added
    there
  - as of 2026-12-19: no `credited` count exists in `mutationCounts`,
    `mutationCountProblems`, `parseCounts` or stats' Mutations line. Built
    without a `recordVersion` bump: `log` writes `credited` from ele mutate's
    counts and refuses a sent `mutations`, so no rule on the sent record moved.
    `plugin/skills/checkpoint/SKILL.md`'s "Every review runs fresh: no pass is
    credited from earlier in the session" also needs the carve-out; the spec
    with the `ele mutate` bullet is `checkpoint-and-ticket-audit.md`
  - as of 2026-12-19, ruled by the user: only a red counted in an open run is
    recorded for credit, as a red outside one prints `not counted`; a call or
    batch whose every mutation is credited skips the unmutated run
  - asserted in the mutate-credit commit: `internal/checkpoint`
    `TestMutateCreditsARedUntilItsTestFileOrMutatedFileChanges` records a red
    in an open run, then record, log and a new run, and the same call prints
    `credited`, runs no unmutated run and logs `credited` 1; a test file edit,
    then a mutated file edit, each rerun it.
    `TestMutateNeverCreditsARedWithNoTestFileOrOutsideAnOpenRun` reruns a red
    with no `--test`, one made outside an open run, and a green, and runs the
    unmutated run for a batch only partly credited. 16 `ele mutate` mutations
    of these tests, the bun classify cases and the sweep, record and stats
    lines all went red. A live clone-build `ele mutate` over `bun test ./omp`
    read `(fail) ele's omp extension > a resumed session only syncs` as red,
    and its repeats, one in a later run, printed `credited` with an empty test
    log. The gate green before the fixes, and its re-gate after
- [x] log-faults: the log's known faults. A checkpoint logged `rereview:
      skipped` whose bytes at the record differ from the last freeze a review
      was given is refused, from the paths the run's last freeze found moved
      since the reviewed freeze, kept beside freeze-copies' copies, in a
      record of this item's version number; a duration logged as 0 after a
      re-review is first reproduced, then fixed, or written here as not
      reproduced; and an empty `also_raised_by` is read as absent and no
      longer refused, as mutate-command has already done for a record without
      a `mutations` field. The checkpoint skill's Log step,
      `references/LOG.md` and the spec's Log bullet say what changed
  - done when a test for each fault fixed, the loosened refusal included, has
    gone red once; a rework with no later fix logs `rereview: skipped` and is
    stored; and each fault not fixed has its reason written here
  - as of 2026-12-19, premise check at f7c7120: the fingerprint freeze-copies
    keeps (`internal/checkpoint` `runCopies.Fingerprint`, read by no code) is
    the whole tree's `WriteState` at the run's opening freeze, so another
    session's edit or a commit moves it with no reviewed path changed; it
    cannot carry this check. `Record` already refuses a frozen path moved
    since the last freeze, so the fault is only a fix frozen again after the
    review, whose freeze overwrites the `.hash` §8 compares. Nothing records
    which freeze a reviewer was given; the run's opening freeze is the one.
    `findingProblems` refused `[]` on every version; mutate-command's loosening
    for a missing `mutations` was likewise ungated, a looser rule dodging
    nothing. Record version 2 was current
  - as of 2026-12-19: built in place of the fingerprint: each later freeze
    keeps the paths `writeFixes` found moved since the reviewed freeze as
    `moved` in the run's copies directory, removed when nothing moved and
    replaced with the copies by a freeze starting a run; `RunProblems`, called
    by `ele checkpoint log` after `Problems`, refuses `rereview: skipped` at
    version 3 (`skipVersion`) while that list holds a path. Blind spot: a
    freeze past the two-hour open window starts a new run whose copies no
    reviewer saw, so a fix frozen that late goes unrefused; a branch or capped
    freeze keeps no copies and goes unchecked; in a checkpoint over two
    repositories only the logged root's run is read. An empty `also_raised_by`
    is accepted on every version
  - as of 2026-12-19, duration 0 not reproduced, so not fixed: no re-review
    path sets it. `Append` writes `duration` only from a parseable `.started`,
    which only a freeze starting a run writes, a later freeze keeping it, so
    0 needs that freeze in the same second as the log line, the chained
    freeze and log the skill already bans; a lapse restart gives a short
    duration, not 0. The log holds 13 lines with `duration` 0, 9 from before
    that ban and 4 after (2026-12-01 twice, 12-04, 12-13), 2 of them
    `skipped`; none carries `session`, so none joins to a transcript, and
    the code read explains none of the 4 short of a chained freeze and log,
    which the skill bans, or clock skew, neither observed. No reproduction
    was run
  - asserted in the log-faults commit: `internal/checkpoint` and `cmd/ele`
    tests: an empty `also_raised_by` is accepted; over real freezes and
    `ele checkpoint log`, at version 3 a skipped re-review is refused once a
    later freeze moved a path since the reviewed one (exit 2, nothing
    stored), not at version 2 or for `ran`, and is cleared by an undone fix or
    a restarted run, each going red under `ele mutate` (7 of 7); a rework with
    no later fix logs `skipped` and is stored. Duration 0 written as not
    reproduced, a ruling the user accepted. Not observed: a real checkpoint
    logging version 3, since the installed release ele refuses it until this
    ships
- [x] scope-command: `ele checkpoint scope <root> [--base <commit>]` runs the
      coverage check and prints the change list with untracked files marked, the
      staged-differently and rename lists, and the diff's size, against `--base`
      where given as the freeze takes it, refusing unmerged paths; on a clean
      tree it prints the commits ahead of the upstream. The skill's Scope runs
      it again after the formatter, in place of its second status read, and the
      freeze stays its own call over the paths the session keeps. The skill's
      Scope keeps what needs judgement; `eleNotWork`, the spec,
      `docs/commands.md` and `ele checkpoint scope --help` say so
  - done when a test over a tree with a rename, an untracked directory and a
    path staged differently prints all three lists, a tree mid-merge is
    refused, each having gone red once, and a real checkpoint's Scope makes no
    git call
  - as of 2026-12-19, premise check at 148dbb6: no `scope` subcommand exists.
    The coverage check is `cmd/ele` `checkpointCheck` over `internal/checkpoint`
    `Reviewed`. Reusable: `dirtyPaths` (tracked plus untracked, untracked
    expanded but not marked), `renamedPaths` (HEAD fixed), `measure` (sized
    only inside `Freeze`), `diffBase`, `git`. New: a staged-differently
    comparison and an unmerged refusal; no porcelain or `--cached` read exists
    in `internal/checkpoint`. `eleNotWork`'s checkpoint list takes `scope`
    between `regate` and `stats`; the subcommand map, `main.go` synopsis,
    `help.go` overview and purpose, and `docs/commands.md`'s fence and Used by
    row follow, `TestCommandsDocHoldsEveryUsageLine` holding the fence. Skill
    text naming §1's status: §9 and two Errors rows. `references/BRANCH.md`
    swaps in `git diff <base> --name-status -M`, and the unpushed-commits
    offer names no command: both are git calls `<root>` alone leaves. Nothing
    counts a checkpoint's git calls; the session index's `tool` entries
    between the skill call and the `--start` freeze can count them
  - asserted in the scope-command commit: `internal/checkpoint`
    `TestReadScope` tests over a committed fixture: a rename, an untracked
    directory and a path staged differently print all three lists; a tree
    mid-merge is refused; also a base that is not a commit, a rename in the
    working tree with an intent-to-add path, a staged copy whose working copy
    is back at HEAD, ele's data directory left off, and the commits ahead on a
    clean tree. `cmd/ele`
    `TestRunCheckpointScopePrintsTheCoverageLineOnlyAgainstHEAD` holds the
    coverage line. Each went red under `ele mutate`. This checkpoint's Scope
    ran `ele checkpoint scope` from a build of the change, then the freeze,
    and made no git call
- [x] regate-command: `ele checkpoint regate <root> <scratchpad>` prints the
      `gate-run` call to make, with `--only` and each check's packages where
      the manifest has a per-package form, without it where the gate must run
      whole, which replaces both logs as a full rerun does today and repeats
      the `--reads` the gate started with, and with `--plan` for each plan
      file edited since the mark. It names the manifest's checks that read a
      file edited since the last round's start mark or gone from the path list
      kept at it: by Go's package graph, by a search of test sources for other
      files, and by what the manifest says each check reads. A comment-only
      edit, judged for Go and for the languages whose comments the binary
      reads and treated as a code edit elsewhere, gets the checks over its
      text and the tests naming it; a directive comment its tool's checks, and
      the tests too where a compiler or test runner reads it; any other Go
      edit the whole of a check a coverage threshold makes run whole; a
      tracked file no reader is found for, and one whose readers it cannot
      bound, the full gate; and each check gate-run recorded the gate as due
      to run, and its logs hold no result for, is added.
      `references/REGATE.md` keeps only what stays judgement; `eleNotWork`,
      the spec's regate bullet, `docs/commands.md` and `ele checkpoint regate
      --help` say so
  - done when a test edits one Go file and one Markdown file a test reads and
    gets exactly their two checks, the Go one by its package; a Markdown file
    only a lint reads gets that lint alone; a file a test reads through a glob
    gets that test or the full gate; a comment-only edit gets the lint and
    format checks and no compiling test; a `//go:build` edit gets its
    package's tests; an edit to `go.mod` gets the full gate; a deleted file
    gets its readers; a plan file edited since the mark gets `--plan`; a gate
    started with `--reads` adds no check it was not to run; a second round
    lists only what was edited since the first; each having gone red once
  - as of 2026-12-18, premise check at 112e15e: the blocker ci-manifest is
    ticked. `internal/checkpoint` `Check` holds `Reads`, `WholeTree`,
    `Coverage` and `PerPackage`, and `GateRun` writes `gate.start` or
    `regate.start` as a `roundMark` of `Checks`, `Head` and `Paths` before any
    check runs, each check's result a `== <name> exit <n>` line. Two premises
    do not hold: `roundMark` keeps no `--reads`, so gate-run has to store
    them for regate to repeat; and the binary has no Go package graph, no
    comment lexer beyond `Density`'s `isComment` line prefixes, no directive
    list and no search of test sources, so "the languages whose comments the
    binary reads" is empty today and all four are new. `roundMark` drops
    `State.Capped`. No Go code knows a plan file by path; the skill's rule is
    a file under `.documentation/plans/`. This repository's stored manifest
    keeps `test` and `lint` as whole-tree checks, so `Check.ReadsAny` takes no
    path for either: a Go edit reaches `test` through its per-package form and
    the package graph, not through reads
  - asserted in the regate-command commit: each done-when clause is an
    `internal/checkpoint` `TestRegate` test over a committed Go module fixture
    run through `GateRun` then `PlanRegate`: a Go edit and a Markdown file a
    test reads get exactly `integration=./c` and `unit=./a,./b`; a lint-only
    Markdown file that lint alone; a glob `test=./c`; a comment-only edit
    `gofmt` and `staticcheck` only; a `//go:build` edit `test=./a,./b`;
    `go.mod` the full gate; a deleted file its reader; an edited plan
    `--plan`; a `--reads` gate no check it was not to run; a second round
    only the file edited since the first. A restored mutation, an example's
    output line, a cut-short round, a deleted plan, a coverage threshold,
    HEAD moved, a lone due plan check, a path joined from parts or relative
    to the test's package, and a dependent inside another check's reads have
    tests too, and `cmd/ele`
    `TestRunCheckpointRegatePrintsTheRerunRoundForAPlanFileEditedSinceTheGate`
    holds the printed call. Each went red under `ele mutate`. On this
    repository, regate's own printed round reran six checks, `test` over six
    packages and `test-omp` not called, and ended `gate exit 0`
- [x] commits-command: `ele checkpoint commits <root> --subject <subject>
      [--split <glob>=<subject>...]` prints the `add` and `commit` commands
      over the paths the run's last freeze named, never a dirty path off it,
      each path in exactly one commit and a rename by both names, the subjects
      being the session's: a path no split's glob takes goes to the
      `--subject` commit. It refuses a split whose glob takes no path, or a
      path another split took, and prints nothing in a run tab, where `ele run
      commit` commits. The skill's Commit message step, `eleNotWork`, the
      spec, `docs/commands.md` and `ele checkpoint commits --help` say so
  - done when tests for a glob that takes no path, a path two splits take, a
    path no split takes, a rename and a dirty path the freeze did not name
    have each gone red once, and a real checkpoint's printed commands come
    from the command
  - as of 2026-12-19, premise check at 1c71ec7: the run's last freeze keeps
    its paths alone in the run file's `.frozen` (`internal/checkpoint`
    `openRun`), no status, rename pairing or base; `Record` and `Close`
    delete it, so the command runs before §11's record and reads nothing
    after one. Renames come from `ReadScope`'s `Renamed`, untracked paths
    from its `Untracked`; a branch freeze's committed paths are dropped by
    keeping only frozen paths still uncommitted against HEAD. Globs use
    `MatchGlob`, `*` crossing `/`
  - decided in the build, 2026-12-19: a rename stays in one commit, a split
    whose glob takes either name taking both; a freeze naming one side of a
    rename is refused; `--split` cuts at its first `=`; the `--subject`
    commit prints first, then the splits in the order given; commands are
    `git -C <root> --literal-pathspecs`, the subject always single-quoted and
    a path only where the shell needs it; a run tab is told by `tabRun`, as
    `ele run commit` tells it, since `ELE_RUN` outlives an ended run. The
    synopsis is `[--split <glob=subject>...]`, not the title's
    `<glob>=<subject>`: `cmd/ele` `TestRunAnswersHelpForEveryCommand` wants a
    flag's placeholder whole in the synopsis, as gate-run's
    `<check[=packages]>` is
  - asserted in the commits-command commit: through `checkpointCommand`,
    subtests of a glob taking no path, a path two splits take, a path no
    split takes, a staged rename and a dirty path the freeze left off each
    went red under `ele mutate`, as did a branch freeze's committed path, a
    freeze with every path committed, half a rename, a run tab and a stale
    `ELE_RUN`. This item's own checkpoint ran in a run tab, where it prints
    no command; after that checkpoint's freeze the clone build, run with
    `ELE_RUN` unset, printed an `add` and two `commit` commands, each frozen
    path in exactly one commit, and in the tab printed none
- [x] conventions-command: `ele checkpoint conventions <root> -- <path>...`
      prints the user's global instructions file and the files it imports,
      each `CLAUDE.md` and `AGENTS.md` from the root down to each path's
      directory, and the linter, formatter and `.editorconfig` files it knows
      by name. What those files point to in prose stays the skill's to follow.
      The skill's Gather step, `eleNotWork`, the spec's bullet on the brief's
      convention files, `docs/checkpoint-and-ticket-audit.md`,
      `docs/commands.md` and `ele checkpoint conventions --help` say so
  - done when a test with a changed file under a directory holding its own
    `CLAUDE.md`, and a global file importing another, prints all four files,
    having gone red once
  - as of 2026-12-18: the skill gathered these paths by hand from prose; no Go
    code resolved the global file or parsed `@` imports. Claude Code's import
    rules, from its memory docs page that day: `@path` outside code spans and
    fences, relative to the importing file, `~/` taken, four hops deep. The
    walk takes each directory between the root and the path's, which the old
    prose ("any in a directory containing a changed file") left out. The lint
    names are `internal/checkpoint` `lintNames`, now also part of regate's
    `unboundedNames`. Imports are followed in every `CLAUDE.md` and
    `AGENTS.md`, not the global file alone, since Claude Code loads them so.
    Under omp the skill adds the agent folder's `AGENTS.md` by hand, the
    binary resolving Claude Code's file only
  - as of 2026-12-18: `plugin/skills/checkpoint/SKILL.md` is 496 lines at
    9fd3b4b, 490 with this item
  - asserted in the conventions-command commit: through `checkpointCommand`,
    a changed `pkg/a.go` under a `pkg/CLAUDE.md`, with `CLAUDE_CONFIG_DIR`'s
    `CLAUDE.md` importing `services.md`, prints those two, the root's
    `CLAUDE.md` and `pkg/CLAUDE.md`; the test went red with the global file
    dropped and with the directory walk dropped, and each of the five
    `internal/checkpoint` `Conventions` tests went red under its own mutation;
    the full CI gate ran green
- [x] eval-after: on the user's word, the seeded suite is run again once the
      new reviewer agent and the fixes-only re-review are in, and its verdicts
      written beside eval-seeded's
  - done when both sets of verdicts sit side by side under this item, each
    first-review case's record shows `ele:session-reviewer` launched and the
    re-review case's the fixes-only diff given, and a defect caught before and
    missed after has gone to the user
  - asserted in the eval-after commit: on the user's word, the seeded suite
    ran in the user's shell at b0b7c16, after session-reviewer and
    freeze-copies; 18 runs, every grader passing in every run (54 of 54),
    each defect caught at three of three and the clean case naming none at
    three of three, as at 489a798; each first-review run's trace records one
    `ele:session-reviewer` launch, and each `rereview-cd` run's the fixes-only
    diff given; no defect caught before is missed after
  - as of 2026-12-19 (Claude Code 2.1.352), on the user's word, the suite
    ran in the user's shell with `task eval -- ./plugin --case
    'checkpoint-seeded-*' --keep-temp --json <file>` at b0b7c16, after
    session-reviewer and freeze-copies: 18 runs, $6.53 in all ($0.30 to $0.46
    a run), 973 s, no run errored. Before is eval-seeded's run at 489a798,
    after is this one, each case's catch rate, before then after:
    - `pipe-status`, `empty-input`, `unquoted-path` (full-mode Bugs
      reviewer): general agent at effort high, then `ele:session-reviewer`;
      3 of 3, then 3 of 3 each
    - `small-off-by-one` (small-mode reviewer): general agent at effort high,
      then `ele:session-reviewer`; 3 of 3, then 3 of 3
    - `clean`: general agent at effort high, then `ele:session-reviewer`;
      names none 3 of 3, then 3 of 3
    - `rereview-cd`: `ele:checkpoint-reviewer` given both whole frozen diffs,
      then given the fixes-only diff; 3 of 3, then 3 of 3
  - as of 2026-12-19: every grader passed in every run, 54 of 54 as before.
    Each kept trace of the 15 first-review runs records one
    `ele:session-reviewer` launch with no `effort`, every model call on
    claude-opus-5-5; each of the 3 `rereview-cd` traces records one
    `ele:checkpoint-reviewer` launch whose prompt names
    `second/checkpoint-prune.fixes.diff`, the re-reviewer on
    claude-sonnet-5-5. All 18 replies read: each planted defect is named as a
    finding, and the clean case's replies name none. No defect caught before
    is missed after, so none goes to the user. In 12 of the 18 runs the
    reviewer ran `cd` in a scratch probe under `$TMPDIR`, against the no-`cd`
    rule both agent files carry: every `pipe-status`, `rereview-cd`,
    `small-off-by-one` and `unquoted-path` run, `ele:session-reviewer` and
    `ele:checkpoint-reviewer` alike
- [ ] cost-after: checkpoint-baseline's measures are taken again by its
      commands over the 14 days after the release carrying the last of this
      item's blockers, and written beside the baseline, joined with `--join
      time` as the baseline was and by session beside it, runs that held a
      rework apart, with audit-agents' count again as a rate, `other`'s share
      of the findings logged since log-vocabulary, how many records were taken
      as an older skill's, the evidence levels of open bugs findings, a
      verdict on each of the four requirements, requirement 1's from what
      launch-record wrote as missing, and what moved for a reason outside this
      plan, hint-decision's rulings included. A requirement not met goes to
      the user, as the Decisions say, and the question of a proof subagent is
      put again with the evidence levels
  - blocked: the release carrying log-vocabulary
  - next: when the release carrying log-vocabulary ships, replace the
    `blocked:` line with `after:` 14 days past its date
  - as of 2026-12-23: log-vocabulary, the last blocker, ticked in afddb6b,
    which no release carries: the installed ele is v1.9.0, released before
    it and refusing its version-4 log records. The window has not opened, so
    nothing was measured, and the item's claims about code were not
    re-derived: that waits for the pickup after the window closes
  - ruled by the user, 2026-12-18: `edit_checks` has been on for the personal
    owner since 2026-12-18, so sessions in the window may carry edit-check
    hints; it is named among the reasons outside this plan for what moved,
    and those sessions stay in
  - done when both sets of measures sit side by side under this item, each
    requirement has a verdict, and each one not met has the user's ruling
    written here
- [x] clear-hint: checkpoint, once its commit lands above `compact_hint_at`,
      proposes `/clear`, with `/ele:handoff` only where no plan progress line
      covers what comes next; the checkpoint skill, the
      `.documentation/specs/checkpoint-and-ticket-audit.md` Checkpoint
      section's Plans bullet, `docs/checkpoint-and-ticket-audit.md`, the
      `.documentation/specs/design.md` Session handoff section and
      `docs/handoffs-and-reminders.md` "When to hand off" say so
  - done when the five texts say so, each command or setting named checked
    against `ele --help` and `ele config`, and a real checkpoint in a session
    past `compact_hint_at` proposes `/clear`, with `/ele:handoff` only where no
    progress line covers what comes next
  - as of 2026-12-19, premise check: `compact_hint_at` is `internal/config`'s
    integer option, default 150000, 0 turning the Stop hook's hint off, read
    by `cmd/ele` `compactHintAt`; `ele context --size` (`cmd/ele`
    `contextSize`) prints the running session's context, from a subagent too,
    through the same `lastContextTokens` the hook reads. None of the five
    texts names `/clear` or a handoff at a checkpoint's end, and the
    checkpoint skill names neither command nor the option
  - as of 2026-12-19: outside a run tab the checkpoint never sees its commit
    land, since §9 prints the commands for the user, so "once its commit
    lands" is worded as the report's closing line, `/clear` once committed;
    in a run tab `ele run commit` runs after §10 to §12, and a tab ticked by
    it is closed by the coordinator's `ele run wait`, so the line matters
    there mainly for a commit short of done
  - as of 2026-12-19: `.documentation/specs/design.md` Session handoff says
    `/ele:handoff` is "written when the user asks, with no proposal", which
    this item's ruling changes; the ruling also reverses an October decision
    that the Stop hook, not the checkpoint, suggests the fresh start. The
    hook's hint (`cmd/ele` `sizeHint`) speaks once per 100k band and says
    `/ele:wrap` then `/clear` after a checkpoint, `advance` clearing
    `MidTask`, so a checkpoint turn crossing a band can show both
  - as of 2026-12-19: the installed `ele` is f7c712041951, behind the clone
    (no `checkpoint commits` in its `--help`); the commands this item names,
    `ele context --size` and `ele config get compact_hint_at`, are in both
  - as of 2026-12-19: the five texts say so, and `README.md`,
    `docs/data-and-privacy.md`, the `.documentation/specs/design.md` Options
    bullet and `internal/config`'s `compact_hint_at` description name the
    checkpoint's proposal too; `ele context --size` and `compact_hint_at`
    checked against `ele context --help` and `ele config` in the installed
    and the clone build. Not yet seen in a real checkpoint: this session's
    checkpoint ran the installed plugin, f7c712041951, whose skill lacks the
    change
  - as of 2026-12-21, premise check at ade04dd: the five texts still say so
    and no commit after df833bb changed what they say of the checkpoint's
    `/clear`, or `cmd/ele` `sizeHint`, `compactHintAt` or `contextSize`; the
    loaded plugin, af2199b, holds df833bb; `ele config get compact_hint_at`
    and `ele context --size` are in the installed `ele --help`. Only the real
    checkpoint remains
  - asserted in the clear-hint commit: a real `/ele:checkpoint` over the D16
    removal, in a session whose `ele context --size` read 125151 against
    `compact_hint_at` set to 20000, plugin at af2199b, ended its report
    proposing `/clear` with no `/ele:handoff`, its change leaving no work
    outside a plan line
- [ ] Fold each Decision through `/ele:plan-audit close
      .documentation/plans/checkpoint-cost.md`, then what this plan built and
      its out-of-scope lines as `Not doing:` into the spec, run `ele plan done
      .documentation/plans/checkpoint-cost.md`, and delete this plan

## Inbox

- 2026-12-23, from plan-review-asks' start:
  claude-ephant/plan-review-asks/loop-ask-rounds cuts review passes in
  /ele:plan new and /ele:spec, which may move the launch and token counts
  cost-after reads; if it ships inside cost-after's window, name it among the
  reasons outside this plan, unchecked whether those counts include
  plan-review launches
- 2026-12-23, from gate-done-claims' start:
  claude-ephant/gate-done-claims/claim-rules clears done-claim words that
  claim nothing, so fewer replies are blocked into a checkpoint; if it ships
  inside cost-after's window, name it among the reasons outside this plan

## Out of scope

- Edit-time checks from a hook: edit-time-checks plans them (ruled 2026-12-16,
  from the research's merged questions)
- A proof subagent for each open bugs finding: reviewers can already probe;
  the evidence level is recorded here and cost-after puts the question again
  (ruled 2026-12-16, from the research's merged questions)
- Dropping the re-review or thinning review on small diffs: not on the
  evidence so far, a confirmed blocker or defect having come from 8% of small
  re-reviews (ruled 2026-12-16, from the research)
- Stats share mode, check names printed without package paths: no effect on
  cost or exactness (ruled 2026-12-16, from the planning rounds)
- A correction skill built on the category list: to be taken up once
  log-vocabulary has landed (ruled 2026-12-16, from the research's merged
  questions)
- Freeze, record and commit taking another live session's hunks, and the Stop
  hook's session id after `/clear`: gate-sessions ruled the first out of scope
  on 2026-12-10 and owns the second (ruled 2026-12-16, from the planning
  rounds)
- Four checkpoint faults raised with the log faults: the author writing its
  own reading of a ruling into Settled, a tick claiming reds that never
  happened, how a file outside git is frozen, and plugin agents always
  launching in the background: none bears on cost or the mechanical steps
  (ruled 2026-12-16, from the plan's audit)
