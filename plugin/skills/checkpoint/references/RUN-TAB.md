# Run tab

A run tab is a session a run opened for one plan item: `ele run tab` exits 0
in it and prints the run, the tab, the item, the plan's path and the run's
mode: `Run <id> tab <tab>: item <item> of <plan path>; <mode>`. § numbers
below are `checkpoint/SKILL.md`'s.

No dialog opens in a run tab. The run's hook records a question tool call for
the coordinator and refuses it, and the coordinator asks the user. So the
tick and the commit are not asked separately and no command is printed for
the user: they go up as one question, and on a yes the tab commits through
`ele run commit`.

## §7: word the tick, write nothing

Judge the item and word its tick, or its progress line, as
`references/PLAN.md` says. Ask nothing here and write no tick yet.

A tick that rests on what only the user gives is never assumed: §9's commit
question asks for it, auto-pilot or not, saying what the tick rests on.
That is evidence such as a check they run, `task test` green or a
real-session run, or a ruling such as accepting a coverage gap. An
acceptance or ruling the user gave counts only for the item and the question
it answered: one given for another item is never carried over. A reword of
the item that the tick needs accepted, its title, its done-when or a
`## Context` line, goes in the same question, the old text beside the new,
and is written only on `Commit`; without it, the item is judged as written.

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
2. Ask one question, as `reference/asking.md` in the plugin root says. Its
   text starts `Commit <item>:`, `<item>` being the item's name alone, the
   word after `item` in `ele run tab`'s line, with no plan path:
   `Commit proxy-client:`, and for an `align-<n>` tab `Commit align-<n>:`. It
   holds the tick line with its asserted line, or the progress line, the
   subject and the paths, and, for a tick that rests on the user, what it
   rests on, and any reword it needs accepted, old beside new, as §7 says.
   Its options are `Commit (Recommended)` and `Hold`.
3. The call comes back refused, its reason starting
   `ele run: sent to the coordinator as`, under Claude Code's
   `PreToolUse:AskUserQuestion hook error:` label.
   That is the question delivered, not an error: do not ask again, reword it
   or work around it. A refusal starting `ele run: a commit question opens`
   recorded nothing: ask again, opening as it says.
4. End the turn.

The answer arrives in the next prompt's context, as a line under
`From the coordinator of run <id>:` naming the question and the answer.

- **Commit**: write the tick and any reword the question held, or for an item
  short of done its progress line;
  an `align-<n>` tab's change, or one after the item's tick, has neither,
  and its commit flips no box. Run its `ele plan check`, and let §8
  re-review the write, as `references/PLAN.md` says. Finish §10 to §12, so
  the checkpoint's record covers the plan file.
  Then run
  `ele run commit --message "<subject>" -- <paths>` and print no command. A
  refusal from it is handled as the section A refused commit, below, says.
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
question for a change that ticks the item, unless the tick rests on the user
or the change names a control path, as below. In this order:

1. Run `ele run report`, as in §9.
2. Write the tick; an `align-<n>` tab's change has none, and its commit
   flips no box. Run its `ele plan check`, and let §8 re-review the write,
   as `references/PLAN.md` says. Finish §10 to §12, so the checkpoint's
   record covers the plan file.
3. Run `ele run commit --message "<subject>" -- <paths>` and print no
   command. A refusal from it is handled as the section A refused commit,
   below, says.

A change that ticks nothing, an item short of done or one after the item's
tick, still goes up as §9's question, auto-pilot or not: auto-pilot's grant
covers an item judged done, and `ele run commit` refuses such a change
without the user's yes. So does a tick that rests on the user's evidence or
ruling, or wants a reword accepted, as §7 says: auto-pilot's grant does not
cover what only the user can give. So does a change naming a control path,
an agent's or CI's own configuration: a path with a `.claude`,
`.claude-plugin`, `.github` or `.husky` component, a file under
`.gitlab/ci/` ending `.yml`, or a file named `.gitlab-ci.yml`, `.mcp.json`,
`.pre-commit-config.yaml`, `AGENTS.md`, `CLAUDE.md`, `CLAUDE.local.md`,
`GNUmakefile`, `Makefile`, `Taskfile.yml`, `Taskfile.yaml`,
`Taskfile.<name>.yml` or `Taskfile.<name>.yaml`, at any depth and in any
letter case. After step 1, ask §9's question from its step
2 in place of writing the tick, so a `Hold` leaves none; `ele run commit`
refuses such a change under auto-pilot without the user's yes. Once the tab
has asked its commit question, `ele run commit` wants the user's own yes,
and the coordinator answers no commit question by auto-pilot. An `align-<n>`
tab's plan edit is the exception and commits as above. Read the mode again
with `ele run tab` before step 2, not from an earlier turn: the user can
switch it back. Under `manual`, §9's question is asked.

§9 is done under auto-pilot when the report is recorded and the commit is
made.

## A refused commit

`ele run commit` records each refusal for the coordinator, which can prompt
no tab: a tab that ends its turn on a refusal waits for the user to come to
its window. So never end the turn there, and never work around a refusal
with `git`. What the refusal names decides the next step, auto-pilot or not:

- **Yours to clear.** The subject is no conventional commit; a path is
  outside the checkout or is a directory; the checkpoint's record does not
  cover a path, the checkout within the path cap; the plan file is not among
  the paths, does not parse as it stands, or ticks anything but the item; an
  `align-<n>` tab's plan file is as last committed; git refused the commit
  on a hook the change can satisfy, such as a formatter's or a linter's; or
  the item has not reported. Fix what it names and run `ele run commit`
  again. Where a path's bytes changed or the record does not cover it, first
  let §8 re-review the change and finish §10 to §12, so the checkpoint's
  record covers it. Where the item has not reported, run `ele run report`
  first; where it has, run none in between: the user's yes counts from the
  tab's last report, so a second report asks for a new one.
- **No yes found.** The refusal ends `no picker answer in a coordinator's
  transcript says Commit to <item> since …`. Ask §9's question again, from
  its step 2, its text holding the refusal as printed after the subject and
  the paths, and commit on the answer. Under auto-pilot this refusal comes
  only for a change that ticks nothing, a change naming a control path, a
  tab that asked its commit question, or once the user has switched the mode
  back.
- **Committed but not recorded.** The error holds `committed <sha> but
  could not record it`: git made the commit, and the run's next record of
  commits takes it as the tab's own. Do not commit again; stop as after a
  commit.
- **Anything else**, such as `run_commits` being off, a signing failure, a
  plan file that does not parse as last committed or a checkout past the
  checkpoint's path cap, whose dirty files the tab cannot clear alone, is
  the user's to settle. Ask one question through the question tool: its
  text the refusal as printed and what it waits on, its options `Retry` and
  `Hold`, neither marked recommended, since only the user knows whether what
  it names is settled. On `Retry`, run `ele run commit` again; on `Hold`, do
  as §9's Hold says.

Done when the commit is made, §9's question is asked again, or a question
naming the refusal is asked.
