---
argument-hint: "[new <name> | plans <spec> | check [<spec>] | adopt <plan>]"
description: Write a cross-repository spec and gate it ready; write a new one, turn a ready one into a plan per repository, check one, or adopt plans already under way.
disable-model-invocation: true
name: spec
---

# Spec

A spec is the level above a plan: a `kind: spec` Markdown file under `.documentation/specs/` in the coordinating repository, the one the programme is planned from. It says what a programme must deliver across repositories and which plan in which repository delivers each part. Work in one repository needs no spec to be planned: `/ele:plan new <name>` plans it, and `adopt` gives one such plan a spec of its own where a run needs one. With no argument, follow Pickup.

Tool and path names follow `reference/harness.md` in the plugin root.

The format is `references/template.md`:

- Front matter: `kind: spec` and `created`, nothing else
- `## Requirements`: what must be delivered, in the user's words, each led by an id, `R1:`, with a `done when` line saying what will be observable and a `plans:` line naming the plans under `## Plans` that deliver it. Only the user changes a requirement's words or its done-when
- `## Decisions`: what the plans rely on, each led by an id, `D1:`, with its reason and a `rejected: <option>, because …` line for each option turned down
- `## Plans`: one entry a plan, `<project>/<plan>`, with what it delivers: `<project>` is the repository's folder name and `<plan>` the plan's file name without `.md`, both as a plan's `blocked:` writes them. One plan a repository, unless parts of its work ship apart. Under one of a repository's plans go its `deny:` lines, each a command glob no run tab may run there, such as `task deploy*`, or `deny: none` where it has nothing to deny: a repository with neither is not ready to run
- `## Lockstep`: groups of items that must ship together, `<group>: <project>/<plan>/<item>, …`, each item named as its plan will name it. May be empty or absent
- `## Open questions`: what is still open, each led by an id, `Q1:`, with a `blocks:` line naming the ids its answer could change, or `none; <why>`. May be empty or absent
- An item is a `-` line at the left margin with its body lines indented under it; ele reads no other spelling

`ele spec check <path>` is the gate, never your judgement. A spec is ready to plan when the command prints the line `Spec <path>: ready to plan.` and exits 0, and ready to run when `ele spec check --run <path>` also prints the line `Spec <path>: ready to run.` and exits 0. A line `Spec <path>: not ready to plan, <n problems>.` or `Spec <path>: not ready to run, <n problems>.`, its problems under it and the exit code 1, is a refusal, whatever the spec's text looks like. Below, `…: ready to plan.` and `…: ready to run.` stand for those two whole lines. Report what the command printed. It checks the path inside the working directory's checkout, so run it from the coordinating repository. A spec ready to run is worked by `/ele:super-agent <spec>`, which the user runs: wherever a step below reaches `…: ready to run.`, name it as the next step, never the `ele run` commands it drives.

## Following the plan skill

Every question this skill asks follows `reference/asking.md` in the plugin root. Asking in rounds, Grounding, Designs and the Review loop are `plan/SKILL.md`'s, in the skills directory holding this skill's base directory. Read those sections there and follow them. In `new`, the spec stands where they say a plan or a draft, and `new` here where they say `new` or `convert`; `plans` runs `convert` there, with the differences its step 2 lists; `adopt` asks in rounds as `reference/asking.md` says, and grounds nothing, since it reads plans already written. Explorers and architects are briefed there as for a plan, an explorer's angle being a repository the programme touches, its checkout a sibling of this one or asked of the user: at most 3 explorers before a round, as Grounding says, the repositories left over explored before a later round.

A question about what the user wants included carries its recommended answer first too, and none is asked open. A question the user leaves unanswered goes into `## Open questions` with a `blocks:` line naming each id its answer could change.

In `new`, and only there, the Review loop differs in four steps and its end round:

- **Audit** is `ele spec check <path>` on the draft spec, each problem it prints a finding at the level blocker; the `ele:plan-audit` skill is not run, since no plan exists yet
- **Review** launches one `ele:plan-reviewer` agent, briefed by absolute path only: `reviewers/spec.md` beside this file, the reviewer file to follow; the spec; the user's global instructions; the `CLAUDE.md` or `AGENTS.md` and the task files, such as `Taskfile.yml`, a `Makefile` or `package.json`, of each repository under `## Plans` whose checkout is known; each ADR Grounding found; `reference/plan-practices.md`; and from pass 2 the settled file
- **Revise** runs `ele spec check <path>` in place of `ele plan check`. The loop never edits a requirement's words or its done-when, as it never edits a plan's `## Requirements`, and it never writes or edits a `blocks:` line: a finding against one is `open`, as one against a requirement is, since what a question blocks is the user's ruling
- **Answers**, in Ask and the end round: one that changes a requirement, its done-when or a `blocks:` line is the user's edit. A finding the user leaves unanswered in the end round, a `deferred` one asked again included, goes into `## Open questions` with the `blocks:` line the user rules in that round; then `ele spec check <path>`, and where it names one as blocking, `new` stops as step 3 does on a question left unanswered

