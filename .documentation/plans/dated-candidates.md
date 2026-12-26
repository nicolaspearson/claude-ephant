---
kind: plan
created: 2026-12-07
spec: .documentation/specs/design.md
---

# Dated plan candidates

## Why

Plan candidates get lost. A candidate is a `question` note with no state, no
date to look again and nothing that forces a decision, so it leaves the list
only when the user happens to run a plan audit, and the start block's
`newest <date>` hides how old the oldest is. More are written than resolved.
This plan gives every candidate a look-again date, shows the due ones until
each gets a disposition, and makes review a weekly habit, the pattern GTD's
weekly review, Linear's triage snooze and `actions/stale` share: a closed set
of dispositions, a dated deferred state, and a scheduled review separate from
capture.

## Requirements

1. Every plan candidate written from now on states why it is worth a plan and
   carries a look-again date, 14 days by default; `ele` refuses an undated
   one. Converted candidates keep their words
2. Due candidates show at session start, the oldest few in full and the rest
   counted with a pointer to `/ele:plan-audit candidates`, until each is
   promoted, snoozed or dropped with a reason; nothing expires on its own
3. The start block shows how many candidates have reached their look-again
   date, and the oldest candidate's date, not the newest
4. A weekly reminder per owner shows each of that owner's projects with its
   live count of due candidates and names `/ele:plan-audit candidates`, which
   gives each due candidate in a project one disposition
5. Existing candidates convert, dry run first, staggered oldest-first
6. Handoffs stay as they are; the `lone_handoff_pending` trial's verdict is
   recorded with its reason, and any change it calls for leaves as a plan
   candidate

## Context

- As of 2026-12-26: a two-week trial ran 2026-12-07 to 2026-12-21: a
  project-scoped weekly nudge, body starting `Weekly candidate review`, in
  claude-ephant and a work project of another owner, and
  `lone_handoff_pending` on for this user. Candidate success: oldest
  candidate under 21 days and the over-14-day count falling in both. Handoff
  measure: of the handoffs re-shown, how many were then picked against
  closed unpicked. It failed its candidate measure in both projects and its
  handoff measure could not be read; the baseline and re-taken figures are
  under trial-verdict
- As of 2026-12-26: `cmd/ele` `writeSessionStart` shows `reminderSection`
  with the `reminders` option on, and with it off only for a due candidate
  review nudge, telling the session to close a reminder once done and how a
  recurring one re-arms; the `Plan candidates due` section shows whatever
  the option says
- As of 2026-12-26: session start reads the resolved owner's folder and
  `_all` (`notes.ReadFor`); another owner's notes are read only into
  `foreignPlans.ownerNotes`, kept apart from them

## Decisions

- A candidate is a `reminder` whose body starts `Plan candidate:`, due on its
  look-again date: an existing kind, so an older `ele` still reads it
  - rejected: `due` on a `question`, because an older `ele` would drop every
    candidate as invalid, a two-release rollout
  - rejected: a `candidate` kind, because of the same forward-compat cost and
    more ceremony than the lifecycle needs before it is proven
- Default look-again date is 14 days from writing; a writer may name another
  with a reason: twice the inbox item warning, and the backlog this targets is
  everything past 14 days
- `ele remember` refuses a candidate, matched as `isPlanCandidate` matches,
  unless it is a reminder with an explicit `--due` and no `--every`, its
  message naming `--kind reminder --due <date>` with the date printed as 14
  days from today, so a session on an old skill or deferral rule recovers in
  one step: a refusal fails loudly where skill text drifts across four
  writers. The reason-worth-a-plan half stays in skill text; the binary
  cannot judge it
- A candidate whose work is done is dropped with a decision superseding its
  newest wording, `Done: <where>; <gist>`, which keeps every earlier wording
  closed since the newest stays on disk; `ele forget` stays the undo of a
  mistaken note and, when the note it revives is a plan candidate, says how
  a done one is closed (ruled by the user, 2026-12-26, at candidate-close)
  - rejected: a flag on `ele forget` forgetting a candidate with every
    earlier wording, because it adds a second way to close one, against
    forget undoing only mistakes
  - rejected: refusing `ele forget` on a candidate, because forgetting a
    mistaken snooze or rewording must bring the earlier wording back
- Dispositions are exactly three: promote (inbox item of the active plan it
  serves, asking which when several, else `/ele:plan new`, then a superseding
  `decision` naming where it went, so it leaves the due list and recall can
  trace it), snooze (a superseding reminder with a new due), drop (a
  superseding `decision` giving the reason). Drop and promote decisions take
  their place in the start block's decisions budget, oldest cut first: they
  stop an idea being proposed again, and they age out on their own.
  `ele reminder close` refuses a candidate, through a check in
  `applyChange`'s pre-change loop, its message naming `ele reminder snooze`,
  a drop decision and `/ele:plan-audit candidates`, since a bare close loses
  the reason; `ele forget` stays the way to undo a note saved by mistake
- No automatic expiry: silently losing an idea is the failure being fixed.
  Revisit only if dated review does not shrink the backlog
  - ruled by the user, 2026-12-26, at the trial's verdict: expiry stays shut.
    The backlog did not shrink. Where the weekly review ran, 29 candidates
    were settled, about 4 of them in the review and the rest in plan
    sessions, and the backlog still grew; where it never ran, 4 were, all in
    plan sessions. So the failure is a review too rare and late to move the
    backlog, not a missing expiry; review-nudge is built next
