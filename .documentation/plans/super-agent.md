---
kind: plan
created: 2026-12-11
---

# Specs and the super-agent

## Why

Cross-repository work runs today through a personal recipe: one coordinating
Claude session opens a Rex tab per repository, reads each tab's screen with
`rex capture`, and leaves every commit, push and question to the user. In two
real runs, over seven and three repositories, the user spent the session
babysitting: asking the coordinator to re-read the tabs, collect the open
questions and decisions and close finished tabs, relaying what a tab did,
typing every commit, holding back proposed pushes, and asking for an
alignment pass between plans. Screen reads lost results, raised false alerts
and missed questions; reused tabs and a coordinator past 500k tokens rotted.
This plan gives ele three levels of work, `/ele:dev`, `/ele:plan`, and
`/ele:spec` with `/ele:super-agent`, where a spec checked ready before work
starts drives one plan per repository, run one fresh tab per item, with the
run's state in a ledger ele owns, the git gate enforced at spawn, and an
auto-pilot that answers what the spec already settles.

## Requirements

1. A coordinating session fans out sub-sessions across repositories in Rex
   tabs and holds the run's state: every tab, its item, its open questions and
   decisions
2. Without being asked, it collects all open (or loose) questions and
   decisions from the tabs, and closes the tabs that are complete
3. Sub-sessions never push or deploy on their own; the coordinator sequences
   and co-ordinates the work and asks whether it is safe to push and deploy
4. Auto-pilot mode, off by default, where the coordinator answers the
   sub-agents' prompts that the spec or the tab's recommendation already
   settles, and escalates the rest
5. Before any plan is written, every requirement has a done-when and is
   assigned to a named plan, and no open question could change a
   requirement, the approach or an item; before any item runs, each named
   plan exists and points back
6. Three levels: `/ele:dev` no plan, `/ele:plan` a plan, `/ele:spec` and
   `/ele:super-agent` a spec with multiple plans
7. Under auto-pilot the agent commits, always conventional commits, so work
   is structured and executed in work items that can be tracked
8. The coordinator learns each tab's questions, reports and state from what
   the tab records, never from its screen
9. A new tab per work item (no context rot), and the coordinator keeps itself
   small: heavy work such as an audit runs in its own tab, and it survives
   `/clear`
10. None of today's babysitting: re-reading tabs, relaying tab state, status
    pulls, under auto-pilot rubber-stamping recommendations, session ids,
    typing commits, "not pushing yet", pasting notes in, asking for an
    alignment pass
11. After a commit, every other plan in the run is re-checked for alignment
12. Held commits and lockstep deploys across repositories are tracked; the
    queue names, per repository, the commits safe to push in the order the
    user set with hold and release, and prints the push command that carries
    only those
13. A plan convert to spec / super-agent option, so a programme already under
    way can be tested in the real world

## Context

- As of 2026-12-11, from two real runs of the user's `rex-plan-fanout`
  recipe over seven and three repositories: the user asked the coordinator to
  re-read or summarise the tabs 14 times and asked tabs "any open questions?"
  directly about 17 times; in the last three hours of both runs they typed
  "re-read all tabs" six times, relayed "wrap is done" and "committed", typed
  five commits, said "not pushing yet" twice and asked twice for an alignment
  pass between plans, which found a plan still assuming a lock order another
  plan's commit had changed
- As of 2026-12-11, from the same runs: `rex capture` holds only the screen,
  so results scrolled away, stale result blocks raised false alerts, commit
  commands were cut at the screen edge and questions behind a dialog went
  unseen; relays typed with `rex send` landed after a `/clear` already in the
  input line or sat unsent; the 30-minute Monitor watch lapsed about 12 times;
  the coordinators reached about 584k and 316k tokens of context
- As of 2026-12-11, from the same runs: no tab ran `git push`, `git commit`
  or a deploy itself; tabs and coordinators proposed pushes, one of which
  would have carried another session's commits on a shared local `main`, and
  some commits were held for a deploy of several repositories together
