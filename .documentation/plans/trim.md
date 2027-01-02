---
kind: plan
created: 2026-12-30
spec: .documentation/specs/design.md
programme: claude-ephant:.documentation/specs/ele-direction.md
---

# trim

## Why

Some of ele no longer earns its keep: as of 2026-12-27 `ele mine` last ran
2026-10-17, `ele ticket claims` had no calls in 60 days,
`/ele:checkpoint-stats` was typed 3 times, ticket-audit ran 12 times ever
while plan-audit loads all of it, and pr shares write-report's skeleton,
reviewer and voice. Two frictions cost every session: an `ele` older than
the plugin fails hooks with usage text, and an ele subagent launched in
auto mode is refused on its first try. This plan cuts and merges what D8
names, adds the D11 version handshake, and stops ele's launches tripping
auto mode.

## Requirements

- R4: complexity and features that do not earn their keep go
  - done when:
    - `ele mine`, `ele ticket claims` and `/ele:checkpoint-stats` are gone;
    - `/ele:ticket-audit` and `/ele:pr` are gone, plan-audit audits a
      tracker, and write-report drafts a pull request body;
    - an `ele` from the handshake's release or later, older than the
      plugin's minimum, prints one upgrade line from a hook;
    - an ele subagent launched in auto mode is accepted on its first try,
      or the cause is shown to be Claude Code's and the user has ruled on it

## Context

- As of 2026-12-30: `ele mine` is cmd/ele `mine.go`, registered in cmd/ele
  `run`'s command table with usage and help lines; internal/mining is 2,264
  non-test lines imported only by it; internal/dto `MiningUnit` is used
  only by it; cmd/ele `backupParts` lists `mining`, backup locks
  `mining/cache`, and help.go's backup lines and `Mining` group name mining
  runs; `/ele:mine` is `plugin/skills/mine/`;
  `.github/ISSUE_TEMPLATE/mining-report.yml` is a form for
  `ele mine --report --share`. `ele ticket claims` is in cmd/ele
  `ticketCommand`, its code internal/ticket `claims.go`;
  `/ele:ticket-claims` and `/ele:checkpoint-stats` are
  `plugin/commands/ticket-claims.md` and
  `plugin/commands/checkpoint-stats.md`, the latter also `omp/ele.test.ts`'s
  fixture, a comment in `plugin/hooks/pre/ele.ts` and a line in
  `plugin/skills/checkpoint/SKILL.md`. internal/transcript `eleSkills`
  lists mine, pr and ticket-audit, and a test holds it equal to the skill
  folders; cmd/ele `planNames` lists `ele:ticket-audit`; internal/index's
  events map ticket-audit to `ele ticket ledger record`
- As of 2026-12-30: internal/skilllint `CheckDocs` requires a row per skill
  and command in `docs/commands.md`'s Skills and slash commands table and
  `README.md`'s Skills at a glance, and fails a `/ele:` span in the Used by
  the skills and hooks table naming no present skill
  (`TestPluginSkillsDocumented`); cmd/ele
  `TestCommandsDocHoldsEveryUsageLine` holds `docs/commands.md`'s usage
  block to cmd/ele's usage lines; cmd/ele `TestDocsCiteOnlyUsage` lets an
  `ele …` span in `foreignCommands` or `unbuiltCommands` stand uncited, and
  internal/doclint's code-citation test does the same for a path in
  `foreignCode` or `unbuiltCode`. Neither scans `plugin/`
