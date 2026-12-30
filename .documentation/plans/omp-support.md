---
kind: plan
created: 2026-12-09
spec: .documentation/specs/design.md
---

# omp-support

## Why

omp is now a harness ele is used in day to day; under it, ele works (as of
2026-12-08, six live checks passed on omp 19.4.9) but reads as a port: its
skills are hidden or shadowed in `/`, its docs name commands omp doesn't
have, and omp's own extension points go unused. This plan makes ele as
reachable and as dependable under omp as under Claude Code.

## Requirements

1. under omp, every ele skill is listed in `/` completion as `ele:<name>`,
   and `/ele:<name>` typed as the docs say runs that skill
2. the known omp gaps fixed, each observable: the gate's and stop-check's
   text both arrive when together they pass omp's 30 s; `ele` run from a
   tool shell names the harness and session it runs in, in either nesting;
   mining sees an omp background agent's hand-back; `--replay` agrees with
   the hook on omp Stops
3. ele makes use of omp's own workflow: compaction keeps the active plan's
   next item and the session's handoff; the start-block paths not yet seen
   live are checked live; under omp the steps of the plan item in hand show
   as omp todos, and completing them reaches the plan as a proposed progress
   line

## Context

- As of 2026-12-09: the installed omp is 19.4.9, a compiled Bun binary
  (`/opt/homebrew/Cellar/omp/19.4.9/bin/omp`) whose source, layout kept but
  identifiers mangled, and changelog are embedded; its docs read with `omp
  read omp://<doc>.md`. Every omp fact below was read from that source, cited
  by its file path, or those docs, none watched live unless it says so
- As of 2026-12-08: the six live checks that passed on omp 19.4.9 were the
  start block, notes, archive and recall, the Stop gate, the snapshot, and
  the subagent model and effort, run in print mode (`omp -p`) with the user skill `omp-live-check` in
  `~/.agents/skills` (linked into `~/.omp/agent/skills`). That runbook hides
  the installed plugin through a `PI_CONFIG_DIR` folder, because omp
  otherwise loads it beside `--plugin-dir` and fires every hook twice
- As of 2026-12-09: ele reaches omp as a Claude Code marketplace plugin
  (`omp plugin install ele@claude-ephant`); omp's claude-plugins provider
  loads the 16 skills under bare names, typed `/skill:<name>`, the two
  commands as `/ele:checkpoint-stats` and `/ele:ticket-claims`, the six
  agents bare, and `plugin/hooks/pre/ele.ts` as an extension (`omp skill
  list --json`: 56 skills, none named like an ele skill, no collision
  warning)
- As of 2026-12-09: omp's `/` completion (`autocomplete/autocomplete.ts`)
  folds every skill into one `/skill:` row while the typed text is a prefix
  of `skill:`, and otherwise drops a skill row whenever a non-skill command
  scores at least as well (exact 1000, prefix 900). So `plan`, `handoff`,
  `setup` and `review` are never listed (omp built-ins `/plan`, `/handoff`,
  `/setup`, bundled `/review`, which Enter runs); `pr` is listed only at
  exactly `/pr`; checkpoint, dev, flag, mine, plan-audit, recall, recipe,
  remember, ticket-audit, wrap and write-report appear only once the prefix
  stops matching an omp command. Only `skill:` rows are folded or hidden; an
  extension command is its own row, scored like any other
- As of 2026-12-09: ele's docs and skill text say `/ele:<name>`; under omp
  that is no command and goes to the model as plain text. `ele.ts` `userLine`
  rewrites `/ele:` to `/skill:` only in messages ele shows, and
  `omp/ele.test.ts` asserts that rewrite on the start message;
  `plugin/reference/harness.md` maps `/ele:<skill>` to `/skill:<skill>`;
  `.documentation/specs/checkpoint-and-ticket-audit.md` counts a typed
  `/skill:checkpoint` as a checkpoint run under omp
- As of 2026-12-09, after ele-commands: `/ele:<name>` runs the skill under
  omp through `ele.ts`'s `input` rewrite; `userLine` is gone and
  `harness.md` says `/ele:<skill>`
