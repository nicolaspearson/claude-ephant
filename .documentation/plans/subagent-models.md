---
kind: plan
created: 2026-12-07
spec: .documentation/specs/design.md
---

# Subagent models

## Why

ele fixes each subagent's model in the plugin. The only override is Claude
Code's alias environment variables, which move every agent naming that alias,
the session's own alias with it, and every account sharing one settings file.
A user with a personal and a team account wants to choose the model per ele
subagent, per account, without editing the plugin: Fable for design and plan
review on one account, the plugin's models on the other.

## Requirements

1. A user chooses the model per ele subagent, per Claude Code account, without
   editing the plugin
2. Per account means per Claude Code profile, not per ele owner
3. Choosable: architect, plan reviewer, explorer, checkpoint reviewer, report
   reviewer, and review's conventions and spec reviewers, together. Launches
   that follow the session's model keep following it
4. With nothing set, every launch runs on the model it runs on today
5. Values are Claude Code's aliases (`sonnet`, `opus`, `haiku`, `fable`),
   never a full model ID

## Context

- As of 2026-12-07: each agent file under `plugin/agents/` names its model in
  front matter: `architect` and `plan-reviewer` `opus`; `checkpoint-reviewer`,
  `explorer` and `report-reviewer` `sonnet`; `review-reader` `inherit`
- As of 2026-12-07: the reviewer table in `plugin/skills/review/SKILL.md` is
  the only per-launch model instruction under `plugin/`: Bugs the session's,
  Conventions and Spec `sonnet`, all three launched as `ele:review-reader`.
  The plan skill's Designs section and the dev skill also name the
  architect's model, as "on opus for `ele:architect`", in a cost reason
- As of 2026-12-07: launches with no ele agent type run on the session's
  model: checkpoint's Bugs and small-mode reviewers and its `general-purpose`
  fallback, the mine classifiers, and the plan-audit and ticket-audit method
  runs
- As of 2026-12-07: the Agent tool's `model` parameter accepts `sonnet`,
  `opus`, `haiku` and `fable` only, and its description says it takes
  precedence over the agent definition's model
- As of 2026-12-07: internal/config resolves an option through `Value` as the
  owner's override, then the global value, then the default; `Config` holds
  `Global` and `Owners` and no profile, `owners` being a reserved key of
  `config.json`. Option kinds are `KindBoolean`, `KindFolder`, `KindInteger`
  and `KindPath`
- As of 2026-12-07: cmd/ele `offDefaults` lists each option off its default
  for the start block and `ele status`; `ele config set` refuses inside a
  Claude Code session, and refuses an `--owner` the owner map does not hold
- As of 2026-12-07: internal/profile `Current` names the session's profile
  from `CLAUDE_CONFIG_DIR`, `claude` when it is unset, and `Discover` lists
  the profiles ele has found; cmd/ele `noteProfile` calls `Current`. A profile
  is recorded on notes and events and scopes nothing
- As of 2026-12-07: over the 30 days before, sessions of one owner ran under
  two profiles, 57 under one and 29 under the other, counted from
  `ele events --kind skill`
- As of 2026-12-07: one user's two profiles share one `settings.json` and one
  plugins directory through symlinks, so neither a settings `env` block nor a
  plugin file differs per profile
- As of 2026-12-07: `plugin/hooks/hooks.json` has no PreToolUse entry; its
  Stop and UserPromptSubmit commands end `|| exit 1`
- As of 2026-12-07: a `tokens` event from `ele events` is named for the model
  and marks a subagent's message, and carries no agent type
- As of 2026-12-07: cmd/ele `TestCommandsDocHoldsEveryUsageLine` fails a
  command whose synopsis `docs/commands.md` lacks
- As of 2026-12-07: no lint, Go test or eval asserts an agent's model or the
  Models table in `docs/data-and-privacy.md`; that table has no row for
  `/ele:pr`, whose skill launches `ele:report-reviewer`
- As of 2026-12-07 (Claude Code 2.1.332): a PreToolUse hook returning
  `updatedInput` with `model` added, and no `permissionDecision`, sets the
  launch's model: an agent whose file names `sonnet`, in an Opus session, ran
  on Haiku when the hook set `haiku`
- As of 2026-12-07 (Claude Code 2.1.332): the hook's input names the tool
  `Agent`, and a plugin agent's `subagent_type` as `<plugin>:<agent>`; a
  launch naming no model carries no `model` key
- As of 2026-12-07 (Claude Code 2.1.332): a launch hook exiting 1 lets the
  launch go ahead on the agent file's model; one exiting 2 blocks it, its
  stderr returned as the tool's error
- As of 2026-12-07 (Claude Code 2.1.332): a session started with
  `CLAUDE_CONFIG_DIR` set carries it into both the hook's environment and the
  Bash tool's
