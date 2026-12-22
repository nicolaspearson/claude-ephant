---
argument-hint: "[<what to grill>]"
description: Grill the user on a plan, design or idea in rounds of questions until every decision in it is settled, then keep each outcome as a note. Use when the user asks to be grilled or to stress-test a plan, design or decision.
name: grill
---

# Grill

Interview the user until the two of you share one understanding of the design, then keep what was decided. Act on nothing before step 4: no edit, no write, no note, since the rounds may still turn the design over.

Tool and path names follow `reference/harness.md` in the plugin root.

## 1. Map

Restate what is being grilled in a line or two, from the argument or the conversation; with neither, ask for it. Map it as a tree of decisions, each branching into the decisions that hang off it.

Where a decision needs a fact from the code, the data or the tools, launch at most 3 `ele:explorer` agents in one message, one per angle, before the first round. Read no code yourself first, since a session that reads it launches no explorer, and so runs no recall. Brief each by absolute path: `reference/explorer.md` in the plugin root, the directory holding `skills/`, the file to follow; the user's global instructions and the repository's `CLAUDE.md` or `AGENTS.md`, the convention files; and give it its question and angle. Where `ele:explorer` is not listed, launch the general agent with the same brief, passing `effort: medium`. Ask nothing while they run: a question asked before the facts are in may change, or come back in an extra batch.

Find the repository's ADRs by the ADRs section of `reference/plan-practices.md` in the plugin root, and `GLOSSARY.md` at the repository root, and read the glossary and each accepted ADR, as that section counts one. An accepted ADR is a settled constraint: a decision it answers is not asked, and one it rules out is asked in a round as whether to supersede it.

Done when the tree is mapped, every explorer has reported, and the glossary and each accepted ADR are read, or known absent.

## 2. Rounds

Ask the tree's frontier, round after round, as `reference/asking.md` in the plugin root says. Each answer reshapes the tree: a settled decision frees those that hang off it, and may add or remove branches. Recompute the frontier before each round.

A term the user uses that conflicts with a glossary entry, or names an entry's thing by another word, is a question of the next round, one more round where none is left: which word stands, or what the entry should say. Its answer is a settled term.

A fact a later round needs is found before that round, by the session or a further explorer: none is left in a "not checked" list. A decision that waits on a measurement or a person stays open, said so in step 3.

Done when the frontier holds nothing but decisions waiting on a measurement or a person: every branch visited but those hanging off one that waits, every fact found or asked, nothing assumed.

## 3. Confirm

Ask one question whose text holds the whole: each settled decision with its reason, and each left open with what it waits on. Options: `Confirm` (Recommended) and `Reopen`. On `Reopen`, ask which, multi-select, the settled decisions as options, as `reference/asking.md` says. Go back to step 2 with each named decision open again.

Done when the user confirms.

## 4. Keep

Propose each settled decision and its reason as a `decision` note, by `/ele:remember`'s Propose section. Ask each decision left open, with what it waits on, as `/ele:wrap`'s Ask step asks an open question, less its `Grill` option, and write it as that step says: putting it off is the user's choice.

Where the repository keeps ADRs, a settled decision meeting plan-audit Close mode's architectural test is also drafted as an ADR, as the Architectural kind of `plan-audit/references/CLOSE.md`, in the skills directory holding this skill's base directory, drafts one: its considered options are the options its rounds turned down, each with the reason given, and a supersede settled in step 2 stands as answered. A decision an accepted ADR already answers gets no draft; nor does one an active plan's Decision holds, since that plan's close writes it: read the `## Decisions` of each plan `ele plan list` prints, and match by meaning. Where it refuses because no owner covers the repository, no plan holds one; say so in the report. Where the repository keeps a `GLOSSARY.md`, each settled term it lacks, or whose entry the rounds changed, is drafted as a line worded like the file's own. Ask each draft, whole in the question's text, with `Write` (Recommended) and `Skip`, and write it on `Write`.

Done when every outcome is written, skipped or reported refused, and the report gives each written note's id and each written file.
