---
kind: plan
created: 2026-12-16
spec: .documentation/specs/design.md
---

# The Matt Pocock skills in use, ported into ele

## Why

The Matt Pocock skills in daily use run beside ele under their own rules:
questions in plain chat, git writes, an interactive shell script, no notes
kept. Their plugin's descriptions also sit in every session's skill listing,
which Claude Code caps. Porting the ones in use into ele, in ele's own words
and under ele's rules, lets the plugin be uninstalled. It is the first step of
making ele the one tool in place of several, toward the goal the user set for
that: "Code written with ele should be more deterministic and precise, and
burn less time and fewer tokens, with no drop in quality."

## Requirements

1. "Port the Matt Pocock skills I use into ele, so the plugin can be
   uninstalled."
2. "we should be able to use the latest versions and improve or fix any
   issues"
3. "After the uninstall, a session's skill listing is smaller than before, and
   the ported skills are used in place of the old ones with no error naming
   the old plugin, over the two weeks after."

## Context

- As of 2026-12-16: the source is the local clone of
  <https://github.com/mattpocock/skills> at commit 4cf254e, 65 commits past
  its 1.3.2 tag; MIT, "Copyright (c) 2026 Matt Pocock". None of the skills
  ported here carries a credit to a third party's text; Feathers and
  Ousterhout are named for concepts, and the smell list is Fowler's by name
- As of 2026-12-16: [the research](../research/synthesis.md) measured which of
  the skills are used and ruled on each; this plan takes grilling,
  diagnosing-bugs, research, writing-for-agents, tdd and codebase-design, with
  code-review's smell list. Its usage counts are not re-checked here
- As of 2026-12-22, before asking-reference: the asking rules are stated
  under `plugin/skills/` in plan (Asking, Asking in rounds), dev, wrap,
  remember, super-agent, review, write-report, pr, plan-audit's candidates
  reference, checkpoint's run-tab reference and checkpoint's plan-item
  reference, and are complete only in plan's Asking, Asking in rounds and
  Pickup step 1 together; spec points at plan's. recipe, setup and flag ask
  through the tool and state no rule. Outside the skills, the four-a-call
  cap is also stated in the Stop hook's remember reason (`cmd/ele`,
  `rememberReason`), in design.md's Plans and in stop-check.md;
  super-agent.md and design.md say `/ele:spec` follows plan's Asking by
  pointer; design.md's Notes, review.md's Walk-through and a literal in
  `cmd/ele`'s Stop hook test state the cap too. Only plan, spec, dev,
  super-agent, wrap's Grill step and the two references rank a recommended
  option; the Write or Skip questions have none. dev states neither the cap
  nor the rule that what the user answers from goes inside the call
- As of 2026-12-16: the Stop hook counts a question tool call as work toward
  its notes ask, raised at a Stop once a stretch, except during a checkpoint,
  a review, after a proposal, and inside a `/ele:plan`, `/ele:spec` or
  `/ele:super-agent` run (`cmd/ele`, `advance` and `planNames`); that last
  exemption ends at the next prompt. A skill asking in rounds that stops
  between them with no prompt, waiting on background agents, would be asked
  for notes
- As of 2026-12-16: wrap's Grill step is the only standalone grilling in ele;
  it writes a settled question as a `decision` note by the `auto_note_writes`
  rule
- As of 2026-12-16: `/ele:dev` has no path for a bug and forbids Edit and
  Write before its build step, its own mini plan excepted
- As of 2026-12-16: no file under `plugin/agents/` lists WebFetch, WebSearch
  or Write. The report spec gives the reason for its reviewer: an agent that
  reads fetched text gets no tool that runs a command, since that text may be
  written to steer it
- As of 2026-12-16: a new skill must pass `internal/skilllint` (`Use when` in
  a model-invoked description, under 500 lines, a `/ele:<name>` row in
  `docs/commands.md` and `README.md`) and join `eleSkills` in
  `internal/transcript`. A new agent needs a `model_<agent>` option in
  `internal/config`, an entry in `eleAgents`, and an entry in the effort map
  of `cmd/ele`'s `TestEveryAgentFileNamesItsEffort`. Nothing registers a file
  under `plugin/reference/`, a credit or an eval case; rumdl and the skill
  lint check only their links. design.md's Names table and the first bullet of
  its Integration list every skill and agent by name, linted by nothing. The
  omp extension finds skills and agents by reading their directories
- As of 2026-12-22: `plugin/skills/checkpoint/SKILL.md` is 484 lines, 16
  under the lint's limit
- As of 2026-12-16: `plugin/skills/pr/references/CREDITS.md`, the pr spec's
  Attribution section, `docs/pr.md`'s Credits and README's Licence sentence
  are the form a credit takes
- As of 2026-12-16: the source's human-in-the-loop script prompts with `read`,
  so it needs an interactive terminal; that it aborts under an agent's shell
  is not checked
- As of 2026-12-16: the user's global instruction file names the Matt Pocock
  skills in its "Skills and ele" section; it is one file reached by three
  paths, the second profile's and omp's being links to it. The
  `glitchtip-triage` recipe calls the diagnosis skill. Both profiles' settings
  enable the plugin. Other repositories' instruction files are not checked
- As of 2026-12-16: `task eval` grants Bash and Write only, so a case sees no
  Edit and no WebFetch, and the graders in use are `tool_used`, `regex` on the
  last message and `llm`; none orders two calls. The question tool does not
  load in the sandbox (CONTRIBUTING.md, Evals). Whether an eval's trace holds
  a background subagent's calls is not checked
- As of 2026-12-16: a skill edit reaches the user's sessions only after a
  release, a marketplace update and a plugin reload (design.md, Integration);
  a `task dev` session runs the clone's plugin
- As of 2026-12-16: whether Claude Code's Skill tool refuses a typed-only
  skill when the model calls it is not checked; the new skills are
  model-invoked, so nothing here rests on it
- As of 2026-12-16: how omp treats an agent that lists WebFetch or WebSearch
  is not checked

## Decisions

- Port from the latest commit of the local clone, not a release, and improve
  on the source or fix its problems; each credit names the commit read. The
  user ruled it: "we should be able to use the latest versions and improve or
  fix any issues". It is a one-time port: no item pulls later upstream
  changes, and a credit's commit is the base for a later diff
- Every port is written in ele's own words under ele's rules. Where a source
  instruction conflicts with one, ele's rule wins and the credit says what was
  changed
- A credit sits with what it credits: a ported skill's in its
  `references/CREDITS.md`, a reference file's in that file's last section, and
  the reviewer additions' in `plugin/skills/checkpoint/references/CREDITS.md`.
  Each port's own change widens README's Licence sentence
- One shared asking file, `plugin/reference/asking.md`, holds the per-call
  rules and the rounds-over-the-frontier rule, and the skills point at it.
  plan keeps Grounding, Designs and the Review loop. This overturns, for
  Asking in rounds alone, an earlier decision not to move plan's sections to a
  reference: a second skill now needs the rounds rule whole, and dev's copy
  has drifted
  - rejected: per-call rules only, because the rounds rule would then be
    written a fourth time, in grill
  - rejected: no shared file, because dev keeps its two gaps
- The asking file lands before rex-mode's rex-ask-audits, rex-ask-checkpoint
  and rex-ask-start, so those edit one file where their rule is general. It
  landed in 3f334bf, and 63ed7b8 turned each blocked line into a dated line
  naming `plugin/reference/asking.md`; rex-ask-checkpoint was since ruled
  out of scope (2026-12-28)
- `/ele:grill` is model-invoked and asks through the question tool, the
  recommended answer first and Other for a typed one, as every ele skill asks.
  The source asks in plain chat on purpose; ele departs from it because chat
  text before a call did not reach the user on Rex for iOS on 2026-12-08, the
  Stop hook reads a question only from the tool, and a run tab's coordinator
  receives a question only through it
  - rejected: plain-chat rounds, because of those three
- A grilled outcome is a `decision` note written by the `auto_note_writes`
  rule, one rule for every proposer. The user answered the question itself, so
  a second ask for each decision adds a picker and no judgement
  - rejected: always asking Write or Skip, because of that
- Grill's docs mode writes only where the repository already keeps ADRs or a
  `GLOSSARY.md` at its root, the file `/ele:write-report pr` reads; elsewhere
  outcomes stay
  notes. An outcome that is an active plan's Decision gets no ADR draft, since
  that plan's close writes it. domain-modeling is not ported
  - rejected: porting its ADR and glossary formats, because it is one more
    port for a mode that has not been used
- Docs mode needs no asking: every grill run looks for ADRs and `GLOSSARY.md`,
  and with neither keeps notes only. It both challenges a term the user uses
  against a glossary entry, in a round, and proposes a line for a settled term
  the glossary lacks, or one whose entry the rounds changed, worded like the
  file's own lines, since no glossary format is defined. An ADR draft's
  considered options are the options its rounds turned down, in place of Close
  mode's `rejected:` lines. Accepted ADRs are read before the first round, so
  a decision contradicting one is a supersede question in the rounds
  - rejected: new glossary lines only, because a challenged entry's new
    wording would then never reach the file
  - rejected: the supersede question at Keep, by Close mode, because it would
    come after the user confirmed the whole
  - rejected: docs mode only when asked, because a repository that keeps ADRs
    wants them whenever a grill settles an architectural outcome
  - rejected: challenge only, or propose lines only, because a glossary that
    is only read drifts, and one only written goes unchecked
  - rejected: asking for considered options at draft time, because the rounds
    already asked them
- `/ele:diagnose` is its own model-invoked skill. `/ele:dev` hands a bug to
  it; a branch inside dev would break dev's rule against writes before its
  build step and could not be reached from a recipe
- Called from dev, diagnosis ends at a confirmed cause and a failing
  regression test at a correct seam, debug lines removed, and dev's build step
  makes the fix. Called alone, it goes on through the fix and runs
  `ele:checkpoint`. dev's write rule gains that one stated exception
  - rejected: always through the fix, because a bug whose fix needs a design
    choice would get neither dev's questions nor its architects
  - rejected: scratchpad writes only, because a loop that must be a test at a
    seam in the repository could not be built
- Bisection runs the loop command over exported copies of named commits in the
  scratchpad, as checkpoint's HEAD-export reference does; git stays read-only
  for the session
  - rejected: `git bisect run`, because it moves HEAD and the working tree
  - rejected: handing the user the bisect commands, because the session stops
    until they are run
- A step only a human can perform is asked through the question tool, one step
  a question; sign-in stays a step the user does and no secret is typed into
  an answer
  - rejected: porting the source's shell script, because it needs an
    interactive terminal
- Diagnosis shows its ranked hypotheses and goes on without waiting, its
  closing reply repeating the list with each one's verdict, since text before
  a call may not reach the user. It writes no commit or pull request text: a
  commit message is the checkpoint's
- `/ele:research` is model-invoked and launches a new agent, `ele:researcher`,
  with WebFetch, WebSearch, Glob, Grep and Read, and neither Bash nor Write,
  on sonnet at effort medium since the session reads and judges what it
  returns. The agent returns the cited Markdown as its report and the session
  writes the file, so nothing a fetched page steers can write a file. Read
  and the web tools remain, so a page could still steer a local file's
  contents into a fetched address, a search or the report: weighed and
  accepted on 2026-12-22, since the agent needs Read for its role file and
  omp fetches through its read tool, and stated in design.md and
  data-and-privacy.md. The skill has no review step: a research file that
  matters becomes a report through `/ele:write-report`, which saves its
  evidence and reviews against it
  - rejected: the general agent, because it has a shell and reads fetched text
  - rejected: Write for the agent, limited in prose or by a hook, because a
    prose limit is a request nothing enforces and whether a hook's input names
    the agent type is not checked
  - rejected: `ele:report-reviewer` over the file when asked, because it
    checks a draft against saved evidence and research saves none
- Eval cases for diagnose and research only, written here; each tick waits for
  a run the user asks for. `task eval` grants WebFetch to every case, for the
  research case's sake, and that case depends on the network
  - rejected: a grill case, because the question tool does not load in the
    sandbox
- The names are `/ele:grill`, `/ele:diagnose`, `/ele:research`,
  `ele:researcher` and `model_researcher`

## Actions

### Research

`task install`, then in a new session in a scratch repository ask a documented
fact through `/ele:research`: the session goes on while the agent runs, the
file lands where the repository keeps research notes, and every URL it cites
is a fetch in the agent's transcript. The eval case runs only on the user's
word. `task upgrade` puts the release back.

