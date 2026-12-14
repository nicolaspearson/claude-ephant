# Run tab

A run tab is a session a run opened for one plan item: `ele run tab` exits 0
in it and prints the run, the tab, the item, the plan's path and the run's
mode: `Run <id> tab <tab>: item <item> of <plan path>; <mode>`. § numbers
below are `SKILL.md`'s.

No dialog opens in a run tab. The run's hook records a question tool call for
the coordinator and refuses it, and the coordinator asks the user. So the
tick and the commit are not asked separately and no command is printed for
the user: they go up as one question, and on a yes the tab commits through
`ele run commit`.

## §7: word the tick, write nothing

Judge the item and word its tick, or its progress line, as
`references/PLAN.md` says. Ask nothing here and write no tick yet.

A progress line, for an item short of done, goes into the report below, run
with `--short`, and up with the same question as a tick, which then commits
the work done so far with the item left unticked. `ele run commit` takes a
change that ticks nothing from a tab whose report is short; the coordinator
then asks the user whether to close the tab and leave the item, or go on in
it.

## §9: one question

One commit, the item's: the one-line subject, and every path on the change
list with the plan file. Print no command. Three changes tick nothing and
send the same question up with the subject and the paths and no tick line:
an `align-<n>` tab's plan edits; an item short of done, its progress line in
place of the tick; and the change of a tab whose item is already ticked as
last committed, such as an alignment fix delivered after its commit.
`ele run commit` refuses any other change that ticks nothing. Then, in this
order:

1. Run `ele run report` with what was done, a `--decision` for each decision
   taken with its reason, and a `--keep` for each line worth a note, and
   `--short` where the item stops short of done. The notes ask is not
   answered in a tab: the keep lines are the tab's notes, and the
   coordinator proposes them to the user.
2. Ask one question through the question tool. Its text starts
   `Commit <item>:`, `<item>` being the item's name alone, the word after
   `item` in `ele run tab`'s line, with no plan path: `Commit proxy-client:`,
   and for an `align-<n>` tab `Commit align-<n>:`. It holds the tick line
   with its asserted line, or the progress line, the subject and the paths.
   Its options are `Commit (Recommended)` and `Hold`.
3. The call comes back refused, its reason starting `ele run: recorded as`.
   That is the question delivered, not an error: do not ask again, reword it
   or work around it. A refusal starting `ele run: a commit question opens`
   recorded nothing: ask again, opening as it says.
4. End the turn.

The answer arrives in the next prompt's context, as a line under
`From the coordinator of run <id>:` naming the question and the answer.

- **Commit**: write the tick, or for an item short of done its progress line;
  an `align-<n>` tab's change, or one after the item's tick, has neither,
  and its commit flips no box. Run its `ele plan check`, and let §8
  re-review the write, as `references/PLAN.md` says. Finish §10 to §12, so
  the checkpoint's record covers the plan file.
  Then run
  `ele run commit --message "<subject>" -- <paths>` and print no command. A
  refusal from it is reported as it reads, never worked around with `git`.
- **Hold**: write a dated progress line under the item, `as of <date>:` what
  is done and held, and `next:` what is left, or what the answer asked for;
  run its `ele plan check` and let §8 re-review the write, as
  `references/PLAN.md` says. Finish §10 to §12 and commit nothing.
- Any other answer is the user's own words: do what it says, and where it
  leaves the commit open, treat it as Hold.

§9 is done in a run tab when the report is recorded and the question is
asked; after the answer, when the commit is made or the progress line is
written.

## Under auto-pilot

`ele run tab` prints the run's mode after the plan's path. Where it prints
`auto-pilot`, the user has switched it on for the run and §9 asks no commit
question for a change that ticks the item. In this order:

1. Run `ele run report`, as in §9.
2. Write the tick; an `align-<n>` tab's change has none, and its commit
   flips no box. Run its `ele plan check`, and let §8 re-review the write,
   as `references/PLAN.md` says. Finish §10 to §12, so the checkpoint's
   record covers the plan file.
3. Run `ele run commit --message "<subject>" -- <paths>` and print no
   command. A refusal from it is reported as it reads, never worked around
   with `git`.

A change that ticks nothing, an item short of done or one after the item's
tick, still goes up as §9's question, auto-pilot or not: auto-pilot's grant
covers an item judged done, and `ele run commit` refuses such a change
without the user's yes. An `align-<n>` tab's plan edit is the exception and
commits as above. Read the mode again with `ele run tab` before step 2, not
from an earlier turn: the user can switch it back. Under `manual`, §9's
question is asked.

§9 is done under auto-pilot when the report is recorded and the commit is
made.