- `lone_handoff_pending` keeps its default, false, and stays on for this user
  by config: the trial could not read picked against dropped, since `ele
  handoff close` records neither, and nearly every handoff was closed for
  every owner but hyve, which left 25 pending, 17 of them in one project. A
  record of which it was is proposed as a plan candidate, so a later trial
  can read it (ruled by the user, 2026-12-26)
- A candidate's age is the earliest date in its supersession chain, and its
  snooze count the reminders on the chain's path holding the most, a merge
  not counting itself, less one and at least 0, both derived: no note field,
  so merges and snoozes keep the age. A merge takes the highest count among
  the notes it supersedes and adds no reminder of its own, so merging never
  brings a candidate nearer the snooze cap; a reminder merging chains that
  hold no reminder counts as their conversion. A question in the chain
  neither adds to the count nor resets it. The walk tolerates a cycle or a
  missing id. Past 3 snoozes, `ele reminder snooze` refuses, naming promote
  and drop, and `/ele:plan-audit candidates` offers only those
- `ele reminder snooze` exists for the snooze count and for a verb that
  accepts only candidates; whether `ele remember --supersedes` would refuse
  the same body is left to pickup's premise check, and the command writes
  through `notes.Write` either way
- A merge supersedes only notes that are one decision, never a grab-bag: a
  bucket cannot be promoted or dropped as one. An existing bucket converts as
  it is, and `/ele:plan-audit candidates` splits it when it comes due, each
  decision inside getting its own disposition: splitting takes judgement a
  conversion has not got
- Due candidates get their own start-block section, `Plan candidates due`,
  after reminders and on the same session starts: at most 3 shown in full,
  oldest by chain age first, each with its snooze count, then
  `+N more due; /ele:plan-audit candidates`. Its instruction names the three
  dispositions, not close. It and the review nudge show whatever the
  `reminders` option says: a candidate written and never seen is the failure
  - rejected: listing them in the reminders section, because its instruction
    teaches close, which drops a candidate without a reason
- The count line becomes
  `<n> plan candidates, <m> due, oldest <date>; /ele:plan-audit groups them, ele context lists them.`,
  the oldest by chain age; before conversion an undated `question` candidate
  older than 14 days counts as due and fills the section, so the overdue
  signal holds until conversion; `ele context` prints such a candidate's due
  as `undated`. `ele stats` adds a live candidate count, chain heads only, to
  each owner's notes line, beside its kind counts, which stay as they are;
  it and the review nudge use an owner-wide form of the collector
- One weekly review nudge per owner, `--global --every 7d`, body starting
  `Candidate review`, recognised by that prefix as `isPlanCandidate` recognises
  its own; the start block appends live due counts per project of that owner,
  candidates of global scope under `global` and `_all`'s under `everywhere`.
  The review itself runs per project as `/ele:plan-audit candidates`
  - rejected: one nudge across every owner, because it reads every owner's
    folder at every start, unmeasured, and shows work project names in
    personal sessions
  - rejected: a front matter key marking the nudge, because an older `ele`
    drops a note with an unknown key
- `/ele:plan-audit candidates` is a new mode: due candidates only, each given
  one disposition, with no plan reading or explorers beyond what a
  disposition needs. A path literally named `candidates` is written
  `./candidates`
- Conversion is `ele reminder convert-candidates [--owner <name> | --all]
  [--apply]`, the working directory's owner by default as recall scopes, dry
  run unless `--apply`, on `ele owner`'s plan-then-apply shape. Each live
  `question` candidate becomes a reminder that supersedes it and keeps its
  `Date` and `Time`. Dues are staggered oldest-first, 5 per group a week, the
  first batch due on the day of `--apply` and each later one 7 days after; a
  group is a project, an owner's project-less candidates, or `_all`; a rerun
  after a partial failure continues each group's stagger after its last
  scheduled batch. `--apply` prints each id written; `ele forget <id>` on one
  brings its question back until a later note supersedes it, so
  `run-conversion` takes an `ele backup` first
- Release order: `oldest-line` ships alone first; `candidate-chain` through
  `candidate-skills` are built on one branch and merged together, since an
  old-style candidate falls through any gap between them and skill text
  reaches sessions on a push while the binary waits for a release; creating,
  switching and merging the branch are the user's; `review-nudge` last
- The user's own deferral rule in `~/.claude/CLAUDE.md` is outside the repo:
  `candidate-skills` prints its new wording for the user to apply
- Evals are written for the new behaviour and run only when the user asks for
  `task eval`

## Actions

