# Asking the user

ele's skills point here for how a question reaches the user. A skill keeps
only what is its own: its options, its order, when it asks.

## Each call

- Every question to the user goes through the question tool
- Where the skill has a recommendation, it is the question's first option, its
  label ending `(Recommended)`, so accepting it takes one choice, not typed
  words, and each option's description gives the evidence for that option: a
  file and identifier an explorer cited, what a recall found, a constraint in
  the convention files. A recommendation in the question text alone leaves the
  options unranked. One the evidence does not settle says so, and says what
  would settle it. A question with no recommendation keeps its options as the
  skill lists them, none marked
- A call holds at most four questions, AskUserQuestion's limit, which ele
  keeps under omp; a skill asks in as many calls as it takes, in the same
  turn, so no question is dropped
- A question holds at most four options; past four, the rest are named in the
  question's text, for Other
- What the user answers from, a task card, a findings table, a diff, a plan
  file, a draft, goes inside the call, in a question's text, never as text
  before it nor in an option's `preview`. As of 2026-10-26, text printed
  before a further call in the same turn did not reliably reach the user,
  while a call's text did, and stayed in the scrollback once answered; as of
  2026-12-08, text printed before any call in the same turn did not reach the
  user on Rex for iOS. AskUserQuestion refused an option's `preview` as of
  2026-12-17, and again on 2026-12-22

## Rounds

A skill that settles questions in rounds asks the frontier each round: every
open question that hangs on none still open, numbered, each asked as Each call
says. A question that hangs on one still open waits for a later round; one
asked before what it hangs on is settled is asked again. Facts are the
session's to find, in the code, the notes, a recall or an explorer's report:
ask the user for decisions, and for a fact only the user holds.
