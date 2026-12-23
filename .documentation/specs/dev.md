# Dev

`/ele:dev <task>` takes one development task too small for a plan from intake
to checkpoint in one session. A task too small for a plan otherwise gets none of
ele's structure: no agreed done-when, no grounding before questions, and no
reviewer checking the change against what was asked. The shape, explore in
parallel subagents, ask, compare designs from separate architects, build,
review, is the feature-dev plugin's `/feature-dev`, put in ele's own words and
tools, since another plugin's names change between versions.

## Size

- A task needing more than one done-when, or more than one session, stops at
  intake: dev tells the user to run `/ele:plan new <name>`, since `/ele:plan`
  is invoked only by the user
- It stops the same way in the question rounds, on a done-when the explorers'
  findings show would need to be two or on an answer that splits the task:
  the size check at intake sees only the task's wording
- A size stop proposes no handoff: `/ele:plan new` launches its own explorers
  before its first round, so what dev's explorers found would only aim their
  briefs, and a handoff holds three lines. Follow-ups held for the mini plan's
  inbox are still proposed, since no mini plan is written to keep them
- Dev writes no plan file in the repository. A task that needs no plan would
  otherwise leave one to close and delete
- Dev is the lowest of three levels: `/ele:plan` above it for work that spans
  sessions, and `/ele:spec` with `/ele:super-agent` above that for a programme
  across plans; [super-agent.md](super-agent.md), Levels, has when each fits.
  Dev names only the level next above it, since a task too big for one
  session is first a plan, and `/ele:plan new` is where work that spans
  repositories is pointed at a spec

## Mini plan

- Once the design is settled, dev writes what was agreed to a mini plan in the
  session scratchpad: `## Ask`, the task in the user's words; `## Requirements`,
  numbered, the done-when and each answer the user gave; `## Decisions`, for a
  bug the cause diagnosis confirmed, then the design, the seams its tests sit
  at, and each design turned down with its reason; and `## Inbox`, follow-ups
  found while building or reviewing. The checkpoint's comparison of what was
  built against what was asked needs every answer, and the conversation alone
  loses them to compaction; a session that compacted re-reads the file
- The scratchpad, not the repository: a file there is nothing to commit, close
  or delete, and is never on the checkpoint's change list. Not doing: a file in
  the repository, deleted at wrap or kept, since one is a plan to close and the
  other a claim about code that goes stale
- Work found that the task does not take goes under `## Inbox`, never done
  unasked or only said; at wrap, or at a mid-task stop, each line is proposed
  as deferred work, an active plan's inbox item or a plan candidate, the dated
  reminder wrap writes, since the scratchpad ends with the session. Proposed
  together, not one by one, so the build and review run uninterrupted; a
  session ended with neither loses them
- The checkpoint's brief quotes the mini plan less its inbox: an inbox line is
  work the task left out, and quoted as asked it would read as missing
- The seams are written into the mini plan's Decisions with the design, each
  public interface a test crosses with what a test there catches and misses,
  so testing lands where the design puts its interfaces and the checkpoint's
  spec reviewer reads them as asked. Not doing: confirming the seams in a
  question of their own, as mattpocock-skills' `tdd` does: they follow from
  the design, and a further question delays the build
- The build works in slices, one seam, one test and the code it needs, each
  test run before the next is written: tests written in bulk ahead of the code
  check the shape imagined for it. It requires no test seen failing first; the
  checkpoint mutates the code each new or changed test covers, which is what
  shows a test can fail. `plugin/reference/plan-practices.md` rejects
  test-first as a plan's order, since what counts is a test that can fail, and
  leaves test seams to when an item is built; dev's seams are that choice, and
  the slices an order for the build, not for a plan

## Approvals

- Three, then the build: the user confirms the done-when, the answers to the
  question rounds, and the design where there is a real choice. After the last,
  the build runs unasked
- Nothing is edited or written before the design is picked, but the mini plan
  in the scratchpad and, for a bug, what `ele:diagnose` writes: what is built
  before then is the design chosen for the user. Diagnosis is the exception
  because its loop and red regression test are evidence, not design.
  Diagnosis's own steps restore its probes and cuts from scratchpad copies and
  its cleanup removes its debug lines, so the fix is never among what it
  leaves. Not doing: a tree check of dev's own after diagnosis, since
  restoring what diagnosis touched is diagnosis's rule, kept in one place; a
  gap in it is fixed there
- A task reporting a bug is diagnosed at intake, after the size check, by
  loading `ele:diagnose` with an argument saying `/ele:dev` called it, so
  diagnosis ends at the cause and the red regression test or missing seam
  and hands both back: a fix needing a design choice then gets dev's questions
  and architects. The done-when becomes the test passing, where there is one,
  and the loop green; the cause goes in the mini plan's Decisions, which the
  checkpoint's brief quotes. A premise answer that makes the report behaviour
  to add sends dev on to its explorers as for any task; one that makes it no
  bug stops dev, and one that makes it two bugs stops it as a size stop. Not
  doing: diagnosing after the questions, since the questions and the design
  rest on the cause
