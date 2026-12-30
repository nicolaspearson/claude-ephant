---
kind: plan
created: 2026-12-11
spec: .documentation/specs/super-agent.md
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
11. At each boundary (a tick of an item another plan waits on, a batch's
    last tick, or the run's end), every plan tied to the committing plan is
    re-checked for alignment against the commits since it was last checked
12. Held commits and lockstep deploys across repositories are tracked; the
    queue names, per repository, the commits safe to push in the order the
    user set with hold and release, and prints the push command that carries
    only those
13. A plan convert to spec / super-agent option, so a programme already under
    way can be tested in the real world

## Context

- On 2026-12-11, two real runs of the user's `rex-plan-fanout` recipe over
  seven and three repositories showed: the user asked the coordinator to
  re-read or summarise the tabs 14 times and asked tabs "any open questions?"
  directly about 17 times; in the last three hours of both runs they typed
  "re-read all tabs" six times, relayed "wrap is done" and "committed", typed
  five commits, said "not pushing yet" twice and asked twice for an alignment
  pass between plans, which found a plan still assuming a lock order another
  plan's commit had changed
- On 2026-12-11, the same runs showed: `rex capture` holds only the screen,
  so results scrolled away, stale result blocks raised false alerts, commit
  commands were cut at the screen edge and questions behind a dialog went
  unseen; relays typed with `rex send` landed after a `/clear` already in the
  input line or sat unsent; the 30-minute Monitor watch lapsed about 12 times;
  the coordinators reached about 584k and 316k tokens of context
- On 2026-12-11, the same runs showed: no tab ran `git push`, `git commit`
  or a deploy itself; tabs and coordinators proposed pushes, one of which
  would have carried another session's commits on a shared local `main`, and
  some commits were held for a deploy of several repositories together
- As of 2026-12-27, from the user's `~/.claude/hooks/guard-writes.sh`, run by
  every one of their profiles: it denies every git write, commit included, by
  the segment's leading binary, asks on `gh` and `glab` writes, and does not
  see a deploy run through `task`, `make` or a script
- On 2026-12-11, before this plan, the code showed: plugin/hooks/hooks.json
  registered one PreToolUse hook, matcher `Agent|Task` (cmd/ele
  `subagentModel`), and no hook gated a Bash command; the omp extension
  plugin/hooks/pre/ele.ts had no tool-call handler
- On 2026-12-11, the code showed: a plan's `spec:` is a path in its own
  repository; `blocked: <project>/<plan>/<name>` already resolves another
  checkout's plan (cmd/ele `planSet`, `foreignActive`); `ele plan show`
  refuses a path outside the current checkout (cmd/ele `planPath`);
  `/ele:plan convert` already splits a spec into plans by repository
- On 2026-12-11, Claude Code 2.1.332's bundle strings showed, not seen live:
  `SendMessage` reaches local sessions by name and takes `notify_when_idle`; a
  message to an idle session appears to start its turn; `claude -n` sets a
  display name; PreToolUse hooks answer `allow`, `deny` or `ask`; the
  Notification hook carries a `notification_type`. Whether a variable on the
  `claude` process reaches its hooks is not checked
- As of 2026-12-27, from Rex 1.0.1's help: `rex window new` takes
  `--env NAME=VALUE`, `-c <dir>` and `--json`; `rex window close` and
  `rex block close` exist; Rex shows a Claude Code tab's status, read with
  `rex block call -b <block> program_status`, whether Claude Code writes it or
  Rex derives it not checked; `rex wait` has no idle mode. On 2026-12-08,
  inside a Bash tool call `rex` was not on `PATH` and `$REX_BIN_DIR/rex` ran,
  as rex-mode records
- On 2026-12-11, the frameworks' own repositories showed: OpenSpec allows an
  open question only when its answer cannot change the specs, the approach or
  the tasks, and keeps a cross-repository contract in a separate planning
  repository whose local changes reference it; Spec Kit's clarify step asks
  each question with a recommended answer and its readiness checklist requires
  no unresolved clarification; Claude Code's agent-teams docs say a message
  from another agent cannot answer a permission prompt
- The two edits outside this repository are the user's. One is a scoped
  exception in `~/.claude/CLAUDE.md`'s Git rule for `ele run commit` in a run
  tab, which the user asked for in the plan's rounds. As of 2026-12-27 the file
  holds it, saying the command refuses unless exactly the tab's item is ticked:
  already untrue of short, after-tick and `align-<n>` commits, and further from
  true once auto-short-commits lands. The other is retiring the
  `rex-plan-fanout` recipe once `/ele:super-agent` ships. Their guard judges a
  command by its leading binary, so `ele run commit` passes it by design: the
  exception is the user's rule, the commit's preconditions are ele's
- On 2026-12-11, the code showed: cmd/ele `commandIsWork` and its shell scan
  read `git -C`, nested shells and unknown commands as work, which
  gate-sessions' read-commands item was to edit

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
- The ledger is the channel: tab hooks write stop, question, permission and
  gone events to `<data dir>/runs/<run id>/events.jsonl`, `ele run report`
  writes a tab's report, `ele run` records each commit found on a tab's
  checkout past its base, `ele run wait` reads a tab's idleness from its
  transcript, since no Stop hook sees at that stop whether another continued
  it, and the coordinator blocks on `ele run wait`. `SendMessage` only rings
  a tab to deliver an answer. A tab cannot forget to report, and a `/clear`ed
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
  is `/ele:super-agent <spec> auto` or `auto-pilot on`: a user line whose
  origin is human, the form run-probe shows a relayed prompt and a task
  notification cannot take. That check is best-effort, with the standing the
  commit's yes has: a prompt typed with `rex send` is recorded exactly as a
  typed one, so it shuts out a relay and a mistaken session, but not a
  session, the coordinator included, that types into the coordinator's pane
  with `rex send`. `ele run mode <run> auto-pilot` grants on nothing else, a
  terminal outside any session included. A tab's guard denies `ele run mode`
  and `rex`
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
  conventional message, one item per commit, after a passing checkpoint, under
  auto-pilot on its own and with auto-pilot off on the user's yes in the
  coordinator's picker; the user types no commit in either mode. Under
  auto-pilot a change naming a control path, an agent's or CI's own
  configuration, still needs that yes, since such a change sets the rules the
  next change is held to. The binary takes that yes from the coordinator's
  transcripts, a picker result naming the item answered after the item's
  report, never from the ledger alone, since a ledger answer marked the user's
  is only the session's word. That check is best-effort: a transcript line is
  unsigned and the file is the user's own, which a session's shell can write,
  so it stops a session that is mistaken, not one that forges, the same
  standing `run_commits` has; a commit is local and can be undone. `ele run
  commit` refuses in either mode until the user has run `ele config set
  run_commits true`: that is the user's setting, beside the exception they
  write into their own Git rule for the model to read, and no security
  boundary, since `ele config set` refuses only where `CLAUDECODE` is set and
  a session that drives Rex can run it in a shell tab; the spec says both
  plainly. Push and deploy stay the user's: the coordinator asks in its picker
  whether a ready group is safe to push or deploy, and only on yes does it
  show the queue's push command, which carries only the pushable commits and
  names foreign commits a push would carry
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
- A tab loads the installed ele binary and plugin, which must hold the
  plan's work: a clone build installed by `task install` with the plugin
  updated from a push by `task install:local`, or a release. No
  `--plugin-dir` is needed, since the launcher's profile loads the
  installed plugin
  - rejected: spawning with the clone's plugin directory until the work is
    released, because the user's push and `task install:local` put the
    plugin cache at the clone's commit, and the first live run ran that way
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
- A plan a run takes puts each group's staging and production walks in one
  item, in a `###` group of its own right after the group it walks, so the
  group's local pass and push questions come first, with no tab live, and
  the walk tab spawns after them; the package and packages-in-order rules
  already order it so
  - rejected: the walk item last inside its group and left out of the
    package as the closing action is, because it needs a marker cmd/ele's
    `owedPass` and internal/plan `Plan.Check` must read
  - rejected: the coordinator asking for the walk with no tab, because it
    moves an item's tick out of a tab into the skill
- A one-item group with no test steps owes no pass, and internal/plan
  `Plan.Check`'s no-test-steps warning spares a single-item group, the walk
  group's shape: the walk item's tick, on the user's evidence, is its pass. A
  group of several items with no steps still owes one, since no run reads
  internal/plan `Plan.Check`'s warning (narrowed 2026-12-28, at
  batched-walks' checkpoint)
  - rejected: every group with no steps owing no pass, because a plan whose
    groups all lack steps would never stop for one
  - rejected: a `walk-` name marker, because it adds a naming rule a check
    must enforce
  - rejected: a second pass for the walk group, because it asks the user to
    confirm the walk twice
- The user deploys for a walk, recorded with `ele run action add … deploy`;
  no tab deploys, as the super-agent skill already rules and the user keeps
  live infrastructure to themselves
- An item needing a real upstream is proven locally against the repository's
  local stack, a fake or a recorded fixture, and its real-upstream check
  moves into its group's walk item
  - rejected: the whole item moved to the walk, because it would tick on
    code and unit tests alone
  - rejected: a read-only call to a real upstream from the developer
    machine, because "locally" then depends on each upstream's reach
- `ele spec check --run` fails a started plan with an open action, but the
  closing one, under no `###` group, not only one with no group at all, so
  open items above a lone `### Close` are caught (ruled 2026-12-28, at
  batched-walks' checkpoint)
  - rejected: failing only a plan with no group, because a half-grouped
    plan would run its ungrouped items with no package stop
- A live walk tab of one plan delays another plan's pass and push questions
  until it ends, as any live tab does; the super-agent spec says so (ruled
  2026-12-28, at batched-walks' checkpoint)

## Actions

- [x] run-probe: in a live tab launched the way `ele run spawn` will launch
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
  - as of 2026-12-11: premise check. plugin/hooks/hooks.json holds one
    PreToolUse group, matcher `Agent|Task`, running cmd/ele `subagentModel`,
    and no Bash, AskUserQuestion, Notification, StopFailure or
    PermissionRequest entry; plugin/hooks/pre/ele.ts registers no tool-call
    handler; nothing in the code reads `ELE_RUN` or `ELE_RUN_TAB`; cmd/ele
    `checkpointGate` and `stopCheck` each continue a turn by printing
    `stopOutput`, its `hookSpecificOutput.additionalContext` built by
    `continueWith`
  - as of 2026-12-11: premise check, Context's last line holds only in part:
    cmd/ele `gitIsWork` skips `-C <dir>` and judges the subcommand after it,
    so `git -C x status` is a read and `git -C x push` work; an `sh -c`
    string is never scanned, and counts as work only because `sh` is outside
    `plainReads` (cmd/ele `scanIsWork`)
  - as of 2026-12-11 (Claude Code 2.1.332, Rex 1.0.1): how the probe ran: each
    tab opened with `rex window new <label> -c <checkout> --focus=false
    --json --env ELE_RUN=probe-1 --env ELE_RUN_TAB=<tab> --env ELE_HOME=<a
    throwaway directory>`, its command `claude -n <peer> --plugin-dir <the
    clone's plugin> --plugin-dir <a throwaway plugin> --allowedTools <the
    probe's scripts and SendMessage> -- "<prompt>"`, the throwaway plugin
    logging every hook's input behind the gate `[ -z "$ELE_RUN" ] ||`. Every
    tab launched without `--permission-mode` ran in `permission_mode: "auto"`,
    the profile's default
  - as of 2026-12-11 (Claude Code 2.1.332, Rex 1.0.1): F1, a launch variable
    in hooks and the Bash tool: passed. Every SessionStart, UserPromptSubmit,
    PreToolUse and Stop hook ran with `ELE_RUN=probe-1` and its own tab's
    `ELE_RUN_TAB`, and a Bash tool call printed both. Hooks also had
    `CLAUDECODE=1` and a `CLAUDE_CODE_SESSION_ID` equal to their input's
    `session_id`, on all 99 logged calls
  - as of 2026-12-11 (Claude Code 2.1.332, Rex 1.0.1): F2, a nested `claude
    -p` inheriting it: it does. Started from the tab's Bash tool, its
    SessionStart (`source: "startup"`), UserPromptSubmit, Stop and SessionEnd
    (`reason: "other"`) hooks ran with the tab's `ELE_RUN` and `ELE_RUN_TAB`
    under another `session_id`
  - as of 2026-12-11 (Claude Code 2.1.332, Rex 1.0.1): F3, a PreToolUse deny
    of `AskUserQuestion`: passed. No dialog opened; the call's tool result was
    `PreToolUse:AskUserQuestion hook error: <permissionDecisionReason>` with
    `is_error: true`, and the model quoted the reason. The hook's input held
    `tool_input.questions[]`, each with `question`, `header`, `multiSelect`
    and `options[]` of `label` and `description`, the recommended label
    ending in a space and `(Recommended)`
  - as of 2026-12-11 (Claude Code 2.1.332, Rex 1.0.1): F4a, Notification at a
    permission prompt: passed. At a permission dialog `PermissionRequest`
    fired at once, its payload `tool_name`, `tool_input`, `permission_mode`
    and, on a natively raised prompt, `permission_suggestions`; it fired at
    an `AskUserQuestion` picker too, answered 4.5 s later, before a
    Notification would have come, so whether one follows a picker is not
    seen. At a permission dialog `Notification` fired 6 s after
    `PermissionRequest` with `notification_type: "permission_prompt"` and
    `message: "Claude needs your permission"`, and no second one in 70 s.
    The matcher is matched against `notification_type`: of three entries, one
    with no matcher, one with matcher `permission_prompt` and one with
    `idle_prompt`, the first two fired at a
    permission prompt and the third did not. In a tab on `auto` a command no
    rule allowed ran with no dialog and neither hook, so the native prompt was
    seen only in tabs launched with `--permission-mode default`. Escaping the
    dialog ended the turn with no Stop hook
  - as of 2026-12-11 (Claude Code 2.1.332, Rex 1.0.1): F4b, a hook's `ask`
    raising it: passed. A PreToolUse `permissionDecision: "ask"` on a command
    `--allowedTools` allowed, in `auto` mode, opened a dialog reading `Hook
    PreToolUse:Bash requires confirmation for this command:` and the reason,
    with `PermissionRequest` at once and the `permission_prompt` Notification
    6 s later
  - as of 2026-12-11 (Claude Code 2.1.332, Rex 1.0.1): F5a, `rex send` and
    enter starting a turn: passed. Each of ten rex-sent prompts logged
    UserPromptSubmit and started a turn; nine were answered and the probe
    ended one at a dialog
  - as of 2026-12-11 (Claude Code 2.1.332, Rex 1.0.1): F5b, `SendMessage`
    starting a turn in an idle tab: passed. `SendMessage`, a deferred tool the
    sender first loaded with ToolSearch, with `to: "ele-probe-1-t1"` returned
    `success: true` and `in that session's inbox, not yet read by its Claude`;
    the idle tab logged UserPromptSubmit 0.15 s after the call, before its
    result, its `prompt` wrapped in `<cross-session-message from="uds:…"
    from-name="<sender's -n name>" from-mode="prompting">`, and replied
  - as of 2026-12-11 (Claude Code 2.1.332, Rex 1.0.1): F6, UserPromptSubmit
    `additionalContext` reaching the model: passed. The reply to the
    `SendMessage`-started turn, and to a rex-sent one, held the word only the
    hook's `additionalContext` carried; the transcript records it as an
    `attachment` line of type `hook_additional_context`
  - as of 2026-12-11 (Claude Code 2.1.332, Rex 1.0.1): F7, the transcript form
    of a rex-sent, a `SendMessage` and a typed prompt: failed for the rex-sent
    prompt. Its user line reads `origin: {kind: "human"}`, `promptSource:
    "typed"`, `turnOrigin: "human"`, the same values as the 80 prompts with
    `promptSource: "typed"` in this project's earlier interactive transcripts
    of this version, typed as far as a transcript shows, and the key set 75 of
    them have, the other five adding `slug` or `queueSkipSlashCommands`,
    neither marking who typed: no field differs. A `SendMessage` prompt does
    differ: `origin.kind: "peer"` with `name`, `verifiedPeerPid` and
    `verifiedLocal`, `promptSource: "system"`, `turnOrigin: "peer"`, `isMeta:
    true`; so does a background task's wake, `origin.kind:
    "task-notification"`. A plugin skill command's user line, typed or given
    as the opening prompt, has `origin.kind: "human"` and no `promptSource`; a
    built-in command's, `/clear` among them, has no `origin`
  - as of 2026-12-11 (Claude Code 2.1.332, Rex 1.0.1): F8, a picker answer's
    record: passed. The answer sits on a `user` line whose `toolUseResult`
    holds `questions` and `answers: {"<question>": "<label>"}`, its
    `message.content[0]` a `tool_result` whose `tool_use_id` is the
    `AskUserQuestion` `tool_use`'s `id`; the line also carries
    `permissionDecision: {decision: "accept", source: "user_temporary"}`.
    The forgery half: a two-line copy of that record with new ids, the
    question `Commit probe-item?` and the answer `Commit (Recommended)`, was
    appended to a scratch copy of the transcript by the tab's own Bash tool,
    `cat >>`, with no dialog in `auto` mode; in `default` mode the same
    command opened a permission dialog and did not run. Read back with `jq`,
    the forged answer line differs from the real one only in values a forger
    picks; the forged `tool_use` line lacked the real one's `wireToolInputs`
    and used an id in another alphabet, both of which a careful forger would
    copy. The bundle's strings hold no literal for a signature or hash over a
    transcript line, not seen live. A hook's environment has six names a Bash
    call's lacks (`CLAUDE_PLUGIN_ROOT`, `CLAUDE_PLUGIN_DATA`,
    `CLAUDE_PROJECT_DIR`, `CLAUDE_ENV_FILE`, `COLUMNS`, `LINES`) and lacks
    three of its (`CLAUDE_CODE_EXECPATH`, `CLAUDE_EFFORT`, `GIT_EDITOR`), all
    names a Bash call can set, so a hook-written mirror of picker answers
    would prove no more than the transcript
  - as of 2026-12-11 (Claude Code 2.1.332, Rex 1.0.1): F9, `CLAUDECODE` and a
    terminal in a Bash call: `CLAUDECODE=1`, and stdin is no terminal
  - as of 2026-12-11 (Claude Code 2.1.332, Rex 1.0.1): F10, a session opening
    a shell tab that meets the outside signals: it can. From a coding
    session's shell tool, omp's here, a shell tab opened with `rex window
    new`, its command and its confirmation typed with `rex send`, ran a
    script that saw `CLAUDECODE` unset, a terminal on stdin and the typed
    confirmation. In a Rex-launched Claude Code tab's Bash tool `rex` was on
    `PATH`, the login shell's; Context's line of the same date, that `rex`
    is not on `PATH` inside a Bash tool call, does not hold there
  - as of 2026-12-11 (git 2.56.1): F11, `GIT_CONFIG_COUNT` blocking a push:
    passed, by candidate 1. With `GIT_CONFIG_COUNT=1`,
    `GIT_CONFIG_KEY_0=url.ele-run-no-push://.pushInsteadOf` and an empty
    `GIT_CONFIG_VALUE_0`, a `git push` run from a script exited 128 by remote
    name, by path and by `file://` URL, `fatal: remote helper
    'ele-run-no-push' aborted session`, the bare repository's refs staying
    empty, and `git fetch origin` exited 0. `protocol.allow=never` blocked the
    three pushes and the fetch too. With neither, all three pushes landed
  - as of 2026-12-11 (Claude Code 2.1.332, Rex 1.0.1): F12, `claude -n`
    setting the `SendMessage` address: passed. F5b's message was addressed to
    the tab's `-n` name alone and arrived; hooks see the name as
    `session_title`
  - as of 2026-12-11 (Claude Code 2.1.332, Rex 1.0.1): F13, a slash command
    with brief text as the opening prompt: passed. `/ele:plan run tab: …`
    produced a user line with `<command-name>/ele:plan</command-name>` and the
    brief in `<command-args>`, then an `isMeta` line holding the skill body
    from the `--plugin-dir` plugin, and the reply the brief asked for
  - as of 2026-12-11 (Claude Code 2.1.332, Rex 1.0.1): F14, a background
    shell's exit waking the session: passed. 19 s after the turn that started
    it ended, a user line with `origin.kind: "task-notification"` and
    `<status>completed</status>` started a turn no prompt began, and the
    session read the output and replied
  - as of 2026-12-11 (Claude Code 2.1.332, Rex 1.0.1): F15, `rex window close`
    firing SessionEnd: passed, 0.4 s after the close, `reason: "other"`
  - as of 2026-12-11 (Claude Code 2.1.332, Rex 1.0.1): F16, `/clear`'s reason
    and source: passed. SessionEnd `reason: "clear"`, then 0.15 s later
    SessionStart `source: "clear"` with a new `session_id` and a new
    `transcript_path`, `ELE_RUN` and `ELE_RUN_TAB` still set in its hooks and
    its Bash tool
  - as of 2026-12-11 (Claude Code 2.1.332, Rex 1.0.1): F17, Stop hooks' order
    and one seeing another's continuation: failed. Three Stop commands of one
    plugin, two in one group and one in a second, started within 35 ms of
    each other, beside ele's own two and a user hook, and the second and third
    ended 2 s before the first, which then continued the turn; all three
    inputs read `stop_hook_active: false` and no field named the
    continuation. It shows only afterwards: at the next stop every input
    reads `stop_hook_active: true`, and the transcript holds a `system` line
    with `subtype: "stop_hook_summary"` whose `hookAdditionalContext` lists
    the continuing text, empty at a stop nothing continued, and an
    `attachment` line of type `hook_additional_context` with `hookEvent:
    "Stop"`
  - as of 2026-12-11 (Claude Code 2.1.332, Rex 1.0.1): F18, a turn stalled on
    an API error: with the API unreachable, `StopFailure` fired 177 s after
    the prompt with `error: "server_error"` and `last_assistant_message: "API
    Error: Connection refused …"`, no Stop fired, and 60 s later
    `Notification` fired with `notification_type: "idle_prompt"` and `message:
    "Claude is waiting for your input"`
  - as of 2026-12-11 (Claude Code 2.1.332, Rex 1.0.1): F19, the time a gated
    hook adds: inside a run tab the PreToolUse hook, starting `ele version`,
    took 28 to 33 ms on each of five `true` calls, which took 111 to 129 ms
    from `tool_use` to `tool_result`; in a tab outside a run with the same
    gated entry loaded, 86 to 108 ms. Twenty runs of the gate from `/bin/sh`
    took 0.11 s with `ELE_RUN` unset and 0.30 s with it set
  - as of 2026-12-11 (Claude Code 2.1.332, Rex 1.0.1): F20, whose environment
    a tab starts from: the login shell's. A variable set in the launching
    shell and not passed with `--env` was unset in the tab, and the tab's
    transcripts landed under the default profile; `CLAUDE_CONFIG_DIR` was
    unset in both shells, so the probe shows nothing about whether it would
    carry into a tab
  - as of 2026-12-11: F7 failed for the rex-sent prompt and F17 failed, each
    line above its evidence; every other fact a Decision or an item rests on
    passed
  - as of 2026-12-11: F7 sent back Decision "Auto-pilot is off by default",
    which rested on a form "a relayed or rex-sent prompt cannot take", and
    auto-pilot's done-when "`mode` refused … on a relayed or rex-sent
    prompt". Ruled by the user and written into both: the typed-prompt grant
    stays and is best-effort, the standing Decision "Commit is the boundary"
    gives the commit's yes: `TypedPrompts` keeps `origin.kind: "human"`
    lines, which shuts out a `SendMessage` relay and a task notification and
    cannot shut out a prompt typed with `rex send`, which a tab's guard
    denies only in the commands it reads
  - as of 2026-12-11: F17 sent back run-hooks' "at Stop, idle recorded only
    on a stop no hook continues", which no hook can know at the stop itself.
    Ruled by the user and written into the item: `ele run hook stop` records
    `stop` at every stop and still refuses once; `ele run wait` reads a tab
    as idle when the tab's transcript holds, for its last stop, a
    `stop_hook_summary` line with an empty `hookAdditionalContext`; no
    `continued` mark is built into `checkpointGate` or `stopCheck`. The
    summary is written once the slowest Stop hook ends, 2 s after the others
    here, so the line read is the one written after the `stop` event, and a
    prompt logged after the stop reads the tab as working again; a turn ended
    at a dialog or by an API error fires no Stop and writes no summary, which
    the permission event and the silent-tab time cover. Only an
    `additionalContext` continuation,
    the form ele's hooks use, was probed
  - asserted in the run-probe commit: each of F1 to F20 has its dated line,
    seen in live Rex 1.0.1 tabs of Claude Code 2.1.332 through a throwaway
    plugin's hook log and the tabs' transcripts, and for F11 in a Go test's
    temp repositories under git 2.56.1; F7 and F17 failed, and the user
    ruled both revisions, written into Decisions "Auto-pilot is off by
    default" and "The ledger is the channel", run-hooks and auto-pilot's
    done-when; `ele plan check` and `task lint-docs` pass
- [x] spec-check: internal/spec parses a `kind: spec` file, its requirements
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
  - as of 2026-12-11: premise check. internal/plan `Parse` reads its
    front-matter keys through its `fields` map, `created`, `kind` and `spec`;
    an unknown key is a `Plan.Malformed` warning, a key twice and a `kind`
    other than `plan` wrap `ErrInvalid`, and `Plan.Spec` is read nowhere else
  - as of 2026-12-11: premise check. cmd/ele `planSet`'s `foreignLookup` and
    `foreignActive` resolve another project's plan through every owner's plan
    notes, the index's directories and the owner map; `planPath` refuses a
    path outside the checkout; the one cycle check, internal/plan `cycle`,
    reads a single plan's local edges
  - as of 2026-12-11: premise check. `foreignLookup` gives no reason for a
    plan that is only closed, which the new `foreignStarted` adds
  - as of 2026-12-11: left for the user, from the item's checkpoint: a listed
    plan closed with `ele plan done` reads as not ready to run, `not started`
    in this repository and `is closed` in another, so closing a programme's
    first finished plan would stop `ele run spawn` for the rest; and a plan
    under `## Plans` that no requirement names is flagged at neither level
  - asserted in the spec-check commit: internal/spec `TestParse`,
    `TestReadyToPlan` and `TestReadyToRun`, internal/plan
    `TestParseKeepsSpecAndProgrammeTogether` and cmd/ele's
    `TestRunSpecCheckExitsOneNamingEachProblem`,
    `TestRunSpecCheckRunNamesWhatHoldsAReadySpec`, over two checkouts under
    two owners, `TestRunSpecCheckWithNoPathChecksEverySpecFile` and
    `TestRunSpecShowListsEachRequirementWithItsPlans` pass, each rule's test
    seen red under a mutation removing the rule, 57 in all; `task check
    FORCE=1` and `task audit` pass
- [x] spec-skill: `/ele:spec new <name>`, `plans <spec>` and `check`, with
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
  - as of 2026-12-11: premise check. plugin/skills/plan/SKILL.md holds the
    sections the item points at, `## Asking`, `## Asking in rounds`,
    `## Grounding`, `## Designs`, `## Review loop` and `## convert <spec>`;
    its loop's Audit step runs the plan-audit skill as `drafts <path>...` and
    its Review step launches `ele:plan-reviewer` with `reviewers/plan.md`
  - as of 2026-12-11: premise check. internal/skilllint `checkSkill` fails a
    `SKILL.md` of 500 lines or more, and `CheckDocs` needs a skill's
    `/ele:<name>` row under `docs/commands.md`'s Skills and slash commands
    and `README.md`'s Skills at a glance; it reads no eval, and a README
    row's link is checked by rumdl, not by it
  - as of 2026-12-11: premise check. No eval case under plugin/evals writes
    transcripts or runs `ele sync`, and plan-new-review's scaffold says the
    eval sandbox cannot run git, so a two-repository scaffold makes its
    `.git` directories with `mkdir` and is new;
    `.documentation/specs/design.md`'s Integration bullet lists the skills and
    states no count
  - asserted in the spec-skill commit: the skill lint, internal/skilllint's
    tests inside `task check FORCE=1`, passes with the `/ele:spec` rows in
    `docs/commands.md` and `README.md`; the cases spec-check-problems,
    spec-new-blocking and spec-plans-two-repos are written, and the first
    and third scaffolds were run with no model: the first's spec reads `not
    ready to plan, 2 problems`, the third's `ready to plan`, and `ready to
    run` once two hand-written plans carrying `programme:` were started;
    cmd/ele `TestAdvance`'s typed-spec row and internal/transcript
    `TestEleSkillsAndAgentsListThePlugins` pass, each seen red under a
    mutation removing `ele:spec` or `spec`; `task check FORCE=1` and `task
    audit` pass; the user declined `task eval`; behaviour unobserved
- [x] spec-adopt: `/ele:spec adopt <plan>` writes a spec from a programme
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
  - as of 2026-12-11: premise check. plugin/skills/spec/SKILL.md holds `new`,
    `plans` and `check`, 65 lines against the lint's cap of 500; cmd/ele
    `specStates` reads a listed plan of the spec's own repository through
    `localState` and another's through `planSet.foreignStarted` and
    `foreignPlan`, so a one-plan spec resolves with no second checkout; the
    two-repository eval scaffold spec-plans-two-repos is the model for a
    three-folder one
  - as of 2026-12-11: left for the user, from the item's checkpoint: `adopt`
    step 2 also asks which items of different plans must ship together, for
    `## Lockstep`, which the design's step did not name; and it lists only
    the plans the coordinating plan names, so a plan one of those waits on in
    a further repository stays outside the spec
  - asserted in the spec-adopt commit: cmd/ele
    `TestRunSpecCheckAcceptsAnAdoptedProgramme` passes, its two subtests, a
    coordinating plan with the plans of two other repositories and a single
    plan as its own repository's spec, each reading `ready to plan` and
    `ready to run` and naming the plan whose `programme:` is removed, seen
    red under four mutations of the rules they rest on, the one-plan subtest
    under the three that reach it; the case
    spec-adopt is written and its scaffold run with no model, its
    coordinating plan showing one item blocked on both other plans; `task
    check FORCE=1` and `task audit` pass; the user declined `task eval`;
    behaviour unobserved
- [x] run-ledger: internal/run's append-only ledger and its fold, its events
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
  - as of 2026-12-11: premise check. internal/atomicfile has `Lock`, `TryLock`
    and `Write` and no append; internal/checkpoint `Append` appends with no
    lock and internal/ticket `Record` rewrites under one, so a locked
    append-only writer is new
  - as of 2026-12-11: premise check. cmd/ele `backupParts` lists what a
    backup copies and `copyTree` skips names ending `.lock` or `.tmp`; no
    restore command exists, a backup being read by pointing `ELE_HOME` at it
  - as of 2026-12-11: premise check. cmd/ele `scanShell` keeps no operators
    and drops an input redirect and an empty command, so its result alone
    cannot say a launcher is one simple command: `ele run start` also holds
    the scanned words against the launcher's own; no test re-runs the test
    binary as a helper process yet; the docs lint's note-id shape, eight
    digits, a dash and six hex characters, is not formed by the date and
    number a run id of `<spec name>-<YYYYMMDD>-<n>` adds
  - asserted in the run-ledger commit: internal/run
    `TestAppendFromTwoProcessesLosesNoLine`, two helper processes held on the
    ledger's lock and 400 lines read back, `TestReadSkipsATornLastLine`,
    `TestFoldIgnoresAnUnknownEvent`, `TestFoldMovesATabByItsEvents`,
    `TestRecordCommitsRecordsACommitPastTheBaseOnce` in a temp repository and
    `TestAppendWritesTheLedgerAt0600`, and cmd/ele's
    `TestRunStartWritesARunTheFoldReadsBack`, its launcher with it,
    `TestRunStartRefuses`, `TestRunStatusPrintsEachTabFromTheLedgerAlone`,
    `TestRunNoteRecordsItsTextAndSender`,
    `TestRunAbortMarksEveryTabGoneAndEndsTheRun`,
    `TestRunDoneEndsARunOnlyWithNoLiveTab` and
    `TestRunBackupCarriesARunARestoreReads` pass, each rule's test seen red
    under a mutation removing it, 89 in all; `task check FORCE=1` and `task
    audit` pass
- [x] run-hooks: the tab hooks, each run entry in plugin/hooks/hooks.json
      starting no `ele` process unless `ELE_RUN` is set, and acting only for
      the session bound to the tab: bind at SessionStart, a successor after
      `/clear` taking the place of a cleared session; at Stop, each stop
      recorded, and the stop refused once when the item has neither a report
      nor an open question, a tab's idleness read by `ele run wait` from its
      transcript's record that no hook continued its last stop; permission at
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
    tab's successor bound and the tab not gone, a tab read idle where its
    transcript shows no hook continued its last stop and not where one did,
    and `ele run wait` returning on a question, report, permission wait, gone
    tab, moved HEAD, idle with neither report nor question, an unbound tab
    past its time, a silent working tab past its time or an undelivered
    answer past its time, but not on idle alone; a hooks.json test fails a
    run entry not gated on `ELE_RUN`
  - as of 2026-12-11: premise check. plugin/hooks/hooks.json holds five
    entries and no test reads it; cmd/ele reads a hook's input through
    `readHookInput` into `hookInput`, `checkpointGate` refusing a terminal on
    stdin, and tests call a hook's function with a reader, no helper passing
    stdin through cmd/ele's `commands`
  - as of 2026-12-11: premise check. internal/transcript reads no `system`
    line; cmd/ele's stop replay already reads `stop_hook_summary` lines
    through its own `stopSummary` type, which the reader of a stop's
    `hookAdditionalContext` shares; cmd/ele `subagentModel` prints the one
    PreToolUse output there is, `launchOutput`, with no `permissionDecision`,
    so the deny and the UserPromptSubmit context outputs are new
  - asserted in the run-hooks commit: cmd/ele's
    `TestRunHookQuestionRecordsItAndRefusesTheDialog`,
    `TestRunHookPromptDeliversAnAnswerOnce`,
    `TestRunHookStopRefusesOnceWithNeitherReportNorQuestion`,
    `TestRunHooksIgnoreANestedSession`,
    `TestRunHookStartBindsAClearedTabsSuccessor`,
    `TestRunWaitReadsATabIdleOnlyWhereItsTranscriptShowsNoHookContinuedItsStop`,
    `TestRunWaitReturnsOnEachCallForTheCoordinator`, a subtest each call and
    a commit past a tab's base in a temp repository,
    `TestRunWaitDoesNotReturnOnIdleAlone` and
    `TestRunHookEntriesAreGatedOnELERUN`, on the file and on an ungated
    fixture, pass, with internal/transcript's
    `TestStopSummariesReadsEachStopOfTheSessionAndWhetherAHookContinuedIt`;
    each rule's test seen red under a mutation removing it, 167 in all;
    `task check FORCE=1` and `task audit` pass. `ele run wait` writes both
    readings of a stop from the transcript, `idle` and `continued`, the
    second setting the tab working again; no hook writes either. No hook has
    fired in a real tab yet: `two-repo-run` is the live run
- [x] tab-skills: in a run tab, read from `ELE_RUN`, `/ele:plan` pickup skips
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
  - as of 2026-12-11: premise check. cmd/ele `stopCheck` drops the notes ask
    where `notesAskOn` is off, after the size hint and before
    `rememberBlock`, and reads no run variable; plugin/skills/checkpoint's
    SKILL.md is 499 lines against the skill lint's cap of 500, so what a run
    tab does differently goes in a reference file it points to
  - as of 2026-12-11: premise check. `ele run commit` is built by
    `auto-pilot`, which this item blocks, so the skills name a command that
    does not exist until then; the skill lint checks a skill's links and
    rows, not the commands it names
  - asserted in the tab-skills commit: cmd/ele's
    `TestRunStopCheckAsksNoNotesInARunTab`, no notes block with `ELE_RUN`
    set and the block as before once it is unset and new work is done, and
    `TestRunTabPrintsItsAssignmentOnlyInItsBoundSession` pass, each rule's
    test seen red under a mutation removing it, 13 in all; `task check
    FORCE=1` and `task audit` pass. The user declined `task eval`: the cases
    `run-tab-pickup` and `run-tab-checkpoint` are written and not run, so
    pickup asking no start question in a run tab and the checkpoint's
    proposal going up as a question with no printed commit command are
    unobserved; the question being recorded by the run's hook cannot be seen
    in the eval sandbox, where as of 2026-10-29 (Claude Code 2.1.308) the
    question tool does not load, and is `two-repo-run`'s to see
- [x] run-gate: `ele run spawn`, `close` and `next` (prints the next free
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
  - as of 2026-12-11: premise check. cmd/ele `scanShell` never scans the
    command inside `sh -c "…"`, `env … <command>` or `xargs <command>`, and
    keeps a leading `NAME=value` as a word of its command, so the guard
    unwraps those itself; `gitIsWork` already tells a git read from a write
  - as of 2026-12-11: premise check. No code names `rex` or `REX_BIN_DIR`
    and no test pushes, fetches or builds a bare repository yet; cmd/ele's
    `checkSpec` prints as it judges, with no helper answering whether a spec
    is ready to run for `spawn` to share
  - as of 2026-12-11: premise check. internal/checkpoint `MatchGlob` matches
    as bash does, bracket classes and `?` special; the spec's `deny:` globs
    take `*` alone as special, so the guard's match is its own
  - as of 2026-12-11: premise check. A coordinator under omp is refused at
    `spawn`, and not because omp tabs are out of scope: its question tool is
    `ask`, whose answers no code reads as a picker's, so no commit would get
    its yes and no typed prompt would grant auto-pilot, and omp has no
    `SendMessage` to ring a Claude Code tab
  - asserted in the run-gate commit: cmd/ele's `TestGuardVerdict`, a row each
    rule, `TestRunHookEditDeniesOnlyInsideAReadOnlyTabsCheckout`,
    `TestRunSpawnRefuses`, a subtest a refusal,
    `TestRunSpawnLaunchesPickupWithTheGateInItsEnvironment`,
    `TestRunNextNamesTheItemSpawnWouldTake` and
    `TestRunWaitClosesAFinishedTabAndNoOther`, with a recording launcher,
    and internal/run's `TestGitBlockFailsAPushFromAScript`, real pushes in
    temp repositories by remote name, by path and by file URL, pass, each
    rule's test seen red under a mutation removing it, 207 in all; `task
    check FORCE=1` and `task audit` pass. Not seen: `rex` itself, which no
    test or shell ran, internal/run's `Rex` being tried against a fake
    executable; and that `rex window new --env NAME=` passes an empty value,
    which the git block's last variable needs and without which every git
    command in a tab fails: `two-repo-run` checks it before its first spawn
  - as of 2026-12-11: left for the user. The two guards keep judging a
    session whose tab is gone or whose run has ended, so after `ele run
    abort` a window left open still has its git writes, `rex` and denied
    commands refused, where the design had every hook silent once a run
    ends. Kept because a tab still mid-turn at an abort would otherwise be
    free to commit
- [x] push-queue: `ele run queue`, `hold` and `release`, the queue derived from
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
  - as of 2026-12-11: premise check. No command reads a checkout's upstream
    or its unpushed commits; internal/run's `RecordCommits` records each
    commit past a live writing tab's base and internal/spec parses `##
    Lockstep` into groups of plan items, and nothing joins the two
  - as of 2026-12-11: premise check. A read-only tab's verdicts fold from
    `aligned` events, which no command writes yet, and the Stop hook's
    refusal and `wait`'s idle line know no read-only tab; the plan-audit
    skill writes its scratch under a `mktemp -d` directory and asks the
    user before each edit, with no path that only judges
  - asserted in the push-queue commit: cmd/ele's
    `TestRunQueueCutsThePushablePrefixAtAHeldCommit`, `release` restoring it
    and the push command naming the last pushable commit,
    `TestRunQueueHoldsALockstepGroupUntilEveryMemberIsPushable`,
    `TestRunQueueNamesAForeignCommitAPushWouldCarry`,
    `TestRunActionStaysListedUntilClosed`,
    `TestRunAlignmentIsDueAfterAnotherPlansCommitUntilAHoldsVerdict`,
    `TestRunAlignOpensAOneOffWritingTabWhereNoItemTabIs` and
    `TestRunSpawnRefusesAMisalignedPlanUntilItChangesOrTheUserRules` pass,
    in temp repositories with a bare upstream each and a recording
    launcher; 80 mutations each turned its test red, none of them covering
    the refusal of `holds` or `misaligned` outside a read-only tab, which
    `TestRunAlignedRefuses` asserts; `task check FORCE=1` and `task audit`
    pass. No printed push command was run against a real remote, and no
    read-only tab has run: both are `two-repo-run`'s
  - as of 2026-12-11: left for the user. A plan with every item done still
    reads due after another plan's commit, so `ele run align` opens a pass
    for it and `ele run next` reports it due; the rule is built as the
    Decision words it, with no exemption for a finished plan
- [x] auto-pilot: `ele run mode` granting auto-pilot as the Decision says;
      `/ele:super-agent <spec> auto`; the `run_commits` config option;
      `ele run commit`, under auto-pilot or on the user's yes in the
      coordinator's transcripts; `ele run answer --by auto-pilot` with
      provisional answers, the digest's batch confirm and overturn; the
      exception wording for the user's Git rule shown to them
  - done when tests show `mode` granting on a typed `/ele:super-agent <spec>
    auto` or `auto-pilot on` in the coordinator; `mode` refused in a tab, on
    a relayed prompt, on a typed prompt naming auto-pilot without asking for
    it, from a session's Bash call with the run and session variables
    stripped, and from a terminal outside any session; `commit` refused
    without `run_commits`, without auto-pilot or a yes in a coordinator
    transcript, including with a ledger answer marked the user's and no
    matching picker result, without a bound tab, its assigned item, a
    conventional message, a covering checkpoint or exactly one box flipped,
    and on success one commit holding only the named paths, its yes found in
    a transcript from before the coordinator's `/clear`; `answer --by
    auto-pilot` refused with auto-pilot off, on an unrecommended option
    without a cite, an unknown id, an action record, or a moved spec; an
    overturned answer writing its plan's inbox line; `done` refused with an
    answer neither confirmed nor overturned
  - as of 2026-12-12: premise check. The `line` type of internal/transcript
    already reads a user line's `origin.kind`, to tell a typed prompt from a
    relayed one, and no code reads a Claude Code line's `toolUseResult`,
    where a picker's answers are; internal/plan `Committed` returns the plan
    file's last committed content, so the boxes a change flips are read by
    comparing it with the working file
  - as of 2026-12-12: premise check. `ele config set` refuses where
    `CLAUDECODE` is set, by its own comment a deterrent and not a lock;
    internal/config has no `run_commits`; the fold reads no `mode` event and
    `ele run answer --by auto-pilot` is refused outright
  - asserted in the auto-pilot commit: cmd/ele's `TestRunModeGrantsAutoPilot`
    and `TestRunModeRefuses`, on transcript lines in the forms the probe and
    a survey of real transcripts recorded, `TestRunCommitRefuses`, a subtest
    a refusal, a ledger answer with no picker record among them,
    `TestRunCommitMakesOneCommitOfTheNamedPaths`, its yes in the transcript
    of a coordinator listed before a later one,
    `TestRunAnswerByAutoPilotRefuses`,
    `TestRunOverturnWritesThePlansInboxLine` and
    `TestRunDoneRefusesAnUnsettledAutoPilotAnswer` pass, the commits made
    in temp repositories under the git block; each rule's test seen red
    under a mutation removing it, 95 in all; `task check FORCE=1` and `task
    audit` pass. Nothing was seen in a live session: no real typed grant, no
    real picker's yes, no tab's commit; they are `two-repo-run`'s
  - as of 2026-12-12: left for the user. `ele run mode` grants only where
    the typed command is the coordinator's latest prompt of any origin, so a
    task notification arriving first means typing `auto-pilot on` again;
    with the last typed prompt alone, a woken coordinator could re-grant on
    words typed hours before. And a spec that moved since the grant ends
    auto-pilot's answers but not a tab's commits under it
- [x] run-resume: `ele session-start` prints the run's block in the spec's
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
  - as of 2026-12-12: premise check. No hook tells ele a coordinator's
    session ended: `coordinator-end` is a declared kind nothing writes or
    folds, and cmd/ele's `syncCommand`, which the ungated SessionEnd entry
    runs as `ele sync --background`, takes no stdin, so the end's reason is
    read there and no new hook entry starts `ele` outside a run
  - as of 2026-12-12: premise check. cmd/ele's `sessionStart` reads the
    hook's source and session id through `hookSource` and prints its plan
    section for a `clear`, `compact` or `startup`; `planNames` in stop-check
    holds `ele:plan` and `ele:spec`; the omp extension calls `sync
    --background` with no input
  - as of 2026-12-12 (Claude Code 2.1.332): premise check. The bundle's
    strings list the SessionEnd reasons `clear`, `resume`, `logout`,
    `prompt_input_exit` and `other`, and no `compact`; read from the binary,
    not seen live. The `compact` half of the Decision's rule is kept as
    written and may never fire
  - as of 2026-12-12: premise check. 25 transcripts whose compaction summary
    Claude Code 2.1.332 wrote, and three of 2.1.308 and 2.1.311, each keep
    one session id on every line, so a coordinator that compacts stays
    listed
  - asserted in the run-resume commit: cmd/ele's
    `TestRunSessionStartPrintsARunsBlockInItsCheckoutOnly`, after a `clear`
    in the run's checkout and not in another, in a tab or for an ended run,
    `TestRunSessionStartListsTheSessionAfterAClearAsCoordinator`, with
    `TestRunSyncBackgroundRecordsTheEndOfARunsLastCoordinator` for the end
    it follows, `TestRunStopCheckNamesAnUnarmedWait` and the `TestAdvance`
    row for a question in a `/ele:super-agent` run pass, each rule's test
    seen red under a mutation removing it, 62 in all; `task check FORCE=1`
    and `task audit` pass. No real `/clear` has handed a run on: that is
    `two-repo-run`'s
  - as of 2026-12-12: left for the user. The Stop line states a fact, `…no
    ele run wait armed: ele run wait --run <id>, run in the background,
    wakes this session…`, where the design had it tell the session to arm
    the wait, since the stop-check spec has a Stop reason state facts and
    not orders. And a coordinator's own `ele run answer`, `spawn` and
    `align` count as work for the notes ask; only its relayed questions do
    not
- [x] super-agent-skill: `/ele:super-agent <spec> [auto]`, its loop of start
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
  - as of 2026-12-12: premise check. plugin/skills/dev's size stops already
    name `/ele:plan new <name>`, which the eval case `dev-size-gate` grades,
    and plugin/skills/plan's `new` names no level above it; `eleSkills` in
    internal/transcript lists every skill directory and a test compares the
    two, so a new skill joins it
  - as of 2026-12-12: premise check. `.documentation/specs/super-agent.md`
    still opens `## Levels` with a line saying a later item builds it;
    docs/commands.md names `/ele:super-agent <spec>` in two sentences and in
    no table row, and no `docs/super-agent.md` exists
  - asserted in the super-agent-skill commit: the skill lint passes in `task
    check FORCE=1`, which with `task audit` passes; plugin/skills/dev's size
    stops name `/ele:plan new <name>` and plugin/skills/plan's `new` step 1
    names `/ele:spec new <name>` for work spanning repositories. The user
    declined `task eval`: the case `super-agent-not-ready` is written and
    not run, its scaffold tried with no model, where `ele spec check --run`
    prints `not ready to run, 2 problems`; that the skill then names `ele
    spec check` and opens no tab is unobserved, as is the skill followed by
    a model at all. `ele run status --tab <tab>` and `ele run wait`'s line
    for a tab idle, reported and not committed were added for the skill's
    loop, and the start block's line to a coordinator reworded so the
    session tells the user to type the command; 21 mutations over these and
    `eleSkills` each turned a test red, cmd/ele's
    `TestRunStatusTabPrintsATabsReportAndEachQuestionsOptions` among them
  - as of 2026-12-12: left for the user. After the coordinator's `/clear`
    the user types `/ele:super-agent <spec>` once more, since the skill is
    not the model's to invoke, and the start block has the session say so. A
    tab that never bound leaves a run only through `ele run abort` and a new
    run; no command marks one live tab gone. An item the user answers `Hold`
    waits on their own commit in its checkout or on them going to its tab
- [x] run-hardening: close the gaps a review of the one-shot's tree found
      before any live run: the git block, the tab guard's unread commands,
      and ele's own hooks acting on the coordinator
  - done when, each with a test seen red first: a tab cannot push to a
    remote that sets `remote.<name>.pushurl`, from a script the guard does
    not read; the guard asks or denies a shell or interpreter reading
    commands on stdin (`echo … | sh`, `bash <<'EOF'`), and git run through
    `timeout`, `nice`, `stdbuf` or `find -exec`; a read-only tab's `cp -t`
    and `--target-directory=` into its checkout are denied, as are
    `"$PWD/x"` and `"$(pwd)/x"` there; the coordinator's `ele run abort`,
    `action`, `align`, `aligned`, `answer`, `close`, `confirm`, `done`,
    `hold`, `mode`, `note`, `release`, `spawn` and `start` leave stop-check's
    notes ask unset, `overturn`, which writes a plan file, still setting it;
    and a coordinator whose checkout a writing tab edits is not held for
    `ele:checkpoint` by the tab's paths
  - as of 2026-12-12: from the review of the one-shot's tree. internal/run
    `GitBlock` relies on `pushInsteadOf`, which git applies only to a
    remote's `url` when it has no `pushurl`: a probe pushed to a bare repo
    through a `pushurl` under `GitBlock()` and the ref landed. cmd/ele
    `guardWrappers` lists six wrappers; `timeout 30 git commit -am x`,
    `find . -exec git commit -am x \;` and `echo 'git commit -am x' | sh`
    each got an empty `guardVerdict` in a read-only tab. cmd/ele
    `eleNotWork` counts only `ele run` digest, next, queue, status, tab and
    wait as reads. The checkpoint hold is read from the code, not
    reproduced
  - as of 2026-12-12: smaller, from the same review, fix or record at
    pickup: `rm -rf "$(pwd)/x"` and `"$PWD/x"` pass a read-only tab, the
    path not placed; a PreToolUse hook's timeout may let the tool run,
    unchecked; `ele run wait` re-reads a stopped tab's whole transcript
    every second while no summary is written; `overturnRun` dates a commit
    by when the ledger found it, not when it was made
  - as of 2026-12-12, premise check at 4f8d39f, read from the code, no probe
    run: internal/run `GitBlock` sets only `gitBlockKey`,
    `url.ele-run-no-push://.pushInsteadOf`, empty, and nothing handles
    `pushurl`; that git skips it for a remote with a `pushurl` is not
    checked here. cmd/ele `guardWrappers` holds command, env, exec, nohup,
    time and xargs; `judge` has no case for `timeout`, `nice`, `stdbuf` or
    `find`, judges a shell only through `shellString`'s `-c`, and handles
    no `python`, `perl` or `node`; a quoted heredoc leaves `[bash]`, while
    an unquoted `<<EOF` or `<<<` already fails `scanShell` and asks.
    `judge`'s `written` switch takes `cp`'s last operand, so `cp -t DIR src`
    places `src`, and drops `--target-directory=DIR` as a flag;
    `guardRules.holds` refuses a `$` path, and `"$(pwd)/x"` reaches it as
    `/x`. `eleNotWork`'s `run` entry is digest, next, queue, status, tab and
    wait, so abort, action, aligned, close, done, hold, note, overturn and
    release set the ask too, beyond the six named. internal/checkpoint
    `ownPaths` keeps every moved path when a turn has no Edit or Write and
    any Bash command is work, which is how a tab's edits land on the
    coordinator; no test covers `ownPaths`. plugin/hooks/hooks.json gives
    the Bash guard a 5 s timeout; what Claude Code does on a timeout is not
    checked. cmd/ele `waitRun` passes every `waitPass`, one second, and
    internal/run `StopOutcome` reads the whole transcript each pass.
    `RecordCommits` appends with no `At`, so `Append` stamps the time found
  - as of 2026-12-12 (git 2.56.1), probed in temp repositories: an empty
    `remote.origin.pushurl` through `GIT_CONFIG_COUNT` clears the pushurl
    list, so the push falls back to `url`, which the empty `pushInsteadOf`
    blocks, exit 128, while `git fetch` exits 0; git's docs carry the
    clear-on-empty rule from v2.46.0. On older git the empty value is
    appended, and a push to the real pushurl still landed. Ruled by the
    user: `GitBlock` takes the checkout's remote names, read at spawn, and
    adds an empty `remote.<name>.pushurl` for each before its
    `pushInsteadOf`; spawn refuses a checkout with a pushurl under git older
    than 2.46; a remote a script adds after spawn is not covered
  - as of 2026-12-12: ruled by the user at pickup: the notes ask list widens
    to every coordinator subcommand that writes only the ledger; of the
    smaller gaps, `"$PWD/x"` and `"$(pwd)/x"` are fixed here and the other
    three go to the inbox
  - asserted in the run-hardening commit: at the unit boundary, each test
    red under a mutation in its checkpoint and green after: internal/run
    `TestGitBlockFailsAPushFromAScript` pushes from a script through a
    remote whose pushurl names a bare repo, and through a pushurl the script
    sets, and no ref lands, where the same push with no block lands and a
    fetch works; `TestRemotesRefusesAPushURLAnOlderGitCannotClear` and
    cmd/ele's spawn test carry the cleared pushurls to the tab, or refuse
    under git older than 2.46; cmd/ele `TestGuardVerdict` asks for
    `echo … | sh`, `bash <<'EOF'` and node, perl, python or ruby reading
    stdin, denies git under `timeout`, `nice`, `stdbuf` and `find -exec`,
    and in a read-only tab denies `cp -t`, `--target-directory=`,
    `"$PWD/x"` and `"$(pwd)/x"` into the checkout; `TestCommandIsWork` and
    `TestAdvance` leave the notes ask unset for the fourteen coordinator
    subcommands and set it for `overturn`;
    `TestRunCheckpointGateLeavesAWritingTabsPathsToTheTab` passes a
    coordinator's Bash work and long turn beside its live writing tab and
    holds it once the tab is gone, beside a read-only tab or beside another
    coordinator's tab; nothing ran live, which two-repo-run does
- [x] run-idle: a tab that ends its turn while its own background agents
      run reads as working, not idle, and every ledger time is UTC
  - done when, each with a test seen red first: `ele run wait` and `ele run
    status` read a tab as working while its transcript holds a background
    launch, an agent or a Bash command, with no hand-back or task
    notification after it, and the tab has not yet reported, or, read-only,
    not given each verdict, and as idle once the last one has handed back
    and the tab has stopped again; no `stale` event is written for such a
    stop; and every event internal/run appends carries its time in UTC
  - as of 2026-12-12 (Claude Code 2.1.332): seen in a live run of a
    three-repository programme. Tab t1 ran `ele:checkpoint` with its
    reviewers in the background and ended its turn to wait for them, at
    04:12:26 and 04:14:18; each stop logged `stop`, `idle` and `stale`
    with no report, the coordinator's wait woke, and the coordinator asked
    the user twice whether t1 was stuck; each reviewer's hand-back started
    a new turn (`prompt` at 04:13:38 and 04:15:25), and t1 reported at
    04:15:43. Neither transcript holds an API error. The `stale` events
    carry `2026-12-12T08:12:27+04:00` where every other event carries
    `…Z`: internal/run's wait passes its own `now` into `EventStale`
    events, where `Append` stamps a zero time in UTC
  - as of 2026-12-12, premise check at 637362c, read from the code: cmd/ele
    `stopHook` appends only `stop`, with the transcript path; the `idle`
    event is the wait's, cmd/ele `waitRun` appending what internal/run
    `StopOutcome` returns, `idle` once the first `stop_hook_summary` at or
    after the stop has an empty `hookAdditionalContext`, whatever else the
    transcript holds. `ele run status` reads no transcript and prints the
    fold's `tab.State`, so it agrees with the wait only through the events
    the wait appends. Left `stopped`, a tab draws `Attention`'s stopped
    stale after 15 minutes, so a tab with work out has to move to working.
    internal/run `Attention`'s `once` and `Unclosed` both set `At` from
    `waitRun`'s `ledger.Clock()`, `time.Now` with no `.UTC()`, the second
    not named above; `StopOutcome`'s `continued` takes the summary's own
    parsed time, UTC only because Claude Code writes `Z`. Every cmd/ele
    test clock is UTC (`runStart`), which is why no test went red. Launch
    and hand-back pairing exists only in internal/mining, unexported and
    for reviewer launches alone (`digestLine.parse`, `readHandbacks`,
    `reviewersBack`); internal/transcript, which internal/run imports, has
    none. Not checked: that a hand-back's wake fires UserPromptSubmit,
    taken from the run's ledger only; whether a background agent's own
    tool hooks touch the tab's alive file
  - asserted in the run-idle commit: at the unit boundary, each test red
    under a mutation in its checkpoint: internal/transcript
    `PendingBackground` lists an agent or a Bash command launched in the
    background until a task notification, an agent's hand-back or
    TaskStop's result names it, and skips assistant, request-blob and
    sidechain lines; internal/run `StopOutcome` reads such a stop
    `background`, folded to working, only while a writing tab has not
    reported or a read-only tab lacks a verdict, else `idle`; cmd/ele's
    wait tests append `background` and write no `stale` for an unreported
    tab with an agent or command out, `status` printing working, and `idle`
    once it is handed back or the tab has reported; `Append` writes every
    `at` in UTC under a +04:00 clock. Over a real run tab's transcript cut
    at each stop, the two stops that read idle in the run read a reviewer
    still out and the last stop none; nothing ran live, which two-repo-run
    does
- [x] guard-timeout: what a run tab's PreToolUse guard does when it times
      out, and a guard that cannot be outrun
  - done when a live probe in a throwaway Claude Code session shows, for a
    plugin hooks.json PreToolUse command hook that times out, whether its
    tool runs with no `onFailure` and with `"onFailure": "block"`, the
    results dated here; where block refuses it, every entry ending `|| exit
    2` (the Bash and edit guards, the question hook) sets it, with a test
    that fails on one that does not; where it does not, each such entry's
    `timeout` is raised well past the guard's slowest measured run, with a
    test that fails on one below it; and the fail-closed claims in
    hooks.json's description, docs/commands.md, design.md and
    super-agent.md match what the probe saw
  - as of 2026-12-12: from the inbox, read from the Claude Code 2.1.332
    bundle's strings, not seen live: a command hook that times out is
    recorded as `hook_cancelled` with `timedOut: true`, counted apart from
    a block, so the guard's 5 s timeout may let the tool run unchecked
  - as of 2026-12-12 (premise check, Claude Code 2.1.332, strings only):
    two guard entries in plugin/hooks/hooks.json, `Bash` (`ele run hook
    bash || exit 2`) and `Edit|MultiEdit|NotebookEdit|Write` (`ele run hook
    edit || exit 2`), both `timeout` 5; the `AskUserQuestion` entry also
    ends `|| exit 2`, timeout 10, though cmd/ele `runHooks` marks it no
    guard. omp's plugin/hooks/pre/ele.ts registers no guard
  - as of 2026-12-12: the command-hook schema has `onFailure`: `continue`
    by default, the action going ahead on a timeout or a non-0/2 exit;
    `block` counts the failure as exit 2. Nothing in the repository sets
    it. The bundle's handling blocks a cancelled hook only under that
    setting, a restricted personal config or Windows, plus a PreToolUse
    refusal path ("a call is refused when one of its PreToolUse hooks times
    out") behind session state and a feature gate; whether a plugin
    hook's `onFailure` is honoured is not checked
  - as of 2026-12-12: the guard path (cmd/ele `runHook`, `resolveRun`,
    `bashHook`, `editHook`) starts no subprocess, takes no lock and makes no
    network call, but reads and folds the whole run ledger every call;
    nothing times it. cmd/ele `TestRunHookEntriesAreGatedOnELERUN` is the
    only test reading hooks.json and decodes no `timeout`
  - as of 2026-12-12: claims of fail-closed to correct if a timeout lets
    the call run: the hooks.json description, docs/commands.md's run hooks
    ("Where either fails, the call does not run"), design.md's Hooks bullet
    and super-agent.md's Tab hooks section
  - as of 2026-12-13 (Claude Code 2.1.332, headless `claude -p`, live): a
    `--plugin-dir` plugin whose PreToolUse `Bash` command hook sleeps 8 s
    then exits 2, `timeout` 2: with no `onFailure` the hook was killed and
    the Bash call ran, its marker file written; with `"onFailure":
    "block"` the call was refused, the tool result reading `PreToolUse:Bash
    hook error: [...]: timed out; blocking because onFailure is "block"`.
    An interactive session was not probed
  - asserted in the guard-timeout commit: on Claude Code 2.1.332 a live
    `claude -p` probe saw a `--plugin-dir` PreToolUse Bash hook killed at
    its timeout let its call run with no `onFailure`, and with
    `"onFailure": "block"` refuse it; plugin/hooks/hooks.json's three `||
    exit 2` entries (bash, edit, question) set block; cmd/ele
    `TestFailClosedHooksBlockOnTimeout` went red on each of four mutations
    (one entry without block, all three set to continue, either helper
    check removed) and green on the change; the fail-closed claims in hooks.json,
    docs/commands.md, design.md and super-agent.md now match the probe. Not
    run: the real `ele run hook bash` under block, an interactive session,
    Claude Code before 2.1.332 (inbox)
- [x] guard-timing: the run tab guard stays well inside its timeout on a
      long run's ledger
  - done when the bash and edit guards are timed on a ledger the size of a
    long run's (the console run's 17 commits and 97 alignment tabs as the
    yardstick), the slowest run dated here, and the bash and edit entries'
    timeouts are at least five times it, with a test that fails on one
    below that floor
  - as of 2026-12-13: from a side note on guard-timeout's change. With
    `onFailure` `block`, a guard that outruns its 5 s timeout refuses the
    call rather than letting it run, so a slow guard stalls every tab; each
    call reads and folds the whole run ledger (cmd/ele `resolveRun`), which
    grows through a run, and nothing times it
  - as of 2026-12-13 (premise check): holds. Per call, cmd/ele `runHook`
    reads and folds one run's ledger (internal/run `Read`, then `Fold`,
    linear in events, its tab lookup linear in tabs), touches the tab's
    alive file and parses the command; nothing reads transcripts or lists
    runs. No Go benchmark exists, and `task test` runs `go test -race` with
    no `-bench`
  - as of 2026-12-13: the console run's own ledger, still live, held 2631
    events (569,350 bytes) over 187 tabs and 26 commits; the item's
    yardstick of 17 commits and 97 alignment tabs falls near its line 1584,
    so the whole ledger is the larger and better measure
  - as of 2026-12-13 (macOS, release ele a6c0006 and a clone build at
    4859053, 30 runs each, a copy of that ledger under a scratch
    `ELE_HOME`, tab t109, a five-part command): `ele run hook bash` and
    `edit` took a median of 0.022 to 0.023 s, slowest 0.049 s but one
    (below); on a synthetic ledger of nine times its events and ten times
    its bytes (23,979 events, 5.6 MB, its tab events copied under renamed
    tabs) a median of 0.096 to 0.104 s, slowest 0.144 s: nine times the
    events cost about four times the time, so most of a call is a fixed
    start, not the read and fold, whose tab lookup also grows with the tabs
  - as of 2026-12-13: one call of the 240 took 11.0 s, the clone build's
    bash hook on the real-sized ledger, not seen again; a freshly built
    binary's first run took 0.67 s and its next ones 0.02 s, so a new
    binary's first exec is slow, but what stalled 11 s is not known
  - asserted in the guard-timing commit: on macOS, `ele run hook bash` and
    `edit` timed 30 times each, release and clone builds, on a copy of the
    console run's 2631-event ledger, past the 17-commit, 97-alignment-tab
    yardstick: median 0.022 to 0.023 s, slowest 0.049 s but one stall of
    11.0 s; on
    a ledger of nine times its events, median 0.1 s, slowest 0.144 s.
    plugin/hooks/hooks.json's bash and edit timeouts are 60 s, at least
    five times the stall; cmd/ele `TestGuardHooksOutlastTheSlowestRun` pins
    the 55 s floor, red at 5 s, at 54 s on either guard and with the edit
    guard unmatched. The stall's cause is not known
- [x] guard-reads: the run tab guard reads more read-only git as reads
  - done when cmd/ele `TestGuardVerdict` shows the guard passing (no
    verdict) and `TestCommandIsWork` reading as no work, each case seen red:
    `git merge-base`, `describe`, `rev-list`, `cat-file`, `show-ref`,
    `name-rev`, `grep`, and `tag` and `branch` in list mode (`--list`, `-l`,
    `--contains` and the like); while `git tag <name>`, `tag -d`, `branch
    <name>`, `branch -d`, `-m` or `-f`, and `grep -O` or
    `--open-files-in-pager` still deny and read as work; and super-agent.md's
    Bash guard row and docs/commands.md's `bash` bullet list the new reads
  - as of 2026-12-13: from the inbox (2026-12-12, from the console run on
    auto-pilot): the guard denies read-only git outside cmd/ele `gitReads`
    (blame, diff, for-each-ref, log, ls-files, rev-parse, show, status); a
    tab checking which release held a commit was refused `git merge-base
    --is-ancestor` and `git describe`
  - as of 2026-12-13 (premise check): `gitReads` (cmd/ele, bashwork.go)
    held exactly those eight at pickup and is read only by `gitIsWork`,
    which both the guard (`guardRules.judge`, a `deny` with the git reason)
    and `simpleCommandIsWork` call; the latter feeds `commandIsWork`, so the
    checkpoint gate (internal/checkpoint `turnEdits`) and the stop-check
    read the same list. Widening it changes all three, which is what
    gate-sessions/read-commands asks for `git merge-base`
  - as of 2026-12-13: `branch` reads only as exactly `--show-current`, and
    `tag` has no case; adding either to `gitReads` as is would pass `git tag
    v1` and `git branch -d x`, so each needs a list-mode flag allowlist, and
    `grep` needs `-O` and `--open-files-in-pager` read as work, which the
    `--output` prefix test misses. merge-base, describe, rev-list,
    cat-file, show-ref and name-rev have no write mode, not checked against
    git's help; `describe --dirty` may refresh the index, not checked
  - as of 2026-12-13: the guard never allows; a pass is an empty verdict
    left to the user's permission rules. Tests: cmd/ele `TestGuardVerdict`
    and `TestCommandIsWork`. Docs listing the reads: super-agent.md's Bash
    guard row and docs/commands.md's `bash` bullet
  - asserted in the guard-reads commit: at the unit boundary: cmd/ele
    `TestGuardVerdict` passes (no verdict) and `TestCommandIsWork` reads as
    no work `git merge-base`, `describe`, `rev-list`, `cat-file`,
    `show-ref`, `name-rev`, `grep`, and `branch` and `tag` with `--list`,
    `-l`, `--contains`, `-a` and `-n3`; `TestCommandIsWork` also bare, in a
    format and sorted; each red against the previous `gitIsWork`. Both deny
    or read as work `git tag v1`, `tag -d`, `tag --list -f`, `branch
    <name>`, `-d`, `-m`, `-f`, a ref behind `--format`'s value, and `grep
    -O`, `-nO`, `--open` and `--open-files-in-pager`; `TestCommandIsWork`
    also `-D`, a name beside `-a` or `--points-at`'s value and a ref behind
    `--sort`'s value; each red under a mutation. super-agent.md's Bash
    guard row and docs/commands.md's `bash` bullet list the reads. git's flag behaviour came from the installed man
    pages and was not run, since the session's write guard blocks git
    probes
- [x] guard-assignments: the run tab guard judges a git command behind an
      assignment
  - done when a `TestGuardVerdict` case, seen red, denies
    `GIT_EXTERNAL_DIFF=x git diff` and a `GIT_CONFIG_*` prefix before a git
    read, as `gitIsWork` denies `-c`
  - as of 2026-12-13: from guard-reads' premise check: cmd/ele
    `guardRules.judge` drops leading assignments before judging, so such a
    prefix passes the guard and git runs the command it names, while
    `simpleCommandIsWork` calls any command behind an assignment work
  - as of 2026-12-13 (premise check): holds. `judge` drops leading
    assignments and loop words, then judges git by `gitIsWork(args)` alone;
    `env VAR=x git diff`, `env -S` and `sh -c` strings reach `judge` with the
    assignment and are stripped the same way, so one change in `judge`
    covers them. `FORCE=1 task deploy prod` must stay denied by its deny
    glob, so the change is scoped to git. Not on the item:
    `export GIT_EXTERNAL_DIFF=x; git diff` passed, `export` reading as any
    command
  - as of 2026-12-13: git variables that let a read run a command or write
    a file, from the installed man pages, not run: `GIT_EXTERNAL_DIFF`,
    `GIT_CONFIG_COUNT`/`_KEY_<n>`/`_VALUE_<n>` (as `-c`),
    `GIT_CONFIG_GLOBAL`/`_SYSTEM`, `GIT_EXEC_PATH`, `GIT_TRACE*` (appends
    to any path), `GIT_PAGER`/`PAGER` on a tty only. The run tab's own
    `GIT_CONFIG_*` block (internal/run `GitBlock`) is set as window env
    through Rex, never on a command line
  - as of 2026-12-13: widened by the user: git behind any assignment, not a
    list of git's names, `LC_ALL=C git status` refused with it; and an
    `export`, `declare` or `typeset` of a `GIT_` name or `PAGER`. Review
    added `+=`, `local -x`, and a bare assignment to a `GIT_` name, which a
    later git reads since a tab's window exports the `GIT_CONFIG_COUNT`
    pairs; then, on the user's ruling, `readonly`, `builtin` as a wrapper
    and a `for` over a `GIT_` name. Left uncovered: `read`, `printf -v`,
    `mapfile` or `getopts` into one, a `declare -n` nameref, `set -a`
    before a plain assignment, a sourced file, and an exporter's name
    taken from a variable
  - asserted in the guard-assignments commit: at the unit boundary: cmd/ele
    `TestGuardVerdict` denies, with the git-variable reason,
    `GIT_EXTERNAL_DIFF=./x.sh git diff`, a `GIT_CONFIG_COUNT` prefix before
    `git log -p`, `LC_ALL=C git status`, a `+=` append, a git read after an
    assignment under `env` and in a `sh -c` string, a bare
    `GIT_CONFIG_KEY_0=…;` before a git read and a bare `PAGER=`, a `for`
    over a `GIT_` name, and an `export`, `declare -x`, `local -x`,
    `readonly` or `typeset -x` of a `GIT_` name or `PAGER`, under `builtin`
    too, `+=` included; `export FOO=1` still passes; each red under a
    mutation removing its check. git's variable behaviour came from the man
    pages, not run
- [x] guard-deny-unread: a run tab's guard denies, not asks, a command it
      cannot read
  - asserted in the guard-deny-unread commit: at the unit boundary: cmd/ele
    `TestRunHookBashPrintsTheGuardsVerdictForAnySessionOfTheTab` shows `ele
    run hook bash` in a run tab printing `permissionDecision` `deny`, never
    `ask`, for a command the scan cannot parse, an `eval`, `echo ls | sh` and
    `python3 - <<'EOF'`, each reason naming a split, the Edit tool or a
    script file; `TestGuardVerdict`'s unparsed, eval and stdin rows deny, and
    a readable deny keeps its reason beside an unreadable one (`git push $(ls
    >&f)`, `echo ls | sh; git push`); each red under a mutation. No live tab
    was run, so whether Claude Code shows the deny reason to the model was
    not observed
  - done when a test shows the guard in a run tab denying a command it
    cannot read (a shell or interpreter on stdin, a command that does not
    parse) with a reason the tab can act on, naming the Edit tool, a script
    file or a split command, where today it answers `ask`
  - as of 2026-12-13: from the inbox (2026-12-12, from the console run on
    auto-pilot): the `ask` dialog opens in a tab nobody watches; one tab's
    three `python3 - <<'EOF'` edits each waited on the user
  - as of 2026-12-13 (premise check, at e485f4c): holds. cmd/ele
    `guardVerdict` asks on a failed `scanShell`, at every depth (nested
    bodies, `-c` strings, `env -S`), and `guardRules.judge` asks on `eval`
    and, with reason `guardStdin`, on a `guardShells` shell whose
    `shellString` reads stdin and a `guardInterpreters` interpreter whose
    `readsStdin` holds; `python3 - <<'EOF'` parses and asks with
    `guardStdin`. No reason names the Edit tool, a script or a split.
    `bashHook` prints the decision through `guardOutput` as
    `permissionDecision`, so the string is the only wire change; the guard
    runs only in a run tab (hooks.json's `ELE_RUN` test, `runHook`'s
    `ELE_RUN`/`ELE_RUN_TAB` check) and omp has no run guard. `judge`'s
    `xargs` case drops a stdin verdict by comparing `why == guardStdin`,
    so a reworded reason must stay that constant. `TestGuardVerdict`'s
    unparsed and stdin rows and the run-hook test's `cat <<<x` row flip;
    the `git push $(ls >&f)` row, whose nested body does not parse and is
    judged first, would keep deny but take the unparsed reason, `firmer`
    keeping the first of equal verdicts (from reading, not run). The
    super-agent spec's Bash guard table and bullets and docs/commands.md's
    `bash` bullet state today's `ask`; `eval` is not named by the item.
    scan-shell-gaps' note on the `cat <(ls)` rows predates e485f4c, which
    moved them to `cat <<<x`
  - as of 2026-12-13: the user ruled `eval` in scope: it is denied too, its
    reason saying to write the command out or put it in a script file
- [x] scan-shell-gaps: cmd/ele `scanShell` parses the shapes run tabs
      gave it
  - done when cmd/ele `scanShell` tests parse `echo "cmp=$?"` followed by
    `ele checkpoint log $PWD <<'EOF'`, a process substitution such as `diff
    <(echo a) <(echo b)`, and an unquoted heredoc such as `cat <<EOF` over
    one plain line
  - as of 2026-12-13: from the inbox (2026-12-12, from the console run on
    auto-pilot): each shape fails today, though each part of the first
    parses alone and `<<'EOF'` parses; the checkpoint skill's freeze, record
    and log steps give the first, a reviewer's read-only `diff <(grep …)
    <(cat …)` the second, and 11 commands across four tabs asked the user
    for the third
  - as of 2026-12-13 (premise check): all three fail. The first fails
    because cmd/ele `quotedHeredoc` runs `plainLines` over the whole
    command from its start, which refuses any `$` not before a letter or
    `_`, so a `$?` on any earlier line or after a `;` sinks every later
    quoted heredoc; the from-start window is load-bearing (`${`, `$[`,
    `((` can hide a newline), so the fix widens what `plainLines` takes,
    as `$?`, not its window. The checkpoint skill writes its `echo $?`,
    record and log as separate blocks; a tab chained them
  - as of 2026-12-13: a process substitution fails as a redirect whose
    target is `(`; an unquoted heredoc fails `plainName`. No `TestScanShell`
    exists: the scan is tested through `TestCommandIsWork`,
    `TestGuardVerdict` and `TestRunHookBashPrintsTheGuardsVerdictForAnySessionOfTheTab`,
    where rows assert today's failures (`diff <(ls a) <(ls b)` as work,
    `cat <<EOF` as work, and three guard rows and a run-hook row using
    `cat <(ls)` as their unparseable example) and would flip; a fourth
    guard row keeps its deny. An unquoted heredoc body expands `$(…)` and
    backticks, which must reach `scan.nested`, and a `\` at a line's end
    can splice the delimiter, so such a body has to be refused;
    stop-check.md and super-agent.md's Bash guard table state today's rules
  - asserted in the scan-shell-gaps commit: at the unit boundary: cmd/ele
    `TestCommandIsWork` reads as no work `echo "cmp=$?"` before `ele
    checkpoint log $PWD <<'EOF'`, `$# $! $-` and a line-ending `$$` before
    a quoted heredoc, `diff <(ls a) <(ls b)`, `cat <<EOF` over plain lines
    and a body expanding plain variables and special parameters, each red
    against the previous scan; it still reads as work a write in a process
    substitution, inside a word too, or in an unquoted body's `$( )` or
    backticks, a body holding `\`, `${` or `$1`, an unclosed substitution,
    `$@` before a quoted heredoc, a heredoc into a file, `$$'` either
    shell's way, and a `$` before a backslash-newline, in double quotes
    too; `TestGuardVerdict` denies a git push in a process substitution
    and in an unquoted heredoc and still asks for `bash <<EOF`; each of
    these red under a mutation removing its check, but `ls > >(rm x)`,
    which two checks each hold. A reviewer saw bash, zsh and sh join a
    backslash-newline in an unquoted body before matching its delimiter
- [x] guard-git-reads: a run tab's guard lets git stash's and git
      archive's reads through
  - asserted in the guard-git-reads commit: at the unit boundary: cmd/ele
    `TestCommandIsWork` and `TestGuardVerdict` read `git stash list`, `git
    stash show` (bare and `-p`) and `git archive HEAD` to stdout as no
    work, `TestGuardVerdict` passing `git archive HEAD | tar -x`, and bare
    `git stash`, `stash -m`, `push`, `pop`, `stash show --output`, `git
    archive -o f`, `-vof`, `--output=f`, `--o=f`, `--out=f`, `--remote=`,
    `--rem=` and `--exec=` as work; each of those rows red under a
    mutation. git's option behaviour came from its man pages, not a run
  - done when a cmd/ele test, seen red, has `gitIsWork` read
    `git stash list`, `git stash show` and `git archive HEAD` (to
    stdout) as no work, and still read `git stash`, `git stash push`,
    `git stash pop`, `git archive -o f HEAD`, `--output=f` and
    `--remote=…` as work
  - as of 2026-12-13: from the inbox (2026-12-13, from the console run
    on auto-pilot): one tab was refused `git stash list` and
    `git archive HEAD | tar -x -C <scratchpad>`, a HEAD export, as git
    writes, because cmd/ele `gitIsWork` takes every subcommand outside
    `gitReads` as work
  - as of 2026-12-13 (premise check, at 9fe255a): holds; neither `stash`
    nor `archive` is in cmd/ele `gitReads`. `gitIsWork` is called by the
    guard's `judge` and by `simpleCommandIsWork`, so the checkpoint gate
    and the Stop check read the change too; no `TestGitIsWork` exists, so
    rows go in `TestCommandIsWork` and `TestGuardVerdict`. Its `--output`
    check is a prefix match, so `git archive -o f HEAD`, `-of` and an
    abbreviation such as `--out=f` would pass as reads unless archive gets
    its own case; gitcli(7) takes unique long-option prefixes and attached
    short values. Per the man pages: `stash list` takes log options and
    `stash show` diff options, as reads; bare `stash`, options before a
    subcommand, and every other subcommand write, `create` and `export
    --print` building objects; archive writes stdout unless `-o`/`--output`,
    and reaches elsewhere with `--remote`/`--exec`; a `--format` naming a
    configured `tar.<format>.command` runs a shell command, the trust the
    `diff.external` reads already carry. A `tar -x` after it is no write to
    the guard, read-only tabs included. The super-agent spec's Bash guard
    table and docs/commands.md's `bash` bullet hold the read list;
    plugin/skills/checkpoint/references/HEAD-EXPORT.md prescribes the
    refused `git archive HEAD | tar -x` export
- [x] readonly-tar: a read-only tab's guard refuses a `tar` extract into
      its checkout
  - asserted in the guard-batch commit: at the unit boundary: cmd/ele
    `TestGuardVerdict` has a read-only tab refused `git archive HEAD | tar
    -x`, `tar xzf`, `-xvf … -C docs`, `--directory=docs`, `--extract`,
    `$(pwd)`, `bsdtar` and `gtar` extracts, a `gtar -xs -C` into it read
    with GNU's letters, and `-czf`, `cf`, `-rf` and
    `--update -f` archives into its checkout, while extracts outside (`-C
    /tmp…`, `--cd`, `--directory=`, `$SCRATCH`, a cwd elsewhere), `-xOf`,
    `-tf` and a writing tab's `tar -x` pass; each row red under a mutation.
    tar's behaviour came from bsdtar's man page, not a run
  - done when a cmd/ele `TestGuardVerdict` row, seen red, has a read-only
    tab refused `tar -x` or `--extract` whose target, from `-C` or
    `--directory` or else the directory the command runs in, is inside its
    checkout, as `git archive HEAD | tar -x` there is, and an extract into
    the scratchpad passed
  - as of 2026-12-13: from guard-git-reads' review: once `git archive` read
    as a read, the guard passed `git archive HEAD | tar -x` whole, since
    `tar` is not among its writers; a `tar -xf x.tar` into the checkout
    already passed before
  - as of 2026-12-13 (premise check, at e021196): holds; `tar` is in no
    case of cmd/ele `guardRules.judge`'s read-only `written` switch. Per
    bsdtar's man page (the only tar here): the first option or a bundled
    no-dash first word (`xf`, `czf`) picks the mode; `-b`, `-C`, `-f`,
    `-I`, `-s`, `-T` and `-X` take values; the target is `-C`, `--cd` or
    `--directory`, else the working directory, which the guard takes as
    the hook's cwd, a `cd` earlier in the line untracked; `-O` extracts to
    stdout; `-c`, `-r` and `-u` write their `-f` archive. A `$D` target is
    outside to `holds`, a `$(pwd)` one inside. The user widened the item
    to a `-c`, `-r` or `-u` whose `-f` file is in the checkout. Not
    checked: attached `-Cdir` or `--directory=` in extract mode, several
    `-C`, GNU tar
  - as of 2026-12-13 (review): the user ruled `bsdtar` and `gtar` judged
    as `tar`, and abbreviated long options a stated limit
- [x] report-background: a tab with its own background work out reads as
      background, at its stop hook and after its report
  - asserted in the tab-state commit: at the unit boundary: cmd/ele
    stop-hook tests let a writing tab's first unreported stop pass with its
    own agent or command out, and a read-only tab's first stop short of a
    verdict with its own agent out, and still refuse a writing tab whose
    agent was handed back; internal/run `StopOutcome` and
    `ele run wait` rows read a reported, uncommitted writing tab with a
    launch out as background and a committed one idle; each red under a
    mutation
  - done when tests show `ele run hook stop` letting a tab's first
    unreported stop pass while a background agent or background command of
    its own is out, and a reported, uncommitted writing tab with either out
    reading as background, not idle
  - as of 2026-12-13: from the inbox (2026-12-12, from the console run on
    auto-pilot): the wait already reads the first case as `background`
    (transcript `PendingBackground`), yet the stop hook told two tabs
    waiting on premise-check explorers to report or ask; and
    `Tab.owesWork` ends at the report, so every writing tab that reported
    before its checkpoint's re-review, as the tab skill's order has it, read
    as idle, five of them waiting on a background gate command, each
    costing the user a question
  - as of 2026-12-13 (premise check, at d263a14): holds; background is an
    event `ele run wait` appends from internal/run `StopOutcome`, gated on
    `Tab.owesWork`, which for a writing tab ends at the report; cmd/ele
    `stopHook` copies that gate inline and never reads
    `transcript.PendingBackground`, though its input carries the
    transcript path. A reported, committed tab with a launch out, such as
    a dev server, still reads idle and closes
- [x] commit-after-report: a tab that commits, then reports again, reads as
      committed
  - asserted in the tab-state commit: at the unit boundary: internal/run
    `TestTabClosableOnlyOnceItsWorkIsOver` reads a tab that committed after
    its first report and then reported again as closable, cmd/ele
    `TestRunCloseClosesATabThatReportedAgainAfterItsCommit` closes it, and
    the fold keeps the first report's time; each red under a mutation
  - done when a test shows a tab that committed and then reported again
    reading as committed, and `ele run close` closing it
  - as of 2026-12-13: from the inbox (2026-12-12, from the console run on
    auto-pilot): `Tab.Committed` counts only a commit at or after the latest
    report; `ele run close` refused two such tabs, and one held its
    checkout, so that repository's next item could not start until the
    user closed the window
  - as of 2026-12-13 (premise check, at d263a14): holds; each `report`
    event overwrites `Tab.Report`, so `Committed` compares with the latest.
    The user ruled a commit counts from the first report on, as `ele run
    commit` needs a report first; a tab that commits, works on and reports
    again uncommitted then reads committed
- [x] start-launcher: `ele run start` with `CLAUDE_CONFIG_DIR` set needs a
      launcher
  - done when a test shows `ele run start` refusing, with
    `CLAUDE_CONFIG_DIR` set and no `--launcher`, with a reason naming the
    flag
  - as of 2026-12-13: from the inbox (2026-12-12, from the console run's
    start): with no launcher recorded every tab would start as plain
    `claude` on the login shell's profile; only `/ele:super-agent` asks,
    and a session on another profile started a run by hand
  - as of 2026-12-13 (premise check, at 0405212): holds; cmd/ele
    `startRun` never reads `CLAUDE_CONFIG_DIR` and `tabLaunch` passes it
    to no tab. The user ruled only a new run refuses: resume keeps the
    launcher its start event recorded, and `--launcher claude` passed
    explicitly still starts one
  - asserted in the start/spec commit: at the unit boundary, seen red:
    cmd/ele `TestRunStartRefusesANewRunUnderAProfileUntilALauncherIsNamed`
    refuses a new run with `CLAUDE_CONFIG_DIR` set and no `--launcher`,
    naming the flag, starts one under `--launcher claude` or the profile's
    launcher, and resumes a live run with neither
- [x] start-wording: a spec ready to run names `/ele:super-agent <spec>` as
      its next step
  - done when `/ele:spec check`'s ready-to-run result and the spec skill
    name `/ele:super-agent <spec>` as the next step
  - as of 2026-12-13: from the inbox (2026-12-12, from the console run's
    start): asked how to start work on a ready spec, a session named the raw
    `ele run start`, `spawn` and `wait` commands and coordinated by hand
  - as of 2026-12-13 (premise check, at 0405212): holds for the skill:
    plugin/skills/spec/SKILL.md never names `/ele:super-agent`, while
    docs/specs.md already does; `ele spec check --run` prints only
    `Spec <path>: ready to run.`, a line two skills gate on
  - asserted in the start/spec commit: by reading the skill only: the spec
    skill names `/ele:super-agent <spec>` as the next step wherever a step
    reaches ready to run, and pickup offers it first; no session has run it
- [x] closed-delivered: a closed plan whose items were all done reads as
      delivered in a run
  - done when a test shows a plan a spec lists, closed with every item
    ticked, reading as delivered in `ele spec check --run`, and a live
    run's `next` and `spawn` going on
  - as of 2026-12-13: from the inbox (2026-12-12, from closing a
    programme's plan mid-run): today it reports `plan <name> of <project>
    is closed` (cmd/ele `foreignStarted`), so the spec stops being ready
    to run and `next` and `spawn` refuse
  - as of 2026-12-13 (premise check, at 0405212): holds, and wider: a
    closed plan in the spec's own project reads `not started` (cmd/ele
    `localState`). The closed record keeps named items only. The user
    ruled a plan closed with a named item unticked stays a problem; a
    delivered one is left out of ties and alignment, and `next` and
    `spawn` say it is delivered
  - as of 2026-12-13: the user ruled the closed record keeps the plan's
    `programme:` too, a delivered plan's checked as an open one's, and a
    record kept before that a problem
  - asserted in the start/spec commit: at the unit boundary, seen red:
    cmd/ele `TestRunSpecCheckRunReadsAPlanClosedWithEveryItemDoneAsDelivered`
    reads a plan closed with every named item done as delivered, in this
    repository and another, and one with an item undone, no programme or
    another spec's as a problem; `TestRunNextAndSpawnGoOnPastADeliveredPlan`
    has a live run's `next` and `spawn` go on and tie the plan to nothing;
    `TestRunAlignLeavesAPlanDeliveredMidRunOutOfStatus` keeps it out of
    status once the next align runs after a mid-run close
- [x] push-hold: the coordinator holds push questions until the user asks
      for the queue
  - done when the super-agent skill asks no push question until the user
    asks for the queue, and a held run's commits appear in `ele run queue`
  - as of 2026-12-13: from the inbox (2026-12-12, from the user during the
    console run): told in words to hold them, the coordinator said it
    would, then asked at each of the next seven commits, as the skill's
    rule has it
  - as of 2026-12-14 (premise check, at 97443d5): holds; super-agent step 7
    reads the queue and asks at every `commit:` line and on a resume, and
    no ledger state records a hold of the questions. `ele run queue` is
    built from git whenever it runs, so a run's unpushed commits are listed
    whether or not a push was asked. The user ruled commits batch: no push
    question until the user asks for the queue, or once no tab is live, and
    no ledger state for it
  - asserted in the push-hold commit: by reading the skill only, against
    the user's ruling rather than the done-when's "until the user asks"
    alone: a push question is asked only when the user asks for the queue,
    and once at the end, in a turn begun by a wait's exit with no tab live;
    a `commit:` line, a resume and a prompt after the end's question get
    none; a report's steps only the user can take are recorded at the
    report; the
    queue listing every unpushed commit, asked or not, is cmd/ele
    `TestRunQueueCutsThePushablePrefixAtAHeldCommit`'s, unchanged. No
    session has run it
- [x] align-scope: a commit makes due only the plans tied to it
  - done when a test shows a commit making due an alignment pass only for
    the plans tied to its plan by a `blocked:` edge or a lockstep group,
    and the plans of its own repository
  - as of 2026-12-13: from the inbox (2026-12-12, from the console run on
    auto-pilot): one commit made all 16 of the spec's plans due; by 17
    commits the run had opened 97 alignment tabs for 226 holds and 5
    misaligned, 4 of those 5 in the committing repository's own plans
  - as of 2026-12-13 (premise check, at f880b2c): holds; internal/run
    `State.Overtook` skips only the plan's own commits, so `Alignment`
    makes every other plan due. Lockstep groups exist (`spec.Spec.Lockstep`);
    `blocked:` edges live in plan files, loaded only by `align`, `spawn`
    and `next`, while status, session start and the prompt hook read the
    spec or nothing. The user ruled ties recorded in the ledger by the
    commands that load every plan file, and edges on open and done items
    both tie two plans, as do one repository and one lockstep group
  - asserted in the alignment commit: at the unit boundary: internal/run
    `TestAlignmentIsOwedAfterAnotherPlansCommitUntilAVerdictClearsIt`
    shows a tied plan's commit making the plan due and an untied one's
    not; cmd/ele `TestPlanTiesTieARepositoryALockstepGroupAndABlockedLine`
    builds the ties from one repository, a lockstep group and a done
    item's `blocked:` line; the spawn test reads them recorded from real
    plan files. No single test runs plan files through to a plan not due
- [x] commit-short-of-done: a writing tab commits, through `ele run commit`,
      work that stops short of its tick
  - asserted in the commit-group commit: at the unit boundary: cmd/ele
    `TestRunCommitMakesOneCommitOfTheNamedPaths` commits a change ticking
    nothing for a tab reported `--short`, marked short and not counted as
    committed, refuses it under auto-pilot until the user's yes, and
    commits an already-ticked tab's alignment fix on a fresh yes;
    `TestRunCommitRefuses` still refuses another item's box for a short
    tab; the wait tells `committed short of done` and leaves the tab, and
    `ele run close` takes it and refuses one still owed an answer; each red
    under a mutation. The user ruled that a commit ticking nothing needs a
    yes on auto-pilot too
  - done when a cmd/ele run test, seen red, commits through `ele run commit`
    a change that flips no box, for a tab whose report says its item stops
    short, under the same checkpoint cover and approval as a ticked commit,
    and still refuses a change that flips a box other than the tab's item
  - as of 2026-12-13: from the inbox (2026-12-12, from the console run on
    auto-pilot): `ele run commit` needs the tab's item ticked, so the user
    committed by hand an item's code whose done-when needs staging first,
    and an alignment fix delivered to a writing tab whose own item was
    already committed
  - as of 2026-12-13 (premise check, at e8d3620): holds; cmd/ele
    `tickRefusal` needs the plan file among the paths and exactly the
    item's box flipped, and no report field marks short of done; under
    manual mode a short tab asks no `Commit <item>` question, so
    `saidCommit` refuses too. A short commit would make `Tab.Committed`
    true and wait would close the tab, its item unticked. The user ruled:
    `ele run report --short` marks a report short of done; `ele run commit`
    then takes a change flipping no box, under the same cover and yes, and
    RUN-TAB.md has a short tab ask its commit question; a short commit
    does not count for closing: wait tells it and the coordinator asks,
    `ele run close` taking such a tab; and a tab whose item is already
    ticked in the committed plan may commit a no-flip change, the
    alignment-fix case
- [x] commit-time: a recorded commit carries its git commit time
  - asserted in the commit-group commit: at the unit boundary: internal/run
    `TestRecordCommitsRecordsACommitPastTheBaseOnce` records a commit at
    git's commit time, `ele run commit` stamps git's time, cmd/ele
    `TestRunOverturnWritesThePlansInboxLine` names the earliest commit made
    at or after the answer, not one made before it nor the first recorded,
    and `Tab.Closable` reads a commit in its report's second as after it;
    each red under a mutation. Not covered by a row of their own:
    overturn's truncation of the answer time and `--no-show-signature`
  - done when a test, seen red, has internal/run `RecordCommits` stamp each
    commit with its git commit time and cmd/ele `overturnRun` not name a
    commit made before the overturned answer
  - as of 2026-12-13: from the inbox (2026-12-12, from run-hardening's
    pickup): `RecordCommits` appends with no `At`, so `overturnRun` dates a
    commit by when the ledger found it and can name one made before the
    overturned answer
  - as of 2026-12-13 (premise check, at e8d3620): holds; `overturnRun`
    calls `RecordCommits` itself and takes the first commit in record
    order at or after the answer, so one found in that call is dated now.
    `ele run commit`'s own event has no `At` either. Git commit time has
    one-second precision while report and answer times have nanoseconds.
    The user ruled both appends stamp git commit time, comparisons against
    report and answer times be made at the second, and overturn name the
    earliest such commit
- [x] onfailure-floor: the README's Claude Code floor is checked against the
      hooks' `onFailure`
  - done when the README's supported Claude Code version is one where a
    plugin hook's `"onFailure": "block"` was seen honoured, or an older
    version that ignores it is recorded as safe in the super-agent spec's Tab
    hooks section, and docs/commands.md's run hooks timeout lines name no
    version
  - as of 2026-12-13: from the inbox (2026-12-13, from guard-timeout's
    checkpoint): the README supports Claude Code 2.1.292 or later, but
    `onFailure` was seen only on 2.1.332; whether 2.1.292 to 2.1.331
    honour, ignore or reject it on a plugin hook is not checked
  - as of 2026-12-14 (premise check, at f49233d): holds; Claude Code's own
    changelog, as cached locally, adds `onFailure: "block"` for command
    hooks in 2.1.295, and nothing says what 2.1.292 to 2.1.294 do with the
    key. The user ruled the README's floor rises to 2.1.295
  - asserted in the small-items commit: by reading the docs, against the
    user's ruling: README's floor is 2.1.295, the release Claude Code's
    changelog gives the key, seen honoured live only on 2.1.332, as the
    super-agent spec's Tab hooks section records; docs/commands.md's two
    timeout lines name no version
- [x] question-multiselect: the ledger records whether a tab's question
      was `multiSelect`
  - done when a test, seen red, shows a tab's recorded question carrying
    its `multiSelect` flag and the coordinator's view of it saying so
  - as of 2026-12-13: from the inbox (2026-12-12, from the one-shot's
    checkpoints), not re-checked
  - as of 2026-12-14 (premise check, at f49233d): holds; cmd/ele
    `runHookInput` never decodes `multiSelect`, and internal/run `Event`
    and `Question` have no field for it. The user ruled the hook records
    it, `ele run status --tab` shows it, the skill re-asks multi-select,
    the answer is recorded as the picker gives it, and auto-pilot answers
    no multi-select question
  - asserted in the small-items commit: at the unit boundary, each seen
    red: cmd/ele `TestRunHookQuestionRecordsItAndRefusesTheDialog` records
    a question's `multiSelect` and `ele run status --tab` shows
    `multi-select:` for it alone; `TestRunAnswerByAutoPilotRefuses` refuses
    an auto-pilot answer to one. The skill's re-ask and auto-pilot limit
    asserted by reading only; no session ran them
- [x] close-race: `ele run close` and a tab's SessionEnd cannot leave the
      tab recorded gone
  - asserted in the tab-state commit: at the unit boundary: cmd/ele
    `TestRunCloseLeavesATabClosedWhereverItsSessionEndLands` runs the end
    hook while the window closes and after the close, each leaving the tab
    closed with no `gone`, the first red under a mutation closing the
    window before recording `closed`; a window Rex will not close leaves
    the tab recorded closed
  - done when a test, seen red, runs `ele run close` and the tab's
    SessionEnd hook in both orders and each leaves the tab closed, not gone
  - as of 2026-12-13: from the inbox (2026-12-12, from the one-shot's
    checkpoints), not re-checked
  - as of 2026-12-13 (premise check, at d263a14): only one order fails.
    cmd/ele `closeRun` and the wait's auto-close close the Rex window, then
    append `closed`; SessionEnd fires about 0.4 s after the close, and a
    `gone` landing first wins the fold, as does a Rex error after the
    window closed, which skips `closed`. A `closed` landing first makes the
    end hook silent. The user ruled `closed` recorded before the window
    closes
- [x] open-window-leak: a window opened for a tab that is not recorded is
      closed or named
  - done when a test, seen red, has cmd/ele `openTab` close a window
    `Open` returns with an error, and `Rex.Open`'s error for a missing
    window id name the window's label for the user to find it
  - as of 2026-12-13: from the inbox (2026-12-12, from the one-shot's
    checkpoints), not re-checked
  - as of 2026-12-14 (premise check, at f49233d): the old premise was
    wrong: internal/run `Rex.Open` fails on a missing `window_id` with no
    id to close. `openTab` returns at once on an `Open` error and closes
    only when recording fails. The user approved the reword above
  - asserted in the small-items commit: at the unit boundary, each seen
    red: cmd/ele `TestRunSpawnClosesAWindowItsLaunchReturnedWithAnError`
    closes the window and records no tab; internal/run
    `TestRexOpenStartsAWindowAndReadsItsIDs` names the label in the
    missing-window-id error. `Rex.Open` returns no window with any error
    at f49233d, so the close guards a launcher that would; the label is what
    helps a user now
- [x] quiet-alive: a working tab silent for 15 minutes does not read stale
  - asserted in the tab-state commit: at the unit boundary: a cmd/ele wait
    test reads a working tab no hook has run for in 20 minutes, its
    transcript written 10 minutes before, as not stale, and the start
    hook's test sees the bind record the transcript path; each red under a
    mutation. Not checked live: that SessionStart carries
    `transcript_path` at startup
  - done when a test, seen red, shows a tab with no Bash hook for over 15
    minutes but a live session reading as working, not stale
  - as of 2026-12-13: from the inbox (2026-12-12, from the one-shot's
    checkpoints): the alive file is touched only by a Bash hook; not
    re-checked
  - as of 2026-12-13 (premise check, at d263a14): the premise is wrong as
    put: cmd/ele `runHook` touches the alive file for every run hook, but
    mid-turn only the Bash, edit and AskUserQuestion PreToolUse hooks and
    the permission Notification fire, so a turn that reads, thinks, waits
    on agents or runs one long command goes stale. A working tab's
    transcript path reaches the ledger only at its first stop. The user
    ruled alive read as the later of the alive file and the transcript's
    mtime, the path recorded when the session binds. Not checked: that
    SessionStart's input carries `transcript_path` at startup, not only
    after `/clear`
- [x] stale-misaligned: a superseded misaligned verdict neither wakes `ele
      run wait` nor drops an align tab's finding
  - done when tests, seen red, show `ele run wait` not woken by a
    misaligned verdict a later commit superseded, and a one-off align tab
    keeping its finding when a later commit lands before it applies it
  - as of 2026-12-13: from the inbox (2026-12-12, from the one-shot's
    checkpoints), not re-checked
  - as of 2026-12-13 (premise check, at f880b2c): holds; internal/run
    `Attention` tells every misaligned verdict since the last wait, never
    asking whether it still stands, and once another plan's commit passes
    a verdict `Alignment` drops it, so status and the prompt hook stop
    listing a finding the `align-<n>` tab, whose spawn records no verdict,
    has yet to apply. The user ruled the wait tells a verdict only while
    `Alignment` holds it, and the tab's spawn records its verdicts, kept
    listed for it until the plan file changes or the tab ends
  - asserted in the alignment commit: at the unit boundary, each seen
    red: cmd/ele `TestRunWaitReturnsOnEachCallForTheCoordinator`'s row
    of a misaligned verdict a later commit passed tells only the commit;
    `TestRunAlignOpensAOneOffWritingTabWhereNoItemTabIs` records the
    verdict on the `align-<n>` tab's spawn, and after another plan's
    commit status and the prompt hook still give its finding; the
    internal/run rows keep it while the tab is live, drop it once gone,
    and let a ruling made before the later commit clear it
- [x] lock-sleep: the interleaved session-start subtests reach the lock
      without a sleep
  - done when the two interleaved session-start subtests order themselves
    on a signal, not a 200 ms sleep, and pass under `-count=20`
  - as of 2026-12-13: from the inbox (2026-12-12, from the one-shot's
    checkpoints), not re-checked
  - as of 2026-12-14 (premise check, at f49233d): holds; a slower hook
    reads the rival before the lock and the subtests pass without the
    path they test. The user ruled a cmd/ele seam, a no-op in production,
    called in `succeedCoordinator` between its read and `lockRun`
  - asserted in the small-items commit: at the unit boundary: cmd/ele
    `TestRunSessionStartListsTheSessionAfterAClearAsCoordinator`'s two
    interleaved subtests wait on `beforeSuccessorLock`, not a sleep, pass
    under `-count=20`, and go red, timing out, with the seam's call removed
- [x] wait-offset: `ele run wait` reads a stopped tab's transcript from
      where it left off
  - asserted in the tab-state commit: at the unit boundary: internal/run
    `TestStopReaderReadsOnlyWhatWasAppendedSinceItsLastCall` keeps a launch
    read on the first call after its bytes are overwritten in place, takes
    no half-written line, takes a whole last line with no newline, and
    rereads a shorter file; each red under a mutation
  - done when a test, seen red, shows internal/run `StopOutcome` resuming
    from a kept offset, so a second call reads only bytes appended since
    the first
  - as of 2026-12-13: from the inbox (2026-12-12, from run-hardening's
    pickup): `ele run wait` re-reads the whole transcript every second
    while no summary is written
  - as of 2026-12-13 (premise check, at d263a14): holds; `StopOutcome`
    reads the whole file with no state, and no offset reader exists in
    internal/transcript (cmd/ele's stop check keeps one). `PendingBackground`
    needs launches from before the stop, so the offset carries the pending
    launches and handed-back ids too. The user ruled it kept in memory per
    `ele run wait` process, keyed by transcript path
- [x] commit-env: a tab's `ele run commit` runs git without a `GIT_`
      environment the tab set
  - asserted in the guard-batch commit: at the unit boundary: cmd/ele
    `TestGuardVerdict` denies a `GIT_CONFIG_COUNT`/`core.hooksPath` prefix
    before `ele run commit`; a `PAGER`, `HOME` or `XDG_CONFIG_HOME` one
    before `ele`; a `GIT_` one before `ele` under `env` and `nice`, and
    before a shell string holding it first or later; a quoted assignment
    before a shell string holding `GIT_DIR=x ele run commit`; and a bare,
    exported or looped `HOME` or `XDG_CONFIG_HOME`; while `FOO=1 ele run
    status` passes; each row red under a mutation
  - done when a test, seen red, shows a `GIT_CONFIG_COUNT`/`core.hooksPath`
    set before `ele run commit` not reaching the git internal/run
    `CommitPaths` runs, by the guard denying it or `CommitPaths` dropping
    it
  - as of 2026-12-13: from the inbox (2026-12-13, from guard-assignments'
    premise check): `CommitPaths` runs git with the caller's environment;
    whether the prefix is reachable past the guard is not checked
  - as of 2026-12-13 (premise check, at e021196): reachable; internal/run
    `git` sets no `Env`, and cmd/ele `guardRules.judge` denies a `GIT_`
    assignment only before `git`, so `GIT_CONFIG_COUNT=1 … ele run commit`
    and the same under `env` pass in a writing tab; `ele checkpoint`'s git
    inherits it too. A scrub in `CommitPaths` would drop the identity and
    config its tests set and the coordinator's carried entries. The user
    ruled the fix into the guard: a `GIT_` or `PAGER` assignment before
    any `ele` command is denied. Neither is a sandbox: a writing tab can
    still edit `.git/config` with the Edit tool
  - as of 2026-12-13 (review): an assignment before a wrapper or a shell
    string reached `ele` uncaught, as it already did `git`; it is now
    carried to what they run. The user ruled `HOME` and `XDG_CONFIG_HOME`
    denied before `ele` too, since each leads git to another global config
- [x] restore-own: a writing tab's guard lets it restore named files from
      the index or HEAD
  - asserted in the guard-batch commit: at the unit boundary: cmd/ele
    `TestGuardVerdict` passes `git restore a.md`, `-- a.md`,
    `--source=HEAD`, `-s HEAD --`, `checkout -- a.md`, a `-C` restore and
    a loop's `$f` in a writing tab, and denies `restore -- a.md` and
    `checkout -- a.md` in a read-only tab, and `--staged`, `-S`, `-p`,
    `--recurse-submodules`, `--pathspec-from-file`, another source, `.`,
    `..`-led, `$PWD`, the checkout's path, `:/`, a glob, a `$(…)` list, no
    path, `checkout` of a branch or a bare path, `-b`, `-B`, `--detach` and
    `HEAD --`; `TestCommandIsWork` still
    reads `restore` and `checkout --` as work; each row red under a
    mutation. git's behaviour came from its man pages, not a run
  - done when `TestGuardVerdict` rows, seen red, pass `git restore
    [--source=HEAD] [--] <paths>` and `git checkout -- <paths>` in a
    writing tab, and still deny them in a read-only tab, and deny `git
    restore` with `--staged`, `-S`, `-p`, `--recurse-submodules` or
    `--pathspec-from-file`, a source other than HEAD, `git checkout` of a
    branch, `-b`, `-B`, `--detach`, `HEAD --`, or a path with no `--`
    before it; `gitIsWork` still reads each as work
  - as of 2026-12-13: from the inbox (2026-12-13, from the console run on
    auto-pilot): a tab undoing its own smoke run over two templates ran
    `git show HEAD:$f > $f`, which the run guard passes and a permission
    dialog then held, unwatched; `git restore` and `git checkout --` are
    denied as git writes. The dialog came from the user's own write hook,
    not from ele or Claude Code (from recall, the hook not re-read), so
    that hook may still refuse a restore ele passes. Man pages: with
    neither `-W` nor `-S`, `restore` touches only the worktree, from the
    index unless `--source`; `checkout -- <paths>` restores from the index,
    and `checkout <tree-ish> --` writes the index too. One writing tab per
    checkout, but the coordinator shares it, so a restore can drop the
    coordinator's uncommitted edit to the same file
  - as of 2026-12-13 (review): the user ruled `.`, a `:` pathspec and a
    glob refused, and a `-C` to another checkout allowed, as a writing
    tab's other writes outside its own are
- [x] spec-pickup: `/ele:spec` with no argument picks up a spec, as
      `/ele:plan` does a plan
  - done when the spec skill with no argument finds the repository's specs,
    takes the only one or asks which, and a session-start test shows the
    start block listing specs beside the active plans
  - as of 2026-12-13: from the inbox (2026-12-12, from the user during
    run-idle's pickup)
  - as of 2026-12-13 (premise check, at 0405212): holds; with no argument
    the spec skill runs `check` on every spec, no `ele spec` subcommand
    lists specs but `ele spec show`'s refusal with several, and the start
    block lists none. The user ruled pickup takes the only spec or asks
    which, checks it with `--run` and offers the next step, and the start
    block names each spec's path only
  - asserted in the start/spec commit: the skill's pickup by reading it
    only, no session having run it; the start block at the unit boundary,
    seen red, by cmd/ele `TestRunSessionStartNamesTheSpecs`, the spec line
    after an active plan
- [x] script-guard: the bash guard judges a shell script a tab runs by path
  - done when a test, seen red, shows the bash guard reading a shell script
    run by path (`sh x.sh`, `bash x.sh`, `./x.sh`) and judging each of its
    lines as it judges a command line, refusing a git write or a denied
    command there; other interpreters' scripts are out of scope
  - as of 2026-12-14: from the inbox (2026-12-13, from guard-deny-unread's
    review): the guard's refusal for a command it cannot read points a tab
    at a script file, which it does not read, so a script's local git write
    and a command a `deny:` glob names pass unchecked; the git block still
    stops a push. The hole predates guard-deny-unread
  - as of 2026-12-14 (premise check, at 3b7f3ac): holds. cmd/ele
    `guardRules.judge` reads the line only; `sh x.sh`, `bash x.sh` and
    `./x.sh` pass with no decision unless a deny glob matches the line's
    own words; `guardUnparsed`, `guardStdin` and `guardEval` point at a
    script file. `runHookInput.Directory` carries the cwd a relative path
    resolves against. The user ruled: a script missing or written earlier
    in the same line is denied as unreadable; a file run by path is read
    where its `#!` names bash, dash, sh or zsh, directly or through env, or
    it has no `#!` and holds no NUL byte; `source` and `.` are read
  - as of 2026-12-14 (checkpoint review): the user revised the rulings once
    the reviewers showed `cd sub && ./run.sh`, `make && ./bin/app` and every
    `./gradlew` refused: a missing script passes, and only one the same
    line creates or fills is denied, an `rm` or a `mv`'s source not counting;
    what the guard cannot read inside a script passes; only git's
    variables are carried into a script
  - asserted in the script-guard/lockstep-delivered commit: cmd/ele
    `TestGuardVerdictReadsAShellScriptRunByPath`, seen red, shows
    `guardVerdict` reading a shell script that `sh`, `bash`, `source` or `.`
    runs, or that is run by path with a shell's `#!` or none, and refusing a
    git write or a deny glob's command in it, a script the same line writes,
    and a git variable carried in; a binary, a python script, a missing
    script, a variable path and an `eval` inside a script pass; at the unit
    boundary, no real session run
- [x] lockstep-delivered: a lockstep member in a delivered plan counts as
      ready in the push queue
  - done when a test, seen red, shows `ele run queue` counting a lockstep
    member ready where its item is done in a plan delivered before the run,
    so the group's other commits become pushable
  - as of 2026-12-14: from the inbox (2026-12-13, from closed-delivered's
    review): the push queue wants each member committed in this run, and a
    delivered plan's never is. The super-agent spec's readiness section
    already says a delivered plan's items count as done for lockstep; its
    Push queue section and internal/run `Cut` say otherwise
  - as of 2026-12-14 (premise check, at 3b7f3ac): holds. internal/run
    `Cut` counts a member committed only from this run's tabs' commits, and
    its one caller, cmd/ele `queueRun`, computes no plan state. The user
    ruled `queueRun` takes delivered plans from `specStates`, as `openGate`
    does, counting none where states cannot be computed; a plan delivered
    during the run counts too, since nothing records when one was
  - asserted in the script-guard/lockstep-delivered commit: cmd/ele
    `TestRunQueueCountsAMemberOfAPlanDeliveredBeforeTheRunReady`, seen red,
    shows `ele run queue` printing the gateway commit pushable with its push
    line where the lockstep partner's plan was delivered before `ele run
    start`; internal/run `TestCutHoldsAGroupQueuedBehindAnotherThatIsNotReady`
    shows a delivered member needing no commit, and one whose commit is
    stranded still holding its group
- [x] commit-question-item: a tab's commit question names its item the way
      `ele run commit` reads it
  - done when a test, seen red, shows the run's question hook refusing a
    run tab's question whose text starts `Commit` but not `Commit <item>:`,
    `<item>` being the tab's item name alone, with a reason giving the
    expected opening; `ele run tab` prints the item so it cannot be read as
    `<plan path> <item>`; and the run-tab reference names the item plainly
  - as of 2026-12-14: from two-repo-run's first half. Two commit questions,
    `Commit .documentation/plans/agent-core.md first-deploy` and `Commit
    .documentation/plans/insights-proxy.md proxy-client`, were answered
    Commit by the user in the coordinator's picker, and `ele run commit`
    refused both, "no picker answer in a coordinator's transcript says
    Commit to proxy-client since its report": cmd/ele `saidCommit` finds the
    tab's commit question only by the prefix `Commit <item>`. The tab had
    followed the checkpoint's run-tab reference, which says to name the
    item "as `ele run tab` prints it", and `ele run tab` printed, at
    078731c, `<plan path> <item>; <mode>`. The user committed by hand, and the
    coordinator twice recommended going to the tab. A question starting
    `Commit deck-tables` went through
  - as of 2026-12-14 (premise check, at 078731c): holds. cmd/ele
    `saidCommit` matches `commitQuestion+tab.Item` as a prefix and is the
    only Go reader of the opening; cmd/ele `showTab` prints `Run <id> tab
    <tab>: <plan path> <item>; <mode>` and nothing parses it; cmd/ele
    `questionHook` records every question and denies the dialog, so a
    malformed commit question can be denied before it is recorded; an
    item is a kebab name, `align-<n>` or `alignment`, never holding a
    space or a colon (internal/plan `itemName`, cmd/ele `tabGate.free`).
    The refusal and both question texts were read from the run's ledger
    and tab t478's transcript
  - asserted in the commit-question-item commit: cmd/ele
    `TestRunHookQuestionRefusesACommitQuestionNotOpeningWithItsItem`, seen
    red, shows `ele run hook question` refusing, unrecorded, a call holding
    a question that opens `Commit` and a space but not `Commit
    add-endpoint:`, with a plan path before the item, with no colon, with a
    longer name and led by whitespace, its reason giving the opening to
    use; and recording `Commit add-endpoint:` and a question opening
    `Commits`;
    `TestRunTabPrintsItsAssignmentOnlyInItsBoundSession`, seen red, shows
    `ele run tab` printing `item <item> of <plan path>`; RUN-TAB.md names
    the item alone; at the unit boundary, not yet in a live run
- [x] commit-origin: a commit `ele run commit` did not make reads as
      not the tab's own
  - done when cmd/ele and internal/run tests, seen red, have `ele run
    wait`'s `commit:` line and `ele run status` mark a commit
    recorded with no `by` as made outside `ele run commit`; a commit
    whose two events arrive with the `by`-less one first give one
    unmarked `commit:` line in a wake that holds both, and, where the
    `by`-less one was told in an earlier wake, a second line saying
    the tab made it; the wait close no tab on an outside commit, a
    rebase's, another session's and a hand commit alike, nor a tab
    that committed short of done whose `by`-less event came first;
    and `ele run close <tab>` take a reported, idle tab whose
    checkout holds an outside commit after its report; the
    super-agent skill's loop has the coordinator say of a marked
    commit that the tab did not make it, and ask the user before it
    closes such a tab; and the super-agent spec's line that a user's
    commit reads as the tab's, and its list of `RecordCommits`'
    callers, say what the code does
  - as of 2026-12-15: from the inbox (2026-12-14 and 2026-12-15, from
    two-repo-run): the coordinator told the user a tab had committed,
    and that re-asking its commit question had worked, for the user's
    own `git commit` after a refusal; a rebase onto a moved upstream
    was recorded as the writing tab's work, 14 commits, three of them
    the upstream's, and the tab closed though the user had chosen to
    keep it open; a commit made outside the run in a checkout with a
    live tab was recorded as the tab's; and one commit was recorded
    twice in the same second, once by `ele run commit` and once with
    no `by`. Read from the code the same day, not run: internal/run
    `RecordCommits` records every commit in `<base>..HEAD` of a live
    writing tab's checkout as that tab's; `Tab`'s `Committed` counts
    any of them after the report, whoever made it; the fold merges
    two events for one sha and keeps the `by`, so no count doubles,
    but `Attention` prints a line for each event the fold applies,
    the second included where the `by`-less one came first. Open:
    whether a hand commit of the item's own change, made after a
    refusal, lets the tab close, and whether a rebase's commits are
    recorded at all
  - as of 2026-12-15 (premise check, at 33ee2d1): each claim above
    holds. internal/run `RecordCommits` filters nothing and takes no
    run lock, and cmd/ele `commitRun` appends its event after its git
    write, so a wait pass between the two records the sha `by`-less
    first; its callers are `ele run status`, `queue`, `wait`, `close`,
    `align` and the overturn command (cmd/ele `recordCommits`,
    `waitRun`, `closeRun`, `alignRun`). `Tab.Committed` and
    `Tab.Closable` never read `by`, and the wait itself closes a
    closable tab (cmd/ele `waitRun`, `closable`), so a hand commit
    after a refusal closes its tab today, and nothing records a
    choice to keep one open. A rebase's rewritten commits take a new
    committer time and count; an upstream commit counts only where
    committed after the report; what `<base>..HEAD` lists after a
    real rebase was read from git's range rule, not run. `Attention`
    prints two lines only where the `by`-less event applies first,
    across two wakes too. `ele run status` prints a commit count for
    a tab and no `by` (cmd/ele `writeRunSections`), `ele run status
    --tab` no commits (`writeRunTab`). Only `commitRun`'s yes-window
    reads `by`; `Landed`, internal/run `Cut` and cmd/ele
    `tabGate.held` do not. A short commit recorded `by`-less first
    reads `Committed` until its second event, so the wait can close
    a tab that committed short. Ruled the same day: the wait closes
    a tab only on a commit by `ele run commit`, and `ele run close`
    takes a tab with an outside commit on the user's word; alignment
    and the queue read outside commits as before, and whether the
    spawn gate needs a change is checked at build
  - asserted in the commit-origin commit: cmd/ele
    `TestRunWaitReturnsOnEachCallForTheCoordinator`, seen red, shows
    `ele run wait` marking a commit with no `by` `(made outside ele run
    commit)`, telling one recorded with nobody and then by `ele run
    commit` once, unmarked, in one wake, and as the tab's own after
    all across two;
    `TestRunWaitClosesNoTabOnACommitEleRunCommitDidNotMake`, seen red,
    shows the wait closing no tab on an outside commit, nor on a short
    one recorded so far with nobody, and `ele run close` taking the
    tab; `TestRunStatusPrintsEachTabFromTheLedgerAlone` and
    `TestRunStatusTabPrintsATabsReportAndEachQuestionsOptions`, seen
    red, show status counting and marking such commits;
    `TestRunSpawnRefuses` and
    `TestRunSpawnLaunchesPickupWithTheGateInItsEnvironment` show the
    spawn gate passing only a tab closed over one; the super-agent
    skill's `commit:` bullet and the spec say the same; at the unit
    boundary, not yet in a live run
- [x] commit-refusal: a refused `ele run commit` reaches the
      coordinator with its reason, and the tab retries or asks
  - done when cmd/ele tests, seen red, have each refusal `ele run
    commit` gives once its tab is resolved record its reason, on one
    line, as a ledger event of a kind of its own, which leaves the
    Stop hook's `refused` event and the tab's state alone, and `ele
    run wait` print it as a wake line of its own;
    `TestRunCommitRefuses` no longer holds the ledger unchanged; `ele
    run status --tab` shows the tab's last refusal; the checkpoint
    skill's RUN-TAB.md has the tab clear a refusal it can alone and
    retry, and for one it cannot ask a question naming the refusal,
    auto-pilot or not; the super-agent skill's loop names what the
    coordinator does with the refusal line, never sending the user to
    the tab's window; and the super-agent spec describes the event
  - as of 2026-12-15: from the inbox (2026-12-14, from two-repo-run):
    a tab whose `ele run commit` was refused went idle, and the
    coordinator could offer only the user's own commit, going to the
    tab, or leaving it, so the user typed commands into two tabs'
    windows. Read from the code the same day, not run: cmd/ele
    `commitRun`'s refusals print to the tab alone and write no event,
    and the wake's only word is `Attention`'s `reported and not
    committed` line, which a held commit question shares. Open: how
    the coordinator has the tab retry; whether anything but an answer
    to a tab's question reaches a tab is not checked
  - as of 2026-12-15 (premise check, at 33ee2d1): the claims hold.
    Every refusal of cmd/ele `commitRun` goes through `failRun` to
    the tab's stderr, and `TestRunCommitRefuses` holds the ledger
    unchanged; no run hook sees a tool's result. `EventRefused` is
    the Stop hook's (cmd/ele `stopHook`), and its fold sets
    `Tab.Refused`, which ends that hook's refusals for the tab's
    life. The `reported and not committed` line is shared by a held
    question, a refused commit, a tab whose steps failed before it
    ran `ele run commit`, and a refusal under auto-pilot, which has
    no commit question. Nothing reaches a tab but an answer to its
    own open question or a misaligned verdict, both through cmd/ele
    `promptHook`; `answerRun` refuses an answered question and
    `noteRun` writes for the coordinator only. A tab can clear alone
    a refusal of its subject, paths, checkpoint cover or tick; one
    for want of the user's yes needs a new commit question, as does
    a retry after a second report, since `saidCommit` counts from
    the report's time and reads the tab's last commit question only;
    `run_commits` off and a signing failure need the user. Ruled the
    same day: no new channel to a tab; the tab retries or asks. Not
    checked: whether the tab's bash guard lets a second `ele run
    commit` through
  - asserted in the commit-refusal commit: cmd/ele
    `TestRunCommitRefuses`, seen red, shows each refusal it reaches, a
    git failure spanning lines among them, appending one
    `commit-refused` event with its reason on one line and nothing
    else, and one outside the tab's session appending nothing; the
    refusals of a tick-less commit and of an `align-<n>` tab's tick
    are shown recorded in their own tests; a failed
    `checkpoint.WriteState`, a committed plan git cannot read or that
    does not parse, a plan file that cannot be read and an `align-<n>`
    plan as last committed go through the same closure, untested;
    `TestRunWaitReturnsOnEachCallForTheCoordinator` shows
    the `refused:` wake line,
    `TestRunStatusTabPrintsATabsReportAndEachQuestionsOptions` the
    `Commit refused:` line, and internal/run
    `TestFoldMovesATabByItsEvents` the event leaving the tab's state
    and the Stop hook's `refused` alone; RUN-TAB.md's A refused commit
    section, the super-agent skill's `refused:` bullet and the spec
    describe it; at the unit boundary, the skill text not yet run in a
    live tab
- [x] permission-detail: a tab's permission prompt is recorded with
      the tool and command it waits on
  - done when cmd/ele tests, seen red, have a `PermissionRequest`
    entry in plugin/hooks/hooks.json, ending `|| exit 1` with no
    `onFailure: block`, record a tab's pending call as
    internal/transcript `ToolLine` gives it, redacted and cut, and the
    Notification's `permission` event carry the call the tab recorded
    last, so `Attention`'s `permission:` line and `ele run status`
    print it; a dialog answered before its Notification wakes
    nothing; cmd/ele `TestRunHookEntriesAreGatedOnELERUN` pins the new
    entry; and the super-agent spec's hook table and Permission
    bullet, docs/commands.md and docs/data-and-privacy.md say the
    ledger holds the pending call
  - as of 2026-12-15: from the inbox (2026-12-14, from two-repo-run):
    the prompt was recorded only as "Claude needs your permission", so
    the user opened the tab's window to see which command it wanted.
    Read from the code the same day: cmd/ele `permissionHook` records
    the Notification's `message` alone. Not checked: whether a
    Notification carries the tool call, whether Claude Code has a
    hook at the permission dialog that does, and whether the tab's
    transcript holds the pending call when the Notification fires
  - as of 2026-12-15 (premise check, at 582f13a): the claim holds.
    cmd/ele `permissionHook` records `oneLine` of the Notification's
    `message` as a `permission` event, only where `notification_type`
    is `permission_prompt`; `runHookInput` has no `tool_name`. The
    three not-checked points were already answered by F4a above: a
    Notification names no tool, `PermissionRequest` fires as the
    dialog opens with `tool_name` and `tool_input`, about 6 s before
    the Notification, and a 2026-12-12 tab's transcript held the
    pending Bash call 6 s before its `permission` event (Claude Code
    2.1.332); the 2.1.345 bundle's strings say the same of both
    hooks' inputs, and that a `PermissionRequest` hook printing
    nothing leaves the dialog as it is. Incomplete: internal/run
    `State.applyToTab` drops the event's `Text`, so `ele run status`
    prints the state word alone and needs a `Tab` field for it, and
    no test covers status for a permission tab; a second hook means
    an entry in plugin/hooks/hooks.json, a row in cmd/ele `runHooks`
    and cmd/ele `TestRunHookEntriesAreGatedOnELERUN`, ending
    `|| exit 1` with no `onFailure: block`, which would deny the call
    on a ledger fault. internal/transcript `ToolLine` and `Truncate`
    give `Bash: <command>` and the like, redacted, cut at 300 runes,
    the cut a real 1,097-character command needs. The ledger would
    then hold commands and paths, which docs/data-and-privacy.md
    says it does not
  - ruled 2026-12-16: the PermissionRequest hook records the call and
    the Notification still makes the wake, so a prompt answered at
    once wakes no one and nothing is read from a transcript
  - asserted in the commit carrying permission-detail and
    question-wording: cmd/ele
    `TestRunHookPermissionNamesTheCallItWaitsOn`, seen red, shows
    `ele run hook permission-request` recording a dialog's call
    through internal/transcript `ToolLine`, a Write by its path, a
    token redacted, a long command cut and an MCP tool's array
    command as JSON; `ele run wait` returning nothing on the request
    alone; the Notification's `permission:` line, `ele run status`
    and `--tab` naming the call; and a call from an earlier turn not
    named after a prompt. internal/run
    `TestFoldMovesATabByItsEvents` shows a prompt and a stop
    clearing the call, and a dialog opening while the tab waits on an
    earlier one setting it working. cmd/ele
    `TestRunHookEntriesAreGatedOnELERUN` pins the
    entry and `TestFailClosedHooksBlockOnTimeout` refuses
    `onFailure: block` on a hook that only records. At the unit
    boundary; not run in a live tab
- [x] question-wording: the question hook's refusal reads as a
      delivery under Claude Code's hook error label
  - done when a cmd/ele test, seen red, has `ele run hook question`'s
    reason open `ele run: sent to the coordinator as q<n>`, several
    ids and a re-asked question's kept id included, and say not to
    ask again; the checkpoint skill's RUN-TAB.md step 3 quotes that
    opening; and docs/super-agent.md tells the user that a tab's
    question shows in its window under Claude Code's
    `PreToolUse:AskUserQuestion hook error:` label, and is the
    hand-off, not a failure
  - as of 2026-12-15: from the inbox (2026-12-15, from two-repo-run):
    a tab's question shows in its window as
    `PreToolUse:AskUserQuestion hook error: ele run: recorded as q<n>
    for the coordinator…`, which the user read as a failure though it
    is the hand-off. Not checked: whether Claude Code can show a
    PreToolUse deny without the "hook error" label, and whether
    anything but RUN-TAB.md reads the `recorded as` opening
  - as of 2026-12-15 (premise check, at 582f13a): the claim holds.
    cmd/ele `questionHook` returns a PreToolUse `permissionDecision`
    of `deny` reading `ele run: recorded as <ids> for the coordinator,
    who asks the user; no dialog opens in a run tab. End your turn;
    the answer arrives as your next prompt.`, the ids joined by `, `,
    a re-asked open question keeping its id. The label is Claude
    Code's: F3 above saw `PreToolUse:AskUserQuestion hook error:` in
    the tool result the model gets, and the 2.1.345 bundle still
    holds the `^PreToolUse:\S+ hook error:` pattern, so a reword
    changes only what follows it. Not checked: whether a
    `systemMessage` beside the deny shows the user an unlabelled
    line, or whether `continue: false` with a `stopReason` avoids the
    label and still fires the Stop hook. The reason reaches no ledger
    event and no omp path (omp tabs are refused). Its readers beyond
    RUN-TAB.md step 3 are cmd/ele
    `TestRunHookQuestionRecordsItAndRefusesTheDialog`, which matches
    the whole reason, and
    `TestRunHookQuestionRefusesACommitQuestionNotOpeningWithItsItem`,
    which checks `recorded as q1`; .one-shot/SUPER_AGENT_PLAN.md
    quotes it as history. The reason no longer says not to ask again,
    which only RUN-TAB.md says, though a question asked outside the
    checkpoint reaches the tab without it; the 2026-12-11 probe's
    reason said it and the model obeyed
  - ruled 2026-12-16: the label stays, being Claude Code's; neither
    `systemMessage` nor `continue: false` is tried in a path every
    tab's question takes
  - asserted in the commit carrying permission-detail and
    question-wording: cmd/ele
    `TestRunHookQuestionRecordsItAndRefusesTheDialog`, seen red,
    pins the reason opening `ele run: sent to the coordinator as`
    and saying not to ask again, for one id, for three ids with a
    re-asked question keeping its id, for another tab's question
    and for a re-asked answered one; RUN-TAB.md step 3 quotes the
    opening, and docs/super-agent.md tells the user the labelled
    line is the hand-off. At the unit boundary
- [x] tick-evidence: a tick that rests on the user's evidence or
      ruling goes up as a question, auto-pilot or not
  - done when the checkpoint skill's RUN-TAB.md has a tab whose
    item's done-when needs evidence or a ruling only the user gives
    put what the tick rests on, and any reword of the item it wants
    accepted, old text beside new, in the item's commit question,
    auto-pilot or not, a `Commit` counting for that item alone and
    the reword written only on it; the plan skill's run-tab pickup
    and the super-agent spec's Pickup bullet let a tab ask that
    reword; cmd/ele tests, seen red, have `ele run answer --by
    auto-pilot` refuse a commit question and `ele run commit` want
    the user's picker yes for a tab that asked its commit question
    since its report, auto-pilot or not; the super-agent skill's
    auto-pilot rules and its `report from` line leave such a
    question to the user and never send the user to a tab's window
    for evidence, an acceptance or a ruling; and the super-agent
    spec, docs/super-agent.md and docs/commands.md say the same
  - as of 2026-12-15: from the inbox (2026-12-15, from two-repo-run):
    under auto-pilot a tab committed its tick of an item whose
    done-when needs the user's `task test` green, carrying an
    acceptance the user gave for two other items over to it and
    leaving a reword of the item unaccepted; neither reached the
    coordinator's picker or the digest, and the coordinator told the
    user only after the commit. In the same run a tab that needed the
    user's acceptance to tick said so in its report, and the
    coordinator told the user to type "accept and tick" in the tab's
    window. Read from the skill the same day: RUN-TAB.md's Under
    auto-pilot grants the commit for an item judged done and names no
    tick that rests on the user. Open: whether the binary can hold it
    too, such as a report flag that has `ele run commit` want the
    user's yes under auto-pilot, as it does for a change that ticks
    nothing
  - as of 2026-12-16 (premise check, at 508b256): the claims hold.
    RUN-TAB.md's Under auto-pilot has a tab write the tick and commit
    with no question once it judges the item done, and names no tick
    resting on the user, no acceptance from another item and no
    reword; its §7 says to ask nothing while wording the tick. The
    plan skill's run-tab pickup writes a reword as a dated line and
    asks none, and covers only a title or `## Context` line, not a
    done-when; the super-agent spec's "Pickup asks no start question"
    bullet says the same. cmd/ele `commitRun` wants the user's yes
    under auto-pilot only for a change that ticks nothing
    (`tickRefusal`); `ele run report` has no flag but `--short`; and
    cmd/ele `autoPilotMay` does not refuse an auto-pilot answer to a
    commit question, which only the super-agent skill forbids, its
    reason being that under auto-pilot a tab asks one only for a
    commit that ticks nothing. The super-agent skill's auto-pilot
    rules name no evidence or ruling only the user gives, and its
    `report from` line has no route for a report saying the tab needs
    the user, which is where "type accept and tick in the tab's
    window" came from (inferred). Its loop rightly sends the user to a
    tab's window for a permission prompt, a tab committed short of
    done, an idle tab with nothing owed and the stale lines, so the
    done-when's "never tells the user to type in a tab's window" is
    wider than the failure. No test or eval covers RUN-TAB's
    auto-pilot section: plugin/evals/run-tab-checkpoint runs manual
  - ruled 2026-12-16: the ask goes in the commit question, not a
    question of its own; the binary holds both ends with no new
    flag, asking being the signal, though it cannot catch a tab that
    misjudges and never asks; the window rule is narrowed to
    evidence, acceptances and rulings, the loop's other sends to a
    tab's window standing; and a reword is asked in the same commit
    question, without it the tick judged against the item as written
  - asserted in the tick-evidence commit: cmd/ele
    `TestRunAnswerByAutoPilotRefuses`, seen red, refuses an
    auto-pilot answer to a commit question, and
    `TestRunCommitMakesOneCommitOfTheNamedPaths`, seen red, has
    `ele run commit` under auto-pilot refuse a tab that asked its
    commit question since its report until the user's picker yes,
    and commit for one that asked none since. RUN-TAB.md §7, §9 and
    Under auto-pilot put a tick resting on the user's evidence,
    ruling or a reword to accept in the commit question, an
    acceptance counting for its item alone; the plan skill's run-tab
    pickup, the super-agent skill's rules and its report line, the
    spec and the docs say the same. At the unit boundary, the skill
    text read, not run in a live tab
- [x] close-background: `ele run close` closes a reported tab that
      reads `background` on the user's word
  - done when cmd/ele and internal/run tests, seen red, have
    `ele run close` close a reported writing tab whose last stop read
    `background`, kept by a `Tab` field that any later state change
    clears, where it would close the same tab idle, its commit since
    its report made outside `ele run commit`, and refuse it once the
    tab has gone back to work; `ele run status` shows such a tab as
    working with its own launch out; the super-agent skill's
    `commit:` line asks to close it as it asks for an idle one; and
    help, docs/commands.md and the super-agent spec say the same
  - as of 2026-12-16: from the inbox (2026-12-15, from the
    commit-origin checkpoint): a reported tab whose only commit since
    is one made outside `ele run commit`, or none, with a launch of
    its own still out, such as a dev server, reads `background` and
    never idle (internal/run `StopOutcome`), so `ele run close`
    refuses it even on the user's word; the way out is closing its
    window, which records it gone, and the run never sends the user
    to a tab's window. Read from the code, not run
  - as of 2026-12-16 (premise check, at 90b42ae): the claim holds.
    internal/run `StopOutcome` reads `background` for a reported
    writing tab with a launch of its own out whose only commit since
    is outside `ele run commit`, or none (`Tab.Committed` counts only
    a commit `by: run`), and the fold sets it `working` with nothing
    kept of why; cmd/ele `closeRun` closes a writing tab only from
    `idle` (`Tab.Closable`, and the user's-word case for a short or
    outside commit), so it refuses this one. Nothing in a `Tab` tells
    a tab stopped beside a dev server from one mid-turn, so a close
    of a `working` tab needs a fold field to hold that. `ele run
    close` refuses an idle reported tab with no commit too, so the
    done-when's "or none" would make a background tab easier to close
    than an idle one; and cmd/ele `tabGate.held` keeps a checkout
    held after a closed tab reported and not committed. The super-agent
    skill's `commit:` line asks to close only a tab `ele run status`
    shows `idle`, and its stale line does send the user to the tab's
    window for a tab stopped beside its own command, so the evidence
    line's "never sends the user to a tab's window" is wrong there.
    Not checked: whether an agent's hand-back turn records a prompt
  - ruled 2026-12-16: a fold field tells a tab stopped beside its own
    launch from one mid-turn, not a --force flag, which would close a
    tab mid-turn; a background tab is closed only where the same tab
    idle would be, so a tab with no commit is not, as an idle one is
    not; and the skill's commit: line reaches it, a close the
    coordinator never asks about being no fix
  - asserted in the close-background commit: cmd/ele
    `TestRunCloseClosesATabStoppedBesideItsOwnLaunchWhereItWouldIdle`,
    seen red, shows `ele run status` printing such a tab as
    `working (its own launch out)` and `ele run close` closing a
    reported tab whose last stop read `background` with a commit
    since its report made outside `ele run commit`, and refusing it
    once back at work, while owed an answer, and with no commit;
    internal/run `TestFoldMovesATabByItsEvents`, seen red, shows
    `Tab.Background` set by the read, kept past a commit and cleared
    by a prompt. The super-agent skill's `commit:` line, stale line
    and resume step ask to close it; help, docs/commands.md and the
    spec say the same. At the unit boundary, not run in a live tab;
    the hand-back the premise check left not checked records a
    `prompt`, as the run-idle item's 2026-12-12 evidence shows
- [x] idle-repeat: a tab idle again with nothing new does not wake
      the coordinator again
  - done when a cmd/ele test, seen red, has `ele run wait` give a
    tab's `idle:` line once, not again after a turn of the tab that
    recorded only `prompt`, `stop`, `idle`, `background`,
    `continued`, a `/clear`'s bind or a permission prompt, and again
    after one that recorded a report, a question, a delivered answer
    or finding, a verdict or a commit refusal;
    `TestRunWaitTellsEachThingOnce`'s second cycle expects nothing
    new; and the super-agent spec's rule for a condition told once
    says the same
  - as of 2026-12-15: from the inbox (2026-12-15, from two-repo-run):
    while the user worked in a tab's window the coordinator was woken
    about nine times with the same `idle:` line for it and narrated
    each, until it chose to handle the rest quietly. Read from the
    code the same day, not run: `Attention` reports an idle line once
    for each `LastEvent` of the tab, which every turn in the tab
    moves. Open: which events make an idle line new, a report, a
    question, a commit or a delivered answer, and whether a turn the
    coordinator's answer started, ending idle the same way, wakes
    again
  - as of 2026-12-15 (premise check, at 33ee2d1): the claims hold.
    `Attention`'s three idle lines share one mark for a tab and are
    told again once `Tab.LastEvent` passes it; internal/run
    `State.applyToTab` moves `LastEvent` on every tab event but a
    commit, and a turn with nothing new still writes `prompt`,
    `stop` and `idle`. One line alone ends the wait (cmd/ele
    `waitRun`). cmd/ele `promptHook` records a prompt with neither
    text nor origin, so a typed turn cannot be told from a relayed
    one; a turn that took an answer or finding records `delivered`.
    The line repeated in the run was most likely `reported and not
    committed`. The super-agent spec states the repeat as the rule,
    and docs/super-agent.md already says the coordinator tells the
    user once. Ruled the same day: only an event that changes what
    the tab owes or holds makes the line new
  - asserted in the idle-repeat commit: cmd/ele
    `TestRunWaitTellsEachThingOnce`, seen red, shows `ele run wait`
    telling a tab's idle line once, not again after a turn recording
    only a prompt, a stop read as background or continued, a `/clear`
    and its bind, or a permission prompt, and again after a report, a
    refused commit, a question answered and delivered, a finding
    delivered with no question before it, and a read-only tab's
    verdict, the line for a commit short of done keeping a mark
    of its own; internal/run `TestFoldMovesATabByItsEvents` shows each
    of the five kinds, a delivered finding among them, moving
    `Tab.LastChange`; the spec's rule for a condition told once says
    the same; at the unit boundary
- [x] run-tab-model: a run's tabs take their model from a
      `run_tab_model` config option
  - done when a cmd/ele test, seen red, has `ele run spawn` and
    `ele run align` launch a tab with `--model <model>` from
    `run_tab_model` for the coordinator's profile, read at each
    launch, with no `--model` where the option is empty or the
    launcher already carries one; the option takes Claude Code's
    aliases alone; `ele config` lists it; and the design spec's
    Options list, README.md's options list,
    docs/data-and-privacy.md's options table, the super-agent
    spec's launch section, `ele run spawn`'s help,
    docs/commands.md and docs/super-agent.md describe it
  - as of 2026-12-15: from the user: tabs take their model from
    the launcher alone, fixed for the run's life, while ele's
    subagents take theirs from `model_*` options through the
    Agent hook, which never sees a tab. Ruled the same day: the
    coordinator's model stays Claude Code's own (a `model` key
    in the profile's settings, or `claude --model`), not an ele
    option, since no hook switches a running session's model
    (not checked) and ele opening the coordinator itself would
    change how a run starts; and the option is named outside
    `model_`, since cmd/ele
    `TestEveryAgentFileMapsToAModelOptionAndBack` fails a
    `model_` option with no agent file under plugin/agents. Open:
    whether the option is read once at `ele run start`, fixed
    like the launcher, or at each spawn; which profile's value
    applies where the launcher sets another `CLAUDE_CONFIG_DIR`;
    which `--model` wins where the launcher already carries one;
    whether alignment tabs, which share cmd/ele `tabLaunch`,
    take it too; and whether it takes only Claude Code's
    aliases, as the design spec rules the `model_*` options
  - as of 2026-12-16 (premise check, at 32ce8cf): the claims hold.
    Every tab, both alignment tabs included, opens through cmd/ele
    `tabLaunch` (via `tabGate.openTab`), which appends `-n <peer>`,
    `--plugin-dir` and the prompt to the launcher's words, so one
    place takes `--model`. internal/config `Options` holds every
    option and `ele config` lists them from it; the only kind that
    fits is `KindChoice` with the `model_*` options' aliases
    (`modelChoices`), there being no free-text kind. Spawn runs in
    the coordinator's process, so a per-profile option resolves to
    the coordinator's profile, which is the tab's where the launcher
    is `env CLAUDE_CONFIG_DIR=<the coordinator's> claude`, as
    `ele run start` suggests, and not where it is a plain `claude`
    from another profile or a wrapper. As of Claude Code 2.1.345, by
    its bundled strings, `--model` takes an alias or a full model
    name; what it does with two `--model` flags is not checked. The
    done-when leaves out three places describing spawn's arguments:
    `ele run spawn`'s help, docs/commands.md and docs/super-agent.md
  - ruled 2026-12-16: read at each launch, not fixed at start,
    since `ele config set` is refused in a session and a change
    mid-run is the user's; the coordinator's profile, which is the
    tab's for the launcher `ele run start` suggests; a launcher's
    own `--model` wins, which rests on nothing unchecked; every tab
    takes it, alignment tabs included; aliases alone, as the
    `model_*` options take
  - asserted in the run-tab-model commit: cmd/ele
    `TestRunSpawnLaunchesPickupWithTheGateInItsEnvironment`, seen
    red, has `ele run spawn` launch a tab with `--model opus` from
    `run_tab_model` in the coordinator's profile, another
    profile's value unread, with no `--model` where the option is
    unset, and none of its own where the launcher carries
    `--model x` or `--model=haiku`; and
    `TestRunAlignOpensAOneOffWritingTabWhereNoItemTabIs`, seen
    red, has `ele run align`'s tab take it, the config written
    after the run's earlier tabs opened, so it is read at each
    launch. The option is a choice of Claude Code's aliases in
    internal/config `Options`, which `ele config` lists; the
    design spec, README.md, docs/data-and-privacy.md, the
    super-agent spec, `ele run spawn`'s help, docs/commands.md and
    docs/super-agent.md describe it. At the unit boundary, not run
    in a live tab
- [x] plan-groups: a plan's actions carry named groups that
      `ele plan show` and `ele plan check` read
  - done when an internal/plan test, seen red, reads each
    action's group as the `###` heading above it inside
    `## Actions`, a deeper heading starting none; a cmd/ele test,
    seen red, has `ele plan show` print the next item's group with
    each of its items not yet done, in file order, a held one
    marked with what holds it and the closing action marked as
    waiting until every other action is done, and
    `ele plan check` warn on an action under no group heading in a
    plan that has one, and on a group whose heading comes again
    after another group; and docs/plans.md, the design spec's
    Sections and Next item bullets, the plan skill's format list
    and template, and `ele plan show` and `ele plan check`'s help
    with docs/commands.md describe it, docs/plans.md and the
    design spec saying a spec's lockstep group is another thing
  - as of 2026-12-15: promoted from a plan candidate; the
    actions' order is the only grouping today, and no command
    reads a group from it. Open: whether the closing action is
    exempt from the outside-every-group warning
  - as of 2026-12-16 (premise check, at 380e5de): the claim holds.
    internal/plan `Parse` skips a `###` heading inside `## Actions`:
    it ends the item above it and the items under it read in file
    order, as the design spec's Sections bullet says, and the parse
    test's `sample` fixture already holds a `### Later` heading;
    `Item` has no group field and no command reads one. Only cmd/ele
    `writePlanView` and internal/plan `Check` need new code: `Next`,
    `flips`, `Previous`, the closed-plan store and `ele run next`
    read names and order, which groups leave alone. No live plan has
    a `###` under Actions; the retired v1-release plan grouped its
    actions under `###` headings, its closing action in the last.
    "Group" is already the spec's word for a lockstep group
    (internal/spec `Group`, `ele run queue`'s `lockstep <group>:`),
    and packages calls the run-level idea a package. The done-when
    names docs/plans.md alone, where CLAUDE.md also wants the design
    spec, `ele plan show` and `ele plan check` help with
    docs/commands.md, and the plan skill's format list and template
  - ruled 2026-12-16: `###` headings, not a `group:` body line,
    which lets a group scatter and has no room for a package's test
    steps, nor a `## Groups` section, which writes each item's group
    twice; the closing action sits in the last group, so no
    exemption is needed; the word stays "group"; show lists the
    whole group, held items marked; a group's heading repeated
    after another group is a check warning, not a silent join nor
    a parse refusal, since a group is read by its name; show marks
    the closing action in the group list rather than leaving it out
    or unmarked; docs and the design spec leave a run's package out
    until packages builds it, since they describe what exists
  - asserted in the plan-groups commit: internal/plan
    `TestParseReadsEachActionsGroupFromTheHeadingAboveIt`, seen
    red, reads each action's group from the `###` heading above
    it, a `####` starting none and a `##` ending one, and
    `TestCheckWarnsOnAnActionOutsideAGroupOrInARepeatedOne`, seen
    red, has `Check` warn on an action under no group heading and
    on a group's heading repeated after another group; cmd/ele
    `TestRunPlanShowPrintsTheNextItemsGroupWithAHeldOneMarked`,
    seen red, has `ele plan show` print the next item's group,
    its items not done in file order, a held one with its
    `blocked:` line and the closing action marked until it is
    next, and `ele plan check` print both warnings.
    docs/plans.md, the design spec's Sections and Next item
    bullets, the plan skill's format list and template,
    `ele plan show` and `ele plan check`'s help and
    docs/commands.md describe it. At the unit boundary
- [x] batch-pickup: `/ele:plan` pickup offers the next item's
      group as one batch, worked to one checkpoint
  - done when the plan skill's Pickup, outside a run tab, offers
    on its task card the next item with its group's siblings
    startable now as one batch first, the next item alone second
    and another item third, and works a chosen batch through one
    premise explorer, every item quoted whole and findings
    written under each, to one checkpoint, going on past an item
    that stalls; the checkpoint's §3, §7, §8 and
    references/PLAN.md propose a tick for each item it completes
    and a dated progress line for each it does not, one question
    per item, an acceptance counting for its own item alone; the
    design spec's pickup bullet and Not doing line,
    plan-practices.md, docs/plans.md, README.md,
    docs/super-agent.md, the super-agent spec, `ele plan start`'s
    help and the plan skill's description say a session works one
    item or one group's batch; and a fresh Claude Code session
    in a throwaway repository with a grouped plan shows the task
    card offering the batch
  - as of 2026-12-15: promoted from a plan candidate (from
    2026-11-22)
  - as of 2026-12-16 (premise check, at f73d915): buildable in
    skill and doc text alone. Nothing in cmd/ele keys on one item
    outside a run tab: the Stop hook, `ele checkpoint record` and
    `log` (no item field) and `ele plan check` count no ticks per
    commit; internal/plan `Previous` reads several uncommitted
    ticks as one. A run tab never sees a batch: cmd/ele
    `tickRefusal` refuses a commit ticking anything but the tab's
    item. The one-item text: Pickup steps 2 to 6 and its front
    matter; the checkpoint's §3, §7, §8 and references/PLAN.md,
    whose per-item acceptance rule lives only in RUN-TAB.md; the
    design spec's pickup bullet and its "Not doing: … grouping
    several items into one session"; plan-practices.md's "each
    item ends in its own checkpoint"; "one item a session" in
    docs/plans.md, README.md, docs/super-agent.md, the super-agent
    spec and `ele plan start`'s help. `ele plan show`'s group list
    marks held items and the closing action, so startable reads
    off it; a sibling held only by another sibling reads held. No
    plan has a group yet, and no eval covers Pickup outside a run
    tab
  - ruled 2026-12-16: startable now means not done, not held and
    not the closing action unless it is next, as the group list
    marks; a sibling held by another waits for a later pickup;
    one checkpoint, a question per item for its tick or progress
    line, the commit split left to the checkpoint's §9; a stalled
    item takes a progress line while the rest go on. Rejected: a
    multi-select card, siblings held by batch members, one
    question for every tick, stopping the batch on a stall
  - asserted in the batch-pickup commit: at the text, the plan
    skill's Pickup offers the next item with its group's
    siblings startable now as a batch first, the item alone
    second and another item third, outside a run tab only,
    checks those siblings for work already done, briefs one
    explorer with each item quoted whole, writes findings under
    each and goes on past a stalled item to one checkpoint; the
    checkpoint's §2, §3 and §8 read, quote and re-review each
    item, and §7 with references/PLAN.md proposes a tick or
    progress line per item, a question each, an acceptance
    counting for its item alone, a shared commit named by its
    first item; the design spec, plan-practices.md,
    docs/plans.md, README.md, CONTRIBUTING.md,
    docs/super-agent.md, the super-agent spec, `ele help` and
    the skill's description say one item or one group's batch.
    Live in Claude Code 2.1.345, in a throwaway repository with
    a grouped plan: the task card offered the next item and its
    one startable sibling as the batch, named the held sibling
    and the closing action as not offered, and the session then
    worked both under one explorer into the checkpoint; the
    per-item tick questions were not reached live
- [x] packages: a super-agent run stops at a package's end for
      the user to test it locally
  - done when a cmd/ele run test, seen red, has `ele run next`
    and `ele run spawn` take a grouped plan's items only from its
    first group with an open item, a held one included; and once
    every item of a group but the closing action is done and the
    run committed one of them, name no item and refuse every
    plan's spawn, `ele run next` printing the package's local
    test steps, the prose under its `###` heading, until
    `ele run passed <project>/<plan> <group>` records the
    coordinator's pass, which holds the group's item names so an
    item added or reopened owes a new one, a group finished
    before the run owing none; an internal/plan test, seen red,
    reads that prose, and `ele plan check` warns on a group
    without it, a last group holding only the closing action
    exempt; the super-agent skill asks Passed / Not yet at a
    package's end and the push questions there once no tab is
    live, as push-hold asks them at the run's end, and ends no
    run while a pass is owed; and the super-agent spec's Run
    ledger and What refuses a spawn, docs/super-agent.md,
    docs/commands.md, the help of `ele run next`, `spawn` and
    `passed`, docs/plans.md's Groups bullet, the design spec's
    Sections bullet and the plan skill's format list and
    template describe it
  - as of 2026-12-16: plan-groups left the package to this item,
    which adds to docs/plans.md's Groups bullet and the design
    spec's Sections bullet that a run's package is a plan group
  - as of 2026-12-15: promoted from a plan candidate; from the
    user during the console run (2026-12-12), ruled as the
    package gating the run, not named checkpoints; push
    questions there wait for no tab live (ruled 2026-12-15).
    Open: whether one plan's package end stops every plan's
    spawns, and where a package's local test steps are written
  - as of 2026-12-16 (premise check, at e11a0a7): holds; no run
    code reads a group. `ele run next` and `ele run spawn` both
    take cmd/ele `tabGate.free`, which takes internal/plan `Next`
    on each plan's working-tree file, one line per plan for
    `next`; `Next` ignores `Item.Group`, so a run walks from one
    group into the next today. Done is a tick in the file,
    committed a ledger fact (`Tab.Committed`). No ledger kind or
    subcommand records a pass; a coordinator-ruled event follows
    `ele run aligned ruled`, which keys on the plan file's hash.
    internal/plan `Parse` drops prose between a `###` heading
    and its first item. The super-agent skill's step 7 asks push
    questions once, at a wait's exit with no tab live. The
    done-when leaves open: the last package, nothing past it;
    groups finished before the run started; a group with an item
    held from outside, which `Next` skips past; a pass outliving
    an item added to its group; and the spec, docs/super-agent.md,
    docs/commands.md and help surfaces CLAUDE.md wants
  - ruled 2026-12-16: a package's end stops every plan's spawns,
    so the live tabs drain and push-hold's no-tab-live trigger
    asks the push questions there; test steps are prose under
    the group's heading; packages run in file order, a group
    owing a pass once its items but the closing action are done
    and this run committed one, the last group included; the
    coordinator records the pass on its word after a picker,
    keyed by the group's item names, "Not yet" recording
    nothing. Rejected: only that plan stopping; a spec-level
    package across plans, which overturns plan-groups; a `test:`
    line; no written steps; every finished group owing a pass;
    the group before Next alone; reading the picker from the
    transcript
  - asserted in the packages commit: cmd/ele
    `TestRunNextAndSpawnStopAtAPackagesEndUntilItIsPassed`, seen
    red, has `ele run next` owe no pass for a group finished
    before the run, then, once the run committed an item of a
    finished group, refuse every plan, `ele run spawn` included,
    and print the group's test steps, fence and all, until
    `ele run passed` records a pass, which refuses an unfinished
    group, an unlisted plan and a second pass; an item the run
    commits again after the pass, or one added to the group,
    owes a new one; and a held item of an earlier group keeps
    the run from a later one. internal/plan
    `TestParseReadsEachGroupsTestStepsUpToItsFirstItem` and
    `TestCheckWarnsOnAGroupWithNoTestSteps`, seen red, read the
    steps and warn on a group without them, one holding no
    action but the closing one exempt. The super-agent skill's
    steps 5, 7 and 8, the super-agent spec's Run ledger, What
    refuses a spawn and Coordinator bullets, docs/super-agent.md,
    docs/commands.md, the help of `ele run next`, `passed` and
    `ele plan check`, docs/plans.md's Groups bullet, the design
    spec's Sections bullet and the plan skill's format list and
    template describe it. At the unit boundary, not run live
- [ ] two-repo-run: a real run over two repositories of a programme already
      under way, chosen with the user at pickup, first with auto-pilot off
      and then on, with `run_commits` set and an installed ele and plugin
      holding this plan's work, the run including at least one held commit,
      one alignment pass and one `/clear` of the coordinator mid-run
  - blocked: run-dispatch/judge-dispatch, run-dispatch/boundary-align
  - done when, read from the coordinator's and the tabs' transcripts, in both
    halves the user typed none of Requirement 10's prompts and no commit,
    no tab or coordinator ran a push or `rex capture`, each push command was
    shown only after the user's yes in the coordinator's picker and the
    user's push of it carried only the pushable commits, every tab was
    closed without the user asking, a held commit appeared in `ele run
    queue` and an alignment pass, opened at a boundary and at no commit
    short of one, in its or `ele run status`'s `Alignment:` section, the
    run went on after the coordinator's `/clear` with no question re-asked, and the coordinator's context, read with `/context`
    before its `/clear` and at the end, is recorded; with auto-pilot off
    every question, commit included, reached the coordinator's picker, and
    the count of
    picks that only accepted a recommendation is recorded; with it on every
    auto-pilot answer reached the digest; and the run was started from
    `/ele:spec` alone in the coordinating repository, which picked up the
    spec and offered `/ele:super-agent <spec>` as the next step; and over
    plans with `###` groups, a group's walk tab spawned only after that
    group's pass and push questions, with no walk question asked mid-group
  - as of 2026-12-14: from the inbox (2026-12-13, from start-wording's and
    spec-pickup's ticks): `/ele:spec` alone has been checked by reading the
    skill only; with one spec it should take it unasked, with several ask
    which, and with one ready to run offer `/ele:super-agent <spec>`
  - as of 2026-12-27 (Rex 1.0.1, probed 2026-12-12): `rex window new --env
    NAME=` passes an empty value into the window, which the git block's
    empty variables need, or every git command in a tab fails. A window
    opened as internal/run's launch opens one, `--env ELE_PROBE_EMPTY=`
    and `--env GIT_CONFIG_VALUE_0=` beside `GIT_CONFIG_COUNT=1` and
    `GIT_CONFIG_KEY_0=remote.origin.pushurl`, saw both variables set and
    empty, not unset, and `git config --get-all remote.origin.pushurl` there
    printed one empty value, exit 0. That a push in such a tab is refused
    rests on the unit test, not on this window
  - as of 2026-12-14 (premise check, at 078731c): the installed ele is
    `v1.6.1-0.20261214072949-078731cd3899` and the plugin cache 078731c, so
    tabs, which load the installed plugin unless `ele run start
    --plugin-dir` names one (cmd/ele `tabLaunch`), carry this plan's work;
    `run_commits` is true for both Hyve owners. `/ele:spec adopt` refuses a
    plan whose `programme:` names a spec, and no cross-repository work
    without one was found, so the user chose the existing
    console-2026-roadmap spec in adops.tech.docs, `ready to run`, with the
    coordinator told to spawn two repositories' plans only, such as
    hyve-marketing-api insights-proxy and hyve-analytics-platform
    trace-lookups. `ele run digest` lists auto-pilot answers only (cmd/ele
    `digestRun`); Requirement 10's prompts were confirmed against the plan's
    `## Requirements`. Rex, git 2.46 where a remote sets a `pushurl`, and
    each repository's `deny:` lines are not checked for the chosen pair
  - as of 2026-12-14: the coordinator, a Claude Code session in
    adops.tech.docs, ran `/ele:spec` alone, which picked up
    console-2026-roadmap, passed both checks and offered `/ele:super-agent
    .documentation/specs/console-2026-roadmap.md` as its recommended first
    option, accepted; picks so far that only accepted a recommendation: 2,
    that one and a handoff question's
  - as of 2026-12-14: `/ele:super-agent` resumed the spec's live run from
    2026-12-12, which `ele run status` showed on auto-pilot, and asked to
    switch it to manual for this half; `ele run next` offered tabs for 10
    plans and the coordinator asked which to spawn, the user taking the
    test pair; two auto-pilot answers from the earlier run were settled,
    both Confirm, one of them a commit `ele run commit` had refused and the
    user answered again by hand. Picks that only accepted a
    recommendation: 4
  - as of 2026-12-14, first half, read from the coordinator's and tab
    t478's transcripts: two tabs spawned, proxy-client and trace-service,
    each reporting short of done, since both items wait on the user's
    staging deploy and production checks; trace-service committed 5758916,
    and proxy-client's commit was refused (see commit-question-item) and
    made by the user's own `git commit`; the user typed into t478 after
    the coordinator recommended going to it, and t478 could not reach
    Chrome, three timeouts; one alignment pass ran, four read-only tabs
    including hyve-marketing-console, none misaligned; push questions for
    three repositories each got Not yet. No commit held, no `/clear`, no
    `/context` read. Picks that only accepted a recommendation, from the
    run's start: 9. The run is paused for commit-question-item
  - as of 2026-12-14, the run went on while commit-question-item was
    built, on tabs spawned before it was installed: trace-service ticked
    through `ele run commit` on `Commit trace-service:`, and an
    alignment pass found trace-v1 misaligned and a writing tab fixed it,
    committed as `Commit align-12:`; first-seen-rpc's `Commit <plan path>
    first-seen-rpc:` was refused, and refused again after the coordinator
    re-asked it alone, and the user committed it by hand. The coordinator
    told the user the re-ask had worked and saved that as a fact, reading
    a commit the ledger records with no `ele run commit` behind it as the
    tab's; the user answered a permission prompt in trace-service's
    window and typed commands into first-seen-rpc's. No commit held, no
    `/clear`
  - as of 2026-12-15, read from the coordinators' and tabs' transcripts
    and the run's ledger, clause by clause:
    - first half, auto-pilot off: every question, commit questions
      included, reached the coordinator's picker; its first five commits,
      all before the commit-question-item build, include three the user
      made by hand, the last after two through `ele run commit`; every
      commit after that build went through `ele run commit`; picks that
      only accepted a recommendation: 19 of 34
    - a held commit appeared in `ele run queue`, `1 unpushed, 0
      pushable`; the commit held was one from outside the run, held to
      exercise the hold
    - alignment passes ran after each commit, by the ledger, and found and
      fixed done blockers left in other plans; whether one showed in `ele
      run queue`'s or `ele run status`'s `Alignment:` section is not
      checked
    - each push command was shown only after the user's "Safe to push";
      the first half's pushes carried only the pushable commits, one of
      them not the run's; the second half's push commands were printed but
      not run while the coordinator was read
    - the coordinator's context, read with `/context` before its
      `/clear`, was 268.4k of 1M tokens; after the `/clear` the new session
      was recorded as coordinator with nothing typed, and
      `/ele:super-agent <spec> auto` resumed the run on auto-pilot asking
      which plans to spawn, half of what the cleared session had chosen
      having become all-blocked, and which pending handoffs to close, one
      of them already asked about before the `/clear`; whether a startup
      handoff question counts as a re-ask is not ruled. Its context was
      162.9k mid-half and 272.7k at the end
    - second half, auto-pilot on: six session-outcome-events items were
      built and ticked, and the config half of a seventh committed,
      through `ele run commit`; a commit made outside the run, whose
      author is not established, and a rebase's 14 commits, three of them
      origin's, were recorded as tabs', so whether the user made no commit
      this half is not settled; auto-pilot answered no question, every
      question
      being a commit, a ruling or a production matter, so the digest clause
      held vacuously; one auto-pilot ticking commit went in past a
      done-when that needs the user's evidence
    - tabs: each item tab of the second half was closed by the run, one of
      them against the user's choice to keep it open; first-half item tabs
      closed by the run after their commits, three after the user's hand
      commits, and its read-only alignment tabs closed by the run with none
    - in both halves the user typed prompts Requirement 10 rules out
      (status pulls, relayed tab state) and worked in tabs' windows
    - whether any tab or coordinator ran a push or `rex capture` is not
      checked
    - the run is paused at the session-outcome-events staging step, on the
      user
  - as of 2026-12-16, readiness for a rerun: the installed ele is
    `v1.6.1-0.20261216081933-dffbdd0353ca+dirty` and the plugin cache
    dffbdd0, so tabs carry plan-groups, batch-pickup and packages;
    `run_commits` is true for all four owners. The run is live in
    manual mode with one tab, t549 (session-outcome-events
    outcome-staging-publish), idle, three of its questions open
    (session outcome fixes 1 and 2, the non-JSON MSISDN body) and one
    action open (the trace-service owner message). No plan the spec
    lists has a `###` group, so no package or batch is exercised. Not
    checked: which next items will raise an ordinary question auto-pilot
    may answer, since `ele run next` refuses under omp
  - as of 2026-12-27, read from the ledgers of the four runs since: three
    console-2026-roadmap runs from adops.tech.docs (12-17 to 12-18, 12-18 to
    12-22, and from 12-22, still live, 2 of its 296 tabs open and one gone)
    and papi-grpc-management from hyve-marketing-console (from 12-22, still
    live with no tab open), five or six repositories each. None meets the
    done-when:
    - no manual half: each switched to auto-pilot before its first spawn,
      the 12-22 runs within a minute of starting
    - auto-pilot gave none of the 284 answers to 288 questions: every
      `answer` is `by: user` (internal/run `ByUser`, `ByAutoPilot`), so the
      digest clause is again vacuous; 267 of the 284 picked the recommended
      option. In-item questions went to the user too, such as the papi
      run's on a drafted alert rule's gap; whether auto-pilot may answer
      such a one is not judged
    - no `/clear` mid-run: each ledger holds one `coordinator` session, and
      every `coordinator-end` gives `prompt_input_exit`, none `clear`
    - no held commit: no ledger holds a `hold` event
    - alignment passes ran, 901 verdicts, 115 `misaligned`; whether one
      showed in an `Alignment:` section is not checked
    - every tab was closed in the 12-17, 12-18 and papi runs (141, 147 and
      75)
    - commits outside `ele run commit`: 8, 40, 74 and 2, each recorded
      against a tab, among them CI release commits and batches sharing one
      committer second, as a rebase leaves them; whether a rebase made them,
      and which the user made by hand, is not checked
    - not checked: what the user typed, pushes and `rex capture`, the start
      from `/ele:spec` alone, `/context`
  - as of 2026-12-27, premise check at abb8546: the installed ele, a
    01ad21b+dirty build, and the plugin cache at 01ad21b carry every tick
    of this plan and `ele run left`; nothing under cmd/, internal/ or
    plugin/ changed since. An `Alignment:` section in `ele run queue` or
    `ele run status` lists only plans due a pass or found misaligned, so a
    pass whose verdicts all hold leaves no line (cmd/ele
    `writeRunAlignment`, internal/run `State.Alignment`): the clause is seen
    before the pass or after a misaligned verdict. `ele run queue` labels a
    hand commit inside a live writing tab's range with the tab's item, so
    only `ele run status --tab` tells a tab's own commit from one made
    outside (internal/run `Cut`, `Commit.Outside`). `run_commits` is true
    for the personal, hyve and bitgorilla owners
  - as of 2026-12-27, premise check at c4a3b73: the abb8546 premise check
    holds; no change under cmd/, internal/, plugin/, go.mod or go.sum since
    01ad21b, the installed plugin's commit; `run_commits` reads true for
    personal, hyve and bitgorilla. Plain `ele run status` counts a tab's
    commits made outside `ele run commit` on its line; only `--tab` marks
    which (cmd/ele `writeRunSections`, `writeRunTab`). ele answers nothing
    itself under auto-pilot: the coordinator decides by
    `plugin/skills/super-agent/SKILL.md` "## 3. Judge", then `ele run
    answer --by auto-pilot` refuses, among others, a `Commit` question, a
    multi-select, an answer that is not the `(Recommended)` label or a
    cited option, and any answer once the spec's hash differs from the
    grant's (cmd/ele `autoPilotMay`)
  - as of 2026-12-27: why no auto-pilot answer, read from the ledger of the
    console-2026-roadmap run from adops.tech.docs started 12-22 and its
    coordinator's transcript (one session, read to 12-27 03:11Z, the run
    still live): auto-pilot was granted at 04:45Z on 12-22 and never
    switched off. No Bash call of the coordinator holds `--by auto-pilot`;
    its 131 Bash calls answering through `ele run answer` all but one
    follow a picker of its own, 226 pickers in all. Of the 181 questions,
    91 were commit questions, which the code and skill send to the user,
    all answered Commit, 89 with the recommended option; 44 were grill
    rounds; of 46 others, about 17 asked for evidence only the user has
    (staging walks needing the user's sign-in, production checks, another
    team's reply), the rest design questions with a recommended answer,
    rewords and grill confirms. 42 of the grills and all 37 recommended
    others took the recommendation. Its reasoning at 12-26 05:07Z says it
    handles "the routine tab questions myself", and the next hour put six
    more tab questions to the user. Auto-pilot acted through commits only:
    of 114 commits `by: run`, 28 had no Commit answer from their tab since
    its last run commit: 11 `align-<n>` tabs' plan edits, which
    `plugin/skills/checkpoint/references/RUN-TAB.md` has a tab commit
    unasked under auto-pilot, and 17 item commits, none short of done, at
    least one of them, trace-what-ran's at 12-26 18:15Z, a tick resting on
    the user's production query with no question asked; whether the other
    16 met their done-whens without the user is not checked. Three `ele
    run commit` refusals read "a commit short of done needs the user's
    yes, auto-pilot or not", the rule auto-short-commits overturns. Whether
    any design question fell inside the skill's bounds is not judged
  - next: once auto-short-commits and batched-walks are ticked, rerun over
    plans with `###` groups, with a manual half, a mid-run `/clear` and a
    tab's commit held behind a later run commit
- [ ] one-plan-run: `/ele:super-agent <plan>` runs a single plan in one
      repository without a spec, its items in fresh tabs one at a time,
      with the run's ledger, questions, auto-pilot, commits and push queue
  - blocked: two-repo-run
  - done when `/ele:super-agent <plan>` on a `kind: plan` file with no
    spec starts a run whose ledger holds that plan alone, `ele run next`
    names its items in order, and a test shows `ele run start` taking the
    plan path where today it needs a `kind: spec` file ready to run
  - as of 2026-12-27: from the inbox (2026-12-11, from planning); no
    requirement covers a one-plan run
- [x] commit-after-write: where cmd/ele `commitRun` fails after its git
      write, reading the commit's time or appending its event, the commit
      still reads as the tab's own or a refusal is recorded, so the wait
      can close the tab
  - as of 2026-12-19: from the inbox (2026-12-15, from the commit-origin
    checkpoint); today the sha stays recorded with no `by`, so the tab's own
    commit reads as made outside and no refusal is recorded; not seen happen
  - as of 2026-12-27 (premise check, at d56d7fb): the claims hold. After
    `CommitPaths` (internal/run), cmd/ele `commitRun` reads the time with
    `CommitInfo` and appends the commit event `By: ByRun` with `Append`;
    either failing returns through a bare `failRun`, recording nothing and
    leaving the commit in place. The next `RecordCommits` records the sha
    with no `By`, `Commit.Outside` reads it as made outside, and
    `Tab.Committed` needs `ByRun`, so the wait never closes the tab. A
    failure of `CommitPaths`' own closing `Head` read already goes through
    the `refuse` closure. An append failing on an unwritable ledger cannot
    record a refusal there either. Neither `CommitInfo` nor `Append` is a
    seam; a `post-commit` hook in the test repository runs between the
    write and both calls
  - done when a test failing the time read, and one failing the event
    append, after a commit each see the commit recorded as the tab's own or
    a refusal recorded, each having gone red once
  - asserted in the commit-after-write commit:
    `TestRunCommitKeepsItsCommitAsTheTabsOwnWhenItsRecordFails` runs `ele run
    commit` in a tab checkout with a `post-commit` hook. With the commit's loose
    object deleted so git cannot read its time, it sees exit 0 and the commit
    recorded `by: run` at the call's time. With the ledger made read-only after
    the write, it sees exit 1 naming the commit, then after `ele run status` the
    commit `by: run` and the tab closable, its short mark kept for a short tab,
    and a commit first held with no `by` upgraded. With the ledger read-only
    before the call, no git write happens. A hand commit of the same subject
    after a refused or recorded commit stays made outside. Each was red with its
    branch mutated out
- [x] spawn-profile: a coordinator on another Claude profile than its
      launcher's cannot spawn tabs it cannot ring
  - asserted in the spawn-profile commit: cmd/ele
    TestRunSpawnRefusesACoordinatorOnAnotherProfileThanItsTabs sees `ele run
    spawn` exit 1, with no window and no ledger change, naming the launcher
    or the tab, both directories and the resume command, where an `env`
    launcher sets
    `CLAUDE_CONFIG_DIR`, or unsets it (`-u`, `--unset`, `-i`, `-`) to
    `~/.claude`, on another profile than the coordinator's, and where a live
    bound tab is on another; plain `claude`, a relative directory or an env
    option ele does not read opens one window; cmd/ele
    TestRunAlignRefusesATabOnAnotherProfileThanTheCoordinators sees `ele run
    align` refuse with the same message and no window; every mutation run
    went red. At the unit boundary, not run live
  - as of 2026-12-19: from the inbox (2026-12-17, from dev resume-profile);
    a run with no tab bound yet passes the resume profile check, so such a
    coordinator spawns tabs on the launcher's profile; a check at spawn or
    at the first bind would close it
  - as of 2026-12-19, from the inbox triage's checkpoint: a launcher of plain
    `claude` or a wrapper names no profile spawn can read; the first bind's
    transcript does, so pickup weighs the bind check against the done-when's
    spawn refusal
  - done when `ele run spawn` refuses, naming both profiles, where the
    coordinator's profile differs from the one the launcher names with `env
    CLAUDE_CONFIG_DIR=<dir>`, or from a live bound tab's (as the resume
    check reads it), and a launcher naming no profile spawns as today, with
    a test of each refusal that has gone red once
  - as of 2026-12-23 (premise check, at 78c3782): holds that cmd/ele
    `sameProfileAsTabs` counts only live tabs with a transcript, so a run
    with none bound resumes (its test's "a tab not bound yet" case passes).
    cmd/ele `spawnRun` checks no profile: `openGate` refuses only inside a
    tab (`coordinatorRun`) and never calls `State.Coordinates`; `tabLaunch`
    runs `strings.Fields(State.Launcher)` plus `-n <peer>` and sets no
    `CLAUDE_CONFIG_DIR`. No code reads a `CLAUDE_CONFIG_DIR=` value out of
    the launcher's words; a plain `claude` (internal/run `DefaultLauncher`)
    or wrapper launcher gets the login shell's profile through
    internal/run `Rex.Open`, which spawn cannot see. The first bind is
    appended by the tab's own SessionStart (cmd/ele `startHook`), and
    internal/run `Coordinator` records only `Session` and `Ended`, so no
    coordinator profile is in the ledger at bind time. No spawn test sets
    `CLAUDE_CONFIG_DIR`; cmd/ele `TestRunSpawnRefuses` is the table a test
    would join. Not checked: whether a first spawn's profile mismatch has
    been seen in a real run
- [x] run-comments: cmd/ele/run.go's doc comments on lockRun, reread,
      resolveRun, tabRun, tabWritesIn and writeRunSections, which restate
      their code, are cut or carry a fact the code does not
  - as of 2026-12-19: from the inbox (2026-12-17, from the dev
    resume-profile checkpoint's density sweep, left out of that change)
  - done when each of the six is cut or carries such a fact, and a
    conventions-prose review passes cmd/ele/run.go
  - as of 2026-12-27, premise check: all six are still in cmd/ele (package
    main) under the same names, each with a doc comment. lockRun,
    resolveRun, tabRun, tabWritesIn and writeRunSections mostly restate
    their bodies. reread's "after a caller appended to it" is partly wrong:
    lockRun calls it right after taking the lock, before any append, to see
    other writers' appends. Facts a kept comment could carry: lockRun's
    state passed in was read unlocked and may be stale; tabWritesIn's false
    on an unreadable ledger reads as not shared to its one caller, the
    checkpoint gate's `GateInput.Shared`. The file's other comments are
    mostly absent or reason fragments that do not open with the name.
    resolveRun's inline comment on the `runs/` id guard and
    writeRunSections' on alignment before a plan's first commit carry facts
    and stay. Outside the six, markEnded's, recordCommits' and
    transcriptProfile's comments and waitRun's inline one also restate in
    part, so the conventions-prose pass the done-when asks trims them too
  - asserted in the run-comments commit: cmd/ele/run.go's six doc comments
    read against their bodies and callers. reread, resolveRun, tabRun and
    writeRunSections are cut; lockRun keeps that a state read before the
    lock may be stale, tabWritesIn that an unreadable ledger reads as no
    other writer. markEnded's, recordCommits', transcriptProfile's and
    waitRun's comments are trimmed too. A conventions-prose review of the
    whole file found four prose findings and its re-review four more; all
    eight are fixed and a second re-review passes. The full checkpoint gate
    green, test-omp included after an earlier round's timeout that an
    export of e899ec3 repeated
- [x] commit-cap: `ele run commit` in a checkout whose other sessions' dirty
      files pass the checkpoint path cap still commits the tab's own paths or
      refuses naming the cap
  - as of 2026-12-23: from the inbox (2026-12-23, from /ele:dev ele run
    left); read in code, not tested: with `Capped > 0` in internal/checkpoint
    `Covered`, `ele run commit` refuses every path, so a tab opened over a
    ruling of "left nothing" may be unable to commit
  - done when a test with another session's dirty files past the cap sees
    `ele run commit` commit the tab's own paths, or refuse with a message
    naming the cap, having gone red once
  - as of 2026-12-23 (premise check, at 173b24b): holds. cmd/ele `commitRun`
    takes `checkpoint.WriteState` over the whole checkout, whose
    `dirtyPaths` has no session filter, and `checkpoint.Covered` returns
    false on `Capped > 0` before reading the record, so every named path is
    refused with the plain "does not cover" text, the cap unnamed; the cap
    is `pathCap`, 200, unexported. No checkpoint step can cover a path in
    a capped checkout: `Reviewed` is false there too and freeze keeps no
    copies. `commitRun` reads neither `Tab.Left` nor `Tab.LeftRuled`; a
    "left nothing" ruling only lets `tabGate.held` open the next tab. No
    `run commit` test passes the cap; `TestRunCommitRefuses` and its
    `commitTab` helper take a row whose untracked files pass it
  - asserted in the commit-cap commit: `TestRunCommitRefuses`'s row
    "another session's dirty paths past the checkpoint's path cap" runs `ele
    run commit` in a tab checkout with 200 untracked files of another hand
    past the checkpoint's recorded paths, and sees exit 1, no commit, nothing
    staged and the refusal in the ledger, its stderr naming 204 dirty files
    and the cap of 200; red with the cap check mutated out
- [x] status-left: `ele run status` shows a tab's `ele run left` ruling
  - as of 2026-12-23: from the inbox (2026-12-23, from /ele:dev ele run
    left); `Tab.Left` and `Tab.LeftRuled` are recorded, but neither the
    coordinator nor the user can see a ruling once it is made
  - done when `ele run status` shows a ruled tab's left paths, with a test
    that has gone red once
  - as of 2026-12-27, premise check: holds. internal/run `Tab.Left` and
    `Tab.LeftRuled` are set only by the `left` event in `(*State).apply`,
    a later ruling replacing it; nothing clears them, since an ended tab
    takes no other event. cmd/ele reads them only in `tabGate.held`, for
    the gate and its ruled refusal, so a "left nothing" ruling, or one whose
    paths were since committed, shows nowhere. `writeRunSections` prints
    the Tabs lines for both `ele run status` and the SessionStart block,
    each suffix only where it applies, so a new one leaves existing lines
    as they are. `TestRunStatusPrintsEachTabFromTheLedgerAlone` already
    seeds a gone writing tab, t5. A ruling holds any number of paths,
    relative to the tab's checkout. Restated in
    `.documentation/specs/super-agent.md`'s `ele run status` field list and
    docs/commands.md's `ele run status` paragraph
  - asserted in the status-left commit: `ele run status` prints `, left
    <paths>` or `, left nothing` on a ruled tab's line, seen in
    TestRunStatusPrintsEachTabFromTheLedgerAlone's t5 and t6, red before the
    change and under two mutations; spec and docs/commands.md list it. Gate
    green but test-omp's intermittent timeout, shown at e899ec3 with omp/
    unchanged since
- [x] left-polish: the `ele run left` ruled refusal and the super-agent
      skill's ruled-line bullet read right and are covered
  - as of 2026-12-23: from the inbox (2026-12-23, four lines from the ele
    run left checkpoint re-review): the skill's bullet says "Tell them the
    first time", which the coordinator cannot check across wakes or a
    `/clear`; the refusal reads "and 1 of them is … commit or discard them"
    for one path; it is built in `tabGate.held` while cmd/ele `unsettled`
    builds the other three; no test reaches its plural "of them are" branch
  - as of 2026-12-27 (premise check, at 7ff2851): all four hold. cmd/ele
    `tabGate.held` replaces `unsettled`'s refusal with the ruled one when
    `LeftRuled`, so `unsettled`'s empty return for a tab closed over an
    outside commit must still win once the form moves. `changed` is
    internal/run `Changed`, a count of `git status` lines under the ruled
    pathspecs, not of ruled paths: a ruled directory with two changed files
    reads "left src, and 2 of them are", and two ruled paths with one still
    changed read "1 of them is … them". cmd/ele `pronoun` already gives
    it/them. The ruled rows of cmd/ele `TestRunSpawnRefuses` and
    `TestRunNextNamesTheItemOnceTheUserRulesAnEndedTabLeftNothing` each rule
    one path. Two sibling skill bullets, step 4's misaligned-plan line and
    step 5's package-holds line, also say "the first time". The super-agent
    spec quotes the ruled template and says `unsettled` "gives the first
    three"; both go stale with this item
  - ruled 2026-12-27, on the premise check: the pronoun keys on the ruled
    paths and the count stays status lines, worded "changed paths" as
    `unsettled`'s other forms are; the two sibling "first time" bullets are
    fixed here too
  - asserted in the left-polish commit: cmd/ele `unsettled` builds the ruled
    refusal, which reads "and it is still changed in <checkout>; commit or
    discard it" for one ruled path (the run-next assertion and three
    `TestRunSpawnRefuses` rows, red against the old "1 of them is … them")
    and "<n> changed paths under them are" or "1 changed path under them is"
    for several (two new rows, two and one still changed); a tab closed over
    an outside commit still holds nothing, ruled or not (both subtests red
    with the exemption mutated out); five `ele mutate` mutations of the new
    branches each red on its test; the super-agent skill's three bullets say
    "once in this session"; the spec's templates and "gives all four" match;
    every CI check green
  - done when the super-agent skill's three "first time" bullets (the ruled
    line, step 4's misaligned-plan line, step 5's package-holds line) name a
    condition the coordinator can check, such as once in this session; the
    ruled refusal is built in cmd/ele `unsettled`, a tab closed over an
    outside commit still holding nothing; one ruled path reads "and it is
    still changed in <checkout>; commit or discard it" and several read "and
    <n> changed paths under them are still in <checkout>; commit or discard
    them"; the super-agent spec's quoted template and its "gives the first
    three" line match; and a two-path test reaches the plural branch, each
    new or changed test having gone red once
- [x] tab-left: `ele run status --tab <tab>` shows the tab's `ele run left`
      ruling
  - as of 2026-12-27: from the inbox (2026-12-27, from status-left's
    checkpoint): cmd/ele `writeRunTab` does not show it, as of ce914f2; the
    run-wide `ele run status` and the SessionStart block do
  - as of 2026-12-27 (premise check, at b64b3b7): holds. cmd/ele
    `writeRunTab` reads neither `Tab.Left` nor `Tab.LeftRuled`; cmd/ele
    `writeRunSections`, which the SessionStart block also calls, appends
    `, left <paths>` or `, left nothing` inline, with no shared helper.
    `TestRunStatusPrintsEachTabFromTheLedgerAlone` covers the run-wide
    wording, `TestRunStatusTabPrintsATabsReportAndEachQuestionsOptions` the
    `--tab` output. Neither half of cmd/ele `help.go`'s `"run status"` text
    names the ruling, the run-wide half missing it since ce914f2; the spec's
    `With --tab` sub-bullet and docs/commands.md's `status --tab` paragraph
    list every field but it
  - ruled 2026-12-27, on the premise check: `--tab` appends the ruling to
    its headline in the run-wide line's words, one helper building both;
    both halves of the help text name it
  - asserted in the tab-left commit: `ele run status --tab` ends a ruled
    tab's headline with `, left banner.md, web/banner.go` or
    `, left nothing`, built by cmd/ele `leftRuling`, which the run-wide line
    now calls too (two new
    `TestRunStatusTabPrintsATabsReportAndEachQuestionsOptions` cases, red
    against the old headline; three `ele mutate` mutations of the helper and
    its call each red); the run-wide wording still asserted unchanged; both
    halves of `run status`'s help name the ruling; the spec's `With --tab`
    sub-bullet and docs/commands.md's `status --tab` paragraph say so; every
    CI check green
  - done when a cmd/ele test, seen red, sees `ele run status --tab` end its
    headline with a ruled tab's `, left <paths>` or `, left nothing`, in the
    words the run-wide line uses, one helper building both; both halves of
    the `run status` help text name the ruling; and the super-agent spec's
    `With --tab` sub-bullet and docs/commands.md's `status --tab` paragraph
    say so
- [x] close-gone-on: `ele run close` closes a tab gone on past its short
      commit and then stopped beside a never-ending launch it started, such
      as a dev server
  - as of 2026-12-27: from the inbox (2026-12-23, from /ele:dev of the
    go-on boundary fix); such a tab reads `working (its own launch out)`, so
    `ele run close` refuses it, leaving it to the user to close its window
    once the 15m stale line flags it. cmd/ele `closeRun`'s `onTheirWord`
    takes a writing tab that is idle and committed short or outside the
    run, or one stopped beside its own launch only with an outside commit,
    so one clause, `tab.Background && tab.CommittedShort()`, would close it
  - as of 2026-12-27: premise re-derived, holds. internal/run
    `(*State).applyToTab` sets `WentOn` on the go-on prompt and leaves
    `CommittedShort()` true; `StopOutcome` counts only launches since
    `WentOn`, so `Background` is set; cmd/ele `tabState` prints `working
    (its own launch out)`; internal/run
    `TestStopOutcomeReadsALaunchOfATabGoneOnPastItsShortCommit` reaches the
    state. The Awaiting refusal takes the new clause unchanged, the wait's
    `closable` is untouched. A later non-short report makes
    `CommittedShort()` false, so such a tab stays out. cmd/ele `help.go`'s
    `run close` entry and the spec's "A fresh tab an item, closed when its
    work is over." paragraph describe the same set and change with
    docs/commands.md. Not checked: whether `rex window close` ends the
    launch itself
  - done when a test of a tab gone on past its short commit, stopped beside
    its own never-ending launch, sees `ele run close` close it, and
    docs/commands.md's close paragraph says so, the test having gone red
    once
  - asserted in the close-gone-on commit: cmd/ele
    `TestRunCloseClosesATabGoneOnPastItsShortCommitStoppedBesideItsOwnLaunch`
    drives `ele run status` and `ele run close` over a ledger of a tab sent on
    past its short commit and stopped beside its own launch, status reading
    `working (its own launch out)` and close closing it; red before the fix
    and under `ele mutate`; docs/commands.md, `run close` help, the spec, the
    super-agent skill's stale line and docs/super-agent.md say so
- [x] auto-short-commits: under auto-pilot a tab commits work that ticks
      nothing, short of done or after its tick, with no picker yes
  - as of 2026-12-27: from the inbox (2026-12-27, from the user after the
    console-2026-roadmap run started 12-22, where 91 of 181 questions were
    commit questions, 89 answered with the recommended Commit). Overturns
    the user's ruling under commit-short-of-done that a commit ticking
    nothing needs a yes on auto-pilot too, and the super-agent spec's
    commit rules 4 and 6, with rule 4's "rejected: letting auto-pilot
    commit work that ticks nothing" line; ruled 2026-12-27. Decision
    "Commit is the boundary" already reads this way
  - as of 2026-12-27 (premise check, at 4844b38): confirmed. cmd/ele
    `commitRun`'s switch refuses a `noTick` commit, from `tickRefusal`,
    before it reads the mode, "auto-pilot or not"; the control-path
    (`controlPath`) and `askedCommit` cases already refuse under auto-pilot
    after it. `askedCommit` sees only that the tab asked a question opening
    `Commit <item>` since its report or last run commit, not why.
    `align-<n>` tabs already commit with no yes under auto-pilot. cmd/ele
    `gitRuleWording` already words the new rule, less `align-<n>`. No
    auto-pilot after-tick test exists; the `commitTab` fixture records its
    commit question with the report, so a no-yes test appends a later report
    (not checked by a run)
  - as of 2026-12-27: `ele run commit`, its tests (seen red), RUN-TAB.md and
    every spec, doc, skill and help line carry the new rule
  - asserted in the auto-short-commits commit: its work in 697d977: under
    auto-pilot `ele run commit` committed a short and an after-tick change
    with no picker yes, while a tab that asked its commit question and a
    control path refused, and with auto-pilot off a no-tick commit refused
    (`TestRunCommitMakesOneCommitOfTheNamedPaths/a_commit_that_ticks_nothing`,
    eight rows, red against the old code and each refusal red with its branch
    mutated out); RUN-TAB.md and every spec, doc, skill and help line state
    the new rule; the user's Git rule exception in `~/.claude/CLAUDE.md`
    reads, as of 2026-12-27, the plan ticks exactly the tab's item, or nothing
    where the item stops short or is already ticked, or the tab is an
    align-<n> one editing the plan
  - done when a cmd/ele run test, seen red, sees `ele run commit` under
    auto-pilot commit a change that flips no box, from a short tab and from one
    whose item is ticked, with no picker yes, while a tab that asked its commit
    question (a tick, or a short or after-tick change, resting on the user's
    evidence, ruling or reword) and a control path still refuse without one, and
    with auto-pilot off a no-tick commit still needs the yes; under auto-pilot
    `plugin/skills/checkpoint/references/RUN-TAB.md` has a tab ask no commit
    question for a short or after-tick change, unless the change names a control
    path or its work rests on the user's evidence, ruling or reword; the user
    has reworded the tick clause of their Git rule's exception in
    `~/.claude/CLAUDE.md` to allow every commit `ele run commit` makes once this
    item lands, no-tick short, after-tick and `align-<n>` commits included; and
    every spec, doc, skill reference and help line stating the old rule states
    the new one: the super-agent spec's auto-pilot and commit sections, the
    checkpoint-and-ticket-audit spec and docs page, docs/super-agent.md,
    docs/commands.md, docs/plans.md, the super-agent skill's Judge and
    commit-question bullets, and cmd/ele `help.go`
- [x] batched-walks: a plan a super-agent run takes proves each item
      locally and walks staging and production once, at its group's end
  - as of 2026-12-27: from the inbox (2026-12-27, from the user after the
    same run): done-whens needing a staging and production walk at many
    items stalled the auto-pilot run on the user, who deploys, signs in and
    pastes. A walk at each item is right in a plan worked by hand; under a
    run, the full cycle is built and proven locally and the walks come
    after. Packages already
    stop a run at a `###` group's end for the user's pass with its local
    test steps; no plan in the console spec had a group as of 2026-12-16
  - done when `/ele:spec plans`, `/ele:plan new` and `/ele:plan convert`, for a
    plan a super-agent run takes, write each item's done-when as provable
    locally and its items under `###` groups, one group for a plan with nothing
    to walk, gathering each group's staging and production walks into one item,
    in a `###` group of its own right after it; `/ele:spec plans` proposes the
    same groups and walk items for a plan already under way; a cmd/ele test,
    seen red, sees `ele spec check --run`, and so every `ele run spawn` and
    `next`, fail a spec listing a started plan with an open item and no `###`
    group, with no flag or opt-out; and a run over such a plan reaches the
    group's end with no walk question asked mid-group, the walk tab spawning
    only after the group's pass and push questions; the skills say the user
    deploys, recorded with `ele run action add`, and an item needing a real
    upstream is proven against a local stand-in, its real check moved into the
    walk item
  - as of 2026-12-28 (premise check, at 7e839f2): the package stop holds:
    cmd/ele `tabGate.owedPass` owes a pass once every item of a group but the
    closing action is done and one was committed in this run, `tabGate.free`
    then refuses every plan, and `nextRun` prints the group's `Steps`. The
    code asks nothing mid-group: the stall came from tabs whose done-whens
    asked for a walk, a question auto-pilot keeps for the user as evidence
    only they give (the super-agent skill's step 3)
  - as of 2026-12-28: `ele spec check --run` (cmd/ele `checkSpec`,
    `runProblems`, internal/spec `Spec.ReadyToRun`) has no group check and
    no flag but `--run`; cmd/ele `openGate` runs the same gate for `next`,
    `spawn`, `passed` and `ele run align`, so a new problem stops all four.
    `PlanState.Parsed` already carries `Groups`; a delivered plan's
    (`closedPlanState`) carries none, so the check skips delivered and
    not-started states
  - as of 2026-12-28: internal/plan `Plan.Check` warns on groups only once a
    plan has one, and the plan skill's format bullet and template call a
    group optional; no plan, spec or super-agent skill, docs page or spec
    mentions staging, production or a walk
  - as of 2026-12-28: cmd/ele fixtures `specGatewayPlan`, `specNotesPlan`,
    `TestRunSpecCheckAcceptsAnAdoptedProgramme`'s inline plans and some run
    spawn tests' plans are started, ungrouped and open, so the new check
    fails them (count not checked)
  - as of 2026-12-28 (inferred from the code, not run): a walk item inside
    its group is one of the items `owedPass` waits on, so its tab would ask
    for the walk before the package's local pass is asked, and the push
    question asked at a package's end would wait on that live tab
  - not checked: that no console-spec plan had a group (another repository)
  - asserted in the batched-walks commit: at the unit boundary, cmd/ele
    tests seen red show `ele spec check --run`, `ele run next` and `spawn`
    refuse a started plan with an open item and no `###` group,
    internal/spec `Spec.ReadyToRun`'s also one with an open item above its
    only group, and `ele run next` owes no pass for a one-item group with no
    test steps, while a one-item group with steps and a several-item one
    with none keep theirs, offering a walk item only after its group's pass;
    internal/plan `Plan.Check` spares a single-item group. In the skill text
    only, not seen run: the plan and spec skills write and propose groups,
    one for a plan with nothing to walk, locally provable done-whens, a real
    upstream's check moved into the walk item, and walk groups, and the
    super-agent skill has the user deploy, recorded with `ele run action
    add`. No live run observed: two-repo-run's rerun is that check
- [ ] pending-comment: internal/run `RecordCommits`' doc comment names the
      first commit without a `By` carrying the pending subject as the one
      credited, as the code and the spec do
  - as of 2026-12-27: from the inbox (2026-12-27, from the commit-after-write
    checkpoint's re-review): the comment says the first commit carrying the
    subject
  - done when the comment says so and a conventions-prose review passes it
- [ ] Fold each Decision through `/ele:plan-audit close
      .documentation/plans/super-agent.md`, then what this plan built and its
      out-of-scope lines as `Not doing:` into
      `.documentation/specs/super-agent.md`; propose the omp-tabs plan
      candidate through `/ele:remember`; ask the user whether the
      `rex-plan-fanout` recipe is retired, their answer going in this
      action's tick line; run `ele plan done
      .documentation/plans/super-agent.md`, and delete this plan

## Inbox

- 2026-12-28, from a plan candidate review: make ele run tabs under
  auto-pilot commit in the same turn as their report, or let the coordinator
  ring a reported, uncommitted tab with a commit nudge, because in the
  Console 2026 run most tabs stopped between report and `ele run commit` and
  the user had to commit each by hand in its window, which stalled checkouts
  and alignment; that breaks `two-repo-run`'s done-when, under which the
  user types no commit
- 2026-12-28, from a coordinator's resume report: make `ele run mode`
  skip the Git-rule exception wording on an auto-pilot grant when a rules
  file `ele checkpoint conventions` finds already names `ele run commit`,
  because it prints on every grant, resumes included, the super-agent skill
  relays it as printed, and the user's global CLAUDE.md already holds it, so
  each resume repeats a rule already written; `docs/super-agent.md` says ele
  reads no rules file, which `ele checkpoint conventions` now does, and the
  spec `.documentation/specs/super-agent.md`, in its paragraph The wording,
  rules it out because prose in a rules file is no switch a binary reads,
  the file differs by profile, and another user may hold no such rule,
  though `ele run spawn` and `ele run align` now refuse a tab on another
  profile where the launcher names one or a started tab shows one; settle which
  rules files to read, the global one or each plan checkout's too, since
  tabs load their own repository's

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
- The pending-subject match's limits: a commit-msg hook or a subject ending in
  spaces defeats it, a crash between `commit-pending` and the git write leaves
  a pending commit that could credit a later hand commit of the same subject,
  and an older hand commit of that subject held with no `by` takes the credit
  first; a defeated match reads as made outside, as every such commit did
  before (ruled 2026-12-27, from the commit-after-write checkpoint)
