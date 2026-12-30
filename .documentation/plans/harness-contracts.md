---
kind: plan
created: 2026-12-30
spec: .documentation/specs/design.md
programme: claude-ephant:.documentation/specs/ele-direction.md
---

# harness-contracts

## Why

Every harness adapter today squeezes into Claude Code's undocumented
shapes: omp's hook events are rebuilt as Claude Code hook JSON, and omp's
session lines are rewritten into Claude Code transcript lines before ele's
readers parse them, so a change on Claude Code's side breaks every harness
at once. On omp-support/harness-pick's harness descriptor, this plan writes
ele's own contracts: a documented hook protocol with Claude Code's shape as
v1, an ele transcript event format with a reader per harness, a text
fallback for the question tool, and a memory-only mode for a harness whose
Stop hook cannot continue the turn or whose transcript ele cannot read
live.

## Requirements

- R5: support other harnesses, such as omp, and other models, such as GPT,
  in future iterations
  - done when:
    - a test fails a harness branch or `CLAUDE_*` read in `cmd/ele` outside
      the harness descriptor;
    - the ele hook protocol v1 and the ele transcript event format are
      documented, each with Claude Code and omp readers;
    - the question tool has a text fallback;
    - with a harness descriptor whose Stop continuation or live-transcript
      flag is off, ele runs memory only and says so once in the start block

## Context

- As of 2026-12-30: internal/harness holds only `Claude`, `Omp`,
  `Variable`, `Current`, `SessionID` and `SessionVariable`; no descriptor
  or capability flag exists. cmd/ele branches on the harness through
  internal/harness in context, planset, runmode, runspawn, sessionstart and
  status, and by transcript format (`format.Omp()`) in recall and
  stopcheck; it reads `CLAUDE_CONFIG_DIR` or `CLAUDECODE` in checkpoint,
  run and config, and internal/profile does both. omp-support/harness-pick
  builds the descriptor and the test R5's first clause names, and is itself
  `blocked: nesting-probe`
- As of 2026-12-30: hook input is decoded per command in Claude Code's
  shape: through cmd/ele `readHookInput` by `hookInput` (checkpoint),
  inline structs in `stopCheck`, `sessionStart` and `planAuditGate`, and
  `runHookInput`; by its own inline struct in `subagentModel` and in
  main.go's SessionEnd `sessionEnd`; and by `editCheck`'s own decoder.
  Output is `hookSpecificOutput` built by `stopOutput`, `continueWith`,
  `writeHookOutput`, `editFeedback`, `launchOutput`, a
  `permissionDecision` in runhook and `planAuditGate`'s deny through
  `toolOutput`. `plugin/hooks/hooks.json` wires eight
  Claude Code events; `plugin/hooks/pre/ele.ts`, the omp side, writes the
  same JSON for `session_start`, `session_switch`, `session_clear`,
  `session_compact`, `session_stop`, `session_shutdown`,
  `before_agent_start` and `before_subagent_spawn`, and reads back
  `additionalContext`, `systemMessage` and `updatedInput.model`
- As of 2026-12-30: internal/transcript `Entry` (`Command`, `Entrypoint`,
  `Kind`, `SessionID`, `Text`, `Timestamp`, `UUID`, `WorkingDirectory`) and
  internal/dto `TranscriptEvent` come from `transcript.Parse` of Claude Code
  lines; omp lines pass through `transcript.Format.Line`, which rewrites
  each into a Claude Code line (`claudeLine`, `claudeBlock`,
  `claudeAttachment`). The rewritten lines are also read raw, outside
  `Parse`: internal/checkpoint `renderTail` for the gate's tail, cmd/ele
  `lastContextTokens` through `transcript.ContextTokens`, recall's heading
  reader (`readTranscriptHeading`) and internal/mining's digest.
  internal/transcript `pickerTool`'s answers are read only by cmd/ele
  `saidCommit`, from a coordinator's raw Claude Code transcript. As of
  2026-12-30 `Format.Line` has 9 callers: cmd/ele `planAuditGate`,
  `readTranscriptHeading`, stopcheck (three), stopreplay,
  internal/checkpoint `renderTail`, internal/index's indexing loop and
  internal/mining's digest. `Entry` carries no usage, content blocks or
  tool-result answers. No page documents a hook protocol or transcript
  format; design.md Transcripts and Integration describe both translations
  in prose. No fixture session file exists beside cmd/ele's
  `stop-check.jsonl`
