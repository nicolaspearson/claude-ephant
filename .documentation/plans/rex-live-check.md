---
kind: plan
created: 2026-12-09
---

# rex-live-check

## Why

Most of the rex-mode plan's items can only be proved live: a picker shown
and answered on the phone, output read at 48 columns, a report opened on the
viewing device, a palette action placed near the top. `task check` cannot
see any of that, and evals do not load the question tool. This plan builds
one way to run those checks once a change is installed, and to keep evidence
of each run that can be re-read later, so each rex-mode item can be ticked
on something other than memory.

## Requirements

1. a way to test each rex-mode change once live, on whichever of the Mac and
   the iPhone its done-when names
2. each check leaves a transcript and an event log that a later session can
   find from the item's tick line and re-read, for as long as rex-mode is
   open

## Context

- As of 2026-12-09: of rex-mode's actions, rex-picker-answers (since
  ticked), rex-ask-plan, rex-ask-audits,
  rex-ask-checkpoint, rex-ask-start, rex-narrow-skills, rex-narrow-toggle,
  rex-catchup and rex-open have done-when parts only a real interactive
  session or the iPhone shows; rex-options and rex-docs are checkable by
  `task check` and `task lint-docs` alone; rex-narrow-start's done-when is
  all tests, though its width and marker are never seen on a device
- As of 2026-12-09: rex-ask-plan's commit f675292 is on `origin/main` after
  `v1.6.0`, in no release tag (from `git log --decorate`); the installed
  plugin's `installPath` in `installed_plugins.json` is the cache directory
  for de3db3b, which carries it
- As of 2026-12-09: a Claude Code transcript records an AskUserQuestion call
  as a `tool_use` whose `input.questions[].options[]` keep their order, and
  its answer as `toolUseResult.answers` on the user line whose
  `tool_use_id` matches, not always the next line: a map from question text
  to the chosen value, beside `annotations` (the chosen option's `preview`
  or the user's `notes`); a notes-only reply stores `(notes only)`. No field
  marks a typed Other, an answer matching no label. Text printed before the
  call in the same message is an earlier line with the same `message.id`. A
  multiSelect answer is one string of labels joined by ", ", a typed Other
  appended, a label holding a comma or a quote double-quoted, its inner
  quotes backslash-escaped
- As of 2026-12-09: ele does not report answers: `ele show` and `ele recall`
  keep a picker's input as JSON cut at 300 runes (`internal/transcript`
  `Truncate`, `primaryInput`), and `internal/transcript` `Parse` reads a
  `tool_result` only as a `tool-error` event. `ele events --session <id>
  --kind hook-block --name Stop` shows a session's Stop notes asks
- As of 2026-12-09: `.documentation/specs/stop-check.md` leaves a plan run's
  questions out of the notes ask but counts its other calls, so a plan run
  that writes a file still raises a notes ask at that turn's stop
- As of 2026-12-09: the user skill `session-turns` keeps `questions.py`
  beside its SKILL.md, printing each picker's options, answer, typed Other,
  the text before it and, given a width, wide rows; its turn-by-turn
  listing is still a script the agent writes each run, cutting assistant
  text at 300 characters
- As of 2026-12-09: `/ele:recipe` saves only a procedure seen to work in the
  session, and never overwrites a skill of the same name
- As of 2026-12-09: `rex events --all --json` streams `block_owner_changed`,
  `size_changed` (columns, rows, owner: 48 on the iPhone, 241 on the Mac)
  and `program_status_changed` (`blocked` kind `question`, `msg` the
  question) until interrupted; its owner and size lines carry no timestamp.
  `rex capture` prints the pane's screen and scrollback; whether it matches
  what the iOS app drew: not checked. `rex` is called as `$REX_BIN_DIR/rex`