- As of 2026-12-30: `plugin/skills/plan-audit/SKILL.md` reads
  `ticket-audit/SKILL.md` first and follows its sections; ticket-audit §1
  points at its `references/TRACKERS.md`; plan-audit's
  `references/DRAFTS.md`, `CANDIDATES.md` and `CLOSE.md` and
  `plugin/reference/explorer.md` name ticket-audit's sections.
  plan-review-asks' audit gate keys on a Skill call named `plan-audit` or
  `ele:plan-audit` whose arguments start `drafts` and carry `settled`
  (cmd/ele `auditNames`, `auditArgs`), and counts a reviewer only by an
  `ele:plan-reviewer` launch naming `plan/reviewers/plan.md`
  (`planReviewer`); Drafts mode's briefs name that file for the settled
  rule. `plugin/skills/pr/` holds SKILL.md,
  `references/CREDITS.md` (the MIT notice of the skill pr adapts) and
  `reviewers/pr.md`, and pr reads the
  repository's `GLOSSARY.md`; `plugin/skills/write-report/` holds SKILL.md,
  its format references and reviewers; `plugin/evals/pr-describe/` runs
  `/ele:pr`, and `plugin/agents/report-reviewer.md` names `ele:pr`
- As of 2026-12-30: internal/hookversion only records which build ran in a
  session (`Record`, `Log.At`); nothing compares versions. Every
  `plugin/hooks/hooks.json` command runs `ele` from `PATH` with
  `ELE_HARNESS=claude`, the run-tab guards as `… || exit 2` and edit-check
  as `… 2>/dev/null || true`; `plugin/hooks/pre/ele.ts` `run` spawns `ele`
  with `ELE_HARNESS: "omp"`. An older `ele` exits 2 with usage on an
  unknown command (cmd/ele `run`), subcommand (`misuse`) or flag
  (`rejectCall`). cmd/ele `buildVersion` returns a stamped tag, the
  module's pseudo-version or `devel`, and `task install` stamps none
- As of 2026-12-30, observed in the session that drafted this plan: three
  `ele:explorer` launches under auto mode were refused with "a hook changed
  this call's input after auto mode reviewed it"; resending the input the
  hook produced, its `model` set, was accepted, and later launches passing
  `model` themselves were accepted first try. cmd/ele `subagentModel`
  returns `updatedInput` with `model` set and no permission decision; it
  skips a launch that already passes a model, except for
  `model_review_reader`, where it rewrites exactly the launches that name
  one, even to the same value. `plugin/reference/launching.md` covers
  explorer and architect launches and is read by dev, diagnose, grill, plan
  and ticket-audit; checkpoint, review, research, write-report and spec
  launch their agents without it
- As of 2026-12-30: other plans name what the cuts remove:
  omp-support/async-results reads an `ele mine` digest and is held by a
  prose `blocked:` on this plan's cut; omp-support's Requirement 2 names
  mining; rex-mode/rex-narrow-skills and rex-mode/rex-open name pr in their
  done-whens; matt-pocock-port's Decisions and Out of scope name `/ele:pr`

## Decisions

- D8: the cuts and merges:
  - Cut `/ele:mine` with `ele mine` and `internal/mining`.
  - Cut `ele ticket claims` with `/ele:ticket-claims`.
  - Cut the `/ele:checkpoint-stats` slash command; `ele checkpoint stats`
    stays.
  - Plan candidates that only re-measure ele become self-audit runs on
    demand. The user gives each its disposition through
    `/ele:plan-audit candidates`; no plan item carries this.
  - Merge ticket-audit into plan-audit, as one audit engine over plans or a
    tracker.
  - Merge pr into write-report as a format; its draft-only rule stays.

  Reason, as of 2026-12-27: mine last ran 2026-10-17; ticket claims had no
  calls in 60 days; `/ele:checkpoint-stats` was typed 3 times; ticket-audit
  ran 12 times ever while plan-audit loads all of it; pr shares
  write-report's skeleton, reviewer and voice
  - rejected: keeping mine, because the checkpoint log has covered what it
    back-filled since 2026-10-15
