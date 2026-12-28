---
kind: plan
created: 2026-12-16
spec: .documentation/specs/design.md
---

# Edit-time checks: the repository's mechanical checks, as advice

## Why

As of 2026-12-16, about 7% of the findings a checkpoint logs are mechanical:
ordering, format and wrap, pointers, lint. A quarter of those are made by a
fix, and most are found by a reviewer subagent, the dearest place to find
something a tool can see. Run when the edit is made, the same checks cost a
fraction of a second and their findings never reach a reviewer.

## Requirements

1. The repository's own formatter and linter, then ordering and wrap, run at
   edit time, once per batch and only for files they match, read from the CI
   manifest. The formatter is applied to the files a batch edited; every other
   check's output is advice to the model, and no edit is ever denied or held.
2. Off by default, opted into per owner. Where the repository has no CI
   manifest, the hook does nothing.
3. Each check's hints and rewrites are counted, with how often a hint was not
   acted on, and at the trial's end the user keeps or turns off each of the
   option's values on those counts.
4. Over a two-week trial against a baseline taken before it, in the
   repositories the hook ran in, findings in the mechanical classes (ordering,
   format and wrap, lint) at the gate, review and re-review, and those made by
   a fix, are lower, read per class; the result is written in the plan before
   the option's default is reconsidered.

## Context

Probes, each one headless `claude -p` session with hooks from a settings file
given by `--settings`, in a scratch directory:

- as of 2026-12-16 (Claude Code 2.1.345): a `PostToolBatch` hook fired once
  after a batch of three parallel Reads and once after a batch of three
  parallel Edits. Its input carried `cwd`, `session_id`, `transcript_path` and
  `tool_calls`, each call with `tool_name`, `tool_use_id`, `tool_input` and
  `tool_response`, so each edited file's path, and for a Read the file's
  content. Its `additionalContext` reached the model and the transcript
  recorded it as a `hook_additional_context` attachment named `PostToolBatch`
- as of 2026-12-16 (Claude Code 2.1.345): a `PostToolUse` hook with matcher
  `Edit|Write` fired once per successful Edit, three times for that batch, its
  context recorded under the name `PostToolUse:Edit`; in a second session it
  did not fire for an Edit that failed
- as of 2026-12-16 (Claude Code 2.1.345): a `PostToolUse` handler carrying
  `"if": "Edit(*.go)"` ran for the two `.go` files of the batch and not for
  the `.md` file
- as of 2026-12-16 (Claude Code 2.1.345): after a `PostToolUse` hook rewrote
  the file just edited, Claude Code told the model the hook had modified the
  file and to read it before an Edit aimed at a reformatted region. The next
  Edit, whose `old_string` held a line's old indent, failed with "String to
  replace not found in file"; an Edit whose `old_string` held no indent went
  through with no Read
- as of 2026-12-16 (Claude Code 2.1.345): after a `PostToolBatch` hook rewrote
  the file, the model received a note that the file had changed on disk since
  it was read, with the changed lines, and nothing naming a hook; the next
  Edit, its `old_string` holding nothing the hook changed, went through with
  no Read

Probes of a `PostToolBatch` hook in a throwaway plugin's `hooks/hooks.json`,
each one headless `claude -p` session loading it by `--plugin-dir`, with
`--setting-sources project` and permissions from a settings file given by
`--settings`, in a scratch directory:

- as of 2026-12-16 (Claude Code 2.1.345): from the plugin it fired once per
  batch, Read-only batches included, and once after a batch a subagent made,
  whose input carried the parent's `session_id` with `agent_id` and
  `agent_type` added; the batch holding the `Agent` call fired when the
  subagent returned. `cwd` came with symlinks resolved, `/private/tmp/…` for a
  session started in `/tmp/…`, as did `CLAUDE_PROJECT_DIR`, while the hook's
  `$PWD` was the unresolved path. The input also carried `prompt_id`,
  `permission_mode`, `model`, `effort` and `context_window`
- as of 2026-12-16 (Claude Code 2.1.345): the session offered no MultiEdit
  tool, its edit tools being Edit, Write and NotebookEdit; a Write call is
  listed with its path in `tool_input.file_path`, as an Edit is. The 2.1.295
  binary's strings name MultiEdit only in lists and maps of tool names, beside
  Write and Edit, and bind it to no tool-name constant as they do Edit, Write
  and NotebookEdit, so read from its strings and not run, 2.1.295 offers no
  MultiEdit tool either
- as of 2026-12-16 (Claude Code 2.1.345): each `tool_calls` entry holds only
  `tool_name`, `tool_use_id`, `tool_input` and `tool_response`, and
  `tool_response` is what the model received, with no error flag: a string
  for Read, Edit and Write, and an array of content blocks for an Agent call. A
  failed Edit, one the settings denied and one a `PreToolUse` hook refused by
  exit 2 are each listed beside the call that worked, their responses
  `<tool_use_error>String to replace not found in file.…`, `<tool_use_error>File
  is in a directory that is denied by your permission settings.…` and
  `PreToolUse:Edit hook error: [<command>]: <stderr>`; only a response
  starting `The file <path> has been updated successfully.` or `File created
  successfully at: <path>`, in some calls followed by a note in brackets that
  the file state is current, tells a call that changed its file
- as of 2026-12-16 (Claude Code 2.1.345): a `matcher` on the entry, `Edit|Write`
  in one session and `Bash` in another, did not narrow it: the hook fired
  after every batch, a batch of Reads included
- as of 2026-12-16 (Claude Code 2.1.345): its `additionalContext` reached the
  model after the line `PostToolBatch hook additional context:`, and the
  transcript recorded it as a `hook_additional_context` attachment named
  `PostToolBatch`. One of about 12,000 characters reached the model as a
  `<persisted-output>` block, "Output too large (11.8KB)", the path of the
  whole text under the session's `tool-results/` and a 2 KB preview
- as of 2026-12-16 (Claude Code 2.1.345): exit 1 was recorded as a
  `hook_non_blocking_error` holding its stderr, nothing reached the model and
  the turn went on. Exit 2 ended the turn: no further model request, its
  stderr recorded as `hook_stopped_continuation` naming the plugin, the
  edits the prompt asked for after it never made, and the `claude -p` run
  exiting 0 with an empty result. A hook over its `timeout` of 3 was recorded
  as `hook_cancelled` at 3.1 to 3.6 s, nothing reached the model, the turn went
  on, and the `sleep` child the hook started was gone by the run's end
- as of 2026-12-16 (Claude Code 2.1.345): a hook that exited 0 without reading
  its 230 KB input, from a batch of eight parallel Reads, was recorded as a
  success with no error, and the turn went on
- as of 2026-12-16 (Claude Code 2.1.345): after the plugin's hook rewrote an
  edited file, the model received "Note: <path> changed on disk since you last
  read it. That's usually deliberate, so take it as the current state rather
  than reverting it…", then the changed lines, naming no hook; the next Edit,
  its `old_string` holding the old indent, failed with "String to replace not
  found in file". After the hook wrote other bytes and then the file's own
  bytes back, the model received no note and the next Edit went through
- as of 2026-12-16: the installed `ele`, which has no `edit-check`, exits 2
  given `ele edit-check`, so an entry calling it bare would end the turn after
  every batch where the installed `ele` is older than the plugin
- as of 2026-12-16: the `@anthropic-ai/claude-code-darwin-arm64` binaries of
  2.1.295 and 2.1.327 from npm each hold `hook_event_name:"PostToolBatch"` and
  "Execution stopped by PostToolBatch hook", read from their strings, not run,
  so 2.1.295, 2.1.327 and the installed 2.1.345 all have the event, and the
  first version with it, at or below the 2.1.295 floor, was not looked for.
  What a version without the event does with a plugin naming it not checked:
  each of the three versions read has the event. 2.1.295 not run live: by the
  user's ruling, an old binary run against the real `~/.claude` was a risk the
  strings made unneeded

The checkpoint log, read 2026-12-16, 2,841 records from 2026-10-15, classes
matched by anchored patterns over the free-text `category`, good to about one
part in five:

- as of 2026-12-16: 1,762 of 24,098 findings (7.3%) fall in the four classes:
  ordering 924, format and wrap 506, pointers 232, lint 100. From 2026-11-16,
  807 of 11,323 (7.1%)
- as of 2026-12-16: 432 of the 1,762 carry `origin: fix`, 229 of them format
  and wrap; from 2026-11-16, 213 of 807
- as of 2026-12-16: ordering was found at review 776 times, at re-review 147
  and at the gate once; lint at the gate 87 times of 100; format and wrap at
  review 258, re-review 213 and the gate 35
- as of 2026-12-16: of the 924 ordering findings, 646 have a summary about
  alphabetical or sorted order; 39 came from the bugs reviewer and those
  sampled were about the order of steps. Of the 232 pointer findings about 142
  carry a label a pattern could detect
- as of 2026-12-16: a log line carries its repository and no owner; the one
  log holds every owner's checkpoints

The code and the tools:

- as of 2026-12-16: `plugin/hooks/hooks.json` registers no `PostToolUse` or
  `PostToolBatch` hook and no entry carries an `if` field. Every ele hook
  reads its input through `cmd/ele`'s `readHookInput`, at most 1 MiB. Every
  entry but session-start and sync turns a failure into an exit code: the run
  tab's question hook and two guards into exit 2, the rest into exit 1.
  SessionStart, the Stop hooks and the run tab's prompt hook return
  `additionalContext`; no hook does after a tool call
- as of 2026-12-18, before edit-hook: of non-test code, only
  `internal/checkpoint` `runTests`, behind `ele mutate`, runs a subprocess
  under a deadline, killing its process group at the limit; none runs a
  formatter or a linter. edit-hook adds `internal/editcheck` `runCommand`
