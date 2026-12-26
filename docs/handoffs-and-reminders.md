# Handoffs and reminders

## Handoffs

A long session pays for its whole context on every turn, so the natural stopping
point is the time to start fresh. A handoff is a note of up to three lines that
the next session in the project opens with. Its first line points at the next
task: a plan item, as `Next: <plan path> <item name>`, or an issue or merge
request, as `Next: <url>`; otherwise `Next:` and the task in words. The rest says where the
work stands.

1. Ask for one with `/ele:handoff`, or say yes when `/ele:wrap` proposes one
2. Run `/clear`
3. Type `continue`

Before `/clear`, `/ele:handoff`'s last line names anything still yours to do,
`Yours before /clear: …`, as `/ele:wrap`'s does.

The handoff shows only at startup or after `/clear`, never on resume or after a
compaction, so it is not used up by a session that did not start the work
afresh.

- Unless the `lone_handoff_pending` option is on, a lone pending handoff is
  marked shown when the session opens with it, and does not show again. One
  too long for the start block is listed and asked about instead, and stays
  pending
- With several pending, the session lists them and asks which to pick up. The
  ones you pick or drop are closed with `ele handoff close <id>`; the rest show
  again at the next start, so a second stream of work is not lost. When they
  would not all fit the start block, as many of the newest as fit show in
  full, then older ones as one line each, then a count; `ele handoff list`
  shows them all
- With the `lone_handoff_pending` option on, a lone handoff is asked about as
  several are, and shows at each start until you pick or drop it

`/ele:handoff list` shows pending and closed handoffs. The same from a shell:

```sh
ele handoff list            # pending handoffs, newest first
ele handoff list --all      # with closed and superseded ones
ele handoff reopen <id>     # show a closed one again at the next start
```

### Wrapping up

`/ele:wrap [what the next session is for]` ends a session without losing what
the next one would have to work out again. Claude starts it only when you ask
to wrap up. It gathers, then asks about each in one round of questions, and
grills any open question you choose to settle after the rest:

