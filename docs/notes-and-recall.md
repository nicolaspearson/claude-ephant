# Notes and recall

ele gives a session two kinds of memory. Notes are the short, approved record a
session starts with: decisions, open questions and dated facts. Recall searches
everything earlier sessions said, whether or not anyone kept a note.

## Notes

A note is one to three lines. It holds:

- **decision**: what was decided and why, above all when it rejected the
  obvious alternative
- **question**: something left open, shown at every start until a later note
  answers it
- **fact**: a dated fact about the environment that the code does not hold,
  such as `as of 2026-10-01 the staging database is read-only`

A note never describes the code. The code says what it does, and a note that
restates it is wrong the day the code changes.

[Handoffs and reminders](handoffs-and-reminders.md) are notes too, with their
own rules, and so is the record of an active [plan](plans.md).

### Saving one

Ask for it in your own words: "remember that we chose SQLite over Postgres
because the binary must have no server". The `/ele:remember` skill words the
note, saves it and reports its id.

ele also asks. When a turn ends after work, its Stop hook asks Claude to
propose what is worth keeping, once per stretch of work between checkpoints,
and again an hour after it asked if work has happened since.
Your terminal shows the ask as `Stop hook feedback:` under Claude Code's
`Ran <n> stop hooks` line, not as a hook error, and the turn carries on.
It never asks during a checkpoint, or a `/ele:review` once its reviewers start,
since both end turns mid-run. A [`/ele:write-report`](reports.md) run's own
questions and files, a pull request body's included, raise no ask, but work done
before it still does. It never asks in a run tab either: its notes go into its
report for the run's coordinator to propose; see
[Plans](plans.md#working-through-one). The questions a run's coordinator
relays for its tabs during `/ele:super-agent` raise no ask of their own, as a
plan run's do not. The `notes_ask` option off stops it asking.
Claude puts each proposed note to you as a Write or Skip question, and writes
the ones you approve. With the `auto_note_writes` option on, it writes them
without asking and reports each id, so a wrong one can be undone; a plan
candidate, and a decision that settles one, is still asked, unless an answer
you already gave in the session, such as "write every proposal", covers it.

`/ele:wrap` does the same at the end of a session, together with plan progress,
open questions to grill, note or defer, a [recipe](recipes.md), due reminders
and a handoff.

From a terminal, `ele remember` saves one directly:

```sh
ele remember --kind decision "Ship SQLite, not Postgres: the binary must need no server"
ele remember --kind question --global "Should staging deploys need a second approver?"
```

- A note belongs to the working directory's project unless `--project <name>`
  names another; `--global` makes it apply to every project of the owner
- `--everywhere` makes it apply to every session on the machine, whatever its
  owner, owners added later and directories no owner covers included: a note
  about the machine or your tooling, saved once. It is filed under
  `notes/_all/`, takes no `--global`, `--owner` or `--project`, and is never a
  handoff. `ele context`, `ele reminder`, `ele forget` and `ele recall` reach it
  from any owner's directory; `ele reminder` and `ele forget` from a directory no
  owner covers too
- `--supersedes <id>` replaces an earlier note. A decision that supersedes a
  question answers it
- ele refuses a note whose words a live note already says, and names that note

### Changing one

No command edits a note in place. To reword one, save the new wording with
`--supersedes <old id>`: the old one stays searchable, marked superseded.

A note saved by mistake goes with `ele forget <id>`, which moves its file out of
the index into `forgotten/`. `ele forget --restore <id>` brings it back. A note
the forgotten one superseded is live again unless another note still supersedes
it; `ele forget` names each one live again. A plan candidate whose work is
done is closed by a decision that supersedes its newest wording,
`Done: <where>; <gist>`, which keeps every earlier wording closed; `ele forget`
says so when the note it brings back is a plan candidate.

Notes are Markdown files under `notes/<owner>/` in the
[data directory](data-and-privacy.md#storage), and can be edited by hand; the
next sync picks up the change, and names any file it cannot read; a line can be
any length. A file named for a note id must stay one plain name, and so must
each id in `supersedes`, or the note reads as invalid.

### Flags

A flag marks a moment of a session as good or bad, with why, so a later look
at what went well or badly can find it. Say `/ele:flag bad you ran the whole
suite when I asked for one package`, or run `ele flag good|bad "<why>"`; it is
stamped with the session and the time. `--session <id>` flags an earlier
session at its last entry, or at `--at <time>`, an entry's timestamp from
`ele show`. `ele flag list` shows the project's flags with their times, and
`ele show <session> --at <time>` opens the session at one. A flag never shows in the
start block or in `ele context`.

### What a session starts with

At startup, after `/clear` and after a compaction, the session opens with a
block ele prints for its project and owner:

1. Pending handoffs, on startup and `/clear` only
2. Active plans, with the next item
3. The checkout's specs, by path, with `/ele:spec` to pick one up
4. Each live run started from this checkout, with its tabs, questions and
   open actions; see [Commands](commands.md#specs-and-runs)
5. Reminders that have come due: from their date's local midnight, or from
   their date and time. Plan candidates are left out, so nothing tells Claude
   to close one
6. Plan candidates that have come due, up to the oldest three by when the
   idea was first written, each with how often it was snoozed, then a count of the
   rest and `/ele:plan-audit candidates`. A candidate still saved as a
   question, from before candidates had dates, is due once it is more than 14
   days old. They show even with the `reminders` option off
7. One line counting the plan candidates (open questions and reminders
   starting `Plan candidate` then `:`, `(` or `,` in any case), how many are
   due, and the oldest one's first date; `/ele:plan-audit` groups them
8. Every other open question, then decisions and facts, newest first.
   Decisions and facts are held to about 1,500 tokens, oldest cut first;
   questions are cut only when the whole block grows too long for Claude Code
   to show
9. A closing line counting what was not shown and how to search

You see items 1 to 7 too, when they apply, after a notice if ele has moved its
data directory. The candidate line sits under `Notes from ele:`, and a `----`
line separates each part from the next. Claude's copy has no separators.

As of 2026-12-18 (Claude Code 2.1.345), Claude Code shows only a short
preview of each hook output field past 10,000 characters, so ele keeps the
block, and your copy of it, under that whatever is pending. Each section gets
a share: a list shows as many entries in full as fit, then shortens or counts
the rest and names the command that lists them all, such as
`ele handoff list` or `ele reminder list`. Handoffs take what the other
sections leave, so with many pending the oldest may show as one line or a
count.

`ele context` prints every open question, decision and fact for the project
and its pending handoffs, with no budget, for when the block cut some. Plan
candidates follow the decisions and facts in a list of their own, oldest
first, each with its due date, `undated` for one saved as a question, and its
snooze count. `ele stats` counts each owner's live plan candidates.

## Recall

Ask in your own words: "did we already decide how retries work?" The
`/ele:recall` skill searches, then opens the discussions worth reading. From a
terminal:

```sh
ele recall retry backoff
ele recall --since 30d --kind note,prompt migration
```

- Every word must appear. Words are matched as plain text, so punctuation and
  search operators mean nothing special
- Results are grouped by session, best match first: notes, then what you typed,
  then conversation and sent heads-ups, then tool calls, each with a short
  snippet
- A session's heading ends with its title: the name you gave it with
  `/rename`, else the title Claude Code generated, else its first prompt. The
  `resume` line under it is the command to pick it up again from a new
  terminal, such as `cd '<directory>' && claude --resume <id>`, with
  `CLAUDE_CONFIG_DIR` set when the session belongs to a profile other than
  `~/.claude`. An omp session's line is
  `cd '<directory>' && omp --resume '<transcript file>'`. Once Claude Code or
  omp has deleted a session's transcript, the line says so, and `ele show`
  still reads it from ele's archive
- It searches the current directory's owner. `--project <name>` narrows to one
  project, `--owner <name>` searches another owner, `--all` every owner
- `--kind` takes `note`, `prompt`, `heads-up`, `conversation` and `tool`;
  `--since` a local day or a number of days back, as `7d`; `--limit` caps the
  matches, 20 by default

Recall syncs first, so the session you are in is searchable. `--no-sync` skips
that.

### What is searchable

What you typed, Claude's replies, and one line per tool call: the tool and its
main input, such as the command run or the file edited. A "You should know"
note you send into the session, with Chat in main session or as its own
`✦ Heads up ·` line, is its own kind, `heads-up`; a note you do not send never
reaches the transcript and is not indexed. Tool output, thinking and
compaction summaries are not indexed. Sessions started through the Agent SDK
are archived but not indexed, so automated runs do not flood the results.

### Reading a whole discussion

`ele show <session>` prints a session's entries; a unique prefix of its id is
enough. `--around <text>` centres on the first entry containing the text, and
`--context <n>` sets how many entries show either side. Without `--around` or `--at`, it
prints from the first entry, or from `--from <n>`, until its output limit, and
its last line names the `--from` that continues; `--all` prints the whole
session, every entry in full.

`ele show --note <id>` opens the session a note came from at the discussion that
produced it. In the block a session starts with, a note from a recorded session
carries that session's id, and the block names this command once after the
notes.
