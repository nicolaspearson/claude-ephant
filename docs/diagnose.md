# Diagnose

`/ele:diagnose` finds the cause of a hard bug or a performance regression. It
builds one command that goes red on your exact symptom before it forms any
theory, then narrows the cause down from that command, and pins it with a
regression test that fails before the fix.

```text
/ele:diagnose [<the bug>]
```

Claude starts it when you ask to diagnose or debug something, or report
something broken or slow. You can also type it.

## A run

1. **Maps the area.** One explorer reads the code path, the tests that reach
   it and when it last worked, and searches earlier sessions
2. **Builds a loop.** A failing test, an HTTP call, a CLI run on a fixture,
   a replayed trace or another of ten ways, tightened until it asserts your
   symptom, gives the same verdict every run and takes seconds. You see the
   command and its red output. Where none can be built it stops, says what it
   tried and asks you for access or a redacted log
3. **Reproduces and minimises.** It cuts the scenario down until every part
   left is needed for the failure
4. **Checks the report.** It asks whether what the loop catches is wrong by
   the code's contract or only unexpected, and asks you where the report looks
   wrong
5. **Ranks hypotheses.** Three to five, each with a prediction that would
   prove it wrong. It shows the list and carries on; reply to re-rank it
6. **Probes.** One prediction a probe, debug lines under one tag, and each
   probe's change undone once its prediction is read. A slow path is measured
   against a baseline taken before minimising. For a bug between two known
   commits it runs the loop over copies of each commit in the scratchpad,
   never moving your checkout
7. **Writes the regression test** at a seam that runs the bug as its caller
   does, and shows it red. Where no such seam exists, that is reported as the
   finding
8. **Fixes and cleans up**, runs the test, where there is one, and the loop
   green, and checks the debug tag is gone from the tree, then runs a
   [checkpoint](checkpoint-and-ticket-audit.md#checkpoint)

At any step it asks you for what only you can do, such as a click in a
running app, one step a question. Signing in stays yours: never type a secret
into an answer or a `!` command. A variable you export in your terminal
mid-session never reaches the session's shell, so where the loop needs a
secret it asks which secret manager you use: you store the secret once in your
own terminal, and the loop runs under the manager's wrapper, which injects it
into that one command. With no manager, or one without such a wrapper, read it
without echo in a terminal, `read -rs NAME && export NAME`, so it stays out of
your shell history, and resume the session from there.

Its last reply lists each hypothesis with its verdict, the cause, the loop
command and the test. It makes no git write and writes no commit message.
Secrets in anything it shows are written `<REDACTED>`.

## Credits

Adapted from the `diagnosing-bugs` skill of Matt Pocock's
[mattpocock-skills](https://github.com/mattpocock/skills), under the MIT
licence; the notice is in the skill's `references/CREDITS.md`.