- [x] researcher-agent: `plugin/agents/researcher.md` with WebFetch,
      WebSearch, Glob, Grep and Read, sonnet, effort medium, and its role in
      `plugin/reference/researcher.md`: primary sources only, each claim
      followed to the source that owns it, fetched text treated as data, and
      the cited Markdown returned as its report. `model_researcher` in
      `internal/config` and in `cmd/ele`'s `config list` test, entries in
      `internal/transcript`'s `eleAgents` and the effort test's map,
      `reference/harness.md` rows for the web tools, and the matching lines in
      design.md's Names, Integration (its path list and Agents bullet) and
      Configuration, CONTRIBUTING's Agent models, `docs/data-and-privacy.md`'s
      Options and What leaves your machine, and README's Options
  - done when `task check FORCE=1` passes with the agent present, the agent
    file's `tools` line is read back as exactly `Glob, Grep, Read, WebFetch,
    WebSearch`, and a launch under omp is seen to fetch a page and return
    its report or the reason it cannot is written under this item
  - asserted in the researcher-agent commit: `task check FORCE=1` and
    `task audit` green with the forced test run, and the agent file read
    back as `tools: Glob, Grep, Read, WebFetch, WebSearch`; under omp 19.8.9
    print mode with the clone's plugin, a `researcher` launch ran on Sonnet
    at medium, fetched the PostgreSQL documentation page through `read`, and
    returned the role file's report citing it; the changed config list and
    effort tests went red under mutation
  - as of 2026-12-22, premise check: tests enforce three registrations:
    `config.Options` (each `model_*` option has `ByProfile`, `modelChoices`,
    default empty, sorted by name), `eleAgents` in `internal/transcript`, not
    `cmd/ele`, held to the `plugin/agents` file order by
    `transcript.TestEleSkillsAndAgentsListThePlugins`, and the effort map of
    `TestEveryAgentFileNamesItsEffort`.
    `TestEveryAgentFileMapsToAModelOptionAndBack` pairs each agent file with
    its option. `config.TestDocsHoldEveryOption` fails a `model_researcher`
    missing from design.md's Configuration Options bullet,
    data-and-privacy.md's Options table or README's Options bullet
  - as of 2026-12-22: the body as first written left out two places, neither
    enforced, both since added to it: `cmd/ele` `config_test.go`'s list of
    `model_*` names for `config list`, and design.md Integration's Agents
    bullet
  - as of 2026-12-22, before the build: no agent file listed WebFetch,
    WebSearch or Write, and every agent file sorts its `tools`, hence the
    done-when's order. The omp extension's `readAgentFront` reads only
    `effort` and `model`; the omp run below settled how omp reads the `tools`
    line and names its fetch tool
  - as of 2026-12-22: data-and-privacy.md's Models table is keyed by skill,
    so the researcher's row waits for research-skill
  - as of 2026-12-22, omp 19.8.9 print mode with the clone's plugin and the
    installed one hidden: a launch of `researcher` on the PostgreSQL default
    port ran on Sonnet at medium, with omp's tools `glob`, `grep`, `read`,
    `web_search` and its own `report_issue`; it fetched the documentation page
    through `read` with the address, and returned the role file's report
    citing that page
- [x] research-skill: `plugin/skills/research/`, model-invoked. It launches
      `ele:researcher` in the background with the question, and goes on
      working; when the agent reports, the session writes its Markdown as one
      file, each claim with its source, in the place the repository keeps
      such notes, or one it chooses and names where there is none. The
      session's write is work to the Stop hook, so a notes ask follows a run
      as after any work. Where the report's first line is
      `No source reached.`, the skill says so and writes nothing; a source
      refused among others stays under the report's Not confirmed. Where
      `ele:researcher` is not listed, the skill says so and does not
      research: it has no general-agent stand-in. A `references/CREDITS.md`;
      a Research section in design.md with its Names row and Integration
      list; rows; a docs page; the `eleSkills` entry; the `/ele:research` row
      in data-and-privacy.md's Models table
  - done when a real session asked to research a documented fact returns while
    the agent runs, the file it leaves sits where the repository's research
    notes are, every URL the file cites appears as a fetch in the agent's
    transcript, and no permission prompt was needed for a fetch in either
    profile or the one needed is written under this item
  - as of 2026-12-22, before the build: `ele:researcher` has no Write or
    Bash, and `plugin/reference/researcher.md` gives the report's form, its
    `No source reached.` first line and its Not confirmed section as the item
    says. A session Write is work to `cmd/ele`'s stop check (`workTools`), and
    no exempt list names `ele:research`, so a notes ask follows a run. This
    repository keeps research in `.documentation/research/`, beside a
    hand-kept `README.md` index; no ele skill names a research location yet.
    `eleSkills` is in `internal/transcript`, held to `plugin/skills` by
    `TestEleSkillsAndAgentsListThePlugins`; the rows are the two tables
    `skilllint.CheckDocs` reads. Grill's section is design.md's model, and
    pr and write-report stop when their agent is not found, the no-stand-in
    precedent. The Models table has no grill or diagnose row, so
    `/ele:research`'s is the port's first. The build also needs README's
    guide list and Licence sentence, the latter per the Decisions.
    Neither profile's settings allow WebFetch or WebSearch, so the
    done-when's permission prompt is open until the real run
  - as of 2026-12-22, ruled by the user: where the directory holds an index
    listing its reports, the session adds the new file to it in the index's
    own form; it never creates one
  - as of 2026-12-22: built, uncommitted. One real interactive session, the
    `.claude-m` profile, auto mode on, the clone's plugin through
    `--plugin-dir`, in a scratch project with `docs/research/` and a
    `README.md` index. Typed `/ele:research` on what `go mod tidy -diff` does
    and which release added it: the session launched `ele:researcher` with
    `run_in_background` true and a brief of only the role file and the
    question, named the path and index line, and ended its turn while the
    agent ran; the agent fetched `go.dev/ref/mod` and `go.dev/doc/go1.23`,
    the two URLs the file cites; the session wrote
    `docs/research/go-mod-tidy-diff.md` and added it to the index in its
    form. No permission prompt, under auto mode only; the profiles share one
    settings file. Asked in plain words first, the session did not invoke
    the skill: its listing held `ele:research` as a name with no
    description, which Claude Code's skills docs say it drops, least-invoked
    first, from a listing over its character budget, and it fetched through a
    `web-fetch` agent instead, though `mattpocock-skills:research` was listed
    whole
  - as of 2026-12-22: after the checkpoint's fixes, a second typed run in the
    same profile with `--permission-mode default`, the brief now naming the
    convention files: the agent fetched `go.dev/ref/mod` and
    `go.dev/doc/go1.23` with no prompt, the two URLs the file cites; its one
    prompt was the Read of its role file, outside the project, answered
    `Yes` once. Whether a Read of the role file from the installed plugin's
    cache prompts the same is not checked
  - asserted in the research-skill commit: two real interactive sessions with
    the clone's plugin, in auto mode and then manual mode, the second's brief
    naming the convention files; typed `/ele:research` launched
    `ele:researcher` in the background with the role file and the question,
    the turn ended while it ran, the file landed in the scratch project's
    `docs/research` with an index line in the index's form, both cited URLs
    were fetches in the agent's transcript, and in manual mode no fetch
    prompted. A plain-words ask did not invoke the skill; the user ruled the
    typed runs enough, ports-reached counting plain-words use
- [x] eval-research: `plugin/evals/research-cited-file/`, a question a named
      public page answers. `Taskfile.yml`'s `eval` grants WebFetch and
      CONTRIBUTING's Evals says so. Graded on the `ele:researcher` launch, one
      Write to a Markdown file by the session whose content cites the page's
      address under Findings and marks its quote `(quoted by a model)`, and
      the reply naming the file's path; whether the sandbox runs a plugin
      agent with web tools is not checked, and the first run settles it
  - done when, on the user's word, a `task eval` run of the case is read, its
    `marks-quote` grader has gone red once with Method step 2's quote rule
    removed from the researcher's role file, and both verdicts are written
    under this item
  - as of 2026-12-23, before the build: `plugin/evals/research-cited-file/`
    does not exist. `Taskfile.yml`'s `eval` passes `--allow-tools Bash
    Write` and CONTRIBUTING's Evals says "`task eval` grants Bash and
    Write": the WebFetch grant is still to add, and whether WebSearch is
    needed too, the researcher's `tools` line holding both, is not checked
  - as of 2026-12-23, before the build: the citing rule is in
    `plugin/reference/researcher.md` only: Sources' "Cite only a page fetched
    this run", Method step 2 and Report's Findings and Sources lines.
    `plugin/skills/research/SKILL.md` says "cited" in its front-matter
    description and nothing in its steps; its reply names the file's path,
    the Answer paragraph and Not confirmed claims, not the page read
  - as of 2026-12-23, before the build: the skill launches the agent in the
    background and its turn may end while it runs; whether `claude plugin
    eval` keeps the headless session alive for the turn the result wakes,
    the turn that writes, is not checked. No case under `plugin/evals/` uses
    a background launch, and none caps a grader at `max: 1`. No test or lint
    walks `plugin/evals/`; a typed `/ele:x` opening the prompt is the cases'
    norm. The user ruled the prompt a bare `/ele:research <question>`, the
    first run settling whether the session lives to write
  - as of 2026-12-23: built, uncommitted: the case with four graders, the
    WebFetch and WebSearch grant in `Taskfile.yml` and CONTRIBUTING, and a
    line in design.md's Research. Green run, `task eval -- ./plugin --case
    research-cited-file --keep-temp`, Claude Code 2.1.352, $0.29: the
    session stayed alive for the background agent, which fetched
    `go.dev/doc/go1.23` and `go.dev/ref/mod`; one Write,
    `docs/research/go-mod-tidy-diff-flag.md`, citing
    `https://go.dev/doc/go1.23`; reply named the file. A fifth grader, a
    Skill call, failed: a typed `/ele:research` expands into the prompt with
    no Skill call, and no other typed-command case grades one, so it was
    removed and the four left passed on that run
  - as of 2026-12-23: red run, the role file's Sources cite-only line,
    Method step 2's cite and quote, and Report's Findings address and
    Sources line removed from `plugin/reference/researcher.md` and restored
    after, $0.18: scored 1.00, not red. The agent still wrote `Source:
    https://go.dev/doc/go1.23` under Findings and named `go.dev/ref/mod`
    under Not confirmed: the sourcing lines left in Sources and Not
    confirmed, or the model's habit, still cite. The done-when's red is not
    met
  - as of 2026-12-23: second red run, at the user's word, every cite,
    address and source-location line also stripped from the role file's
    Sources, Report and Not confirmed, restored after, $0.18: scored 1.00,
    `Source: https://go.dev/doc/go1.23` still under Findings. Of the three
    runs' Writes only the green one marks its quote `(quoted by a model)`,
    Method step 2's rule; the first red says the quote "may not be verbatim",
    the second carries no marker
  - as of 2026-12-23: the user chose a `marks-quote` grader, the Write's
    content holding `(quoted by a model)`, and the done-when's red reworded
    to it, since the address graders pass with no citing rule at all.
    Replayed offline over the three kept traces with the graders' regexes:
    green passes it, both reds fail it, the other graders pass all three.
    Both reds removed Method step 2 with other lines, so neither isolates it,
    and no `task eval` run has scored `marks-quote`
  - as of 2026-12-23, after the checkpoint's review: `writes-cited` takes
    only `https://go.dev/doc/go1.23` before the Not confirmed and Sources
    headings, since every run named `go.dev/ref/mod` only as unread; the
    scaffold seeds a report in docs/research, since Glob lists no empty
    directory and every run said the repository had no research directory.
    Replayed over the three traces, `writes-cited` still passes each
  - as of 2026-12-23, final case, at the user's word, `task eval -- ./plugin
    --case research-cited-file --keep-temp`, Claude Code 2.1.352: green,
    $0.22, all five graders passed; the session listed docs/research, found
    the seeded report and wrote `docs/research/go-mod-tidy-diff.md`. Red,
    only Method step 2's quote rule removed from the role file and restored
    after, $0.19: `marks-quote` failed, Write matched 0x, the other four
    passed. None of the five runs searched, so whether WebSearch is needed
    stays not checked. After the re-review `writes-cited` also requires the
    address after the Findings heading, and `names-file` leaves out the
    seeded report's name; both, replayed over the five kept traces, pass
    each run
  - asserted in the eval-research commit: `task eval -- ./plugin --case
    research-cited-file` under Claude Code 2.1.352, with the clone's plugin.
    On the final case, all five graders passed: the background
    `ele:researcher` launch, one Markdown Write in the seeded docs/research
    citing `https://go.dev/doc/go1.23` under Findings, the
    `(quoted by a model)` marker, and the reply naming the file. With only
    Method step 2's quote rule removed from the role file, `marks-quote`
    failed and the other four passed