- As of 2026-12-30: `plugin/reference/asking.md` sends every question
  through the question tool and `plugin/reference/harness.md` maps it to
  AskUserQuestion or omp's `ask`; no fallback exists, and the start block
  has no line naming the question tool. rex-mode/rex-ask-start would add
  one, naming the question tool, and rex-mode/rex-palette-pick rewrites
  `asking.md`'s every-question rule. matt-pocock-port's Decisions have
  grill ask through the question tool, rejecting plain-chat rounds because
  the Stop hook and a run tab's coordinator read a question only from the
  tool. cmd/ele `stopCheck`'s state scan,
  internal/transcript `pickerTool`, internal/index and cmd/ele stopreplay
  read AskUserQuestion calls
- As of 2026-12-30: the gates rest on Stop continuation and the live
  transcript: internal/checkpoint `Gate` renders the transcript tail,
  `stopCheck` refuses input with no `transcript_path`, cmd/ele
  `planAuditGate` returns 1 without one and scans the live transcript, and
  `run hook stop` reads it. The start block is built in cmd/ele
  `sessionStart` and `writeSessionStart`, whose opening lines hold the sync
  stamp and the config line

## Decisions

- D9: ele-owned contracts before more harnesses, in this order:
  1. A harness descriptor with capability flags, replacing the harness
     branch sites in `cmd/ele` and the direct `CLAUDE_*` reads.
  2. A documented ele hook protocol, with Claude Code's shape as v1.
  3. An ele transcript event format, building on `transcript.Entry`.
  4. A text fallback for the question tool.

  A Codex adapter waits until a GPT need is real, and super-agent stays
  Claude Code and Rex only. Under a harness whose Stop hook cannot continue
  the turn, or whose transcript ele cannot read live, ele is memory only
  (notes, recall, the start block and the skills), and it says once at
  session start that the gates are off. Reason: every adapter today
  squeezes into Claude Code's undocumented line shape, so a change on
  Claude Code's side breaks every harness at once
  - rejected: parity across harnesses now, because Codex's transcript
    format and ask tool are unconfirmed
  - rejected: refusing to install where the gates cannot run, because most
    of ele's value outside this repository is memory
- D15: harness-contracts is blocked on omp-support/harness-pick, which
  builds the harness descriptor with capability flags, replacing the
  harness branch sites in `cmd/ele` and the direct `CLAUDE_*` reads.
  Detection itself still comes from omp-support's nesting probe. omp's
  `session_stop` can continue the turn, so omp keeps the full gates.
  Reason: omp-support's Decision has the user approve detection after a
  live probe, and D9 fixes only the shape
  - rejected: moving harness-pick into harness-contracts, because it would
    rewrite omp-support's items and Decision
- D20: each item updates the spec, the `docs/` page and any
  `plugin/reference/` file that describe its behaviour in the same change,
  each command or flag checked against `ele <command> --help`, as the
  repository's CLAUDE.md requires; each plan under `## Plans` names its
  pages, which the plan's draft carries into the items that change them.
  Each plan's last item reads its pages, and `docs/` for any command it
  changes, against a release carrying it, and lists the pages read and
  fixed in the plan, catching a page an item missed; plan-status's read is
  R7's, over R1 to R3. Reason: the same-change rule holds only where an
  item knows which pages describe its behaviour
  - rejected: a documentation item at the end of the programme, because
    the docs would describe replaced behaviour for as long as D12 and
    harness-pick hold items back, and items would leave their own updates
    to it
- This plan's pages, from the spec's Plans line:
  `.documentation/specs/checkpoint-and-ticket-audit.md`,
  `.documentation/specs/design.md`, `.documentation/specs/stop-check.md`,
  `.documentation/specs/super-agent.md`, `README.md`,
  `docs/checkpoint-and-ticket-audit.md`, `docs/commands.md`,
  `docs/data-and-privacy.md`, `docs/notes-and-recall.md`,
  `docs/super-agent.md`, `plugin/reference/asking.md`,
  `plugin/reference/harness.md`, and a new page under `docs/` for the hook
  protocol and the transcript event format
- The hook protocol's readers, in R5's words, are the two harness sides:
  Claude Code sends v1 as it is, and `ele.ts` writes omp's events into it.
  The protocol covers each event's stdin and stdout, the environment each
  command runs with and its exit codes
- Memory only keeps `ele session-start`, `ele sync`, `ele subagent-model`
  and the run tab's bash, edit and question guards, which need neither
  flag and fail closed; the checkpoint gate, `ele checkpoint snapshot` and
  `end`, stop-check, `ele plan audit-gate`, the other run hooks and
  edit-check exit 0 and silent. `ele run spawn` and `ele run mode` refuse
  a descriptor with either flag off, as D9 keeps super-agent to Claude
  Code and Rex. The start-block line says the gates are off and that
  notes are kept only through `/ele:remember` or `/ele:wrap`, since
  stop-check's notes ask is off too. It goes in the start block's
  `systemMessage` as well, so the user sees it
