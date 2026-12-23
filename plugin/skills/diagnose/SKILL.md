---
argument-hint: "[<the bug>]"
description: Diagnose a hard bug or performance regression from a loop that goes red on it before any hypothesis, pinned by a failing regression test unless only the cause is asked for. Use when the user asks to diagnose or debug something, or reports something broken or slow.
name: diagnose
---

# Diagnose

Find the cause of one bug from a command that goes red on it, never from reading code into a theory. No hypothesis before step 2's loop exists, and no fix before step 7's regression test is red or the missing seam is reported.

Tool and path names follow `reference/harness.md` in the plugin root.

Git stays read-only: no commit, checkout, stash, reset or bisect, and no commit or pull request text, the checkpoint's to write.

## Endings

Three, chosen at the start, the first that matches winning. Where the text that loaded this skill says `/ele:dev` called it, diagnosis ends after step 7: it runs Cleanup, gives the Reply and returns to dev, whose build step makes the fix. Where it asks for the cause only, with no fix, diagnosis ends once step 6 confirms a hypothesis: it runs Cleanup and gives the Reply, with no regression test. Otherwise it goes on through steps 7, 8 and 9.

## Redact

Every command, output and captured artefact shown has each secret written as `<REDACTED>`. A loop reads a credential from an environment variable, never from its own text, so what is shown carries none. From a captured artefact quote only the lines that carry the symptom. Where redacted output is not enough to go on, ask the user through the question tool, saying so in its text.

## Human steps

Every ask of the user, at any step, a check after the fix or a deploy included, goes through the question tool by `reference/asking.md` in the plugin root, never as text in a reply, the closing one included: text printed before a call may not reach the user, and a question in the closing reply comes after the work it should have steered. A step only a human can perform, such as a click in a running app or reading a device's screen, is one step a question: what to do, and what to report, as options where the outcomes are known. Signing in stays the user's own step, and a secret is never typed into an answer or a `!` command, both of which land in the transcript. A variable the user exports in their terminal mid-session never reaches this session's shell, so where the loop needs a secret, ask which secret manager they use: they store the secret once in their own terminal, and the loop command runs under that manager's wrapper, which injects the secret into that one command only. With no manager, or one without such a wrapper, they read it without echo in a terminal, `read -rs NAME && export NAME`, so it stays out of their shell history, and resume this session from there. The wrapped command reads the secret from its own environment, as a script or under `sh -c '…'` in single quotes; unquoted or in double quotes, this shell expands `$NAME` empty before the wrapper runs.

## 1. Area

Launch one `ele:explorer` agent by the Explorers section of `reference/launching.md` in the plugin root, its question the bug report in the user's words, its angle the code path the symptom passes through, the tests and commands that already reach it, and the commits that touched that path, by subject only. The brief asks it to name no cause and no culprit commit and to read no commit's diff, and to report a cause recall or a note offers as a claim, unchecked: a cause named before the loop and the hypotheses is the guess this skill exists to test, and bisection is what names the commit. Read the repository's `GLOSSARY.md` and accepted ADRs by the ADRs section of `reference/plan-practices.md` in the plugin root. Done when the explorer has reported, the files it names are read at the working tree, no commit's diff among them, and the glossary and each accepted ADR are read, or known absent

## 2. Loop

Build one tight command that goes red on this symptom, by the first of these that reaches it:

1. A failing test at the seam that reaches the bug: unit, integration or end to end
2. An HTTP call against a running dev server
3. A CLI run on a fixture input, its output diffed against a known-good one
4. A headless browser script asserting on the page, console or network
5. A captured trace, request or event log replayed through the code path alone
6. A throwaway harness running the bug's code path with one call, its dependencies stubbed
7. A property or fuzz loop, for output that is sometimes wrong
8. A differential run: one input through two versions or two configs, outputs diffed
9. A check that boots any given state, a commit, a dataset or a version, so Bisection can run over it
10. A human-only step, asked as Human steps says, the loop going on from the answer

Tight means all four, shown by one named command run at least once with its invocation and output:

- It asserts the user's exact symptom, not "did not crash", so it goes red on this bug and green once it is fixed
- It gives the same verdict every run: pin time, seed randomness, isolate the filesystem and the network. A bug that is not deterministic needs a pinned reproduction rate, raised by repetition, parallel runs and narrowed timing, until a run goes red often enough to debug against
- It runs in seconds: narrow its scope and skip unrelated setup
- The session runs it unattended, a human-only step excepted