- [x] oldest-line: change the start block's candidate line to
      `<n> plan candidates, <m> older than 14 days, oldest <date>; /ele:plan-audit groups them, ele context lists them.`
      from the `question` candidates there are today, in `cmd/ele`
      `writeNotes`, which gains `now`
  - done when `cmd/ele` tests over candidates of mixed ages print the older
    count and the oldest date, the five existing literals quote the new
    line, and design.md SessionStart injection and
    `docs/notes-and-recall.md` What a session starts with describe it
  - as of 2026-12-08: older means a `Date` before `now`'s date less 14
    days, by calendar day; tests printing the line pin `now`, or date
    candidates relative to it where they go through `sessionStart`
  - as of 2026-12-08: premise check. `cmd/ele` `writeNotes` builds the line
    from `candidates[0].Date` and takes no time; its one caller,
    `writeSessionStart`, already holds `now`. `liveNotes` sorts newest first,
    so the oldest is the last candidate. The five literals are all in
    `cmd/ele` sessionstart_test.go: `TestRunSessionStartSeparatesTheUsersSectionsOnly`,
    `TestWriteNotesCountsPlanCandidates`, `TestWriteNotesCountsPlanCandidatesAlone`
    and two in `TestWriteSessionStartShowsPlanCandidatesToTheUser`; three of
    them run on the real clock through `sessionStart` or `time.Now()`. 13 test
    calls of `writeNotes` gain the argument. No 14-day constant exists to
    reuse: `internal/plan` `claimAge` is unexported. design.md Session handoff
    names the candidate line by position only, not its wording
  - asserted in the oldest-line commit: `cmd/ele` `writeNotes` tests over
    candidates dated 2026-10-19 to 2026-11-12 at a pinned `now` print
    `5 plan candidates, 2 older than 14 days, oldest 2026-10-19`, a candidate
    exactly 14 days old not counted, and both `sessionStart` paths print the
    line for a candidate 20 days old; each went red under a mutation of the
    cutoff, the boundary, the oldest pick and the `now` passed in
- [x] candidate-chain: a helper walking a note's supersession chain to its
      earliest date and its snooze count, per the Decision
  - done when tests over a merge of several notes, two snoozes (count 2), a
    converted candidate (count 0), a merge of reminder candidates, a cycle
    and a forgotten member give the expected age and count
  - as of 2026-12-08: no transitive supersession walk exists; the one-hop
    `cmd/ele` `supersededBy` is its sibling. A forgotten note moves to
    `forgotten/` and no loader reads it, so a forgotten member is a missing
    id. `internal/notes` `problem` refuses only a self-supersession, so a
    longer cycle reaches the walk. `Date` is `YYYY-MM-DD`, compared as a
    string. Built on `main` at the user's word, not a branch
  - asserted in the candidate-chain commit: `cmd/ele` `walkChain` tests over a
    merge of three questions (earliest member's date, count 0), two snoozes
    (count 2), a converted candidate (count 0), a merge of reminder chains
    snoozed twice and once (count 2), a cycle below the head, a forgotten link
    and a merge with a forgotten member, a question over a reminder (0) and
    between two (1), and a reminder merging two questions then snoozed (1)
    give the expected date and count; each went red under a
    mutation of the reminder step, the merge rule, the kind check, the floor,
    max, min, the walked check and the head date, and the cycle guard's
    removal overflowed the stack
- [x] candidate-writes: `ele remember` refuses a candidate per the Decision;
      `ele reminder close` refuses one in `applyChange`'s pre-change loop,
      naming the three dispositions; `cmd/ele` help text for close says it
      does not take a candidate
  - done when `cmd/ele` tests show the remember refusal for `Plan candidate:`
    and a variant form such as `plan candidate (x):`, with its message, and
    the close refusal with its message; `ele remember --help`, `ele reminder
    --help`, docs/commands.md, `docs/handoffs-and-reminders.md` Reminders and
    design.md Notes and Reminders say the same
  - as of 2026-12-08: `cmd/ele` `remember` refuses with `ele: …` on stderr
    and exit 2; the candidate check goes after the kind checks and before the
    `--due`/`--every` switch, so a question or undated reminder gets the
    candidate message, not the generic one, and a `--supersedes` write passes
    through it. `applyChange` (`cmd/ele` handoff) serves handoff and reminder
    close and reopen; its pre-change loop gains a check only reminder close
    sets. `isPlanCandidate` takes a `notes.Note` and ignores kind. The close
    message names `ele reminder snooze` before reminder-snooze builds it, at
    the user's word; no release until candidate-skills. The wrap and
    plan-audit skills still teach a `question` candidate, which this refuses
    until candidate-skills
  - asserted in the candidate-writes commit: `cmd/ele` tests run
    `ele remember` on a `Plan candidate:` question, a dated question, a
    decision, a nudge, an undated reminder and the variant
    `plan candidate (gateway):`, each refused with exit 2 and the message
    naming `--due` 14 days out, and save a dated reminder candidate;
    `ele reminder close` on a plain reminder and a candidate exits 1 with the
    message naming promote, `ele reminder snooze`, a drop decision and
    `/ele:plan-audit candidates`, closing neither; each went red under a mutation of the kind, due, every
    and day-count terms, the close check and the loop; `--help` for remember,
    reminder and reminder close, docs/commands.md,
    `docs/handoffs-and-reminders.md` Reminders and design.md Notes and
    Reminders state the same
- [x] candidate-display: a candidate collector in `cmd/ele` gathers live
      question and reminder candidates, skipping closed and superseded ones;
      `dueReminders` leaves candidates out; `ele reminder list` marks a
      candidate after the colon its highlight rule matches up to, and its
      trailer names the dispositions when a candidate is listed; a `Plan
      candidates due` section shows per the Decision; the count line goes
      due-based; `ele context` lists every candidate with its due date and
      snooze count; `ele stats` counts candidates per the Decision;
      `internal/highlight` colours the new header
  - as of 2026-12-08: `cmd/ele` `walkChain` gives `""` for a head id missing
    from its map, which sorts before every date; build the map from every
    loaded note, superseded ones included, so a member in another scope does
    not read as forgotten
  - done when `cmd/ele` tests show a due candidate in the new section and
    absent from the reminders section, an undated question candidate older
    than 14 days in it and a younger one not, the cap with its `+N more due` line,
    the section with `reminders` off and in the user's `systemMessage`, the
    due-based count line, `ele reminder list`'s mark still coloured and its
    trailer,
    `ele context`'s listing and `ele stats`'s count, and an
    `internal/highlight` test the header; design.md SessionStart injection,
    Session handoff, Reminders, Plans and Configuration, `internal/config`'s
    `reminders` description, `docs/data-and-privacy.md`,
    `docs/notes-and-recall.md` What a session starts with and
    `docs/handoffs-and-reminders.md` Reminders say the same
  - as of 2026-12-08: `cmd/ele` `writeSessionStart` writes handoffs, plans,
    reminders (gated by `remindersOn`, on every source, resume included),
    then `writeNotes`; each section also goes to `shown`, the user's
    `systemMessage`, and a section printed before `writeNotes` takes its
    room through `unitCounter`. `liveNotes` drops every reminder, so a
    reminder candidate today shows under Reminders' close instruction and is
    missing from the count line and `ele context`; `writeNotes` takes the
    oldest by the note's own `Date`, not chain age. `dueReminders` (via
    `openReminders`, `withNextDue`) has one caller. No collector exists;
    `notesByID(all)` over the owner plus `_all` covers every chain, since
    supersession never crosses owners. `writeNotes`' "no notes" header must
    count reminder candidates once they count
  - as of 2026-12-08: `internal/highlight`'s header rule is one alternation
    a `Plan candidates due` joins; the reminder-list rule matches up to the
    colon after `(scope…)`, the start-block reminder rule up to the colon
    after the id, so a mark or snooze count goes after those colons. The
    `ele reminder list` trailer picks its wording by a `nudges` flag
  - asserted in the candidate-display commit: `cmd/ele` tests show the
    collector skipping closed, superseded and non-candidate notes and dating
    a chain by a member in another project; a due reminder candidate in
    `Plan candidates due from ele` and absent from Reminders; an undated
    question candidate 21 days old in it and one 10 days old not; three
    shown then `+2 more due`; the section shown with `reminders` off and in
    the user's `systemMessage`; the count line
    `7 plan candidates, 5 due, oldest 2026-10-20`; `ele reminder list`'s mark
    still coloured and its disposition trailer only while a candidate is
    listed; `ele context` listing each candidate with its due, `undated` for
    a question, and snooze count; `ele stats` counting live candidates per
    owner; and an `internal/highlight` test of the bold header. Each went red
    under a mutation in the checkpoint. design.md, `internal/config` and the
    four docs pages say the same
