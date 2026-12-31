---
kind: plan
created: 2026-12-08
spec: .documentation/specs/design.md
---

# rex-mode

## Why

Rex is a terminal whose sessions live on a Rex server and can be picked up
from Rex for iOS, so Claude Code with ele can be driven from a phone. On a
phone, typing is slow, the screen is narrow, and the user is often away from
the session. ele today asks in typed prose in several skills, prints wide
tables, diffs and long lines, and tells the user nothing when a turn ends or
a question waits. This plan makes ele usable from a phone over Rex: less
typing, output that fits a narrow screen, and the phone told when ele needs
the user.

## Requirements

1. when a session runs in Rex, Rex shows whether ele is working, waiting on
   the user or done; long output opens on the viewing device; and a short
   catch-up is one command away
2. every question an ele skill asks can be answered by picking an option,
   with no typing
3. with narrow output on, no table, code block, command or path ele prints is
   wider than a phone's portrait width
4. all of this is documented

## Context

- As of 2026-12-27: the Rex docs (superlogical.com/rex/docs) say Rex sets
  `REX_BLOCK`, `REX_SERVER`, `REX_BIN_DIR`, `BROWSER=rex-open` and, where
  safe, `TERM=xterm-rex` in its terminals; `TERM_PROGRAM` is undocumented.
  Observed 2026-12-27 in a Rex pane: `REX_BLOCK`, `REX_SERVER`, `REX_BIN_DIR`
  and `TERM_PROGRAM=rex` reach a Bash-tool command, and a Stop hook of a
  headless `claude -p` started from one; observed 2026-12-27 (Claude Code
  2.1.352): Rex's SessionStart hook of an interactive session printed the
  pane's `REX_BLOCK`. `TERM` is `xterm-256color` where the `xterm-rex` entry
  is not installed
- As of 2026-12-08: the Rex docs' Program Status Protocol (OSC 7501,
  `ESC ] 7501 ; key=value:... ST`) reports `idle`, `working`, `done`,
  `blocked` (kind `permission`, `question` or `auth`) and `error`, with
  base64 `title` and `msg`; Rex shows it on tabs, in the session picker and
  in the iOS Activity view. Push to the mobile app is documented as planned,
  not shipped
- As of 2026-12-08: no Rex documentation says which client device is viewing
  a session; the same session can be open on a Mac and a phone at once.
  Observed 2026-12-08: the viewing device takes ownership of the pane's block
  and the terminal resizes to it (iPhone portrait 48 columns, the Mac 241),
  seen in `rex events` as `block_owner_changed` and `size_changed`; the owner
  is readable through `rex block inspect`, and the block lists a `size`
  method, not called
- As of 2026-12-08: the Rex docs list iOS key-bar shortcut groups, a Compose
  Input action, Insert Photo and Insert File, and Lua `rex.ui.input` and
  `rex.ui.pick` prompts shown in every connected app's palette. Dictation,
  phone column width, and how iOS renders AskUserQuestion, ANSI colour and
  wide lines are undocumented; rex-probe observed all but dictation on the
  iPhone
- As of 2026-12-08: `rex open FILE` downloads a file to the Rex app's machine
  and opens it there (the agent guide printed by
  `rex __internal skill`). Observed 2026-12-08: it targets the block's owner,
  the viewing device, and fails unless that Rex app has Remote Control on
  (Settings, General)
- As of 2026-12-09: `rex` is on `PATH` on the user's Mac at
  `~/.local/bin/rex`, and `$REX_BIN_DIR` points under
  `~/Library/Application Support/com.superlogical.rex`; `rex skill setup`
  installs a Claude Code skill and a SessionStart hook in
  `~/.claude/settings.json`, which runs `rex __internal session-start` and
  printed `REX_BLOCK` at a session start in a Rex pane. Observed 2026-12-08:
  with no ele hook, Rex shows
  Claude Code 2.1.332 as `working`, `blocked` kind `question` and `done` (no
  `msg`), owned by the `claude` process. Whether Claude Code writes OSC 7501
  or Rex derives it: not checked
- As of 2026-12-27: plan, plan-audit (its `SKILL.md`, `references/CLOSE.md`
  and `references/CANDIDATES.md`), ticket-audit and checkpoint
  (`references/PLAN.md`, `references/RUN-TAB.md`) ask as
  `plugin/reference/asking.md` says; dev, review, remember, wrap, grill,
  spec, diagnose, pr, write-report and super-agent point at it too
- As of 2026-12-27: of the other skills, recipe puts a whole drafted
  `SKILL.md` in its question and setup puts absolute-path commands in its
  options; both stay wide (Out of scope). recall asks one question in prose
- As of 2026-12-27: review, pr and write-report put everything they show
  inside the AskUserQuestion call, their skill text giving as the reason that
  text printed before the call may not reach the user (observed on the
  iPhone by rex-probe); AskUserQuestion takes at most 4 questions a call and 2 to 4
  options a question, plus a typed Other