- As of 2026-12-09: omp's `input` event fires on submit before built-in and
  skill dispatch (`modes/controllers/input-controller.ts`, TUI and RPC); a
  handler returning `{text}` replaces the input. `pi.registerCommand`
  accepts `ele:plan` (skipped only on an exact built-in name or alias; no
  built-in `ele` or `skill`), its handler gets the args string; no extension
  API runs a skill, and `pi.sendUserMessage('/skill:x')` reaches the model
  as literal text. Print mode (`omp -p`, `modes/print-mode.ts`) fires no
  `input` event, so there only a command's own handler runs. Whether `input`
  fires under ACP: not checked. Whether the transcript keeps the typed or the
  replaced text: not checked
- As of 2026-12-09: ele's extension handles 8 omp events (`session_start`,
  `session_switch`, `session_clear`, `session_compact`, `before_agent_start`,
  `session_stop`, `session_shutdown`, `before_subagent_spawn`) and uses
  `pi.on`, `pi.sendMessage`, `ctx.ui.notify`, `ctx.sessionManager`,
  `ctx.models` and `ctx.agent`; it registers no command, tool or todo backend
- As of 2026-12-09, after ele-commands: the extension also handles `input`
  and registers an `ele:<dir>` command per skill directory through
  `pi.registerCommand`, reading `ctx.hasUI`; omp 19.4.9 interactive keeps a
  rewritten skill run as a `skill-prompt` message, not the typed text
- As of 2026-12-09: an omp extension handler times out at 30 s, 2 s for
  `session_shutdown` (`extensibility/extensions/runner.ts`); a timed-out
  handler's result is dropped with an error, and only `tool_call` has a
  timeout setting. One event's handlers run one after another in
  registration order, and `session_stop` handlers' `additionalContext` texts
  are concatenated under `continue: true`. ele's one `session_stop` handler
  runs `ele checkpoint gate` (10 s timeout) then `ele stop-check` (30 s),
  40 s at worst; stop-check stops its own scan after 10 s. As of 2026-12-16,
  omp 19.6.1's `runner.ts` times, orders and joins handlers the same way.
  Drop on timeout seen live 2026-12-14, omp 19.5.1 print mode: the one
  handler with a stub gate at 8 s and stop-check at 25 s timed out, and omp
  dropped its whole result, the gate's text included
- As of 2026-12-16, after stop-handlers: ele registers a `session_stop`
  handler per command, the gate's at 10 s and stop-check's at 28 s, each
  inside omp's 30 s
- As of 2026-12-09: `internal/harness` `Current` reads `ELE_HARNESS`, then
  `CLAUDE_CODE_SESSION_ID`, then `PI_SESSION_ID`; its callers include
  `ele remember`, flag, checkpoint, plan, reminder, `ele context` and
  `internal/profile` `Current`, so a wrong harness also files a note under
  the wrong profile. `ELE_HARNESS` is set only on processes ele's hooks
  start (`hooks.json`, `ele.ts` `run`), so an `ele` run from omp's bash tool
  falls through. Observed 2026-12-08 with `omp -p`: an omp started from a
  Claude Code shell passes `CLAUDE_CODE_SESSION_ID` to its tool shells beside
  `PI_SESSION_ID`, so skill-run commands there take Claude Code's session id;
  `OMPCODE=1` is inherited the other way too. design.md's Owners
  section records the reverse: a Claude Code started from an omp shell
  inherits `PI_SESSION_ID`, which is why `CLAUDE_CODE_SESSION_ID` is read
  first
- As of 2026-12-09: omp builds its tool-shell env from `Bun.env` plus
  `OMPCODE=1`, `CLAUDECODE=1` and others (`packages/utils/src/procmgr.ts`),
  rebuilt after `session_start`, `session_switch` and `session_branch`
  handlers (`runner.ts`), so by the source `process.env` set in
  `session_start` reaches later bash shells (not seen live); each bash call
  adds `PI_SESSION_ID`, `PI_SESSION_FILE`, `OMP_BASH_SESSION` and
  `PI_TOOL_CALL_ID`. A `tool_call` handler can return a replacement `input`.
  What Claude Code passes through to its own shells: not checked
- As of 2026-12-09: `internal/transcript` `customMessage` translates only
  `ele-session-start`, `session-stop-continuation` and `skill-prompt` and
  drops every other `customType`, omp's `async-result` message among them,
  so mining sees no omp reviewer hand back; the local omp sessions hold 19
  `async-result` lines on main threads, whose shape a hand-written fixture
  can copy