- as of 2026-12-16: `internal/config` `Options` has a global value with an
  override per owner or, for an option marked `ByProfile`, per profile, and
  `ele config set` changes the global value unless `--owner` or, for a
  `ByProfile` option, `--profile` is given; its kinds are boolean, choice,
  folder, integer and path. `auto_note_writes` is off by default, set per
  owner and read in-process by `stop-check`; `cmd/ele`'s
  `TestRunStopCheckReasonFollowsAutoNoteWrites` covers it for this owner and
  another
- as of 2026-12-16: `internal/index` `GitRoot` walks a path up to its
  checkout's root, a linked worktree's being its own, and returns the
  directory it was given where none is above it; `Projects.Resolve` gives a
  directory's project and owner. `internal/checkpoint`'s `repositoryPath`
  makes a path relative to a root it is given, symlinks resolved
- as of 2026-12-16: `cmd/ele`'s `eleIsWork` counts any `ele` subcommand typed
  in Bash as work unless `eleNotWork` lists it
- as of 2026-12-16: `internal/transcript` records a hook's
  `additionalContext`, other than a Stop hook's, as an `injection` event named
  for the hook, with its bytes and no content, and `ele usage` sums those
  bytes per name. It records a failed tool call as a `tool-error` event with
  the error's text, which `ele events --kind tool-error --name Edit` lists.
  Nothing records which rule a hook fired or what the model did next, outside
  the checkpoint gate's `disputed` attribute
- as of 2026-12-16: `cmd/ele`'s `backupParts` copies the data directory's
  `logs/` whole; stop-check keeps one state file per session, removed after 7
  days. Session-start, the checkpoint gate and snapshot, and stop-check record
  their build under `hook-versions/` when it changes, and the stop-check spec
  lists what `eleNotWork` holds, as of 2026-12-18 short of `checkpoint`'s `ci`,
  `conventions` and `regate`
- A spec fact dated 2026-10-23, measured on the start block: Claude Code shows
  the model a 2,000-character preview of hook output past 10,000 characters,
  and the start block is cut at 9,500 UTF-16 units
- as of 2026-12-16: of this repository's CI checks, `gofmt -s -l`, `go vet`,
  `go vet` with the `shadow` tool, `staticcheck` and `rumdl check` bear on
  format and lint for Go and Markdown, beside `shellcheck` and `actionlint`,
  and each only lists what it finds; `gofmt -s -l` exits 0 on an unformatted
  file, and `staticcheck` runs with `-f stylish`, which names a file once and
  prints its findings beneath without the path. The commands that rewrite,
  `gofmt -s -w` and `rumdl fmt`, are in `task format`, which CI does not run.
  `.rumdl.toml` turns line width off and holds an exclude list and ignores
  keyed by path; `rumdl fmt` given an excluded file by name left it alone, and
  `rumdl check` on a clean file exits 0 and prints a line of success naming no
  file (rumdl 0.3.2). No check covers ordering or wrap
- as of 2026-12-16, warm caches, one run each: `gofmt -s -l` on one file took
  0.01 s, `rumdl check` on one file 0.04 s, `go vet` on one package 0.32 s,
  `go vet` with `shadow` on one package 0.16 s, `staticcheck` on one package
  0.25 to 0.30 s. Cold runs not checked
- as of 2026-12-16: `README.md` gives Claude Code 2.1.295 as the oldest
  supported; Claude Code's changelog first names `PostToolBatch` under
  2.1.328, where it says the event receives most calls refused before they
  ran, not marked as refused
- as of 2026-12-18: `plugin/skills/checkpoint/SKILL.md` is 490 lines and
  `internal/skilllint` refuses a skill of 500
- as of 2026-12-16: `plugin/hooks/pre/ele.ts`, the omp extension, registers no
  handler for a tool call or its result
- as of 2026-12-18: checkpoint-cost's ci-manifest item stores per check, among
  other fields, a name, a command, a kind (build, format, lint, test or
  other), what it reads and a per-package form its reruns use, and prints a
  stored list back until a hash of the CI and task files moves;
  edit-manifest-forms added the hook's edit entries beside the checks, each
  a fix, file or package form, under forms 1. Its log-vocabulary item
  has a gate finding's line carry its check's name. gate-sessions rejected a
  ledger written by tool hooks for starting one or two `ele` processes per
  tool call at a cost not measured

## Decisions

- One `PostToolBatch` hook carries every check: it runs once however many
  edits a batch holds, so one lint run per package and one hint, and its
  context has a name of its own in `ele usage`. The file match is made in the
  binary from the manifest, `hooks.json` being static
  - rejected: a `PostToolUse` handler per file kind with `if`, because three
    parallel edits start three processes and three lint runs of one package,
    and the kinds would be fixed in the plugin rather than read from the
    repository
- The hook formats in place and lints as advice. It keeps a file's bytes, runs
  the format check's fixing form on the file where it lies, and keeps the
  result only where every hunk the formatter changed touches or adjoins a line
  that already differs from the file's HEAD version, or the file is new;
  otherwise it puts the bytes back, where the file still holds what the
  formatter left, and names the file in the hint; a formatter that fails, by
  the exit statuses its form is stored with, or is stopped at its limit has
  the bytes put back whatever the file holds, a half-written file being the
  worse outcome. So the hook rewrites only around lines already changed since
  HEAD, as when a new field realigns its neighbours, and the tool reads its
  own configuration for the path. Two costs are taken: an `ele` killed after
  the formatter ran and before the bytes are put back leaves the formatter's
  result, and another writer's change made while a formatter that failed or
  was stopped ran is lost. ele's own two checks read the file after any
  fixing. With `lint` on, what each check reports for the edited files after
  that goes back as the hint, with no fix flag. A further cost is a file
  changing under the session, which Claude Code announces, and now and then an
  Edit that fails once on a re-indented line
  - rejected: reporting what the formatter would change, because it spends a
    hint and a tool call on every unformatted edit and works only where the
    model acts on it
  - rejected: judging a copy of the HEAD version with the check, because a
    tool configured by path judges a copy elsewhere by other rules, and a
    check that only lists has no exit status to read
- The checks are read from checkpoint-cost's manifest and from nowhere else.
  The manifest gains a list of the hook's entries beside the gate's checks,
  each a name, the file suffixes it takes and one of three forms: a fixing
  form that rewrites the files it is given, a file form that checks them, or
  a package form that checks the packages it is given. A form that checks
  must print one finding per line naming its file. The gate's checks, and the
  per-package form their reruns use, are left as they are. The session that
  derives the list finds the forms in the repository's task files, as it
  finds the rest. A tool with no such form gets no entry, and a manifest
  stored before the forms existed is stale for the hook. The binary reads no
  CI or task file; a repository whose manifest is missing or stale gets
  nothing from the hook, ele's own checks included
  - rejected: the forms on each gate check, because a repository's CI runs
    its linters under one whole-tree check and its formatter under none, as
    this one's `task lint` and `task format` do, so one check would carry
    several forms of a kind and the fixing forms no check
  - rejected: splitting a whole-tree check into one check per tool, with a
    format check, because the gate would then run commands CI does not run
    as CI runs them, renaming gate-run and regate's checks, and would run the
    formatter
- What bounds the commands the hook runs: only `ele checkpoint ci` writes a
  manifest; each command is one the checkpoint's gate or formatter step
  already runs in that repository; a manifest whose hashes have moved is not
  used; and the owner opted in. The hook does nothing in a run tab, whose Bash
  guard its commands would run outside
- The option is read for the owner of each edited file's repository, not of
  the session's directory, and has no global value: `ele config set` refuses
  it without `--owner`, a value written into the file by hand is not read, and
  a file in a repository no owner covers is left alone. A stored member the
  binary no longer takes is dropped on read and named by `ele config list`, so
  retiring a value resets nothing. So nothing is formatted or linted in a
  repository whose owner has not opted in
- ele ships two checks of its own, ordering and wrap, each a value of the
  option beside `format` and `lint`, so each is turned on, measured and
  retired alone. They are the early copy of a rule: the repository's CI owns a
  rule a team wants, and for a work repository the rule is proposed to the
  team by the user, never installed by ele
- Every hint is logged by ele, and the user retires a check. A hint is
  repeated when the same check reports the same finding, by its fingerprint,
  for the same file at a later batch of the session that edits the file; a
  repeated finding is logged and not sent again, so an ignored hint costs its
  bytes once. A finding leaves the session's held set at a later batch editing
  its file where its check ran to the end, its output was read and the finding
  is gone; `ele session-start` clears the held findings at a compaction, the
  model having lost the hint. Not acted on is the share, among hints whose
  file the session edited again, still standing at the session's last batch
  editing the file where its check ran and was read, with the hints whose file
  it never edited again counted beside it. A file left unformatted is a hint
  like any other, by check and file. The report prints the figures per check
  and changes nothing
  - rejected: ele turning a check off past a threshold, because a check could
    vanish on one noisy fortnight
  - rejected: judging by the checkpoint log alone, because it cannot tell an
    ignored hint from a check that never fired
- The option is off by default. The user turned all four values on for the
  personal owner on 2026-12-18, the date the trial counts from; a test, a
  headless run or a timing that needs it on uses a data directory of its
  own. Where no owner has it set, `ele edit-check` leaves before reading its
  input, and that path's cost is measured under a limit the user sets before
  the `hooks.json` entry lands: the process started after every batch is the
  cost gate-sessions would not pay unmeasured
- The trial runs from 2026-12-18, when the option went on for the personal
  owner, overlapping checkpoint-cost's cost-after window rather than following
  it; cost-after names the option among the reasons outside its plan for what
  moved, and those sessions stay in (ruled by the user 2026-12-18, written
  under checkpoint-cost/cost-after). The baseline is the 14 days before the
  option is turned on; both windows are read by one command. The 2026-12-16
  reading above is the earlier, rougher one
  - rejected: starting the trial after cost-after's 14 days, the first
    ordering, because the option went on before cost-after's window opened
  - as of 2026-12-26: the hyve owner has the option too, in effect since
    2026-12-18; ruled by the user that day, the trial reads the repositories
    edit-trial-start names, not every repository the hint log shows