- As of 2026-12-07 (Claude Code 2.1.332): a headless `/ele:review` launched
  its Conventions reviewer as `ele:review-reader` with `model` `sonnet` and its
  Bugs reviewer with no `model`; no Spec reviewer ran, as no spec was given
- As of 2026-12-07 (Claude Code 2.1.332): with
  `CLAUDE_CODE_SUBAGENT_MODEL=opus` and `CLAUDE_CODE_SUBAGENT_MODEL_FORCE=1`,
  a launch whose hook set `haiku` ran on Opus; with
  `CLAUDE_CODE_SUBAGENT_MODEL=opus` alone it ran on Haiku. `FORCE` with that
  variable overrides the hook

## Decisions

- The choice is stored in ele config under a new profile scope, one option per
  choosable subagent, each option varying by profile and not by owner. The
  user asked for per-account settings to be possible in future, and a later
  one reuses the scope
  - rejected: one option holding `<profile>:<agent>=<alias>` entries in a
    string, because changing one entry retypes them all
  - rejected: per-owner options, because one owner's sessions run under both
    profiles
  - rejected: environment variables set per account, because the alias
    variables move every agent on an alias and the two profiles share one
    settings file
  - rejected: the plugin's `userConfig`, which the spec says Claude Code
    stores per profile and exports to hook processes, because profiles sharing
    one `settings.json` share its values, and the fallback delivery reads
    options through the Bash tool, which it does not reach
- `ele config set --profile <name>` refuses a name that is no profile ele has
  found, as `--owner` refuses one the owner map does not hold, so a misspelt
  profile is never stored
- `--profile` takes only a name `Discover` lists, so a profile whose name
  another holds, which `Current` names by its path, reads the global value and
  cannot be set apart
  - rejected: also accepting the directory path, because the case is rare and
    a path key ties `config.json` to one machine's layout
- An entry stored on the other scope's axis, a profile option under `owners`
  or an owner option under the profile key, is never read, and `ele config
  list` names it among the ignored keys; `list` resolves each option on its
  own axis and takes `--owner` and `--profile` together, while `get`, `set`
  and `unset` refuse the other axis's flag
  - rejected: reading it as a broken file, because one misplaced entry would
    reset every option to its default
- config-profile-scope's tests swap the options table for one holding an
  option that varies by profile, since no shipped option does before
  model-options
  - rejected: building it with model-options as one change, because the scope
    stands on its own and the change would be twice the size
- A PreToolUse hook on subagent launches sets the model, so the choice applies
  whether or not the session follows a skill's sentence, and no skill is
  edited
  - rejected: each skill runs `ele config get` and passes the model on launch,
    because it is only as reliable as the session following the sentence. It
    is the fallback named in probe-launch-hook
- The hook returns no `permissionDecision`, so a launch is asked for or
  allowed exactly as today
- Each model option defaults to empty, meaning the agent file's model, so no
  default is written in two places and an unset option changes nothing
- For every ele agent but `review-reader`, the hook sets a model only on a
  launch naming none, so a model a session passes on purpose wins. No ele
  skill passes one to those agents
- One option, `model_review_reader`, covers review's Conventions and Spec
  reviewers. The hook tells them from the Bugs reviewer by the launch already
  naming a model, since all three launch as `ele:review-reader`
- The hook acts only on `ele:` agent types, so another plugin's launches are
  never changed. A `general-purpose` launch a skill falls back to where its
  ele agent type is not listed follows the session's model, as it does today:
  nothing in its input says which ele agent it stands in for

## Actions