- a progress line for a plan item the session worked
- work put off, as an inbox item of the plan it serves, or a plan candidate
  when it serves none, a reminder saying why it is worth a plan and due 14 days
  out (see [Reminders](#reminders))
- each question the session left open, or choice it did not settle, to grill,
  keep as a question note, or make a plan candidate; one settled by grilling
  becomes a decision note
- notes worth keeping, as `/ele:remember` words them
- a recipe for a procedure the session ran, unless the `recipes` option is off
- due reminders whose subject the session finished, to close; a plan candidate
  the session finished is never closed but superseded by a decision saying
  where it was done
- a handoff, unless the start block alone sends the next session to the right
  place

It writes only what you approve; with `auto_note_writes` on, notes and the
handoff are written without asking, and an open question, a recipe, a plan
candidate and a decision superseding one are still asked. An answer you already
gave in the session, such as "write every proposal", answers an open question,
a plan candidate and a decision superseding a candidate without a second ask,
an open question being kept as a question note. It ends with one line saying
what to do next, such as `/clear, then continue`. That line first names
anything still yours to do, as `Yours before /clear: …`: a file to commit, a
branch to push, a command it printed for you, a deploy. It checks each
repository the session touched for commits or a branch not yet pushed, naming
a pull first for a branch also behind its upstream, and, for a branch whose
upstream is gone, a delete if merged, else `push -u`, in place of any push for
that branch. A branch with no commits yet, a fresh clone of an empty repository
included, is named `push -u` only when the line also names a file to commit in
its repository. When no handoff, progress line or deferral is written, work you
chose not to record ends the line with `lost at /clear`.

### When to hand off

As a session's context grows past 150k tokens, ele's Stop hook suggests a
fresh start, once per further 100k; the `compact_hint_at` option moves that
threshold, and 0 turns the suggestion off:

- Mid-task, `/compact`, with the active plan's next item as its focus
- Otherwise, `/ele:wrap`, which offers notes, a handoff and due reminders to
  close, then `/clear`

The suggestion can come a turn late: Claude Code can run the hook before the
turn's own size is written to the transcript.

A checkpoint at or past the same threshold ends its report by proposing
`/clear` once its commit lands, since a checkpoint's end is a natural break.
It proposes `/ele:handoff` first only where the change leaves work no plan
line carries: no active plan holds it, or you declined the plan line the
checkpoint proposed. 0 turns this off too.

`ele context --size` prints the running session's context in tokens.

## Reminders

A reminder is something to come back to on a date. It shows at every session
start in its project from its due date until you close it:

```sh
ele remember --kind reminder --due 2026-11-01 "Renew the staging certificate"
```

Or say "remind me on the first of November to renew the staging certificate",
and `/ele:remember` works out the date. `--due 2026-11-01T15:30` shows it from
that local time instead of from the start of the day. A reminder only shows at a
session start, `/clear` or compaction, so one due at 15:30 appears at the first
of those after it, not at 15:30 in a session already open.

```sh
ele reminder list                # open reminders, due or not, soonest due first
ele reminder close <id>          # done or dropped
ele reminder reopen <id>         # open it again
ele reminder snooze <id> <date>  # look at a plan candidate again on that date
```

A reminder saved with `--global` shows in every project of the owner; one saved
with `--everywhere` shows in every session, whatever its owner, and closing it
from any directory closes it for all.

A plan candidate, work put off that may be worth a plan, is a reminder starting
`Plan candidate:`, due on the date to look at it again. `ele remember` refuses a
note starting `Plan candidate` in any case, then `:`, `(` or `,`, unless it is
a reminder with `--due` and no `--every`, naming the date 14 days from today;
`ele reminder close` refuses to close one: it is promoted, snoozed or dropped
instead, so it never goes without a reason.

Due candidates show at session start in a section of their own after the
reminders, `Plan candidates due`, the oldest three in full where they fit and
a count of the rest, whatever the `reminders` option says. `ele reminder list` marks each
candidate with the date it was first written and how often it was snoozed,
and says how to dispose of one.

`ele reminder snooze <id> <date>` defers a candidate: it writes a reminder
that supersedes it, with the same words, due on a date after today. A
candidate still saved as a question can be snoozed too, which makes it a
dated reminder without counting as a snooze. After 3 snoozes it is refused,
and the candidate must be promoted or dropped.

Candidates written before they were reminders are still questions.
`ele reminder convert-candidates` shows what converting them would do, and
`--apply` does it: each becomes a reminder with the same words and date,
superseding the question, due oldest first, 5 a week in each project, each
owner's project-less candidates and the everywhere ones, so the backlog comes
due a batch at a time. It covers the current directory's owner and the
everywhere notes; `--owner <name>` or `--all` covers others. A run cut short
names the candidates left, and running it again starts each group's next batch
a week after the latest due it already gave, or today if that is later. To
undo one, `ele forget <id>` on the reminder brings its question back.

### Nudges

A nudge is a reminder that comes back. `--every <interval>` makes one, as
`5m`, `2h`, `7d` or a bare number of days; closing it hides it for that long,
then it is due again:

```sh
ele remember --kind reminder --every 7 "Review open dependency updates"
```

With no `--due`, a nudge is due today. `--done-file <path>` ties it to a file
that something else writes when the work is done, such as a weekly report: the
nudge is next due that long after the file last changed, and due at once while
the file cannot be read, which closing it says. An interval of whole
days re-arms to a date, shown from the start of that day, and `24h` counts as
one day; a shorter one re-arms to the minute, rounded up so it never shows
early. A nudge never closes for
good; `ele forget <id>` removes it.

A candidate review nudge reminds you each week to walk the due plan candidates.
Save one per owner, global so it shows in every project:

```sh
ele remember --kind reminder --global --every 7d "Candidate review: walk the due plan candidates with /ele:plan-audit candidates"
ele remember --owner work --kind reminder --global --every 7d "Candidate review: walk the due plan candidates with /ele:plan-audit candidates"
```

Run the second from one of that owner's projects, or add `--project <name>`,
so the note does not carry a project of another owner. When it is due, session
start lists it first among the reminders and adds that owner's due candidates
to its line, counted by project, then `global` and `everywhere`:
`Due plan candidates: api 4, console 2, global 1; /ele:plan-audit candidates in each project walks them.`
Only the owner's own projects are counted. A reminder only counts as the
review nudge if it is global and its words start `Candidate review` followed
by `:`, `(` or `,`.

The `reminders` option, on by default, turns every reminder off when set to
`false`, except the candidate review nudge. Reminders can still be saved,
listed and closed. Due plan candidates still show.