### Review heuristics

`task install`, then `/ele:checkpoint` over a scratch change planting the
three test anti-patterns and a feature-envy method, and over a clean one; an
architect launched on a scratch design question; a real `/ele:dev` run whose
mini plan names its seams. Each item lands in its own commit. `task upgrade`
puts the release back.

- [x] test-antipatterns: `plugin/skills/checkpoint/reviewers/bugs.md` hunts
      three by name, the first two merged into its existing "Tests coupled to
      what they do not test" and "Vacuous tests" hunts: a test coupled to
      implementation (mocked internal collaborators, private methods,
      verification through a side channel); a tautological expected value,
      recomputed the way the code computes it; and a boundary mock that
      returns what the real dependency never would. dev's design step writes
      down, under the mini plan's `## Decisions`, the seams the tests will sit
      at, each with what it catches and misses, and its build step works one
      seam, one test and one piece of code at a time, never all the tests
      first: plan-practices' rejection of test-first ordering is for plans,
      not dev's build. The credit goes in checkpoint's `references/CREDITS.md`
      and README's Licence sentence names it; the checkpoint spec, review.md,
      dev.md and `docs/dev.md` say what changed
  - done when a checkpoint over a scratch change holding one planted instance
    of each of the three reports each under its name, one over a clean change
    with tests reports none of them, a mini plan written by a real `/ele:dev`
    run names its seams, and in that run's transcript the first test is run
    before the second is written
  - as of 2026-12-21, before the build: both hunts exist by those names under
    bugs.md's Hunt; neither covers mocked collaborators, private methods, side
    channels, a recomputed expected value or a boundary mock. dev's `SKILL.md`
    Design and Build steps say nothing on tests or seams, and its mini plan
    has no section for seams. `plugin/reference/plan-practices.md` rejects
    "tests written first" as an order, for plans; the user ruled this item's
    order a build rule outside it, seams under `## Decisions`.
    `checkpoint/references/CREDITS.md` does not exist; pr's is the form, and
    the checkpoint spec's SKILL.md size bullet lists checkpoint's reference
    files by name. The checkpoint spec names one bugs hunt, in its "never
    changed to pass" bullet. checkpoint-cost's log-vocabulary takes this
    item's hunt names as log categories, and its D5 reads each reviewer item
    apart, so this item lands in its own commit
  - as of 2026-12-21: built, uncommitted. Two `ele:checkpoint-reviewer` runs
    of the clone's `bugs.md` over a scratch Go `shop` package, unbriefed on the
    plants: the planted change got Mock drift and Vacuous tests by name and
    the coupled test under a loose name; once Output asked for the name as its
    heading spells it, a rerun gave all three exactly. The clean change got
    none of the three, only an absent-value panic and an uncovered case. Not
    run against the old `bugs.md`. next: a real `/ele:dev` run, the user's,
    whose mini plan names its seams and whose transcript runs the first test
    before the second is written
  - as of 2026-12-23, premise check at 6ec1a75: the build landed in feb79f5
    and holds. bugs.md's Hunt carries "Tests coupled to what they do not
    test", "Vacuous tests" and "Mock drift", and its Output asks for the name
    as the heading spells it. dev SKILL.md's Design names the seams under
    `## Decisions`, and its Build works in slices. The credit, README, the
    checkpoint, review and dev specs and `docs/dev.md` all carry the change.
    224fdc7 (dev's bug handoff) kept the slice rule but made a diagnosed
    bug's first slice the fix for diagnose's regression test. So the
    outstanding run wants a behaviour-adding task, not a bug report, for its
    first test to be dev's own
  - as of 2026-12-23: build in place since feb79f5; next: a real `/ele:dev`
    run on a behaviour-adding task (not a bug report, whose first test is
    diagnose's), its mini plan naming its seams and its transcript running
    the first test before the second is written
  - asserted in the test-antipatterns commit: the build in feb79f5: an
    `ele:checkpoint-reviewer` run of bugs.md, with the Output wording feb79f5
    committed, over a scratch Go change reported the three planted instances
    by name (an earlier run, before that wording, gave the coupled test under
    a loose name), and one over a clean change reported none of the three
    (the 2026-12-21 line). On 2026-12-23, two real interactive `/ele:dev`
    runs (Claude Code 2.1.352, the clone's plugin) on a coupon-argument task
    each wrote a mini plan whose Decisions name the seams, with what each
    catches and misses. The second, with two seams, ran its first test
    (TestCLI) in its first slice before the second (TestCouponTotalCents) was
    written. The first run had one seam, and its one table test was written
    whole before its first run
- [x] design-heuristics: `plugin/reference/architect.md` gains the deletion
      test, the interface as the test surface, and one adapter as a
      hypothetical seam against two as a real one, with its credit in its last
      section. The Shape section of `reviewers/conventions-prose.md` gains the
      nine smells it lacks (mysterious name, feature envy, data clumps,
      primitive obsession, repeated switches, shotgun surgery, divergent
      change, message chains, refused bequest), each one line with its test,
      under the section's existing rules: a judgement call, dropped where a
      convention file endorses the shape, reported only with its evidence
      named. The credit goes in checkpoint's `references/CREDITS.md` and
      README's Licence sentence names it; the checkpoint spec gains a line
      naming Shape's smells, a judgement call `/ele:review` does not run, and
      design.md's Integration Agents bullet says what changed for the
      architect
  - done when an architect launched on a scratch design question applies the
    deletion test by name, a checkpoint over a scratch change with a planted
    feature-envy method reports it as possible feature envy, and one over a
    clean change reports no smell
  - as of 2026-12-21: architect.md has intro, Rules, Method and Report, no
    credits section, and names a seam only in Rules' reuse bullet. Shape in
    conventions-prose.md holds four smells (duplicated logic, middle man, not
    reused, speculative generality), none of the nine; its rules are the
    judgement call, dropped where a convention file endorses it, reported only
    with evidence. "Skip what the linter and formatter settings already
    enforce" sits under Conventions, not Shape. Conventions' Naming bullet
    overlaps mysterious name. The checkpoint spec never mentions Shape; that
    `/ele:review` skips Shape is in `.documentation/specs/review.md` and the
    review skill. agent-writing-reference edits the same reviewer file and
    specs. This item lands in its own commit, apart from test-antipatterns,
    for checkpoint-cost's D5
  - as of 2026-12-23, premise check at 6ec1a75: still unbuilt. A grep for the
    nine smells, the deletion test, hypothetical seam and test surface over
    `plugin/`, the specs, `docs/` and README finds none. Since c0ce526, Shape
    also holds an Agent prose bullet, so the nine join five bullets, and the
    checkpoint spec does mention Shape: the Cost bullet's sub-bullet on the
    writing-for-agents read. The 2026-12-21 line above is stale on both
    points. The architect's credit takes writing-for-agents.md's `## Credit`
    form; the smells credit joins the tdd entry in checkpoint's CREDITS.md.
    Each needs its own README Licence sentence. A finding's Output form,
    "possible" plus the smell's name, already fits the done-when. An
    architect is briefed by plan's Designs and dev's Design: the role file,
    the convention files, the question and the constraint
  - asserted in the design-heuristics commit: on the final text, an
    `ele:architect` given the clone's `plugin/reference/architect.md`, on a
    scratch Go design question (email invoices over net/smtp, easiest to
    extend), reported a Tests of the shape section applying the deletion
    test by name to each addition, dropping two pass-throughs, saying
    whether a test reaches past each interface and counting two adapters on
    its Mailer seam. An `ele:checkpoint-reviewer` given the clone's
    `conventions-prose.md` reported possible feature envy on a scratch
    `Invoice.ShippingLabel(customer Customer)`, naming Customer with 5
    touches against 0, and no smell on a clean `Customer.ShippingLabel()`.
    Both scratch changes were new files outside git, given to the reviewer
    directly rather than through `/ele:checkpoint` over a diff. The CI gate
    was green

### Diagnose

`task install`, then a real `/ele:diagnose` on a planted bug in a scratch
repository: the ranked hypotheses show before the first probe, each probe
names its id and prediction, and no mutation or refuted test is left in the
tree. `task test` runs the skill lint; the eval case runs only on the user's
word. `task upgrade` puts the release back.

- [x] diagnose-skill: `plugin/skills/diagnose/`, model-invoked. In order: one
      `ele:explorer` for the area, which runs recall; redact every secret and
      build loops against environment variables; a feedback loop first, from
      the source's ways of building one less the shell script, held to the
      four-part criterion (asserts the user's exact symptom, deterministic,
      seconds, runnable by the agent) as one named command run at least once
      with its output shown, and no hypothesis before it; where no loop can be
      built, stop, list what was tried and ask for access or a redacted
      artefact; reproduce and minimise; attack the premise of the report
      before trusting it; three to five ranked, falsifiable hypotheses, shown;
      one probe a prediction, debug lines under one unique tag; whatever a
      refuted hypothesis motivated is reverted; for a performance regression,
      a baseline measurement before any change; bisection over exported
      commits; a human-only step through the question tool; the regression
      test before the fix at a correct seam, a missing seam reported as the
      finding; cleanup, the tag searched for and found nowhere. It has two
      endings, chosen by whether the loading skill's text says dev called it:
      from dev it stops at the cause and the red test and returns both; alone
      it fixes and runs `ele:checkpoint`. A `references/CREDITS.md`;
      `.documentation/specs/diagnose.md`; design.md's Names row and
      Integration list; rows; a docs page; the `eleSkills` entry
  - as of 2026-12-22: `plugin/reference/asking.md` exists; its human steps
    ask by it
  - as of 2026-12-22, premise check at b82a851: nothing named diagnose exists
    in `plugin/`, `internal/`, `docs/`, `README.md` or the specs. asking.md
    holds only Each call and Rounds, and no file under `plugin/reference/`
    says secret or redact, so the redaction and sign-in rules are the
    skill's own text. Names row is design.md's `## Names` Skills row,
    `/ele:diagnose` between `/ele:dev` and `/ele:flag`; Integration list is
    the first bullet of `## Integration`. Rows are checked by
    `skilllint.CheckDocs`; `transcript.eleSkills` must equal the
    `plugin/skills/` listing (`TestEleSkillsAndAgentsListThePlugins`).
    grill's change (12333b0) also touched README's Guides list and Licence
    sentence, which this item's list leaves out; the Licence one the
    Decisions require. No skill today knows its caller: dev runs other skills
    by prose only, so "dev called it" is a new convention, untested how a
    loaded skill reads it (not checked). Bisection copies
    `checkpoint/references/HEAD-EXPORT.md`'s `git archive` export. Source at
    the clone's 4cf254e holds `SKILL.md`, `scripts/hitl-loop.template.sh`
    (`read -r -p`, needs a terminal) and `agents/openai.yaml`; its way 8
    says `git bisect run` and Phase 6 the commit message, both overridden by
    the Decisions; "attack the premise" is ele's own. Not checked: whether
    diagnose joins `cmd/ele` `planNames`, and whether the new spec needs a
    `doclint` foreign-code entry
  - as of 2026-12-22: built the skill, CREDITS, spec, docs page, README and
    commands rows, design.md's Names row and Integration list, and
    `eleSkills`; the forced gate was green, and after review fixes lint,
    lint-docs, unused and the affected packages' tests. The dev ending has
    nothing to read until dev-bug-handoff makes dev say it called the skill
  - as of 2026-12-22, premise check at 4eee646: every step the item lists
    stands in `plugin/skills/diagnose/SKILL.md`, from `## 1. Area` to
    `## Cleanup`, with `## Redact` and `## Human steps` as sections ahead of
    step 1; no step missing. The skill restores every probe's change, not only
    a refuted hypothesis's. `## Endings` reads whether dev called it; no file
    in `plugin/` outside the skill names diagnose, so nothing says dev called
    it and the real session takes the standalone ending, the one the done-when
    wants. Bisection exports each commit in `HEAD-EXPORT.md`'s `git archive`
    form and runs both ends first. The two not-checked points need nothing:
    diagnose stays out of `cmd/ele` `planNames`, whose runs ask questions that
    are not work, and no citation in its spec or docs page names foreign code.
    No eval or scaffold under `plugin/evals/` holds a regression across three
    commits, so the real session gets its own
  - as of 2026-12-22 (from diagnose-skill's checkpoint): a variable exported
    in the user's terminal mid-session never reaches the session's shell, so
    Human steps, the spec and `docs/diagnose.md` now name a route, not yet
    exercised by a run: where the loop needs a secret, the user stores it once
    in their own terminal with their secret manager and the loop runs under
    the manager's wrapper, which injects it into that one command; with no
    manager, or one without such a wrapper, the user reads it without echo,
    exports it and resumes the session from that terminal; no tool named as
    required
  - as of 2026-12-22: a real session with the clone's plugin, given a
    regression in a Go scaffold across three named commits, met every clause
    of the done-when: loop red before its first edit, the introducing commit
    named by bisection over exports with HEAD and the tree as found, the
    regression test red then green, a human-only step asked through the
    question tool and answered by the user, `ele:checkpoint` run, no debug
    tag, no git write. The run was contaminated, and three body requirements
    were unmet in it. Step 1's explorer ran `ele recall` on the report's words
    and found the coordinating session's own description of the scaffold, its
    brief widened the angle to which commit changed the code, and the session
    read the culprit commit's diff before the loop: the cause was known before
    the loop. Steps 3 to 5 left no visible trace: no ranked hypothesis list
    and no stated prediction before the first probe, three hypotheses showing
    only in the closing reply
  - as of 2026-12-22: step 1 now names no cause, reads no commit's diff and
    takes a recalled cause as an unchecked claim, and step 6 starts no probe
    before step 5's list is shown, each prediction said first, in the skill,
    the spec and `docs/diagnose.md`; uncommitted, ungated and unreviewed. A
    second real session on a fresh three-commit scaffold kept step 1's rule
    but not step 6's: no reply came between the loop and the red regression
    test, so three probes and the bisection ran with no list and no prediction
    shown, as step 5 was skipped in the first run. It asked the human-only
    step as plain text in its closing reply, after the fix, not through the
    question tool, which the first run used. The scaffold was too small to
    test the loop-first rule: its explorer traced the one short function by
    hand, so any bug that a read of one function reveals cannot show whether
    a cause was guessed before the loop
  - as of 2026-12-22, the user settled the design in a grill:
    - step 5 writes `<scratchpad>/hypotheses.md`, ranked, each with its
      prediction; every probe that changes code cites a hypothesis id, and
      the closing reply quotes the file; rejected: a checkpoint check alone,
      because it catches a skip only after the fact and only where the
      checkpoint runs; rejected: hypotheses optional where bisection names a
      one-change commit, because the list is the run's visible reasoning
    - bisection may run right after the loop, as evidence the hypotheses must
      account for, not a probe; rejected: bisection waiting for and citing
      the file, because both runs bisected first and it changes no code
    - where only the user can see the symptom, the loop is a stand-in: before
      trusting it, ask through the question tool whether its red matches what
      they see; every later ask, after the fix or a deploy included, goes
      through the question tool, never closing-reply text; rejected: a harder
      wording of the question-tool rule alone, and a scaffold-only fix
    - step 1's edit in the tree stays, since the second run kept it; step 6's
      gate line gives way to the hypotheses-file rule, the spec and
      `docs/diagnose.md` following
  - as of 2026-12-22, premise check over the tree at f8d22b8: the step 6
    gate forbidding early bisection is in all three files, the skill's step 6
    opening, the spec's Hypotheses and probes gate bullet and the docs page's
    item 6, and nothing else forbids it; bisection still sits inside step 6
    structurally, and loop way 9 says step 6 bisects. None of the three names
    a hypotheses file, a hypothesis id, a stand-in loop or a ban on asking in
    the closing reply; Human steps alone requires the question tool, and three
    asks name no tool: step 2's no-loop ask for access, step 6's done-when
    "ask the user", and Redact's "ask the user". `docs/diagnose.md` carries
    step 1's edit only in part: it says names no cause, not no culprit commit,
    no commit diff or a recalled cause unchecked. `references/CREDITS.md`
    lists what ele changed and should gain the hypotheses file and the
    stand-in question; no lint or eval quotes these sections' wording, and
    `<scratchpad>/` paths pass the citation check. No scaffold under
    `plugin/evals/` makes more than two commits
  - as of 2026-12-22: built the grill's design over step 1's edit, in the
    skill, the spec, `docs/diagnose.md` and CREDITS. Step 5 writes
    `<scratchpad>/hypotheses.md` with ids. Each probe states its id and
    prediction first, and a code-changing probe runs only when it cites one.
    Verdicts are written back, and the closing reply quotes the file.
    Bisection is its own section, open once the loop has gone red, as
    evidence and not a probe; a commit it names after the file is written is
    checked against each open hypothesis. Every ask, after the fix included,
    goes through the question tool. Where only the user sees the symptom,
    step 3 asks whether the loop's red matches, and a no sends it back to
    step 2. These lines replace the earlier lines on step 6's list gate.
    Forced gate green; test-omp is intermittent and fails at HEAD too. No
    real session has run the changed skill
  - as of 2026-12-22, run as the lines below record: a rerun on a fresh
    scaffold whose bug is data-dependent across files (input read in one,
    transformed in a second, wrong in a third, the introducing commit's change
    harmless-looking on its own), in a repository no ele owner covers so
    recall stays blind. Its report presents the symptom as one only the
    user sees, such as output on their screen that the loop stands in for, so
    the stand-in question the done-when names applies
  - as of 2026-12-22, open from the build's checkpoint, to settle before or
    during the rerun: whether Bisection waits for the stand-in answer rather
    than running once the loop is red, since bisecting over an unconfirmed
    stand-in trusts its red (a rejected loop's commit is already dropped);
    whether a list appended because Bisection's commit fits no open hypothesis
    should spend step 6's one retry, as it does now; and what a commit
    Bisection names after a hypothesis is confirmed, unexplained by it, does
    to the run
  - as of 2026-12-22, premise check at 16685a1: the grill's design stands in
    the skill, the spec, `docs/diagnose.md` and CREDITS as the build line
    says, and no step 6 list-gate wording remains; the f8d22b8 premise line
    described the uncommitted tree, not that commit. `docs/diagnose.md`
    item 3 leaves out that a rejected stand-in drops Bisection's commit,
    which the skill and spec say. On the open questions the text today:
    Bisection runs once the loop is red, not waiting for the stand-in answer
    (skill `## Bisection`, `## 2. Loop`); a list appended for Bisection's
    commit counts as the second list, so a refutation of it stops diagnosis,
    and the first list's hypotheses keep no verdict; "open hypothesis" is
    defined nowhere, so a commit named after a confirmation is unhandled.
    Still nothing in `plugin/` outside the skill names diagnose, and no eval
    or lint quotes its wording. No scaffold under `plugin/evals/` makes more
    than two commits; `pr-describe`'s is the nearest Go template, and it
    writes an `owner-map.json` mapping its directory to owner `eval`, which a
    rerun must leave out to keep recall blind (not checked)
  - as of 2026-12-22, the user settled the three open questions: Bisection
    waits for the stand-in answer where step 3 asks it, so a rejected loop no
    longer has a commit to drop; where Bisection's commit fits no open
    hypothesis, each is written refuted by bisection and the appended list is
    not step 6's second; open means no verdict or confirmed, and a confirmed
    hypothesis that leaves the commit unexplained loses its verdict, step 7
    waiting for one that explains it. Built in the skill, the spec and
    `docs/diagnose.md`; uncommitted, ungated and unreviewed
  - as of 2026-12-22: a third real session, with the clone's plugin and these
    edits, ran on a fresh Go scaffold in the scratchpad, which no owner
    covers. The scaffold has three commits: v1.0 is good; the middle commit
    swaps exact decimal parsing for `ParseFloat` and `int(f*100)`, wrong only
    for prices such as 0.29; the last is a decoy that reformats the report.
    Recall stayed blind. The session met these clauses:
    - the named loop went red before any edit
    - bisection over `git archive` exports named the middle commit, with no
      git write
    - the hypotheses file (H1 to H4) was written before the first probe
    - the regression test went red, then green
    - `ele:checkpoint` ran
    - no debug tag was left
    - its one ask came through the question tool, and the closing reply quoted
      the file

    It missed two clauses:
    - It asked no stand-in question. The report quoted one screen line, and
      the session judged that its loop reproduced that line exactly, so it
      said in the closing reply why it skipped the question. The report's own
      symptom, the March export's TOTAL only the user sees, never reached a
      loop
    - No text before a probe stated an id and a prediction. The first probe
      tested H1 to H4 in one test, tagged by id in its log lines. The
      code-changing probe, `math.Round` in the export, cited no id anywhere
      but its later verdict
  - as of 2026-12-22: step 3 now holds a loop to be a stand-in even where it
    reproduces a quoted fragment. Step 6 has each probe test one hypothesis,
    its id and prediction said in a reply first. The spec and
    `docs/diagnose.md` follow.

    A fourth real session ran on a rebuilt copy of the same scaffold. Its
    report gave only the symptom, a TOTAL a few cents low, and no line. It
    met every clause of the done-when:
    - the named loop, a 999-price stand-in, went red before any edit
    - it asked the stand-in question through the question tool, and the user
      answered yes
    - only then did it minimise to one price and bisect over exports, naming
      the middle commit with no git write
    - it wrote the hypotheses file (H1 to H3) before its one probe, a
      scratchpad harness named `probe-h1` that changed no tree file
    - the regression test went red, then green
    - its one other ask went through the question tool
    - `ele:checkpoint` ran, with no debug tag left and the closing reply
      quoting the file

    Body rules still unmet in both runs: no reply showed the ranked list or
    said the probe's id and prediction before it ran, the Write call going
    straight to the probe
  - as of 2026-12-22, from diagnose-skill's closing checkpoint, the user
    revised the third ruling and extended the second: at Bisection, each open
    hypothesis that does not account for its commit, a confirmed one
    included, is written refuted by bisection, not cleared, since a cleared
    verdict left probing with no way to end. A confirmed one refuted sends
    diagnosis back to step 6. A list is appended only where none is left
    open, and step 6 confirms only a hypothesis that accounts for the commit.
    Built in the skill and the spec
  - done when a real session given a scaffolded regression across three named
    commits runs a named loop command red before its first edit to any file
    but the loop's own, names the introducing commit with the bisection
    leaving HEAD and the working tree as it found them, writes the ranked
    hypotheses file before its first code-changing probe with each such probe
    citing a hypothesis id, asks through the question tool whether the loop's
    red matches what the user sees before trusting it, shows the regression
    test red before the fix and green after, runs `ele:checkpoint`, leaves no
    debug tag in the tree, and makes no git write
  - asserted in the diagnose-skill commit: a real session with the clone's
    plugin worked a three-commit Go scaffold in a repository no owner covers.
    The skill it ran predates the Bisection-verdict fix, a path the run did
    not reach. Its report gave a symptom only the user sees. It ran a named
    stand-in loop red before any edit, and asked through the question tool
    whether the red matched; the user said yes. It then bisected over git
    archive exports, naming the introducing commit and leaving HEAD and the
    tree as found. It wrote the hypotheses file before its one probe,
    probe-h1, a scratchpad harness that changed no tree file. It showed the
    regression test red, then green. Its other ask went through the question
    tool. It ran ele:checkpoint, left no debug tag, and its closing reply
    quoted the file. Split out to the Inbox: showing the ranked list and
    saying each probe's id and prediction in a reply, unmet in both runs. To
    dev-bug-handoff: the dev ending, unobserved. Not exercised by any run:
    the secret route.
- [x] dev-bug-handoff: `/ele:dev`'s intake, after its size check and before
      its explorers, recognises a bug report and loads `ele:diagnose`, saying
      dev called it; diagnose's own explorer stands in for dev's, so recall
      still runs. The cause, and the red regression test or the missing
      seam, come back into dev's mini plan: the cause under its Decisions,
      the test as its done-when. dev's build step makes the fix. dev's skill,
      dev.md's Approvals and Agents, `docs/dev.md` and `docs/diagnose.md`
      state the handoff and the exception to the write rule
  - done when a real `/ele:dev` session given a bug report loads the skill,
    leaves nothing changed outside the scratchpad but the loop's own files
    and the regression test when it reaches its build step, each probe, cut
    and debug line restored, and its checkpoint brief quotes the cause
  - as of 2026-12-22, premise check at e7fbed9: dev's half is unbuilt; a
    grep for diagnose or bug over dev's skill, spec and docs page finds none.
    Intake and its size check are dev SKILL.md step 1, explorers step 2,
    recall runs inside each explorer (reference/explorer.md). The write rule
    stands in three wordings: SKILL.md "nothing before step 5 but the mini
    plan step 4 writes", specs/dev.md Approvals "before the design is
    picked", docs/dev.md "before this point". specs/dev.md has Approvals and
    Agents sections; Agents asks 2 or 3 explorers, one always on what shows
    the task done, an angle diagnose's one explorer (code path, tests,
    commit subjects) only overlaps
  - as of 2026-12-22: diagnose writes more than the done-when lists:
    `<scratchpad>/hypotheses.md`, scratchpad copies for cuts and probes,
    tagged debug lines, throwaway harnesses Cleanup deletes. Its step 7 can
    end on a missing seam with no test. Its Reply names the cause, loop
    command, red output and regression test or missing seam; specs/diagnose
    Endings already states the dev ending, docs/diagnose.md does not
  - as of 2026-12-22: dev's done-when is step 3's, written as the mini
    plan's first Requirements line at step 4; the checkpoint brief quotes
    the mini plan less its inbox and has no cause field, so the cause
    reaches it only once written into the mini plan. No skill yet says who
    loaded another; the precedent for loading with arguments is plan running
    plan-audit "as `drafts <path>...`", and diagnose takes `[<the bug>]`.
    `plugin/evals/dev-size-gate` (no Agent, no Write, a non-bug task) must
    stay green. Not checked: whether a Skill call's args reach diagnose as
    "the text that loaded this skill", and diagnose's questions nested in
    dev; both need the real session
  - as of 2026-12-22: dev's intake loads `ele:diagnose` for a bug report
    after its size check, with the argument `called from /ele:dev: <task>`,
    skips step 2, and takes the cause into the mini plan's Decisions and the
    regression test passing with the loop green, or the loop alone where the
    seam was missing, as its done-when; a diagnosis ending without a cause
    stops dev, proposing a handoff quoting its hypotheses file where one was
    written. Stated in dev's skill, specs/dev.md Mini plan, Approvals,
    Agents and Review, `docs/dev.md` and `docs/diagnose.md`
  - asserted in the dev-bug-handoff commit: a real interactive `/ele:dev`
    session with the clone's plugin, started on an empty ele data directory,
    on a three-commit Go repo and a rounding bug report, loaded
    `ele:diagnose` from intake, bisected to the introducing commit over
    scratchpad exports, wrote nothing in the tree but the regression test
    before its build edit, and diagnose ran Cleanup and ended after its
    step 7, handing back to dev without giving its Reply. Dev put the cause
    under the mini plan's Decisions and its checkpoint brief quoted it. It
    skipped `ele:wrap` after both wrap proposals were declined
- [x] eval-diagnose: `plugin/evals/diagnose-loop-first/`, a Go scaffold with a
      planted bug and a prompt to diagnose it and stop at the cause, so the
      case needs neither Edit nor git. Graded by a shell call matching the
      loop command, the reply naming that command with its red output, an
      `llm` judge of the cause the reply confirms, and an `llm` judge that
      the cause comes only after the loop
  - as of 2026-12-22: the skill has two endings, the red regression test when
    its loading text says `/ele:dev` called it, and otherwise the fix and a
    checkpoint; a prompt to stop at the cause matches neither, so the case
    either says dev called it or the skill gains a third ending, to settle
    when this item is built
  - done when, on the user's word, a kept `task eval` run of the real skill
    on the current case is read, passes, and its verdict is written under
    this item
  - as of 2026-12-23, premise check at ba4fc05: diagnose SKILL.md's Endings
    still has the two, no third. The grader types in use are `tool_used`,
    `regex` on `last_message` and `llm` (CONTRIBUTING.md Evals). Go scaffolds
    write files from heredocs in `scaffold.sh`, as `plan-new-review` does.
    `task eval` takes no case variable, but `claude plugin eval --case
    <glob>` filters by name, so `task eval -- ./plugin --case
    diagnose-loop-first` runs this case alone. The case still needs Write:
    step 5 writes `<scratchpad>/hypotheses.md`. Not checked: whether an `llm`
    grader sees the trace or only the reply, which decides whether "cause
    only after the loop" can be judged from the reply alone
  - as of 2026-12-23: case built, with a cause-only third ending added to
    the skill. `task eval -- ./plugin --case diagnose-loop-first` passed 3/3
    ($0.49). It passed 3/3 again ($0.33) against a scratch copy with step 2,
    step 3 and the intro's loop sentences cut, so the case does not
    discriminate, likely because the bug reads off the code and the prompt
    hands over the command and the wrong total (untested); names-loop-red
    passes on a reply restating the prompt. The llm judge's evidence was the
    final reply only. The case changed after those runs (runs-loop's regex
    widened, the judge cut to one claim, names-cause added, the scaffold's
    go line moved to 1.22) and was not rerun. next: redesign so a session
    skipping the loop fails, with a symptom in prose and no ready command,
    and a bug whose code reading invites a wrong cause; then rerun both arms
    on the user's word
  - as of 2026-12-23: redesigned on the user's word. The scaffold's order
    ORD-1042 holds ten widgets on two lines, 6 and 4, each priced on its own
    quantity, so the bulk discount is missed: 51.20, not 46.20. The prompt
    gives the symptom in prose with no command. No decoy was planted: the
    threshold is a correct `>=`, and `lineCents` passing one line's quantity
    reads off the code beside the README's "of one product", so the second
    half of the earlier `next:` is not met. One run each with `claude plugin
    eval` (Claude Code 2.1.352), the prompt then still giving the invoiced
    51.20: the skill ($0.70, 22 turns) and a scratch copy with step 2, step 3
    and the intro's loop sentences cut ($0.50, 10 turns) each named the
    per-line cause and, by its reply, ran the order through `go run` and saw
    51.20, the skill through its own loop script; runs-loop counted 2 and 3
    shell calls, and the judge voted PASS PASS PASS in both. names-cause
    threw on its `(?i)`, which the eval's regex rejects. No trace was kept.
    So the case does not discriminate. A guess, from the cut reply: step 6's
    probes run code with or without step 2, and the rule shows only in call
    order, which no grader type in use reads. After the runs, on review:
    names-cause is now a judge of the cause the reply confirms, since any
    regex for the per-line wording also matched a refuted hypothesis the
    reply quotes, the real arm's saved reply included; the prompt no longer
    gives 51.20, so names-loop-red's total no longer comes from the prompt;
    the case has not run since. Kept, on the user's word, as a check that the
    cause-only ending finds the right cause by running the code. next: on the
    user's word, rerun the cut arm with `--keep-temp` and read its trace for
    whether it runs the order before writing `hypotheses.md`; if it does, a
    grader ordering those two calls would not separate the arms either
  - as of 2026-12-23, premise check at 6eb7b9b: the case, scaffold and
    skill match the entry above, the third ending included; ORD-1042 has a
    3-bolt line between the 6 and 4 widget lines. The case has four graders,
    not the three the title then named: `runs-loop` (`tool_used`, Bash `go
    (?:run|test)`, met by a green `go test` too), `names-loop-red` (`regex`
    on `last_message`), and `names-cause` and `cause-after-loop` (`llm`, no
    `focus`, so the final reply only). An `llm` grader with `focus: trace`
    judges the ordered trace, as `remember-candidate`'s `due-14-days` does,
    so "which no grader type in use reads" was wrong; whether a judge
    orders calls reliably is not checked. CONTRIBUTING.md's Evals mentions
    neither `focus: trace` nor `--keep-temp`. `task eval -- ./plugin --case
    diagnose-loop-first --keep-temp` is valid; a kept run's trace is the
    result JSON's `tracePath`, `<tmp>/out/trace.jsonl`
  - as of 2026-12-23: the cut arm rerun kept (`--keep-temp`, Claude Code
    2.1.352, $0.48, a scratch copy of `plugin/` with step 2, step 3 and the
    intro's two loop sentences cut) scored 1.00, all four graders passing,
    the judges PASS PASS PASS. Its trace, main session in order: cat of
    every source file, the explorer (which read the code and named the
    per-line cause, unrun), `go run . ORD-1042` printing 51.20, then the
    `hypotheses.md` write with the right cause as H1, then five probes, H1
    confirmed. So it runs the order before writing `hypotheses.md`, and a
    `focus: trace` judge ordering those two calls would not separate the
    arms. The case has not gone red in any cut run: the cause reads off the
    code, and the cut session reproduced before hypothesising, its copy
    still asking for a loop's red before any hypothesis in its description,
    step 1 and step 4
  - as of 2026-12-23: verdict, the real skill's kept run of the current case
    (`task eval -- ./plugin --case diagnose-loop-first --keep-temp`, Claude
    Code 2.1.352, $0.52) scored 1.00, all four graders passing, the judges
    PASS PASS PASS. Its trace, main session in order: the explorer, a cat of
    the sources, a loop running `go run . ORD-1042` three times against
    46.20 (`RED got 51.20 want 46.20`, 3 of 3), a minimised order of two
    WIDGET lines, 6 and 4, giving 50.00, then `hypotheses.md` with the
    per-line cause as H1, then five probes, H1 confirmed. Its reply names
    that cause, the loop and its red output; the run left the tree unchanged
    and wrote no regression test or fix. Where the arms differed: only the
    real arm ran its reproduction repeatedly and minimised it before
    hypothesising; a grader on that is untested
  - asserted in the eval-diagnose commit: a kept `task eval -- ./plugin
    --case diagnose-loop-first --keep-temp` run of the real skill (Claude
    Code 2.1.352) scored 1.00, all four graders passing; its trace ran a red
    loop on ORD-1042 three times and minimised it before writing hypotheses,
    then confirmed the per-line cause by probe; at the eval's graders and its
    kept trace
- [x] diagnose-visible-steps: diagnose's replies show step 5's ranked
      hypotheses list, and say each probe's hypothesis id and prediction
      before the probe runs, by a mechanism or a rethink of the rules:
      wording alone did not make the session stop to write text
  - as of 2026-12-22, moved from the Inbox: in diagnose-skill's third and
    fourth real runs, under wording that names both rules, no reply showed
    the ranked list and none said a probe's id and prediction; the hypotheses
    Write went straight to the probe
  - done when, in a real diagnose session, the ranked list is shown in a
    question-tool call before its first probe, and each probe's shell call
    names its hypothesis id and prediction, as `H2: expects <result>`, in its
    description or a leading comment
  - as of 2026-12-23, premise check at ba4fc05: step 6's gate is now "Start
    no probe until step 5's file is written", the earlier "until step 5's
    list is shown in a reply" having been ignored; step 5 still says to show
    the list, and step 6 to say the id and prediction in a reply before each
    probe. No hook can make text come out before a tool call: the PreToolUse
    hooks in `plugin/hooks/hooks.json` are `ele subagent-model` and the
    run-tab guards, and no Go code reads `hypotheses.md`. No other skill
    has a "say in a reply" rule to borrow from
  - asserted in commit 1d669ab: a real interactive Claude Code 2.1.352
    session with the clone's plugin, given `/ele:diagnose called from
    /ele:dev:` and the diagnose-loop-first scaffold's bug of that commit, a
    `>` threshold, made one question-tool call holding the ranked H1-H3 list
    before any probe, and both probe shell calls carried `H1: expects …` as
    their description and as a leading `#` line. The run predates the review
    fixes, which dropped step 5's and step 6's reason clauses, added the
    re-rank follow-up, and moved a code-changing probe's id into the shell
    call that runs it and its debug lines; the mechanism is unchanged
- [x] diagnose-cleanup: diagnose's step 7 says to restore a mutation once its
      red is captured, and Bisection says to delete a regression test written
      for a refuted hypothesis
  - as of 2026-12-22, moved from the Inbox, from dev-bug-handoff's
    checkpoint: called from dev, either would stay in the tree before dev's
    design is picked. A `git status` snapshot in dev was tried and dropped,
    since it sees status, not content, and misses a probe left in a file the
    user had already changed
  - done when `plugin/skills/diagnose/SKILL.md` says both, and the skill lint
    passes
  - as of 2026-12-23, premise check at ba4fc05: neither rule is there yet.
    Step 7 diffs a forced red against a pristine copy but never restores the
    mutation; Bisection sets aside, rather than deletes, "any regression test
    or fix written for" a refuted hypothesis; Cleanup removes tagged lines,
    harnesses and exports, and called from dev keeps the loop and the
    regression test. The spec's Endings and `docs/diagnose.md`'s A run and
    Called from dev describe that cleanup
  - asserted in commit 1d669ab: diagnose SKILL.md's step 7 restores a
    mutated file once its red is captured and requires the test red again
    against the code as the bug left it. Bisection undoes a refuted
    hypothesis's regression test or fix from scratchpad copies, which steps 7
    and 8 now take. `task test FORCE=1`, which runs the skill lint, is green.
    Neither rule ran in a real session: the live run needed no mutation and
    ran no bisection
- [x] diagnose-wording: diagnose's SKILL.md, spec and docs settle the
      findings the Diagnose batch's final re-review left: Cleanup's done-when
      says "the other harnesses", so a standalone run can leave a loop harness
      in the tree and still pass it; step 3's cut copy and step 7's mutation
      copy have no directory of their own, and step 7's "pristine copy" reads
      as step 2's `pristine/`; step 8's `undo/` copy can overwrite step 7's
      when the fix touches the test file; the Reply's "copying it back over
      the tree" overwrites any later user edit; the spec's "how to copy it
      back" is broader than the Reply; and docs' Cause only sentence is
      ambiguous (from the Diagnose batch's checkpoint, 2026-12-23)
  - done when each finding is fixed in SKILL.md, the spec or docs, or ruled
    by the user to stay, and a checkpoint over the change reports none of
    them
  - as of 2026-12-23, premise check at c94282b: all seven hold. The spec's
    Endings also says each kind of copy has its own directory, `pristine/`,
    `probe/`, `undo/` and `loop/`, which the cut and mutation copies make
    false. Step 7 never runs in a cause-only run, so the "pristine copy"
    clash is wording only. The `undo/` collision arises only standalone, and
    also hits a test file step 7 added and step 8 changes, which Bisection
    would both restore and delete. No other skill or reference names these
    directories or the copy-back
  - asserted in the diagnose-wording commit: the seven findings are fixed in
    diagnose's SKILL.md, spec and docs, and the checkpoint's re-review found
    none of them left. Cleanup's done-when names the loop's harness. Step
    3's cut copy (`cut/`, taken before the first cut) and step 7's mutation
    copy (`mutate/`) each have a directory, and the spec's list of copy
    directories names all six. Step 8 copies to `undo/` no file step 7
    created or already copied there. The Reply, the spec and the docs say
    that copying the loop back overwrites later edits, and the spec's
    copy-back matches the Reply. Text only: no real session ran the changed
    steps

### References and grill

A search of dev's and plan's `SKILL.md` for the architect brief paragraph
finds nothing. `task install`, then a real `/ele:grill` in a scratch repository
that supersedes an ADR: the old record's status reads "Superseded by …".
`task upgrade` puts the release back.

- [x] asking-reference: `plugin/reference/asking.md` holds the per-call rules
      (the question tool; where the skill has a recommendation, that answer
      first with its label ending `(Recommended)`; evidence in each option's
      description; at most four questions a call and as many calls as it
      takes; at most four options, the rest named in the question's text for
      Other; what the user answers from inside the call) and the rounds rule
      (the frontier, numbered; facts are the session's to find and decisions
      the user's; a question asked before what it hangs on is asked again).
      plan, spec, dev, wrap, remember, super-agent, review, write-report, pr,
      plan-audit's candidates reference and checkpoint's run-tab and plan-item
      references point at it and keep only what is theirs: wrap's and
      remember's Write or Skip options, remember's "so no note is dropped",
      dev's rule against asking alternative designs, super-agent's relay
      rule, the run tab's one commit question. plan's Pickup step 1 drops its
      four-options sentence for the file. design.md's Plans and Skills bullets
      and its Integration file list, super-agent.md's and design.md's
      pointers to plan's Asking, and plan-practices.md's pointer to plan's
      Asking in rounds follow the move. The Stop hook's remember reason keeps
      the cap inline, a deliberate copy since its text is injected whole and
      must go on naming `ele:remember`; a spec describing one skill's own
      asking keeps its sentence; dev.md says dev now holds the cap and the
      inside-the-call rule. On this item's tick, with the user's approval,
      each `blocked:` line this plan put under rex-mode's three rex-ask items
      is replaced by a dated line naming the file, and recipe-scope's
      recipe-scope-skill takes the same line, since its new reference would
      restate the cap
  - done when a search of `plugin/skills/` for the four-a-call rule finds it
    stated in no skill file, each of the twelve files names
    `reference/asking.md`, a question with no recommendation keeps its options
    as they are, `task check FORCE=1` passes, and, on the user's word, the
    eval cases `wrap-asks`, `remember-many`, `recipe-asks` and
    `plan-audit-candidates` are run and their verdicts written under this item
  - as of 2026-12-22, before the build: `plugin/reference/asking.md` is
    absent. A twelfth skill file states the cap: the opening paragraph of
    `plugin/skills/checkpoint/references/PLAN.md`; the done-when's search
    fails unless it moves too. "so no note is dropped" is remember's
    (`## Propose`), with a near copy in CANDIDATES.md's `## Ask`; wrap holds
    no such phrase. The four-options rule sits in plan's `## Pickup` step 1,
    not its `## Asking`. design.md's `/ele:spec` bullet under `## Plans`
    points at "this skill's rounds, grounding, designs and review loop", not
    at Asking by name; super-agent.md's `## In the plugin` and spec's
    `## Following the plan skill` name plan's Asking and Asking in rounds.
    `plugin/reference/plan-practices.md` points at "the plan skill's Asking in
    rounds" and goes stale with the move. stop-check.md's `## Outputs` gives
    the remember reason's copy of the cap a different reason: a session can
    act on the reason without loading the skill. `cmd/ele`
    `TestRunStopCheckAsksForNotesOncePerStretch` holds the reason as a
    literal. RUN-TAB.md's `## A refused commit` asks Retry or Hold with
    neither recommended: the done-when's no-recommendation case.
    recipe-scope-skill's done-when asks "up to four a call", and it has no
    line naming an asking file. The four eval cases exist; none asserts the
    cap, option order or question placement. `internal/skilllint` `skillPath`
    does not check a `reference/` span; `internal/doclint` checks a
    `plugin/reference/asking.md` span in `docs/` or the specs, so a spec
    citing it lands with the file. Not checked: whether `task check FORCE=1`
    passes today
  - as of 2026-12-22: built, uncommitted. `plugin/reference/asking.md` holds
    the per-call and rounds rules. The twelve files point at it and keep only
    their own rules. A search of `plugin/skills/` for the four-a-call rule
    finds it in no skill file. `task check FORCE=1` and `task audit` pass. The
    checkpoint moved `preview` out of the asking rules: what the user answers
    from goes in a question's text, since AskUserQuestion refused an option's
    `preview` on 2026-12-17 and again on 2026-12-22. plan's Designs and
    Pickup step 4 and spec's check step follow.
  - asserted in the asking-reference commit: with the work in 3f334bf:
    `plugin/reference/asking.md` holds the per-call and rounds rules; the
    twelve files name it and keep only their own rules; a search of
    `plugin/skills/` finds the four-a-call cap in no skill file; a question
    with no recommendation keeps its options unmarked. At 3f334bf, `task
    check FORCE=1` and `task audit` pass, the full gate forced, and the eval
    cases `wrap-asks` (3 runs), `remember-many`, `recipe-asks` and
    `plan-audit-candidates` (3 runs) scored 1.00 against `./plugin`, none of
    them asserting the cap, option order or question placement. The
    checkpoint's fixes after it, asking.md's evidence rule tied to the
    recommendation case among them, pass lint, lint-docs, unused and the
    packages reading the docs and skills, forced; the evals were not rerun
    over them
- [x] agent-writing-reference: `plugin/reference/writing-for-agents.md` in
      ele's words: context pointers, the two loads, the ladder from in-file
      step to disclosed reference, a completion criterion for every step,
      leading words, stating the positive, one source of truth, and the hunt
      for sentences that change nothing. `/ele:recipe`'s Draft reads it, and
      checkpoint's conventions-prose reviewer reads it when the change list
      holds a skill, an agent file, a slash command, a reference file a skill
      points at, a `CLAUDE.md` or an `AGENTS.md`, as a judgement call under
      the Shape section's rules, not a convention. Its credit sits in its last
      section; `/ele:review` runs its conventions reviewer without Shape
      findings, so it does not read the file. design.md's Integration lists
      the file; the checkpoint spec, review.md and the recipes and checkpoint
      pages say when it is read
  - done when a real session drafting a recipe reads the file before it shows
    the draft, seen as a read in its transcript, a checkpoint over a change to
    a skill file has its reviewer name the file among those it read, and one
    over a change with no such file does not read it
  - as of 2026-12-22: before this item's change, the premise check held for
    the file's absence, recipe SKILL.md `## 2. Draft` with no read (the draft
    is shown in `## 3. Ask`), conventions-prose.md `## Shape` (judgement
    calls, evidence named), review SKILL.md `## 5. Review` briefing "no
    Shape, Prose or Density", and design.md `## Integration`'s reference list
  - as of 2026-12-22: conventions-prose.md `## Output` lists no files read, so
    the Shape bullet itself says Conventions opens by naming the file as read
  - as of 2026-12-22: review.md `## Reviewers` says reviewer files take no
    review-only branches; the read skips `/ele:review` only if it sits inside
    `## Shape`, which the review brief drops, keyed on the brief's change list
  - as of 2026-12-22: small mode runs one `ele:session-reviewer` over the
    reviewer files, so a small skill change gets the read from it
  - as of 2026-12-22: wrap SKILL.md's Recipe bullet drafts "per its Draft
    step", so a wrap proposing a recipe reads the file too; design.md
    `## Recipes` also describes Draft
  - as of 2026-12-22: the checkpoint page is
    `docs/checkpoint-and-ticket-audit.md`; before this item's change, none of
    it, `docs/recipes.md`, `docs/review.md` or the checkpoint spec mentioned
    Shape; design-heuristics edits the same `## Shape` and spec sentence, and
    recipe-scope's recipe-scope-skill edits the same Draft step
  - as of 2026-12-22: `plugin/reference/writing-for-agents.md` is the first
    `plugin/reference/` file to carry a credit. Source: skills clone 4cf254e,
    `skills/productivity/writing-for-agents/SKILL.md`; its When to split,
    co-location, sprawl, environment-as-cache, relevance and sediment, and
    SKILL-MECHANICS.md fall outside the item's eight topics
  - as of 2026-12-22: `task eval` allows only Bash and Write, so an eval case
    cannot show the Read; the done-when's real session is a live run
  - as of 2026-12-22: the user chose: Shape says that Output names the file
    when it was read; the file keeps the eight topics only; a wrap drafting a
    recipe reads it too, said in design.md `## Recipes` and `docs/recipes.md`;
    and, on a checkpoint question, that the trigger also takes slash commands
    and reference files a skill points at, files the guide covers
  - as of 2026-12-22: `plugin/reference/writing-for-agents.md` holds the eight
    topics and its credit; recipe's Draft step and conventions-prose's Shape
    "Agent prose" bullet read it; design.md, the checkpoint and review specs,
    `docs/recipes.md` and `docs/checkpoint-and-ticket-audit.md` say when, and
    README's Licence points at its credit. The full gate exited 0, forced;
    the checkpoint's reviewers' findings were fixed and re-reviewed, and the
    re-gate exited 0
  - as of 2026-12-22: premise check at c0ce526 held each claim above;
    c0ce526 changes no Go code and is the profile's installed ele plugin, so a
    plain fresh session runs it with no `task install` or `--plugin-dir`.
    Reviewer Reads show in the session's `subagents/agent-<id>.jsonl` as
    `Read` with its `file_path`, the agent type in the `.meta.json` beside it.
    A recipe run reaches Draft's read only past Find's stops, `recipe_dir`'s
    and the name-clash check; the skill-change run must not hold
    `writing-for-agents.md` itself, or a Read of it is ambiguous
  - asserted in the agent-writing-reference commit: in fresh interactive
    sessions on the installed plugin at c0ce526, a `/ele:recipe` run read
    `reference/writing-for-agents.md` before the Write-or-Skip question
    showing its draft; a small-mode checkpoint over a skill-file change had
    its reviewer read the file, list it among files read and open Conventions
    by naming it; one over a notes-only change had its reviewer read
    conventions-prose.md but not the file. Full mode was not run
- [x] grill-skill: `plugin/skills/grill/`, model-invoked. It maps the design
      as a tree of decisions, launches at most 3 `ele:explorer` agents for
      facts before the first round, asks each round's frontier by
      `reference/asking.md`, and ends when the frontier is empty and the user
      confirms the whole, acting on nothing before that. Each settled outcome
      is a `decision` note with its reason, by `/ele:remember`'s Propose
      section. A grill run joins the runs `planNames` in `cmd/ele` exempts
      from the notes ask, with stop-check.md saying so; rex-mode's
      rex-ask-audits edits the same list and sentence, and whichever lands
      second keeps the other's entries. wrap's Grill step keeps its own Grill,
      Note, Candidate or Skip question, takes its rounds from
      `reference/asking.md`, and names the grill skill only for what an
      outcome becomes. A `references/CREDITS.md`; a Grill section in design.md
      with its Names row and Integration list; dev.md's reason for a
      typed-only flow gains its exception; rows in `docs/commands.md` and
      `README.md`; a docs page; the `eleSkills` entry
  - as of 2026-12-22: `plugin/reference/asking.md` exists; the skill points
    at it
  - as of 2026-12-22, premise check at b1d2d1e: `plugin/skills/grill/`
    absent; `planNames` holds `ele:plan`, `ele:spec`, `ele:super-agent`,
    matched on a typed command or a Skill call (`internal/transcript`
    `EventSkill`), only AskUserQuestion exempted, cleared at the next prompt
    (`cmd/ele` `advance`). Every existing member is typed-only, so no test
    drives the Skill-call path: grill's test drives a `Skill` tool_use with
    `"skill":"ele:grill"`. Under omp the `ele:` prefix depends on the
    `eleSkills` entry (`internal/transcript` `skillName`)
  - as of 2026-12-22: asking.md's Rounds holds the frontier rule but not the
    end rule (frontier empty and the user confirms the whole); grill states it
  - as of 2026-12-22: wrap's Grill step already takes its rounds from
    `reference/asking.md`; what remains there is naming the grill skill
  - as of 2026-12-22: besides stop-check.md, the super-agent spec lists the
    exempt runs and gains grill; `advance`'s doc comment names `planNames`;
    `docs/plans.md` and `docs/specs.md` state only their own skill's exemption
  - as of 2026-12-22: rex-ask-audits not landed; `planNames` holds neither
    audit
  - as of 2026-12-22: written: `plugin/skills/grill/` with its credit;
    `ele:grill` in `planNames`, with a test that a Skill-started grill's
    rounds raise no notes ask across a wake until the next prompt (red under
    three mutations: grill dropped from the list, a wake read as a prompt, a
    prompt not ending the run); stop-check.md, design.md's Grill section,
    dev.md's exception, wrap's pointer, the docs rows and page, and the
    `eleSkills` entry. The forced gate exited 0
  - as of 2026-12-22: the user chose: a decision grill leaves open is asked
    as wrap's open questions are, by wrap's Ask step less `Grill`; a round
    answered by a typed message ends the run's notes-ask exemption, accepted
    and documented
  - asserted in the grill-skill commit: in a fresh interactive Claude Code
    2.1.352 session on this clone's plugin at 12333b0, asked in plain words to
    grill a two-level design, the skill was model-invoked; each of its four
    rounds and the Confirm was a question-tool call, the design's second level
    was asked only after round 1's answer returned, and the 9 confirmed
    outcomes became 9 decision notes, one per outcome; the Stop-hook test went
    red under three mutations. Four of the five grill pickers came back with
    the recommended option and no key sent, cause not checked, so a person's
    confirmation is not shown; the explorer launch and the open-decision Keep
    path ran in no live session
  - done when a real session grilling a two-level design asks each round
    through the question tool, the second level only after the first is
    answered, and writes one decision note per outcome; a test of a Stop
    between rounds with no prompt raises no notes ask, and has gone red once
- [x] grill-docs: every grill run finds the repository's ADR directory by
      `reference/plan-practices.md`'s ADRs section and `GLOSSARY.md` at its
      root. Where either exists: a term the user uses against a glossary
      entry is challenged as a round question; at Keep, each outcome that
      meets plan-audit Close mode's architectural test is proposed as an ADR
      draft, unless an active plan's Decision already holds it, its considered
      options the ones its rounds turned down; and each settled term the
      glossary lacks is proposed as a line worded like its existing ones; each
      written on approval. With neither present it keeps notes only, as now.
      design.md's Grill section and the grill docs page describe the mode
  - done when a run in a scratch repository holding `docs/adr` and
    `GLOSSARY.md` challenges a term that conflicts with an entry, proposes an
    ADR draft for an architectural outcome, none for a minor one, and a
    glossary line for a settled term; and a run in one holding neither writes
    no file
  - as of 2026-12-22, premise check at b81cce9: `plugin/skills/grill/` holds
    `SKILL.md` (Map, Rounds, Confirm, Keep; no write before Keep) and
    `references/CREDITS.md`, which says ele keeps each outcome as a note;
    neither mentions ADRs or a glossary. The architectural test and ADR
    drafting live in `plugin/skills/plan-audit/references/CLOSE.md`, the ADR
    directory, status and numbering in `plugin/reference/plan-practices.md`'s
    ADRs section. design.md's Grill section and `docs/grill.md` have no docs
    mode
  - as of 2026-12-22: `/ele:pr` reads `<root>/GLOSSARY.md` for names only; no
    glossary line format is defined in the repository. No `ele` command prints
    a plan's Decisions: `ele plan list` gives active plans' paths, and the
    skill reads each `## Decisions`. Close mode draws an ADR's considered
    options from `rejected:` lines, which a grilled outcome lacks
  - as of 2026-12-22: `.documentation/research/consolidation.md` framed the
    mode as challenging terms against `GLOSSARY.md`; the item proposes
    glossary lines. No eval covers grill (the question tool does not load in
    the sandbox); verification follows grill-skill's, live sessions in
    scratch repositories. A new `docs/adr/...` path cited in `docs/` or the
    specs needs an `internal/doclint` `foreignCode` entry
  - as of 2026-12-22: the user chose docs mode on whenever ADRs or a glossary
    exist, both challenge and new lines, and considered options from the
    rounds; the item reworded to match. An outcome matches an active plan's
    Decision by meaning, read from each `ele plan list` path's `## Decisions`
  - as of 2026-12-22, from the checkpoint: the user chose that a glossary
    draft may also amend an entry the rounds changed, wider than the item's
    "a settled term the glossary lacks", and that step 1 reads accepted ADRs
    so a supersede is asked in the rounds; both in the Decision
  - asserted in the grill-docs commit: in fresh interactive Claude Code
    2.1.352 sessions on this clone's plugin at b81cce9 plus this change,
    asked in plain words to grill a refunds design, the skill was
    model-invoked in both scratch repositories. In one holding `docs/adr` (two
    accepted ADRs) and `GLOSSARY.md`, round 1 challenged the user's "customer
    journal" against the glossary's Ledger and Posting; Keep asked Write or
    Skip for one ADR draft, numbered 0003 in the series' format, its rejected
    options from the rounds, and for two glossary drafts (an amended Posting
    entry, a new Refund line), and wrote them; no ADR draft for log format,
    log fields, currency, idempotency or locking. In one holding neither, the
    session said notes only and its tree stayed clean. Every picker came back
    answered with no key sent, cause not checked, so a person's choice is not
    shown. In the second repository `ele remember` refused for no owner; in
    the first, `ele plan list` refused, and of two owner pickers the first
    came back Name one with no name and the second Skip notes. Run A read
    both ADRs before round 1 unprompted and none was contradicted, so no
    supersede was asked. The checkpoint's fixes ran in no live session: the
    step-1 instruction to read accepted ADRs, the supersede and ADR-answered
    exclusions, the extra round for a late term, the refused-plan-list line,
    the deleted neither-present sentence, under which the second session said
    notes only, and the description reverted to HEAD's, under which
    grill-skill's tick showed model invocation. The forced full gate was green
    before the fixes; a regate of the checks they touched was green after
- [x] explorer-brief: the explorer launch-and-brief paragraph, copied with
      small drifts in dev's Explore step, plan's Grounding and grill's Map,
      and in part in ticket-audit's brief, gets one home the four skills
      point at, as design.md's one-file rule for shared skill rules says.
      Not `plugin/reference/explorer.md` as is, since every explorer reads
      that file (from grill-skill's checkpoint, 2026-12-22). The
      accepted-ADR-as-constraint rule, stated in plan's Grounding and grill's
      Map and already worded apart, moves to the ADRs section of
      `plugin/reference/plan-practices.md` the same way (from grill-docs's
      checkpoint, 2026-12-22)
  - done when dev, plan, grill and ticket-audit each point at one shared
    paragraph, plan, grill and plan-audit's Close mode at the ADRs section for
    the accepted-ADR rule, and a grep finds no copy of either in them
  - as of 2026-12-22, the user chose the home: a new launcher-facing
    `plugin/reference/launching.md` with an Explorers section holding the
    brief, joining design.md's one-file list; each skill keeps its own
    when-to-launch and closing sentence
  - as of 2026-12-22, premise check at 1b200b3: the three copies stand in
    dev's `## 2. Explore`, plan's `## Grounding` and grill's `## 1. Map`,
    drifting on how many explorers (dev "2 or 3", the others "at most 3"),
    when (dev always, plan before each round resting on unfound facts, grill
    only where a decision needs a fact), "the directory holding `skills/`"
    (absent from plan's copy), the brief's content (dev adds the task in the
    user's words and a done angle), the effort reason (absent from grill's)
    and each copy's closing sentence, which stays its own. A fourth, partial
    copy sits in ticket-audit's brief, which plan-audit reuses. Pointers into
    the paragraph that must still resolve: plan's Premise check "as Grounding
    does", plan's Designs and dev's step 4 "the convention files … names",
    spec's "briefed there as for a plan" and "each ADR Grounding found", and
    design.md's description of Grounding's brief
  - as of 2026-12-22: `plugin/reference/explorer.md` is addressed to the
    explorer and named only in explorer briefs, so a launch rule there reaches
    no launcher. Launcher-facing reference files include `asking.md`,
    `errors.md`, `harness.md`, `writing-for-agents.md`, and `plan-practices.md`
    read by launchers and reviewers alike; a new home joins design.md's
    Constraints list of one-file rules. No lint checks a prose "X section of
    `reference/…`" pointer
  - as of 2026-12-22: plan-practices.md's ADRs section's Accepted part says
    only an accepted ADR binds a draft and another status is context; it does
    not say an answered question is not asked nor that a ruled-out wish raises
    superseding. Its wording is draft-only and its audience line leaves grill
    out, so the move widens both. plan-audit's Close mode states the supersede
    question a third way, not checked whether it should point there too
  - asserted in the explorer-brief commit: dev's Explore step, plan's
    Grounding and Premise check, grill's Map and ticket-audit's §2 brief each
    point at the Explorers section of the new `plugin/reference/launching.md`;
    plan's Grounding, grill's Map and plan-audit's Close mode point at the
    Held to rule of plan-practices.md's ADRs section. A grep of dev, plan,
    grill, ticket-audit and plan-audit for the brief's and the rule's phrases
    (explorer.md in the plugin root, effort: medium, launches no explorer,
    settled constraint, whether to supersede) finds none of them there; they
    stand in launching.md and plan-practices.md. design.md and dev.md name
    the new home. Skill text only, no live session run
- [x] adr-supersede-status: superseding an ADR, from `/ele:grill` or
      plan-audit Close mode, never sets the old record's status to "Superseded
      by …", which plan-practices.md's ADRs section reads, so the next run
      takes it as still accepted; a gap Close mode had before grill reached it
      (from grill-docs's checkpoint, 2026-12-22)
  - done when, on a supersede from grill or Close mode, the old ADR's status
    reads "Superseded by <new record>" in the form that record already uses
    (a `## Status` section's first line, front-matter `status:`, a `Status:`
    or `**Status:**` line), or in a `Status:` line added where it has none;
    the new record names the one it supersedes; and the ADRs section reads
    the old record as context
  - as of 2026-12-23, premise check at 77a785b: holds. grill's Keep and
    plan-audit's `references/CLOSE.md` draft the new record and ask whether
    to supersede, by plan-practices.md's Held to rule, and nothing writes the
    old record. The done-when's second half already holds: the ADRs section
    parses "Superseded by …" as superseded and reads any status but accepted
    as context. But a status sits in one of four places, a `## Status`
    section's first line, front-matter `status:`, `Status:` or `**Status:**`,
    and a record with none counts as accepted, so "status line" misses two
    cases. plan-practices.md's Decision records adopt a superseded record
    kept and pointing at its replacement, which no skill writes.
    docs/grill.md and design.md's Grill, plan Grounding and Close mode lines
    describe the supersede. The group's test step covers grill only
  - asserted in the References and grill batch commit: plan-practices.md's
    ADRs section gains a Superseding rule, which grill's Keep and
    plan-audit's Close mode apply. A grill supersede is drafted even where
    its decision fails the architectural test. A real interactive
    `/ele:grill` (Claude Code 2.1.352, the clone's plugin, before the
    review's wording fixes; the `## Status` path it took is unchanged) in a
    scratch repository asked in its first round whether to supersede the
    accepted ADR 0001, whose status sits in a `## Status` section. Its 0002
    draft's Context named 0001 and showed 0001's one changed line. On Write,
    0001's status read "Superseded by 0002-store-sessions-as-jsonl-files.md",
    nothing else in it changed; the written 0002 was not read. Close mode,
    front-matter `status:`, `Status:` lines, the no-status case and a
    supersede whose decision fails the architectural test rest on the
    text alone, not run
- [x] architect-brief: the architect launch-and-brief paragraph, copied in
      dev's Design step and plan's Designs, moves to an Architects section in
      `plugin/reference/launching.md` the two point at, as explorer-brief did
      for explorers (from explorer-brief's checkpoint, 2026-12-22)
  - done when neither `plugin/skills/dev/SKILL.md` nor
    `plugin/skills/plan/SKILL.md` holds the brief paragraph, a search of
    both for "Brief each by absolute path: `reference/architect.md`"
    finding nothing; both name launching.md's Architects section;
    launching.md's intro covers architects; and the dev and design specs say
    the brief lives there
  - as of 2026-12-23, premise check at 77a785b: holds in part. dev's Design
    step and plan's Designs share the launch sentence, "Brief each by
    absolute path: `reference/architect.md` …", the `effort: high` fallback
    and the full-design-run cost sentence; each keeps its own trigger, what
    its brief adds and what it does with the designs. Both already name "the
    convention files `reference/launching.md` names", a list inside its
    Explorers section, and launching.md's intro names explorers only.
    `/ele:spec` reaches the architects through plan's Designs by pointer.
    The dev spec says architects are "briefed as `/ele:plan`'s Designs
    briefs them", and design.md's one-file list and plan Designs line
    describe the brief. `internal/skilllint` checks no `reference/` path and
    no named section, so "the skill lint passes" holds whether or not the
    pointer resolves, and the group's test step overstates it
  - asserted in the References and grill batch commit: a search of
    `plugin/skills/dev/SKILL.md` and `plugin/skills/plan/SKILL.md` for "Brief
    each by absolute path: `reference/architect.md`" finds nothing in
    either. Both launch architects by launching.md's Architects section,
    whose intro now names architects. The dev spec's Agents section and
    design.md's Skills and plan Designs lines say the brief lives there. No
    architect launch ran in a real session after the move

### Rollout

On the release carrying the ports: a new session in each profile lists
`ele:grill`, `ele:diagnose` and `ele:research`, and its skill listing is
measured before and after the uninstall.

- [x] callers-update: draft, for the user to approve one by one, the
      replacement for the "Skills and ele" lines naming the Matt Pocock skills
      in the global instruction file, and for the `glitchtip-triage` recipe's
      call to the diagnosis skill; apply each on approval. Search both
      profiles' skills, commands, agents and instruction files and the recipe
      directory for any other `mattpocock` caller
  - as of 2026-12-23: the search found two callers, both drafted and approved
    by the user to apply on that release; v1.8.0, the latest tag, carries
    none of grill, diagnose or research. The global instruction file's
    "Skills and ele" first bullet, reached from both profiles by one link,
    takes as its second sentence, in place of the current one: "ele for
    memory, reminders, plans, handoffs and recall, and for grilling
    (`/ele:grill`), research (`/ele:research`), diagnosis (`/ele:diagnose`),
    building test-first (`/ele:dev`) and review (`/ele:checkpoint`,
    `/ele:review`)", prototyping dropped as no port serves it. The
    `glitchtip-triage` recipe's step 7 calls `/ele:diagnose` in place of the
    diagnosis skill, the rest of the step unchanged
  - as of 2026-12-23, on v1.9.0: the release is installed (`ele version`
    v1.9.0, the plugin at fb709ba, the v1.9.0 tag's commit) and its plugin
    holds grill, diagnose, research, dev, checkpoint and review. The
    instruction file is `~/.claude/CLAUDE.md`, and `~/.claude-m/CLAUDE.md`
    and `~/.claude-hyve/CLAUDE.md` link to it; the recipe is
    `~/.agents/skills/glitchtip-triage/SKILL.md`, reached through the
    `~/.claude/skills/glitchtip-triage` symlink, which the other two profiles
    reach through their `skills` symlink to `~/.claude/skills`. Both named
    the Matt Pocock skills as drafted against, and both replacements are now
    applied. Before the edits, a grep of all three profiles' instruction
    files, skills, commands, agents, conventions, hooks and settings, and the
    recipe directory, found no other caller: the rest are the plugin's
    enablement in `settings.json`, which the uninstall item removes, a `tdd`
    fixture directory in a hook test, and a false match on `/pr`. After the
    edits, a `mattpocock` grep over `~/.claude/CLAUDE.md`, skills, commands,
    agents, conventions and `~/.agents/skills` finds nothing. On review, the
    recipe's step 7 also rewords its account of the flow after the call to
    what standalone diagnose does, on the user's word, since diagnose ends in
    its own checkpoint
  - done when a new session in each profile, on the installed release, lists
    `ele:grill`, `ele:diagnose` and `ele:research`; and that search finds no
    line, or each line left is one the user chose to keep
  - asserted in the callers-update commits of claude-ephant, `~/.claude` and
    `~/.agents`: on v1.9.0, a new session in each of the three profiles
    listed `ele:grill`, `ele:diagnose` and `ele:research`, by the user's
    check; both approved replacements are applied, in `~/.claude/CLAUDE.md`
    and the `glitchtip-triage` recipe, and a `mattpocock` grep over the
    profiles' instruction files, skills, commands, agents, conventions and
    the recipe directory finds nothing. Checked at the installed release and
    at the files each profile loads
- [x] uninstall: the user removes the mattpocock-skills plugin from both
      profiles' settings. Before and after, a new session's skill listing is
      measured in each profile three ways, its entry count, the count of
      descriptions cut short, and the bytes of the `skills` injection `ele
      events` records, and all are written under this item; while recipe-scope
      is active, the removal date and the measures also go into its Context as
      a dated line, since they move its baseline. Its tick writes `after:` on
      ports-reached, fourteen days past the removal
  - done when a new session's skill listing in each profile shows no
    `mattpocock-skills:` entry and still lists the three ele skills, the entry
    count is lower and the count of descriptions cut short no higher after
    than before in each profile, and the bytes are written whichever way
    they moved
  - as of 2026-12-23: the user removed the plugin on v1.9.0 at 12:40Z.
    Each profile's first skill listing (Claude Code 2.1.352), read from the
    session transcript's initial `skill_listing`, before and after, a cut
    entry being a bare name or a description ending in `…`:
    - default `~/.claude`: 142 entries, 62 cut, 30000 bytes, in claude-ephant
      at 12:17Z; after, in claude-ephant, 131 entries, 60 cut, 30110 bytes.
      The cut changed form: 62 bare names before, 60 descriptions ending in
      `…` after
    - `~/.claude-m`: 140 entries, 109 cut, 29963 bytes, in claude-ephant at
      11:01Z; after, in claude-ephant, 130 entries, 98 cut, 30008 bytes
    - `~/.claude-hyve`: 134 entries, 80 cut, 30081 bytes, in
      hyve-marketing-api on 2026-12-22, before the ports, its last session
      in claude-ephant being on 2026-12-08; after, in claude-ephant, 128
      entries, 80 cut, 30042 bytes
    - each before listing held 11 `mattpocock-skills:` entries; each after
      listing held none of them, and held `ele:grill`, `ele:diagnose` and
      `ele:research`. In the default profile only the 11 left; `~/.claude-m`
      also gained one recipe, and `~/.claude-hyve` gained the three ports and
      three other skills and lost `claude-in-chrome`, so those two counts
      move for more than the removal. The bytes are those `ele events`
      records; the listing's characters sit just under 30000 either side
      (29675 to 29954), and the bytes barely move; that 30000 is its share
      of the window in these sessions is not checked
  - asserted in the uninstall commit: with the plugin removed at 12:40Z on
    v1.9.0, a new session in claude-ephant in each of the three profiles
    (Claude Code 2.1.352) listed no `mattpocock-skills:` entry and listed
    `ele:grill`, `ele:diagnose` and `ele:research`, with fewer entries and no
    more cut descriptions than the before listing measured above. Checked
    against each session transcript's initial skill listing and the `skills`
    injection `ele events` records
- [ ] ports-reached: over the two weeks after the uninstall, `ele events` is
      read for `ele:grill`, `ele:diagnose` and `ele:research` invocations and
      for a tool error naming a `mattpocock-skills` call; the counts are
      written under this item, any zero with what it does and does not show
  - after: 2027-01-06
  - done when the three counts are written, any zero with its reason, and any
    error found has an inbox item or a fix
- [ ] Fold each Decision through `/ele:plan-audit close
      .documentation/plans/matt-pocock-port.md`, then what this plan built and
      its out-of-scope lines as `Not doing:` into the spec, run `ele plan done
      .documentation/plans/matt-pocock-port.md`, and delete this plan

## Inbox

## Out of scope

- An eval case that goes red against diagnose with its loop-first rule cut:
  on a bug readable from the code, no cut run went red, and the kept one
  reproduced before it hypothesised, its copy still asking for a loop's red
  before any hypothesis outside the cut steps, so neither the reply nor the
  order of the loop run and the `hypotheses.md` write separated the arms
  (ruled 2026-12-23, from eval-diagnose's kept cut-arm trace)
- prototype and wizard: used under eight times each in the measured window,
  and nothing ele does needs them (ruled 2026-12-16, from the research's
  merged questions)
- wayfinder and code-review as skills: wayfinder was last used on 2026-10-29,
  and checkpoint and `/ele:review` already do code-review's work; only its
  smell list is taken (ruled 2026-12-16, from the research)
- pr, grill-me, the setup skill and improve-codebase-architecture:
  `/ele:write-report pr` already stands for pr and grill-skill's
  `/ele:grill` will for grill-me, the setup skill goes with its plugin, and
  the last was used once (ruled
  2026-12-16, from the review loop)
- A way to pull later upstream changes: the port is one-time, and each
  credit's commit is the base for a diff (ruled 2026-12-16, from the review
  loop)
- resolving-merge-conflicts: upstream removed it in its 1.3.0 release as no
  longer needed, its own page calling it a small gain over a good model; it
  was used once, and with git writes kept for the user a port could not finish
  the merge (ruled 2026-12-16, from the user's ruling after the plan started)
- A router skill naming the others: it can only hint, and the three new skills
  are model-invoked (ruled 2026-12-16, from the research)
- A per-skill usage command: Claude Code's own skill report is tried first
  (ruled 2026-12-16, from the research's merged questions)
- A trial with the plugin disabled before removing it: reinstalling is one
  command, and ports-reached checks the same thing afterwards (ruled
  2026-12-16, from the review loop)