- As of 2026-12-27: `.documentation/specs/stop-check.md` counts an
  AskUserQuestion call as work for the notes ask, except while a checkpoint or
  a review runs, after a remember block or a proposal, and in a `/ele:grill`,
  `/ele:plan`, `/ele:plan-audit`, `/ele:spec`, `/ele:super-agent` or
  `/ele:ticket-audit` run (`cmd/ele` `planNames`), the last two until the next
  prompt
- As of 2026-12-27: the spec's Recall section gives the resume line a
  `CLAUDE_CONFIG_DIR='<profile directory>'` prefix for a profile other than
  `claude`; checkpoint and ticket-audit are specified in
  `.documentation/specs/checkpoint-and-ticket-audit.md`, review, pr and
  write-report in `review.md`, `pr.md` and `report.md` beside it
- As of 2026-12-27: no option, flag or code in `cmd/`, `internal/` or
  `plugin/` sets a width, verbosity or terse output; write-report's WhatsApp
  and Slack references already turn tables into lists
- As of 2026-12-27: `internal/config` declares every option in `Options`;
  hooks read one in-process and skills with `ele config get <key>`, which an
  older `ele` answers with nothing on stdout; `ele config set` refuses inside
  a session (`CLAUDECODE` set); a change applies at the next hook
- As of 2026-12-27: ele registers Notification (`permission_prompt`),
  PermissionRequest, PostToolBatch, PreToolUse (`Agent|Task`,
  `AskUserQuestion`, `Bash` and `Edit|MultiEdit|NotebookEdit|Write`),
  SessionEnd, SessionStart, Stop and UserPromptSubmit hooks in
  `plugin/hooks/hooks.json`; no hook reads a terminal-identifying variable,
  and only `internal/run`'s launcher reads `REX_BIN_DIR`, to start run tabs.
  `cmd/ele` `writeSessionStart` splits the start block into model-only
  `additionalContext` and a user-shown `systemMessage`; notes and plan
  summaries are single unwrapped lines. Due candidates and the review nudge
  (a4cdb86) print start-block lines too
- As of 2026-12-27: recall builds its resume line as
  `cd '<abs path>' && claude --resume <uuid>` (`cmd/ele` recall output);
  `claude --resume <uuid>` alone is about 52 columns

## Decisions

- Mode-dependent behaviour is named behaviour options, never a check for Rex:
  `narrow_output` (boolean, default false, set by the user). Skills and hooks
  ask for a behaviour, so a narrow tmux pane or another mobile terminal reuses
  them without touching a skill
  - rejected: one `rex_mode` boolean, because every hook and skill would
    branch on a Rex-specific name and the next surface reworks each of them
  - rejected: a `Surfaces` table with a `surface` option (auto, none, rex)
    presetting option defaults, because it adds a resolution layer and three
    `ByProfile` options, stretching the spec's meaning of a profile, for one
    surface
  - rejected: detecting the phone from the environment, because Rex sets the
    same variables on the Mac and the phone; the probe found the viewing
    device does show in the block's owner and width, which reopens detection
    as a question under rex-options
  - rejected: a separate Claude Code profile for the phone, because one
    session viewed from both devices runs under one profile
- `narrow_output` is switched by hand until rex-options settles detection;
  a Rex custom action in the phone's command palette, its title saying what it
  does and placed near the top of the list, makes the switch one palette
  action, because
  `ele config set` refuses inside a session. The repository ships its steps in
  `docs/rex.md`, never a Lua file, since the repository holds no Lua.
  `narrow_output` varies by owner like `colour`; the toggle sets the global
  value, so it is machine-wide, narrowing every open session at its next hook
- While narrow output is on, the start block and stop-check's user-shown line
  carry a short "narrow output on" marker, so a switch left on is seen on the
  Mac
- An AskUserQuestion call during a plan, plan-audit or ticket-audit run is
  not work for the Stop hook's notes ask, as during a checkpoint or a review:
  otherwise every planning round on the phone would end in a notes ask
- The spec states a Rex fact a decision rests on with a dated `as of`, as it
  does for Claude Code's behaviour
- Narrow output fits one width, a named constant in `cmd/ele` set from the
  probed iPhone portrait column count, its reason beside it
- Pick, don't type applies everywhere, not only under `narrow_output`: it helps
  on a desktop too and keeps one way of asking
- Long output opens on the device with `rex open` when `narrow_output` is on
  and `REX_BLOCK` is set; otherwise the file's path is printed. No third option
- The catch-up is a skill the user runs; ele prints nothing unasked
- Rex's working, waiting and done display comes from Claude Code and Rex,
  not ele; ele adds no status hook
  - rejected: an ele hook reporting status, because Rex already shows Claude
    Code (as of 2.1.332) as `working`, `blocked` kind `question` and `done`;
    the only gap, a one-line message on `done`, has no known channel: Rex's
    API sets no status, and whether an interactive session's hook can open
    `/dev/tty` is not checked
- Each behaviour item updates the spec section and the `docs/rex.md` section
  describing it in its own change, as the repository's `CLAUDE.md` asks;
  `rex-docs` adds only the setup section and the `README.md` link