- As of 2026-12-11, from the user's `~/.claude/hooks/guard-writes.sh`, run by
  both their profiles: it denies every git write, commit included, by the
  segment's leading binary, asks on `gh` and `glab` writes, and does not see a
  deploy run through `task`, `make` or a script
- As of 2026-12-11, from the code: plugin/hooks/hooks.json registers one
  PreToolUse hook, matcher `Agent|Task` (cmd/ele `subagentModel`), and no hook
  gates a Bash command; the omp extension plugin/hooks/pre/ele.ts has no
  tool-call handler
- As of 2026-12-11, from the code: a plan's `spec:` is a path in its own
  repository; `blocked: <project>/<plan>/<name>` already resolves another
  checkout's plan (cmd/ele `planSet`, `foreignActive`); `ele plan show`
  refuses a path outside the current checkout (cmd/ele `planPath`);
  `/ele:plan convert` already splits a spec into plans by repository
- As of 2026-12-11, from Claude Code 2.1.332's bundle strings, not seen live:
  `SendMessage` reaches local sessions by name and takes `notify_when_idle`; a
  message to an idle session appears to start its turn; `claude -n` sets a
  display name; PreToolUse hooks answer `allow`, `deny` or `ask`; the
  Notification hook carries a `notification_type`. Whether a variable on the
  `claude` process reaches its hooks is not checked
- As of 2026-12-11, from Rex 1.0.1's help: `rex window new` takes
  `--env NAME=VALUE`, `-c <dir>` and `--json`; `rex window close` and
  `rex block close` exist; Rex shows a Claude Code tab's status, read with
  `rex block call -b <block> program_status`, whether Claude Code writes it or
  Rex derives it not checked; `rex wait` has no idle mode; inside a Bash tool
  call `rex` is not on `PATH` and `$REX_BIN_DIR/rex` runs, as rex-mode records
- As of 2026-12-11, from the frameworks' own repositories: OpenSpec allows an
  open question only when its answer cannot change the specs, the approach or
  the tasks, and keeps a cross-repository contract in a separate planning
  repository whose local changes reference it; Spec Kit's clarify step asks
  each question with a recommended answer and its readiness checklist requires
  no unresolved clarification; Claude Code's agent-teams docs say a message
  from another agent cannot answer a permission prompt
- The two edits outside this repository are the user's: a scoped exception in
  `~/.claude/CLAUDE.md`'s Git rule, which reads "read-only for you, with no
  exceptions", for `ele run commit` in a run tab, which the user asked for in
  the plan's rounds; and retiring the `rex-plan-fanout` recipe once
  `/ele:super-agent` ships. Their guard judges a command by its leading
  binary, so `ele run commit` passes it by design: the exception is the
  user's rule, the commit's preconditions are ele's
- As of 2026-12-11, from the code: cmd/ele `commandIsWork` and its shell scan
  already read `git -C`, nested shells and unknown commands as work, which
  gate-sessions' read-commands item also edits

## Decisions

- Two skills: `/ele:spec` writes a spec and gates it ready; `/ele:super-agent`
  runs a ready spec's plans. A spec worked one session at a time needs no
  tabs, and a run reads a spec it did not write
- The spec is ele's own format in plan vocabulary, not an adopted framework,
  taking three rules: OpenSpec's, an open question stays only when its answer
  cannot change a requirement, the approach or an item; Spec Kit's, each
  clarifying question asked with a recommended answer and readiness requiring
  none unresolved; and OpenSpec's and BMAD's cross-repository shape, one spec
  in a coordinating repository and a local plan per repository pointing back
  - rejected: adopting OpenSpec, because its delta specs and `SHALL`
    requirements are a second dialect beside ele plans, it does not route
    work to repositories, and its spec is not the plan ele already gates
  - rejected: adopting Spec Kit, because its feature folders and constitution
    duplicate ele's plans and specs, and it has no cross-repository model
