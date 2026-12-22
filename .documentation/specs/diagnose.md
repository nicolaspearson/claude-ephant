# Diagnose

`/ele:diagnose` finds the cause of one hard bug or performance regression from
a command that goes red on it. A session handed a bug otherwise reads code into
a theory and fixes the theory; a loop that asserts the user's exact symptom is
what every later step, bisection, hypotheses and probes, consumes.

## Loop first

- One `ele:explorer` maps the area before anything else, so recall runs and
  the session reads no code into a theory first. It names no cause and no
  culprit commit and reads no commit's diff, and a cause recall offers comes
  back as an unchecked claim: an explorer that reads history and recall hands
  the session the culprit before the loop, and bisection then only confirms
  a guess
- The loop is one named command, run at least once with its output shown,
  that asserts the user's exact symptom, gives the same verdict every run or a
  pinned rate, runs in seconds, and runs unattended but for a human-only step.
  Nothing but the loop's own files is written, and no hypothesis formed,
  before it exists
- Where no loop can be built, diagnosis stops, lists what was tried and asks
  for access or a redacted artefact. Not doing: hypotheses without a loop
- Where the symptom as reported shows only where the user can see it, such
  as on their device, in their browser, in production or in data they cannot
  share, the loop is a stand-in for it, even where it reproduces a fragment
  they quoted, since a fragment matching is not their symptom matching;
  before its red is trusted the user is asked whether the red output matches
  what they see; a no sends diagnosis back to building the loop. Not doing:
  only a harder wording of the question-tool rule, since a stated rule does
  not stop a session trusting a loop it cannot check against the user's
  symptom
- Reproducing and minimising come before the premise attack, so the premise
  is weighed against a red the session has seen: is what the loop catches
  wrong by the code's contract, or only unexpected
- Every secret in what is shown is written `<REDACTED>`, and a loop reads a
  credential from the environment

## Hypotheses and probes

- Three to five ranked hypotheses, each with an id and its prediction, are
  written to `<scratchpad>/hypotheses.md` and shown, and diagnosis goes on
  without waiting. The file is the run's visible reasoning: a skipped list is
  a missing file, not silence. Not doing: hypotheses optional where bisection
  names a one-change commit, since a run that skips the list leaves no
  reasoning to read
- No probe starts before the file exists. Each probe says its hypothesis id
  and prediction in a reply before it runs, a probe that changes code runs
  only citing an id, and each verdict is written against its id. The closing
  reply quotes the file, since text printed before a call may not reach the
  user. Not doing: a checkpoint check for the file alone, which catches a
  skip only after the fact and only where the checkpoint runs
- A probe tests one hypothesis's prediction, one checking several being
  several probes. Debug lines carry one tag for the run, so the cleanup is a
  search that finds nothing. Every probe's change, confirmed or refuted, is
  restored from a scratchpad copy once its prediction is read, so the
  regression test runs red against the code as the bug left it
- A performance regression takes its baseline before minimising cuts anything
- Bisection may run any time once the loop has gone red, before the hypotheses
  or after, and, where the loop is a stand-in, only once the user has said its
  red matches: a commit named over an unconfirmed stand-in answers for a
  symptom that may not be theirs. Not doing: bisecting over the unconfirmed
  stand-in and dropping its commit on a no, which spends the run on a loop
  the user may reject
- Bisection is evidence the hypotheses must account for, not a probe: it
  changes no code, so it cites no id. Run after the file is written, the
  commit goes into it and each open hypothesis, untested or confirmed, is
  checked against it. Each that does not account for it, a confirmed one
  included, is written refuted by bisection: a cause that leaves the culprit
  commit unexplained is not the cause, and probes go on with the rest. Where
  none is left open, a new list is appended. A confirmed hypothesis ends
  probing only where it accounts for the commit, so one refuted sends
  diagnosis back to probing. Only a list that probes refuted whole counts
  toward the second list that stops diagnosis; a list bisection refuted never
  does. Not doing: holding bisection until the file exists, since it changes
  nothing a hypothesis guards; noting a late commit beside a confirmation and
  going on, which fixes a cause the evidence contradicts; clearing a confirmed
  hypothesis's verdict, which leaves it open, untested in the closing reply
  though a probe confirmed it, and can leave probing with no way to end;
  refuting only when none accounts for the commit, which leaves a misfit open
  for a probe to confirm; counting a list bisection refuted toward the retry,
  which stops a run that no probe has failed
- Bisection runs the loop over named commits exported to the scratchpad by
  `git archive`, as checkpoint's HEAD export does, the loop's own files copied
  into each export, so git stays read-only for the session. Both ends are run
  first and must read green and red, so a loop still reading the working tree
  cannot name a wrong commit; a run that never reaches the loop's assertion is
  no verdict for that commit. Not doing:
  `git bisect run`, which moves HEAD and the working tree; handing the user the
  bisect commands, which stops the session until they are run
- Every ask of the user, a check after the fix or a deploy included, goes
  through the question tool, never as text in a reply, the closing one
  included: text printed before a call may not reach the user, and a question
  in the closing reply comes after the work it should have steered
- A step only a human can perform is asked one step a question. Signing in
  stays the user's and no secret is typed into an answer or a `!` command. As
  of 2026-12-22 both land in the transcript, and a variable exported in the
  user's terminal mid-session never reaches the session's shell. So where the
  loop needs a secret, the skill asks which secret manager the user keeps it
  in: the user stores it once in their own terminal, and the loop runs under
  the manager's wrapper, which injects it into that one command. With no
  manager, or one without such a wrapper, the user reads it without echo in a
  terminal, `read -rs NAME && export NAME`, so it stays out of their shell
  history, and resumes the session from there. The wrapped command reads the
  secret from its own environment, as a script or under `sh -c '…'` in single
  quotes; unquoted or in double quotes, the session's shell expands `$NAME`
  empty before the wrapper runs. Not doing: the source's shell script, which
  needs an interactive terminal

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
