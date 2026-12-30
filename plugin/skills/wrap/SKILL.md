---
argument-hint: "[what the next session is for]"
description: Wrap up a session by asking what to keep as notes, plan inbox items, progress lines or a recipe, whether to grill, note or defer each open question, which due reminders to close, and whether to hand off. Use when, and only when, the user asks to wrap up or end a session, or asks "anything to remember or hand off?".
name: wrap
---

# Wrap

Lose nothing the next session would re-derive, and record nothing it can already see. Write only what the user approves, except, per step 3, notes and the handoff when `auto_note_writes` is on, and an open question, a plan candidate or a decision superseding one that an answer the user already gave this session covers.

Tool and path names follow `reference/harness.md` in the plugin root.

## 1. Unfinished work

In each repository the session touched, run `git status --porcelain`; where it lists changes, run `ele checkpoint check <root>`, as it reports a clean tree `not covered`. Changes no checkpoint covers are unfinished. Then list what the conversation left open.

- An unfinished item of an active plan: propose a progress line under it, where it stands as `as of <date>: …` and what remains as `next: …`
- Other unfinished work: say what it is and ask whether to finish it now or wrap anyway, before proposing anything else. Finish now: stop here, dropping what was drafted, and wrap again once it is done. Wrap anyway: it becomes deferred work in step 2

Done when every open piece of work is finished, has a progress line proposed, or is deferred.

## 2. Collect proposals

Leave out what the next session can already see: the code, commits, plan ticks and lines, live notes, and the active plans' next items, which the start block shows.

- **Deferred work**: an inbox item of the active plan whose `## Why` it serves, `- <date>, from <source>: <words>`, naming the plan in the question when several could take it, and never a note id or session. Serving none, a plan candidate, as `/ele:remember`'s What a note holds words one
- **Open questions**: each question the session left open, and each choice it raised but did not settle, in words that make sense with the conversation gone. Work put off is deferred work, and a decision the session made is a note, not one of these
- **Notes**: what `/ele:remember`'s Propose section looks for, less the open questions the bullet above takes
- **Recipe**: run `ele config get recipes`; when it prints `true`, a procedure `/ele:recipe`'s Find step keeps, drafted per its Draft step; where either step stops, drop the recipe and go on with the wrap. Otherwise leave recipes out of the wrap and its report, naming neither the option nor `/ele:recipe`: off means no offer
- **Due reminders**: `ele reminder list`, not the start block, which a compaction may have dropped. Propose closing only one whose subject this session finished; say when it is a nudge, which closing re-arms. A plan candidate, which the list marks, is never closed: one whose subject this session finished gets a `decision` superseding it, `Done: <where>; <gist>`, in the candidate's scope as the Scope section of `/ele:plan-audit candidates` gives it; leave the rest to `/ele:plan-audit candidates`
- **Handoff**: propose one unless the start block alone sends the next session to the right place, which takes all of:
  - The session has no next step, or it worked no issue or merge request and its next step is the next item of the only active plan
  - Nothing but a plan file is uncommitted in a repository the session touched
  - No printed command is left to run
  - No failed approach or unverified guess is left
  - The user named no next task as an argument

  Worded by `/ele:handoff`'s Write section, naming a progress line, inbox item or note proposed here rather than restating it. An argument names the task, not approval: the handoff still goes through step 3

Nothing left: say so in one line and skip to step 5. Done when every proposal is drafted with its exact words.

## 3. Ask

Run `ele config get auto_note_writes`. When it prints `true`, write the notes and the handoff without asking, the handoff last, in step 4. An open question is asked whatever the option says, since grilling one needs the user; so are a recipe, a plan candidate and a decision superseding one. An open question, a plan candidate or a decision superseding one that an answer the user already gave this session covers, such as "write every proposal" or "skip every proposal", is written or skipped as that answer says, without asking again, an open question written as a `question` note.

Ask the rest as `reference/asking.md` in the plugin root says: one question per proposal, most costly to lose first. Each `question` holds the proposal's exact words and any ids it supersedes; `header` its kind (`inbox`, `progress`, a note kind, `open`, `candidate`, `recipe`, `reminder`, `handoff`); options `Write` and `Skip`, `Close` and `Keep` for a reminder, or, for an open question, `Grill` (settle it now, in step 4), `Note` (a `question` note), `Candidate` (a plan candidate) and `Skip`. An `Other` that rewords one is written as reworded; for any other `Other`, ask again before writing or skipping that one.

