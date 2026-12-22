---
argument-hint: "<task>"
description: Take one development task too small for a plan from intake to checkpoint in this session; agree its done-when, explore the code in subagents, settle questions, weigh designs from separate architects where there is a real choice, build, then checkpoint and wrap.
disable-model-invocation: true
name: dev
---

# Dev

A task one session finishes, with one done-when and no plan file in the repository. The user typing `/ele:dev` is the ask for every step below, the wrap included. Three approvals come before the build: the done-when, the answers to the questions, and the design where there is a real choice. After the last, the build runs unasked. Edit and Write nothing before step 5 but the mini plan step 4 writes, and, for a bug, what `ele:diagnose` writes: what is built before the design is chosen is the design chosen for the user.

Tool and path names follow `reference/harness.md` in the plugin root.

What was agreed lives in a mini plan, `dev-<short-name>.md` in the session scratchpad, not the repository, so nothing is left to commit or delete. It has a plan's sections: `## Ask`, the task in the user's words; `## Requirements`, numbered, the confirmed done-when first, then each answer the user gave, in their words; `## Decisions`, for a diagnosed bug the cause, then the design and its files, the seams its tests sit at, and each design turned down with its reason from its Costs; and `## Inbox`, each follow-up this task does not take, `- <date>, from <source>: <words>`, those found while exploring or asking held until step 4 writes the file. The checkpoint compares the change against it line by line. A session that compacted re-reads it before carrying on, the newest `dev-*.md` in the scratchpad.

Every question to the user follows `reference/asking.md` in the plugin root, each with your recommended answer first.

## 1. Intake

Restate the task in a line or two, from the argument or, with none, from the conversation; with neither, ask for it. A task that as stated needs more than one done-when, or more than one session, is a plan: say which, tell the user to run `/ele:plan new <name>`, and stop. The done-when waits for step 3, where the explorers' findings can ground it.

A task that passes the size check and reports a bug, something broken, wrong or slower than it was rather than behaviour to add, is diagnosed before it is designed: load the `ele:diagnose` skill with the argument `called from /ele:dev: <the task in the user's words>`, so it ends after its step 7 and hands back. Its Reply names the cause, the loop command, and the red regression test or the missing seam; carry them into step 3. Where the user's answer at diagnosis's premise check makes the report behaviour to add, go on from step 2 as for any task; where it makes it no bug, say so and stop, proposing no handoff; where it makes it two bugs, stop as the size check does. Where diagnosis ends without a confirmed cause, with no loop or a second hypotheses list refuted, dev stops as Stopping mid-task says. Done when the task is restated and stopped at the size check, sent on to step 2, stopped at the premise, diagnosed, or stopped without a cause

## 2. Explore

A diagnosed bug skips this step: diagnosis's own explorer mapped the area and ran recall. Otherwise launch 2 or 3 `ele:explorer` agents by the Explorers section of `reference/launching.md` in the plugin root, each on a different angle, such as the code the task changes, an existing feature to follow, and the tests and gate over it, one angle always being what would show the task done: the tests, commands and pages that cover the behaviour. Each brief also gives the task in the user's words. Then read the files they name to read. Done when every explorer has reported and those files are read

## 3. Questions

The first round proposes the done-when, what will be observable once the task is done, such as a command's output, a test passing, or a real-session run, grounded in what the explorers found covers the behaviour. It names the outcome, never the mechanism, so it holds whichever design step 4 picks. For a diagnosed bug it is the regression test passing and the loop going green on the original scenario, or the loop alone where the seam was missing. Then ask in rounds what the findings leave open: scope, edge cases, error handling, compatibility. Never ask a question whose answers are alternative designs, such as a flag against a new subcommand: note it for step 4, where the architects design each side, since a design picked here leaves step 4 nothing to weigh. The rounds follow the Rounds section of `reference/asking.md`. A question the explorers' findings cannot ground gets another explorer on it before it is asked. Facts are the explorers' to find, so, narrower than that section, ask the user for decisions only, never for a fact. A done-when the findings show would need to be two, or an answer that makes the task need more than one done-when or session, stops dev as step 1 does, proposing no handoff. Done when the user has confirmed a done-when, no question is open, and the user has confirmed the answers

## 4. Design

A real choice is two or more designs that each meet the done-when and differ in what the change costs or leaves behind: its files, its interfaces, its behaviour beyond the done-when. A design question step 3 noted is one. Say whether there is one and why, naming the designs weighed. With none, state the one design in a few lines, the files it changes and how, and go on. With one, launch two `ele:architect` agents in one message, each under a different constraint pulling that choice its own way, such as the smallest change against the shape easiest to extend. Brief each by absolute path: `reference/architect.md` in the plugin root, the file to follow; the convention files `reference/launching.md` names; and give it the task in the user's words, the done-when, the answers, the explorers' findings the choice rests on, or for a diagnosed bug diagnosis's Reply, and its constraint. Where `ele:architect` is not listed, launch the general agent with the same brief, passing `effort: high`. Ask the user to pick, each design an answer with its Costs, recommended as the section above says. A choice failing the test gets no architects, since each is a full design run, on the architect's configured model, opus by default. Then write the mini plan, its `## Decisions` naming the seams the tests will sit at: each public interface a test crosses, with what a test there catches and what it misses; for a diagnosed bug, also the cause as diagnosis confirmed it and the regression test or missing seam it left. A change that takes no test names none and says why. Done when whether there is a real choice is said, the user has picked a design or the one design is stated, and the mini plan is written with its seams

## 5. Build

Build the chosen design, following the convention files, in slices: one seam, one test at it and the code that test needs, each test run before the next is written. For a diagnosed bug the first slice is the fix that turns diagnosis's regression test green, or its loop where the seam was missing. Never write all the tests first: tests written in bulk ahead of the code check the shape imagined for it. Work found that this task does not take goes under the mini plan's `## Inbox`, never done unasked and never only said. Run what the done-when names, a command, a test or a measurement, and keep its output for the checkpoint's Observed field; a real-session run the done-when names is the user's, so say what to run. Done when the design is built and what the done-when names has been run, or handed to the user

## 6. Checkpoint

Run `ele:checkpoint`. Its brief quotes the mini plan whole, less its inbox, as what was asked, so the spec reviewer gives each requirement its own verdict and reads the design as asked for; its Observed field names step 5's output, for a diagnosed bug the loop's red before the fix and green after. A follow-up a reviewer raises that this task does not take goes under the mini plan's `## Inbox`. Done when the checkpoint has recorded the change, or stopped early and said why

## 7. Wrap

Propose the mini plan's `## Decisions` as one `decision` note through `/ele:remember`'s Propose section: the design built and, where step 4 weighed designs, each rejected with its reason. Then run `ele:wrap`, giving it each line of the mini plan's `## Inbox` as deferred work, since the scratchpad ends with the session. Done when the decision note is proposed, and the wrap has run with every inbox line proposed

## Stopping mid-task

A session stopping before step 6, by the user's word or because the task is blocked, diagnosis ending without a confirmed cause included, proposes `/ele:handoff`, quoting the task and, where they exist, the done-when and the chosen design; after such a diagnosis, its loop command if any, its hypotheses file whole where one was written, and what it tried; and saying the answers are to be confirmed again, since the next session after `/clear` has its own scratchpad and no plan file carries the place. Each mini plan inbox line is proposed as wrap proposes deferred work. A size stop, in step 1 or 3, proposes the follow-ups held for the inbox the same way, but no handoff: `/ele:plan new` launches its own explorers before its first round, so the plan re-derives what dev's explorers found. Done when the handoff is written, the user declines it, or the stop was a size stop