- D11: an `ele` older than the plugin is caught by a version handshake.
  Each hook command passes the minimum version in an environment variable
  an older binary ignores, and a binary below it prints one upgrade line
  instead of usage text and exit 2. Reason: `internal/hookversion` only
  records versions; an unknown flag or subcommand makes an older `ele` exit
  2, while an unknown environment variable does not
  - rejected: an `engines.claude-code` floor or a `version` in the plugin
    manifest, because `engines` is honoured only from Claude Code 2.1.323,
    above the stated 2.1.295 minimum, and the catalog declares no version
    for omp's upgrade path
  - rejected: shipping `ele` in the plugin's `bin/`, because `bin/` is
    Claude Code's alone while a binary on `PATH` serves every harness
- D14: mine is cut. The user rewords omp-support/async-results,
  omp-support's Requirement 2, and rex-mode/rex-narrow-skills and
  rex-open's naming of pr, when trim's cut and merge land; trim's cut item
  is ticked only once those rewords are made, since async-results cannot be
  ticked against a removed `ele mine`. Reason: async-results' done-when
  reads a mining digest, which the transcript index can stand in for
  - rejected: keeping mining until async-results closes, because 2.3k Go
    lines would stay for one check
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
  `.documentation/specs/checkpoint-cost.md`,
  `.documentation/specs/design.md`, `.documentation/specs/pr.md`,
  `.documentation/specs/report.md`, `.documentation/specs/review.md`,
  `.documentation/specs/stop-check.md`,
  `.documentation/specs/super-agent.md`, `CONTRIBUTING.md`, `README.md`,
  `docs/checkpoint-and-ticket-audit.md`, `docs/commands.md`,
  `docs/data-and-privacy.md`, `docs/improving-ele.md`,
  `docs/notes-and-recall.md`, `docs/plans.md`, `docs/pr.md`,
  `docs/reports.md`, `docs/review.md`, `plugin/reference/explorer.md`, and
  `.documentation/specs/ele-direction.md`'s citations the cuts leave; and
  `plugin/reference/launching.md`, which launch-auto-mode changes
- D14's rewords split by item: cuts waits on the omp-support rewords, since
  mining goes there; pr-merge waits on the rex-mode and matt-pocock-port
  rewords, since pr goes there
- In the spec, the cuts reword the citations of a removed path or command
  in D8, D14 and the trim line; only the commands R4 still names, whose
  words are the user's, are entered in cmd/ele `foreignCommands`, each
  with the reason that D8 removed it. R4's words stay as the user wrote
  them, so the merges' greps look for the forms that invoke or path a
  skill, `/ele:<name>`, `ele:<name>` and `skills/<name>`, with R4 excepted
- A binary below the handshake's minimum prints the upgrade line on
  stderr, skips the hook's work and exits 1, so each `hooks.json` entry's
  own `|| exit 1` or `|| exit 2` keeps its meaning and the run-tab guards
  still refuse; edit-check, which discards stderr, stays silent (ruled
  2026-12-30, in the review loop). That Claude Code shows a failed hook's
  stderr is unverified: design.md Storage says a hook's stderr reaches no
  one, while omp's `ele.ts` notifies a failed command's first stderr
  line. trim-live observes it, and where Claude Code does not show it the
  user rules how the line reaches the user
  - rejected: the line as the hook's context and exit 0, because the
    run-tab guards would let every call through while the binary is stale
- The handshake covers hook calls only. A hook is made to call a command,
  subcommand or flag only once a published release carries it, and the
  minimum rises to that release in the same change, so a plugin pushed
  ahead of its release never stops every released binary's hooks; a test
  holds the minimum at or below the version `.release-please-manifest.json`
  holds, since CI checks out no tags. A skill's own Bash `ele` carries no
  handshake variable, so each skill calling a command an older `ele` lacks
  names what that `ele` prints and stops (ruled 2026-12-30, in the review
  loop)
  - rejected: raising it at every release, because the plugin follows main
    and would sit ahead of the binary between push and release
  - rejected: widening the rule to skill calls, the start block printing
    the minimum, because each raise would wait for a release and the start
    block would gain a line, while the skill's own check already catches
    the older `ele`