- The hook never holds a session up: each check has 5 seconds and the checks
  of one call 10, under a hook `timeout` of 15; a check that runs over its own
  5 is stopped with its children, logged, left out and not run again in that
  session; one that fails to start, or is cut short by the call's limit, is
  logged and left out; and the command exits 0 with no output on any error of
  its own. What the entry does where the installed `ele` lacks the command
  follows the probe's exit facts
- Where the user stops the work at one of its checks, the cost over the limit,
  a check's sampled share too low or the trial called off, the items that can
  no longer be done move to Out of scope with the ruling, so the plan can
  close
- Claude Code first; the omp half is its own item, built only where the trial
  keeps the hook

## Actions

- [x] edit-probe-plugin: probe the facts Context lists as not checked, with
      the hook in a plugin's `hooks/hooks.json` loaded by a headless session:
      whether `PostToolBatch` fires once per batch there and in a subagent,
      with which `session_id` and `cwd`; whether its input lists MultiEdit and
      Write calls with their paths; how an Edit that failed, one the user's
      settings denied and one a `PreToolUse` hook refused each show in
      `tool_calls`, and what in `tool_response` tells a call that changed its
      file; what its exit 1, exit 2 and time-out do to the turn; whether it
      takes a matcher; whether its `additionalContext` reaches the model, and
      past 10,000 characters whole or as a preview; what a hook that exits
      without reading a large input does; and what the model is told after the
      hook rewrites an edited file, after an Edit then aimed at a region it
      reformatted, and after it writes a file back with the bytes it had. From
      Claude Code's changelog and, where one can be run, an older version: the
      first version with the event, and what a version before it does with a
      plugin naming it
  - done when each has a dated Context line with the Claude Code version;
    firing from a plugin, the MultiEdit and Write paths, how a failed or
    refused call shows, the exit and time-out behaviour, an unread input and
    the note after a rewrite are each checked, or the one that could not be
    has gone to the user; any other says not checked with the reason; and a
    fact that undoes a Decision is put to the user before edit-hook starts
  - asserted in the edit-probe-plugin commit: headless `claude -p` runs of
    Claude Code 2.1.345 with a throwaway plugin's `PostToolBatch` hook, each
    Context fact read from the hook's logged input, the stream-json output and
    the session transcript, and `ele edit-check` run with the installed `ele`;
    2.1.295 and 2.1.327 read from their npm binaries' strings, neither run,
    2.1.295 by the user's ruling
  - as of 2026-12-16: premise check: the Context lines on the code hold.
    `plugin/hooks/hooks.json` has no `PostTool*` entry and no `if`;
    `cmd/ele`'s `readHookInput` decodes the first JSON value through a 1 MiB
    `LimitReader` and does not drain the rest of stdin; `cmd/ele`'s
    `blockBudget` is 9,500; `README.md` gives 2.1.295 as the floor;
    `plugin/hooks/pre/ele.ts` handles no tool call or result. The changelog
    names `PostToolBatch` only under 2.1.328, in a line about managed
    `PostToolUse` hooks, which dates no arrival; its unknown-event dialog line
    is under 2.1.332, for `PreSkillShellCommand` named in a settings file
  - as of 2026-12-16: only Claude Code 2.1.345 is installed here, and npm's
    cache holds none newer than 2.0.73, so no version from the 2.1.295 floor
    to 2.1.327 can be run without fetching one
- [x] edit-manifest-forms: `ele checkpoint ci` stores a list of the hook's
      entries beside the gate's checks, each a name, the file suffixes it
      takes and one of three forms: a fixing form that rewrites the files
      given to it and no others, a file form that checks the files given to
      it, or a package form that checks the packages given to it, the fixing
      and file forms each
      honouring the tool's own excludes for a file named to it. A file form
      and a package form print one finding per line naming its file, with the
      line's number after the path where the tool gives one. A fixing form is
      stored with the exit statuses that mean it ran, since a formatter that
      could not parse its file, as `gofmt`'s exit 2, must have the bytes put
      back. The gate's checks and the per-package form ci-manifest stores for
      reruns are not touched. The stored list
      carries a number saying it was derived with the forms asked for, and the
      printed list shows the forms and, for a list without the number, that
      the hook will not use it. A reference file of the checkpoint skill tells
      the session where to find the forms, the task or script that formats, to
      store a form whose output has that shape, `staticcheck -f text` for one,
      and to leave one out where the tool has none;
      `plugin/skills/checkpoint/SKILL.md` gains no net line
  - done when tests for a manifest with and without each form, one without the
    number printed as unused by the hook, and a stored fixing form printed
    back have each gone red once; a manifest derived for this repository holds
    entries with `gofmt -s -w` and `rumdl fmt` as fixing forms, `rumdl fmt`'s
    exit status with an unfixable finding left recorded here, `rumdl check`
    as a file form, and package forms for `go vet`, `shadow` and
    `staticcheck` whose output over a fixture names the file on each
    finding's line; the checkpoint spec's account of the manifest and
    `docs/checkpoint-and-ticket-audit.md` say what
    the three forms are, checked against `ele checkpoint ci --help`; and `task
    check FORCE=1` passes
  - as of 2026-12-18: premise check. Holds: `internal/checkpoint` `Check`
    stores `command`, `coverage`, `forced`, `kind`, `name`, `per_package`,
    `reads` and `whole_tree`, and `Manifest` no version or number;
    `Check.PerPackage` is read only by `planRound` and `regatePlanner`;
    `StoreManifest` decodes with unknown fields refused and `manifestProblems`
    refuses `hashes`, `listings` and `stored` from the session, so the forms
    number is the session's to write; `LoadManifest` ignores unknown fields,
    so a list stored before the forms loads with them empty;
    `plugin/skills/checkpoint/references/CI.md` is the reference the session
    derives the list from and names no form
  - as of 2026-12-18: does not hold. The stored list for this repository has
    no `format` check and one whole-tree `lint` check, `task lint`, which runs
    `gofmt -s -l`, `go vet`, `shadow`, `staticcheck`, `shellcheck`,
    `actionlint` and `rumdl check`, so forms per check put three package forms
    and a file form on one check and the fixing forms on none. `rumdl fmt`
    (0.3.2) exits 0 with an unfixable finding left and with only one, and has
    no option to exit otherwise; `gofmt -s -w` exits 2 on a parse error.
    `docs/commands.md` carries only the `ele checkpoint ci` usage line; the
    manifest prose for users is in `docs/checkpoint-and-ticket-audit.md`.
    `plugin/skills/checkpoint/SKILL.md` is 490 lines
  - as of 2026-12-18: tool output, scratch fixtures: `go vet`, `go vet
    -vettool=shadow`, `staticcheck -f text` and `rumdl check` each print
    `path:line:col:` on every finding; `staticcheck -f stylish` names the path
    once. Not checked: the directory `rumdl` prints paths relative to, and
    `staticcheck -f text`'s path form run from inside the module
  - as of 2026-12-18: the manifest stored for this repository holds six edit
    entries under forms 1: `gofmt -s -w {files}` and `rumdl fmt {files}` as
    fixes, each with ran exit 0; `rumdl check {files}` as a file form; `go
    vet`, `go vet -vettool=<GOBIN>/shadow` and `staticcheck -checks=all,-ST1000
    -f text -fail=all` as package forms. Run from a scratch module's root over
    a fixture, each package form printed `p/p.go:<line>:<col>:` on its one
    finding, exit 1; `rumdl check a.md` printed `a.md:<line>:<col>:` per
    finding, exit 1; `rumdl fmt a.md` (0.3.2) fixed an MD009 and left an
    MD057, exit 0
  - asserted in the edit-manifest-forms commit: `internal/checkpoint` tests
    store and print back a manifest holding each form, the fix with its ran
    statuses, print one without the forms number as unused by the hook, and
    refuse each malformed entry, each test red under a mutation of the rule it
    covers; this repository's manifest, stored with the clone build, prints
    six edit entries under forms 1; each package form and `rumdl check`, run
    over a scratch fixture, named `path:line:col` on every finding, and `rumdl
    fmt` exited 0 with an MD057 left; `rumdl check` and `rumdl fmt` given a
    file their config excludes each filtered it out, exit 0, the file
    unchanged, and `gofmt` has no excludes; the spec,
    `docs/checkpoint-and-ticket-audit.md` and the checkpoint skill's CI
    reference checked against `ele checkpoint ci --help`; the CI gate, `task
    check FORCE=1`'s checks and `task audit`, passed