- As of 2026-12-09: `.documentation/specs/stop-check.md` says `--replay`
  reads an omp session's main thread only; omp transcripts hold no
  `stop_hook_summary`, so their Stops are placed, which the spec calls
  approximate. `ele stop-check --replay --since 2026-12-01 --until
  2026-12-09` placed 84 Stops, all omp and all from 2026-12-08; of the 11
  the hook asked at, replay disagrees on 7 (2 the hook asked that replay
  would not, 5 the other way)
- As of 2026-12-09: omp's `session.compacting` handler receives `{type,
  sessionId, messages}` and returns `{context?, prompt?, preserveData?}`;
  context lines reach the summary prompt as an `<additional-context>` list,
  but only on the LLM-summary paths (`remote`, `soft`, a manual `/compact`
  with instructions); `snapcompact` and `handoff` ignore it
  (`session/session-maintenance.ts`). The default `compaction.methodOrder`
  is remote, snapcompact, handoff, shake, soft; `remote` serves Anthropic and
  Bedrock models as well as OpenAI's (`packages/ai/src/providers/
  anthropic-compaction.ts`) and passes the handler's context into its
  instructions, and the user's `~/.omp/agent/config.yml` sets no compaction
  key. All 3 compactions in the local omp sessions were `remote`, on a
  Claude Opus model. After every compaction ele re-runs `ele session-start`
  on `session_compact`, whose block on a compact source carries the active
  plans but no handoff, handoffs being shown on startup and clear only
  (`cmd/ele` `pendingHandoffs`; design.md SessionStart injection and Session
  handoff)
- As of 2026-12-09: omp's `registerTodoBackend` takes `{id, label?,
  description?, replace(phases, ctx), apply?(change, ctx)}`, chosen by
  setting `todo.backend` (default `native`, main agent only); `replace` is
  told the whole list on each change; `apply` runs before omp commits a
  change, and when it errors, times out (10 s) or refuses, the todo tool
  reports an error and saves nothing. The backend has no display surface and
  cannot add items; the model writes and ticks items only with omp's `todo`
  tool. The shape of `phases` items: not checked
- As of 2026-12-09: omp has its own `checkpoint` and `rewind` tools
  (conversation checkpoints before exploratory work) and `/handoff`
  ("compact in the background with a handoff summary"), each sharing a word
  with an ele skill. The `checkpoint` and `rewind` tools are off by default
  (setting `checkpoint.enabled`, unset in the user's config), and `/handoff`
  is a user command, not a model tool
- As of 2026-12-09: not yet seen live under omp: the start block after
  `/clear` and compaction, no block on a resumed session, the `omp-xdg` and
  `omp-xdg-<name>` profile layouts. `plugin/evals` has no omp case, and
  `task eval` runs `claude plugin eval`, Claude Code only
- As of 2026-12-09: rex-mode's question-tool items (rex-ask-plan,
  rex-ask-audits, rex-ask-checkpoint, rex-ask-start) cover the `ask` tool
  under omp through `plugin/reference/harness.md`, their live checks run in
  Claude Code; rex-mode's rex-catchup adds a skill, so counts of skills
  below are per skill directory, not fixed

## Decisions

- Skill access under omp: `ele.ts` registers one `ele:<dir>` command per
  directory under `plugin/skills/`, described by its front matter
  `description`, so `/ele` lists every skill; an `input` handler rewrites a
  leading `/ele:<known skill>[ args]` to `/skill:<skill>[ args]` before omp
  dispatches; each command's own handler only warns, naming `/skill:<name>`,
  for a path where `input` does not fire; `userLine` is deleted, so ele's
  messages say `/ele:<name>` under both harnesses. Each registration the
  plan adds to `ele.ts` is guarded, so a missing or throwing API never stops
  the existing handlers registering. The skill lint holds the tree to the
  shape this assumes: front matter `name` equal to its directory, directory
  names in `[a-z0-9-]`, a one-line non-empty `description`, no skill and
  command sharing a name, `plugin.json`'s name equal to the marketplace
  entry's. Accepted: bare `/plan`, `/handoff`, `/setup` and `/review` still
  run omp's own; `/skill:<name>` keeps working beside `/ele:<name>`; `/`
  grows by one row per skill; where `input` does not fire, as in print mode,
  a typed `/ele:setup` gets only its command's warning; nothing in `task check` runs omp, so a live check is the
  proof (decided 2026-12-09 by the user)
  - rejected: the extension and docs change alone, with no lint rules,
    because nothing would check that the tree keeps the names and charset
    the rewrite assumes
  - rejected: also embedding `plugin/` into the binary (`go:embed` in a new
    root package) so `internal/transcript` derives `eleSkills` and
    `eleAgents`, because a test already fails when those lists drift from
    the tree, and the embed adds a root package and skill text to the
    binary while the binary still knows only its own build's skills
  - rejected: renaming skills or adding `plugin/commands/<name>.md`
    wrappers, because a wrapper's body reaches the model as text rather
    than running the skill, and a rename changes Claude Code's names too
- Live checks under omp follow the `omp-live-check` runbook: the clone's
  build and `plugin/` with the installed plugin hidden and a throwaway data
  directory; a check of anything the `input` event drives runs in an
  interactive omp session, since print mode fires no `input`; only the
  results written under an item count toward its tick, since the runbook
  lives outside the repository
- The `session_stop` work runs as two handlers, `ele checkpoint gate` and
  `ele stop-check`, each inside omp's 30 s, run in that order by omp and
  their `additionalContext` concatenated (decided 2026-12-09 by the user)
  - rejected: one handler capping both calls to a shared 28 s, because
    stop-check loses time it uses on large sessions
  - rejected: one handler running both at once, because the two may race on
    the session file
- Harness detection when one harness runs inside the other is designed only
  after a live probe of both nestings; the user approves the design, which
  goes here as a Decision before harness-pick builds it (decided 2026-12-09
  by the user)
  - rejected: setting `ELE_HARNESS=omp` in `session_start` now, because a
    Claude Code started inside that omp's shell would inherit it
  - rejected: preferring the harness whose per-call variable is freshest,
    because it needs the probe anyway
- Plan items as omp todos: under omp, plan pickup has the model write the
  item's steps with omp's `todo` tool. An ele todo backend, active only once
  the user sets `todo.backend` to it, implements `replace` alone and never
  `apply`, so it can never block omp saving a todo; it records the picked-up
  item and its completed steps in ele's state, and records nothing with no
  pickup in hand. The next `ele:checkpoint`, or a pickup, proposes one dated
  progress line from them through the question tool (decided 2026-12-09 by
  the user)
  - rejected: seeding the todos with no backend, because nothing flows back
  - rejected: the backend proposing a line itself through `pi.sendMessage`,
    because it asks once per step
  - rejected: an `apply` handler, because one that errors, times out or
    refuses stops omp saving any todo, so a broken ele build would freeze
    the user's todos
- Compaction context: a `session.compacting` handler adds the active plan's
  next item and the handoff this session took up, the one its start block
  showed, to `/compact` and auto-compaction; it never carries a pending
  handoff and never writes `shown`, so design.md's Session handoff is
  unchanged; the spec says omp's `snapcompact` and `handoff` methods,
  `/handoff` among them, ignore the context (decided 2026-12-09 by the user)
  - rejected: the whole start block, because it bloats every summary
  - rejected: the plan's next item only, because a session working from a
    handoff loses it at compaction
  - rejected: the project's pending handoffs, because design.md keeps them
    for a startup or clear source and the dated-candidates trial measures
    how they are shown
- omp-replay records each omp Stop as it happens: the `session_stop`
  handler logs it as an ele event, and `ele stop-check --replay` reads those
  for omp sessions, placing only older ones (decided 2026-12-09 by the user)
  - rejected: placing Stops better from omp's own lines, because it stays
    approximate
  - rejected: both, because two items for sessions that age out of the
    replay window anyway
- omp eval cases are not this plan's: `task eval` runs only Claude Code, and
  a runner for omp is proposed as a plan candidate (decided 2026-12-09 by the
  user)

## Actions

- [x] ele-commands: build the skill-access Decision: `ele.ts` registers an
      `ele:<dir>` command per skill directory, rewrites a typed
      `/ele:<skill>` to `/skill:<skill>` on `input`, warns from each command
      handler, drops `userLine`; `omp/ele.test.ts` covers registration, the
      rewrite (anchored, known skills only, commands and subagents left
      alone), the fallback, loading with `registerCommand` absent, and the
      start message keeping `/ele:setup`; the skill lint gains the
      Decision's rules; `harness.md`, design.md's omp Integration bullet,
      `stop-check.md`, `checkpoint-and-ticket-audit.md` (a typed
      `/ele:checkpoint` or `/skill:checkpoint`) and `CONTRIBUTING.md` say
      `/ele:<name>` works under omp
  - as of 2026-12-09, premise check before the build: every code claim
    held. `ele.ts`, at `plugin/hooks/pre/ele.ts`, had 8 `on` handlers and
    `sendMessage`, no `registerCommand`; its `skills` set already listed
    the 16 skill directories, `guarded` wrapped handler calls but not
    registration, and no skill front matter reader existed. `omp/ele.test.ts`
    runs under `task test-omp`, inside `task check`. `internal/skilllint`
    had none of the Decision's rules and the tree already met each.
    `harness.md`, design.md's omp Integration bullet, `stop-check.md` and
    `checkpoint-and-ticket-audit.md` said `/skill:`; `CONTRIBUTING.md` said
    neither form
  - as of 2026-12-09, the `ele events` clause hangs on omp's `skill-prompt`
    custom message, not on typed text: `internal/transcript`
    `Format.customMessage` makes the `/ele:checkpoint` command event from
    its `details.name`, and a plain user line gives none, while
    `internal/checkpoint` `skillInvoked` matches a typed `/ele:checkpoint`
    either way
  - as of 2026-12-09, omp 19.4.9 interactive, a throwaway extension beside
    a copy of `plugin/` registering `ele:plan` and an `input` rewrite of
    `/ele:plan` to `/skill:plan`: typing `/ele` listed `ele:plan` among
    `ele:checkpoint-stats` and `ele:ticket-claims`, described by the
    registration; `/ele:plan` typed, and `/ele:pl` with Enter on its row,
    each ran the plan skill, the command's handler never running. The
    transcript keeps no user line with the typed text: each run is a
    `skill-prompt` custom message named `plan`, and `ele events` showed
    each as a `command` event `ele:plan`, so `internal/transcript` needs no
    change for the `ele events` clause
  - as of 2026-12-09, built; `task check FORCE=1` and `task audit` pass, each
    new omp test and lint test seen red under a mutation of the code it
    covers. Live, omp 19.4.9 interactive per the live-check Decision, the
    clone's build and `plugin/`: typing `/ele` listed 18 `ele:` rows, the 16
    skill directories and 2 commands; `/ele:flag list` typed, and `ele:flag`
    picked with Tab then `list`, each ran the flag skill with `list`;
    `/ele:plan` typed, and its row picked with Enter, each ran the plan
    skill; `/ele:checkpoint-stats` ran `ele checkpoint stats`; a typed
    `/ele:checkpoint` ran the skill, and `ele events --kind command` showed
    it as `ele:checkpoint`; no command handler's warning appeared. In print
    mode, which fires no `input`, `omp -p "/ele:setup now"` ran the
    command's handler, which printed its warning naming
    `/skill:setup now` on stderr: omp drops `ui.notify` there
  - done when `task check FORCE=1` passes with each new test seen red, and
    in a live omp session per the live-check Decision typing `/ele` lists
    one `ele:` row per skill directory and command, `/ele:plan` and
    `/ele:flag list` run their skills both typed and picked from the list,
    `/ele:checkpoint-stats` still runs its command, and a typed
    `/ele:checkpoint` shows in `ele events` as a checkpoint run
  - asserted in the ele-commands commit: `task check FORCE=1` passes, each
    new omp and skill lint test seen red under a mutation; live in omp
    19.4.9 interactive with the clone's build and `plugin/`, `/ele` listed
    18 `ele:` rows (16 skill directories, 2 commands), `/ele:flag list` and
    `/ele:plan` each ran their skill typed and picked from the list,
    `/ele:checkpoint-stats` ran its command, and a typed `/ele:checkpoint`
    showed in `ele events` as command `ele:checkpoint`; in print mode
    `/ele:setup` printed its warning on stderr
- [x] stop-handlers: split `ele.ts`'s `session_stop` handler into one for
      `ele checkpoint gate` and one for `ele stop-check`, the latter's
      subprocess timeout under omp's 30 s; design.md's omp Integration
      bullet, `stop-check.md` and `checkpoint-and-ticket-audit.md` say so
  - done when `task test-omp` passes with a test, seen red, that two
    `session_stop` handlers register and each returns its own text; and in
    a live `omp -p` session per the live-check Decision with a stub `ele` on
    `PATH` making the gate and stop-check each under 30 s but together over
    it, stop-check's text is seen dropped before the split and delivered
    after it; if it is not dropped before the split, that is written here as
    a dated line and the stop-handler Decision goes back to the user
  - as of 2026-12-16, premise check, omp 19.6.1 read from its binary: every
    code claim held. `plugin/hooks/pre/ele.ts` has one `session_stop`
    handler, `guarded`, looping `ele checkpoint gate` (10 s) then `ele
    stop-check` (30 s) through `run`, joining contexts with a blank line
    under `continue: true` and notifying each `message`; stop-check runs
    whatever the gate returns. omp's `runner.ts` times each handler call at
    30 s on its own (only `session_shutdown` 2 s, no setting but
    `tool_call`'s), drops a timed-out handler's result, runs an event's
    handlers in registration order, and joins `session_stop` results'
    `additionalContext` with a blank line under `continue: true`, so two
    handlers deliver what one does today
  - as of 2026-12-16: `omp/ele.test.ts`'s fake host keeps one handler per
    event (`handlers.set`), so a second `on("session_stop")` overwrites the
    first; the test needs a list per event, and the "keeps every handler"
    test compares event names only, so it misses a lost handler. Its stub
    `ele` cannot sleep
  - as of 2026-12-16: the before-split half of the done-when was seen live
    on 2026-12-14, omp 19.5.1 print mode, a stub `ele` with the gate at 8 s
    and stop-check at 25 s: omp printed `handler timed out after 30000ms`
    and the session file held neither text, the gate's included. The
    `omp-live-check` runbook has no stub-timing step, so the stub is this
    item's own. The three docs say the order and an advisory `continue` but
    no handler count or timeout; none is wrong, each gains the split
  - as of 2026-12-16, built: `ele.ts` registers a `session_stop` handler per
    command, the gate's at 10 s and stop-check's at 28 s; `omp/ele.test.ts`'s
    fake host keeps every handler per event, its stop test asserts two
    handlers each returning its own context, and its handler-list test counts
    `session_stop` twice, both red against HEAD's `ele.ts`. Live, omp 19.6.1
    `omp -p` from a throwaway repository with the installed plugin hidden per
    the runbook and a stub `ele` on `PATH` whose gate takes 8 s and
    stop-check 25 s, each printing a marker: HEAD's `plugin/` printed
    `handler timed out after 30000ms` and the session file held neither
    marker; the clone's `plugin/` timed nothing out, the session file held
    both, and the reply, asked to repeat any marker, gave the gate's then
    stop-check's, a blank line between
  - asserted in the stop-handlers commit: `task test-omp` passes, the
    two-handler stop test and the handler-list test red against HEAD's
    single handler and under mutation; live, omp 19.6.1 `omp -p` per the
    live-check Decision with a stub `ele` whose gate takes 8 s and
    stop-check 25 s: HEAD's `plugin/` timed the handler out and neither
    text reached the session file, the clone's delivered both, the gate's
    first
- [ ] nesting-probe: run omp from a Claude Code shell and Claude Code from
      an omp shell, each with and without `ELE_HARNESS` set from the
      extension's `session_start`, and record the env each harness's tool
      shells see (`CLAUDE_CODE_SESSION_ID`, `PI_SESSION_ID`, `OMPCODE`,
      `CLAUDECODE`, `OMP_BASH_SESSION`, `PI_TOOL_CALL_ID`, `ELE_HARNESS`,
      and `PI_SESSION_FILE` and `CLAUDE_CONFIG_DIR`, which internal/profile
      reads for the profile harness-pick's done-when checks)
  - as of 2026-12-28: `ele.ts` sets `ELE_HARNESS` only on its own subprocess
    env, never `process.env`, so the "with" runs need a throwaway extension
    variant
  - done when the env of each run is written under this item as dated
    lines, and the user has approved a harness-detection Decision that
    tells apart Claude Code alone, omp alone, omp inside Claude Code and
    Claude Code inside omp, or has ruled a case out of scope
- [ ] harness-pick: build the harness-detection Decision in
      `internal/harness` and `ele.ts`, and the harness descriptor with
      capability flags that `.documentation/specs/ele-direction.md` D9 and
      D15 name, replacing cmd/ele's harness branch sites and its direct
      `CLAUDE_*` reads, with design.md's Owners section updated
  - as of 2026-12-28: 11 harness branch sites in cmd/ele (context, planset,
    recall, runmode, runspawn, sessionstart, status, stopcheck) and direct
    `CLAUDE_CONFIG_DIR` or `CLAUDECODE` reads in checkpoint, run, profile and
    config; no descriptor exists. Ruled at the plan audit: harness-pick
    builds the descriptor, as the D9 decision says, and harness-contracts
    builds on it
  - blocked: nesting-probe
  - done when `task check FORCE=1` passes with a test per case the Decision
    covers, each seen red; a cmd/ele test, seen red, that no cmd/ele code
    outside the descriptor branches on the harness or reads `CLAUDE_*` or
    `CLAUDECODE` from the environment, a command string that sets one not
    counting as a read; and live, with `ELE_HOME` a throwaway directory,
    `ele remember --kind fact` run from the inner harness's shell files that
    harness's session id and profile, in each nesting the Decision covers
- [ ] async-results: translate omp's `async-result` custom message in
      `internal/transcript` `customMessage` as the agents' hand-back, with
      design.md's Transcripts and Mining updated
  - blocked: trim/cuts
  - once trim/cuts lands, the user rewords this done-when (ele-direction
    D14)
  - as of 2026-12-28: of 71 `async-result` lines in omp's session files, 50
    hand back a background `bash` job, 20 a `task` and 1 an `eval`, so the
    translation filters `details.jobs[].type == "task"`; mining matches a
    hand-back by its launch's tool-use id or a tool result's `agentId`,
    while omp's notice names the task and one omp `task` call becomes
    several `Agent` blocks sharing one call id, so a digest needs omp task
    names mapped to their launches first
  - done when a test over a hand-written omp transcript fixture, in the
    shape of omp's lines and holding no real session text, with an async
    launch and its `async-result`, passes, seen red; and an omp checkpoint
    run that launches reviewers, made under the live-check Decision, gives,
    once an hour old, through `ele mine --units <file> --digests <dir>
    checkpoint-runs`, a digest whose window closes at its report with the
    change and runs to its other limits with the build before it
- [ ] omp-replay: build the replay Decision: `ele.ts`'s `session_stop`
      handler logs each Stop as an ele event and `ele stop-check --replay`
      reads them for omp sessions, with `stop-check.md` and design.md's
      Events updated
  - as of 2026-12-10: from the gate-sessions review, log each Stop under
    `ctx.sessionManager.getSessionId()`, the id omp's Bash tool sets as
    `PI_SESSION_ID`, not the `session_stop` event's id, which omp 19.4.9
    replaces with a fresh UUID on a context reset (read from its bundle, not
    seen live), and say which id `--replay` matches its Stops against
  - next: grill at pickup what records a Stop: ele events are derived from
    transcripts at sync and no hook writes one, and `ele stop-check`
    already runs on every omp Stop, so the binary could record it with no
    `ele.ts` change; and whether replay reads omp subagent edits from
    `<stem>/*.jsonl` as the live hook does (cmd/ele `stopreplay.go` reads
    only `subagents/agent-*.jsonl.gz`), without which it cannot agree with
    the hook on every Stop (premise check, 2026-12-28)
  - done when `task check FORCE=1` passes with tests, seen red, for the
    logged Stop and for replay reading it; and `--replay` over omp sessions
    made after the change, under the live-check Decision, agrees with the
    hook on every Stop
- [ ] compaction-context: add the compaction Decision's `session.compacting`
      handler to `ele.ts`, guarded, feeding it from an `ele` command, with
      design.md's SessionStart injection and omp Integration bullet, and
      `docs/commands.md` for any new command, updated; design.md records
      that omp's `snapcompact` and `handoff` methods, `/handoff` among them,
      ignore it
  - as of 2026-12-30: the next: line below was written before this date
  - next: grill at pickup what tells the command the handoff this session
    took up: `notes.MarkShown` stores only a time, with no session, so it
    needs a record linking a session to a handoff (a change to design.md's
    Session handoff, which the compaction Decision keeps unchanged) or a
    reading of the `ele-session-start` message in the compacting messages
    (premise check, 2026-12-28)
  - done when `task check FORCE=1` passes with the new tests seen red, and
    in a live omp session per the live-check Decision, started on a handoff
    written for it and with an active plan, a `/compact` gives a summary
    naming the handoff and the plan's next item, where the same compaction
    with the handler off names neither the handoff nor the item beyond what
    the start block already put in context
- [ ] plan-todos: build the todo Decision: plan pickup under omp writes the
      item's steps with omp's `todo` tool; `ele.ts` registers, guarded, a
      watch-only todo backend recording the picked-up item's completed
      steps; `ele:checkpoint` and pickup propose one progress line from
      them; design.md's Plans and `docs/plans.md` say how to set
      `todo.backend`
  - blocked: plan-status/veto-list
  - after: 2027-01-07
  - as of 2026-12-28: the checkpoint's progress-line proposal changes the
    checkpoint's flow, so it waits past cost-after and edit-trial-result's
    windows (ele-direction D12); D1 has progress lines written only through
    `ele plan progress`, not built yet
  - next: grill at pickup what records "the picked-up item": `ele plan` has
    no pickup command and nothing outside a run tab marks an item picked up
    (premise check, 2026-12-28)
  - done when `task check FORCE=1` passes with tests, seen red, that the
    backend registers no `apply`, records nothing with no pickup in hand,
    and records a completed step against the picked-up item; and in a live
    omp session per the live-check Decision with `todo.backend` set for the
    check and unset after, both written under this item, a pickup lists the
    item's steps as todos, and after two are ticked the next checkpoint
    proposes one progress line naming them
- [ ] omp-live-paths: extend the `omp-live-check` runbook to the start
      block after `/clear` and compaction, no block on resume, the
      `omp-xdg` and `omp-xdg-<name>` layouts, and an ele skill's question
      shown as omp's `ask` form
  - done when each path has been run live, its result written under this
    item, the `ask` form showing the options in order with the answer
    reaching the skill, and a path that fails fixed in this item or written
    to the Inbox, dated
- [ ] test-omp-flake: `task test-omp`'s start-block test, omp/ele.test.ts "a
      new session gets ele's start block and the user its message", passes
      reliably from an agent session
  - as of 2026-12-28: from the inbox (2026-12-27, from super-agent
    run-comments' checkpoint gate): it timed out at 5000 ms with `sent`
    empty, ele's `ele-session-start` message never sent, in two of three
    runs that day, once in a full gate round and once in a clean `git
    archive` export of e899ec3 with nothing else running; the third, a full
    round at a2a2e7b, passed 19 of 19. An earlier timeout was put down to
    load (load average about 8.5, 2026-12-18), which the clean export run
    does not fit
  - done when a loop that goes red on the timeout shows its cause, written
    here; the cause is fixed, or the limit raised with the cause named in
    the test; and ten consecutive `task test-omp` runs from an agent session
    pass
- [ ] Fold each Decision through `/ele:plan-audit close
      .documentation/plans/omp-support.md`, then what this plan built and
      its out-of-scope lines as `Not doing:` into the spec, run `ele plan
      done .documentation/plans/omp-support.md`, and delete this plan

## Inbox

- 2026-12-28, from a plan audit, an open question of 2026-12-17 (omp
  19.6.1): on ele's omp inherit path a session model id holding a colon, a
  Bedrock id ending `-v1:0`, becomes `provider/id:0:high`; how omp parses
  that suffix is not checked

## Out of scope

- word clashes in skill text (ele's checkpoint and handoff against omp's
  `checkpoint` tool and `/handoff`): omp's `checkpoint` and `rewind` tools
  are off by default, `/handoff` is a user command and not a model tool, and
  no skill line was found telling the model to run either without naming
  ele's skill; returns if omp turns the tool on by default (ruled 2026-12-09,
  from the omp-support review loop)