- A real choice is two or more designs that each meet the done-when and differ
  in what the change costs or leaves behind: its files, its interfaces, its
  behaviour beyond the done-when. With none, dev states the one design and goes
  on
- The done-when is proposed in the first question round, after the explorers
  report, not at intake: before them its recommendation could rest only on the
  task's wording, and which tests exist or which page describes the behaviour
  is theirs to find
- The done-when names the outcome, never the mechanism, so it holds whichever
  design is picked
- Questions run in rounds as `plugin/reference/asking.md`'s Rounds says, with
  one narrowing: facts are the explorers' to find, so the user is asked for
  decisions only, never for a fact
- A question whose answers are alternative designs is never asked in the
  rounds: it goes to the design step, where the architects design each side.
  Answered in a round, it leaves the design step nothing to weigh and the
  architects never run
- Each question's recommended answer is its first option, labelled
  `(Recommended)`, and each option's description carries its evidence: a file
  and identifier the explorers cited, a recall finding, or a convention. A
  recommendation in the question text alone leaves the options unranked, and
  one resting on the task's wording alone gives the user nothing to weigh. A
  question the findings cannot ground gets another explorer first
- Every question follows `plugin/reference/asking.md`, so dev also holds the
  file's four-a-call cap and puts what the user answers from inside the call
- The design step always says whether there is a real choice and names the
  design, so the mini plan has a design to record and a session cannot pass
  from the answers to its first edit with neither

## Agents

- 2 or 3 `ele:explorer` agents, one per angle, in one message, before dev reads
  any code: a session that reads the code itself launches no explorer, and so
  runs no recall. Each is briefed by `plugin/reference/launching.md`'s
  Explorers section, plus the task in the user's words
- For a diagnosed bug, diagnosis's one explorer stands in for these, so recall
  still runs: launched after diagnosis, dev's would re-read what its loop and
  probes already settled
- 2 `ele:architect` agents only where the design is a real choice, each under a
  constraint pulling it its own way. Each is briefed by
  `plugin/reference/launching.md`'s Architects section, plus the task in the
  user's words, the done-when, the answers and the explorers' findings, or
  for a diagnosed bug diagnosis's Reply. None otherwise, since each is a
  full design run, on the architect's configured model, opus by default
- Where an agent type is not listed, as in a session started before a plugin
  update, dev launches `general-purpose` with the same brief, passing the
  agent file's effort, `medium` for an explorer and `high` for an architect,
  so the stand-in does not take the session's

## Review

- `ele:checkpoint` reviews the change. Its brief quotes the mini plan whole,
  less its inbox, as what was asked: the done-when alone would leave every file
  the design touches reading as unasked, and an answer left out is never
  checked. The spec reviewer gives each numbered requirement its own verdict
- The mini plan's Decisions are proposed as one `decision` note through
  `/ele:remember` on every run: the design built and, where dev weighed
  designs, each rejected with its reason, so a run with no real choice still
  leaves its design on record
- Dev then runs `ele:wrap`. The user typing `/ele:dev` is the ask wrap's own
  description requires; wrap still asks before a recipe, before an open
  question, a plan candidate and a decision superseding a candidate unless an
  answer the user already gave in the session covers it, and, unless
  `auto_note_writes` is on, before each other note and handoff it writes; asking "wrap up now?" after the
  checkpoint would ask again what typing `/ele:dev` already asked
- A session stopping before the checkpoint, by the user's word or because the
  task is blocked, proposes `/ele:handoff`, quoting the task, the done-when and
  the chosen design and saying the answers are to be confirmed again: the
  session after `/clear` has its own scratchpad, and a handoff names no path
  in one. A size stop proposes none, as Size says
- A diagnosis ending without a confirmed cause, with no loop or a second
  hypotheses list refuted, stops dev the same way. Its handoff quotes the
  task, the loop command if any, the hypotheses file whole where one was
  written, and what was tried, in place of a done-when and design that do not
  yet exist

## In the plugin

- `plugin/skills/dev/SKILL.md`, `disable-model-invocation: true`: a flow
  launching several agents should not start itself, as `/ele:plan` does not.
  `/ele:grill` is the exception: asked to grill, the user has already chosen
  the flow, and it acts on nothing before they confirm
- The agents are `ele:explorer` and `ele:architect`, their roles in
  `plugin/reference/explorer.md` and `plugin/reference/architect.md`
- `plugin/evals/dev-size-gate` hands dev a task spanning several sessions and
  grades its reply for `/ele:plan new` and its trace for no Agent launch and
  no Write, Edit not being granted there: intake's size check is the one stop
  an eval can reach, since every later one follows a question round
- Not doing: calling feature-dev's skill or agents. ele would depend on that
  plugin, and its names change between versions
- Not doing: an eval of the question rounds. AskUserQuestion does not load in
  the eval sandbox (as of 2026-10-29), so an eval case cannot answer them
