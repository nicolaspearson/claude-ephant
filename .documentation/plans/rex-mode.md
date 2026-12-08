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

- As of 2026-12-08: the Rex docs (superlogical.com/rex/docs) say Rex sets
  `REX_BLOCK`, `REX_SERVER`, `REX_BIN_DIR`, `BROWSER=rex-open` and, where
  safe, `TERM=xterm-rex` in its terminals; `TERM_PROGRAM` is undocumented.
  Whether these reach a Claude Code hook process or a Bash-tool command: not
  checked
- As of 2026-12-08: the Rex docs' Program Status Protocol (OSC 7501,
  `ESC ] 7501 ; key=value:... ST`) reports `idle`, `working`, `done`,
  `blocked` (kind `permission`, `question` or `auth`) and `error`, with
  base64 `title` and `msg`; Rex shows it on tabs, in the session picker and
  in the iOS Activity view. Push to the mobile app is documented as planned,
  not shipped
- As of 2026-12-08: no Rex documentation says which client device is viewing
  a session; the same session can be open on a Mac and a phone at once
- As of 2026-12-08: the Rex docs list iOS key-bar shortcut groups, a Compose
  Input action, Insert Photo and Insert File, and Lua `rex.ui.input` and
  `rex.ui.pick` prompts shown in every connected app's palette. Dictation,
  phone column width, and how iOS renders AskUserQuestion, ANSI colour and
  wide lines are undocumented
- As of 2026-12-08: `rex open FILE` downloads a file to the Rex app's machine
  and opens it there (the agent guide printed by
  `rex __internal skill`); whether it reaches the phone when the phone is the
  viewing client: not checked
- As of 2026-12-08: `rex` is not on `PATH` on the user's Mac; the binary is
  inside `/Applications/Rex.app`, and `rex skill setup` installs a Claude Code
  skill and a SessionStart hook in `~/.claude/settings.json`; whether that
  hook or Rex itself already reports Claude Code's status: not checked
- As of 2026-12-08: plan, plan-audit, ticket-audit and checkpoint never name
  AskUserQuestion (grep over their skill directories); plan asks numbered
  prose rounds, the audits ask in prose, and checkpoint's
  `references/PLAN.md` writes a tick "on approval" with no tool named. dev,
  review, remember, wrap, setup and flag already ask through AskUserQuestion
- As of 2026-12-08: of the other skills, recipe puts a whole drafted
  `SKILL.md` in its question and setup puts absolute-path commands in its
  options; both stay wide (Out of scope). recall asks one question in prose
- As of 2026-12-08: review, pr and write-report put everything they show
  inside the AskUserQuestion call, their skill text giving as the reason that
  text printed before the call may not reach the user (re-observed by
  rex-probe); AskUserQuestion takes at most 4 questions a call and 2 to 4
  options a question, plus a typed Other
- As of 2026-12-08: `.documentation/specs/stop-check.md` counts an
  AskUserQuestion call as work for the notes ask, except while a checkpoint or
  a review runs
- As of 2026-12-08: the spec's Recall section gives the resume line a
  `CLAUDE_CONFIG_DIR='<profile directory>'` prefix for a profile other than
  `claude`; checkpoint and ticket-audit are specified in
  `.documentation/specs/checkpoint-and-ticket-audit.md`, review, pr and
  write-report in `review.md`, `pr.md` and `report.md` beside it
- As of 2026-12-08: no option, flag or code in `cmd/`, `internal/` or
  `plugin/` sets a width, verbosity or terse output; write-report's WhatsApp
  and Slack references already turn tables into lists
- As of 2026-12-08: `internal/config` declares every option in `Options`;
  hooks read one in-process and skills with `ele config get <key>`, which an
  older `ele` answers with nothing on stdout; `ele config set` refuses inside
  a session (`CLAUDECODE` set); a change applies at the next hook