- As of 2026-12-09: CONTRIBUTING.md's evals guidance, itself dated
  2026-10-29 (Claude Code 2.1.308), says AskUserQuestion does not load in
  the `claude plugin eval` sandbox. On Claude Code 2.1.332 it does not load
  in a headless `claude -p` with no SDK host or `--permission-prompt-tool`
  either: absent from the session's tools and not deferred. With a host: not
  checked
- As of 2026-12-09: rex-mode's inbox records that a tap on the in-pane
  picker opens the iPhone's keyboard and Enter then picks the recommended
  option; rex-mode's rex-picker-answers action holds that in this plan's
  planning run two iPhone answers were recorded wrong, an arrowed pick as
  the first option and an intended first as the second, why not found
- As of 2026-12-09: in the plan skill, an `open` finding needs a finding
  the review loop leaves open, which-plan needs more than one active plan,
  the reword question a finding that makes a title or Context line wrong,
  and the blocked-reason question a `blocked:` reason now settled

## Decisions

- The method lives here and the ticks stay in rex-mode: rex-mode's items keep
  their live done-whens, and each is checked with the `rex-live-check` skill
  this plan builds
  - rejected: moving the live parts into one rex-live-check item per
    rex-mode item, because it doubles the items and rewrites rex-mode's
    done-whens
  - rejected: a runbook alone, because each run would gather its evidence by
    hand again
- Live means pushed `main` installed through `task install` and
  `task install:local`, the path the user already runs, so checks need not
  wait for release-please
  - rejected: a release tag only, because every check would wait on a
    release
  - rejected: `task dev`, because it loads the clone as `ele@inline`, not the
    path users take
- Evidence is the transcript and a timestamped `rex events` log, gathered
  mechanically into a run directory outside the checkout and the scratchpad,
  `~/.local/state/rex-live-check/<date>-<item>-<short commit>-<n>/`, holding
  the build record with the checked session's transcript path and block id,
  the event log, the reader's output, the session's
  `ele events --kind hook-block --name Stop` output, and the user's yes,
  no or not exercised through a
  picker for each fact only the device shows: that it rendered readably,
  how a pick was made, that a file opened, an action's place in the
  palette. A tick line states what was observed, on which device, on what
  date and at which commit, never a session id; the skill finds the run
  directory from the date, the item and the commit
- The transcript reader extends the user skill `session-turns` with a script
  kept beside it, and the runbook is a user skill `rex-live-check`, both in
  `~/.agents/skills`, written and revised with the edit tool: only the user
  and the agent run live checks, so under the user's tooling-placement rule
  they are agent tooling, beside `omp-live-check`. `/ele:recipe` is not used,
  since it saves only a procedure already seen to work and never overwrites
- The runbook runs in a second Rex pane on the Mac: before the checked run
  it records the build half of the record and starts the event log; after
  it, it records the session half, the checked session found from the
  block id the user names, matched to the transcript whose Rex SessionStart
  hook output prints that `REX_BLOCK`, the install time being the installed
  `ele` binary's and plugin cache directory's modification times; then it
  asks its own pickers, so they neither land in the transcript it judges
  nor count toward that session's notes ask
- The build record requires no tracked change
  (`git status --porcelain --untracked-files=no` empty) and four commits to
  agree: clone HEAD; `origin/main` as the local ref holds it, current after
  the user's push or fetch; the installed plugin's `gitCommitSha`; and the
  commit in `ele version`, a `+dirty` suffix allowed. Untracked files are
  listed in the record: so the build checked is pushed `main` installed,
  while a file another session is writing blocks no check
  - rejected: the installed pair only, HEAD free to run ahead, because the
    record would not say the clone matches what was checked
  - rejected: HEAD and `origin/main` only, because it misses a stale install
  - rejected: untracked files counting as dirty, because another session's
    untracked plan would block every run
  - rejected: reading the remote with `git ls-remote`, because the user's
    guard treats it as a git write, and calling it from the script would
    get round the guard
- Each part of a checked done-when is marked seen, not seen or not
  exercised, so a set-up that failed to bring a question about is not read
  as the behaviour failing