- The start-block lines this plan adds, the gates-off line and the asking
  line's text form, print on every session source and in a directory no
  owner covers, count toward the start block's budget and are never cut
- The question-tool fallback covers asking only, and only under a harness
  whose question flag is off; under every other, matt-pocock-port's
  decision that skills ask through the question tool stands. A question
  asked in text leaves no tool call, so the readers of AskUserQuestion
  calls (stop-check's state scan, the picker statistics, the index) count
  none for it. With the flag on, question-fallback prints nothing new:
  rex-ask-start's asking line is rex-mode's. With it off, the text form
  replaces that line, or stands alone where rex-ask-start has not landed,
  and no start-block instruction names the question tool; `asking.md` says
  a session with no asking line uses the question tool. Whichever of
  question-fallback and rex-palette-pick lands second reconciles
  `asking.md`

## Actions

### Contracts

Run `go test -count=1 ./internal/... ./cmd/ele/...` and `task test-omp`.
Read the new `docs/` page against the tests: each hook event's fields,
output, environment and exit codes, and each transcript event's fields, as
the tests hold them. Run the cmd/ele tests that inject a descriptor with
the question flag off, and with the Stop-continuation and live-transcript
flags off: the asking line names the text form; the start block says once
that the gates are off; the gate, stop-check and audit-gate exit 0 silent;
the run tab's guards still refuse; `ele run spawn` refuses. `git grep
'\.Line('` finds no caller of `transcript.Format.Line`.

- [ ] golden-fixtures: written fixture sessions of Claude Code and omp,
      and golden files of what today's readers make of each, landed before
      any reader changes
  - The fixtures hold every line kind today's omp tests exercise, a
    subagent transcript file, and a question tool call with its answer.
    The goldens hold the parsed events, as today's named `Entry` fields, a
    field added later taking a golden file of its own; the checkpoint
    gate's tail; stop-check's scan; the context tokens; the audit gate's
    verdict; stopreplay's output; the index's entries; recall's session
    title; and, on the Claude Code fixture only, the picker's answers;
    each from today's code
  - blocked: omp-support/harness-pick
  - done when `task check FORCE=1` and `task audit` pass with a test per
    reader comparing its output on each fixture to its golden file, each
    seen red by mutating the reader, omp's translation included, with the
    golden left as it is
- [ ] hook-protocol: one package defines ele hook protocol v1, Claude
      Code's hook input and output as ele reads and writes them, every hook
      command decoding through it, and a new `docs/` page documents it, with
      each event's environment and exit codes, Claude Code and omp's
      `ele.ts` as its two readers
  - Covers every decoder and output the Context lists; the page says how
    a protocol version is signalled, none meaning v1, and names the Claude
    Code and omp versions the fixtures come from, dated; if trim's
    version-handshake has landed, the page names its variable, and if not,
    version-handshake names it on landing
  - Pages: the new `docs/` page, `.documentation/specs/design.md`
    Integration, `README.md` (the page's link)
  - blocked: omp-support/harness-pick
  - done when `task check FORCE=1` and `task audit` pass with a test per
    hook event, each seen red, decoding a Claude Code payload and, where
    `ele.ts` builds one, its payload, taken from a fixture `ele.ts`'s own
    test asserts, into the v1 types, and a test per event's output; no
    cmd/ele hook command declares its own stdin shape; and the page lists
    each event's fields, output, environment and exit codes as the tests
    hold them, how a version is signalled and the dated source versions
- [ ] transcript-events: the ele transcript event format, built on
      `transcript.Entry`, documented on the new page, with a Claude Code
      reader and an omp reader each producing it directly, in place of
      omp's rewrite into Claude Code lines, which stays until
      transcript-callers
  - `Entry` gains the fields transcript-callers' callers read; async-results'
    `customMessage` translation moves into the omp reader, whichever of
    the two lands first
  - Pages: the new `docs/` page, `.documentation/specs/design.md`
    Transcripts, `docs/data-and-privacy.md`
  - blocked: golden-fixtures, hook-protocol
  - done when `task check FORCE=1` and `task audit` pass with every
    golden-fixtures golden unchanged and tests, each seen red, that each
    reader turns its harness's fixtures into the golden events; and the
    page lists each event's fields as the tests hold them
- [ ] transcript-callers: every caller of `Format.Line` moves onto the
      events, and `Format.Line` and the `claude*` rewriters are deleted
  - The callers are the audit gate, recall's session title, stop-check's
    three readers, stopreplay, the gate's tail and the index; mining's
    digest goes with trim/cuts. internal/transcript's omp tests move onto
    the omp reader, none dropped
  - Pages: `.documentation/specs/design.md` Transcripts,
    `docs/notes-and-recall.md`
  - blocked: transcript-events, trim/cuts
  - done when `task check FORCE=1` and `task audit` pass with every
    golden-fixtures golden unchanged, as many omp test cases as before,
    and no caller left of `Format.Line`, `claudeLine`, `claudeBlock` or
    `claudeAttachment`; and design.md Transcripts describes the readers in
    place of the rewrite
- [ ] question-fallback: a harness descriptor flag for the question tool,
      and with it off, skills ask in text, numbered, the recommendation
      first, as the start block's asking line and
      `plugin/reference/asking.md` say, as this plan's fallback decision
      words it
  - The flag joins harness-pick's descriptor; Claude Code and omp both set
    it on
  - Pages: `plugin/reference/asking.md`, `plugin/reference/harness.md`,
    `.documentation/specs/design.md` SessionStart injection
  - blocked: transcript-callers
  - done when `task check FORCE=1` and `task audit` pass with tests, each
    seen red, that with the flag on the start block is unchanged, and with
    it off, over a start block holding the plan, handoff and reminder
    sections and recall's other-owners line, the asking line gives the
    text form and no instruction names the question tool, on every session
    source and in a directory no owner covers, uncut; and
    `plugin/reference/asking.md` states the text form, what the user's
    typed reply is taken as, and that no asking line means the question
    tool
- [ ] memory-only: a harness descriptor whose Stop continuation or
      live-transcript flag is off runs memory only, as this plan's
      memory-only decision lists, and says so once in the start block
  - The two flags join harness-pick's descriptor where it has not built
    them; Claude Code and omp both keep the full gates
  - Pages: `.documentation/specs/design.md` SessionStart injection and
    Integration, `.documentation/specs/checkpoint-and-ticket-audit.md`,
    `.documentation/specs/stop-check.md`,
    `.documentation/specs/super-agent.md`, `README.md`,
    `docs/checkpoint-and-ticket-audit.md`, `docs/commands.md`,
    `docs/notes-and-recall.md`, `docs/super-agent.md`
  - blocked: omp-support/harness-pick
  - done when `task check FORCE=1` and `task audit` pass with tests, each
    seen red, that a descriptor with either flag off runs none of the hook
    commands the decision turns off, each exiting 0 and silent, keeps the
    run tab's bash, edit and question guards refusing, has `ele run spawn`
    and `ele run mode` refuse, and gives a start block saying once that the
    gates are off and how notes are kept, in its context and its
    `systemMessage`, on every session source and in a directory no owner
    covers, uncut; and Claude Code's and omp's descriptors keep every hook
    command

### Contracts, live

- [ ] contracts-live: under each harness, with the clone's plugin and build
      installed by the user, the new readers and hook protocol serve a
      session
  - blocked: transcript-callers
  - done when, under Claude Code and under omp, a phrase said in a session
    started on the clone's build is found by `/ele:recall` after a sync on
    that build, and one Stop is seen continued by `ele checkpoint gate` or
    `ele stop-check`

### Docs read

- [ ] contracts-docs-read: read this plan's pages, and `docs/commands.md`
      for every command the items changed, against a release carrying the
      items; seed a harness branch and a `CLAUDE_CONFIG_DIR` read outside
      the descriptor and see harness-pick's cmd/ele test fail on each; fix
      each page an item missed
  - blocked: question-fallback, memory-only, contracts-live
  - done when the release read and the pages read and fixed are listed
    here, and both seeds were seen to fail the test

### Close

- [ ] Fold each Decision through
      `/ele:plan-audit close .documentation/plans/harness-contracts.md`,
      then what this plan built and its out-of-scope lines as `Not doing:`
      into the spec, run
      `ele plan done .documentation/plans/harness-contracts.md`, and delete
      this plan

## Inbox

- 2026-12-30, from plan-review-asks/diff-verbatim's grill:
  `ele plan diff-gate` adds a PreToolUse `AskUserQuestion` decoder, an omp
  `tool_call` handler in `plugin/hooks/pre/ele.ts` for `ask`, and a deny
  output beside `ele plan audit-gate`'s; the Context's hook decoders,
  outputs and ele.ts event and read-back lists, which hook-protocol covers,
  need them, and the memory-only list the command, once diff-verbatim lands

## Out of scope