- As of 2026-12-08: ele registers PreToolUse (matcher `Agent|Task`),
  SessionStart, Stop, UserPromptSubmit and SessionEnd hooks in
  `plugin/hooks/hooks.json`; none reads a terminal-identifying variable.
  `cmd/ele` `writeSessionStart` splits the start block into model-only
  `additionalContext` and a user-shown `systemMessage`; notes and plan
  summaries are single unwrapped lines. The dated-candidates plan adds
  start-block lines (its candidate-display and review-nudge items)
- As of 2026-12-08: recall builds its resume line as
  `cd '<abs path>' && claude --resume <uuid>` (`cmd/ele` recall output);
  `claude --resume <uuid>` alone is about 52 columns

## Decisions

- Mode-dependent behaviour is named behaviour options, never a check for Rex:
  `narrow_output` (boolean, default false, set by the user) and
  `status_signals` (boolean, default true, acting only when the hook sees
  `REX_BLOCK`). Skills and hooks ask for a behaviour, so a narrow tmux pane or
  another mobile terminal reuses them without touching a skill
  - rejected: one `rex_mode` boolean, because every hook and skill would
    branch on a Rex-specific name and the next surface reworks each of them
  - rejected: a `Surfaces` table with a `surface` option (auto, none, rex)
    presetting option defaults, because it adds a resolution layer and three
    `ByProfile` options, stretching the spec's meaning of a profile, for one
    surface
  - rejected: detecting the phone from the environment, because Rex sets the
    same variables on the Mac and the phone and nothing names the viewing
    device
  - rejected: a separate Claude Code profile for the phone, because one
    session viewed from both devices runs under one profile
- `narrow_output` is switched by hand, since nothing tells a phone from a Mac;
  a Rex custom action or key-bar shortcut makes the switch one tap, because
  `ele config set` refuses inside a session. The repository ships its steps in
  `docs/rex.md`, never a Lua file, since the repository holds no Lua.
  `narrow_output` and `status_signals` vary by owner like `colour`; the
  toggle sets the global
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
- Tap, don't type applies everywhere, not only under `narrow_output`: it helps
  on a desktop too and keeps one way of asking
- Long output opens on the device with `rex open` when `narrow_output` is on
  and `REX_BLOCK` is set; otherwise the file's path is printed. No third option
- The catch-up is a skill the user runs; the only unasked-for output is the
  `done` status signal's one-line message at Stop
- Each behaviour item updates the spec section and the `docs/rex.md` section
  describing it in its own change, as the repository's `CLAUDE.md` asks;
  `rex-docs` adds only the setup section and the `README.md` link
- The probe runs first, and work resting on an unchecked Rex fact waits for
  it. Each negative answer is put to the user at the probe's tick, with its
  fallback: `REX_*` not reaching hooks makes `status_signals` default false,
  gated on the option alone, and gates `rex open` on `rex` being callable; OSC 7501 not deliverable from a hook moves
  `rex-status-hook` to `rex api`, or to Out of scope where that fails too;
  `rex open` landing on the Mac moves `rex-open` to Out of scope; Rex already
  reporting Claude Code's status moves `rex-status-hook` to Out of scope;
  `rex` not callable from a Bash-tool command calls it as
  `$REX_BIN_DIR/rex`, or moves `rex-open` to Out of scope; no hook event
  firing when Claude Code waits drops `blocked` and keeps `working` and
  `done`; nothing in the Stop input for a message sends `done` without one;
  iOS running no custom action leaves `rex-narrow-toggle` as documented
  `ele config set` steps in a second pane; iOS rendering AskUserQuestion
  badly keeps the ask items, which serve the desktop too, and records the
  limit in `docs/rex.md`. Any other negative answer moves the items resting
  on it to Out of scope on the user's word

## Actions

- [ ] rex-probe: observe each unchecked Rex fact on this Mac and an iPhone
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
- [ ] rex-ask-plan: plan's rounds, the review loop's `open` findings, and
      pickup's which-plan, start, reword and blocked-reason questions ask
      through AskUserQuestion, recommended option first, at most 4 questions
      per call, with any table or diff shown inside the call
  - done when a `/ele:plan new` run shows its rounds and its `open` findings,
    and a pickup run its questions, as pickers, each accepted in one tap on
    its recommended option; a stop-check test asserts a question asked
    during a plan run triggers no notes ask; and the spec's Plans section,
    `stop-check.md` and `docs/plans.md` say so