- The runbook reads the named item's done-when from rex-mode.md at run
  time and assigns each part to a gate, the transcript, the event log or a
  device question, stopping on a part left unassigned; it keeps set-up notes
  only for items already run, dated, since an account of unbuilt items
  would go stale as rex-mode moves
- The headless probe decides what the runbook asks of a device run: if
  AskUserQuestion loads headless and returns an answer the run continues
  from, picker shape (recommended option first, at
  most four a call, content inside the call) is checked headless before the
  device run; if not, all of it comes from the device run's transcript
- The planning run that wrote this plan counts toward rex-ask-plan's
  `/ele:plan new` rounds, on the Mac and the iPhone, on the user's word,
  since no event log ran; it is also the reader's sample. The pilot still
  runs the pickup and what this run did not show

## Actions

- [x] headless-ask-probe: one headless `claude -p` run with
      `--output-format stream-json` (with `--verbose` if refused without
      it), in the shape of the `hook-output-probe` skill, asked to call
      AskUserQuestion with two options, settles whether the tool loads
      headless
  - done when a dated line under this item says whether AskUserQuestion is
    in the session's tool list on the stream's init line, whether the
    transcript holds its `tool_use`, what its `tool_result` held and whether
    the turn went on after it, with the Claude Code version, and the
    Context line on headless loading is rewritten
  - asserted in the headless-ask-probe commit: one
    `claude -p --output-format stream-json --verbose` run on Claude Code
    2.1.332 (default profile, no SDK host), read from its stream and
    transcript: AskUserQuestion was absent from the init line's tools and
    not deferred, no `tool_use` or `tool_result` for it, and the turn went
    on to the fallback reply; without `--verbose` the run is refused. The
    Context line is rewritten
  - as of 2026-12-09, premise check: `hook-output-probe` (user skill in
    `~/.agents/skills`) runs `claude -p` from a scratch dir with
    `--settings` and `--output-format json`, no `--verbose`, and finds the
    transcript under `~/.claude/projects` by `session_id`; its shape here is
    that scratch run and lookup, not its hook. It runs the default profile,
    so the transcript is real and ele indexes it. Under the default
    `--permission-prompts host` with no host, the tool may be offered yet
    denied, a third outcome beside loaded and absent. CONTRIBUTING.md
    `## Evals` quotes the eval-sandbox fact as the Context line says;
    rex-mode's rex-ask-plan repeats "whether it loads in a headless
    `claude -p` today: not checked", a second line to rewrite
  - as of 2026-12-09, run (Claude Code 2.1.332, the version the transcript
    records, default profile, scratch cwd, Opus 5.5): `--output-format
    stream-json` without `--verbose` is refused, "When using --print,
    --output-format=stream-json requires --verbose"; with it, the init
    line's 34 tools hold no AskUserQuestion, the model's
    `ToolSearch select:AskUserQuestion` got "No matching deferred tools
    found", the transcript holds no AskUserQuestion `tool_use`, so no
    `tool_result` for one, and the turn went on to the prompt's fallback
    reply, `NO-ASK-TOOL`, with no permission denials: not offered, rather
    than offered and denied. With no host the tool does not load headless,
    so shape checks come from the device run's transcript; with an SDK host
    or `--permission-prompt-tool`: not checked
