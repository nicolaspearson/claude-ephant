---
kind: plan
created: 2026-12-19
spec: .documentation/specs/design.md
---

# Agent baselines

## Why

ArjanCodes/agent-baseline turns each rule a machine can check into a check:
a script that fails a skill's reference to a section that no longer exists,
one that fails a name in the architecture document the repository lacks, a
test that diffs a settings template against the script's defaults, and a
path gate on what an unattended agent may merge unseen. ele holds the same
kinds of claim in prose that nothing keeps true: `§N` references across its
skills, code citations in `docs/` and the specs, and the config options
documented in three places. Its super-agent auto-pilot also commits a change
to an agent's own rules or to CI with nobody looking. This plan moves each
into a check that runs in `task check`, and puts that one kind of change back
in front of the user. The gate's list holds only names that mean the same in
every repository; ele's own `plugin/` skills, agents and hooks stay off it,
since run tabs load the installed plugin, not the clone.

## Requirements

1. A `§N` check: every `§N` in Markdown under `plugin/`, and every `§N` in
   `.documentation/specs`, resolves to a `## N.` heading in the file it points
   at. A file whose `§N` are not its own carries a declaration line naming
   the target; a spec `§N` carries the name of its skill
2. A doc citation check over `docs/` and `.documentation/specs`: citations
   of this repository's code resolve: a repository path, `pkg.Ident`, a
   package beside an identifier, and `ele <cmd> [--flag]`; an identifier with
   no package beside it is not read. One to code not yet built passes only
   while recorded with a reason, and fails once it resolves. Config keys are
   not checked
3. A config-keys test: the README list, the `docs/data-and-privacy.md` table
   and `.documentation/specs/design.md`'s Options bullet hold exactly
   `config.Options`' names and defaults
4. An auto-pilot gate: `ele run commit` needs the user's yes for a change
   naming a path with a `.claude`, `.claude-plugin`, `.github` or `.husky`
   component, a file under `.gitlab/ci/` ending `.yml`, or a file named
   `.gitlab-ci.yml`, `.mcp.json`, `.pre-commit-config.yaml`, `AGENTS.md`,
   `CLAUDE.md`, `CLAUDE.local.md`, `GNUmakefile`, `Makefile`, `Taskfile.yml`,
   `Taskfile.yaml`, `Taskfile.<name>.yml` or `Taskfile.<name>.yaml`, at any
   depth and in any letter case

## Context

- As of 2026-12-19 (67de211): 186 `§N` tokens sit in 15 files of three
  skills, checkpoint, ticket-audit and plan-audit, and every one resolves;
  none sit in `plugin/reference`, `plugin/commands`, `plugin/agents`,
  `plugin/evals` or a `reviewers/` file. Nothing checks them: no `§` in any
  Go, YAML or shell file
- As of 2026-12-19: checkpoint's `references/*.md` resolve against its
  `SKILL.md`; five (CI, PLAN, PLAN-GATE, REGATE, RUN-TAB) say so in a "§
  numbers below are `SKILL.md`'s" sentence, which wraps in PLAN and RUN-TAB
  and follows other text on PLAN's and RUN-TAB's lines, and six (BRANCH, DELTA, GO-LINT,
  HEAD-EXPORT, LOG, OUTSIDE-GIT) do not. plan-audit has no numbered headings:
  its `§N` mean ticket-audit's, as its opening, naming
  `ticket-audit/SKILL.md`, and its "Ticket-audit's sections, for plans"
  heading say
- As of 2026-12-19 (67de211): the forms a `§` lint must read are bare `§N`,
  `§N's`, `§N to §M` (also split across lines), `§N to §M's`, `§N and §M`
  (also split across lines), `§N, §M`, `§N's and any §M`, a parenthesised
  `(§N)`, a `- §N` list prefix with or without a colon, a cross-skill
  "ticket-audit's §10" (also split across lines before its `§N`), "`SKILL.md`
  §7", and a named sub-part "(§1, The run)". Three headings contain `§`
  themselves (RUN-TAB's `## §7: …` and `## §9: …`, ticket-audit's
  `## Methods, §3 to §8`) and are not numbered headings.
  `.documentation/specs` uses `§` on 12 lines in 4 files
  (checkpoint-and-ticket-audit, checkpoint-cost, design, super-agent), with
  forms the skills do not use: an en-dash range `§3–§8`, a postfix target
  "§7 and §9 of the checkpoint's `SKILL.md`", "ticket-audit §2" with no
  possessive, and a pronoun "its Methods, §3 to §8". In
  checkpoint-and-ticket-audit, lines 9 and 10 name no skill, line 16 names
  only plan-audit though its numbers are ticket-audit's, line 35 names two
  skills, line 39 names only `references/RUN-TAB.md` and line 51 names none;
  design's line 198 names two skills in its `§` sentence, and its line 196's
  `§N is done when` sits in a code span