- [ ] rex-ask-audits: plan-audit's and ticket-audit's questions and inbox
      triage ask through AskUserQuestion, recommended option first; triage's
      seven dispositions offer the recommended one and the three likeliest,
      the rest under Other
  - done when a plan-audit run triages an inbox item and a ticket-audit run
    asks a question, each through a picker; a stop-check test asserts a
    question asked during either run triggers no notes ask; and
    `stop-check.md`, the spec's Plans section,
    `checkpoint-and-ticket-audit.md`'s Ticket-audit section,
    `docs/checkpoint-and-ticket-audit.md` and `docs/plans.md` say so
- [ ] rex-ask-checkpoint: checkpoint asks for a tick or progress line through
      AskUserQuestion
  - done when a checkpoint that proposes a tick shows it as a picker, and
    `checkpoint-and-ticket-audit.md`'s Checkpoint section, the spec's Plans
    section and `docs/checkpoint-and-ticket-audit.md` say so
- [ ] rex-ask-start: the start block's instructions to ask the user (which
      handoff or plan to pick up, which reminders are done) and recall's
      question about other owners name AskUserQuestion
  - done when a session start with a pending handoff and an active plan asks
    through a picker, a session-start test asserts the instruction text, and
    the spec's SessionStart injection and Recall sections say so
- [ ] rex-options: add `narrow_output` and `status_signals` to
      `internal/config` `Options`, with the spec's Configuration section,
      `docs/data-and-privacy.md` and `README.md` in the same change
  - done when `ele config get narrow_output` prints `false` and
    `ele config get status_signals` prints `true` on an empty config, and the
    spec's Configuration section, `docs/data-and-privacy.md`'s Options and
    `README.md`'s Options each name both
- [ ] rex-narrow-start: under `narrow_output`, the user-shown start block,
      the dated-candidates plan's lines included, and stop-check's
      user-shown size hint fit the width constant, and both carry the
      "narrow output on" marker
  - blocked: rex-probe, rex-options; needs the column count and the option
  - done when session-start and stop-check tests with `narrow_output` on
    assert no user-shown line wider than the constant, counted in display
    columns with ANSI stripped, an unbreakable token longer than the
    constant exempt, and that both show the marker, and the spec's
    SessionStart
    injection section and `docs/rex.md` describe the narrow block
- [ ] rex-narrow-skills: under `narrow_output`, plan, review, checkpoint, pr
      and write-report give tables as lists and diffs as a summary of what
      changed, and recall prints its resume as two lines, `cd ~/'<rest>'`
      (the absolute path where it is outside home), then
      `claude --resume <uuid>`, with `export CLAUDE_CONFIG_DIR=…` on a line
      of its own first where the spec's Recall section gives a prefix; the
      resume line is exempt from the constant as an unbreakable token
  - blocked: rex-probe, rex-options; needs the column count and the option
  - done when, with `narrow_output` on, a checkpoint and a review viewed on
    the iPhone show no table and no code block, command or path wider than
    the constant; plan's, pr's and write-report's skill text gate their wide
    forms on `ele config get narrow_output`; a recall test asserts the
    resume lines, profile line included; and the spec's Recall and Plans
    sections,
    `checkpoint-and-ticket-audit.md`, `review.md`, `pr.md`, `report.md` and
    `docs/rex.md` describe the narrow forms
