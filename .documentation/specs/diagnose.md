# Diagnose

`/ele:diagnose` finds the cause of one hard bug or performance regression from
a command that goes red on it. A session handed a bug otherwise reads code into
a theory and fixes the theory; a loop that asserts the user's exact symptom is
what every later step, bisection, hypotheses and probes, consumes.

## Loop first

- One `ele:explorer` maps the area before anything else, so recall runs and
  the session reads no code into a theory first
- The loop is one named command, run at least once with its output shown,
  that asserts the user's exact symptom, gives the same verdict every run or a
  pinned rate, runs in seconds, and runs unattended but for a human-only step.
  Nothing but the loop's own files is written, and no hypothesis formed,
  before it exists
- Where no loop can be built, diagnosis stops, lists what was tried and asks
  for access or a redacted artefact. Not doing: hypotheses without a loop
- Reproducing and minimising come before the premise attack, so the premise
  is weighed against a red the session has seen: is what the loop catches
  wrong by the code's contract, or only unexpected
- Every secret in what is shown is written `<REDACTED>`, and a loop reads a
  credential from the environment

## Hypotheses and probes

- Three to five ranked hypotheses, each with its prediction, are shown and
  diagnosis goes on without waiting; the closing reply repeats them with each
  one's verdict, since text printed before a call may not reach the user
- A probe tests one prediction. Debug lines carry one tag for the run, so the
  cleanup is a search that finds nothing. Every probe's change, confirmed or
  refuted, is restored from a scratchpad copy once its prediction is read, so
  the regression test runs red against the code as the bug left it
- A performance regression takes its baseline before minimising cuts anything
- Bisection runs the loop over named commits exported to the scratchpad by
  `git archive`, as checkpoint's HEAD export does, the loop's own files copied
  into each export, so git stays read-only for the session. Both ends are run
  first and must read green and red, so a loop still reading the working tree
  cannot name a wrong commit; a run that never reaches the loop's assertion is
  no verdict for that commit. Not doing:
  `git bisect run`, which moves HEAD and the working tree; handing the user the
  bisect commands, which stops the session until they are run
- A step only a human can perform is asked through the question tool, one
  step a question. Signing in stays the user's and no secret is typed into an
  answer or a `!` command. As of 2026-12-22 both land in the transcript, and a
  variable exported in the user's terminal mid-session never reaches the
  session's shell. So where the loop needs a secret, the skill asks which
  secret manager the user keeps it in: the user stores it once in their own
  terminal, and the loop runs under the manager's wrapper, which injects it
  into that one command. With no manager, or one without such a wrapper, the
  user reads it without echo in a terminal, `read -rs NAME && export NAME`, so
  it stays out of their shell history, and resumes the session from there. The
  wrapped command reads the secret from its own environment, as a script or
  under `sh -c '…'` in single quotes; unquoted or in double quotes, the
  session's shell expands `$NAME` empty before the wrapper runs. Not doing:
  the source's shell script, which needs an interactive terminal

## Endings

- The regression test is written before the fix, at a correct seam: one that
  runs the bug's real pattern as its call site does. Where none exists, that
  is the finding and no test is written
- Called from `/ele:dev`, as the loading skill's text says, diagnosis ends at
  the confirmed cause and the red regression test or the missing seam, debug
  lines removed, and hands both back, so a fix needing a design choice gets
  the caller's questions and architects. Called alone, it fixes, runs the loop
  green and runs `ele:checkpoint`. Both endings run one cleanup: the debug tag
  searched for and found nowhere, throwaway harnesses and exports deleted;
  called from dev, the loop and the regression test are kept and handed back
- Diagnosis writes no commit or pull request text: the commit message is the
  checkpoint's

## Attribution

Adapted from the `diagnosing-bugs` skill of Matt Pocock's mattpocock-skills,
at commit 4cf254e, under MIT. The notice travels in
`plugin/skills/diagnose/references/CREDITS.md`, with what ele changed.

## In the plugin

- `plugin/skills/diagnose/SKILL.md` and `references/CREDITS.md`
- A docs page of its own, `docs/diagnose.md`