- The probe runs first, and work resting on an unchecked Rex fact waits for
  it. Each negative answer is put to the user at the probe's tick, with its
  fallback: `REX_*` not reaching hooks gates `rex open` on `rex` being
  callable; OSC 7501 not deliverable from a hook moves `rex-status-hook`
  to `rex api`, or to Out of scope where that fails too; `rex open` landing
  on the Mac moves `rex-open` to Out of scope; Rex already reporting Claude
  Code's status moves `rex-status-hook` to Out of scope; `rex` not callable
  from a Bash-tool command calls it as `$REX_BIN_DIR/rex`, or moves
  `rex-open` to Out of scope; no hook event firing when Claude Code waits
  drops `blocked` and keeps `working` and `done`; nothing in the Stop input
  for a message sends `done` without one; iOS running no custom action
  leaves `rex-narrow-toggle` as documented `ele config set` steps in a
  second pane; iOS rendering AskUserQuestion badly keeps the ask items,
  which serve the desktop too, and records the limit in `docs/rex.md`. Any
  other negative answer moves the items resting on it to Out of scope on
  the user's word

## Actions

- [x] rex-probe: observe each unchecked Rex fact on this Mac and an iPhone
      running Rex for iOS: whether `REX_*` reach a hook process and a
      Bash-tool command; whether `rex` is callable from a Bash-tool command;
      whether a hook can deliver OSC 7501 to the pane (through `/dev/tty`, or
      `rex api` with `REX_BLOCK`); which hook event fires when Claude Code
      waits on the user (PreToolUse on AskUserQuestion, Notification), which
      fires once the user answers, and what a Stop hook's input carries for a
      one-line message; whether `rex skill setup`'s hook or Rex already
      reports Claude Code's status; how iOS renders AskUserQuestion, ANSI
      colour and a line wider than the screen, and whether a picker can be
      answered without the keyboard; whether text printed before an
      AskUserQuestion call in the same turn reaches the user; the phone's
      column count in portrait; where `rex open` lands when the phone is
      viewing; how iOS runs a custom action and whether its shell has
      `CLAUDECODE` unset
  - done when each question has a dated observed answer under this item, the
    `## Context` "not checked" lines it settles are rewritten, and each
    negative answer's fallback from the Decisions is approved or ruled out
  - asserted in the rex-probe commit: each sub-question has a dated answer
    under the item, observed on 2026-12-08 in a Rex pane on this Mac and Rex
    for iOS 1.0.1: env and `rex` from a Bash-tool command, Rex's status
    records and owner and size events through `rex events`, `rex open`
    targeting the owner, a headless Stop hook's input and env, an `init.lua`
    action's env, and the user's iPhone readings; interactive-hook env and
    `/dev/tty` and the OSC mechanism marked not checked, the hook-event
    questions moot; Context's not-checked Rex lines rewritten; each fallback
    ruled
  - as of 2026-12-08, premise check: ele hooks PreToolUse (`Agent|Task`),
    SessionEnd, SessionStart, Stop and UserPromptSubmit
    (`plugin/hooks/hooks.json`), none on Notification or AskUserQuestion, and
    reads no `REX_*`, `TERM` or `TERM_PROGRAM`; its Stop hooks decode no
    last-message field (`cmd/ele` `stopCheck`, `hookInput`), the gate taking
    the turn's text from the transcript (`internal/checkpoint` `lastTurn`,
    `finalText`); the plan's Context lines on options, `ele config set` and
    `writeSessionStart` still hold
  - as of 2026-12-08: `rex` exists at
    `/Applications/Rex.app/Contents/Helpers/Rex Server.rex/Contents/MacOS/rex`;
    `~/.claude/settings.json` holds one Rex hook, SessionStart running
    `rex __internal session-start --agent claude` with errors swallowed, and
    none on another event; iTerm2's `cc-status` hooks most events
  - as of 2026-12-08: a Bash-tool command in a Rex pane sees `REX_BLOCK`,
    `REX_SERVER`, `REX_BIN_DIR`, `TERM_PROGRAM=rex` and
    `TERM=xterm-256color`, not the documented `xterm-rex`
    (`rex terminfo status`: the `xterm-rex` entry is not installed here)
  - as of 2026-12-08, observed: `rex` is not on `PATH` in a Bash-tool
    command, but `$REX_BIN_DIR/rex` runs; `/dev/tty` cannot be opened from a
    Bash-tool command (no controlling terminal); Rex's API offers no method
    that sets a program status, only `program_status` to read it, so OSC 7501
    must reach the pane's terminal output
  - as of 2026-12-08, observed (Claude Code 2.1.332): with no ele hook, Rex
    shows Claude Code `working` with the current tool's description as
    `msg`, `blocked` kind `question` while an AskUserQuestion waits, `working`
    again once it is answered (`rex events` `program_status_changed`, owner
    the `claude` process); whether Claude Code writes OSC 7501 or Rex derives
    it, and whether Rex's SessionStart hook runs at all, not checked
  - as of 2026-12-08, observed: the device viewing a pane takes ownership of
    its block (`block_owner_changed`, reason `take`) and the terminal resizes
    to it: iPhone portrait 48 columns by 44 rows, the Mac 241 by 70
    (`size_changed`); the block's owner is readable through
    `rex block inspect`
  - as of 2026-12-08, observed: `rex open` targets the block's owner, the
    viewing device, and fails with "not accepting actions" unless that Rex
    app has Remote Control on (Settings, General), on iOS and the Mac alike
  - as of 2026-12-08, observed on the iPhone: an AskUserQuestion picker is
    answered by tap, without the keyboard; text printed before an
    AskUserQuestion call in the same turn did not show on the phone; on the
    Mac, in an earlier turn's call, it did; device and call both differ
  - as of 2026-12-09, user's correction: on the iPhone a tap on a picker
    opens the keyboard; arrows and Enter pick an option, Enter alone the
    highlighted first one, and number keys do nothing; rex-probe's picker on
    2026-12-08 opened the keyboard too, so the line above is wrong on that
  - as of 2026-12-08, observed (Claude Code 2.1.332): at Stop Rex shows
    Claude Code `done` with no `msg`, then `working` at the next prompt
  - as of 2026-12-08, observed on the iPhone at 48 columns: ANSI colour
    renders; a prose line wider than the screen wraps and stays readable; a
    Markdown table reads well; a code block holding the 113-column resume
    line reads badly
  - as of 2026-12-08, observed (Claude Code 2.1.332, a headless
    `claude -p` started from a Bash-tool command in a Rex pane, inheriting
    its environment and lacking a controlling terminal): a Stop hook's input
    carries `last_assistant_message`, beside `session_id`,
    `transcript_path`, `cwd`, `stop_hook_active` and others; the hook
    process sees `REX_BLOCK`, `REX_SERVER`, `REX_BIN_DIR` and
    `TERM_PROGRAM=rex`, and cannot open `/dev/tty`, as its parent could not;
    an interactive session's hook: not checked
  - as of 2026-12-08, observed: an `init.lua` `rex.action` shows in the
    iPhone's command palette and runs on tap; no way was found to put it on
    the key bar; its `rex.exec` command runs on the server with a bare
    environment: no `CLAUDECODE`, no `REX_*`,
    `PATH=/usr/bin:/bin:/usr/sbin:/sbin`, so it must call `ele` by absolute
    path
  - as of 2026-12-08, not observed: which hook event fires while Claude Code
    waits on the user and once it is answered, and whether an interactive
    session's hook can open `/dev/tty`; moot since rex-status-hook went out
    of scope, Rex showing `blocked` and back to `working` around
    AskUserQuestion with no ele hook
  - as of 2026-12-08, user's report from the iPhone: the AskUserQuestion
    picker reads fine