- [ ] rex-status-hook: a hook reports `working` on UserPromptSubmit,
      `blocked` kind `question` on the event the probe found when Claude Code
      waits on the user, `working` again on the event the probe found for the
      answer, and `done` with a redacted one-line message from the Stop
      input, written by `ele stop-check` once it lets the stop through, which
      runs after `ele checkpoint gate` in `hooks.json`'s Stop list, through the
      channel the probe found, only when `status_signals` is on and
      `REX_BLOCK` is set; a failed write exits 1, as ele's hooks do
  - blocked: rex-probe, rex-options; needs the delivery channel, the event
    and the option
  - done when the Rex iOS Activity view shows a session's ele turn as
    working, then blocked on a question, then done with its message; tests
    assert nothing is written with `status_signals` off or `REX_BLOCK`
    unset, and no `done` on a Stop that stop-check or the gate blocks; and the spec's Integration section's Hooks line and `docs/rex.md` describe it
- [ ] rex-narrow-toggle: `docs/rex.md` gives the `init.lua` steps for a Rex
      custom action or key-bar shortcut that flips `narrow_output`
  - blocked: rex-probe, rex-options; needs the option and how iOS runs an
    action
  - done when, following those steps, one tap on the phone flips
    `ele config get narrow_output`
- [ ] rex-catchup: a `/ele:catchup` skill says in at most 5 lines what
      happened in the session since the prompt before `/ele:catchup`: turns,
      files touched, what waits on the user; with its rows in
      `docs/commands.md` and `README.md`
  - done when `/ele:catchup` after a multi-turn stretch prints a digest of
    at most 5 lines naming what waits on the user, and its rows, the spec's
    Names table Skills row, its Integration skill list and a `docs/rex.md`
    section are in
- [ ] rex-open: under `narrow_output` with `REX_BLOCK` set, checkpoint's
      report, review's findings, a pr body and plan's diffs go to a file an
      `ele` command writes through `internal/redact` into the system temp
      directory, never the checkout, opened with
      `rex open`; otherwise the file's path is printed; the system cleans the
      file up
  - blocked: rex-probe, rex-options, rex-narrow-skills; needs where
    `rex open` lands and the narrow forms
  - done when a checkpoint on the phone opens its report on the phone, the
    same checkpoint outside Rex prints the report's path; a test asserts a
    seeded token is redacted and the file lies outside the checkout; review's,
    pr's and plan's skill text route their long output through the command;
    and the specs of
    the four skills (`checkpoint-and-ticket-audit.md`, `review.md`, `pr.md`,
    the spec's Plans section) and `docs/rex.md` describe both
- [ ] rex-docs: `docs/rex.md`'s setup section (`rex skill setup`, folder
      trust, the two options, the toggle), and a link to the page from
      `README.md`
  - blocked: rex-ask-plan, rex-ask-audits, rex-ask-checkpoint, rex-ask-start,
    rex-narrow-start, rex-narrow-skills, rex-status-hook, rex-narrow-toggle,
    rex-catchup, rex-open; the page gathers what they built
  - done when `docs/rex.md` names each option, command and action this plan
    built, each checked against `ele <command> --help`, `README.md` links it,
    and `task lint-docs` passes
- [ ] Fold each Decision through
      `/ele:plan-audit close .documentation/plans/rex-mode.md`, then what this
      plan built and its out-of-scope lines as `Not doing:` into the spec, run
      `ele plan done .documentation/plans/rex-mode.md`, and delete this plan

## Inbox

- 2026-12-08, from planning: an `ele rex setup` installing key-bar and palette
  shortcuts for `/ele:wrap`, `/ele:checkpoint`, `/ele:flag bad`, `yes` and
  `/clear`
- 2026-12-08, from planning: answering ele questions from the phone's palette
  through `rex do -e` with `rex.ui.pick`, outside the pane
- 2026-12-08, from the plan review: a per-pane `narrow_output`, the Rex
  action setting it for the tapped pane keyed by `REX_BLOCK`, in place of the
  machine-wide switch; only possible if rex-probe finds `REX_BLOCK` reaches
  ele's hooks

## Out of scope

- recipe's and setup's wide questions: their width is the content itself, a
  drafted skill or an absolute path (ruled 2026-12-08, from the plan review)
- a width per device or per terminal: one constant fits the probed phone, and
  nothing names the viewing device (ruled 2026-12-08, from the plan review)