- [x] reminder-snooze: `ele reminder snooze <id> <date>` writes a reminder
      superseding the candidate with the new due, per the Decision
  - done when a test snoozes a candidate twice and `ele context` shows the new
    due and a snooze count of 2, refuses a non-candidate and a fourth snooze
    with its message, and the close refusal's message still names it;
    `ele reminder --help`, `cmd/ele` `usage`, `internal/highlight`,
    docs/commands.md, `docs/handoffs-and-reminders.md` Reminders and design.md
    Reminders list it
  - as of 2026-12-08: premise check. `ele remember --kind reminder --due
    <date> --supersedes <id>` with the candidate's own words is refused by
    `cmd/ele` `sayingTheSame` ("already says this"), whose existing notes
    still hold the target, so snooze writes through `notes.Write` itself,
    copying owner, scope, project and body from the target. It does not fit
    `cmd/ele` `applyChange`, which reads every argument as an id and whose
    `refusal` cannot see the loaded notes for `walkChain`; it gets its own
    branch in `reminderCommand`, as `list` has. After three snoozes
    `walkChain` gives 3, so a fourth is refused at 3 or more, over
    `notesByID` of every loaded note. `<date>` takes `notes.ValidDue`, which
    allows a past date. The usage text is `cmd/ele` `usage` in main.go, and
    `ele reminder --help` also prints help.go's `purposes`; `help_test.go`
    ties every usage line to a docs/commands.md code fence. `internal/highlight`'s
    command alternation lacks `snooze`, so the close refusal, list trailer
    and start-block instruction show the command uncoloured today. The close
    refusal already names the command
  - as of 2026-12-08: the user ruled that snooze takes any live candidate, a
    question one included, whose snooze is then its conversion at 0
    snoozes, and refuses a date of today or earlier, since that leaves the
    candidate due at once and still spends a snooze
  - asserted in the reminder-snooze commit: `cmd/ele` tests snooze a
    candidate twice and `ele context` shows the new due and 2 snoozes;
    refuse a superseded id and a plain reminder as not a live candidate, a
    fourth snooze naming promote and drop, a date of today, later today or in
    the past, and a malformed date, each with its message; snooze a question
    candidate, project-scoped, as its conversion at 0 snoozes keeping its
    scope, and a global candidate written in another project keeping that
    project; the Stop hook counts a snooze as ele bookkeeping;
    `internal/highlight` colours the command. Each of these went red under a
    mutation in the checkpoint. The existing
    `TestRunReminderCloseRefusesAPlanCandidate` still asserts the close
    refusal naming the command. `ele reminder --help`, `cmd/ele`
    `usage`, docs/commands.md, `docs/handoffs-and-reminders.md` Reminders,
    design.md Reminders and stop-check.md list it
