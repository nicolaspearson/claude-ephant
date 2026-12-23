---
kind: plan
created: 2026-12-15
spec: .documentation/specs/design.md
---

# Recipes and the start block, scoped to what a session needs

## Why

Every session carries every recipe's description, whatever repository it runs
in, and most recipes belong to one repository. Claude Code gives the skill
listing a fixed share of the context window, shared with plugin and claude.ai
skills, so other repositories' recipes push descriptions the current one needs
down to a bare name, and which ones lose out changes from session to session.
ele's own start block has the same shape of problem: past Claude Code's hook
output limit the model gets a 2KB preview of it, which happens in the projects
with the most handoffs, plans and reminders. This plan scopes recipes to their
repository and fits the start block to the limit in every project.

## Requirements

1. A session carries only the current repository's recipes and the general
   ones.
2. In a session of its repository, a tied recipe is listed with its
   description and runs as `/<name>`; a general one does so in every session.
3. Every recipe a session carries is listed with its whole description (none
   cut short or listed by name only).
4. ele's start block fits Claude Code's hook output limit in every project, so
   the model gets all of it, not a 2KB preview.

## Context

- As of 2026-12-15: recipes are user skills `/ele:recipe` writes once to
  `recipe_dir` (here `~/.agents/skills`) and links into each profile's
  `skills/<name>`, omp's agent folders included; with `recipe_dir` unset, its
  default, it writes a copy into each. The front matter holds only `name` and
  `description`, and nothing records which project a recipe came from. ele's
  Go code never reads or links user skills (plugin/skills/recipe/SKILL.md,
  Draft and Write)
- As of 2026-12-15: 59 skills in `~/.agents/skills`, 17,944 description
  characters; 40 (13,149 characters) tied to one of 10 repositories
  (claude-ephant 11, horizon 13, hyve-acquisition-gateway-api 8, evenkeel's
  website 2, and adops-tech-agent, adops-tech-docs, companion-ai,
  hyve-marketing-console, hyve-analytics-platform and hag-templates 1 each), 15
  general, 4 whose text reads general but whose use was in one
  project (billing-channel-funnel-drop, guard-replay, page-load-split,
  phone-width-check). Three set `disable-model-invocation`, and five carry
  front matter keys beyond `name` and `description` (claude-second-opinion,
  kafka, loki, metabase, rex), all five general. Some are managed by
  another tool (the `rex` stub `rex skill setup` writes, find-skills). Tied
  judged from each description and from the projects of past sessions that
  mention it, not from who wrote it
- As of 2026-12-15 (Claude Code 2.1.345, read from the binary's strings, not
  run): the skill listing gets `skillListingBudgetFraction` of the context
  window in characters, default 0.01, and each description at most
  `skillListingMaxDescChars`, default 1536; past the budget "descriptions are
  shortened to fit". A `skillOverrides` setting sets a skill to `name-only`,
  `user-invocable-only` or `off`, at user, project or local scope. How the
  listing picks which skills lose their description is not checked
- As of 2026-12-15: in a 1M-window session, `/context` showed Skills at 10k
  tokens with 21 user recipes, 13 claude.ai skills, 15 of 17 figma skills and 2
  mattpocock skills listed by name only; a second session cut a different set
  of recipes
- As of 2026-12-17: from the release carrying checkpoint-cost's
  session-reviewer, `/ele:checkpoint`'s bugs and small-mode reviewers launch as
  `ele:session-reviewer`, a typed agent without the Skill tool, in place of the
  general agent. In one of this repository's sessions an
  `ele:checkpoint-reviewer` transcript, also typed without the Skill tool, held
  no skill listing, where a general-agent reviewer's held about 36k
  characters. Subagent `skills` injection bytes should drop from then, so a
  baseline read across that release mixes the two
- As of 2026-12-17: from the release carrying checkpoint-cost's audit-agents,
  `/ele:ticket-audit`'s and `/ele:plan-audit`'s method subagents launch as
  `ele:explorer`, a typed agent without the Skill tool, in place of the
  untyped general agent, and run on every audit rather than only a split one
  or one after a compaction. Subagent `skills` injection bytes per audit
  method should drop from then, while the count of subagents per audit rises,
  so a baseline read across that release mixes the two
- As of 2026-12-15, not checked: whether Claude Code lists a skill whose only
  link is `<root>/.claude/skills/<name>` pointing outside the repository, from
  the root, a subdirectory or a linked worktree, and whether omp reads a
  repository's `.claude/skills`; skill-link-probe checks it