- As of 2026-12-19: `internal/skilllint` runs only as `go test`, against the
  real tree in `TestPluginSkills` and its siblings, so `task test` inside
  `task check` runs it and CI with it. `checkSkill` checks each skill alone
  and calls `checkLinks` per Markdown file, which skips fenced blocks; a
  cross-skill check needs a first pass collecting each skill's numbered
  headings, and `TestPluginSkills` passes only `plugin/skills` to `Check`, so
  the spec lines need a second entry point. CONTRIBUTING.md lists every
  skill-lint rule, and its Checks section describes the skill lint and the
  help check
- As of 2026-12-19: `task lint-docs` is two inline greps in `Taskfile.yml`,
  one rejecting a `.go` or `.html` line number and one a note id. Two Go
  checks read doc citations: `cmd/ele` `TestCommandsDocHoldsEveryUsageLine`
  fails an `ele` line in `docs/commands.md`'s fenced blocks that is not in
  `usage`, and `internal/skilllint` `CheckDocs` fails a `/ele:<name>` row in
  `docs/commands.md` or the README naming no present skill. Nothing checks a
  code citation in prose, or a fenced `ele` line in the 9 other docs that
  hold 39 of them
- As of 2026-12-19: about 6,600 backticked spans sit in the 24 Markdown files
  under `docs/` and `.documentation/specs`, most of them config keys, runtime
  file names, Claude Code fields, env vars or other repositories' names, so a
  check reads only the forms that cite this repository's code: a repository
  path, `pkg.Ident` with an internal package, a package span beside an
  identifier span (adjacent, comma, possessive or the package unquoted), and
  `ele <cmd> [<sub>...] [--flag]`. 13 spans there wrap to the next line, three
  of them `ele` citations. About 30 `ele` citations name a three-word command
  path (`ele run hook prompt`, `ele ticket ledger record`); `--help`, `-h`,
  `--version` and `-v` appear in no synopsis, and `ele <command> --help`
  holds a placeholder. 33 spans cite a command group alone (`ele owner`,
  `ele run`), 12 alternate subcommands with `|` (`ele flag good|bad`), and one
  holds a bare `--` before prose (`ele run hold <commit> -- -rc1 …`)
- As of 2026-12-19, citations in `docs/` and specs that resolve to nothing,
  found by hand; the check gives the full list: `ele owner project` in
  `.documentation/specs/design.md` (the command is `ele owner add-project`);
  and spans shaped like citations that cite nothing here: file names
  (`config.json`, `checkpoint.txt`), illustrative examples (`store.Save` in
  specs/review.md), ADR directories in users' repositories (`docs/adr` in
  docs/plans.md), quoted messages, and `ele help <command>`, dispatched in
  `run` but absent from `usage`. The other stale names found
  (`duringCondition`, `parseSince`, `quotedHeredoc`, `removeStaleStopState`,
  `cycle` for `Cycle`) sit in plans, out of the check's scope
- As of 2026-12-20: `ele checkpoint commits`, cited in
  `.documentation/specs/checkpoint-cost.md`, resolves: a `cmd/ele` `usage`
  line since b0b7c16
- As of 2026-12-19: `cmd/ele` `usage` is the synopsis source and `synopses`
  in `cmd/ele` filters it per command; both are in package `main`, so a check
  of `ele` citations is a test in `cmd/ele`
- As of 2026-12-19: `internal/config` `Options` holds 21 keys. The README
  list and the `docs/data-and-privacy.md` Options table each hold all 21 with
  defaults equal to `Option.Default`; no test compares them. The
  `auto_note_writes` row in `docs/data-and-privacy.md` leaves out "a decision
  superseding one", which the code's Description and the README hold. The
  README writes booleans as on/off, an empty string as "empty", and groups the
  seven `model_` keys in one bullet; the table writes `true`/`false`. Open
  items in rex-mode and matt-pocock-port add `narrow_output` and
  `model_researcher`, each to both docs
- As of 2026-12-19: every commit gate is in `cmd/ele` `commitRun`; under
  auto-pilot a commit needs the user's picker yes only when it ticks nothing
  or its tab asked (`askedCommit`). No path, deletion or size rule exists;
  `.documentation/specs/super-agent.md` says the tab's judgement "cannot catch
  a tab that misjudges and never asks". `cmd/ele/help.go`'s `run commit`
  purpose lists every refusal in order. When an auto-pilot tab asks is also
  stated in `docs/checkpoint-and-ticket-audit.md`, `docs/plans.md`,
  `.documentation/specs/checkpoint-and-ticket-audit.md`'s Checkpoint section
  Plans bullet, and `.documentation/specs/super-agent.md`'s Tabs and the git
  gate, its Auto-pilot opening and its "What auto-pilot may answer"

## Decisions