- [x] rex-picker-answers: find why, on Rex for iOS, an answer chosen with
      arrows and Enter was recorded as the picker's first option, and make a
      non-default answer reliable from the phone or write down the limit
  - done when on the iPhone a single-question and a four-question picker
    each record a non-default option chosen with arrows and Enter, or the
    limit and its cause are written in `docs/rex.md`
  - asserted in the rex-picker-answers commit: on the iPhone in Rex,
    Claude Code 2.1.332, arrows from Rex's key bar, a single-question
    picker recorded its non-default target and a four-question picker
    recorded every target, three non-default by arrows and Enter; the
    planning run's two wrong answers were not reproduced in 5 targeted
    answers and their cause was not found, the two-option intended-default
    case not probed directly; rex-live-check's live pilot checks a
    non-default iPhone pick against its record
  - as of 2026-12-09, from the rex-ask-plan live check: in a live
    `/ele:plan new` run, the second question of a four-question call
    recorded the first option though the user arrowed to another and
    pressed Enter; number keys do nothing there; why: not checked
  - as of 2026-12-09, the same run's round 3: a single-question picker of
    two options recorded the second, though the user picked the first,
    recommended one; so a wrong answer is not always the first option, and
    a single-question picker is hit too
  - as of 2026-12-09, premise check: both lines hold against the planning
    run's transcript, whose `toolUseResult.answers` gives round 2's second
    question as `Sample, pilot later (Recommended)` and round 3's Confirm
    as `Change something`, `annotations` empty; which device answered
    round 3, and whether the highlight moved in round 2: not checked
  - as of 2026-12-09, premise check: no ele code reads or changes an
    AskUserQuestion answer; the plugin's one PreToolUse hook matches
    `Agent|Task` (`cmd/ele` `subagentModel`) and `plugin/hooks/pre/ele.ts`
    has no handler on `ask`; the user's own unmatched cc-status hooks in
    `~/.claude/settings.json` fire on it, their output not checked
  - as of 2026-12-09, premise check: `docs/rex.md` does not exist yet, and
    no user doc says how to answer a picker from the phone
  - as of 2026-12-09, untested causes offered so far: the arrow not
    registered before Enter; a move to the next tab leaving a question on
    its default; Rex's key-bar arrow escape sequence not reaching Claude
    Code's picker
  - as of 2026-12-09, probes from the iPhone on Claude Code 2.1.332 with a
    stated target, arrows from Rex's key bar: a three-option
    single-question picker recorded target Cherry, its highlight seen
    moving to Cherry before Enter, and a four-question picker recorded every target,
    non-default with arrows and Enter in three questions and Enter alone in
    one. An earlier run, answered before the user read its target, recorded
    the default and is void. The planning run's two wrong answers stay
    unexplained: not reproduced in 5 targeted answers
  - as of 2026-12-10: the rex-live-check pilot made no non-default pick
    with arrows and Enter on the iPhone, its only non-default answers typed
    under Other by design; four single-question two-option pickers answered
    on the iPhone recorded their intended recommended option, so round 3's
    case was not reproduced either, and the two wrong answers stay
    unexplained