- [x] edit-hook: `ele edit-check` runs from a `PostToolBatch` entry in
      `plugin/hooks/hooks.json`. A new option `edit_checks`, of a new list
      kind taking any of `format`, `lint`, `ordering` and `wrap` separated by
      commas, empty by default, set only per owner and refusing a value
      outside the four, says which checks run. Where no owner has it set the
      command leaves before reading its input and writes nothing, its build
      included; past that it records its build as stop-check does. Otherwise
      it reads the input, up to 16 MiB, and takes the Edit and Write calls
      the probe's facts show changed their file, finding each path's checkout
      by a `.git` above it and its root as git's toplevel, which keys the
      manifest and where the checks run, and its owner with
      `Projects.Resolve`; a subagent's batch is taken as the probe's facts
      allow. A file is dropped where no `.git` lies above it, no owner covers
      it, the option is empty for its owner, the repository has no current
      manifest carrying the forms number, or the session is a run tab. Per
      repository left, with `format` on, each edit entry with a fixing form
      whose suffixes take an edited file runs it over those files as the
      format Decision says. With `lint` on, each entry with a file form then
      runs it over the edited files its suffixes take, and each with a package
      form over the packages holding them, with no fix flag; an entry whose
      suffixes take no edited file is left out.
      Of a check's output the lines naming an edited file's path are kept; a
      run with no such line is clean for the edited files where it exits 0 or
      its output names some other file in that one-finding-per-line shape, and
      is unread and not hinted where it exits otherwise and names no file at
      all. The hint, one `additionalContext`, names each file a formatter
      rewrote, each file left unformatted and each line kept, worded as facts,
      and is cut at 9,500 UTF-16 units with a line saying how many were left
      out. The entry's wrapper follows the probe's exit facts
  - as of 2026-12-18: the forms now sit on the manifest's own list of hook
    entries, one form each, not on the gate's checks; "each check with a
    fixing form" and "each format or lint check" here read as those entries,
    and the wording is to settle at this item's premise check
  - as of 2026-12-18: a manifest stored before the forms makes `ele
    checkpoint ci` exit 0 with a line that the hook will not use it and
    `--refresh` re-derives it, never `re-derive`, so no checkpoint re-derives
    it unasked and the hook does nothing in that repository until a CI or
    task file moves; by the user's ruling, this item has `ele checkpoint ci`
    print `re-derive`, exit 1, for a manifest without forms 1 where the
    repository's owner has `edit_checks` set, and drops "not yet built" and
    "still to be built" from `docs/checkpoint-and-ticket-audit.md` and the
    checkpoint spec
  - as of 2026-12-18: premise check. Holds: `internal/config` has kinds
    boolean, choice, folder, integer and path and no list kind, and `Option`
    no owner-only field; `CheckScope` refuses only the wrong axis and runs for
    `get` too, so an owner-only rule there would refuse `get` without
    `--owner`; `cmd/ele` `readHookInput` decodes through a 1 MiB
    `hookInputLimit` shared by every hook, so 16 MiB needs a reader of its
    own; `recordHookVersion` takes the input's session id, so the build is
    recorded only once input is read; `stopCheck` reads a run tab from
    `ELE_RUN` alone; `internal/index` `GitRoot` returns its input where no
    `.git` lies above, and `Projects.Resolve` gives an owner outside any
    repository through a path rule, so the outside-a-repository drop is a
    `.git` check of its own; the manifest is keyed by `internal/checkpoint`
    `Root`, git's toplevel, inside `ReviewedFile`, and `LoadManifest` runs git;
    `editForms`, the `{files}` and `{packages}` placeholders and
    `EditEntry.form` are unexported, and `planRound` substitutes packages
    unquoted under `sh -c`; `internal/checkpoint` `runTests` holds the
    deadline and process-group kill to reuse; `cmd/ele` `utf16Units` counts
    the hint's units; `plugin/hooks/hooks.json` has no `PostTool*` entry, its
    wrappers end `|| exit 1` or `|| exit 2`, and its edit guard's matcher
    still names MultiEdit
  - as of 2026-12-18: to build, not stale: `config.Load` refuses the whole
    file on a known option of the wrong kind, every option then reading as
    its default, as design.md's Configuration says, so dropping a stored list
    member no longer taken while keeping the rest is new `Load` behaviour and
    a change to that rule; `cmd/ele` `offDefaults` and `ele config list`
    compare a value with its default by `==`, which panics on a `[]string`
    (not run), so a list value must compare or the comparison change. Not
    checked: whether Claude Code shows the user a hook's exit 1, which the
    wrapper choice rests on; what `datadir.Migrate`, run before every command,
    writes on the path with no owner opted in
  - asserted in the edit-hook commit: `internal/editcheck`, `internal/config`
    and `cmd/ele` tests at the package and command boundary, each new or
    changed one seen red under `ele mutate` but two: the odd call in the
    formats-and-hints batch, which no one-anchor mutation reverts, and the
    no-manifest case, which runs nothing by construction; `hooks.json` read
    by `cmd/ele`'s hooks test; headless `claude -p` sessions on Claude Code
    2.1.345 with the clone's plugin and build for the hint, the old `ele` and
    the timeout; the cost limit from 27 replays and 3 real sessions
  - as of 2026-12-18: the user set the limit for the path with no owner opted
    in: over 30 timed runs, a median of at most 25 ms and none over 100 ms.
    For scale, 30 runs of `ele config get auto_note_writes` took a median
    under 5 ms and at most 20 ms of wall time, no hook wrapper or spawn
    included
  - as of 2026-12-18: 30 timed runs of that path, under the limit: 27
    replays of an input captured from a real batch of three Reads (231,327
    bytes, each run fed it whole), through `sh -c` with the entry's exact
    command, took a median of 16.2 ms and at most 49.4 ms; 3 real `claude -p`
    sessions on 2.1.345 with the hook from a settings file, timed inside the
    hook command around `ele`, took 98, 51 and 35 ms, each span holding one
    perl start-up of 11 to 20 ms. None of the six transcripts holds a hook
    error; a silent PostToolBatch hook leaves no record there, so the first
    three, whose inputs were captured at 231,327 bytes each, gave no
    durations and were run again with the timer, the same prompt and files,
    their inputs not captured
  - as of 2026-12-18 (Claude Code 2.1.345, headless, the clone's plugin and
    build, `personal` opted in on a scratch copy of this repository): one
    Write of a file with a `%d` given a string and an extra space got one
    PostToolBatch `hook_additional_context`, naming the file formatted and a
    `go-vet` and a `staticcheck` line; the entry pointed at the release `ele`,
    which exits 2 on `edit-check`, and at a command sleeping past the
    15-second `timeout`, recorded `hook_cancelled` at 15,041 ms, each ended
    its turn as `success`. That batch was one Write; a second session's batch
    of two Edits to `cmd/ele/version.go` got the hint once, naming the file
    formatted and a `go-vet` and a `staticcheck` line, its Read batch none
  - as of 2026-12-18: left to edit-hint-log, whose state file it needs: a
    package run's held finding released once its file is clean, and a check
    not run again in the session. `ordering` and `wrap` are taken by the
    option and run nothing until their items
  - as of 2026-12-16: by edit-probe-plugin's Context, neither Claude Code
    2.1.345, seen live, nor the 2.1.295 floor, read from its strings, offers a
    MultiEdit tool; by the user's ruling, this item's pickup drops the
    MultiEdit call from its body and the MultiEdit test from its done-when
  - done when tests have each gone red once for: no owner with the option set
    and nothing read from input; `config set` refusing the option without
    `--owner`, and a fifth value; a global entry written by hand not read; a
    stored member no longer taken dropped, named by `ele config list`, and the
    other options kept; the option set for the session's owner and the edited
    file under another owner; a file no owner covers; a batch of Reads; input
    past 1 MiB holding one Edit still checked, and input past 16 MiB or
    malformed exiting 0; a Write call taken; `format` off
    rewriting nothing and `lint` off hinting nothing; a new file formatted
    whole; a failed and a refused Edit leaving their files untouched; a file
    outside any repository; a repository with no manifest, a stale one and one
    without the forms number; a run tab; a fixing form rewriting only the
    edited file of two unformatted ones; a formatter's hunk away from any line
    changed since HEAD put back and the file named; a realigned neighbour of
    an added field kept; a file another writer changed during a formatter that
    ran to its end left as it is; a fixing form that failed, and one killed at
    the time limit, each leaving the file's bytes as they were, the second
    with no child running; a file the tool excludes neither rewritten nor
    hinted; a check with no fixing form left out; a finding the formatter
    cannot fix hinted with `lint` on; a line for an unedited file of the same
    package left out; a clean run that prints a line naming no file read as
    clean; a failed run naming no file at all not hinted; a package run naming
    only an unedited file read, the edited file clean and its held finding
    released; a Markdown edit running no Go check; a hint past the size limit.
    Before the entry is added, the user has set, written here, the limit the
    path with no owner opted in must stay under, and 30 timed runs of that
    path sit here under it, 27 replaying an input captured from a batch of
    three large Reads and 3 from real sessions with a settings-file hook, each
    with the bytes of its input and no hook error in the transcript; over it,
    the entry is not added and the question goes to the user. A headless
    session with the plugin loaded and the option on receives the hint after a
    batch of two edits, once, a `go vet` or `staticcheck` line in it; one with
    the entry pointed at an `ele` lacking the command, and one whose command
    outlasts the `timeout`, each end their turn with no error shown and
    nothing held. `README.md` gives the first Claude Code version the probe
    confirms for the event as the oldest supported, or says what an older one
    does. `hooks.json`'s description, design.md's Integration, Events and
    Configuration, the last with how the option is resolved and what the start
    block shows for it, `docs/data-and-privacy.md`'s and `README.md`'s
    Options, and `docs/commands.md`'s command and Used by the skills and hooks
    row name the hook, the option, its list kind and its owner-only rule,
    checked against `ele edit-check --help`
