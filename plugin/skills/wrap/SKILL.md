---
argument-hint: "[what the next session is for]"
description: Wrap up a session by asking what to keep as notes, plan inbox items, progress lines or a recipe, which due reminders to close, and whether to hand off. Use when, and only when, the user asks to wrap up or end a session, or asks "anything to remember or hand off?".
name: wrap
---

# Wrap

Lose nothing the next session would re-derive, and record nothing it can already see. Write only what the user approves, except, per step 3, notes and the handoff when `auto_note_writes` is on, and a plan candidate or a decision superseding one that an answer the user already gave this session covers.

Tool and path names follow `reference/harness.md` in the plugin root.

## 1. Unfinished work

In each repository the session touched, run `git status --porcelain`; where it lists changes, run `ele checkpoint check <root>`, as it reports a clean tree `not covered`. Changes the last checkpoint does not cover are unfinished. Then list what the conversation left open.

- An unfinished item of an active plan: propose a dated `as of <date>: …` line under it, saying where it stands and what remains
- Other unfinished work: say what it is and ask whether to finish it now or wrap anyway, before proposing anything else. Finish now: stop here, dropping what was drafted, and wrap again once it is done. Wrap anyway: it becomes deferred work in step 2

Done when every open piece of work is finished, has a progress line proposed, or is deferred.

## 2. Collect proposals

Leave out what the next session can already see: the code, commits, plan ticks and lines, live notes, and the active plans' next items, which the start block shows.

- **Deferred work**: an inbox item of the active plan whose `## Why` it serves, `- <date>, from <source>: <words>`, naming the plan in the question when several could take it, and never a note id or session. Serving none, a plan candidate, as `/ele:remember`'s What a note holds words one
- **Notes**: what `/ele:remember`'s Propose section looks for
- **Recipe**: when `ele config get recipes` prints `true`, a procedure `/ele:recipe`'s Find step keeps, drafted per its Draft step; where either step stops, drop the recipe and go on with the wrap. Otherwise leave recipes out of the wrap and its report, naming neither the option nor `/ele:recipe`: off means no offer
- **Due reminders**: `ele reminder list`, not the start block, which a compaction may have dropped. Propose closing only one whose subject this session finished; say when it is a nudge, which closing re-arms. A plan candidate, which the list marks, is never closed: one whose subject this session finished gets a `decision` superseding it, `Done: <where>; <gist>`, in the candidate's scope as the Scope section of `/ele:plan-audit candidates` gives it; leave the rest to `/ele:plan-audit candidates`
- **Handoff**: propose one unless the start block alone sends the next session to the right place, which takes all of:
  - The session has no next step, or it worked no issue or merge request and its next step is the next item of the only active plan
  - Nothing but a plan file is uncommitted in a repository the session touched
  - No printed command is left to run
  - No failed approach or unverified guess is left
  - The user named no next task as an argument

  Worded by `/ele:handoff`'s Write section, naming a progress line, inbox item or note proposed here rather than restating it. An argument names the task, not approval: the handoff still goes through step 3

Nothing left: say so in one line and skip to step 4. Done when every proposal is drafted with its exact words.

## 3. Ask

Run `ele config get auto_note_writes`. When it prints `true`, write the notes and the handoff without asking, the handoff once the asked proposals are answered. A recipe, a plan candidate and a decision superseding one are asked whatever the option says. A plan candidate or a decision superseding one that an answer the user already gave this session covers, such as "write every proposal" or "skip every proposal", is written or skipped as that answer says, without asking again.

Ask the rest with the question tool: one call, one question per proposal, most costly to lose first, a second call in the same turn past four, AskUserQuestion's limit, which ele keeps under omp. Each `question` holds the proposal's exact words and any ids it supersedes; `header` its kind (`inbox`, `progress`, a note kind, `candidate`, `recipe`, `reminder`, `handoff`); options `Write` and `Skip`, or `Close` and `Keep` for a reminder. An `Other` that rewords one is written as reworded; for any other `Other`, ask again before writing or skipping that one.

Write each approved one yourself, never printing the command for the user:

- Inbox item: append it under the plan's `## Inbox`. Progress line: add it under its item
- Note: `ele remember` as `/ele:remember` writes one. Handoff: `ele remember --kind handoff`, with `--project` as `/ele:handoff` says. Write it last, restating any skipped item it names
- Recipe: per `/ele:recipe`'s Write step
- Reminder: `ele reminder close <id>`

Done when every proposal is written, skipped or closed as answered.

## 4. Report

- Each id and path written, and how many were proposed and written
- The words of each one written without asking, so a wrong one can be undone with `ele forget <id>`
- Each plan file edited and left uncommitted

End with one line. It names first any plan file left to commit, then any open work skipped, as `Open, not recorded: <gist>.`, then:

- a handoff written: `/clear, then continue`
- otherwise, a progress line written: `/clear, then /ele:plan`
- otherwise, work deferred to an inbox item or a note: `Deferred: <gist> (<note id or plan>); safe to end or /clear`
- otherwise, with no open work skipped: `Nothing pending; safe to end or /clear`

Print these lines only here, as a wrap's last line.