- ele's launches stop tripping auto mode by passing `model` themselves:
  every skill that launches an ele agent puts `model` in the Agent call
  from the `model_<agent>` value the start block's "Config from ele" line
  prints, and `ele subagent-model` emits nothing for a launch whose model
  already equals the option's; the hook stays as the fallback for a launch
  that leaves it out (ruled 2026-12-30, at the convert)
  - A launch passes no model where the start block prints no value for its
    option. `/ele:review`'s Conventions and Spec readers pass
    `model_review_reader`'s value, `sonnet` where none is printed, and its
    Bugs reader names none and runs on the session's model, as design.md
    Hooks has it; for `ele:review-reader` the hook still rewrites a named
    model that differs from the option's, and leaves an unnamed one alone
  - rejected: the hook denying a launch with the model to pass, because
    the first try is still refused
  - rejected: dropping the hook and the `model_<agent>` options, because
    per-profile model choice would go
  - rejected: design.md Hooks' "A hook, not each skill passing the model,
    sets an agent's model", because a hook that rewrites the input after
    auto mode reviewed it gets the launch refused; the hook still sets the
    model where a skill leaves it out. A model passed from a start block
    printed before `ele config set` wins until the next start block, but
    for a review reader, whose named model the hook rewrites
- cuts, audit-merge and launch-auto-mode carry `after: 2027-01-07`, since
  each changes the subagent launches checkpoint-cost/cost-after counts
  until 2027-01-06 (ruled 2026-12-30, in the review loop)

## Actions

### Cuts and merges

Run `task check FORCE=1` and `task audit`. With `dist/ele` from
`task build`, `dist/ele --help`, `dist/ele ticket --help` and `ls
plugin/skills plugin/commands` show no `mine`, `ticket claims`,
`checkpoint-stats`, `ticket-audit` or `pr`; `dist/ele checkpoint stats`
still prints. Grep `plugin/`, `.github/`, `docs/`, `.documentation/specs/`,
`README.md` and `CONTRIBUTING.md` for the removed commands and for the
skill forms this plan's citation decision names: none is left but R4's
words, which the spec keeps.

- [ ] cuts: remove `ele mine` with internal/mining, internal/dto
      `MiningUnit`, `/ele:mine`, the `mining` backup part and lock, and the
      mining issue template; `ele ticket claims` with internal/ticket's
      claims and `/ele:ticket-claims`; and the `/ele:checkpoint-stats`
      command, keeping `ele checkpoint stats`
  - Rows go from `docs/commands.md`'s tables and usage block and
    `README.md`'s Skills at a glance; internal/transcript `eleSkills` drops
    mine; `omp/ele.test.ts` takes another command as its fixture; the
    `ele.ts` comment, the checkpoint skill's line and ticket-audit §3's
    `/ele:ticket-claims` sentence, in plan-audit's folder where audit-merge
    landed first, go; the spec citations are handled as this plan's
    citation decision says. An existing `<data>/mining/` is left in place,
    and `docs/data-and-privacy.md` says it is safe to delete
  - Pages: `.documentation/specs/design.md` Events, Mining, Names and
    Principles,
    `.documentation/specs/checkpoint-and-ticket-audit.md`,
    `.documentation/specs/checkpoint-cost.md`,
    `.documentation/specs/ele-direction.md`,
    `.documentation/specs/review.md`, `.documentation/specs/stop-check.md`,
    `CONTRIBUTING.md`, `README.md`, `docs/checkpoint-and-ticket-audit.md`,
    `docs/commands.md`, `docs/data-and-privacy.md`,
    `docs/improving-ele.md`, `docs/notes-and-recall.md`, `docs/review.md`,
    `plugin/skills/checkpoint/SKILL.md`,
    `plugin/skills/ticket-audit/SKILL.md`, or where audit-merge moved its
    §3
  - after: 2027-01-07
  - done when `task check FORCE=1` and `task audit` pass with none of the
    three commands in `dist/ele --help` or `dist/ele ticket --help`, no
    internal/mining/, no internal/dto `MiningUnit`, no `plugin/skills/mine/`
    or command file left, and a grep of `plugin/`, `.github/`, `docs/`,
    `.documentation/specs/`, `CONTRIBUTING.md` and `README.md`, ele-direction's
    R4 excepted, finding no `ele mine`, `/ele:mine`,
    `ele ticket claims`, `/ele:ticket-claims` or `/ele:checkpoint-stats`,
    `docs/data-and-privacy.md`'s line on deleting `<data>/mining/`
    excepted; `dist/ele checkpoint stats` still runs; and the user
    has reworded omp-support/async-results and omp-support's Requirement 2
    (D14)