Write nothing but the loop's own files before it exists, and copy any existing file the loop is written into to `<scratchpad>/pristine/<its repository path>` first, so a cause-only Cleanup can restore it; on a return from a later step, a file already copied there, or one the loop added, is not copied, since the tree now holds the loop's version, and Cleanup deletes what the loop added. Catching yourself reading code to build a theory without it is the failure this step exists to stop.

Where no loop can be built, stop: ask the user through the question tool for access to an environment that reproduces it, or for a redacted artefact, such as a log, a HAR file or a recording with timestamps, its text listing what was tried. Do not go on to step 3 without a loop. Where the bug appeared between two known commits, Bisection may run from here, as its section says. Done when the loop is tight, each file it is written into that existed before the loop copied first, or the stop is asked

## 3. Reproduce and minimise

Run the loop and watch it go red. Check it is the user's symptom and not a nearby failure, that it holds across runs, and capture the exact symptom: the message, the wrong output, the timing. Where the symptom as reported shows only where the user can see it, such as on their device, in their browser, in production or in data they cannot share, the loop is a stand-in for it, even where it reproduces a fragment they quoted: a fragment matching is not their symptom matching. Before trusting its red, ask through the question tool whether the red output, quoted, matches what they see; an answer that it does not sends diagnosis back to step 2 with what they report. A performance regression takes its baseline measurement now, a timing harness, a profile or a query plan, before anything is cut. Then cut inputs, callers, config, data and steps one at a time, re-running the loop after each cut, keeping only what the failure needs. Before the first cut to a file outside the loop's own, copy the file to `<scratchpad>/cut/<its repository path>`; once the minimised scenario is written into the loop, restore the file from that copy and diff the two to prove it. Done when removing any one remaining element turns the loop green, and, where the loop is a stand-in, the user has said its red matches

## 4. Premise

Attack the report before trusting the red: is the behaviour the loop catches wrong by the code's own contract, its tests, docs or spec, or only unexpected; did the report name the symptom or a guess at the cause; is it one bug or two. A report that looks wrong is asked through the question tool, by `reference/asking.md` in the plugin root, with what was found; diagnosis goes on as the answer says. Done when the bug is stated in one line, from the report or as the user corrected it

## 5. Hypotheses

Write three to five ranked hypotheses before testing any, to `<scratchpad>/hypotheses.md`, one a line: its id, `H1` the most likely, the hypothesis and its prediction: "if X is the cause, changing Y makes the symptom go and changing Z makes it worse". One with no prediction is dropped or sharpened. Where Bisection has run, every hypothesis accounts for the commit it named. Then ask through the question tool whether to probe in this order, its text the ranked list as the file holds it, probing in this order the first option and re-ranking the next. A re-rank chosen with no order is asked for one, and the new order is written into the file before step 6. Where the text that loaded this skill says to go on without asking, give the list in a reply instead and go on. A list written again, after step 6 or Bisection refutes the list before it, is appended under it, its ids going on from the last, and asked the same way. Done when the file is written and the user has answered, any re-rank written into it, or the list is given

## 6. Probes

Start no probe until step 5's file is written and its list asked or given. Each probe's run names the id it tests and the result the file predicts in the call itself, `H2: expects <result>`, as the shell tool's description or, where it takes none, a leading `#` comment line in the command. Run it without waiting; a probe that changes code makes its change on files copied first, as below, then runs only from a shell call that cites its id this way, and its debug lines carry the id after the run's tag. Once its result is read, write its verdict, confirmed or refuted, against that id in the file. Each probe tests one hypothesis's prediction and changes one thing: one checking several is several probes. Copy each file a probe will touch to `<scratchpad>/probe/<its repository path>` first; once its prediction is read, confirmed or refuted, restore the file from that copy and diff the two to prove it, so step 7's test runs against the code as the bug left it. Prefer a debugger or REPL; else targeted log lines at the boundaries that tell hypotheses apart, every one carrying one tag chosen for this run, such as `[DEBUG-a4f2]`, so Cleanup finds them all. A performance probe is measured against step 3's baseline.

Done when one hypothesis is confirmed by its prediction, accounting for any commit Bisection named, and every probe's change is restored, or every one is refuted and step 5 runs again with what the probes showed. A second list refuted whole by probes stops diagnosis, a list Bisection refuted not counted: ask the user through the question tool, its text giving what each probe showed