- [x] rex-ask-plan: plan's rounds, the review loop's `open` findings, and
      pickup's which-plan, start, reword and blocked-reason questions ask
      through the question tool, recommended option first, at most 4 questions
      per call, with any table or diff shown inside the call
  - done when a `/ele:plan new` run shows its rounds and its `open` findings,
    and a pickup run its questions, as pickers, each accepted on its
    recommended option without typing an answer; a stop-check test asserts a
    question asked during a plan run triggers no notes ask; and the spec's
    Plans section, `stop-check.md` and `docs/plans.md` say so
  - asserted in the rex-ask-plan commit: on 2026-12-10 at 8ea9006 installed
    (Claude Code 2.1.332, Rex 1.0.1 on the iPhone), through
    rex-live-check, a `/ele:plan new` on the iPhone asked its rounds, its
    confirm with the plan in a `preview`, and the review loop's `open`
    findings with their table and the draft's diff inside the call, as
    pickers; a pickup asked which-plan, start, blocked-reason and reword as
    pickers; each was accepted on its `(Recommended)` option with no answer
    typed, at most two questions a call;
    `TestRunStopCheckLeavesAPlanRunsQuestionsOutOfNotes` and `TestAdvance`
    pass uncached; design.md's Plans section, `stop-check.md` and
    `docs/plans.md` say plan questions go through the question tool
  - as of 2026-12-08, premise check: plan's skill asks in prose everywhere
    this item names: Asking in rounds (numbered, a recommended answer, no cap
    per call), Designs, the Review loop's closing paragraph (its table and
    `diff -u` shown outside the ask) and Pickup's which-plan (step 1), start
    (step 3), blocked-reason and reword (step 4); it already takes tool names
    from `reference/harness.md`, whose row is "the question tool". Wording to
    reuse: dev's recommended answer as the first option, labelled
    `(Recommended)`; remember's and wrap's "at most four per call,
    AskUserQuestion's limit, which ele keeps under omp"; review's `## Asking`,
    everything shown inside the call, in a question's text or a `preview`
  - as of 2026-12-08, premise check: stop-check exempts a question only
    during a checkpoint, a review or after a proposal (`cmd/ele` `advance`,
    `rememberBlock`; `stopState` `InCheckpoint`, `InReview`, `Proposing`);
    nothing marks a plan run: no plan name in `checkpointNames`,
    `proposalNames` or `draftNames`. A typed `/ele:plan` yields `EventCommand`
    `ele:plan` (`internal/transcript` `commandName`), and omp's `ask` maps to
    `AskUserQuestion` (`internal/transcript` `ompToolNames`). Tests to follow:
    `cmd/ele` `TestAdvance`, `TestRememberBlock` and
    `TestRunStopCheckCountsAQuestionForNotesOnly` with `stopCheckRun.command`
  - as of 2026-12-08, premise check: `.documentation/specs/stop-check.md`
    (What it reads, Outputs, Replay), design.md's `## Plans` and
    `docs/plans.md` name no question tool and no plan exemption
  - as of 2026-12-08: the pickers can be seen only in a real interactive
    session: the question tool does not load in the eval sandbox
    (CONTRIBUTING.md's evals guidance, dated 2026-10-29, Claude Code
    2.1.308), and `plugin/evals/plan-new-review` leaves it out of
    `allowed_tools`; whether it loads in a headless `claude -p` today: not
    checked
  - as of 2026-12-09: it does not load in a headless `claude -p` with no
    SDK host or `--permission-prompt-tool` either (Claude Code 2.1.332,
    rex-live-check's headless-ask-probe); with a host: not checked
  - as of 2026-12-08: the exemption runs from the typed `/ele:plan` or its
    Skill call to the next prompt, as a proposal's does, and covers questions
    only: a plan run's other calls count as anywhere else, so the ask after
    work done in the run is kept; a picker answer is a tool result, not a
    prompt, so rounds in one turn stay exempt. Kept at the next prompt on the
    user's ruling: an end across prompts needs a marker pickup lacks
  - as of 2026-12-08: built: plan's skill asks every question through the
    question tool (its `## Asking`: recommended answer first, at most four a
    call, what the user answers from inside the call), the review loop's
    table and diffs inside the round's first call, and pickup's which-plan,
    task card, blocked-reason and reword as questions; stop-check leaves a
    plan run's questions out of the notes ask from its typed command or
    Skill call until the next prompt (`cmd/ele` `advance`,
    `stopState.Planning`), asserted by `TestAdvance` rows and
    `TestRunStopCheckLeavesAPlanRunsQuestionsOutOfNotes`; design.md's Plans
    section, `stop-check.md` and `docs/plans.md` say so. The premise-check
    lines above describe the code before this change
  - as of 2026-12-09, a live `/ele:plan new` run in Claude Code on the
    iPhone (Rex for iOS 1.0.1): rounds 1 and 2 came as pickers, four
    questions a call, numbered, recommended option first, nothing printed
    before the call; every answer recorded was the recommended label, typed
    under Other in none. In round 2 the user chose another option for one
    question with arrows and Enter, yet the first was recorded; why: not
    checked
  - as of 2026-12-09, the live `/ele:plan new` run on the iPhone: its
    three rounds, its confirm and the review loop's `open` findings came as
    pickers, four questions a call at most, recommended option first, the
    plan in the confirm's `preview`, nothing printed before a call; the
    notes ask fired only after the run's own Write and Edit. Not met: the
    findings came as a short list, not a table of id, level, verdict and
    reason, and the draft's 224-line diff as a file path and a summary in a
    `preview`, not inside the call, left to rex-narrow-skills on the user's
    ruling; still to run: a pickup
  - as of 2026-12-09, a live pickup on the iPhone in Rex (Claude Code
    2.1.332, plugin cache f6752928deee): which-plan, start (task card) and
    three reword questions came as pickers, recommended option first,
    nothing printed before a call; start and every reword were accepted on
    the recommended option, which-plan on another plan by choice; the
    blocked-reason question did not come up, the item having no blocker.
    Still to see: blocked-reason as a picker, and the table and diffs
    inside the review loop's call
- [x] rex-ask-audits: plan-audit's and ticket-audit's questions and inbox
      triage ask through the question tool, recommended option first; triage's
      seven dispositions offer the recommended one and the three likeliest,
      the rest under Other
  - as of 2026-12-22: the asking rules live in `plugin/reference/asking.md`;
    where this item's rule is general it edits that file
  - as of 2026-12-27, premise check: plan-audit's `SKILL.md`,
    `references/CLOSE.md` and ticket-audit's `SKILL.md` name neither
    `asking.md` nor the question tool, and ask in prose: triage's "propose
    one", Open questions' home, Closing's order, Close mode's sort approval,
    ticket-audit's scope go, Questions and rulings and §8's quote-and-ask;
    only plan-audit's `references/CANDIDATES.md` asks as `asking.md` says
  - as of 2026-12-27, premise check: triage has seven dispositions (Delete,
    Finding, Move to an action, Move to another plan's inbox, Plan candidate,
    Out of scope, Leave), in plan-audit's Inbox triage section and
    design.md's Plans section; plan's pickup step 5 triages by that section
    under plan's own `## Asking`. `asking.md`'s Each call already holds
    recommended first, at most four questions a call and four options a
    question with the rest named for Other, so the item's general rule needs
    no edit there; triage names its three likeliest
  - as of 2026-12-27, premise check: `cmd/ele` `planNames` holds `ele:grill`,
    `ele:plan`, `ele:spec` and `ele:super-agent`; an audit's questions are
    exempt only inside one of those runs. Both audits are model-invoked, so a
    Skill call starts them, as grill's
    `TestRunStopCheckLeavesAModelInvokedGrillRunsRoundsOutOfNotes` covers;
    `stop-check.md`'s "`/ele:grill` alone is model-invoked" turns false
  - as of 2026-12-27, premise check: the five docs the done-when names
    exist and none says the audits ask through a picker or raise no notes
    ask; `docs/grill.md` and `docs/specs.md` carry the wording to follow
  - as of 2026-12-27: the question tool still does not load in the eval
    sandbox (`CONTRIBUTING.md`), so the two picker clauses need a live
    session, as rex-ask-plan's did
  - as of 2026-12-27: plan-audit's `SKILL.md` (every proposal and question
    by `asking.md`; triage asks one question an item, the recommended
    disposition and the three likeliest as options), `references/CLOSE.md`
    (one question a Decision, `Approve` and `Change`) and ticket-audit's
    `SKILL.md` ask through the question tool; `cmd/ele` `planNames` holds
    both audits, asserted by `TestAdvance` rows and
    `TestRunStopCheckLeavesAnAuditRunsQuestionsOutOfNotes`, each seen red with
    the audit's name dropped; `stop-check.md`, design.md's Plans section,
    `checkpoint-and-ticket-audit.md`'s Ticket-audit section,
    `docs/checkpoint-and-ticket-audit.md` and `docs/plans.md` say so
  - next: a live session in which a plan-audit run triages an inbox item and
    a ticket-audit run asks a question, each through a picker
  - done when a plan-audit run triages an inbox item and a ticket-audit run
    asks a question, each through a picker; a stop-check test asserts a
    question asked during either run triggers no notes ask; and
    `stop-check.md`, the spec's Plans section,
    `checkpoint-and-ticket-audit.md`'s Ticket-audit section,
    `docs/checkpoint-and-ticket-audit.md` and `docs/plans.md` say so
  - asserted in the rex-ask-audits commit: live on 2026-12-27 (Claude Code
    2.1.352, clone plugin and binary, in a Rex window on a throwaway repo),
    `/ele:plan-audit` asked ticket-audit's scope and clone questions and its
    own findings as pickers, recommended first, and triaged its inbox item as
    a picker, `header` `inbox`, "Delete (Recommended) | Leave | Out of scope |
    Move to an action", each recorded as answered; the Stop hook gave no
    notes ask for the questions; `TestAdvance` rows and
    `TestRunStopCheckLeavesAnAuditRunsQuestionsOutOfNotes` pass and went red
    with each audit dropped from `planNames`; the five docs say so; the triage
    question naming the other three dispositions for Other, restored after
    that run, was not observed live