- ele's binary and hooks carry the run, not skill text: a `kind: spec` file
  `ele spec check` gates at two levels, ready to plan and ready to run; a run
  ledger ele owns, written by the tabs' own hooks; and a git gate set at spawn.
  The runs showed every rule a session had to remember being forgotten
  - rejected: skill text with plan files and git as the record and a Markdown
    ledger in `/tmp`, because the protocol lives in briefs a tab can ignore,
    `ready:` is a claim nothing verifies, and push denial is a prefix rule a
    script walks past
  - rejected: that design plus `ele spec check` and a ledger in the data
    directory, because the tabs' reporting would still rest on the brief
- The ledger is the channel: tab hooks write idle, question, report,
  permission and gone events to `<data dir>/runs/<run id>/events.jsonl`,
  `ele run` records each commit found on a tab's checkout past its base, and
  the coordinator blocks on `ele run wait`. `SendMessage` only rings a tab to
  deliver an answer. A tab cannot forget to report, and a `/clear`ed
  coordinator re-reads a record where a message would be gone
  - rejected: `SendMessage` as the channel with the ledger as its record,
    because it relies on the tab's brief to send and on wake behaviour not
    seen live
- A plan names the cross-repository spec it delivers with its own
  front-matter key, `programme: <project>:<path>`, `<project>` the folder
  name as in `blocked:`; `spec:` keeps its meaning, the same-repository spec
  a plan folds into at its close. A cross-repository spec is a `kind: spec`
  file at `.documentation/specs/<name>.md` in the repository `/ele:spec` ran
  in, the coordinating repository. `ele spec check` verifies the spec's plan
  list and each plan's `programme:` both ways
  - rejected: `spec: <project>:<path>`, because `spec:` already names a
    plan's fold target and a plan could not hold both
  - rejected: a dated Context line and no key, because nothing checks the
    pointer and a plan audit in that repository never loads the spec
- A tab never opens a picker: its question is recorded in the ledger and the
  dialog refused, and the coordinator asks the user in its own picker, so the
  user visits no tab for a question and auto-pilot sees every one. A tab runs
  `/ele:plan` pickup of the item its brief names: its spawn is the start, so
  the task card's start question is not asked; the checkpoint's tick and
  commit proposal goes up as a question and, approved, commits through `ele
  run commit` rather than a printed command; the notes ask is skipped in a
  run tab, whose notes travel as keep lines in its report, which the
  coordinator proposes as notes
  - rejected: a picker in the tab copied up to the coordinator, because a
    question answered in the tab can be missed, which is today's failure
- Auto-pilot is off by default and switched on only inside the coordinator's
  session, never a tab's, on a prompt the transcript shows the user typed that
  is `/ele:super-agent <spec> auto` or `auto-pilot on`, in a form run-probe
  shows a relayed or rex-sent prompt cannot take. `ele run mode <run>
  auto-pilot` grants on nothing else, a terminal outside any session
  included. A tab's guard denies `ele run mode` and `rex`
  - rejected: outside a session only, because the user wants it switchable
    from a prompt or slash command too
  - rejected: a grant outside any session beside the prompt, read as no
    `CLAUDECODE` in the environment, a terminal on stdin and a confirmation
    typed there, because a session that drives Rex can open a shell tab
    that has all three and type the confirmation with `rex send`
  - rejected: trusting the session's judgement, because a tab or a relayed
    message could switch it on
- Auto-pilot answers only with the option a tab marked recommended or one
  citing a requirement or decision id in the spec, never a push, deploy,
  tracker write, live infrastructure, a requirement change or a permission
  prompt; no timeout, error or silence answers. It escalates to the user
  instead when the tab cannot prove its change, its gate cannot pass, the
  step is outside the item, or the question is ambiguous in a way that changes
  the result, the bounds t3dotgg's `full-send` skill grants autonomy under.
  Each answer stays provisional: each digest lists them with their cites and
  asks the user to confirm in one picker, work never waiting on it. An
  answer the user overturns writes a dated inbox line in its item's plan
  naming the commit built on it, and counts as settled; `ele run done`
  refuses while one is neither confirmed nor overturned
  - rejected: recorded under the item with no confirmation, because the user
    reviews nothing unless they read every diff