## new <name>

1. Ground the rounds, then settle in rounds whatever the conversation has not already settled: the why; the requirements, each with its id and done-when; the decisions, each with its reason and `rejected:` lines; the plans, one a repository; which plans deliver each requirement; each repository's `deny:` lines or `deny: none`; the lockstep groups; and each open question with the ids its answer could change. Done when the user has confirmed the whole, or has left a question unanswered and said so
2. Write `.documentation/specs/<name>.md` from `references/template.md`, with today's date, then run `ele spec check .documentation/specs/<name>.md`. Fix each problem that is the file's own, such as a missing id or a plan not written `<project>/<plan>`. Done when the command lists no problem but open questions that block
3. An open question `ele spec check` names as blocking, `Q<n>: open and blocks <id>`, is asked in a round: answered, it leaves `## Open questions` and its answer goes where it belongs, a decision or a requirement the user rewords; or the user rules that it blocks nothing, and its line becomes `blocks: none; <the user's reason>`. Never write `blocks: none` yourself to pass the check. Where the user leaves one unanswered, stop here: say the spec is not finished, name each blocking question with the ids it blocks, and leave the file as a draft. `new` does not finish while one blocks. Done when `ele spec check <path>` prints `…: ready to plan.`
4. Run the review loop over the file. Done when each of the loop's questions is answered or written as an open question, and `new` stopped where one blocks
5. Propose the spec, the file in the question's text. Apply the user's changes and run `ele spec check` again after each; a question it then names as blocking goes back to step 3. Done when `ele spec check <path>` prints `…: ready to plan.` and the user has accepted the file

## plans <spec>

1. Run `ele spec check <spec>`. Anything but `…: ready to plan.`: name each problem it printed and stop, writing no plan. Done when it prints `…: ready to plan.`
2. Run `convert <spec>` of `plan/SKILL.md`, in the skills directory holding this skill's base directory, every step of it, with these differences:
   - The spec's requirements are its open items. Its step 1 leaves none as a note: the gate has already refused a spec with a blocking question
   - A requirement's `plans:` line names its drafts, so the drafts are the entries under `## Plans`, no more and no fewer: `<project>/<plan>` is drafted as `.documentation/plans/<plan>.md` in the checkout of `<project>`, a sibling of this one or asked of the user. A draft for another repository is written in that checkout
   - Each draft's front matter carries `programme: <project>:<spec path>`, `<project>` being the coordinating repository's folder name and the path the spec's from its git root. Its `spec:` line stays only where its own repository has a spec the plan folds into
   - Each draft's `## Requirements` quotes the requirements whose `plans:` name it, ids kept, and its `## Decisions` the spec's decisions it relies on, ids kept
   - Each draft is a plan a run takes, written as `plan/SKILL.md`'s format bullet on a plan a super-agent run takes says
   - An item a `## Lockstep` group names takes that name. An item waiting on another repository's item says so with `blocked: <project>/<plan>/<name>`. Where that line names an item of another draft, `ele plan check` warns that the blocker does not exist, names no started plan or cannot be reached, until both plans are started. That warning alone is expected: leave the line, and read "lists no warning", in `plan/SKILL.md`'s `new` step 2 and its Review loop's Revise step, as no other warning. Step 3's `ele spec check --run` checks the line once the plans are started
   - Its review loop runs as `plan/SKILL.md` has it, over the drafts, with none of the changes above for `new`: Audit is the `ele:plan-audit` skill's drafts mode, and Review follows the plan skill's own reviewer file, `plan/reviewers/plan.md`, each reviewer briefed with the spec as its draft's spec
   - Its step 5 starts each approved plan of this repository with `ele plan start <path>`, and for another prints `(cd <checkout> && ele plan start .documentation/plans/<plan>.md)` for the user to run there, running it only where the user has said to

   Done when `convert`'s last step is done
3. Run `ele spec check --run <spec>`. A problem that is a draft's own, a `programme:` naming another spec, a lockstep member no plan holds, a blocker that does not exist or a cycle, is fixed in the plan with the user's approval and the check run again. A plan already under way with an open item under no `###` group, which a draft never is, is given groups and walk items as `plan/SKILL.md`'s format bullet on a plan a super-agent run takes says: propose them, the plan's `## Actions` old beside new in the question's text, moving no ticked item and rewording no done-when without its own approval, and apply them on approval. Any other problem, the spec's own or a checkout's, such as a repository with neither `deny:` lines nor `deny: none` or a project with no checkout ele can find, is reported with its proposed fix, as `check` step 2 reports one, and the check run again once the user has approved or made the fix. Done when it prints `…: ready to run.`, or names only plans not started whose start commands were printed, or the user has declined a reported fix