- [x] edit-hint-log: `ele edit-check` appends to a log of its own under the
      data directory's `logs/`. One line per batch and repository that got
      past the option: date, session, the repository's root, project and
      owner, profile, each edited file, and how it ended, hinted, clean, or
      the reason it stopped; a batch stopped before any file is placed carries
      the owner of the process's working directory, or none, and no root or
      project. One line per finding hinted, file formatted, file left
      unformatted with its reason, and check left out, did not start, cut
      short, over its time or unread: those fields with the check, the file
      and the finding's fingerprint, a hash of the check, its message and,
      where the output gives a line number, the text of that line, never the
      number, so the log holds no source text. A session's fingerprints
      already hinted, by file, and its checks that ran over their own 5
      seconds, no other, are kept in a state file of its own, written by
      rename and removed after 7 days as stop-check's is; a finding found
      there is not hinted again and is logged as repeated, a finding leaves it
      as the Decision on logging hints says, and `ele session-start` at a
      compaction clears the findings and keeps the checks that ran over. `ele
      edit-check stats [--owner <name>] [--project <name>] [--since <date>]
      [--until <date>]`, for the working directory's owner unless told, each
      date in the forms `ele checkpoint stats --since` takes, `--project`
      matching the project `Projects.Resolve` gives a root, prints per check
      and repository: hints, hints whose file a later batch of the session
      edited, those still standing at the session's last such batch where the
      check ran and was read, and their share, files formatted, files left by
      reason, checks left out, not started, cut short, over their time or
      unread, and batches by how they ended. `edit-check stats` joins
      `eleNotWork`
  - done when tests for a finding hinted once and then held back, a finding
    whose line moved held back, a finding that changed hinted again, the same
    finding in another session hinted, a hint followed by a clean batch
    editing its file counted as edited again and not repeated, a hint whose
    file is never edited again counted apart, a hint fixed two batches later
    not counted as standing, a finding whose check did not run or was unread
    at a later batch still held and still standing, the held findings cleared
    and the checks that ran over kept at a compaction, a finding fixed and
    brought back hinted again, a file left unformatted held back at the next
    batch, a check that ran over not run again, one that did not start logged,
    one cut short by the call's limit logged and run again at the next batch,
    unread output logged, malformed input logged under the working directory's
    owner, a batch of two owners' files written as two lines, another owner's
    lines left out by default, and the stats' counts over a fixture log have
    each gone red once; design.md's Storage and Integration, with what
    session-start clears, the stop-check spec's not-work list,
    `docs/data-and-privacy.md`, its Backup section and `ele backup --help`
    name the log and the state file, and `docs/commands.md` says what the
    command prints, checked against `ele edit-check stats --help`
  - as of 2026-12-18: premise check at ad404db. `internal/editcheck`'s
    `Result` holds only `Findings`, `Formatted`, `Root` and `Unformatted`;
    each finding is the entry's name and the raw output line in one string,
    with no check field, line number or reason. `Run` and `format` drop a
    check that did not start, timed out or failed without a record, and
    cannot tell its own 5 seconds from the call's 10: `runCommand` returns no
    start for a passed deadline and a failed `Start` alike, and its limit is
    the lesser of the two. Unread is not built: lint's exit status is never
    read, so a failed run naming no file reads as clean. An entry whose
    suffixes take no edited file is skipped unrecorded. A file is left
    unformatted for two reasons, removed or a hunk away from the edit, both
    in one list. `Hint` cuts lines past its budget, so it must say which it
    sent before any is logged or held as hinted
  - as of 2026-12-18: `cmd/ele`'s `editCheck` resolves no working-directory
    owner and logs none of its early exits; `editRepositories` discards the
    project `Projects.Resolve` gives, and computes no profile (`noteProfile`
    gives one). `editCheck` refuses a positional argument, so `stats` needs
    dispatching first. stop-check's state is `stop-check/<session>.json`,
    written by `atomicfile.Write` with no lock, and removed after 7 days by
    `removeStaleStopState`, called only from `syncAll` and fixed to that
    directory. `sessionStart` clears nothing at a compaction; its `compact`
    branch is where the clear goes. `logs/` holds `checkpoints.jsonl`,
    appended by `internal/checkpoint`'s `Append` without a lock, and
    `ticket-audits.jsonl`, rewritten under a lock; `datadir.LogPath` names a
    log. `parseRange` and `parseDay` take `YYYY-MM-DD` and `Nd`. `backupParts`
    copies `logs/` whole and leaves out `stop-check/`; `ele backup --help`
    names what it copies and nothing it leaves out. The lint forms print
    `path:line:col:`, not checked by a run. Not checked: whether subagents'
    batches of one session run `ele edit-check` at once, racing the state
    file's rename
  - as of 2026-12-18: the stop-check spec's not-work list omits `ci`,
    `conventions` and `regate`, which `eleNotWork` holds for `checkpoint`
  - asserted in the edit-hint-log commit: `internal/editcheck` and `cmd/ele`
    tests at the package and command boundary, each new or changed one seen
    red under `ele mutate`; the docs the done-when names checked against `ele
    edit-check stats --help` and `ele backup --help`. No live Claude Code
    session was run for the log, the hold or the stats