- Commit is the boundary: a tab commits only through `ele run commit`, a
  conventional message, one item per commit, after a passing checkpoint,
  under auto-pilot on its own and with auto-pilot off on the user's yes in
  the coordinator's picker; the user types no commit in either mode. The
  binary takes that yes from the coordinator's transcripts, a picker result
  naming the item answered after the item's report, never from the ledger
  alone, since a ledger answer marked the user's is only the session's word.
  That check is best-effort: a transcript line is unsigned and a session can
  append one to its own transcript, so it stops a session that is mistaken,
  not one that forges, the standing `run_commits` has; a commit is local and
  can be undone, and the spec says so plainly.
  `ele run commit` refuses in either mode until the user has run `ele config
  set run_commits true`: that is the user's setting, beside the exception
  they write into their own Git rule for the model to read, and no security
  boundary, since `ele config set` refuses only where `CLAUDECODE` is set and
  a session that drives Rex can run it in a shell tab; the spec says so
  plainly. Push and deploy stay the user's:
  the coordinator asks in its picker whether a ready group is safe to push or
  deploy, and only on yes does it show the queue's push command, which
  carries only the pushable commits and names foreign commits a push would
  carry
  - rejected: printing a commit command for the user to run with auto-pilot
    off, because typing commits is babysitting Requirement 10 removes
  - rejected: reading `~/.claude/CLAUDE.md` for the exception, because the
    file differs per profile, another user may hold no Git rule, and prose
    is no switch a binary can read
- The coordinator's session id changes at `/clear`: the ledger lists every
  coordinator session of the run, a SessionStart in the spec's checkout
  whose previous coordinator session ended with reason `clear` or `compact`
  adds the new one, and the transcript checks read each listed transcript.
  A tab cleared mid-item is not gone: SessionEnd with reason `clear` marks it
  cleared, and the next session in that tab binds in its place
- One fresh tab per work item, closed by the coordinator, without the user
  asking, once its item is reported, committed and idle, and a read-only
  tab once its verdict is recorded and it is idle. One writing tab per
  checkout: an alignment pass or plan audit runs in a tab of its own,
  read-only, recording its findings in the ledger, and the checkout's item
  tab writes the plan edits, or, when none is open, a one-off writing tab
  whose item is applying those findings, committed through `ele run commit`
  like any item; the coordinator never writes a plan, and the checkpoint
  gate never sees two writers in one checkout. The user visits a
  tab only for a permission prompt, which no agent may answer: the
  coordinator names the tab and what it waits on
  - rejected: several writing tabs per checkout, waiting on gate-sessions'
    record-merge and foreign-edits, because a run would stall on another
    plan's work
- The run's hooks act only for the session first bound to the tab, or its
  successor after a `/clear`: a `claude -p` or other session started inside
  a tab inherits `ELE_RUN` and is ignored, so a nested session cannot bind,
  report or mark the tab gone
- A tab loads the installed ele binary and plugin. Until the plan's work is
  released, a run of the clone's build spawns with the clone's plugin
  directory and the clone's binary installed by `task install`
- A run's tabs start with one launcher command, `claude` unless `ele run
  start --launcher <command>` names another, recorded in the ledger's start
  event and used by every spawn. Rex starts a tab from the login shell's
  environment, not the coordinator's, so a profile the coordinator has from
  `CLAUDE_CONFIG_DIR` does not follow, and a tab would run on another
  profile and account. `/ele:super-agent` asks for the launcher when the
  coordinator's `CLAUDE_CONFIG_DIR` is set
  - rejected: a per-repository `launcher:` line in the spec's `## Plans`,
    because a launcher is one user's machine setup and a spec is shared
- rex-mode's narrow-output requirement covers everything ele prints: the
  run's printed output goes through the printer the start block uses, and
  whichever of this plan and rex-mode ships second wires `ele run status`
  and the queue to `narrow_output`
