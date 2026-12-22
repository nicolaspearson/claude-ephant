---
argument-hint: "[<the bug>]"
description: Diagnose a hard bug or performance regression from a loop that goes red on it before any hypothesis, pinned by a failing regression test. Use when the user asks to diagnose or debug something, or reports something broken or slow.
name: diagnose
---

# Diagnose

Find the cause of one bug from a command that goes red on it, never from reading code into a theory. No hypothesis before step 2's loop exists, and no fix before step 7's regression test is red or the missing seam is reported.

Tool and path names follow `reference/harness.md` in the plugin root.

Git stays read-only: no commit, checkout, stash, reset or bisect, and no commit or pull request text, the checkpoint's to write.

## Endings

Two, chosen at the start. Where the text that loaded this skill says `/ele:dev` called it, diagnosis ends after step 7: it runs Cleanup, gives the Reply and returns to dev, whose build step makes the fix. Otherwise it goes on through steps 8 and 9.

## Redact

Every command, output and captured artefact shown has each secret written as `<REDACTED>`. A loop reads a credential from an environment variable, never from its own text, so what is shown carries none. From a captured artefact quote only the lines that carry the symptom. Where redacted output is not enough to go on, say so and ask the user.

## Human steps

A step only a human can perform, such as a click in a running app or reading a device's screen, is asked through the question tool, by `reference/asking.md` in the plugin root, one step a question: what to do, and what to report, as options where the outcomes are known. Signing in stays the user's own step, and a secret is never typed into an answer or a `!` command, both of which land in the transcript. A variable the user exports in their terminal mid-session never reaches this session's shell, so where the loop needs a secret, ask which secret manager they use: they store the secret once in their own terminal, and the loop command runs under that manager's wrapper, which injects the secret into that one command only. With no manager, or one without such a wrapper, they read it without echo in a terminal, `read -rs NAME && export NAME`, so it stays out of their shell history, and resume this session from there. The wrapped command reads the secret from its own environment, as a script or under `sh -c '…'` in single quotes; unquoted or in double quotes, this shell expands `$NAME` empty before the wrapper runs.

## 1. Area

Launch one `ele:explorer` agent by the Explorers section of `reference/launching.md` in the plugin root, its question the bug report in the user's words, its angle the code path the symptom passes through, the tests and commands that already reach it, and how far back it last worked. Read the repository's `GLOSSARY.md` and accepted ADRs by the ADRs section of `reference/plan-practices.md` in the plugin root. Done when the explorer has reported, the files it names are read, and the glossary and each accepted ADR are read, or known absent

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
9. A check that boots any given state, a commit, a dataset or a version, so step 6 can bisect over it
10. A human-only step, asked as Human steps says, the loop going on from the answer

Tight means all four, shown by one named command run at least once with its invocation and output:

- It asserts the user's exact symptom, not "did not crash", so it goes red on this bug and green once it is fixed
- It gives the same verdict every run: pin time, seed randomness, isolate the filesystem and the network. A bug that is not deterministic needs a pinned reproduction rate, raised by repetition, parallel runs and narrowed timing, until a run goes red often enough to debug against
- It runs in seconds: narrow its scope and skip unrelated setup
- The session runs it unattended, a human-only step excepted

Write nothing but the loop's own files before it exists. Catching yourself reading code to build a theory without it is the failure this step exists to stop.

Where no loop can be built, stop: list what was tried and ask the user for access to an environment that reproduces it, or for a redacted artefact, such as a log, a HAR file or a recording with timestamps. Do not go on to step 3 without a loop. Done when the loop is tight, or the stop is asked

## 3. Reproduce and minimise

Run the loop and watch it go red. Check it is the user's symptom and not a nearby failure, that it holds across runs, and capture the exact symptom: the message, the wrong output, the timing. A performance regression takes its baseline measurement now, a timing harness, a profile or a query plan, before anything is cut. Then cut inputs, callers, config, data and steps one at a time, re-running the loop after each cut, keeping only what the failure needs. A cut to a file outside the loop's own is made on a scratchpad copy of it, restored once the minimised scenario is written into the loop. Done when removing any one remaining element turns the loop green

## 4. Premise

Attack the report before trusting the red: is the behaviour the loop catches wrong by the code's own contract, its tests, docs or spec, or only unexpected; did the report name the symptom or a guess at the cause; is it one bug or two. A report that looks wrong is asked through the question tool, by `reference/asking.md` in the plugin root, with what was found; diagnosis goes on as the answer says. Done when the bug is stated in one line, from the report or as the user corrected it

## 5. Hypotheses

Write three to five ranked hypotheses before testing any. Each states its prediction: "if X is the cause, changing Y makes the symptom go and changing Z makes it worse". One with no prediction is dropped or sharpened. Show the ranked list and go on without waiting: the user may re-rank it in their next message. Done when the list is shown

## 6. Probes

Each probe tests one prediction and changes one thing. Copy each file a probe will touch to the scratchpad first; once its prediction is read, confirmed or refuted, restore the file from that copy and diff the two to prove it, so step 7's test runs against the code as the bug left it. Prefer a debugger or REPL; else targeted log lines at the boundaries that tell hypotheses apart, every one carrying one tag chosen for this run, such as `[DEBUG-a4f2]`, so Cleanup finds them all. A performance probe is measured against step 3's baseline.

Where the bug appeared between two known commits, bisect. Export each named commit to `<scratchpad>/bisect-<repo>` by the form of `checkpoint/references/HEAD-EXPORT.md`, in the skills directory holding this skill's base directory, `HEAD` replaced by the commit, then copy the loop's own files and fixtures into it and run the loop with every path it reads pointed at the export. Run both ends first: green at the passing commit and red at the failing one, or the loop is not reading the export and cannot bisect. Then halve the range between a commit that passes and one that fails until the first failing commit is found. A run that never reaches the loop's assertion, such as no test run or a build error, is no verdict for that commit, never a pass or a fail. The export holds committed files only: a loop that shells out to git or needs generated code or ignored dependencies the session cannot copy in cannot bisect, and diagnosis says so and why.

Done when one hypothesis is confirmed by its prediction and every probe's change is restored, or every one is refuted and step 5 runs again with what the probes showed. A second list refuted whole stops diagnosis: report what each probe showed and ask the user

## 7. Regression test

Write the regression test before the fix, at a correct seam: one where the test runs the bug's real pattern as its call site does. A seam too shallow, one caller where the bug needs several, a unit test missing the chain that triggered it, gives false confidence. Where no correct seam exists, that is the finding: report it and write no test.

With a seam, turn the minimised reproduction into a test there and run it red. A red forced by mutating code or a fixture is diffed against a pristine copy before it is trusted. Done when the test is red, or the missing seam is the finding

## 8. Fix

Make the fix, run the regression test green where there is one, then the step 2 loop against the original, un-minimised scenario. Then run Cleanup. Done when the loop is green, the test too where there is one, and Cleanup is done

## 9. Checkpoint

Run `ele:checkpoint`. Its brief quotes the bug report and step 4's line as what was asked, and its Observed field gives the loop command's red output before the fix and green after, and the regression test's run. Done when the checkpoint has recorded the change

## Cleanup

Remove every tagged line and search the tree for the tag: it is found nowhere. Delete throwaway harnesses and scratch exports; called from dev, keep the loop and the regression test, which dev's build step runs. Done when the tag search returns nothing and the harnesses and exports are gone

## Reply

The closing reply repeats the hypothesis list, each with its verdict, confirmed, refuted or untested, since text printed before a call may not have reached the user; names the cause, the loop command and its red output, and the regression test with its run or the missing seam; and, where bisection ran, the first failing commit.