- [x] convert-candidates: `ele reminder convert-candidates` as the Decision
      describes
  - done when a test over two owners with project, project-less and `_all`
    candidates shows the dry run writing nothing, `--apply` scoped to one
    owner by default and to every owner with `--all`, reminders keeping each
    `Date` and superseding each question, dues 5 a week oldest-first per
    group from the apply day, a partial failure naming what is left, and
    `ele forget` on one written id bringing its question back; `ele reminder
    --help`, `cmd/ele` `usage`, `internal/highlight`, docs/commands.md,
    `docs/handoffs-and-reminders.md` Reminders and design.md Reminders
    describe it with its undo
  - as of 2026-12-08: premise check. `ele owner` applies at once; no
    command has a dry run, so "plan-then-apply" is the shape, not a flag
    to copy. `notes.ReadFor` adds `_all` to one owner, so `--all` reads
    each owner with `notes.ReadOwner` and `_all` once. Recall's default
    owner is `cmd/ele` `currentOwner`, which errors in a directory no owner
    covers. `cmd/ele` `planCandidates` over every note gives the live
    question candidates oldest by chain age. Writing through `notes.Write`,
    as snooze does, avoids `ele remember`'s same-words refusal. A write
    failure is testable by a read-only owner folder, as `cmd/ele`
    `TestOwnerSavesTheMapForTheNotesMovedWhenAMoveFails` does
  - as of 2026-12-08: taken at build, not asked: a `global` candidate
    written inside a project falls in its owner's project-less group, as it
    shows owner-wide; the conversion copies the question whole, profile and
    session included; a rerun's group starts a week after the latest due of
    the group's earlier conversions, or today if later, a conversion told
    from a snooze of a question by its copied date and time, since a snooze
    over a question would otherwise push a group's first run to its own due;
    the Stop hook counts the command as ele bookkeeping, as
    snooze is
  - asserted in the convert-candidates commit: `cmd/ele` tests show the dry
    run over corp's project, project-less and `_all` candidates writing no
    file, with 7 in one project due 5 today and 2 a week on and a merged
    question dated by its chain; `--apply` writing 10 reminders that copy
    each question and supersede it, `ele context` showing one at 0 snoozes;
    `ele forget` on one bringing its question back, a rerun with `--all`
    scheduling it 14 days on and adding the other owner's; `--owner`
    converting only that owner, then `--all --apply` converting the rest;
    a question candidate snoozed far out leaving its group's others due
    today; a read-only owner folder under `--all
    --apply` converting the other owner's, then naming both left and exiting
    1; `--all` with `--owner`, an unknown owner and a stray argument
    refused; the Stop hook counting it as bookkeeping; `internal/highlight`
    colouring it. `ele reminder --help`, `cmd/ele` `usage`,
    docs/commands.md, `docs/handoffs-and-reminders.md` Reminders, design.md
    Reminders and stop-check.md describe it
- [x] candidate-skills: `/ele:remember` gains the candidate form (reason and
      look-again date) and stops teaching close for one; wrap's Deferred work
      and Due reminders, plan-audit's Inbox triage, Plan candidates and Open
      questions write, merge and dispose of candidates per the Decisions;
      plan-audit gains the `candidates` mode; docs/commands.md and README.md
      rows, `docs/handoffs-and-reminders.md` Wrapping up, `docs/plans.md`
      Auditing plans, `docs/dev.md` and `.documentation/specs/dev.md`
      updated; a dated inbox line added to
      `.documentation/plans/self-audit.md` saying its candidate writes and
      its Context line on matching changed; the new wording for the user's
      deferral rule printed
  - as of 2026-12-08: `ele remember` refuses a note whose body starts as a
    candidate does unless it is a reminder with `--due` and no `--every`, so
    a promote or drop `decision` must not open with `Plan candidate`
  - as of 2026-12-08: premise check. The binary side holds: `cmd/ele`
    `remember` refuses a candidate unless a reminder with `--due` and no
    `--every`, `ele reminder close` refuses one, `snoozeCandidate` refuses a
    fourth snooze, and `projectContext` lists candidates apart from the
    questions under `Plan candidates, oldest by chain age first:`, so
    plan-audit's Plan candidates section, reading questions, finds none.
    `isPlanCandidate` passes `Dropped plan candidate: …` and `Promoted to …`.
    `ele remember --supersedes` takes a note another already supersedes, so
    each part of a split bucket can supersede it. The skill lint
    (`internal/skilllint`) checks names, rows and `references/` links, never
    `argument-hint`
  - as of 2026-12-08: ruled by the user: a promote to a new plan writes
    nothing and names `/ele:plan new`, whose step 4 writes the promote
    decision once the plan starts; a merge is due on the earliest due it
    supersedes; a bucket splits into notes each superseding it; wrap always
    asks a candidate, `auto_note_writes` or not; wrap never offers a candidate
    for close, superseding one the session finished with a `Done:` decision
  - done when every site in the Context's candidate-wording line is changed,
    a case-insensitive grep for `plan candidate` under `plugin/`, `docs/`
    and `.documentation/specs/` has each hit read and none describes a
    candidate as a `question`, design.md Plans describes the `candidates`
    mode, its dispositions, the snooze limit and the merge rule, `task check
    FORCE=1` passes with the skill lint, and the deferral wording is shown to
    the user
  - asserted in the candidate-skills commit: `/ele:remember`, `/ele:wrap`,
    `/ele:plan-audit` (Inbox triage, Plan candidates, Open questions and the
    new `candidates` mode in its `references/CANDIDATES.md`) and
    `/ele:plan new` write, merge, split and dispose of candidates as dated
    reminders, never closed, a candidate and a decision settling one always
    asked; every site in the Context's candidate-wording line, `docs/dev.md`
    and the self-audit inbox line are in the change; a case-insensitive grep
    for `plan candidate` under `plugin/`, `docs/` and `.documentation/specs/`
    leaves no hit describing a candidate as a question to write; design.md
    Plans states the mode, the dispositions, the snooze limit and the merge
    rule; `task check FORCE=1` and `task audit` passed, the skill lint
    included, in a HEAD export carrying this change's files as they stand,
    which also hold another session's uncommitted omp lines; the deferral
    wording was shown to the user, who had it applied to their
    `~/.claude/CLAUDE.md`