- [ ] audit-merge: fold ticket-audit into plan-audit as one audit engine
      over plans or a tracker, and remove `/ele:ticket-audit`
  - plan-audit stops loading another skill's text and takes
    `references/TRACKERS.md`; it keeps its skill name and Drafts mode's
    `drafts … settled` argument form, which the audit gate keys on, and its
    brief naming `plan/reviewers/plan.md` for the settled rule; `ele ticket
    corpus` and `ele ticket ledger` stay, their rows naming
    `/ele:plan-audit` alone; cmd/ele `planNames` and internal/transcript
    `eleSkills` drop ticket-audit, while internal/index's ticket-audit
    mapping stays for transcripts recorded before the cut;
    `plugin/reference/explorer.md` names plan-audit's sections
  - Pages: `.documentation/specs/checkpoint-and-ticket-audit.md`,
    `.documentation/specs/checkpoint-cost.md`,
    `.documentation/specs/design.md`,
    `.documentation/specs/ele-direction.md`,
    `.documentation/specs/review.md`, `.documentation/specs/stop-check.md`,
    `.documentation/specs/super-agent.md`, `CONTRIBUTING.md`,
    `README.md`, `docs/checkpoint-and-ticket-audit.md`, `docs/commands.md`,
    `docs/data-and-privacy.md`, `docs/plans.md`, `docs/review.md`,
    `plugin/reference/explorer.md`
  - after: 2027-01-07
  - done when `task check FORCE=1` and `task audit` pass with no
    `plugin/skills/ticket-audit/`; plan-audit's folder holds
    `references/TRACKERS.md` and its SKILL.md a tracker mode naming
    `ele ticket corpus` and `ele ticket ledger record`, reading no file
    under `ticket-audit/`; and a grep of `plugin/`, `docs/`,
    `.documentation/specs/`, `README.md` and `CONTRIBUTING.md` finds no
    `/ele:ticket-audit`, `ele:ticket-audit` or `skills/ticket-audit` but
    R4's words