- [x] edit-class-stats: `ele checkpoint stats --classes [--project <name>]...
      [--since <date>] [--until <date>]`, each date in the forms `ele
      checkpoint stats --since` takes, prints, for each of ordering, format
      and wrap, and lint, the findings by stage, by origin and by mode, with
      the count of checkpoints of each mode, and plain `ele checkpoint stats`
      takes `--project` too. A finding is placed by its category, from a
      mapping of log-vocabulary's list kept in the binary and printed, and a
      gate finding by its check's kind, which `ele checkpoint log` writes onto
      the line from the manifest as it validates the check's name; a gate
      finding whose line has no kind is counted as unplaced and the count
      printed. `--project` matches the project `Projects.Resolve` gives the
      line's repository. First the list is read: a class with no category in
      it goes to the user before anything is built
  - done when the mapping is written here; tests over a fixture log for a
    category in each class, one in none, a gate finding's kind written at the
    log and placed by it, one without a kind counted unplaced, the `--project`
    filter and the window have each gone red once; `docs/commands.md` and the
    checkpoint spec's Log bullet say what it prints, checked against `ele
    checkpoint stats --help`
  - as of 2026-12-23, premise check at c58c1fa: `cmd/ele` `checkpointStats`
    takes `--join`, `--no-sync`, `--since` and `--until`, dates as `parseDay`
    reads them (`YYYY-MM-DD` or `Nd`), and no `--project`; `StatsQuery.Project`
    feeds only the cost join. log-vocabulary's list is `internal/checkpoint`
    `categoryList`, 66 names; each class has exactly one: ordering `ordering`,
    format and wrap `formatting`, lint `lint`, the other 63 none. Edge cases
    to rule on purpose: `build-failure`, `comment-density`,
    `document-pointer`, `naming`, `test-convention`
  - as of 2026-12-23: `GateProblems` checks a gate finding's `check` against
    `storedCheckNames` and returns problems only; `Append` writes no kind, and
    `vocabularyProblems` refuses no unknown field, so a sent `kind` would be
    stored as written. Manifest kinds are `checkKinds`: `build`, `format`,
    `lint`, `other`, `test`, none `ordering` or `wrap`. A plan-check finding
    (`isPlanCheck`) has no manifest entry, so no kind. `index`
    `Projects.Resolve(directory)` returns project and owner, the project the
    base of `RepositoryRoot`. `parseFinding` reads no kind; review-scope runs
    are split from checkpoints in `WriteStats`
  - as of 2026-12-23: `internal/editcheck` check names `format`, `lint`,
    `ordering`, `wrap` match the classes by name only; nothing joins its log
    to checkpoint findings. Not checked: `ele checkpoint stats --help` run;
    whether `plugin/skills/checkpoint/references/LOG.md` or
    `plugin/commands/checkpoint-stats.md` describe stats output
  - ruled by the user, 2026-12-23: the mapping is ordering ← `ordering`,
    format and wrap ← `formatting`, lint ← `lint`, every other category none,
    the edge cases above included. A gate finding with a kind is placed by
    its kind alone, `format` to format and wrap, `lint` to lint, `build`,
    `test` and `other` to none; an `ele plan check` finding, which never has a
    kind, goes to none, not unplaced; `ele checkpoint log` overwrites a sent
    `kind` from the manifest. `--classes` counts checkpoints only, leaving
    review-scope runs out
  - asserted in the edit-class-stats commit: `internal/checkpoint`
    `WriteClasses`, `WriteStats` `--project`, `GateProblems` and `WithKinds`
    tests at the package boundary, and `cmd/ele` `checkpoint log` and `stats`
    tests at the command boundary, each new test seen red under `ele mutate`;
    `docs/commands.md`, `docs/improving-ele.md`,
    `docs/checkpoint-and-ticket-audit.md` and the spec's Log bullet checked
    against `ele checkpoint stats --help`; a clone build's `--classes --project
    claude-ephant --since 14d` over the real log printed 161 checkpoints,
    format and wrap 59, lint 0, ordering 97, none 2631, and 23 gate findings
    unplaced, since no logged gate finding carries a kind yet
- [x] edit-ordering: the `ordering` check, ele's own, for Go files: top-level
      functions, a type's methods, a struct's fields and an interface's
      methods, read with `go/ast`. It hints only for a list that was in byte
      order in the file's HEAD version and is not after the batch, naming the
      first element out of place; a new file's lists are checked whole. First,
      50 of the log's ordering findings in the personal owner's repositories,
      drawn at random, are read against this rule and counted here as caught,
      not caught or cannot tell; caught under a third of the first two, the
      check goes to the user before it is built
  - done when the three counts are written here; tests for a field appended
    out of order, a list already unsorted at HEAD left alone, a new file, and
    a file that does not parse giving no hint have each gone red once; a test
    through `ele edit-check` has gone red once for `ordering` on giving the
    hint and its log line and `ordering` off giving neither; replayed over the
    last 20 commits of this repository that touch a Go file, each against its
    parent, the hints and any a reader would call wrong are counted here;
    design.md's Integration and `docs/` give the rule, and say it is the early
    copy of a rule the repository's own lint should hold where a team wants it
  - as of 2026-12-18, premise check: `ordering` runs nothing yet; it is only
    an `internal/config` `edit_checks` choice, whose Description and
    `docs/data-and-privacy.md`'s row say it runs nothing, both to change. It
    plugs into `internal/editcheck` `Run` as a branch beside `CheckFormat` and
    `CheckLint`, after format, with its own `CheckRun` since it has no
    `EditEntry`; `Hint`, `Lines` and `WriteStats` carry it by `CheckRun.Name`.
    `cmd/ele` `checkRepositories` skips a repository with no current manifest
    before `Run`, so `ordering` runs only where one exists, as the Decisions
    say. HEAD is read already by `internal/editcheck` `keep` (`git show
    HEAD:<name>`, new-file test by `git status --porcelain`); no exported git
    helper exists. `go/ast` and `go/parser` are imported nowhere yet
  - as of 2026-12-18, the sample: "the log" is the checkpoint log
    (`internal/datadir` `CheckpointLog`); a finding carries `category` and
    `summary` but no file or line, and a record carries `repository` but no
    owner, so the personal owner's repositories are resolved through the owner
    map and each finding is judged from its summary alone. No command lists
    findings by class or repository; `ele checkpoint stats` takes neither.
    Expect many "cannot tell"
  - as of 2026-12-18, the sample: 292 ordering findings in the personal
    owner's repositories (category `ordering`, `order`, `unsorted-*` or a
    `field`, `test`, `declaration`, `const`, `key`, `import` or `test-table`
    `-order`; 252 in this repository), 50 drawn at random, each judged from
    its summary. Caught 12, not caught 35, cannot tell 3: caught is 12 of 47,
    under a third, so the check goes to the user. Of the 35: 12 test-table
    rows, 12 not Go (YAML, front matter, docs, prose, Python, logs), 5 plain
    top-level functions, 4 constants or data, 2 struct-literal keys. Whether
    each list was sorted at HEAD cannot be told from a summary, so caught is
    an upper bound. Taking every top-level function would make it 17 of 47
  - as of 2026-12-18, the user ruled to widen the rule from top-level Test
    functions to every top-level function, 17 of 47 on the sample
  - as of 2026-12-18, the replay: the last 20 commits touching a Go file, from
    32ce8cf to 531533d, each file the commit added or changed judged against
    its parent's version: 5 hints in 3 commits, none a reader would call wrong.
    `Relative` after `packages` in `internal/editcheck` `editcheck.go`,
    `anyEditChecks` after `editCheck` in `cmd/ele` `editcheck.go`, `parseDay`
    after `parseRange` in `cmd/ele` `recall.go`, `skillName` after `windowAt`
    in `internal/index` `windows.go`, and the helper `freeze` after `skillCall`
    in its test; each passed its checkpoint's review
  - asserted in the edit-ordering commit: the sample's three counts and the
    user's ruling to widen to every top-level function are written above;
    `internal/editcheck` tests for a field appended out of order, a list
    unsorted at HEAD left alone, a new file checked whole and a file that does
    not parse each went red under a mutation, as did the `cmd/ele` `ele
    edit-check` test for `ordering` on, the hint and its log line each alone,
    and off; the replay over the last 20 Go commits gave 5 hints, none wrong;
    design.md's Integration and `docs/commands.md` give the rule and call it
    the early copy of a repository lint rule. Every CI check passed on HEAD
    with this change laid over it, the working tree's `cmd/ele` not building on
    another session's work, but for lint's `actionlint` and `rumdl check`
    steps, which need a git checkout and passed in the working tree
- [x] edit-wrap: the `wrap` check, ele's own, for Markdown files. A file's
      width is the length of its longest prose line at HEAD once the longest
      tenth are set aside, rounded up to the next multiple of 10; where that
      is at most 100 columns, a prose line added or changed since HEAD that
      runs past it is hinted, by file and line, as is one, or the one before
      it, ragged: a paragraph line that could take the next line's first word
      within the width, unless it ends in a hard break. Tables, code blocks,
      headings, link definitions and, for the long-line rule, a line holding
      one unbreakable word are left out, as is a file new since HEAD. First,
      50 of the log's format and wrap findings in the personal owner's
      repositories, drawn at random, are read against this rule and counted
      here as caught, not caught or cannot tell; caught under a third of the
      first two, the check goes to the user before it is built
  - done when the three counts are written here; tests for a long added line,
    a long line in a table, a file whose width is over 100, a line of one long
    link, a file new since HEAD, a long line already there at HEAD, a ragged
    line, a ragged line ending in a hard break, and a line followed by a new
    list item have each gone red once; a test through `ele edit-check` has
    gone red once for `wrap` on giving the hint and its log line and `wrap`
    off giving neither; replayed over the last 20 commits of this repository
    that touch a plan file, each against its parent, the hints and any false
    one are counted here; design.md's Integration and `docs/` give the rule
  - as of 2026-12-18, premise check: `wrap` runs nothing yet; the
    `internal/config` `edit_checks` Description, `docs/data-and-privacy.md`'s
    row and README say so, and `hooks.json`'s description, design.md's
    Integration and `docs/commands.md`'s edit-check section describe the hook
    without it. It plugs into `internal/editcheck` `Run` as a branch beside
    `ordering`, a `.md` filter, its own `CheckRun` and a `wrap.go` modelled on
    `ordering.go`. The hook sees each file only after the batch, so an added
    line is one added or changed since HEAD, as `ordering` reads it, from
    `diffHunks` of the HEAD version against the file (not `keep`, which widens
    a deletion to its neighbours); likewise git tells a file new since HEAD,
    untracked or added, not one new in this batch. No Markdown parser is a
    dependency: `internal/plan` `Fenced` and `Heading` scan fences and
    headings, nothing in Go reads tables, link definitions or HTML comments,
    and plan files open with YAML front matter. No exported quantile helper
    exists beyond `internal/checkpoint` `Median`
  - as of 2026-12-18, widths measured over prose lines (front matter, fences,
    tables, headings, link definitions and one-word lines left out): every
    plan and `docs/` page keeps 80 columns at most for 99% of its lines, but
    its longest-tenth cut lands at 76 to 79 (`super-agent.md` 76,
    `edit-time-checks.md` 78), so the rule as written would hint a line of 79
    or 80 that the file's own wrap allows. Specs and skills run past 100 and
    are left out by the rule. The last 20 commits touching a plan file, 9582073
    to 6b7726f, add no plan file
  - as of 2026-12-18, the user ruled the width the longest-tenth cut rounded
    up to the next multiple of 10, so a file wrapping at 80 gets 80, and the
    reword to lines and files new since HEAD
  - as of 2026-12-18, the sample: 233 format and wrap findings in the personal
    owner's repositories (category `formatting`, `format`, `gofmt`,
    `doc-format`, `plan-format`, `line-length`, `reflow`, `line-break`, or
    naming wrap, width, a long line or a column), 50 drawn at random, each
    judged from its summary. Caught 13, each a line past a width of at most
    100; not caught 29; cannot tell 8: 13 of 42, under a third, so the check
    goes to the user. Of the 29: 14 short or ragged lines left mid-paragraph
    by a reflow, 6 plan line forms, 3 split code spans or blank lines, 2 long
    sentences, 2 tables or columns, 1 gofmt, 1 long line in a skill or spec
    wider than 100
  - as of 2026-12-18, the user ruled to add the ragged-line rule, which would
    catch 27 of 42 on the sample
  - as of 2026-12-18, replayed over the last 20 commits touching a plan file,
    9582073 to 6b7726f, each changed Markdown file against its parent: 40
    hints, 33 ragged and 7 long, in 11 of the 20 commits, each read in place
    and none false. Two changes came of the replay: a ragged line is held to
    the cut, not the rounded width, and must sit 10 columns short of it (319
    hints held to the width, mostly lines a word short of 80; 91 to the cut;
    48 with the margin); and the next line's code span or link moves whole,
    which dropped 7 hints that would have split one, a split span being
    itself a sample finding, and 1 whose only fix leaves a span split
  - as of 2026-12-18, the checkpoint's review found a file of short prose at
    HEAD, a stub README or a list of short bullets, given a width of 20 and a
    hint on every ordinary line added; the user ruled a file whose cut is
    under 60 left alone, as never wrapped. The replay's 40 hints are unchanged
  - asserted in the edit-wrap commit: `internal/editcheck` tests drive `Run`
    with `wrap` over a git repository: a long line changed since HEAD hinted
    against a width of 70; a ragged line hinted, and the line before an added
    one; tables, code blocks, headings, quotes, setext headings, HTML
    comments, link definitions, one-link lines, hard breaks, new list items,
    a file new since HEAD, one of short lines, one wider than 100 and a long
    line already at HEAD left alone; each went red under a mutation of the
    rule it covers, as did the `cmd/ele` `ele edit-check` test giving the hint
    and its log line with `wrap` on and neither off; the replay over the 20
    commits to 6b7726f gave 40 hints, none false
- [x] edit-held-release: a `cmd/ele` test for edit-hook's hand-off "a package
      run's held finding released once its file is clean": a package entry
      names an edited file's finding, the next batch names only an unedited
      file of the package, and the finding is released and hinted again when
      it returns. As of 2026-12-18 two unit tests cover it only together
      (`TestRunLintReadsNoFindingFromARunNamingNoEditedFile` on a file-form
      run, `TestSettleHintsAFindingFixedAndBroughtBack` on a release), and
      `lint` reading a package run that way is tested for its findings
      (`TestRunLintKeepsTheLinesNamingAnEditedFile`) but not for the `Read`
      status the release rests on
  - done when the `cmd/ele` test has gone red once with the release broken
  - as of 2026-12-18, premise check: both named tests exist and assert what
    the item says. The release needs the edited file in the run:
    `internal/editcheck` `Run` gives a lint `CheckRun` only the batch's
    edited files, and `State.Settle` releases a held finding only for a file
    in a `Read` run, so the finding's file is edited again and the package
    run names only an unedited file (exit 1, read by `findingShape`) or
    nothing; a batch editing only another file of the package leaves it held,
    and it returns `repeated`. The finding's line text must not change, as
    the fingerprint hashes it. `TestRunLintKeepsTheLinesNamingAnEditedFile`
    already runs a package entry naming only an unedited file and asserts no
    finding, but not the run's `Read` status, which the release rests on.
    `cmd/ele` tests had no package entry before this item;
    `storeEditManifest`'s linter is file-form, so the test stores its own
    manifest with a script, as `TestEditCheckHoldsOnlyTheFindingsItSent` does
  - asserted in the edit-held-release commit: `cmd/ele`
    `TestEditCheckReleasesAPackageRunsHeldFindingOnceItsFileIsClean` runs
    `ele edit-check` over three batches editing `p/a.txt` with a package
    entry: its finding hinted, released when the next run names only unedited
    `p/c.txt`, and hinted again on its return; it went red with the release
    in `State.Settle` skipped, with that run read as `Unread`, and with lines
    naming an unedited file kept
- [x] edit-untaken-ending: a batch whose edited files no check takes ends
      `untaken`, not `clean`, so `clean` means only that its checks ran, were
      read and found nothing (the user's ruling, 2026-12-18). As of 2026-12-18
      `internal/editcheck` `Lines` gives such a batch `clean`. With ele's own
      checks, a file `ordering` or `wrap` takes is taken though no edit entry
      names it
  - done when a test for a batch no check takes has gone red once for
    `untaken`; the endings `docs/commands.md` lists and the `Clean` comment in
    `internal/editcheck` `log.go` name it
  - asserted in the edit-untaken-ending commit: `internal/editcheck`
    `TestLinesSayHowABatchEndedWhenNothingWasSent` gives a result with no
    check `untaken`, and `cmd/ele`
    `TestEditCheckLogsABatchNoCheckTakesAsUntaken` logs `untaken` for an
    edited `.json` no check takes and `clean` for an edited `.md` that `wrap`
    reads; each went red with the `untaken` arm removed from `Lines`, and the
    `.md` case with `wrap` not taking `.md` and with it hinting every changed
    line
- [x] edit-batch-cost: measure what the hook costs with the option on, all
      four values: the wall time of `ele edit-check` for a batch of two Go
      edits and of two Markdown edits in this repository, warm and after a
      change to the package, 10 runs each, and for a batch of Reads, 30 runs;
      and the bytes of each hint
  - done when the medians and the slowest run of each sit under this item as
    dated lines, and the user, shown them with the two checks' replay counts,
    has said, written here, whether the trial goes ahead and with which values
  - as of 2026-12-18, premise check: `edit_checks` takes exactly `format`,
    `lint`, `ordering` and `wrap` (`internal/config` `Options`), and the
    personal owner already has all four set, against the Decision as it
    then read, that nothing turned it on before the trial. `cmd/ele`
    `editCheck` reads `internal/editcheck` `Input` from stdin, keeps held
    findings and slow checks per `session_id` (`State`), and returns before
    any repository work for a batch with no edit. Data goes under `ELE_HOME`,
    but the manifest comes from `CHECKPOINT_REVIEWED_DIR`, and the `gofmt`
    and `rumdl fmt` entries rewrite the edited files, so the timing runs in a
    copy of the checkout. A Go batch runs `gofmt`, `go vet`, `shadow` and
    `staticcheck` once each, then `ordering`; a Markdown batch `rumdl fmt`,
    `rumdl check`, then `wrap`. A command stops at `CheckLimit`, 5 s, and
    the batch at `CallLimit`, 10 s; a check over its time is left out for
    the rest of its session, so each run takes a fresh session. The log has
    no duration, so the time is taken outside the process
  - as of 2026-12-18, measured at 2121f6f with all four values, in an APFS
    copy of this checkout with a data directory of its own, a fresh session
    each run, wall time from outside the process. Cold: new bytes in both
    files before each run; warm: the bytes of the run before. Median, then
    slowest, of 10 runs, 30 for Reads:
    - two Go edits in `internal/editcheck`, no finding: cold 910 ms, 1442
      ms; warm 594 ms, 614 ms
    - the same with a new unused function in each, out of byte order: cold
      1071 ms, 1178 ms; warm 662 ms, 952 ms; each hint 530 bytes, two
      `ordering` and two `staticcheck` lines
    - two Markdown edits, `docs/commands.md` and `README.md`, no finding:
      cold 167 ms, 185 ms; warm 150 ms, 158 ms
    - the same with a line past the width in each: cold 171 ms, 244 ms; warm
      158 ms, 164 ms; each hint 268 bytes, two `wrap` lines
    - a batch of three Reads: 11.2 ms, 15.9 ms, nothing printed
    - no check was left out, over its time or unread in the hinting runs,
      whose log was kept; the slowest run of all is under `CallLimit`'s 10 s
      by over 8 s
  - as of 2026-12-18, since the user turned the option on that morning, the
    real edit-check log for this repository holds 17 batches: 13 `clean`, 4
    `hinted`, every hint from `wrap`, 3 of its 4 hints on a file edited again
  - ruled by the user, 2026-12-18, shown the figures above and the replay
    counts: the trial goes ahead with all four values, `format`, `lint`,
    `ordering` and `wrap`
  - asserted in the edit-batch-cost commit: the timings above, taken by a
    scratch harness running a build of 2121f6f over a copy of this checkout
    with its own data directory, each figure checked against the harness's
    output, and the user's ruling for all four values written under the item
- [x] edit-trial-start: the option has been on for the personal and hyve
      owners since 2026-12-18, the date the trial counts from, so the baseline
      is the 14 days before it and its gate lines carry no kind, counted
      unplaced. The user sets, written here, the share not acted on past which
      a value is put to them for turning off and the fall that counts as
      lower; edit-batch-cost's ruling kept the four values on now, and each
      repository that is to count, named here, has a current manifest derived
      with the forms, re-derived and stored with `ele checkpoint ci --store`
      where its edit entries fall short of its CI's
  - as of 2026-12-26, premise check: `ele config get edit_checks` prints
    `format,lint,ordering,wrap` for the personal owner and for the hyve owner
    too, no global value; `ele edit-check stats --owner hyve --since
    2026-12-18` lists batches in 11 hyve repositories, when hyve's value was
    set not checked
  - as of 2026-12-26: `ele checkpoint ci --refresh` stores nothing; it prints
    `re-derive` and exits 1 (`cmd/ele` `checkpointCI`). A manifest is renewed
    only by a session deriving the list by the checkpoint skill's CI reference
    and running `ele checkpoint ci --store <file>`
  - as of 2026-12-26: claude-ephant's manifest, stored 2026-12-23T02:46Z,
    holds 3 edit entries, `gofmt`, `rumdl-fmt` and `rumdl-check`; the `go-vet`,
    `shadow` and `staticcheck` package entries of 2026-12-18 are gone; why not
    checked
  - as of 2026-12-26: the personal owner's stored manifests are claude-ephant,
    `~/.claude` and `~/.agents`, the last two with no check and no edit entry;
    qikcv-api has none. Matched by hashing 139 roots against
    `checkpoint.ReviewedFile`'s names; 7 manifests matched no root
  - as of 2026-12-26: `ele edit-check stats` rows are entry names, not the
    option's values; `share` is standing hints over hints whose file was
    edited again (`editcheck.WriteStats`), `not edited again` apart. For
    claude-ephant since 2026-12-18: 601 clean, 270 hinted; wrap 340 hints at
    2%, staticcheck 31 at 0%, shadow 14 at 0%, ordering 7 at 0%. `ele
    checkpoint stats --classes` prints counts per class and the window's
    checkpoint count, no rate (`checkpoint.WriteClasses`)
  - ruled by the user, 2026-12-26: the trial counts claude-ephant and each
    hyve repository with a current manifest under forms 1 and a clean or
    hinted batch since 2026-12-18, each read apart with `--project`: as of
    2026-12-26, `adops-tech-agent`, `adops.tech.docs`, `hag-templates`,
    `hyve-acquisition-gateway-api`, `hyve-analytics-platform`,
    `hyve-email-api`, `hyve-marketing-api`, `hyve-marketing-console`, `papi`
    and `protofiles`; `xpay-auth` has a manifest but no such batch.
    `~/.agents` and `~/.claude`, the personal owner's, are out: manifests with
    no entry; only wrap ran in `~/.agents`, in 3 batches, and `~/.claude`'s
    one batch ended no-manifest
  - ruled by the user, 2026-12-26: a value is put to the user for turning off
    where its `share` passes 50% in a counted repository with at least 10
    hints edited again; `lint` pooled over the rows of its entries with no fix
    form, as each repository's manifests name them, `not edited again` left
    out
  - ruled by the user, 2026-12-26: a class counts as lower where its findings
    per checkpoint fall at least 25% below the baseline's, pooled over the
    counted repositories, each repository shown apart too
  - as of 2026-12-26: the option has been in effect since 2026-12-18 for both
    owners, the day the hook landed: the edit-check log's first personal
    batch is 2026-12-18T12:20Z, its first hyve batch 2026-12-18T17:12Z, and it
    holds none earlier; when hyve's value was set not checked. The trial runs
    2026-12-18 to 2026-12-31, the baseline 2026-12-04 to 2026-12-17
  - as of 2026-12-26: claude-ephant's manifest re-derived and stored, 6 edit
    entries under forms 1, the `go-vet`, `shadow` and `staticcheck` package
    forms back, each run once over `internal/editcheck`, exit 0; `lint` ran
    nothing on a Go file here from 2026-12-23T02:46Z to this store
  - as of 2026-12-26: each named hyve repository's edit entries fell short of
    its CI's formatter and linters, compared against its CI files and task
    targets; re-derived and stored that day, each printed back with exit 0
    and forms 1, so the trial's last days run with more entries than its
    first: `adops-tech-agent` gofmt with `-s`, `yamllint-file`;
    `adops.tech.docs` prettier on `.yml`, `.yaml` and `.cjs`, `yamllint-file`;
    `hag-templates` biome on `.html`; `hyve-acquisition-gateway-api`
    `biome-format`, `biome-lint`, `shadow`, `staticcheck-package`,
    `yamllint-file`; `hyve-analytics-platform` `shadow`,
    `staticcheck-package`, `yamllint-file`; `hyve-email-api`
    `staticcheck-package`, `yamllint-file`; `hyve-marketing-api` `shadow`,
    `yamllint-file`, and `staticcheck-package` in place of a staticcheck file
    form that compiled one file alone and printed a false `undefined`
    compile error, exit 1; `hyve-marketing-console` biome format with
    `--no-errors-on-unmatched`; `papi` and `protofiles` `yamllint-file`.
    yamllint runs with `--no-warnings`, CI letting warnings pass
  - ruled by the user, 2026-12-26, left out as no form for the trial:
    golangci-lint and buf lint in `adops-tech-agent`, run only through `go
    run`, likely past `CheckLimit`, so its Go lint runs nothing; ESLint in
    `adops.tech.docs`, readable only through a jq pipeline whose exit hides a
    crash; Spotless in `papi`, an offline `mvn spotless:apply` never run; the
    footer-tag tsc in `hag-templates`, which prints no `path:line`; and the
    test-harness Biome in `hyve-analytics-platform`, whose nested config
    Biome refuses from the root
  - done when the two figures the user set, the repositories, the date the
    option was turned on and the trial's start sit under this item; `ele
    config get edit_checks` prints the values for each owner; each
    named repository's printed manifest shows its forms; `ele edit-check
    stats` shows a batch from a real session in each, on or after the date the
    option was turned on
  - asserted in the edit-trial-start commit: the two figures and the counted
    repositories written under the item from the user's rulings of 2026-12-26,
    and the date the option took effect for both owners and the trial's
    window, 2026-12-18 to 2026-12-31, from the edit-check log's first batches;
    `ele config get edit_checks` printed `format,lint,ordering,wrap` for the
    personal and hyve owners; after the stores, `ele checkpoint ci` printed
    each named repository's manifest under forms 1, claude-ephant's with 6
    edit entries; `ele edit-check stats` showed a clean or hinted batch in
    each since 2026-12-18
- [x] stats-project-words: under `--project`, plain `ele checkpoint stats`
      says what its unreadable-line count and its temp-directory count
      cover, or counts them for the project only, since edit-trial-result
      reads the refuted share from it under `--project`
  - as of 2026-12-26, from the edit-class-stats grill: the unreadable-line
    count is worded as covering the whole log and the temp-directory count as
    covering every project in the window; not checked against the code
  - as of 2026-12-26, premise check: holds for what the counts cover, not
    for their words, which name no scope. `checkpoint.Load` counts both
    before `checkpoint.loadQuery` applies `--project`, which filters `Runs`
    alone: `Unreadable` counts every line `parseRun` refuses, before the
    window is checked, so it covers the whole log, and a refused line keeps
    no repository to filter by; `Temporary` counts runs inside the window under
    `temporaryRoots`, every project's, though each still holds its repository.
    `checkpoint.WriteClasses` prints neither. No test joins `--project` with
    either count. `--help`, `docs/` and the spec give neither count a scope;
    the spec and `docs/checkpoint-and-ticket-audit.md` name the temp-directory
    line, none the unreadable one. Live, the temp-directory line reads 6 with
    and without `--project claude-ephant`
  - ruled by the user, 2026-12-26: under `--project` the temp-directory count
    keeps that project's runs, resolved as the other runs are; the unreadable
    line always says it covers the whole log, since it ignores the window
    too
  - done when `ele checkpoint stats --project <name>` words both lines for
    what they count, a `cmd/ele` or `internal/checkpoint` test for each has
    gone red once, and `docs/` and
    `.documentation/specs/checkpoint-and-ticket-audit.md` say the same,
    checked against `ele checkpoint stats --help`
  - asserted in the stats-project-words commit: `checkpoint.WriteStats` tests
    in `internal/checkpoint`, each red once before the change and again under
    a mutation, show a `--project` run counting only that project's
    temp-directory runs, 1 of 3, and the unreadable line reading "lines of
    the whole log"; a clone build's `ele checkpoint stats --no-sync --project
    claude-ephant` printed no temp-directory line where the release printed
    6, the same run without `--project` still 6;
    `docs/checkpoint-and-ticket-audit.md` and the spec's Log bullet give both
    scopes, `--help` naming neither count
- [ ] edit-trial-result: read the trial. `ele checkpoint stats --classes` over
      the 14 days from the trial's start and over the 14 days before the date
      the option was turned on, each limited by `--project` to the
      repositories edit-trial-start counts, with the refuted share of the
      conventions and prose sources from `ele checkpoint stats` under the same
      `--project`; `ele edit-check stats` over the trial, lint's share read
      knowing a package that did not build between two edits is hinted too;
      the bytes of `PostToolBatch` injections from `ele usage`; the Edit
      errors reading "String to replace not found" in each window, from `ele
      events --kind tool-error --name Edit`; and any release in either window
      that changed what reviewers hunt, named and read apart. Then the user
      rules, each ruling written here: for each of the option's values keep or
      turn off; whether the option's default changes; and whether the
      checkpoint skill's fix-loop lines on ordering and the formatter shrink.
      Each ruling that asks for a change is proposed as a plan candidate
      through `/ele:remember`. Where every check is retired, this item's
      change removes the `hooks.json` entry with the lines of its description,
      design.md's Integration, `docs/commands.md` and `README.md` that
      describe a running hook, and the rest of the removal is the candidate
  - as of 2026-12-18: the trial counts from that day, before any release
    carries edit-class-stats, so the baseline holds no gate finding with a
    kind. Ruled by the user that day: in this trial the gate is read as
    unplaced totals in both windows, and review and re-review per class;
    requirement 4's per-class reading at the gate is not met by this trial
  - as of 2026-12-26, ruled by the user: no test runs from `ele checkpoint
    log` writing a gate finding's kind to `--classes` placing it, so this item
    checks the join on the real log: past the first logged line whose gate
    findings carry a `kind`, no gate finding is unplaced
  - as of 2026-12-26, from gate-done-claims' start:
    claude-ephant/gate-done-claims/claim-rules clears done-claim words that
    claim nothing, so fewer replies are blocked into a checkpoint; if it
    reaches sessions inside this window, name it among what moved the figures
    for a reason outside this plan
  - after: 2027-01-01
  - done when both windows sit side by side under this item, requirement 4 has
    a verdict per class, each ruling is written here and each follow-on is a
    candidate or declined, and the join check's unplaced count past that
    boundary is zero, or its cause is written here
- [ ] edit-hook-omp: the omp half, where the trial keeps the hook: probe which
      omp event follows a tool call and what it carries, as dated Context
      lines with the omp version, then run `ele edit-check` from
      `plugin/hooks/pre/ele.ts` with Claude Code-shaped input, in the main
      agent, and return its hint as context
  - blocked: edit-trial-result
  - done when the probe's lines are in Context, a test in the extension's
    suite has gone red once, the live-check runbook has a step that sees the
    hint in a real omp session, and design.md's Integration names the handler;
    or the user has ruled the hook retired and this item is moved to Out of
    scope
- [ ] ci-form-advice: the checkpoint skill's `references/CI.md` tells a
      session to store a type-checking linter (staticcheck, `go vet`) in
      its package form, never a file form, and to leave out a linter CI
      runs with `allow_failure` or at warning level
  - as of 2026-12-28: from the inbox (2026-12-26, from edit-trial-start's
    hyve comparison): CI.md led a session to store a staticcheck file form,
    which compiles one file alone and reports a sibling's identifiers
    undefined, and says nothing of linters CI does not fail on, whose hints
    flag what CI never fails on
  - blocked: edit-trial-result; the trial may retire the lint check
  - done when CI.md states both rules, and a fresh `ele checkpoint ci` in
    the hyve repository that stored the file form stores the package form
- [ ] Fold each Decision through `/ele:plan-audit close
      .documentation/plans/edit-time-checks.md`, then what this plan built and
      its out-of-scope lines as `Not doing:` into the spec, run `ele plan done
      .documentation/plans/edit-time-checks.md`, and delete this plan

## Inbox

## Out of scope

- Pre-edit context injection: Claude Code already loads a directory's rules on
  a read (ruled 2026-12-16, from the user's request)
- A pointer check: the user's own edit guard already asks before an edit adds
  a document pointer to a comment, and a third of the pointer findings are
  stale pointers no pattern tells from a valid one (ruled 2026-12-16, from the
  planning rounds)
- Denying or holding an edit: output is advice (ruled 2026-12-16, from the
  user's request)
- The binary reading CI configuration, or asking for a check list where there
  is no manifest: the hook does nothing there (ruled 2026-12-16, from the
  research's questions)
- Installing an ordering or wrap rule in a work repository's CI: proposed to
  the team by the user (ruled 2026-12-16, from the research's questions)
- Changing the option's default, and shrinking the checkpoint skill's fix-loop
  lines: each waits for the trial's result (ruled 2026-12-16, from the user's
  request)
- Ordering in YAML, configuration keys and test tables, wrap in code comments,
  notebooks, and checks for restated names or abbreviations: none until the
  two shipped checks have a trial behind them (ruled 2026-12-16, from the
  planning rounds)
- A hook active only inside the checkpoint's fix loop, through a skill's own
  hooks: not probed for a plugin skill, and the batch hook covers the fix loop
  (ruled 2026-12-16, from the planning rounds)
- Running the hook in a run tab: its commands would run outside the tab's Bash
  guard (ruled 2026-12-16, from the plan's review)
- Turning off one of a repository's linters from ele: a noisy linter is
  quietened in the repository's own lint configuration (ruled 2026-12-16, from
  the plan's review)