- A skill file whose `§N` resolve against another file carries the sentence
  "§ numbers below are `<skill>/SKILL.md`'s", naming the target from
  `plugin/skills`, and the lint reads it even where it wraps or follows other
  text on its line, and fails one naming no existing `<skill>/SKILL.md`. A
  `§N` (or a range or list of them) with a skill name attached to it, in one
  of the shapes `<skill>'s §N`, `<skill> §N` or `§N … of the <skill>'s
  SKILL.md`, any letter case, resolves against that skill; a skill name
  elsewhere on the line is no target; otherwise against the declaration;
  otherwise against its file's own numbered headings. A spec `§N` with no
  skill name attached fails: specs carry no declaration and no numbered
  headings, so the lines naming none are reworded to name theirs. The lint
  reads all Markdown under `plugin/`, so `§` text moved out of a skill stays
  checked. A `§` in a fenced block or a code span is not read. Reason: five
  checkpoint references already carry such a sentence, so the rule is visible
  in the prose the reader has open; the five are reworded to the fixed form
  - rejected: an inline target on every cross-file reference ("ticket-audit's
    §3"), because it adds words to about 100 references for a fact one line per
    file states
  - rejected: the rule hardcoded in Go (references point at their own
    `SKILL.md`, plan-audit at ticket-audit), because it hides from the skill's
    reader where a number points
- The citation check covers `docs/` and `.documentation/specs` only. Reason:
  they describe the current design, per CLAUDE.md; a ticked plan item records
  the code as it was when built, and an unticked one and a research note name
  code still to write
- An unbuilt citation passes through an allow-list in the test, each entry
  with its reason, and a listed citation that resolves fails the test. Reason:
  the list empties itself as the code lands; a prose marker would read as
  current after the build. A listed citation no document holds any more also
  fails, so the list cannot keep a dead entry. `internal/doclint` reads prose
  only. The `cmd/ele` test reads `ele` citations in prose, and fenced lines
  starting `ele` after any indentation in every doc in scope but
  `docs/commands.md`, whose fences `TestCommandsDocHoldsEveryUsageLine`
  holds. It matches each against the longest command path in `usage`, so a
  later word is a positional argument; a command group alone passes only with
  nothing after it; an alternation `a|b` is expanded into each path; flags
  after a bare `--` are not read; `--help` and `-h` pass on any path,
  `--version` and `-v` only with no command path; a `<placeholder>` word is
  skipped; `ele help` is accepted as a top-level command; a fenced line is
  read up to the first `#` after a space. Reason for the last: fenced `ele`
  lines carry shell comments, and a `--word` in one would read as a flag; no
  `usage` line holds a `#` after a space (ruled 2026-12-20)
- A span shaped like a citation that cites nothing here is excluded by form
  where a rule names it: an identifier must be exported or declared, a span
  ending in a known file extension is a file name, and a span holding `: <`
  is a quoted message. The rest go on a second list in each test, "not this
  repository's", one reason per entry, which also fails an entry no document
  holds. Reason: one allow-list holding both unbuilt code and other
  repositories' names would never empty, so it could not flag what got
  built
- The citation check reads code citations only, never config keys. Reason: a
  snake_case span is as often a Claude Code hook field (`session_id`,
  `transcript_path`) as an ele key, and the config-docs test covers the keys
  in the README list, the data-and-privacy table and design.md's Options
  bullet
- The config-docs test asserts names and defaults, not descriptions. Reason:
  the docs' prose explains more than `Option.Description`; one wording drift
  is fixed by hand
- The auto-pilot gate is a fixed, case-insensitive path rule at any depth,
  Requirement 4's list, held in one regexp beside `conventionalSubject` in
  `cmd/ele`, and checked as a case of `commitRun`'s mode switch after the
  manual-mode refusal, so it runs under auto-pilot only, and before
  `askedCommit`. Its refusal names the paths and ends with the shared "no
  picker answer in a coordinator's transcript says Commit to <item> since …"
  tail, so RUN-TAB's "No yes found" branch re-asks the commit question
  unchanged. RUN-TAB has a tab whose change names a control path put its
  commit question up before writing the tick, as it does for a tick resting
  on the user's evidence, so a Hold leaves no tick written; the refusal is
  the backstop for a tab that does not. A picker yes on a control path is
  not the rubber-stamping super-agent's Requirement 10 removes, as with the
  existing ask for a commit that ticks nothing. `gitRuleWording` in `cmd/ele`, the Git rule users copy
  into their own rules files, `help.go`'s overview line and the `run_commits`
  description ("on the user's yes or under auto-pilot") in `config.Options`,
  the README and `docs/data-and-privacy.md` stay as they are: the
  gate only makes `ele run commit` stricter than they say. Reason: the super-agent spec's Auto-pilot
  section has auto-pilot "held by `ele`, not by the coordinator's judgement",
  and a fixed list adds no option to document and test and is easy to reverse
  - rejected: an `ele-review` git attribute read with `git check-attr
    --cached`, with built-in tables, a deletion rule and an `ele run review`
    read command, because the marks sit outside the spec the user grants
    auto-pilot against and can change mid-run, a tab can lift them through
    `.git/info/attributes`, renames trip its deletion rule, and a committed
    `.gitattributes` carries an ele-only line into a shared file
  - rejected: a changed-line cap, because it needs a number to argue over or a
    config option, and a line count that handles untracked files, lockfiles
    and tests; the checkpoint has already reviewed every byte
  - rejected: any deleted path tripping the gate, because a rename is a
    deletion and an add, so every rename item would stop for the user
  - rejected: a config option holding the list, because each option is one
    more key to document, default and test, and a tab could not be shown the
    list it is held to without reading the user's config
  - rejected: a list in RUN-TAB for the tab to judge, because the gap is a tab
    that misjudges and never asks

## Actions

- [x] section-refs: a `skilllint` rule that fails a `§N` resolving to no `## N.`
  heading in its target file, over all Markdown under `plugin/` and, through
  a second entry point beside `Check`, the `§` lines in
  `.documentation/specs`; the fixed declaration sentence in BRANCH, DELTA,
  GO-LINT, HEAD-EXPORT, LOG and OUTSIDE-GIT under
  `plugin/skills/checkpoint/references`, in plan-audit's `SKILL.md` and
  `references/DRAFTS.md` naming `ticket-audit/SKILL.md`, and the five
  existing sentences reworded to it; the spec `§` lines naming no skill
  (checkpoint-and-ticket-audit's lines 9, 10, 16, 35, 39 and 51,
  checkpoint-cost's 93 and design's 198, as of 2026-12-19) reworded to name
  theirs, design's 198 naming ticket-audit's; the new rule in
  CONTRIBUTING.md's skill-lint list
  - done when the real-tree tests pass; a table test covers each form the
    Context lists, the spec forms included, a wrapped declaration, a heading
    containing `§`, and a `§` in a fence or code span left unread;
    renumbering one checkpoint heading in a scratch copy makes the real-tree
    test fail naming the references it strands; removing one reference's
    declaration fails naming the file, a declaration naming no existing
    `<skill>/SKILL.md` fails, and a line naming another skill away from its
    `§N` resolves by the declaration or its own headings, a spec `§N` with no
    skill name attached fails, and a `§N` in a Markdown file under
    `plugin/reference` is read; and CONTRIBUTING.md's skill-lint list states
    the rule
  - as of 2026-12-19, premise check at 67de211: 186 `§N` tokens in the same
    15 files, every one resolving (1c71ec7, b0b7c16 and df833bb dropped
    three); the six references still carry no declaration and the five
    sentences read as Context says; no `§` in a fence anywhere, and the one
    in a code span is design's line 196, not 198
  - as of 2026-12-19: spec `§` lines are 12, not 11; besides lines 9, 10,
    16 and 39, these attach no skill under the Decision's shapes and so need
    rewording: checkpoint-and-ticket-audit line 35 ("Checkpoint's SKILL.md"
    before the `§2`), line 51 ("§8's fingerprint compare", added by
    1c71ec7), checkpoint-cost line 93 ("its Methods, §3 to §8") and design
    line 198 ("plan-audit's methods, §3 to §8": a word between skill and
    `§`, and plan-audit has no numbered headings)
  - as of 2026-12-19, skill forms Context does not list: `§3 and / §6`
    split across lines (ticket-audit `SKILL.md`), `ticket-audit / §1` split
    (plan-audit `SKILL.md`), `§3 to §8's methods`, a parenthesised `(§2)`,
    a list prefix with no colon (`- §3 runs`), and `§6's and any §8`
  - as of 2026-12-19: `internal/skilllint` `TestPluginSkills` passes only
    `plugin/skills` to `Check`, so reading `plugin/reference` needs an entry
    point taking the plugin root, as `CheckCollisions` and `CheckDocs` do;
    `plugin/evals` holds 156 Markdown files and no `§`. `checkLinks` skips
    fences but not code spans. plan-audit `SKILL.md`'s opening also names
    `ticket-audit/SKILL.md` as the sections it follows, not only its
    "Ticket-audit's sections, for plans" heading
  - asserted in the section-refs commit: `internal/skilllint`
    `TestPluginSections` and `TestSpecSections` pass on the real tree, having
    failed on every undeclared reference and the 8 spec lines before the
    declarations and rewords; a scratch copy with checkpoint's `## 7.`
    renumbered fails both, naming the 13 references it strands, in its
    `SKILL.md`, PLAN, RUN-TAB and super-agent's spec; the table tests cover
    every Context form, attachment before and after a `§N` bounded by a blank
    line or heading, and a code span wrapped but not across a blank line, each
    behaviour seen red under mutation; `task check FORCE=1` and `task audit`
    green on the final tree
- [x] control-path-gate: the fixed control-path refusal under auto-pilot in
  `cmd/ele` `commitRun`, as Decisions has it, with a subtest in
  `TestRunCommitMakesOneCommitOfTheNamedPaths` and a table test of the
  regexp; `cmd/ele/help.go`'s `run commit` purpose, `docs/commands.md`,
  `.documentation/specs/super-agent.md`'s commit rules with the rejected
  options, its Tabs and the git gate, its Auto-pilot opening and its "What
  auto-pilot may answer", `docs/super-agent.md`,
  `docs/checkpoint-and-ticket-audit.md`, `docs/plans.md`,
  `.documentation/specs/checkpoint-and-ticket-audit.md`'s Checkpoint section
  Plans bullet, `plugin/skills/checkpoint/references/RUN-TAB.md` and
  `plugin/skills/super-agent/SKILL.md` saying when a tab asks, RUN-TAB having
  a tab ask before writing the tick for a control-path change; the commit
  Decision in `.documentation/plans/super-agent.md` ("under auto-pilot on its
  own") reworded to carry the control-path exception, so that plan's fold
  carries it
  - next: super-agent/two-repo-run's rerun meets the new refusal on any item
    whose change names a control path; its done-when counts typed prompts and
    typed commits, which a picker yes breaks neither of
  - as of 2026-12-20, premise check at af2199b: Context and Decision hold.
    `commitRun`'s second switch runs `saidCommit`, the `noTick` ask, the
    manual-mode refusal, then `askedCommit`, so the new case goes between the
    last two and a picker yes passes it through `saidCommit` with no new
    code; the shared tail ends the `noTick`, manual-mode and `askedCommit`
    refusals. Match the regexp over the `planPath`-normalised paths, not the
    raw arguments (`../CLAUDE.md` from a subdirectory); a rename names both
    paths and a deletion is a named path, so both reach it. No control-path,
    deletion or size rule exists anywhere
  - as of 2026-12-20: `commitTab` pre-writes a picker yes and asks q1 at the
    report's instant, so the ordinary auto-pilot subtest appends a later
    report and the manual-mode subtest empties the transcript; `CLAUDE.md`
    must be frozen and recorded by the checkpoint too. No test compares
    help.go's `run commit` purpose with `docs/commands.md`'s list, so their
    order is checked by hand
  - as of 2026-12-20, existing drift: help.go's purpose and
    `docs/commands.md` list the manual-mode refusal before `noTick`, the code
    the reverse; docs/super-agent.md "Questions, commits and your yes" says a
    commit ticking nothing needs a yes only with auto-pilot on, and its
    "Auto-pilot", and docs/plans.md, leave ticks-nothing out; the spec's
    checkpoint Plans sub-bullet names no exception at all
  - as of 2026-12-20: super-agent spec's "The commit" rules are numbered 1
    to 7 and rule 7 is `askedCommit`; a rule before it renumbers it, cited
    nowhere outside the spec. RUN-TAB's "No yes found" lists when the
    refusal comes under auto-pilot and needs the control-path case. This
    repository's own `CLAUDE.md`, `Taskfile*.yml`, `.github/`, `.claude/`
    and both `.claude-plugin/` are control paths once it lands
  - as of 2026-12-20, ruled by the user: the drift above is fixed in the
    same sentences as the control-path case
  - asserted in the control-path-gate commit: `cmd/ele`
    `TestControlPathMatchesAnAgentsOrCIsOwnConfiguration` matches each
    Requirement 4 name, `plugin/x/.claude/settings.json`, `claude.md` and
    `Taskfile.tools.yml` and none of `CLAUDE.md.bak`, `.github-old/x`,
    `.claudex/x`, `Taskfile.yml.orig`; at `ele run commit`'s exit code,
    stderr, ledger and HEAD, `TestRunCommitMakesOneCommitOfTheNamedPaths`'
    control-path subtest, run from a subdirectory with `../CLAUDE.md` and
    `../Makefile` named after `../endpoint.go`, refuses under auto-pilot
    naming only `CLAUDE.md, Makefile`, then commits on a picker yes; the
    existing unasked auto-pilot subtest still commits; `TestRunCommitRefuses`
    keeps the manual-mode refusal for `CLAUDE.md`; each new or changed test
    went red under mutation (case removed, `(?i)` dropped, file-name anchor
    dropped, path filter widened, first path only, raw arguments, manual case
    skipped); help.go and `docs/commands.md` list the refusal in code order;
    every document the item names states when a tab asks; super-agent's
    commit Decision names the exception; `task check FORCE=1` and
    `task audit` green on the final tree
  - done when the table test matches each name Requirement 4 lists, one
    nested (`plugin/x/.claude/settings.json`), one in another letter case
    (`claude.md`) and `Taskfile.tools.yml`, and matches none of
    `CLAUDE.md.bak`, `.github-old/x`, `.claudex/x` and `Taskfile.yml.orig`;
    under auto-pilot, a commit naming `CLAUDE.md` exits 1 with the refusal
    naming it and leaves HEAD unchanged, then commits on a picker yes; an
    ordinary auto-pilot commit still commits unasked; a manual-mode commit
    naming `CLAUDE.md` keeps its manual-mode refusal; deleting the new case
    turns the subtest red; the control-path refusal sits at the same place in
    `ele run commit --help`'s list of refusals and in `docs/commands.md`'s;
    each document the item names states when a tab asks; and super-agent's
    commit Decision names the exception
- [x] doc-citations: a new `internal/doclint` package, with a real-tree test,
  that resolves each path, `pkg.Ident` and package-plus-identifier citation
  in the prose of `docs/` and `.documentation/specs` against the repository,
  joining wrapped spans; a test in `cmd/ele` beside
  `TestCommandsDocHoldsEveryUsageLine` that checks each `ele` citation there,
  in prose and in fenced blocks, against `usage`, as Decisions has it; in
  each test the forms Decisions excludes left unread, an allow-list for code
  not yet built and a list of names not this repository's, one reason per
  entry, the first failing a listed citation that resolves and both failing
  one no document holds, the failure naming the entry to drop; the stale
  citations it finds fixed, `ele owner project` in
  `.documentation/specs/design.md` among them, and one whose fix needs a
  ruling on whether the doc or the code is wrong put to the user before the
  tick, as a question with no recommended option so auto-pilot cannot answer
  it; CONTRIBUTING.md's Checks and CLAUDE.md's Docs line naming the new
  check
  - as of 2026-12-20: control-path-gate is ticked, so its `CLAUDE.md` edit
    commits under the gate where a run works it with the rebuilt `ele`
  - as of 2026-12-20, premise check at 875f2ea: `ele checkpoint commits` is
    built, a `cmd/ele` `usage` line since b0b7c16, and
    checkpoint-cost/commits-command is ticked, so its allow-list entry would
    fail on arrival; `ele owner project` in `.documentation/specs/design.md`
    still resolves to nothing (`usage` has `ele owner add-project`); no
    existing check resolves paths or `pkg.Ident` (`task lint-docs` greps line
    numbers and note ids, `internal/skilllint` checks `/ele:` rows and `§N`);
    `task test` runs `go test ./...`, so a new package needs no Taskfile
    change; `TestCommandsDocHoldsEveryUsageLine` reads only unindented fences
    and lines of `docs/commands.md`; `usage` holds no `a|b` command words, so
    `ele flag good|bad` expands to its `flag good` and `flag bad` lines
  - as of 2026-12-20: fenced `ele` lines in docs/plans.md,
    docs/data-and-privacy.md and docs/handoffs-and-reminders.md carry a
    trailing `# comment`, which Decisions now cuts at the first `#` after a
    space; prose sentences starting "ele" (docs/improving-ele.md,
    docs/notes-and-recall.md) are not fenced lines
  - done when both tests pass on the tree; before its fix, the `cmd/ele` test
    fails naming `ele owner project` in `.documentation/specs/design.md`; in a
    scratch copy, an unknown flag on a real command, a renamed third word of a
    three-word command path, a group followed by an unknown word, a removed
    alternative in `a|b`, a stale indented fenced `ele` line outside
    `docs/commands.md`, a path citation to a missing file and a renamed cited
    identifier each fail their test naming the doc and the citation, while
    `config.json`, a quoted `ele could not …: <err>` and an unexported name
    declared nowhere pass unread; each allow-list fails a resolving entry and
    each list an entry no document holds; each
    test asserts a non-zero count of citations read per form; the tick line
    gives the count of citations fixed; and CONTRIBUTING.md's Checks and
    CLAUDE.md state the check
  - asserted in the doc-citations commit: on the tree, `internal/doclint`
    `TestDocsCiteCodeThatExists` and `cmd/ele` `TestDocsCiteOnlyUsage` pass
    under `task check FORCE=1`, each asserting a non-zero count per form
    read; before its fix the `cmd/ele` test failed naming `ele owner project`
    in `.documentation/specs/design.md`; 1 citation fixed, to
    `ele owner add-project`, and none needed a doc-or-code ruling; the
    done-when's scratch-copy cases are fixture tables (`TestCode`,
    `TestCheck`, `TestParse`, `TestUsageCitations`) run through the same
    reader and list code, each going red under mutation, and dropping one
    entry from either test's foreign list turns that real-tree test red
- [x] config-docs: a test in `internal/config` asserting that the README's
  options list, the `docs/data-and-privacy.md` Options table and
  `.documentation/specs/design.md`'s Options bullet each hold exactly
  `config.Options`' names, each with its `Default`, reading the README's
  on/off, its "empty" and its grouped `model_` bullet of whatever size, and
  design.md's `- Options:` bullet, its keys being the code spans that lead a
  clause ending "default <value>", alone or in a grouped list, and fixing no
  count of keys; the `auto_note_writes` row's wording brought in line with the
  README; CONTRIBUTING.md's Checks naming the test
  - as of 2026-12-21 (0b92ddc): `config.Options` holds 21 keys, 7 of them
    `model_`; `run_tab_model` is not one of the seven; each `Default` is a Go
    bool, the int 150000 or `""`; all three docs name all 21 with matching
    defaults; no test compares any of them with `Options`
  - as of 2026-12-21: design.md's `- Options:` bullet uses "`<key>`, <kind>,
    default <value>" for 12 keys only; `edit_checks` ("list, set per owner
    only, default empty"), the seven `model_` keys (one grouped clause, "each
    a choice varying by profile, default empty") and `run_tab_model` ("a
    choice of the same aliases varying by profile, default empty") take other
    shapes; its other code spans, among them `format`, `opus`, `ele run
    commit` and `model_`, name no key, bar `model_review_reader` named again
    inside the `model_` clause, and keys also appear outside it
  - as of 2026-12-21: the README writes the integer default bare (`150000`)
    and wraps the grouped `model_` bullet's keys over three lines; the table
    writes defaults as `` `true` ``, `` `false` ``, `` `150000` `` code spans
    and a bare `empty`; its `auto_note_writes` row leaves out "a decision
    superseding one", which the README and the `Option.Description` hold
  - as of 2026-12-21: real-tree tests read from `filepath.Join("..", "..")`
    (`internal/doclint` `TestDocsCiteCodeThatExists`); CONTRIBUTING.md's
    Checks names a test as "`<package>`'s `TestName`"
  - done when the test passes; dropping one key from any of the three docs,
    adding one for a key `Options` lacks, or changing one documented default
    fails it naming the key and the doc; and CONTRIBUTING.md's Checks states
    it
  - asserted in the config-docs commit: `internal/config`
    `TestDocsHoldEveryOption` reads the README's Options list, the
    `docs/data-and-privacy.md` Options table and design.md's `- Options:`
    bullet and passes under `task check FORCE=1` and `task audit` on the
    final tree; through `ele mutate` on the tree, dropping `reminders` from
    the README, changing `compact_hint_at`'s default in the table and adding
    `narrow_output` to design.md each fail it naming the key and the doc; in
    scratch copies before the review fixes, which changed only the readers'
    failure paths and left `compareOptions` as it was, all 9 drop, add and
    default cases across the three docs did the same; 12 mutations of the
    readers and the comparison turn `TestCompareOptions`,
    `TestDesignOptions`, `TestPrivacyOptions` and `TestReadmeOptions` red;
    the `auto_note_writes` row names "a decision superseding one", and
    CONTRIBUTING.md's Checks names the test
- [x] list-fences: `internal/skilllint` `unfenced` reads a fence indented 4
  or more spaces under a nested list item as prose, so `checkLinks` and the §
  lint read its body, as in plan-audit `references/CANDIDATES.md`'s indented
  sh block; moved from the inbox 2026-12-20, where section-refs' checkpoint
  re-review left it on 2026-12-19
  - asserted in the list-fences commit: skilllint `unfenced` and doclint
    `Parse` read fences through `plan.Fenced` and `plan.Fences`, measuring
    indent from the list item's content column; the `TestCheck` and
    `TestCheckSections` rows with a fence under a nested list item went red
    through `ele mutate` with the list-aware base reverted, and doclint
    `TestParse`'s nested, top-level indented, backtick info string and
    unclosed assertions each went red at its own line with nesting depth,
    the four-column rule, the backtick rule or the body split broken; the
    real-tree tests (`TestPluginSkills`, `TestPluginSections`,
    `TestSpecSections`, `TestDocsCiteCodeThatExists`,
    `TestDocsCiteOnlyUsage`) pass under `task check FORCE=1`; a probe over
    the tree found only CANDIDATES.md's `sh` block reading differently
  - as of 2026-12-21: the user chose `plan.Fenced` as the one splitter
  - as of 2026-12-20: `internal/doclint` `Parse` splits fences with
    `unfenced`'s loop but its own `fence` regexp, which opens one at any
    indentation, from doc-citations' review; this item's fix should leave one
    splitter both packages call
  - as of 2026-12-21, before the fix: `internal/skilllint` `fence` was
    `^ {0,3}` from column 0, so `unfenced` read a fence indented 4 or more
    spaces under a nested list item as prose, CANDIDATES.md's `sh` block
    under "Into the inbox" among them. The block's body holds no code span,
    link or §, so nothing tripped
  - as of 2026-12-21: `plan.Fenced` measures a fence's indent from its list
    item's content column, and `internal/spec`, `internal/editcheck` and
    `internal/ticket` called it before the fix; `internal/plan` imports no
    internal package, so both linters can call it with no cycle. It also
    refuses a backtick opener whose info string holds a backtick, and
    returns flags, not blanked lines
  - as of 2026-12-21, before the fix: doclint `Parse`'s doc comment called
    its any-indentation `fence` deliberate, and a top-level line indented 4
    spaces opened a fence there; `internal/checkpoint` `codeFence` is a third
    splitter, left out of this item
  - done when a table test with a fence indented inside a list item leaves
    its body unread and goes red with the fix reverted, and the real-tree
    tests pass
- [x] control-path-names: `cmd/ele` `controlPath` and its test cover
  `Taskfile.yaml`, `Taskfile.<name>.yaml`, `CLAUDE.local.md`, `GNUmakefile`
  and `.gitlab/ci/*.yml`, names that fit Requirement 4's reason but match no
  alternative; moved from the inbox 2026-12-20, where control-path-gate's
  checkpoint review left it, the user ruling the list grows
  - asserted in the control-path-names commit: `cmd/ele` `controlPath`
    matches `CLAUDE.local.md`, `GNUmakefile`, `Taskfile.yaml`,
    `Taskfile.<name>.yaml` and a `.yml` file at any depth under
    `.gitlab/ci/`, in any letter case, at
    `TestControlPathMatchesAnAgentsOrCIsOwnConfiguration`, red through
    `ele mutate` for each alternative dropped, narrowed, widened or made
    case-sensitive, 10 mutations; an auto-pilot `ele run commit` from `sub/`
    naming `.gitlab/ci/jobs/build.yml`, `CLAUDE.local.md`, `GNUmakefile`,
    `Taskfile.dist.yaml` and `Taskfile.yaml` refuses naming each and commits
    on a picker yes, in `TestRunCommitMakesOneCommitOfTheNamedPaths`'
    control-path subtest, red with the regexp reverted to HEAD's;
    `docs/super-agent.md`, `docs/commands.md`, checkpoint
    `references/RUN-TAB.md`, the `run commit` help and the spec's rule 7
    list them; every check of `task check FORCE=1` and `task audit` green on
    the final tree
  - as of 2026-12-21: the user extended Requirement 4 to name these files,
    lifting the block
  - as of 2026-12-21, premise check, before the fix: `cmd/ele` `controlPath`
    is one `(?i)` regexp anchored `(^|/)`; traced by hand, not run, none of
    the five names matches an alternative.
    `TestControlPathMatchesAnAgentsOrCIsOwnConfiguration` holds two plain
    lists, true and false; the end-to-end refusal is
    `TestRunCommitMakesOneCommitOfTheNamedPaths`' "under auto-pilot, a
    change naming a control path" subtest, its stderr naming each path
  - as of 2026-12-21: the list is also written out in `docs/commands.md`'s
    `ele run commit` refusals, checkpoint `references/RUN-TAB.md` and the
    `run commit` help in `cmd/ele` `help.go`, beyond the two the done-when
    then named; `internal/checkpoint` `unboundedNames` already lists
    `GNUmakefile` and `Taskfile.yaml` as build-controlling
  - as of 2026-12-21: the user ruled "under `.gitlab/ci/`" means at any depth
    below it, `.gitlab/ci/jobs/build.yml` included
  - done when an auto-pilot `ele run commit` naming each refuses without a
    picker yes, the `controlPath` table test holds each and goes red with the
    regexp reverted, and `docs/super-agent.md`, `docs/commands.md`,
    checkpoint `references/RUN-TAB.md`, the `run commit` help and the spec
    list them
- [ ] Fold each Decision through `/ele:plan-audit close .documentation/plans/agent-baselines.md`, then what this plan built and its out-of-scope lines as `Not doing:` into the spec, run `ele plan done .documentation/plans/agent-baselines.md`, and delete this plan

## Inbox

## Out of scope

- A changed-line cap on auto-pilot commits: no number fits every repository and the checkpoint reviews every byte (ruled 2026-12-19, from the plan's design round)
- A deletion rule in the auto-pilot gate: every rename would stop for the user (ruled 2026-12-19, from the plan's design round)
- Per-repository review marks through a git attribute: kept out for the fixed list; a later change if the list proves too narrow (ruled 2026-12-19, from the plan's design round)
- Config keys in the citation check: the config-docs test covers them, and hook fields share their shape (ruled 2026-12-19, from the plan's scoping round)
- Plans and research notes in the citation check: they record past code or name code still to write (ruled 2026-12-19, from the plan's scoping round)
- Bare identifiers, with no package beside them, in the citation check: they share their shape with Claude Code fields (`systemMessage`, `additionalContext`) (ruled 2026-12-19, from the review loop's questions)
- ele's own `plugin/` skills, agents and hooks in the auto-pilot gate: repository-specific, and run tabs load the installed plugin, not the clone (ruled 2026-12-19, from the review loop's questions)