- [x] pr-merge: fold pr into write-report as a pull request format, its
      draft-only rule kept and its reading of `GLOSSARY.md` with it, and
      remove `/ele:pr`
  - `references/CREDITS.md`, its MIT notice kept and reworded off
    `/ele:pr`, and `reviewers/pr.md` move under write-report; the
    `pr-describe` eval moves to write-report; `plugin/agents/report-reviewer.md`
    stops naming `ele:pr`; internal/transcript `eleSkills` drops pr
  - Pages: `.documentation/specs/design.md`,
    `.documentation/specs/ele-direction.md`, `.documentation/specs/pr.md`,
    `.documentation/specs/report.md`, `.documentation/specs/stop-check.md`,
    `CONTRIBUTING.md`, `README.md`, `docs/commands.md`,
    `docs/data-and-privacy.md`, `docs/notes-and-recall.md`, `docs/pr.md`,
    `docs/reports.md`
  - done when `task check FORCE=1` and `task audit` pass with no
    `plugin/skills/pr/`; write-report's folder holds the pull request
    format reference with the draft-only rule, the credits and the
    reviewer; a grep of `plugin/`, `docs/`, `.documentation/specs/`,
    `README.md` and `CONTRIBUTING.md` finds no `/ele:pr`, `ele:pr` or
    `skills/pr/` but R4's words; the user has run
    `task eval` on the moved case, its result listed here, or declined;
    and the user has reworded rex-mode/rex-narrow-skills, rex-mode/rex-open
    and matt-pocock-port's lines where they name pr (D14)
  - as of 2026-12-31, premise check: every claim above held. The item also
    had to touch cmd/ele `draftNames` and its two `ele:pr` test rows,
    internal/config's `report_voice` description and its cmd/ele config
    test, `docs/commands.md`'s Used by the skills and hooks rows for
    `ele checkpoint base` and `check`, `README.md`'s typed-only sentence, and
    the links to `docs/pr.md` and the credits that `rumdl` checks. pr was
    model-invocable and write-report was not; the merge drops write-report's
    `disable-model-invocation`, its description asking for a run on a PR or
    MR body only and its SKILL.md stopping a model-started run for anything
    else, so the moved case's plain-words prompt still loads it
  - as of 2026-12-31: pr is folded into write-report as its pull request
    format, `references/pull-request.md` holding the draft-only rule and the
    `GLOSSARY.md` reading, with `references/CREDITS.md`, reworded off
    `/ele:pr`, and `reviewers/pr.md` moved beside it; `plugin/skills/pr/` is
    gone, the eval is `plugin/evals/write-report-pr`,
    `plugin/agents/report-reviewer.md` no longer names `ele:pr`, and
    internal/transcript `eleSkills`, cmd/ele `draftNames`, `report_voice`'s
    description and the pages follow; `task check FORCE=1` and `task audit`
    pass, and a grep of the item's paths finds only R4's words
  - as of 2026-12-31: by the user's ruling that write-report stays
    typed-only, PR and MR bodies included, its front matter carries
    `disable-model-invocation` again, its description, SKILL.md and
    `references/pull-request.md` ask for no model-started run, the
    `write-report-pr` eval prompts with `/ele:write-report pr` and has no
    `loads-write-report` grader, and `report.md`, `docs/reports.md` and
    `README.md` say it is typed-only; D14's rewords of rex-mode and
    matt-pocock-port are made; the CI gate is green
  - asserted in the pr-merge commit: bac5b8d and 041beb1 fold pr into write-report as its pull request format, typed-only, with the draft-only rule, the GLOSSARY.md reading, the credits and reviewers/pr.md under plugin/skills/write-report/, and plugin/skills/pr/ gone; the CI gate (audit, lint, lint-docs, test FORCE=1, test-omp, tidy-check, unused) is green over them; a grep of plugin/, docs/, .documentation/specs/, README.md and CONTRIBUTING.md finds only R4's words; task eval at 041beb1, run by the user on 2026-12-31, scored write-report-pr 1.00, 1 run, all 7 graders; D14's rex-mode and matt-pocock-port rewords landed in 041beb1, taken as the user's on the user's Commit answer to it

### Handshake and launches

Run `go test -count=1 ./cmd/ele/...` and `task test-omp`. Build `ele` with a
version below the plugin's minimum stamped in, run one `hooks.json` command
with it and the minimum variable set: the upgrade line shows on stderr and
the command exits 1; given an unknown subcommand with the variable set,
it prints the same line. Pipe an `ele:explorer` launch with `model` equal to
`model_explorer`, an `ele:review-reader` launch with `model` equal to
`model_review_reader`, and an `ele:review-reader` launch naming no model
into `dist/ele subagent-model`: each prints nothing.