- [ ] rex-ask-start: the start block's instructions to ask the user (which
      handoff or plan to pick up, which reminders are done) and recall's
      question about other owners name the question tool
  - as of 2026-12-22: the asking rules live in `plugin/reference/asking.md`;
    where this item's rule is general it edits that file
  - done when a session start with a pending handoff and an active plan asks
    through a picker, a session-start test asserts the instruction text, and
    the spec's SessionStart injection and Recall sections say so
- [ ] rex-options: add `narrow_output` to
      `internal/config` `Options`, with the spec's Configuration section,
      `docs/data-and-privacy.md` and `README.md` in the same change
  - as of 2026-12-28: the next: line below was written before this date
  - next: settle whether `narrow_output` follows the pane's width, read from
    the block's owner and size through `$REX_BIN_DIR/rex`, before adding the
    option; a hook can read the owner, as the line below says (rex-probe,
    2026-12-08)
  - as of 2026-12-27, from rex-ask-audits' premise check: `REX_*` reach an
    interactive session's hook, Rex's own SessionStart hook having printed
    the pane's `REX_BLOCK` (Claude Code 2.1.352), so an ele hook can read the
    block's owner; the width-following question is still open
  - as of 2026-12-08, from the inbox: weigh a per-pane `narrow_output`, the
    Rex action setting it for the tapped pane keyed by `REX_BLOCK`, in place
    of the machine-wide switch; it too needs `REX_*` to reach an interactive
    session's hook
  - done when `ele config get narrow_output` prints `false` on an empty
    config, and the spec's Configuration section,
    `docs/data-and-privacy.md`'s Options and `README.md`'s Options each name
    it