- As of 2026-12-15: cmd/ele `writeSessionStart` prints handoffs, plans, spec,
  run, reminders and due candidates before the notes, and only `writeNotes`
  takes the room left of `blockBudget` (9,500 UTF-16 units). Some of those
  sections have caps of their own: due candidates show 3 then a count
  (`candidateSection`), a lone plan's body `planBodyBudget` and each run's
  body `runBodyBudget` (2,000 bytes each); handoffs, the list of several
  plans, reminders and the number of runs have none, and a lone handoff is
  marked shown when printed (`handoffSection`). Inline start blocks measured
  8,546 to 9,441 characters in six sessions across five projects; in
  hyve-acquisition-gateway-api they reached 16,576 to 31,377 (up to 17
  handoffs at 15,433 characters, 15 plans, 8,399 of reminders), and Claude
  Code saved 101 start blocks in four days to a file and gave the model a 2KB
  preview, 100 of them in that project
- As of 2026-12-23: the mattpocock-skills plugin was removed from all three
  profiles, taking its 11 entries out of the skill listing, which moves this
  plan's baseline. A new session's listing in claude-ephant went from 142
  entries with 62 cut to 131 with 60 in the default profile, and from 140 with
  109 cut to 130 with 98 in `~/.claude-m`; in `~/.claude-hyve` it was 128
  with 80 cut, against 134 with 80 the day before in another project. The
  `skills` injection stayed between 29963 and 30110 bytes before and after,
  its characters just under 30000, the listing's share of the window in these
  sessions (not checked)

## Decisions

- A recipe tied to one repository keeps its file in `recipe_dir`, records its
  project as `metadata.project` in its front matter, merged into any
  `metadata` map already there, and is linked only at
  `<root>/.claude/skills/<name>` in the owning checkout, the path added to the
  clone's `info/exclude` (resolved through `git rev-parse --git-path`, since a
  worktree's `.git` is a file) and removed again on an unlink once no
  worktree of the clone still holds the link; a general recipe stays linked
  in every profile. A recipe is unlinked from the profiles only once its
  checkout link exists; one whose link cannot be made stays general, and the
  report says so. `/ele:recipe scope` reconciles a
  checkout against the records, so a reclone, a worktree or a renamed folder
  is mended by one typed run; nothing announces a checkout missing its links,
  a cost shown when the design was chosen. The link sits in the working tree
  although the spec keeps ele's data out of the repository because a recipe
  is the user's skill, not ele's store. Chosen as the smallest change: skill
  text and docs, no Go but the `recipe_dir` option's description, and
  `/<name>` and the Skill tool kept for every recipe. It overturns the spec's
  Recipes rulings that a recipe is the user's in every profile and is written
  to every profile, the reason for always asking Write or Skip narrowing to
  the sessions that carry it
  - rejected: recipes as ele data, listed by a second SessionStart hook,
    because it drops `/<name>` and the Skill tool, adds up to 9,500 characters
    to every session beside a start block that already overflows, and needs a
    new package, seven subcommands and a migration rewriting every description
  - rejected: ele writing Claude Code's `skillOverrides`, because it rests on a
    setting read only from the binary's strings and writes into Claude Code's
    settings files; whether omp reads them is not checked
  - rejected: raising `skillListingBudgetFraction` alone, because it scopes
    nothing and pays for every recipe in every session
- `metadata.project` holds ele's project name, the repository folder's
  basename that internal/index `Projects.Resolve` gives, a linked worktree
  mapped to its main repository, and notes and plans already key on; the
  skill reads it from the `Here` row `ele status` prints, never from the
  folder's own name; a renamed folder is re-recorded by `scope`, which finds the
  recipe still linked in the checkout, and two repositories sharing a basename
  share records. A recipe drafted in one repository whose steps belong to
  another records that other repository, named by the user where its steps
  name no path, and is linked nowhere until `scope` runs there, which the
  report says. A recipe ruled general records `metadata.project: general`,
  so `scope` neither asks about it again nor links it; `general` is never a
  project name, ele's being repository basenames
- Tying needs `recipe_dir` set and no profile whose `skills` is that folder
  itself: with it unset there is no file outside the checkout to link, and
  with a profile reading the folder whole every recipe there loads in every
  session. Otherwise the recipe is written general and the report names
  `ele config set recipe_dir`
- A skill in `recipe_dir` with front matter keys beyond `name`, `description`
  and `metadata`, or managed by another tool, is left alone and named, as is
  any existing `<root>/.claude/skills/<name>`