Write each approved one yourself, never printing the command for the user:

- Inbox item: `ele plan inbox <plan path> "from <source>: <words>"`, which appends it dated today under the plan's `## Inbox`. Progress line: `ele plan progress <plan path> <item> --done "<where it stands>" --next "<what remains>"`. Run each as `(cd <root> && ele plan …)`, `<root>` the plan's checkout, since each refuses a plan outside the working directory's checkout. An `ele` older than these answers `ele: unknown plan subcommand`: say so, write no more inbox items or progress lines, and name in step 5 each approved one left unwritten and updating `ele`
- Note: `ele remember` as `/ele:remember` writes one; an open question answered `Note` as a `question`, and one answered `Candidate` as `/ele:remember`'s What a note holds words a plan candidate. Handoff: `ele remember --kind handoff`, with `--project` as `/ele:handoff` says. Write it last, in step 4, restating any skipped item it names
- Recipe: per `/ele:recipe`'s Write step
- Reminder: `ele reminder close <id>`

Done when every proposal but the handoff and each open question answered `Grill` is written, skipped or closed as answered, or named in step 5 as left unwritten under an older `ele`.

## 4. Grill

No open question answered `Grill`: write the handoff as step 3 says, and go on. Otherwise, for each one so answered, once every other proposal is written: settle it with the user in rounds, as `reference/asking.md` says, each question with its recommended answer first. Settled, propose the outcome and its reason as a `decision` note, as `/ele:grill`'s Keep step proposes one, asked or written as step 3 says of a note. Not settled, because it waits on a measurement or a person, or the user stops: ask again with `Note`, `Candidate` and `Skip`, and write as step 3 says. Then write the handoff as step 3 says.

Done when every open question answered `Grill` has a decision, a note, a plan candidate or a skip, and the handoff is written or skipped as step 3 says.

## 5. Report

- Each id and path written, and how many were proposed and written
- The words of each one written without asking, so a wrong one can be undone with `ele forget <id>`
- Each plan file edited and left uncommitted

End with one line. It names first each action waiting on the user, as `Yours before /clear: <action>; <action>.`, whatever a handoff or note also says of it, since the tails below send the user to `/clear` past it: a plan file or other change left to commit; a push, one the session left or one the first line of `git -C <root> status --porcelain --branch` shows, run in each repository the session touched whether or not the session mentioned the push: `## <branch>...origin/<branch>` with `ahead N` in its brackets, named `pull --rebase, then push <branch> (ahead N, behind M)` when they also hold `behind M` and nothing for `behind M` alone, or, where `git -C <root> config --get remote.origin.url` prints a URL, a branch, not `HEAD (no branch)` and not `No commits yet`, with no `...origin/<branch>`, having no upstream of its own; where that command prints a URL, `## No commits yet on <branch>`, with or without `...origin/<branch> [gone]` after it, as a clone of an empty repository shows, named `push -u <branch>` when the line you end with also names a change to commit in that repository and nothing otherwise, in place of any push named for that branch, the session's own included, since with nothing committed the push fails; an upstream git's first line shows `[gone]` on a branch with commits, named `<branch>: upstream gone, delete it if merged, else push -u` in place of any push named for that branch, the session's own included, one push-or-gone action per branch, since git counts nothing against a deleted upstream and a merged branch owes none; a command printed for the user and not reported run; a deploy or other step handed to them. Then any open work or open question skipped, as `Open, not recorded: <gist>.`, then:

- a handoff written: `/clear, then continue`
- otherwise, a progress line written: `/clear, then /ele:plan`
- otherwise, work deferred to an inbox item or a note: `Deferred: <gist> (<note id or plan>); safe to end or /clear`
- otherwise, open work or an open question skipped: `Open, not recorded: <gist>; lost at /clear`, replacing the `Open, not recorded: <gist>.` sentence
- otherwise, an action named: `Then safe to end or /clear`
- otherwise: `Nothing pending; safe to end or /clear`

Print these lines only here, as a wrap's last line.
