# Diagnose

`/ele:diagnose` finds the cause of a hard bug or a performance regression. It
builds one command that goes red on your exact symptom before it forms any
theory, then narrows the cause down from that command, and, unless you ask
for the cause only, pins it with a regression test that fails before the fix.

```text
/ele:diagnose [<the bug>]
```

Claude starts it when you ask to diagnose or debug something, or report
something broken or slow. You can also type it.

## A run

1. **Maps the area.** One explorer reads the code path, the tests that reach
   it and the commits that touched it, and searches earlier sessions. It names
   no cause and no culprit commit yet, and reads no commit's diff: that waits
   for the loop, bisection and the hypotheses. A cause an earlier session
   suggested comes back as a claim to test
2. **Builds a loop.** A failing test, an HTTP call, a CLI run on a fixture,
   a replayed trace or another of ten ways, tightened until it asserts your
   symptom, gives the same verdict every run and takes seconds. You see the
   command and its red output. Where none can be built it stops, says what it
   tried and asks you for access or a redacted log. For a bug between two
   known commits, from here on it can run the loop over copies of each commit
   in the scratchpad, never moving your checkout, and the commit it finds is
   evidence the hypotheses must explain: a hypothesis, even a confirmed one,
   that does not explain it is set aside for one that does. Where the loop
   stands in for a symptom only you see, this waits for your answer in step 3
3. **Reproduces and minimises.** Where only you can see the symptom, such as
   on your device, in your browser, in production or in data you cannot
   share, it asks you whether the loop's red output matches what you see
   before trusting it, even when it reproduces a line you quoted, and builds
   another loop if not. It cuts the scenario down until every part left is
   needed for the failure
4. **Checks the report.** It asks whether what the loop catches is wrong by
   the code's contract or only unexpected, and asks you where the report looks
   wrong
5. **Ranks hypotheses.** Three to five, each with an id and a prediction that
   would prove it wrong, written to a `hypotheses.md` in the session's
   scratchpad. It asks you whether to probe in that order, the list in the
   question, so you can re-rank it before any probe runs. Ask it to go on
   without asking and it shows the list and carries on
6. **Probes.** Only once the file exists, each probe testing one hypothesis,
   its command naming the id and prediction, such as `H2: expects <result>`,
   and its verdict written back to the file. One prediction a probe, debug
   lines under one tag, and each probe's change undone once its prediction is
   read. A slow path is measured against a baseline taken before minimising
7. **Writes the regression test** at a seam that runs the bug as its caller
   does, and shows it red against the code as the bug left it, undoing any
   change to code or a fixture it made to force the red. Where no such seam
   exists, that is reported as the finding. A test or fix written for a
   hypothesis that the commit search in step 2 later rules out is undone
8. **Fixes and cleans up**, runs the test, where there is one, and the loop
   green, and checks the debug tag is gone from the tree, then runs a
   [checkpoint](checkpoint-and-ticket-audit.md#checkpoint)

Every question it has for you comes as a question prompt with options in the
session, never as text in a reply, a check after the fix or a deploy
included. At any step it asks you for what only you can do, such as a click
in a running app, one step a question. Signing in stays yours: never type a
secret into an answer or a `!` command. A variable you export in your
terminal mid-session never reaches the session's shell, so where the loop
needs a secret it asks which secret manager you use: you store the secret
once in your own terminal, and the loop runs under the manager's wrapper,
which injects it into that one command. With no manager, or one without such
a wrapper, read it without echo in a terminal, `read -rs NAME && export NAME`,
so it stays out of your shell history, and resume the session from there.

Its last reply quotes the hypotheses file, each hypothesis with its verdict,
and names the cause, the loop command and, where it wrote one, the test. It
makes no git write and writes no commit message. Secrets in anything it shows
are written `<REDACTED>`.

## Cause only

Ask for the cause only, with no fix, and diagnosis stops once a probe confirms
a hypothesis. It cleans up and writes no regression test. It saves, in the
session's scratchpad, a copy of every file the loop wrote, then puts back
each of your files the loop changed and deletes each file the loop added, so
your tree is left as diagnosis found it. Its reply tells you how to run the
loop from the saved copies; copying one back over your tree overwrites any
edit you have made to that file since.

## Called from dev

When [`/ele:dev`](dev.md) hands it a bug report, diagnosis stops after step
7: it cleans up, keeps the loop and the regression test, and hands back the
cause and the red test, or the missing seam. Its probes, cuts and debug lines
are undone by then, and neither the loop nor the test is the fix. Dev then
agrees the done-when with you, asks what the fix leaves open, weighs designs
where there is a real choice, and makes the fix itself, so a fix with more
than one shape gets your pick.

## Credits

Adapted from the `diagnosing-bugs` skill of Matt Pocock's
[mattpocock-skills](https://github.com/mattpocock/skills), under the MIT
licence; the notice is in the skill's `references/CREDITS.md`.