- skill-link-probe stops the plan for a new design round, before any recipe
  item is built, if Claude Code does not list the linked skill from the root
  or from a subdirectory, or lists it but `/<name>` does not run it; one
  listed by name only is recorded with whether the baseline already cut it,
  and does not stop the plan. A linked worktree with no link is expected, `scope`
  mending it. An omp miss is accepted: tied recipes are then absent from omp
  sessions, and docs/recipes.md says so. start-block-budget does not wait on
  the probe
- Requirement 3 is measured in 1M-window sessions, the window the user works
  in. A description length cap waits for the measurement after migration:
  scoping alone takes a repository's recipe descriptions from about 18k
  characters to 5k-9k, and recipe-desc-cap is built only if recipes are still
  listed by name only, its length the longest at which the measured listing
  fits the budget. Should a cap still leave recipes listed by name only, the
  recipe items stop for the user's ruling, since the budget is shared with
  skills ele does not control; start-block-budget does not wait
- The start block fits by one budget over every section, overturning the
  spec's rulings that reminders sit outside the notes budget (Reminders),
  that handoffs list in full (Session handoff), and that a plan's lines are
  uncut by the notes budget (Plans): what was dropped is no longer silent but
  a count and the command that lists it. The budget holds both copies, the
  model's `additionalContext` and the user's `systemMessage` with its ANSI
  codes, and the lines `sessionStart` writes before the block (the compaction
  line, the move notice, a failed background sync); as of 2026-12-15, not
  checked, whether Claude Code saves an oversized `systemMessage` to a file
  or measures each field apart. One cut serves both copies, so each lists the
  same entries. The lines telling the session what to do (ask before
  starting, ask which handoff, the reminders' and candidates' instructions, a
  coordinator's way back to `/ele:super-agent`), the candidate count line and
  the review nudge dated-candidates adds inside the reminders section are
  reserved first and never cut. Sections then keep their order and their own
  caps (a lone plan's body, each run's body, candidates' 3 and their count);
  each section first gets a floor, its first entry in its own order, so due
  reminders and the next plan item still show while handoffs pile up; then
  each takes what more it needs while room remains, the notes last, and a
  section
  that would pass the room prints what fits in its own order (handoffs and
  several plans newest first, reminders soonest due, candidates oldest
  first, runs as listed), then how many it left out and its listing command
  (`ele handoff list`, `ele plan list`, `ele reminder list`,
  `ele run status`, `ele context` for notes; the spec section, paths only, a
  count). A handoff body prints whole or not at all, and one left out is not
  marked shown
  - rejected: a fixed cap per section, because several full sections together
    can still pass the limit
  - rejected: cutting a handoff's body and keeping it pending, because the
    user writes a handoff to be read whole

## Actions

- [ ] skill-link-probe: whether Claude Code lists a skill linked into a
      repository's `.claude/skills` from outside the repository
  - done when a live session, its Claude Code version dated, shows whether a
    throwaway skill carrying a `metadata.project` key, its file in
    `recipe_dir` and its only link at `<root>/.claude/skills/<name>`, excluded
    through `info/exclude` as a built one will be, is listed with its
    description and runs when `/<name>` is typed, from the root, from a
    subdirectory and from a linked worktree, and whether omp lists it; with
    the link in place `git status --porcelain` is empty and claude-ephant's
    `task format` and `task check FORCE=1` leave the linked file untouched;
    the result is written under this item and the Context's not-checked line
    updated; the user pastes
    `/context` from a fresh 1M-window session in claude-ephant, horizon and
    hyve-acquisition-gateway-api, and the skills listed by name only and the
    `skills` injection bytes (`ele events --kind injection --name skills`) are
    dated here as the baseline; the throwaway skill is removed and its absence
    checked
  - a miss from the root or a subdirectory, or `/<name>` not running a listed
    skill, stops the plan for a new design round before recipe-scope-skill
    starts
- [ ] recipe-scope-skill: `/ele:recipe` writes a recipe tied to one repository
      into that repository only, and `/ele:recipe scope` reconciles a checkout
  - done when `/ele:recipe`'s Draft records `metadata.project` for a recipe
    whose steps name one repository's paths, task targets or services, its
    Write links such a recipe only at `<root>/.claude/skills/<name>` and adds
    the path to the clone's `info/exclude`, and a new `references/SCOPE.md`
    proposes each link, unlink, re-record and exclude line, in a table with
    one Apply/Skip question for the whole and one question per recipe whose
    tie is unclear, up to four a call: a link for a recipe recorded for this
    project, a record for an unrecorded recipe whose steps are tied to this
    repository, a re-record for one linked here but recorded for another
    project, a `general` record for one the user rules general, an unlink
    from the profiles for one recorded here, the removal
    of this checkout's link to a recipe now general, and `scope <name> here`
    or `scope <name> general` for one recipe; its table also counts the recipes recorded for each other project
    by name, so a record no checkout carries is seen; the Decisions' refusals
    and left-alone rules hold, one tied write, one refusal, one recipe
    recorded for another repository and linked nowhere, and one `scope` run
    from a linked worktree proposing its link seen in a real session; plugin/skills/recipe/SKILL.md, docs/recipes.md,
    docs/data-and-privacy.md, plugin/reference/harness.md, the `/ele:recipe`
    rows of docs/commands.md and README.md, the README's and internal/config's
    `recipe_dir` description and the design spec's Recipes section say so;
    and a `recipe-scope` eval case, run on the user's ask and seen red, has
    the reply propose the link for a recipe recorded for its project and none
    for another project's, the question itself checked in a real session
    since AskUserQuestion does not load in the eval sandbox
  - as of 2026-12-22: the asking rules live in `plugin/reference/asking.md`;
    the new SCOPE.md asks by that file and does not restate the cap
  - blocked: skill-link-probe
- [ ] recipe-migrate: every recipe tied to one repository is linked only there
  - done when `/ele:recipe scope` has run in each repository that owns a
    recipe, the four whose tie is unclear put to the user; the recipes
    recorded for each repository, by name and dated, are diffed against the
    Context's count for it, each difference explained, and no recipe left
    without a record, the general ones recorded `general`; each recorded recipe's link exists at its
    checkout's `.claude/skills/<name>`, listed and dated; no profile's
    `skills/` links a tied recipe, and each profile entry that is not a link
    into `recipe_dir` is listed and ruled, or none; and a fresh session in claude-ephant, horizon and
    hyve-acquisition-gateway-api, read from `/context` the user pastes, lists
    that repository's recipes and the general ones and none of another
    repository's, one tied recipe per repository running when `/<name>` is
    typed
  - blocked: recipe-scope-skill
- [ ] recipe-desc-measure: whether recipes are still listed by name only
      once scoped
  - done when the user pastes `/context` from a fresh 1M-window session in
    claude-ephant, horizon and hyve-acquisition-gateway-api, and the skills
    listed by name only, recipes and others apart, any recipe description
    shorter than its file's (or that `/context` cannot tell), the listing's
    total and the `skills` injection bytes are dated under this item beside
    skill-link-probe's baseline
  - blocked: recipe-migrate
- [ ] recipe-desc-cap: no recipe a session carries is cut short or listed by
      name only
  - done when recipe-desc-measure found none cut short or listed by name
    only, said here;
    or `/ele:recipe` and its audit enforce a description length cap, the
    design spec's Recipes section, docs/recipes.md, the recipe skill and its
    `references/AUDIT.md` saying so, the recipes over it are rewritten on the
    user's approval, and a re-measure as recipe-desc-measure's, dated here,
    finds no recipe cut short or listed by name only
  - a re-measure still finding recipes cut short or listed by name only stops
    the recipe
    items for the user's ruling
  - blocked: recipe-desc-measure
- [ ] start-block-budget: ele's start block fits Claude Code's hook output
      limit whatever its sections hold
  - done when a cmd/ele test, seen red, has `writeSessionStart` keep both the
    model's and the user's copy within `blockBudget` given 17 handoffs, 15
    plans, several live runs, spec lines, 8,400 characters of reminders, due
    candidates and open questions together, and again given one lone handoff
    larger than the room, each section keeping its floor, each section past
    the room printing what fits in
    its own order, how many it left out and its listing command, the reserved
    lines kept, no handoff body cut and none left out marked shown; a fresh
    session in hyve-acquisition-gateway-api on the built binary gets both
    copies inline, their sizes and each section's size dated here; and the
    design spec's SessionStart injection, Reminders, Session handoff and Plans
    sections and docs/handoffs-and-reminders.md describe the one budget
  - after: 2026-12-21
  - as of 2026-12-15: dated-candidates/review-nudge, rex-mode/rex-narrow-start
    and rex-mode/rex-ask-start also change the start block; whichever lands
    later fits the others' lines inside the budget
- [ ] Fold each Decision through
      `/ele:plan-audit close .documentation/plans/recipe-scope.md`, then what
      this plan built and its out-of-scope lines as `Not doing:` into the
      spec, run `ele plan done .documentation/plans/recipe-scope.md`, and
      delete this plan

## Inbox

## Out of scope