- Each item updates `.documentation/specs/super-agent.md`, each existing spec
  that describes behaviour it changes (`design.md` for hooks, the start
  block, the backup and plan front matter; `stop-check.md`; `dev.md`;
  `checkpoint-and-ticket-audit.md`), and the docs page for what it ships, in
  the same change, each command checked against its `--help`;
  super-agent-skill writes the overview and the docs rows

## Actions

- [ ] run-probe: in a live tab launched the way `ele run spawn` will launch
      one, check each harness fact the design rests on: a variable set in the
      launch reaching hooks and the Bash tool, and a nested `claude -p`
      inheriting it; a PreToolUse deny of `AskUserQuestion` returning its
      reason to the model; the Notification hook's matcher and payload, and
      whether a guard's `ask` raises it; `rex send` plus enter and
      `SendMessage` each starting a turn in an idle tab, with
      UserPromptSubmit `additionalContext` reaching the model; how a rex-sent
      and a `SendMessage` prompt are recorded in the transcript against a
      typed one, and how a picker answer is recorded and whether a session
      can write anything that reads as one; whether a Bash tool call has
      `CLAUDECODE` set and a terminal on stdin, and whether a session can
      open a Rex shell tab and type a command and its confirmation there;
      `GIT_CONFIG_COUNT` blocking a push by remote name and by explicit URL;
      `claude -n` setting the `SendMessage` address; a slash command with
      brief text as the opening prompt running the skill; a background
      shell's exit waking the coordinator; `rex window close` firing
      SessionEnd; SessionEnd's reason and SessionStart's source at `/clear`;
      whether Stop hooks run in order and how one hook sees that another
      continued the turn; whether a turn stalled on an API error fires any
      hook; and the time a gated hook adds to a Bash call outside a run and
      inside one
  - done when each fact has a dated line under this item saying what was seen,
    or that it could not be provoked, which counts as failed, and on which
    Claude Code and Rex versions; and each failed fact that a Decision or an
    item rests on has that Decision or item revised, with the user, before
    spec-check starts
- [ ] spec-check: internal/spec parses a `kind: spec` file, its requirements
      with done-whens and the plans they are assigned to, decisions, plans
      with their repositories and `deny:` lines, lockstep groups and open
      questions; `ele spec check [<path>]`, with no path checking every
      `kind: spec` file in the checkout, at two levels, ready to plan on the
      spec alone and ready to run once its plans are started; `ele spec show`
      printing the spec's requirements against the plans delivering each; the
      `programme:` key in internal/plan; `.documentation/specs/super-agent.md`
      started with the format and both levels, and this plan's front matter
      given `spec:` for it
  - done when `ele spec check` exits 1, naming each, on a spec with a
    requirement without a done-when or not assigned to a named plan, an open
    question that blocks one, or a duplicate id, and exits 0 on one with
    none; a spec ready to plan fails ready to run, naming each, for an
    assigned plan not started, a plan whose `programme:` does not point
    back, a repository with neither `deny:` lines nor `deny: none`, an
    unresolved cross-plan `blocked:`, a lockstep member that does not exist
    and a cycle among the run's plans, and passes with none; `programme:`
    resolves in another checkout and a plan holding both `spec:` and
    `programme:` parses; `ele spec show` lists each requirement with its
    plans; each test seen red with its rule removed
  - blocked: run-probe
- [ ] spec-skill: `/ele:spec new <name>`, `plans <spec>` and `check`, with
      its template and reviewer file, following `/ele:plan`'s rounds,
      grounding, designs and review loop by pointer, and `plans` running
      `/ele:plan convert` on the spec by pointer, each plan given its
      `programme:`; `new` will not finish with a blocking question open
  - done when the skill lint passes with its rows in `docs/commands.md` and
    `README.md`, and the user has been asked whether to run `task eval` on
    cases where `/ele:spec check` names a blocking open question and an
    unassigned requirement, `new` stops with a blocking question open, and
    `plans` on a two-repository spec writes two plans `ele spec check`
    accepts as linked, and they pass, or the tick says the user declined and
    the behaviour is unobserved
  - blocked: spec-check