- [x] candidate-evals: eval cases for a candidate written with a reason and
      no date named getting a due 14 days out, `/ele:plan-audit candidates`
      giving each due candidate one disposition, and wrap's deferred work
      becoming a dated candidate
  - done when each case is under `plugin/evals/`, the user has been asked
    whether to run `task eval` on them, and they pass, or the tick says the
    user declined and the behaviour is unobserved
  - as of 2026-12-08: ruled by the user: an answer the user already gave
    in the session, such as "write every proposal", answers a plan
    candidate and a decision superseding one without a second ask;
    `/ele:remember` Propose, `/ele:wrap` step 3, design.md Notes,
    `.documentation/specs/dev.md`, `docs/dev.md`,
    `docs/handoffs-and-reminders.md` and `docs/notes-and-recall.md` say so.
    Taken at build and shown to the user with this tick: a recipe is still
    always asked, as `/ele:recipe` says
  - asserted in the candidate-evals commit: `remember-candidate`,
    `plan-audit-candidates` and `wrap-candidate` under `plugin/evals/`; the
    user was asked and approved `task eval`. On claude 2.1.332 with the
    clone's plugin, each passed 3 of 3 runs on every grader: the remember
    and wrap runs wrote a `Plan candidate:` reminder whose `--due` a trace
    judge found 14 days after the note id's date; the plan-audit runs, with
    `auto_note_writes` on, recommended one disposition per due candidate,
    an undated question and a past-due reminder, none for one due in 2099,
    and wrote nothing. The write half of a disposition is unobserved:
    AskUserQuestion does not load in the eval sandbox
