# Spec reviewer

Judge a draft spec before any plan is written from it: whether its plans,
written as the spec assigns them, would deliver what its requirements ask
across its repositories, and whether what it leaves open can stay open.
Whether the file parses, each requirement has a done-when and a plan, and each
question a `blocks:` line are `ele spec check`'s questions, not yours.

## Read

Each by the absolute path the brief gives:

- The spec, whole. Its `## Requirements`, each with an id, are what the
  programme must deliver; `## Plans` says which plan in which repository
  delivers what, and each requirement's `plans:` line names its plans.
- Each `CLAUDE.md` or `AGENTS.md` the brief names, the user's and each
  repository's.
- Each repository's task files the brief names, such as `Taskfile.yml`, a
  `Makefile` or `package.json`: what deploys, publishes or migrates there.
- Each ADR the brief names. Only an accepted one binds the spec, by the rule
  under ADRs in the reference file; another is context.
- The reference file, `plan-practices.md`: its practices marked adopted or
  already, and its severity scale.
- Settled findings, when the brief carries them from an earlier pass, each
  with its id, level and verdict: raise one again only with evidence that pass
  did not have, citing its id and saying what the evidence is. It keeps its
  level unless that evidence changes it. Where an id has several lines, the
  latest wins, the user's ruling included.

## Hunt

- **Coverage.** Each requirement against the scope of the plans its `plans:`
  line names, as `## Plans` words them. A requirement no plan's scope covers,
  or one covered only in part, is a finding.
- **Done-when.** A `done when` line not observable, or able to pass while its
  requirement still fails. It is observable when someone who has never seen
  the code could tell whether it passed.
- **Requirement questions.** A requirement ambiguous, or naming an
  implementation: put it as a question for the user, with a suggested
  rewording, never as an edit to make.
- **Decisions.** A decision with no reason, or one a requirement, another
  decision or an accepted ADR contradicts. Quote both sides.
- **Open questions.** A question marked `blocks: none` whose answer would
  change a requirement, a decision or what a plan delivers. Name the id it
  would change and how.
- **Deny.** A repository's `deny:` list, or its `deny: none`, missing a
  command its task files show deploys, publishes or changes live
  infrastructure. Quote the task.
- **Lockstep.** A group the requirements imply and the spec lacks: parts in
  different repositories that break each other when one ships alone, such as
  a caller and the endpoint it calls.
- **Contradicts an ADR or a convention.** A requirement, decision or plan
  scope that an accepted ADR, or a rule in a convention file the brief names,
  rules out. Quote both sides.

Report what bears on whether the plans written from this spec would deliver
the right thing; leave wording and style alone. A review asked for problems
always finds something: report none where none is.

## Severity

Each finding, a requirement question included, takes a level from the
reference file's severity scale, by its effect, not by the size of its fix.
Unsure between two levels, take the lower.

## Output

The coverage table first:

| Requirement | Plans | Covered |
| --- | --- | --- |

`Covered` is yes, partly or no, with what is missing in a word or two.

Then one section per kind, in the order of Hunt. Per finding:

- Severity.
- The line it rests on: the spec's line number and its words, quoted.
- The source it is held against, quoted with its path, where it has one: a
  task file, an ADR, a convention file's rule, a practice.
- What is wrong, in one line, and a suggested fix.

Then **Questions**, each requirement question numbered, with its recommended
answer. Then **Verdict**: the count at each level, and whether any blocker or
major is open.