- [x] turns-questions: `session-turns` gains a script kept beside it that
      prints, for each AskUserQuestion call, every question's options in
      order, the chosen answer with a typed Other flagged, and text printed
      before the call, both in the same message (the same `message.id`) and
      anywhere since the turn's typed prompt, a task notification starting
      no turn; and, given a width,
      each code-block line, table row and unbreakable token wider than it,
      in display columns with ANSI stripped, from assistant text, question
      text, option previews and the hook system messages the user sees
  - done when, run on the sample (the 2026-12-09 session whose prompt is
    `/ele:plan new rex-live-check`, found with
    `ele recall --project claude-ephant "rex-live-check"`), it lists every
    picker, the first two calls of four questions each, with its options in
    order and the chosen label, and flags as Other the typed answers
    "nothing, write as is" and "tested selection on mac and iphone so #2
    and #3", reporting no text in any call's `message.id`, and listing the
    assistant text since the prompt before calls 1, 5 and 6; on
    rex-probe's 2026-12-08 session, found with
    `ele recall --project claude-ephant "PROBE-7501"`, it reports the probe
    text printed before its call, and with width 48 lists its 113-column
    code-block resume line; and with width 48 it lists no row of the
    sample's start block system message, whose wide lines are prose, and no
    preview row (widest 42), and with width 40 lists the 42-column preview
    rows and leaves out one under 40 named in the item's tick
  - asserted in the turns-questions commit, with the `~/.agents` commit
    adding the script: `~/.agents/skills/session-turns/questions.py` run on
    the sample lists 7 pickers (4, 4, 1, 1, 1, 4, 1 questions) with options
    in order and the chosen label starred, flags exactly "nothing, write as
    is" and "tested selection on mac and iphone so #2 and #3" as Other,
    reports no text in any call's `message.id` and lists text before calls
    1, 5 and 6; at width 48 it lists no start-block or preview row, and at
    40 the 41- and 42-column preview rows, leaving out the 39-column
    `- turns-questions: session-turns prints`; on the PROBE-7501 session it
    reports the probe text in its call's message and at 48 the 113-column
    resume line
  - as of 2026-12-09, premise check: `~/.agents/skills/session-turns/`
    holds only `SKILL.md`; `~/.agents` is a git repo whose kept skill
    scripts are Python (`metabase`, `mutation-batch`) and Node (`kafka`), so
    a Python script fits. Its recipe prints an answer only from a result
    holding "questions have been answered"; the sample's calls 4 and 5,
    the two typed Others, read "The user answered: …" and are missed
  - as of 2026-12-09, sample: 7 calls of 4, 4, 1, 1, 1, 4 and 1 questions;
    each answer line is the user line whose `tool_use_id` matches, not
    always the next line; `toolUseResult` holds `questions`, `answers` and
    `annotations` (the chosen option's `preview`, or `notes`). Exactly the
    two named answers match no label. No call's
    `message.id` holds a text block, but assistant text since the prompt
    precedes calls 1, 5 and 6, and two task notifications fall mid-turn.
    `api-request-blob` lines carry text blocks that are not assistant text
  - as of 2026-12-09, widths: the sample's 75 preview rows are at most 42
    columns, so none is listed at width 48; ele's start block
    (`hook_system_message`) has prose lines to 906 columns but no
    code-block line, table row or token over 48; Rex's SessionStart
    `hook_success` stdout holds code-block lines of 81 and 52 columns,
    whether drawn to the user: not checked. PROBE-7501's text shares its
    call's `message.id`, and its resume line is 113 ASCII columns. The text
    the width check reads holds no CJK or emoji; its only non-ASCII is one
    `↻` and one `…` in the probe session
  - as of 2026-12-09, across all transcripts: 128 of 131 multiSelect answers
    store one string of labels joined by ", ", a typed Other appended as one
    more item and a label holding a comma or a quote double-quoted, its
    inner quotes backslash-escaped; 3 store `null`. A notes-only reply, in other
    projects' sessions, stores `(notes only)`, which matches no label but is
    not a typed Other
- [x] live-runbook: a user skill `rex-live-check` which, for a named
      rex-mode item, records the build under check before the run (clone
      HEAD, `origin/main`, whether the tree is dirty, the installed plugin
      cache directory's commit, `ele version`, the install time), stopping
      unless the tree is clean and the commits agree, and the checked
      session after it (start time, transcript path, block id), stopping
      unless the session started after the install;
      starts a `rex events --all --json` log stamping each line into the run
      directory and stops it at the run's end; assigns each part of the
      item's done-when as the Decisions say, with the set-up that brings
      about each conditional question and the clean-up after it; reads the
      run with `session-turns` and the session's Stop blocks with
      `ele events`, saving both; and asks the user one picker per
      device-only fact
  - done when dry reads of it against rex-ask-plan and rex-open, written
    as dated lines under this item, assign every part of each done-when,
    with set-up, device and question; it stops on a made-up done-when part
    it cannot assign, such as "the phone vibrates", and refuses to start on
    a dirty tree; an item with no live part, as rex-options and rex-docs
    read today, comes out as its gate, and one whose output the user sees,
    as rex-narrow-start, adds a look on the phone; if headless-ask-probe
    found the tool usable headless, a dry read assigns the shape parts to a
    headless run and one such run's reader output is saved
  - asserted in the live-runbook commit, with the `~/.agents` commit adding
    the skill: `record.py build` on this clone refused the tracked changes
    and the four commits disagreeing, and a ticked or missing item,
    creating no run directory; `session`, `session-id`, `events-start`,
    `events-stop` and `read` ran against a hand-made run directory as the
    dated lines say; an agent given only the skill's steps 1 and 2
    assigned every part of rex-ask-plan's and rex-open's done-whens with
    device, question and set-up, stopped rex-buzz on "the phone vibrates",
    brought rex-options out as its gate, and, read before step 1 stopped
    blocked items, brought rex-docs out as its gate and added
    rex-narrow-start's looks on the phone, both now stopped as blocked
    unless the user says to check anyway. Not run: a whole live check, nor
    `build`'s success branch, left to live-pilot
  - as of 2026-12-09, premise check: `~/.claude/plugins/installed_plugins.json`
    entry `ele@claude-ephant` holds `gitCommitSha` (full commit),
    `installPath` (cache dir named by the 12-character prefix; older dirs
    stay, so read `installPath`, never the newest dir), `installedAt` (first
    install only) and `lastUpdated`; `Taskfile.yml` `install` builds HEAD to
    `${ELE_INSTALL_DIR:-$HOME/.local/bin}/ele`, `install:local` then updates
    the plugin to pushed `main`, so binary and plugin can differ when HEAD is
    ahead. `ele version` of a clone build is a Go pseudo-version ending in
    the 12-character commit (`cmd/ele` `buildVersion`); a release build
    prints a tag only. `ele events` takes `--session`, `--kind hook-block`,
    `--name`; `rex events` takes `--all`, `--json`, runs until interrupted.
    A session's block id is in the stdout of its transcript's `attachment`
    line, `attachment.type` `hook_success`, `hookEvent` `SessionStart`, whose
    command runs `rex __internal session-start`; a bare grep for
    `REX_BLOCK` also matches sessions that only mention it. The start time
    is that line's `timestamp`, the transcript's first. `session-turns`
    runs `python3 -I ~/.agents/skills/session-turns/questions.py
    <transcript> [--width N]`. rex-ask-plan, rex-open, rex-options,
    rex-docs and rex-narrow-start are unticked, their done-whens as this
    item reads them. Not checked: timestamps on `rex events` lines (Context
    only); whether `claude plugin update` to an unchanged commit touches the
    cache dir's mtime
  - as of 2026-12-09, from Go 1.27.4's source: a clone build of a tree
    with any change, an untracked file included, ends `ele version` in
    `+dirty` (`cmd/go/internal/vcs` `gitStatus` runs
    `git status --porcelain`; `cmd/go/internal/load` appends the suffix)
  - as of 2026-12-09: the item does not say which commits must agree, or
    whether an untracked file makes the tree dirty; today HEAD is 12
    commits ahead of local `origin/main`, 4 outside `.documentation/`, the
    installed binary and plugin both at f675292, and one untracked plan
    file is another session's; settled by the user the same day, see the
    Decision on what the build record requires
  - as of 2026-12-09: built, `~/.agents/skills/rex-live-check/` holding
    `SKILL.md` and `record.py` (`build`, `events-start`, `events-stop`,
    `session`, `session-id`, `read`), not yet committed in `~/.agents`.
    `record.py build` read the remote's `main` with `git ls-remote`, no
    fetch, git being read-only for the agent (replaced by the local
    `origin/main` ref at live-pilot's premise check); it takes an
    `ele version` ending `+dirty`. Run against this clone it stopped on the
    tracked changes, HEAD f29cbc1 not `origin/main` f675292, and the plugin
    and binary not HEAD; on a ticked item (rex-picker-answers) and a missing
    one it stopped too, creating no run directory. `session` found this
    pane's five sessions started since 2026-12-01 and stopped asking for
    `--session`, refused a `/clear` session as not a fresh `claude`, and
    refused all with an install time after them; a `claude -p` run from a
    pane prints that pane's block too. `events-start` and `events-stop`
    wrote 15 stamped lines in 3 seconds and left no process, and
    `events-stop` on a killed logger said so and removed its pid file;
    `read` saved each session's `questions.py` output at width 48 and its
    Stop blocks
  - as of 2026-12-09, dry reads by an agent given only the skill's steps 1
    and 2 and rex-mode.md, which assigned every part of each item below; the
    wording it found unclear (blocked items, a part needing two kinds,
    lists split per entry, devices, which parts are conditional, where
    gate-only output goes, a stop before or after the table, the clean-up
    for the plan `/ele:plan new` writes) is now settled in the skill
  - as of 2026-12-09, dry read, rex-ask-plan, a live run: `/ele:plan new`
    rounds as pickers: transcript, iPhone, set-up a fresh `claude` in a
    Rex pane the iPhone owns; `open` findings: transcript, iPhone,
    conditional, set-up an `lc-` plan with a requirement its items
    contradict; pickup's which-plan (two active plans, the repository has
    them), start, reword (an `lc-` plan's Context line naming a function
    that does not exist) and blocked-reason (an `lc-` item
    `blocked: waits for README.md to exist`): transcript, iPhone, a Mac
    picker only where the request names one, as live-pilot's does; accepted on the recommended option: transcript;
    without typing: device question "did you answer the picker at its
    time without typing?", iPhone; the stop-check test and the three docs: gate
    (`go test ./cmd/ele -count=1 -run
    TestRunStopCheckLeavesAPlanRunsQuestionsOutOfNotes`, one grep a doc);
    the event log gives each picker's owner and width; clean-up
    `ele plan done` and deleting each `lc-` plan
  - as of 2026-12-09, dry read, rex-open, a live run were it unblocked:
    the report opening on the phone: device question "did the report open
    on the iPhone when the checkpoint ended?", iPhone, event log for the owner, set-up
    `narrow_output` on, Remote Control on in Rex for iOS, a change for the
    checkpoint to review, clean-up the option off and Remote Control as it
    was; the path printed outside Rex: transcript of a plain-terminal
    session added by id, the option still on; the non-zero `rex open`
    exit, the redacted token, the file outside the checkout, the skill
    text routing output and the specs and `docs/rex.md`: gate. Step 1 now
    stops on its `blocked:` line unless the user says otherwise
  - as of 2026-12-09, dry reads, the rest: the made-up rex-buzz stopped at
    step 2 on "the phone vibrates" as fitting no kind; rex-options (four
    parts) came out as its gate. Read before step 1 stopped blocked items:
    rex-docs (four parts) came out as its gate and rex-narrow-start, all
    tests and docs, gained two looks on the phone at 48 columns from its
    title; both are blocked today, so step 1 now stops them unless the user
    says to check anyway, and those outcomes hold then. The looks: the start block with its marker
    and dated-candidates lines and the size hint, each with a set-up
    (`narrow_output` on; a due candidate; a lowered `compact_hint_at`).
    headless-ask-probe found AskUserQuestion absent headless, so no part
    goes to a headless run
- [x] live-pilot: run `rex-live-check` for rex-ask-plan, a throwaway
      `/ele:plan new` through its rounds and an `open` finding and a pickup
      through its which-plan, start, reword and blocked-reason questions,
      on the iPhone, with one picker answered on the Mac
  - done when the run directory holds the build record, the event log, the
    reader's output, the Stop blocks and the user's device answers, the log
    showing the
    iPhone owning the block at 48 columns while each phone picker waited and
    the Mac owning it, at the width the log records, for the Mac one; a
    non-default option picked on the iPhone is checked against the answer
    the transcript recorded; each part of rex-ask-plan's live done-when is
    marked seen, not seen or not exercised from that evidence, including no
    notes ask in the saved Stop blocks at the stop of a turn with no edit and
    no Bash call other than a read since its prompt, such as a pickup
    declined at its start question, run in a fresh session or with nothing
    pending and no notes ask in the hour before; each conditional question not exercised
    has its set-up failure as a dated line under live-runbook; rex-ask-plan in
    rex-mode carries the checkpoint's tick or a dated line saying what
    failed; and the throwaway plan is closed and deleted
  - asserted in the live-pilot commit: on 2026-12-10 at 8ea9006 pushed and
    installed, the run directory held the build record, the stamped event
    log, two fresh sessions' pickers and Stop blocks, each picker's owner
    and four device answers; every phone picker was answered while the
    iPhone owned the pane at 48 columns, the pane going back to the Mac
    whenever the phone app left the foreground, and the two Mac pickers,
    both which-plan, at 241; the only non-default phone picks, `not now` typed
    under Other by design, were recorded as typed; every part of
    rex-ask-plan's done-when was marked seen; a fresh session's pickup
    declined with only reads since its prompt raised no notes ask, where a
    first try picking rex-live-check ran `ps` and raised one; no conditional
    question went unexercised; the throwaway plan was closed and deleted
  - as of 2026-12-09, premise check: HEAD, the installed plugin's
    `gitCommitSha` and `ele version` are de3db3b, no tracked change; the
    user's guard refused `git ls-remote` as a git write, so `record.py
    build` now reads the local `origin/main` ref, at de3db3b after the
    user's push. The installed plan skill (`skills/plan/SKILL.md`, its
    Asking, Pickup and Review loop) asks every pickup question, the rounds
    and the `open` findings round through the question tool; which-plan
    fires with the five active plans `ele plan list` shows; an `open`
    finding comes reliably only from one against a requirement (Review
    loop step 4), set up on purpose as a requirement the items contradict,
    since with none open the loop ends on one question accepting its
    result. Stop-check exempts only a plan run's questions: a Bash read sets
    no pending work, but `mktemp`, `cp`, Write and `ele plan start` in
    `/ele:plan new` do; a run keeps work pending from before it, and a
    notes ask holds off another for an hour (`cmd/ele` `advance`,
    `commandIsWork`, `rememberBlock`), so the declined-pickup turn proves
    the exemption only with nothing pending and no ask in the last hour:
    a fresh session, or a notes proposal made with no notes ask in the
    hour before it. Of rex-ask-plan's pickup
    questions only blocked-reason is unseen live, from its dated lines in
    rex-mode.md; also unseen, the review loop's table and diffs inside the
    call, left to rex-narrow-skills.
    Not checked: what stop-check does with a picker cancelled by Escape
- [ ] Fold each Decision through
      `/ele:plan-audit close .documentation/plans/rex-live-check.md`, then
      propose each out-of-scope line as a `decision` through
      `/ele:remember`, run `ele plan done .documentation/plans/rex-live-check.md`,
      and delete this plan

## Inbox

## Out of scope

- moving the live parts out of rex-mode's done-whens: the ticks stay there
  (ruled 2026-12-09, from planning)
- an `ele` command that reports a session's questions and answers: the
  reader is agent tooling, so a user skill (ruled 2026-12-09, from planning)
- checks only against a release tag, and checks in `task dev` sessions: live
  means pushed `main` installed (ruled 2026-12-09, from planning)