- [x] probe-launch-hook: find, on the installed Claude Code, what a PreToolUse
      hook can do to an Agent launch
  - asserted in the probe-launch-hook commit: on Claude Code 2.1.332,
    headless sessions with a logging PreToolUse hook showed `updatedInput`
    setting a plugin agent's model with no `permissionDecision`, exit 1
    letting the launch through and exit 2 blocking it, `CLAUDE_CONFIG_DIR` in
    the hook's and Bash's environment, `/ele:review`'s Conventions launch
    carrying `model` `sonnet` and Bugs none, and `FORCE` with
    `CLAUDE_CODE_SUBAGENT_MODEL` overriding the hook where that variable alone
    did not; each a dated Context line, no fallback rewrite triggered
  - a throwaway session whose hook returns `updatedInput` with another `model`
    for an agent whose file names one; read the model the launch ran on
  - record, each with the Claude Code version: whether the launch ran on the
    hook's model with no `permissionDecision` returned; the tool's name in the
    hook's input; the form of a plugin agent's `subagent_type`; whether a
    Conventions launch of `/ele:review` carries a `model` in its input and a
    Bugs launch none; what a hook exiting 1, and one exiting 2, does to the
    launch; whether the hook's environment, and the Bash tool's, carries
    `CLAUDE_CONFIG_DIR` when the session started with it set; and whether
    `CLAUDE_CODE_SUBAGENT_MODEL_FORCE=1` overrides a model the hook set
  - done when each answer is a dated line in `## Context`, and, where the hook
    cannot set the model without a `permissionDecision` or its environment
    lacks `CLAUDE_CONFIG_DIR`, the delivery Decision and launch-hook are
    rewritten to the fallback; where the Bash tool's lacks it too, the plan
    stops for the user; where a Conventions launch carries no `model`, the
    `model_review_reader` Decision is put to the user; and where `FORCE`
    overrides the hook's model, model-options' and launch-hook's docs rows
    say so
  - as of 2026-12-07: premise check confirms the agent models in `## Context`
    (plugin/agents front matter), no PreToolUse entry in
    `plugin/hooks/hooks.json`, and the review skill's reviewer table naming
    Conventions and Spec `sonnet`, Bugs the session's. The skill states the
    model only as a table cell, never as "pass `model`", so whether a
    Conventions launch carries one rests on the probe
  - as of 2026-12-07: a `tokens` event takes its name from the message's model
    (internal/transcript `tokenEvent`), and its subagent mark comes from the
    transcript's `subagents/` path at index time (internal/index), not from
    the line