- [x] run-conversion: check `ele version` names a release holding
      convert-candidates, stopping if not; take `ele backup`; show the user
      the dry run for each owner holding candidates, and on approval run
      `--apply` for each
  - done when `ele version` showed the release, the backup was taken, each
    owner's dry run was shown and approved, `--apply` ran for each, and
    `ele context` counts per project are re-measured and written under this
    item, dated, with no note id
  - as of 2026-12-08: premise check, before the run. No tag held
    convert-candidates (cc75db2); v1.5.0 was the newest and the installed ele
    a clone build. Release PR #24 (1.6.0) listed it; the user approved
    pushing main and merging it
  - as of 2026-12-08: `ele reminder convert-candidates [--all | --owner
    <name>] [--apply]` (`cmd/ele` `convertCandidates`, `conversionOwners`)
    is a dry run without `--apply`; the first owner's run also converts the
    everywhere candidates; no command lists owners holding question
    candidates, so the `--all` dry run, grouped by owner, finds them
  - as of 2026-12-08: `ele backup` takes a new or empty directory outside
    the data directory and any git checkout (`cmd/ele` `backupTarget`)
  - as of 2026-12-08: `ele context` prints no candidate total: its `Plan
    candidates` section (`cmd/ele` `projectContext`, `candidateEntry`) is
    counted by line, and holds the owner's project-less and everywhere
    candidates beside the project's
  - as of 2026-12-08: v1.6.0 released (PR #24) and installed by `task
    upgrade`; `ele version` printed v1.6.0. `ele backup
    ~/ele-backup-2026-12-08` taken. The `--all` dry run listed 113 question
    candidates (bitgorilla 31, hyve 61, personal 20, everywhere 1; evenkeel
    none), shown to the user as a per-owner table, whose hyve total read 62
    by a slip, and approved per owner; `--owner <name> --apply` for
    bitgorilla, hyve and personal converted 32, 61 and 20, the everywhere one
    with bitgorilla's; a second `--all` dry run found none left
  - as of 2026-12-08: `ele context --owner <o> --project <p>` Plan candidates
    lines in each project that held question candidates, each list holding
    the project's own with its owner's project-less and the everywhere ones,
    none a question or undated (listed, due today): bitgorilla events-manager
    3, 3; horizon 30, 6; hyve he-sink-service 3, 3;
    hyve-acquisition-gateway-api 40, 7; hyve-analytics-platform 4, 4;
    hyve-email-api 3, 3; hyve-marketing-api 7, 7; hyve-marketing-console 6,
    4; sms-campaign-manager-v2 5, 5; xpay-auth 10, 7; personal claude-ephant
    23, 6; qikcv-api 2, 2
  - asserted in the run-conversion commit: `ele version` printed v1.6.0,
    whose tag holds convert-candidates (cc75db2); after `ele backup` was
    taken and the dry run of each owner holding candidates approved,
    `--apply` converted all 113 question candidates of bitgorilla, hyve,
    personal and everywhere, a second `--all` dry run found none left, and
    the `ele context` list of each of the 12 projects that held question
    candidates held no question or undated candidate
- [x] trial-verdict: read the two-week trial against its candidate success
      measure and its handoff measure, both in Context, noting which items of
      this plan had shipped by then; decide whether `lone_handoff_pending`'s
      default changes, and whether the candidate measure reopens automatic
      expiry
  - as of 2026-12-26: shipped by the trial's end: every item through
    candidate-evals in v1.6.0, 2026-12-08, and every hook ran v1.6.0 or later
    from 2026-12-08 16:00Z; run-conversion dated the 113 candidates that day;
    review-nudge and candidate-close not built
  - as of 2026-12-26: the weekly reviews: claude-ephant's ran once in the
    window, 2026-12-16, two days late, and again 2026-12-23; the hyve
    project's, in `hyve-acquisition-gateway-api`, never ran, its reminder
    still due 2026-12-14. Candidates there were settled only in plan
    sessions: 2 promoted, 1 done, 1 snoozed
  - as of 2026-12-26, the candidate measure, age by chain from `ele context`'s
    `since`, which the baseline's note dates understated, the 12-21 figures
    rebuilt from today's chains and their dated dispositions: fails in both
    projects
    - claude-ephant: live 17 at the baseline, 32 at 2026-12-21, 30 now; over
      14 days 12, 12, 17; oldest 2026-10-16 throughout, 66 days at
      2026-12-21. In the window 17 promoted, 8 dropped, 7 of them from two
      split buckets, 4 snoozed
    - `hyve-acquisition-gateway-api`: live 41, 54, 57; over 14 days 13, 36,
      45; oldest 2026-10-26 throughout
  - as of 2026-12-26, the handoff measure cannot be read as worded: `ele
    handoff close` marks a picked and a dropped handoff alike
    (`notes.MarkShown`), so no record tells them apart. Newest of each chain,
    written 2026-12-07 to 2026-12-21 and closed by then: personal 36, hyve
    37, bitgorilla 33, evenkeel 2; still pending at 2026-12-21, whenever
    written: personal 1, hyve 25, 24 of them still pending at 2026-12-26 and
    17 in `hyve-acquisition-gateway-api`, 11 of those dated 2026-12-02 to
    2026-12-12, bitgorilla and evenkeel none. Closes sharing one timestamp
    give at least 7, 4 and 5 drops for personal, hyve and bitgorilla.
    `lone_handoff_pending` is set at the top level, so the trial covered every
    owner; its default in `internal/config` is false
  - done when the measures are re-taken and written under this item with the
    shipped items named, both verdicts are in `## Decisions` with their
    reasons, and any change either calls for is proposed as a plan candidate
  - asserted in the trial-verdict commit: both measures re-taken from `ele
    context` for claude-ephant and `hyve-acquisition-gateway-api` and from
    the handoff notes, the 2026-12-21 figures rebuilt from chain dates and
    dispositions, and the items shipped by the trial's end named from the
    release tags; the candidate measure failed in both projects and the
    handoff measure could not be read; the user's two verdicts written in
    `## Decisions`; the handoff-record change left as a plan candidate
- [x] review-nudge: the start block appends live due counts per project of
      the owner to a `--global` reminder whose body starts `Candidate
      review`, per the Decision; the docs say how to write one per owner; on
      the user's approval the trial's two project nudges are superseded by
      one per owner
  - done when a `cmd/ele` test shows the nudge line with counts for two
    projects of one owner, a `global` and an `everywhere` count, none from
    another owner, `/ele:plan-audit candidates` named, and the line with
    `reminders` off; `docs/handoffs-and-reminders.md` Reminders and design.md
    Reminders and SessionStart injection describe it; and `ele reminder list`
    in each trial project shows its owner's new nudge and no trial nudge
  - as of 2026-12-26, at pickup: `cmd/ele` `writeSessionStart` showed due
    reminders only when the `reminders` option was on, so with it off no
    nudge showed; the `Plan candidates due` section alone ignored the
    option, pinned by
    `TestWriteSessionStartShowsDueCandidatesInTheirOwnSection`. Per the
    Decision the nudge line shows whatever the option says, so design.md
    Reminders, `docs/handoffs-and-reminders.md` Reminders, the option's
    description in `internal/config` and `docs/data-and-privacy.md`, which
    all said off hides every reminder, nudges included, change with it
  - as of 2026-12-26, at pickup: the owner-wide collector is `cmd/ele`
    `planCandidates` with `everyNote`, used by `writeStats` and
    `plannedConversions`; it returns one flat list, and nothing grouped
    candidates into due counts by project, global and everywhere;
    `conversionGroupOf` is the nearest grouping. In the start block its notes
    come from `notes.ReadFor`, the owner's folder and `_all`, so no other
    owner's candidate reaches it
  - as of 2026-12-26: a `--global` note keeps the project it was written in
    (`cmd/ele` `remember`), so the `global` count groups by scope, not by
    an empty project
  - as of 2026-12-26, at pickup: nothing in code recognised `Candidate
    review`; a live fact of this user's starts with those words, so the
    recogniser checks the kind, a reminder, as well as the prefix
  - as of 2026-12-26: `ele remember --supersedes` names a note in the same
    owner's folder, so each trial nudge is superseded by its own owner's new
    nudge, written with `--owner`; at pickup neither trial nudge was
    superseded or closed, and the hyve one had been due since 2026-12-14
  - asserted in the review-nudge commit: `cmd/ele`
    `TestWriteSessionStartAppendsDueCandidateCountsToTheReviewNudge` shows
    the nudge line with counts for two projects of one owner, `global` and
    `everywhere`, none from another owner, `/ele:plan-audit candidates`
    named, and the line alone with `reminders` off;
    `TestWriteSessionStartShowsTheReviewNudgeBeforeOlderReminders` keeps it
    first ahead of an older reminder too long for the room; both went red
    under mutation; design.md Reminders and SessionStart injection and
    `docs/handoffs-and-reminders.md` Reminders describe it; `ele reminder
    list` in claude-ephant and `hyve-acquisition-gateway-api` shows each
    owner's new global nudge and no trial nudge
- [x] candidate-close: a candidate closed as done stays closed with every
      earlier wording of it, through a flag on `ele forget` or another way
      settled at pickup
  - as of 2026-12-19: from the inbox (2026-12-16, from a plan candidate
    review); `ele forget` on a note that superseded another makes the older
    note live again, right for a note forgotten as a mistake and wrong for a
    candidate closed as done: on 2026-11-22, forgetting a done candidate
    revived an earlier wording of the same candidate
  - as of 2026-12-26, at pickup: `cmd/ele` `forget` moves a note to
    `forgotten/` and says which note it superseded is live again;
    supersession is derived from the notes read (`supersededBy`), so
    forgetting a chain's newest wording revives the one before it, which its
    tests pin, and it has no candidate check. `/ele:wrap` closes a finished
    candidate with a decision superseding it, `Done: <where>; <gist>`, and a
    decision on the newest wording keeps every earlier one superseded, since
    the newest stays on disk; no test pins that for a candidate chain (not
    checked beyond a grep for disposition bodies in `cmd/ele` tests)
  - as of 2026-12-26, at pickup: no skill or doc tells a session to forget a
    done candidate; the 2026-11-22 revival came from handoffs written before
    the dispositions shipped.
    `plugin/skills/plan-audit/references/CANDIDATES.md` Dispositions offers
    promote, snooze and drop with no done form, and
    `plugin/skills/remember/SKILL.md` names only the promote and drop bodies;
    `.documentation/specs/design.md` Plans counts `Done:` as a drop
  - done when closing a done candidate leaves no earlier wording of it live,
    with a test that has gone red once
  - asserted in the candidate-close commit: `cmd/ele`
    `TestPlanCandidatesDropsEveryWordingOfACandidateClosedAsDone` shows a
    `Done:` decision on a candidate's newest wording leaves no earlier
    wording among the live candidates, at `planCandidates` over notes in
    memory; `TestRunForgetSaysHowToCloseACandidateItRevives` shows, through
    the `ele forget` command over a data directory, that a forget bringing
    back a plan candidate names the `Done:` form and the `--restore` that
    undoes it, with `--owner` when given, and that a note which is no
    candidate gets no hint; both went red under mutation; plan-audit
    candidates and `/ele:remember` name the `Done:` form, and
    `docs/notes-and-recall.md`, `docs/plans.md` and design.md describe it,
    design.md's part having landed in e093e34
- [ ] Fold each Decision through `/ele:plan-audit close .documentation/plans/dated-candidates.md`, then what this plan built and its out-of-scope lines as `Not doing:` into the spec, run `ele plan done .documentation/plans/dated-candidates.md`, and delete this plan

## Inbox

## Out of scope

- Automatic expiry of untouched candidates: silently losing an idea is the
  failure this plan fixes (ruled 2026-12-07, from the design grilling)
- Candidates in a committed backlog file: work repositories cannot hold
  personal backlog files, and they hold most candidates (ruled 2026-12-07,
  from the design grilling)
- Candidates surfaced when their files are touched: half name no file; a later
  experiment for bug-shaped ones (ruled 2026-12-07, from the design grilling)
- Handoffs that close on evidence: the trial's verdict kept
  `lone_handoff_pending`'s default and sent a record of picked against
  dropped to a plan candidate (ruled 2026-12-07, from the design grilling;
  verdict 2026-12-26)