## Pickup

With no argument.

1. **Which spec.** Run `ele spec show`. With one `kind: spec` file under `.documentation/specs/` it summarises that one, its path first; with several it refuses, naming each: ask which, each spec an option; with none it says so, and you stop, naming `/ele:spec new <name>` and `adopt`. Done when one spec is chosen, or none exists
2. **Check it.** Run `check` on the chosen spec. Done when `check` is done
3. **Next step.** Ask what to do next, the spec's verdicts in the question's text: on `…: ready to run.`, `/ele:super-agent <spec>` first; on `…: ready to plan.` alone, `/ele:spec plans <spec>` first where the spec's plans are not yet written; otherwise report what `check` left unsettled, without offering its fixes again. Done when the user has answered, or what is unsettled is reported

## check [<spec>]

1. Run `ele spec check <spec>` and `ele spec check --run <spec>`; with no path, both without one, which checks every `kind: spec` file under `.documentation/specs/` of the checkout. Done when both outputs are in hand
2. Report each spec's verdict at both levels as printed, then each problem with its line and a proposed fix. A question that blocks takes the user's answer or ruling, as `new` step 3 says, never your edit; a plan not started takes its `ele plan start` command. Done when both levels are reported and every problem has a proposed fix
3. Where a fix is an edit to the spec or to a plan, ask which to apply, the old text beside the new in the question's text; edit on approval, then run both commands again. Done when both are reported after the last edit, or the user has declined

## adopt <plan>

For a programme already under way: a coordinating plan in this repository, and the plans in other repositories its items and `blocked:` lines name. It writes the spec those plans already imply and points each plan at it, re-planning nothing: no item is added, renamed, reworded, reordered or unticked, and no plan is restarted, but for the groups, walk items and done-when rewordings step 4 proposes, each on approval.

1. Read the coordinating plan with `ele plan show <plan>` and the file. A blocker in another repository is written `<project>/<plan>/<name>` in its items and `blocked:` lines. List each plan those name as `<project>/<plan>`, with its checkout: a sibling of this one or named in the plan's `## Context`, asked of the user where neither shows it. The coordinating plan is listed too, as this repository's plan of the spec. A plan naming no other repository's plan is the list's only entry: it adopts as a one-plan spec in its own repository, itself the spec's only plan, which is how a single plan in one repository comes under a run. Done when each plan, the coordinating one included, is listed with its checkout
2. Read each listed plan's file in its checkout. Where one's `programme:` names another spec, name the plan and that spec to the user and stop before drawing anything: a plan delivers one spec. Draw each requirement from those plans' `## Requirements` and their items' done-whens, and each decision from their `## Decisions`, in the plans' words, and confirm each with the user in rounds: a requirement's words, its done-when and the one plan it is put on, the plan it was drawn from unless the user names another; a decision's words, its reason and its `rejected:` lines. Ask each repository's `deny:` lines or `deny: none`, and whether any items of different plans must ship together, for `## Lockstep`. A question a plan leaves open that could change a requirement or a decision goes into `## Open questions` with a `blocks:` line naming the ids its answer could change, as Following the plan skill says; one that blocks is handled as `new` step 3 says. Done when the user has confirmed the whole, or a plan under another spec has stopped it
3. Write `.documentation/specs/<name>.md` from `references/template.md`, with today's date, `<name>` the coordinating plan's file name unless the user gives another, and `## Plans` holding every listed plan. Where a file is already at that path, such as the design spec a plan's `spec:` line names, ask the user for another name; never write over it. Run `ele spec check <path>` and fix each problem that is the file's own; a question it names as blocking is the user's to answer or rule, as `new` step 3 says, and never yours to mark `blocks: none`. Then propose the spec, the file in the question's text, naming each plan and each requirement's plan. Done when `ele spec check <path>` prints `…: ready to plan.` and the spec is proposed
4. On approval, add `programme: <project>:<spec path>` to the front matter of the coordinating plan and of each other listed plan, each in its own checkout, `<project>` being this repository's folder name and the path the spec's from its git root. A plan whose `programme:` already names this spec is left as it is, since a second line makes the plan unreadable. Change no other line of any plan but as below. Then run `ele spec check --run <path>`, and report each problem with its proposed fix, as `check` step 2 does: a plan not started takes its `ele plan start` command, to run in its checkout, and one with an open item under no `###` group the groups and walk items `plans` step 3 proposes, applied on approval, since a run takes no plan without them. Done when it prints `…: ready to run.`, or names only what the user must settle