- [x] config-profile-scope: add a profile scope to ele config
  - asserted in the config-profile-scope commit: Go tests in cmd/ele and
    internal/config, each seen red under a mutation, over a test option
    varying by profile: its value read under that profile's
    `CLAUDE_CONFIG_DIR` and the global value under another's, `unset
    --profile` returning the global value, the start block's config line and
    `ele status`'s Config row naming it under that profile only, `--owner` on
    it, `--profile` on an option varying by owner, and an unfound `--profile`
    refused; `ele config --help` printed `--profile` on all four synopses;
    `task check FORCE=1` and `task audit` green
  - an option declares whether it varies by owner or by profile; a profile
    option resolves as the session's profile override, then global, then
    default, under a reserved `config.json` key beside `owners`
  - `ele config get`, `list`, `set` and `unset` take `--profile <name>`; `get`
    and `list` default to the session's profile
  - the start block and `ele status` list a profile option off its default
    for the session's profile
  - the spec's Configuration section drops "one value covers every profile"
    for the two scopes and reserves the new key, its Owners section says
    config may vary by profile beside "Owner, not profile, scopes isolation",
    and `docs/` says so in the same change, each flag checked against
    `ele config --help`
  - done when Go tests over an option varying by profile show its value read
    under that profile's `CLAUDE_CONFIG_DIR` and the global value under
    another's, `unset --profile` returning it to the global value, the start
    block's config line and `ele status`'s naming it under that profile and
    not under another, `--owner` on it refused, `--profile` on an option
    varying by owner refused, and `--profile` with an unfound name refused,
    and `ele config --help` lists `--profile`
  - as of 2026-12-08: premise check confirms the Context lines on
    internal/config (`Value(name, owner)`, `Config{Global, Owners}`, the four
    kinds), cmd/ele `offDefaults` (callers: the start block and `ele status`'s
    `configState`), the `CLAUDECODE` refusal of `set` and `unset`, and
    internal/profile `Current` and `Discover`. Nothing enforces `owners` as
    reserved beyond `Load` stripping it; a `profiles` key today reads as an
    unknown global option
  - as of 2026-12-08: `Value` has 12 production call sites, all in cmd/ele: 8
    in `config.go` and 4 outside it, and `describeSource` re-reads the global
    value through `Value(name, "")`
  - as of 2026-12-08: `Discover` lists a profile only when its directory holds
    `projects/`, and `Current` returns the full path, not a name, for a profile
    whose name another discovered profile holds
  - as of 2026-12-08: no option varies by profile until model-options, so this
    item's tests need an option it declares for them
  - as of 2026-12-08: by the user's ruling, also in this item: `ele config
    list` first names the owner and profile it reports on, and `ele status`'s
    Config row the profile once an option varies by profile, since a
    terminal's `CLAUDE_CONFIG_DIR` may not name the profile the user works in
- [x] model-options: add a fixed-choice option kind and the six model options
  - asserted in the commit carrying model-options and launch-hook, held by
    the user's ruling so the options ship with what applies them: Go tests in
    cmd/ele and internal/config, each seen red under a mutation: `ele config
    set --profile hyve model_architect fable` accepted, `get` printing
    `fable` under hyve and an empty line under claude; `""`, `Opus`, a full
    model ID and `gpt` refused naming the four aliases; a full ID written by
    hand reading every option as its default; `ele config list` showing all
    six; `task check FORCE=1` and `task audit` green
  - `model_architect`, `model_checkpoint_reviewer`, `model_explorer`,
    `model_plan_reviewer`, `model_report_reviewer` and `model_review_reader`,
    each varying by profile and taking `fable`, `haiku`, `opus` or `sonnet`,
    default empty; a value outside the four in `config.json` is a known
    option of the wrong kind, which the spec reads as all defaults
  - the spec's Options bullet, the Options table in
    `docs/data-and-privacy.md` and `README.md`'s options list gain the kind
    and the six options, each saying an alias the account cannot use fails
    that agent's launches and `ele config unset` reverts it, and that
    `CLAUDE_CODE_SUBAGENT_MODEL` with `CLAUDE_CODE_SUBAGENT_MODEL_FORCE=1`
    overrides it
  - done when `ele config set --profile <name> model_architect fable` is
    accepted and `ele config get model_architect` prints `fable` under that
    profile and nothing under another, a full model ID and an unknown alias
    are refused with the allowed values named, a full model ID written into
    `config.json` by hand reads as all defaults, and `ele config list` shows
    all six
  - as of 2026-12-08: premise check confirms `README.md`'s Options section is
    one bullet per option, the spec's Options bullet one clause per option
    with its kind, internal/config `decode` and `parse` switch on the kind,
    and a value `decode` refuses makes cmd/ele `loadConfig` read all defaults.
    No test asserts the whole option list. cmd/ele `help.go`'s command
    overview gave `config set` and `unset` with `--owner` only, missed by
    config-profile-scope and fixed in this item
- [x] launch-hook: apply the chosen model to each ele subagent launch
  - asserted in the commit carrying model-options and launch-hook: on Claude
    Code 2.1.332, headless sessions loading this plugin with an `ele` whose
    `subagent-model` was this tree's build: with `model_architect` `fable` for
    claude, an `ele:architect` launch under claude ran on claude-fable-5-2 and
    one under hyve on claude-opus-5-5, the hook printing nothing there; with
    `model_review_reader` `haiku`, one `/ele:review` in an Opus session ran its
    subagents on exactly claude-opus-5-5 and claude-haiku-5-5; with an `ele`
    lacking the command first on `PATH`, a launch went ahead on its own model.
    Each model was read from the transcripts' `message.model`, the field a
    `tokens` event copies, as ele indexes no headless session. Go tests,
    each seen red under a mutation, over the hook's Decisions and the six
    agent files each mapping to an option and back; `task check FORCE=1` and
    `task audit` green
  - as of 2026-12-08: review's reviewer table gives its Bugs reviewer "the
    session's" model; a session passing that as an explicit `model` would get
    `model_review_reader`'s alias. The live `/ele:review` run's Bugs launch
    named no model, and the user ruled to keep the Decision
  - an `ele` hook command on PreToolUse for subagent launches, in
    `plugin/hooks/hooks.json` ending `|| exit 1`: it returns the launch's
    input with `model` replaced where the Decisions say a launch changes, and
    prints nothing otherwise
  - its matcher is `Agent|Task`, the names internal/transcript reads for a
    launch
  - the Models section of `docs/data-and-privacy.md` names each option beside
    its row, says `CLAUDE_CODE_SUBAGENT_MODEL` with
    `CLAUDE_CODE_SUBAGENT_MODEL_FORCE=1` overrides every option, and gains the
    `/ele:pr` row; `docs/commands.md` gains the
    command's synopsis and hooks-table row; the spec's Integration section
    gains the hook, its Agents bullet calls each agent's model the default,
    and it and `CONTRIBUTING.md`'s Agent models say how a new agent joins
  - the plan and dev skills' "on opus for `ele:architect`" says the
    architect's configured model instead
  - a Go test fails an agent file under `plugin/agents/` that maps to no
    model option, and an option no agent file maps to
  - done when, each model read from the `tokens` events of a session making
    only that launch: with `model_architect` set to `fable` for one profile,
    an `ele:architect` launch under that profile runs on Fable and one under
    another profile on Opus; with `model_review_reader` set to an alias that is
    neither `sonnet` nor the session's model, one `/ele:review`'s subagent
    messages run on exactly two models, that alias and the session's; with no option set the hook prints nothing; with an `ele`
    lacking the command first on `PATH`, a launch goes ahead; and the Go test
    above passes over today's six agent files
- [ ] Fold each Decision through `/ele:plan-audit close .documentation/plans/subagent-models.md`, then what this plan built and its out-of-scope lines as `Not doing:` into the spec, run `ele plan done .documentation/plans/subagent-models.md`, and delete this plan

## Inbox

## Out of scope
