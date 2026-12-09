---
description: Audit ele from its own records over a window, by default the last 7 days. It reads Stop-hook blocks with their replies, the notes-ask replay, the checkpoint log and the mining backlog's age, and proposes what it finds as plan candidates in this repository. Use when asked to self-audit ele, to check how ele's hooks and checkpoints behaved lately, or what in ele's own records is worth a plan.
name: self-audit
---

# Self-audit

Read ele's records over a window and turn what they show about ele's own behaviour into plan candidates in this repository. The records span every owner and project ele indexes, since ele misbehaves wherever it runs. Read them through the ele CLI only. Never read transcripts, hook logs or files in ele's data directory, since the CLI is what a contributor's checkout can test. Run from the root of this checkout: `ele context` and `ele remember` take their project from the working directory.

## Window

The window is the last 7 days unless the user names another, and it runs from local midnight on its first day through now. Take the first day as a date, `date -v-7d +%F` on macOS or `date -d '7 days ago' +%F` elsewhere, and give that date to the blocks, replay and checkpoint sources: `ele stop-check --replay --since` refuses `Nd`, and the other two take a date as the window's start, so their figures cover the same days. Mining is not windowed: its age is its own.

Done when the first day is a date.

## Read

Make a scratch directory with `mktemp -d` and write each source's output and errors to files in it, the directory's path written into every later command. A shell call may keep no variable for the next. Run `ele version` first and keep its output for the report.

1. **Blocks.** `ele events --kind hook-block --since <first day> --limit 0 > <dir>/blocks.jsonl 2> <dir>/blocks.err`. `--limit 0` matters: without it, events prints only the newest 200, and a week can hold more than twice that. This call syncs the index, so the `ele mine` calls pass `--no-sync`
2. Then the slow ones together, in one message, each as its own background shell call:
   - **Replay.** `ele stop-check --replay --since <first day> > <dir>/replay.jsonl 2> <dir>/replay.err`, a minute or two for a week
   - **Checkpoints.** `ele checkpoint stats --since <first day> > <dir>/stats.txt 2> <dir>/stats.err`
   - **Mining.** `ele mine --report --no-sync > <dir>/mining.txt 2> <dir>/mining.err`, about a minute. The report does not print the mining watermark, so the age is the oldest unjudged unit's: `ele mine --no-sync checkpoint-runs > <dir>/units-runs.jsonl 2> <dir>/units-runs.err` and the same for `review-cycles` into `units-cycles`. The listing shows only units past the watermark that are not held; its error output counts the units held until their session has been quiet an hour, and, when any unjudged unit sits at or before the watermark, prints `at or before the watermark <time>: <n>`, which then makes the age at least the watermark's, since those units sit at or before it and are older than any listed. An empty listing from a command that exited 0 is not a failure: nothing past the watermark is unjudged beyond the held units, so with no watermark line either, mining is current but for those. Listing units makes no model calls. Never run `/ele:mine`: it is typed only and costs model calls

A source whose command exits non-zero, or whose output is empty (an empty mining listing aside, as above), is named in the report with its command and its error output, and the other sources are still read and reported.

Done when each source has its output or its failure in the directory.

## Figures

Each figure is a count with its denominator, taken with `jq` or read from the text output:

- **Checkpoint-gate blocks**, those with `.attributes.changed`: how many, how many were `checkpointed`, and of those not, how many `disputed`. Quote the first 200 characters of each unchecked block's `reply`, with its project and date: the reply is the session's first answer to the gate, before the next prompt, and shows what the gate mistook
- **Notes-ask blocks**, those with `.attributes.noted` present: how many, and by `.attributes.work` (`edits`, `bash`, `question`, `none`), how many were followed by a note before the next prompt (`noted`), only after the user's reply (`notedOnReply` alone), or neither
- **Other blocks**, with neither attribute: how many, each with its `reason`'s first 80 characters
- **Blocks by version**: each kind's counts split by `.attributes.eleVersion`, so a change that shipped mid-window shows as a shift between builds
- **Replay**: how many Stops; how many `asked`, the hook's recorded ask, and `asks`, the ask the hook as built would make now; the Stops where the two differ, both ways, with their project and timestamp, split by `stop`, since a `placed` Stop, inferred where the transcript records none, is approximate and a `recorded` one is not; and the counts of `whyNot` and of `trigger`
- **Checkpoints**: the stats' first line (checkpoints and reviews since the first day), its Mode and Scope lines, and each source in Who found what with at least 5 verdicts and a refuted share of a third or more
- **Mining**: in each analysis, the age in days of the oldest unit listed, or at least the watermark's age where the error output printed one, or current where it listed nothing and printed none; the units listed, held and behind the watermark; and the report's headline figures

Done when each source that returned output has its figures.

## Findings

A finding is a pattern in ele's behaviour worth a plan, with figures as its evidence. A figure where nothing is wrong is reported, but it is not a finding. Look for:

- Unchecked gate blocks, disputed ones above all, whose replies share a cause: say what the replies show the gate matched. Each block's turn stays unread here
- Notes asks followed by no note, by work kind: a large share of asks after `bash` or `question` work with no note following means the ask fires where nothing was worth keeping
- Replay divergence: Stops where the hook as built decides differently from the recorded one, either a fix that landed since or a regression. The replayed build is `ele version`'s; the recorded Stop's build shows only where a block at that Stop carries `eleVersion`, so name it there and say it is unknown elsewhere
- A checkpoint source refuted a third of the time or more: a reviewer or gate step producing noise
- Mining older than 30 days: reported with the note that `/ele:mine` would refresh it, never proposed, since it is the user's run to make, not work for a plan

Each finding states the window, the ele version or versions it was seen on, its figures and the quotes it rests on.

Done when each pattern the figures show is a finding or set aside with its reason.

## Skip check

Before proposing, read what already holds a cause:

- Every live candidate in `ele context`'s `Plan candidates` list, due or not
- The active plans `ele plan list` names, and in each plan file its `## Actions` items and `## Inbox` lines

A finding whose cause one of these already names is skipped, judged by cause rather than words: `ele remember` refuses only a note with the same words, so a candidate reworded would slip past it. List each skipped finding with what held it: the candidate's id, or the plan's path with the item's name or the inbox line's date.

Done when every finding is to propose or skipped with what held it.

## Propose

Hand each finding not skipped to `/ele:remember`'s Propose section as a plan candidate, worded as its What a note holds says, with the window, the version and the figures inline. Write no other note, neither fact nor question nor decision. The figures go in the report, not in notes, and a notes ask from the Stop hook during or after the run is answered by the candidates already written.

Done when every proposed candidate is written, declined or refused, each with its id or the reason.

## Report

In this order:

1. The `ele version` output, and the window's first day through today
2. Each source's figures, or for one that failed or returned nothing, its command and error output
3. The candidates written, each with its id and words; those declined; and any `ele remember` refused, with the id of the live note it named
4. The findings skipped, each with what held it
5. The mining age, with `/ele:mine` named when it is past 30 days

Done when the report is shown.