- [ ] rex-narrow-start: under `narrow_output`, the user-shown start block,
      the due-candidate and review-nudge lines included, and stop-check's
      user-shown size hint fit the width constant, and both carry the
      "narrow output on" marker
  - blocked: rex-options; needs the option
  - done when session-start and stop-check tests with `narrow_output` on
    assert no user-shown line wider than the constant, counted in display
    columns with ANSI stripped, an unbreakable token longer than the
    constant exempt, and that both show the marker, and the spec's
    SessionStart
    injection section and `docs/rex.md` describe the narrow block
- [ ] rex-narrow-skills: under `narrow_output`, plan, review, checkpoint,
      write-report, its pull request format included, and recipe's scope
      table give tables as lists and diffs as a summary of what changed, and
      recall prints its resume as two lines, `cd ~/'<rest>'` (the absolute
      path where it is outside home), then
      `claude --resume <uuid>`, or for an omp session a narrow form of
      `omp --resume '<transcript path>'`, with `export CLAUDE_CONFIG_DIR=…`
      on a line of its own first where the spec's Recall section gives a
      prefix; the resume line is exempt from the constant as an unbreakable
      token
  - blocked: rex-options, recipe-scope/recipe-scope-skill; needs the option
    and the scope table
  - as of 2026-12-19: from the inbox (2026-12-09, from the omp-support plan
    audit; 2026-12-15, from recipe-scope's review); on 2026-12-09 an omp
    session's resume line was about 140 columns, and its narrow form is not
    designed
  - done when, with `narrow_output` on, a checkpoint and a review viewed on
    the iPhone show no table and no code block, command or path wider than
    the constant; plan's and write-report's skill text,
    `references/pull-request.md` included, and recipe's for its scope table,
    gate their wide forms on `ele config get narrow_output`;
    a recall test asserts the resume lines, profile line and an omp session's
    included; `/ele:recipe scope` shows its table as a list; and the spec's
    Recall, Plans and Recipes sections, `checkpoint-and-ticket-audit.md`,
    `review.md`, `report.md`, `docs/recipes.md` and `docs/rex.md` describe
    the narrow forms
- [ ] rex-narrow-toggle: `docs/rex.md` gives the `init.lua` steps for a Rex
      custom action that flips `narrow_output`, its title saying what it
      does and placed near the top of the phone's command palette
  - blocked: rex-options; needs the option
  - as of 2026-12-08: from rex-probe, the action runs only from the palette,
    no key-bar route found; its `rex.exec` shell has no `CLAUDECODE`, so
    `ele config set` is not refused, and `PATH=/usr/bin:/bin:/usr/sbin:/sbin`
  - next: call `ele` by absolute path from the action
  - done when, following those steps, the action shows near the top of the
    phone's palette under a title naming what it does, and running it flips
    `ele config get narrow_output`
- [ ] rex-catchup: a `/ele:catchup` skill says in at most 5 lines what
      happened in the session since the prompt before `/ele:catchup`, turns
      and files touched, then lists everything that waits on the user outside
      that cap; with its rows in `docs/commands.md` and `README.md` and its
      `eleSkills` entry in `internal/transcript`
  - as of 2026-12-19: reworded from the inbox (2026-12-16, from the
    matt-pocock-port plan audit); the user ruled on 2026-12-16 that the cap
    covers what happened and never what waits on them
    ([the research](../research/synthesis.md), question 21)
  - done when `/ele:catchup` after a multi-turn stretch prints at most 5
    lines of what happened, then each thing that waits on the user, and its
    rows, the `eleSkills` entry, the spec's Names table Skills row, its
    Integration skill list and a `docs/rex.md` section are in
- [ ] rex-open: under `narrow_output` with `REX_BLOCK` set, checkpoint's
      report, review's findings, a write-report pull request body and plan's
      diffs go to a file an
      `ele` command writes through `internal/redact` into the system temp
      directory, never the checkout, opened with
      `rex open`; otherwise, or when `rex open` fails, the file's path is
      printed; the system cleans the file up
  - blocked: rex-options, rex-narrow-skills; needs the option and the narrow
    forms
  - as of 2026-12-28: the next: line below was written before this date
  - next: call `rex` from `PATH`, or as `$REX_BIN_DIR/rex` where it is
    not, and say in `docs/rex.md` that `rex open` needs Remote Control on
    in the viewing Rex app (rex-probe, 2026-12-08)
  - done when a checkpoint on the phone opens its report on the phone, the
    same checkpoint outside Rex prints the report's path; a test asserts the
    path is printed when `rex open` exits non-zero, as it exits 1 on "not
    accepting actions"; a test asserts a
    seeded token is redacted and the file lies outside the checkout; review's,
    write-report's pull request format's and plan's skill text route their
    long output through the command; and the specs of
    the four skills (`checkpoint-and-ticket-audit.md`, `review.md`,
    `report.md`, the spec's Plans section) and `docs/rex.md` describe the
    opened and printed forms
- [ ] rex-picker-recheck: a live run with `rex-live-check` that, on the
      iPhone, picks a non-default option with arrows and Enter in a
      multi-question call and the first option of a single-question
      two-option picker, and checks each against the answer recorded, since
      the planning run's two wrong answers under rex-picker-answers stay
      unexplained
  - as of 2026-12-19: from the inbox (2026-12-10, from closing
    rex-live-check)
  - done when that phone run's two picks each match the answer recorded, or
    a mismatch is reproduced and written under the item
- [ ] rex-palette-pick: a question ele asks under Rex can be answered from
      Rex for iOS's palette by a tap, through `rex do -e` with `rex.ui.pick`,
      outside the pane, since a tap on the in-pane picker opens the keyboard
      and Enter then picks the recommended option
  - as of 2026-12-28: from the inbox (2026-12-09, from the rex-ask-plan live
    check, reopened from Out of scope)
  - blocked: rex-picker-recheck
  - done when, on the phone, a question ele asks is answered by tapping an
    option in the palette without the keyboard opening, the answer recorded
    matches the tap, and the run is written under this item; the item names
    which questions take the palette route, and `plugin/reference/asking.md`
    ("every question goes through the question tool") and stop-check's
    counting of a question change to match, stop-check's with a test seen
    red
- [ ] rex-docs: `docs/rex.md`'s setup section (`rex skill setup`, folder
      trust, the option, the toggle, and that Rex shows Claude Code's status
      with no ele hook), and a link to the page from `README.md`
  - blocked: rex-ask-start, rex-narrow-start, rex-narrow-skills,
    rex-narrow-toggle, rex-catchup, rex-open, rex-palette-pick; the page
    gathers what they built
  - done when `docs/rex.md` names each option, command and action this plan
    built, each checked against `ele <command> --help`, `README.md` links it,
    and `task lint-docs` passes
- [ ] Fold each Decision through
      `/ele:plan-audit close .documentation/plans/rex-mode.md`, then what this
      plan built and its out-of-scope lines as `Not doing:` into the spec, run
      `ele plan done .documentation/plans/rex-mode.md`, and delete this plan

## Inbox

## Out of scope

- rex-ask-checkpoint, checkpoint asking each tick through the question tool:
  ticks and progress lines already ask through `plugin/reference/asking.md`
  (checkpoint's `references/PLAN.md`), and ele-direction D3, decided
  2026-12-28, replaces asking each tick with a list the user can veto
  (ruled 2026-12-28, at the plan audit)
- recipe's and setup's wide questions: their width is the content itself, a
  drafted skill or an absolute path (ruled 2026-12-08, from the plan review)
- a width per device or per terminal: one constant fits the probed phone, and
  rex-probe since found the viewing device in the block's owner, which
  rex-options weighs for switching narrow output, not for a second width
  (ruled 2026-12-08, from the plan review)
- rex-status-hook, an ele hook reporting working, blocked and done to Rex:
  Rex already shows Claude Code's, and a done message has no known channel
  (ruled 2026-12-08, from rex-probe)
- an `ele rex setup` installing key-bar and palette shortcuts for
  `/ele:wrap`, `/ele:checkpoint`, `/ele:flag bad`, `yes` and `/clear`: Rex
  offers no key-bar route for an action, and the Decisions document palette
  actions by hand in `docs/rex.md` rather than ship code writing `init.lua`
  (ruled 2026-12-27, from the 2026-12-08 planning inbox)