## 7. Regression test

Write the regression test before the fix, at a correct seam: one where the test runs the bug's real pattern as its call site does. A seam too shallow, one caller where the bug needs several, a unit test missing the chain that triggered it, gives false confidence. Where no correct seam exists, that is the finding: report it and write no test.

With a seam, copy any existing file the test will go into to `<scratchpad>/undo/<its repository path>`, so Bisection can undo it, then turn the minimised reproduction into a test there and run it red. Before mutating code or a fixture to force a red, copy the file to `<scratchpad>/mutate/<its repository path>`; the red is diffed against that copy before it is trusted, and the mutated file restored from it once the red is captured, the two diffed to prove it. Then run the test again: it must be red against the code as the bug left it, and one red only under the mutation does not reach the bug, so it is rewritten at a seam that does, or the missing seam is the finding. Done when the test is red against the code as the bug left it and any mutation is restored, or the missing seam is the finding

## 8. Fix

Copy each file the fix will touch to `<scratchpad>/undo/<its repository path>`, except a file step 7 created, which Bisection deletes, or copied to `undo/`, whose copy already holds it as it was before the test; then make the fix, run the regression test green where there is one, then the step 2 loop against the original, un-minimised scenario. Then run Cleanup. Done when the loop is green, the test too where there is one, and Cleanup is done

## 9. Checkpoint

Run `ele:checkpoint`. Its brief quotes the bug report and step 4's line as what was asked, and its Observed field gives the loop command's red output before the fix and green after, and the regression test's run. Done when the checkpoint has recorded the change

## Bisection

Where the bug appeared between two known commits, bisect, at any point once step 2's loop has gone red and, where step 3 asks whether a stand-in's red matches, the user has said it does: a loop not yet confirmed names a commit for a symptom that may not be theirs. It is evidence the hypotheses must account for, not a probe: it changes no code, so it cites no hypothesis id, and the commit it names is a fact step 5 explains, never the cause by itself. Where step 5's file is already written, add the commit to it and check each open hypothesis, untested or confirmed, against it: write each that does not account for it refuted by bisection, a confirmed one included. A confirmed one refuted sends diagnosis back to step 6, any regression test or fix written for it undone: each file it changed restored from its `undo/` copy and diffed to prove it, each file it added deleted. Where none is left open, step 5 appends a list that does. Export each named commit to `<scratchpad>/bisect-<repo>` by the form of `checkpoint/references/HEAD-EXPORT.md`, in the skills directory holding this skill's base directory, `HEAD` replaced by the commit, then copy the loop's own files and fixtures into it and run the loop with every path it reads pointed at the export. Run both ends first: green at the passing commit and red at the failing one, or the loop is not reading the export and cannot bisect. Then halve the range between a commit that passes and one that fails until the first failing commit is found. A run that never reaches the loop's assertion, such as no test run or a build error, is no verdict for that commit, never a pass or a fail. The export holds committed files only: a loop that shells out to git or needs generated code or ignored dependencies the session cannot copy in cannot bisect, and diagnosis says so and why. Done when the first failing commit is named, or why the loop cannot bisect is said

## Cleanup

Remove every tagged line and search the tree for the tag: it is found nowhere. Delete throwaway harnesses and scratch exports, sparing a harness that is the loop only where it is kept or saved below; called from dev, keep the loop and the regression test, which dev's build step runs. For the cause only, first save the loop's version of each file it was written into or added to `<scratchpad>/loop/<its repository path>`, a harness that is the loop included, then restore each existing file from its `pristine/` copy, diffed to prove it, and delete each file the loop added, so the tree is left as it was found. Done when the tag search returns nothing, every throwaway harness, the loop's included unless kept or saved, and the exports are gone, and, for the cause only, each file the loop wrote is saved, each it was written into is restored and diffed, and each it added is deleted

## Reply

The closing reply quotes `<scratchpad>/hypotheses.md` whole, since text printed before a call may not have reached the user, each hypothesis with its verdict: confirmed, refuted, refuted by bisection, or untested where none was written; names the cause, the loop command and its red output, and, for the cause only where the loop wrote any file, where it is saved under `<scratchpad>/loop/` and how to run it, by copying it back over the tree where it needs its package, which overwrites any edit made to those files since; and, where step 7 ran, the regression test with its run or the missing seam; and, where Bisection ran, the first failing commit. It asks nothing: an ask goes through the question tool before it, as Human steps says.