- [ ] spec-adopt: `/ele:spec adopt <plan>` writes a spec from a programme
      already under way: a coordinating plan and the plans in other
      repositories its items and `blocked:` lines name, each requirement and
      decision drawn from those plans and confirmed with the user, and each
      plan given its `programme:`, so a live programme moves under
      `/ele:super-agent` mid-flight without being re-planned
  - done when the user has been asked whether to run `task eval` on a case
    adopting a scaffolded coordinating plan and two plans in other
    repositories, stopping at the proposed spec, which names each plan and
    puts each requirement on one, and it passes, or the tick says the user
    declined; and a test running `ele spec check` on a fixture of adopt's
    written output, the spec and its plans, shows it ready to plan with each
    plan's `programme:` pointing back
  - blocked: spec-skill
- [ ] run-ledger: internal/run's append-only ledger and its fold, its events
      including each commit found on a tab's checkout past its base; `ele run
      start`, taking the run's launcher with `--launcher <command>`,
      `status`, `note` (files a message from a side session or agent as a
      recorded note, read by the coordinator, never obeyed), `abort` and
      `done`; `runs` in the backup; the ledger written `0600` and named in
      `docs/data-and-privacy.md`
  - done when tests show two processes appending at once lose no line, a torn
    last line is skipped, an unknown event is ignored by the fold, `start`
    writing a run the fold reads back, its launcher with it, a commit past a
    tab's base recorded once, `ele run status` printing each tab, its item,
    peer name and state from a ledger alone, `note` recording its text with
    its sender and `status` listing it, `abort` marking every tab gone and
    the run ended, the ledger file at mode `0600`, and a backup and restore
    carrying a run
  - blocked: run-probe
- [ ] run-hooks: the tab hooks, each run entry in plugin/hooks/hooks.json
      starting no `ele` process unless `ELE_RUN` is set, and acting only for
      the session bound to the tab: bind at SessionStart, a successor after
      `/clear` taking the place of a cleared session; at Stop, idle recorded
      only on a stop no hook continues, and the stop refused once when the
      item has neither a report nor an open question; permission at
      Notification; the question recorded and the dialog refused at
      PreToolUse `AskUserQuestion`; answers delivered at UserPromptSubmit;
      cleared or gone at SessionEnd by its reason; `ele run report`, carrying
      the decisions the tab took and its keep lines, `answer` and `wait`,
      which reports a tab stale when it has not bound within a set time of
      its spawn, recorded no event for a set time while working, or left an
      answer undelivered past a set time
  - done when tests show a question and its options recorded with the dialog
    refused, an answer delivered once and marked, a stop with neither report
    nor question refused once, a nested session's events ignored, a cleared
    tab's successor bound and the tab not gone, and `ele run wait` returning
    on a question, report, permission wait, gone tab, moved HEAD, idle with
    neither report nor question, an unbound tab past its time, a silent
    working tab past its time or an undelivered answer past its time, but
    not on idle alone; a hooks.json test fails a run entry not gated on
    `ELE_RUN`
  - blocked: run-ledger
- [ ] tab-skills: in a run tab, read from `ELE_RUN`, `/ele:plan` pickup skips
      the task card's start question and does not stop for the user's
      commit; `/ele:checkpoint` sends its tick and commit proposal up as a
      question and, approved, commits through `ele run commit` instead of
      printing a command; `ele stop-check` skips the notes ask, the tab's
      notes going into its report as keep lines
  - done when tests show stop-check asking no notes in a run tab and asking
    as today outside one; and the user has been asked whether to run `task
    eval` on cases where pickup in a run tab asks no start question and the
    checkpoint's proposal in a run tab is recorded as a run question with no
    printed commit command, and they pass, or the tick says the user
    declined and the behaviour is unobserved
  - blocked: run-hooks
- [ ] run-gate: `ele run spawn`, `close` and `next` (prints the next free
      item per repository and the tab that would take it) with a Rex launcher
      behind an interface, calling `$REX_BIN_DIR/rex` when `rex` is not on
      `PATH`; a tab launched with the run's launcher on `/ele:plan` pickup of
      its item, as the Decisions say; the spawned tab's git environment
      blocks every push, and a PreToolUse `Bash` guard, built on cmd/ele's
      shell scan, denies git writes, `rex`, `ele run mode` and the spec's
      `deny:` commands, asking on a command it cannot parse; one writing tab
      per checkout; a fresh tab per item, closed once its item is reported,
      committed and idle, a read-only tab once its verdict is recorded and it
      is idle
  - done when the guard's table denies `git push`, `git -C x push`, `sh -c
    "git push"`, `rex window new`, `ele run mode`, a `deny:` glob and a bare
    `git commit`, passes `git status`, and asks on an unparseable command;
    in the environment `spawn` builds, a `git push` run from a script the
    guard does not parse fails, by remote name and by explicit URL; `spawn`
    launches with the run's launcher, and with `claude` where the run names
    none; `spawn` refuses a spec not ready to run, an uncommitted reported
    item, a second writing tab in a checkout, another run's live tab there
    and an omp launcher, and names a dirty checkout a gone tab left; `next`
    names the item `spawn` would take; `wait` closes a reported, committed,
    idle tab and a read-only tab with its verdict recorded, and not an
    unreported one, with a fake launcher
  - blocked: run-hooks, spec-check
- [ ] push-queue: `ele run queue`, `hold` and `release`, the queue derived from
      git per repository and joined to the ledger's commits and the spec's
      lockstep groups, the push command per repository carrying only the
      pushable commits; `ele run action add` and `done` for each other
      action waiting on the user, a deploy, a message to send or an approval
      to get, listed until the user closes it; `ele run align` and `aligned`,
      an alignment pass or plan audit run read-only in its own tab after a
      commit, and `spawn` refusing while one is due
  - done when tests show a held commit cutting the pushable prefix, `release`
    restoring it, a lockstep group held until every member is pushable, the
    push command naming the last pushable commit, a foreign commit a push
    would carry named, an open action listed until closed, an alignment due
    after another plan's commit, cleared by a holds verdict, a misaligned
    verdict in a checkout with no item tab spawning a one-off writing tab
    for the edits, and a
    misaligned verdict keeping `spawn` refusing until the plan file changes
    or the user rules
  - blocked: run-gate
- [ ] auto-pilot: `ele run mode` granting auto-pilot as the Decision says;
      `/ele:super-agent <spec> auto`; the `run_commits` config option;
      `ele run commit`, under auto-pilot or on the user's yes in the
      coordinator's transcripts; `ele run answer --by auto-pilot` with
      provisional answers, the digest's batch confirm and overturn; the
      exception wording for the user's Git rule shown to them
  - done when tests show `mode` granting on a typed `/ele:super-agent <spec>
    auto` or `auto-pilot on` in the coordinator; `mode` refused in a tab, on
    a relayed or rex-sent prompt, on a typed prompt naming auto-pilot
    without asking for it, from a session's Bash call with the run and
    session variables stripped, and from a terminal outside any session;
    `commit` refused without `run_commits`, without auto-pilot or a yes in a
    coordinator transcript, including with a ledger answer marked the user's
    and no matching picker result, without a bound tab, its assigned item, a
    conventional message, a covering checkpoint or exactly one box flipped,
    and on success one commit holding only the named paths, its yes found in
    a transcript from before the coordinator's `/clear`; `answer --by
    auto-pilot` refused with auto-pilot off, on an unrecommended option
    without a cite, an unknown id, an action record, or a moved spec; an
    overturned answer writing its plan's inbox line; `done` refused with an
    answer neither confirmed nor overturned
  - blocked: push-queue, tab-skills
- [ ] run-resume: `ele session-start` prints the run's block in the spec's
      checkout and adds a coordinator session after a `/clear` or compaction
      as the Decision says; `ele stop-check` adds a line when a run has live
      tabs and no `ele run wait` is armed, and counts a question the
      coordinator relays during `/ele:super-agent` as it counts one asked
      during a plan run
  - done when tests show the block printed after `/clear` in a run's
    coordinator checkout and not elsewhere, the new session listed as the
    run's coordinator, the stop-check line present only with live tabs and
    no wait armed, and a relayed question in a `/ele:super-agent` run not
    counted as work for the notes ask
  - blocked: run-ledger
- [ ] super-agent-skill: `/ele:super-agent <spec> [auto]`, its loop of start
      or resume, asking for the run's launcher where the coordinator's
      `CLAUDE_CONFIG_DIR` is set, wait, judge, answer or ask, align, spawn
      and queue; asking in its picker whether a ready group is safe to push
      or deploy before showing the push command or closing a deploy action;
      proposing tabs' keep lines as notes; the spec's overview,
      `docs/super-agent.md`, the docs rows; `/ele:dev` and `/ele:plan` naming
      the level above when work outgrows them
  - done when the skill lint passes; the user has been asked whether to run
    `task eval` on a case running `/ele:super-agent <spec> auto` on a spec not
    ready to run, which names `ele spec check` and opens no tab, and it
    passes, or the tick says the user declined; `/ele:dev`'s size stop names
    `/ele:plan` and `/ele:plan new` names `/ele:spec` for work spanning
    repositories
  - blocked: auto-pilot, run-resume, spec-skill
- [ ] two-repo-run: a real run over two repositories of a programme already
      under way, chosen with the user at pickup and adopted with `/ele:spec
      adopt`, first with auto-pilot off and then on, with `run_commits` set
      and the clone's build loaded as the Decision says, the run including at
      least one held commit, one alignment pass and one `/clear` of the
      coordinator mid-run
  - done when, read from the coordinator's and the tabs' transcripts, in both
    halves the user typed none of Requirement 10's prompts and no commit,
    no tab or coordinator ran a push or `rex capture`, each push command was
    shown only after the user's yes in the coordinator's picker and the
    user's push of it carried only the pushable commits, every tab was
    closed without the user asking, a held commit and an alignment pass
    each appeared in the queue or digest, the run went on after the
    coordinator's `/clear` with no question re-asked, and the coordinator's
    context at the end is recorded; with auto-pilot off every question,
    commit included, reached the coordinator's picker, and the count of
    picks that only accepted a recommendation is recorded; with it on every
    auto-pilot answer reached the digest
  - blocked: super-agent-skill, spec-adopt
- [ ] Fold each Decision through `/ele:plan-audit close
      .documentation/plans/super-agent.md`, then what this plan built and its
      out-of-scope lines as `Not doing:` into
      `.documentation/specs/super-agent.md`; propose the omp-tabs plan
      candidate through `/ele:remember`; ask the user whether the
      `rex-plan-fanout` recipe is retired, their answer going in this
      action's tick line; run `ele plan done
      .documentation/plans/super-agent.md`, and delete this plan

## Inbox

- 2026-12-11, from planning: `/ele:super-agent <plan>` runs a single plan in
  one repository without a spec, its items in fresh tabs one at a time, with
  the run's ledger, questions, auto-pilot, commits and push queue; today a
  run needs a `kind: spec` file ready to run, and no requirement or done-when
  covers a one-plan run

## Out of scope

- omp tabs: `spawn` refuses omp; no omp-support action adds the tool-call
  handler a run tab's guard and question hooks need, so the closing action
  proposes omp tabs as a plan candidate (ruled 2026-12-11, from the plan's
  rounds)
- Runs outside Rex: the launcher is Rex only, other launchers fitting the
  same interface later (ruled 2026-12-11, from the plan's rounds)
- A cross-repository cycle check in `ele plan check`: only `ele spec check`,
  over a run's bounded set of plans, checks cycles (ruled 2026-12-11, from the
  plan's rounds)
