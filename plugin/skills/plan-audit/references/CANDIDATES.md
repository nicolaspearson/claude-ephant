# Candidates mode

With `candidates` alone, each due plan candidate gets one disposition: promote,
snooze or drop. It runs alone: none of ticket-audit's sections and none of
`SKILL.md`'s methods, so it builds no corpus and launches no subagent. Read a
plan or the code only where a disposition needs it, such as which active plan's
`## Why` a candidate serves. A candidate is never closed: `ele reminder close`
refuses one, since a close would drop it without a reason.

## Which candidates

```sh
ele context --project <name>
```

`<name>` is the repository's basename. Its `Plan candidates` list holds every
live candidate of the project, the owner's global ones and the everywhere ones,
oldest by chain age first, each as
`- due <due>, <kind> <id>: since <date>, <n> snoozes: <words>`. A candidate is
due when its due date is today or earlier, or, shown `due undated`, a candidate
still saved as a question, when its `since` date is more than 14 days ago. The
rest wait for their date.

Done when each due candidate is listed with its id, since date, due date and
snooze count, or there is none, which is said in one line before stopping.

## Scope

Every note written for a candidate takes the candidate's scope: `--global` for
an owner-wide one, `--everywhere` for an everywhere one, none for the
project's. `ele reminder list` shows a reminder candidate's scope in its
brackets. A question candidate's scope is not shown, so its notes take the
project's; `ele remember` refusing with `has no note <id> to supersede` means
the candidate is an everywhere one, its note rerun with `--everywhere`.

Done when each due candidate's scope is known or taken as the project's.

## Splits and merges

- **Split**: a candidate holding several ideas, a bucket merged before merges
  had to be one decision, cannot take one disposition. Each idea takes its own,
  asked apart below, and each is written as a note superseding the bucket, so
  each keeps the bucket's age. Ask every part before writing any: the first
  note written takes the bucket off the list. A part snoozed, or promoted to a
  new plan, is written as a reminder of its own words, never through
  `ele reminder snooze`, which copies the whole bucket and refuses once
  another part is written; a part for a new plan is due today, so it stays due
  until `/ele:plan new` supersedes it, and the report names its id:

  ```sh
  ele remember --kind reminder --due <date> --supersedes <bucket id> "Plan candidate: <the part's words>"
  ```

  Either counts as a snooze of the bucket, which `ele remember` does not cap,
  so a bucket snoozed 3 times offers its parts only promote to an active
  plan's inbox and drop
- **Merge**: due candidates of one scope that are one decision, the same work
  for the same reason, take one disposition together. A promote or drop
  decision supersedes each, repeating `--supersedes`. A snooze first merges
  them into one reminder, then snoozes that. The merge is due on the earliest
  due among them, a member still saved as a question counting as today, so a
  merge puts none off; it is worded to cover each member, never one member's
  words as written, which `ele remember` refuses as already said where that
  member is a reminder:

  ```sh
  ele remember --kind reminder --due <earliest due> --supersedes <id> --supersedes <id> "Plan candidate: <words>"
  ```

  Never merge candidates that would take different dispositions: a grab-bag
  cannot be promoted or dropped as one. A merge's snooze count is its members'
  highest

Done when each due candidate is one idea, or one of a group that is one
decision.

## Dispositions

Recommend one for each, with its reason:

- **Promote**: the work is worth a plan now
  - Into the inbox of the active plan whose `## Why` it serves, from
    `ele plan list --project <name>`, naming the plans in the question when
    several could take it. Run
    `(cd <root> && ele plan inbox <plan path> "from a plan candidate review: <words>")`,
    `<root>` the plan's checkout, which appends it dated today under its
    `## Inbox`, citing no ele data, as `plan/SKILL.md`'s format says, in the
    skills directory holding this skill's base directory. An `ele` older than
    that answers `ele: unknown plan subcommand`: say so, write no superseding
    decision, and report the candidate left due, naming updating `ele`.
    Then write a decision superseding the candidate:

    ```sh
    ele remember --kind decision --supersedes <id> "Promoted to <plan path>'s inbox: <gist>"
    ```

  - Serving no active plan, a new plan. Only the user starts `/ele:plan`, so
    write nothing: the candidate stays due, and the report names
    `/ele:plan new <name>` with the candidate's id, whose step 4 writes the
    superseding decision once the plan starts
- **Snooze**: not now, but worth another look. A date after today, 14 days out
  unless its reason gives another:

  ```sh
  ele reminder snooze <id> <date>
  ```

  A candidate still saved as a question is converted by its first snooze, which
  spends none. One at 3 snoozes is refused, so offer it only promote and drop
- **Drop**: not worth a plan. The reason stops the idea being proposed again:

  ```sh
  ele remember --kind decision --supersedes <id> "Dropped plan candidate: <gist>; <why>"
  ```

  Where the work is already done, the drop says where; a decision on the
  newest wording keeps every earlier wording closed:

  ```sh
  ele remember --kind decision --supersedes <id> "Done: <where>; <gist>"
  ```

A promote or drop decision never starts `Plan candidate`: `ele remember`
refuses that start on anything but a dated reminder.

## Ask

Ask as `reference/asking.md` in the plugin root says, one question per
candidate, split part or merged group, whatever `auto_note_writes` says. Each
`question` holds its id or ids, since date, snooze count, words and your
recommendation with its reason; `header` `candidate`; options `Promote`,
`Snooze` and `Drop`, the recommended one first, with no `Snooze` at 3
snoozes. An `Other` naming another plan, date or reason is written as given;
any other `Other` is asked again before anything is written for that
candidate. Write each answer as the disposition above says.

Done when every due candidate has its answer written, or its `/ele:plan new`
named.

## Report

- Each due candidate with its disposition and the id, path or date written
- Each `/ele:plan new <name>` to run, with the candidate ids it promotes
- Each plan file edited and left uncommitted
- How many candidates are due and how many wait for their date, the soonest
  date among those