- [ ] version-handshake: each `hooks.json` command and `ele.ts` pass the
      plugin's minimum `ele` version in an environment variable, and an
      `ele` below it prints one upgrade line and exits as this plan's
      handshake decision says
  - A build with no release tag, `devel` or a pseudo-version, `+dirty` or
    not, counts at or above the minimum, so a clone build never nags. The
    minimum rises as this plan's raising decision says; if
    harness-contracts' hook-protocol page exists, it names the variable
  - Pages: `.documentation/specs/design.md` Integration,
    `CONTRIBUTING.md` (when the minimum rises), `README.md`,
    `docs/commands.md`
  - done when `task check FORCE=1` and `task audit` pass with tests, each
    seen red, that a build below the minimum prints the upgrade line on
    stderr for a hook command, does none of its work and exits 1, and
    prints the same line given an unknown command, subcommand or flag, one
    at or above it runs the hook, a `devel`, a pseudo-version and a
    `+dirty` build run it, every `hooks.json` command and `ele.ts` carry
    the variable with one value, and that value is at or below the version
    `.release-please-manifest.json` holds; and the pages listed describe
    the handshake
- [ ] launch-auto-mode: every skill that launches an ele agent passes
      `model` in the Agent call as this plan's launch decision says, and
      `ele subagent-model` emits nothing for a launch whose model equals
      the option's, so auto mode reviews the input that runs
  - As of 2026-12-30 the launch sites are in 11 SKILL.md files:
    checkpoint, dev, diagnose, grill, plan, pr, research, review, spec,
    ticket-audit and write-report; dev, diagnose, grill, plan and
    ticket-audit point at `plugin/reference/launching.md`. After the
    merges, ticket-audit's launches are plan-audit's, its SKILL.md and
    `references/DRAFTS.md`, and pr's are write-report's
  - Pages: `plugin/reference/launching.md`, each launching skill's
    SKILL.md, `.documentation/specs/design.md` Integration,
    `CONTRIBUTING.md`, `docs/commands.md` (`ele subagent-model`),
    `docs/data-and-privacy.md` Models
  - blocked: audit-merge
  - after: 2027-01-07
  - done when `task check FORCE=1` and `task audit` pass with tests, each
    seen red, that `ele subagent-model` emits nothing for an `ele:explorer`
    and an `ele:review-reader` launch whose model equals its option's and
    for a review-reader launch naming none, and still sets the model for
    any other launch that names none; each launch site, where the merges
    moved it, or the `launching.md` section it points at, states the rule,
    `/ele:review`'s Bugs reader naming no model; and the pages listed
    describe it

### Trim, live

- [ ] trim-live: live sessions, with the clone's plugin and build installed
      by the user, show the merges, the handshake and the launches
  - blocked: cuts, version-handshake, launch-auto-mode
  - done when a live `/ele:plan-audit` over a GitLab or GitHub ticket map
    reads its corpus through `ele ticket corpus`, reports each method's
    findings, records through `ele ticket ledger record` and writes nothing
    to the tracker; a live `/ele:write-report` asked for a pull request body
    drafts it from the branch and prints the create command without running
    it; one Claude Code session, started by the user with a temporary
    directory holding a build stamped below the minimum ahead of `PATH`,
    shows whether a hook's upgrade line reaches the user, the user ruling
    where it does not, and nothing is installed; and in auto mode, with
    `model_explorer`, `model_checkpoint_reviewer` and `model_review_reader`
    set, an `ele:explorer`, a checkpoint reviewer and a review Conventions
    reader launch are each accepted on their first try at the configured
    model, and a review Bugs reader at the session's, or a refusal that
    persists with no hook change is shown to be Claude Code's and the user
    has ruled on it

### Docs read

- [ ] trim-docs-read: read this plan's pages, and `docs/commands.md` for
      every command the items changed, against a release carrying every
      item of this plan, and fix each page an item missed
  - blocked: trim-live
  - done when the release read and the pages read and fixed are listed here

### Close

- [ ] Fold each Decision through
      `/ele:plan-audit close .documentation/plans/trim.md`, then what this
      plan built and its out-of-scope lines as `Not doing:` into the spec,
      run `ele plan done .documentation/plans/trim.md`, and delete this
      plan

## Inbox

## Out of scope
