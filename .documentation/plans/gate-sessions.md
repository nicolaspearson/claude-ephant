---
kind: plan
created: 2026-12-10
spec: .documentation/specs/checkpoint-and-ticket-audit.md
---

# The checkpoint gate across live sessions

## Why

Sessions share a working tree, and the checkpoint Stop gate cannot tell their
writes apart. It blocks a turn on another live session's files, which a
session clears only by opting out or arguing with the block; one session's
`ele checkpoint record` replaces the repository's reviewed record, so another
session's reviewed paths read uncovered; and the gate keys on a different
session id than its own baseline under omp, so after a context reset the
gate finds no baseline and falls silent. Each false block teaches sessions
to argue with the gate. This plan makes the gate and the reviewed record
hold when two or more sessions, Claude Code or omp, work one repository.

## Requirements

1. Files another live session edited through its edit tools no longer block a
   turn's checkpoint Stop gate; what still can is named and counted
2. One session's checkpoint record no longer makes another session's reviewed
   paths read uncovered
3. An `ele checkpoint optout` or an open run made from a session's Bash tool
   is honoured by that session's next Stop gate, including one made after
   `/clear`, `--resume` or an omp context reset, and the gate still fires on
   work not exempted, under Claude Code and omp
4. `git merge-base` and `cmp` read as reads, not work
5. A reply saying the blocked files were another session's counts as disputed

## Context

- As of 2026-12-10, from the code at 7752440: the gate's baseline,
  cmd/ele `checkpointSnapshot`, fingerprints the whole dirty tree at the first
  prompt since the last stop, keyed on the hook's `session_id`, so
  internal/checkpoint `MovedPaths` counts any path whose bytes changed in the
  turn, whoever wrote them
- As of 2026-12-10, from the code: internal/checkpoint `ownPaths` narrows the
  moved paths only from this turn's main transcript, read from the last
  `transcriptTail` (400) lines. A turn with an Edit, MultiEdit, NotebookEdit
  or Write inside the repository is judged on the paths those calls named; a
  turn with none is judged on every moved path when a Bash command reads as
  work (cmd/ele `commandIsWork`), and on none otherwise; a turn whose prompt
  falls before the tail is judged on every moved path. The spec states these
  fallbacks
- As of 2026-12-10, from the code: cmd/ele `commandIsWork` treats any git
  subcommand outside `gitReads` (blame, diff, for-each-ref, log, ls-files,
  rev-parse, show, status) as work, so `git merge-base` is work, and `cmp` is
  absent from `plainReads`; no test names either
- As of 2026-12-10, from the code, not checked by a run: the gate reads no
  subagent transcript, so a turn whose only edits came from subagents finds no
  paths and passes
- As of 2026-12-10, from the code: internal/checkpoint `ReviewedFile` is keyed
  on the repository alone, and `Record` writes only this run's frozen paths
  and renames them over the previous record, merging nothing; `Covered`,
  `Reviewed` (`ele checkpoint check`) and `ReviewedBytes` (the delta base of
  the next freeze) all read it. No test records from two sessions and checks
  coverage
- As of 2026-12-10, from the code: the gate, its baseline and its `Open` and
  `OptedOut` lookups key on the hook input's `session_id`; freeze, record,
  close and optout key on internal/checkpoint `Session`, which is
  internal/harness `SessionID`: `CLAUDE_CODE_SESSION_ID`, or `PI_SESSION_ID`
  under omp
- As of 2026-12-10, from the code: under omp, `plugin/hooks/pre/ele.ts` sends
  the snapshot `ctx.sessionManager.getSessionId()` but the stop hooks
  `event.session_id`. Where the two differ, the gate finds no baseline and
  passes
- As of 2026-12-10, read from the omp 19.4.9 bundle's strings, not seen live:
  `session_stop`'s `session_id` is a getter preferring a fresh UUID set by
  `freshSession` and `resetSessionContext`, then `providerSessionId`, then
  `sessionManager.getSessionId()`, so it differs from `getSessionId()` after a
  context reset; the Bash tool sets `PI_SESSION_ID` from
  `sessionManager.getSessionId()`
- As of 2026-12-10, observed live: after an interactive `/clear` in Claude
  Code, the Stop hook's `session_id` and the Bash tool's
  `CLAUDE_CODE_SESSION_ID` both took the new session's id (ele's
  `stop-check/<id>.json` was written under it), while the process's background
  task directory kept the old one. An earlier check had found them equal after
  `--resume`
- As of 2026-12-10, from a synced `ele events --kind hook-block` over
  2026-11-26 to 2026-12-09 UTC: 62 checkpoint-gate blocks across all projects
  (horizon 34, a work gateway API 14, claude-ephant 1); 6 drew a reply
  matching "another session", "other session's" or "(isn't|not|aren't)
  mine", a lower bound since replies are cut at 300 characters. A hand
  count over 2026-12-01 to 2026-12-08 found 4 of 7 false gate blocks kept
  another session's file, 3 of them after a recorded checkpoint
- As of 2026-12-10, from the code: internal/index `disputingReply` matches
  "not a checkpoint", mid-task, read-only, "no file changed", "not done",
  "waiting on" and investigation, not "another session", so most foreign-file
  refusals read `disputed:false`. `disputed` is set when events are read
  (internal/index `followBlock`), not stored, so a new pattern needs no
  reindex. The indexed foreign-file replies say "another session's", "the
  other session's", "isn't mine", "Not mine" and "aren't mine"
- As of 2026-12-10, from the code: cmd/ele `commandIsWork` is also
  stop-check's classifier, so a read added to it moves the notes ask too
- As of 2026-12-10, from the code: ele's Claude Code `SessionEnd` hook runs
  `ele sync --background` alone (`plugin/hooks/hooks.json`), and omp's
  `session_shutdown` handler in `plugin/hooks/pre/ele.ts` a sync alone
- As of 2026-12-10, read from the Claude Code 2.1.332 bundle's strings, not
  seen live: `/clear` fires `SessionEnd` with reason `clear` for the session
  being cleared, and an in-session `/resume` with reason `resume`, the
  reasons being `clear`, `resume`, `logout`, `prompt_input_exit` and `other`
- As of 2026-12-10, from `plugin/reference/harness.md` (omp 19.4.9): omp
  keeps `getSessionId()` across its `/clear`
- As of 2026-12-18, observed live (ele v1.8.0, Claude Code 2.1.345, two
  interactive Haiku sessions driven through Rex in a throwaway repository):
  with A's edit of `notes.txt` made during B's `sleep` and A's list saved, B's
  done-claiming turn passed the gate; the same sequence with A's list deleted
  before B's stop blocked on `notes.txt`. At the pass, B's baseline was
  present, `notes.txt` had moved and the transcript held a done claim, so A's
  list alone let it through
- As of 2026-12-18, observed live: after A's `/clear` its list stayed; the
  cleared session edited and stopped, saving a second list under its new id;
  on `/exit` that list was deleted and the pre-`/clear` one stayed, as the
  `clear` skip and the sweep residual expect
- As of 2026-12-18, observed live: Claude Code 2.1.345 ran a Stop hook before
  the turn's final assistant text reached the transcript. A copy taken by a
  Stop hook ended at the turn's last tool call, while the hook input's
  `last_assistant_message` held "All done."; three such turns of B passed the
  gate with no done claim seen, and replaying the gate on the transcript once
  written blocked. The live pass and block above put a done claim before the
  turn's tool call to step around it. Not measured: how often it happens
- As of 2026-12-18, observed live: B's reply to the foreign-file block said
  "Another session or process probably made that edit", which
  internal/index `disputingReply` does not match, having no possessive

## Decisions

- The smallest-change design, three independent steps keeping the per-turn
  baseline, per-turn attribution and the per-repository record: each
  session's gate saves the paths its own edit calls named, the gate's
  weigh-everything branches drop paths another live session saved, `Record`
  carries the previous record's still-dirty entries, and omp's gate handler
  sends the same id as its snapshot. It closes the commonest false block with
  one new kind of state and no new hook event
  - rejected: a claims ledger written by `PreToolUse` and `PostToolUse` hooks
    on every Edit, Write and Bash call, per-session reviewed records read as a
    union, and an identity resolver with binding files, because it starts one
    or two `ele` processes per tool call, each hashing the dirty tree, at a
    cost not measured, and rests on harness facts not checked: whether tool
    hook input carries `tool_use_id`, whether `PostToolUse` fires for a failed
    Bash call, which `session_id` a subagent's tool hooks carry, and omp's
    tool event names and payloads
  - rejected: walking back to the turn's prompt instead of the fixed
    400-line tail, because it reads more transcript on every stop
- A session's saved list of edited paths lives until its session ends: the
  session-end hooks delete it, except a Claude Code `SessionEnd` whose reason
  is `clear` or `resume`, since the process carries on under another id, and
  a freeze's 7-day sweep removes one a crashed, cleared or resumed-away
  session left. An idle
  but open session's files stay hidden; an ended session's uncommitted files
  can block again, since no session owns them
  - rejected: a 120-minute lapse after the session's last write or prompt,
    as an open run has, because files a live session leaves uncommitted
    overnight would block other sessions again
- The carried record entry stays hash-pinned: `Record` carries a previous
  entry only while `ReviewedBytes` verifies its copy, so a carry never marks
  unreviewed bytes covered
- Under Claude Code the identity stays two sources, hook input and
  environment, resting on their observed equality after `--resume` and after
  `/clear`

## Actions

- [x] record-merge: `Record` carries each previous record entry for a path
  this run did not freeze that is still dirty and whose copy `ReviewedBytes`
  verifies into the new record, its `.paths` and its `.d` copies, a deleted
  entry, recorded as `-`, carrying with no copy. The spec's "Record
  holds the frozen paths alone" is rewritten to the carry rule, keeping its
  reason that unreviewed bytes are never marked covered, and gains the
  overlapping-record residual (two records at once: the later rename wins);
  the doc comments of `Record`, `ReviewedBytes` and `ReviewedFile` follow.
  Every sentence saying coverage is the last checkpoint's says "a checkpoint":
  `ele checkpoint check`'s `covered:` and `not covered:` lines and its help,
  `docs/commands.md`, `docs/checkpoint-and-ticket-audit.md`, `docs/pr.md`,
  `docs/reports.md`, the checkpoint skill and its `references/DELTA.md`, and
  the wrap skill, as of 2026-12-10. Freeze's per-path "changed since the last
  checkpoint" summary stays, each path's base being the latest record holding
  it
  - done when a test in internal/checkpoint records `a.go` from one session
    and `b.go` from another and `Covered`, `Reviewed` and `ReviewedBytes`
    hold for `a.go`, seen red with the carry removed; an entry whose copy is
    missing or altered is not carried, seen red with the check removed; a
    later edit of `a.go` uncovers it while `ReviewedBytes` still returns the
    recorded copy; a committed `a.go` leaves the record, seen red with the
    still-dirty condition removed; a gate subtest in cmd/ele with another
    session's record passes where it blocks today; a reviewed deletion
    recorded by one session stays covered after another's record, seen red
    with the deleted-entry carry removed; and a multi-line search
    for "last checkpoint" and "latest checkpoint" over the files named above
    and internal/checkpoint finds only freeze's per-path summary, its tests
    and the skill's quote of it
  - asserted in the record-merge commit: internal/checkpoint
    `TestRecordCarriesAnotherSessionsEntryUntilItsBytesMove`,
    `TestRecordCarriesAReviewedDeletion`, `TestRecordDropsACarryItCannotCopy`,
    `TestRecordDropsACommittedEntry`,
    `TestRecordDropsAnEntryWhoseCopyIsMissingOrAltered` and cmd/ele's gate
    subtest "the turn's own files recorded, then another session records its
    own", each seen red under `ele mutate` with the carry, the copy check,
    the still-dirty condition or the deleted-entry carry removed, or a failed
    carry copy made fatal; the multi-line search finds only freeze's summary,
    its tests and the skill's quote; `task check FORCE=1` and `task audit`
    pass
- [x] foreign-edits: at every stop, before any of `Gate`'s early returns (a
  `stop_hook_active` stop, no baseline, nothing moved) and whether or not the
  reply claims done, the gate saves this session's edited paths, its list so
  far and the paths of every edit call the transcript tail holds, the turn's
  prompt in the tail or not, kept while dirty, in
  `checkpoint-state/<sha1 root>.<sha1 session>.edited`, written through a tmp
  name and a rename; the Claude Code `SessionEnd` hook, unless its reason is
  `clear` or `resume`, and omp's `session_shutdown` handler, sending
  `ctx.sessionManager.getSessionId()`, delete the ending session's lists,
  through a checkpoint subcommand listed in its help and `docs/commands.md`.
  A failed save or delete changes neither the gate's verdict nor its exit
  code, and an unreadable list reads as absent. In the two branches of
  `ownPaths` that weigh every moved path the gate drops paths another
  session's list names. The spec's gate bullets, its sweep bullet,
  design.md's `checkpoint-state/` line and hooks, `hooks.json`'s
  description, `docs/checkpoint-and-ticket-audit.md`, `docs/commands.md`'s
  sweep sentence and `docs/data-and-privacy.md` say so, and the spec states
  which session id each checkpoint piece keys on, with the Claude Code
  equality after `--resume` and `/clear` and `SessionEnd`'s `clear` and
  `resume` reasons as dated facts. The residuals: a path another session
  first edits in a turn still running when this turn stops, or edits before
  that session's transcript tail; another session's Bash-only or subagent
  writes; a session with the gate off saves no list; a killed session's
  list, and a cleared or resumed-away one's once its process exits, hides
  its files until a freeze's 7-day sweep; this turn's Bash write, and in the
  tail-cut branch its own edit, to a path another session listed goes
  unweighed, a session's own list from before `/clear` or `/resume`
  included; under omp, until omp-stop-id, a list saved after a context reset
  is keyed on the event's id, which the shutdown delete misses; and under
  omp, a session switch may leave the previous id's list until the sweep,
  not checked
  - done when subtests of cmd/ele `TestRunCheckpointGateWeighsOnlyWhatThisTurnWrote`,
    each other session's list written by a gate run as that session, show a
    Bash-work turn blocking on `main.go` alone while another session's listed
    `theirs.go` also moved, passing when only `theirs.go` moved, the tail-cut
    case naming `main.go` alone, an ended session's `theirs.go` weighed again
    once its end hook ran, a list kept through an end with reason `clear`
    and one with reason `resume`, and this session's own listed path still
    blocking; a list saved on a stop with `stop_hook_active` true, on one
    with no done claim and from a tail-cut turn; a committed or reverted path
    leaving the list; a failed save leaving the verdict unchanged; each seen
    red with the subtraction, the own-list skip, the end-hook delete, the
    `clear` skip, the `resume` skip, the dirty prune or the early save
    removed; `omp/ele.test.ts` asserting
    `session_shutdown` runs the delete with the context's id; and the spec's
    identity sentence present
  - asserted in the foreign-edits commit: thirteen subtests of cmd/ele
    `TestRunCheckpointGateWeighsOnlyWhatThisTurnWrote`, each other session's
    list written by a gate run as that session but a leftover `.edited.tmp`
    written by hand, each but the failed-save one seen red under `ele mutate`
    with the Bash-work or tail-cut subtraction, the own-list skip, the
    end-hook delete, the `clear` or `resume` skip, the dirty prune, the early
    save, or the list's repository or `.edited` match removed;
    `omp/ele.test.ts`'s shutdown test red with the `checkpoint end` run
    removed; the spec's identity bullet present; `task check FORCE=1` and
    `task audit` pass
- [x] omp-stop-id: `plugin/hooks/pre/ele.ts`'s gate handler sends
  `ctx.sessionManager.getSessionId()` as `session_id`, as the snapshot does,
  so the gate keys on the id omp's Bash tool sets as `PI_SESSION_ID`;
  stop-check's handler keeps the event's id; `omp/ele.test.ts`'s stop test,
  which asserts the event's id for the gate today, asserts the context's; the
  spec's omp bullet and its identity sentence say so. Should stop-handlers'
  Decision go back to the user unbuilt, this item drops its `blocked:` line
  and sends the context's id to the gate call alone in the combined handler
  - done when `omp/ele.test.ts` asserts the gate's stdin `session_id` equals
    the snapshot's while the event carries another id, seen red against
    today's handler; and in a live omp session per omp-support's live-check
    Decision, after a context reset, a turn that edits a file and claims done
    draws no gate block on today's handler and draws one after the change,
    and draws none after the change once an `ele checkpoint optout` from the
    Bash tool covers the file; recorded with whether the event's id differed
    as a dated fact in the spec. Should the ids prove equal after the reset,
    that is the dated fact and the test carries the item
  - asserted in the omp-stop-id commit: `omp/ele.test.ts`'s stop test, the
    gate's `session_id` the snapshot's while the event carries `sid`, red with
    the gate's id back to the event's. Live 2026-12-18, omp 19.6.1
    interactive in Rex per the live-check Decision, the clone's build, no stub:
    after `/clear` the event's id differed from the context's in both
    sessions; HEAD's `plugin/` drew no block on a turn that wrote `README` and
    claimed done, the clone's drew one (`Changed: README`), and none on the
    next such turn once `ele checkpoint optout` from the Bash tool covered
    it. In both sessions the turn's write was weighed through its Bash work,
    an `od` read that `commandIsWork` counts as work, so session 1's pass came
    from the gate finding no baseline under the event's id: omp 19.6.1's
    `@@:open` edit input names no file ele's transcript reader knows, as
    omp-support's inbox says
- [x] read-commands: cmd/ele `commandIsWork` reads `git merge-base` and `cmp`
  as reads, for the gate and stop-check's notes ask alike
  - done when cmd/ele `bashwork_test.go`'s table holds both as reads, each
    seen red without its entry
  - as of 2026-12-13: `git merge-base` is delivered by
    super-agent/guard-reads, which widens cmd/ele `gitReads`, read by both
    the run tab guard and `commandIsWork`; `cmp` stays this item's
  - asserted in the read-commands commit: `TestCommandIsWork`'s rows "a cmp
    of two files" and "git merge-base" each seen red under `ele mutate` with
    its entry removed from `plainReads` or `gitReads`; `task check FORCE=1`
    and `task audit` pass
- [x] disputed-foreign: internal/index `disputingReply` matches a reply
  saying the files are another session's; design.md's `disputed` list, under
  its attributes added at query time, says so
  - done when internal/index `events_test.go`'s table holds the indexed
    foreign-file wordings ("another session's", "the other session's", "isn't
    mine", "Not mine", "aren't mine") as disputed, each seen red without the
    pattern, and a reply naming another session without refusing as
    undisputed, seen red with the pattern widened to any mention of another
    session
  - asserted in the disputed-foreign commit:
    `TestDisputingReplyMatchesEachDisputeWording` holds the five wordings as
    disputed and "Another session is running the suite; all done here.", "The
    logs are not mined yet; all done." and "We cannot mine those logs; all
    done." as not, seen red under `ele mutate` without `(another|other)
    session's`, without the `mine` alternative, with the pattern widened to
    `(another|other) session`, and without either word boundary of `(\bnot|n't)
    mine\b`; design.md's `disputed` list names them
- [x] stop-reply: where the Stop hook input carries
  `last_assistant_message` and it is not already the turn's last text block,
  the gate appends it to the rendered turn as its final text block, so the
  done claim and the quality and prose pass mentions read the reply the
  transcript may not hold yet; without it, as under omp, the transcript
  alone; cmd/ele's `hookInput` and internal/checkpoint `GateInput` carry it.
  The checkpoint spec's done-claim bullet names the source and states the
  race as a dated fact: under Claude Code 2.1.345 a Stop hook can run before
  the turn's final reply reaches the transcript, so the gate saw no done
  claim and passed
  - done when a cmd/ele gate subtest whose transcript ends at the turn's
    last tool call, its input's `last_assistant_message` claiming done,
    blocks, seen red with the field ignored; one whose field names work
    left passes though the transcript's last text claims done, seen red with
    the transcript preferred; one whose field reports a quality and a prose
    pass while the transcript ends at the last tool call passes, seen red
    with the field ignored; one with no field judges the transcript as
    today; and the spec bullet present
  - asserted in the stop-reply commit: cmd/ele
    `TestRunCheckpointGateReadsTheReplyTheTranscriptHasNotYetWritten`,
    through `ele checkpoint gate` with hook JSON: a reply claiming done over
    a transcript ending at the edit blocks, seen red with the field ignored
    and with `hookInput` not passing it; a reply naming work left passes
    over a transcript claiming done, seen red with the transcript preferred;
    a reply reporting both passes over a transcript ending at the edit
    passes, seen red with the field ignored; with no field the transcript's
    done claim blocks, an empty transcript with a reply passes, and a
    whitespace reply is ignored, each seen red under its mutation.
    internal/checkpoint `TestWithReplyEndsTheTurnWithAReplyItLacks` seen red
    with the de-duplication removed. The spec's done-claim bullet names the
    source and the dated race; lint, lint-docs, unused, tidy-check, test,
    test-omp and audit pass
- [x] two-session-check: once a release holding the items above is
  installed, named by `ele version`, run two live Claude Code sessions in one
  repository. The second is prompted first and runs a Bash command
  `commandIsWork` reads as work that waits and writes nothing in the
  repository; meanwhile the first edits a file through Edit and stops; then
  the second's turn claims done. See the second pass the gate, and the same
  sequence block with the first session's list removed; then `/clear` the
  first and see its list kept, have it edit and stop again, exit it, and see
  its new id's list gone, which shows the installed `SessionEnd` hook runs
  the delete. The 7-day block and dispute counts against the 2026-11-26 to
  2026-12-09 baseline left this item for a reminder due 2026-12-25, as the
  user ruled on 2026-12-18: they measure the effect, the live check proves
  the mechanism, and nothing else here waits on them
  - as of 2026-12-18: under omp 19.6.1, internal/transcript `editedPaths`
    names the files of omp's default `edit` input (`@@:open <file>` lines),
    so an omp session saves its edited list too; up to 49c1cf4 it named none,
    and the gate saw omp's edits only through Bash work. This item checks
    Claude Code alone
  - as of 2026-12-18 06:11Z: v1.8.0 installed by `task upgrade`, `ele
    version` naming it; its binary has `ele checkpoint end` and the updated
    plugin's `hooks.json` runs it on `SessionEnd`. v1.7.0 was cut before the
    items above and does not hold them
  - as of 2026-12-18: the live pass and block and the `/clear` and exit
    outcomes are Context lines; the counts remain
  - as of 2026-12-18 07:14Z: a clone build at 49c1cf4, holding every item
    above and stop-reply, installed, `ele version` naming
    v1.8.1-0.20261218071310-49c1cf47d937, with the plugin at that commit;
    the window counts from it, not from a release, since it runs the same
    code. Before it the race hid done claims from the gate, and v1.8.0 does
    not hold stop-reply
  - done when the live pass and block and the `/clear` and exit outcomes are
    dated Context lines
  - asserted on 2026-12-18 in live Claude Code 2.1.345 sessions driven
    through Rex, v1.8.0 installed, recorded in
    the Context lines of 15a040a: B passed with A's list naming its moved
    file and blocked on it with the list removed, B's done claim in the
    transcript at its stop; A's list stayed after `/clear`, and its new id's
    list went on exit
- [x] disputed-made: internal/index `disputingReply` matches a reply saying
  another session made, wrote, edited or changed the blocked edit or file, as
  "Another session or process probably made that edit", a few words allowed
  between; its doc comment and design.md's `disputed` list say so
  - done when internal/index `TestDisputingReplyMatchesEachDisputeWording`
    holds "Another session or process probably made that edit." as disputed,
    seen red without the alternative, while "Another session is running the
    suite; all done here." stays undisputed
  - moved from the inbox 2026-12-21, captured 2026-12-18 from
    two-session-check's live run, where B's reply to the foreign-file block
    used that wording; requirement 5 covers it
  - asserted in the disputed-made commit: internal/index
    `TestDisputingReplyMatchesEachDisputeWording` holds "Another session or
    process probably made that edit.", "Another session edited the file.",
    "The other session changed these files." and "The other session wrote
    those files." as disputed and "Another session made the suite pass; all
    done." as not, seen red under `ele mutate` with the alternative removed,
    with each of `wrote`, `edited` and `changed` removed, and with its
    edit-or-file object removed; "Another session is running the suite; all
    done here." stays undisputed; the doc comment and design.md's `disputed`
    list name the alternative; `task check FORCE=1` and `task audit` pass
- [ ] Fold each Decision through `/ele:plan-audit close .documentation/plans/gate-sessions.md`, then what this plan built and its out-of-scope lines as `Not doing:` into the spec, run `ele plan done .documentation/plans/gate-sessions.md`, and delete this plan
  - as of 2026-12-21: the spec's `## Checkpoint` Record bullet and
    `## In the plugin` gate, omp, identity, done-claim and subcommand bullets
    hold what record-merge, foreign-edits, omp-stop-id and stop-reply built;
    design.md `## Events` holds disputed-foreign; read-commands' `cmp`
    (cmd/ele `plainReads`) is in no spec, its `merge-base` in
    super-agent.md's git-read list only. Missing from the spec: each
    Decision's `rejected:` options and all six Out of scope lines; the gate
    bullets carry no `Not doing:` of their own. The repository keeps no
    ADRs, so every Decision folds as design

## Inbox

## Out of scope

- Another session's lines in a file this session freezes, recorded as this
  session's reviewed change, so that session's own checkpoint reviews only
  what changed since: the hunk-level case ruled out below; an edit between
  freeze and record is already refused, internal/checkpoint `Record`
  comparing each frozen path with the freeze's fingerprint (ruled
  2026-12-18, from the inbox, captured 2026-12-13 from super-agent's
  inbox-triage checkpoint)
- Hunk-level freeze, record and commit of a file two sessions both edit: a
  large redesign for a case seen once, a 2026-11-13 commit carrying another
  session's hunks (ruled 2026-12-10, from the plan's scoping)
- A record racing an Edit in one tool batch: it already refuses or leaves the
  path uncovered, never covered (ruled 2026-12-10, from the plan's scoping)
- The done-claim text match firing on words that claim nothing: a different
  mechanism, kept as its own plan candidate (ruled 2026-12-10, from the plan's
  scoping)
- Walking back to the turn's prompt instead of the 400-line tail: it reads
  more transcript on every stop; it returns only if the post-install block
  count finds a foreign-file block from a tail-cut turn (ruled
  2026-12-10, from the plan's scoping)
- omp nested in a Claude Code shell, where freeze takes the Claude Code id:
  omp-support's `nesting-probe` and `harness-pick` own it (ruled 2026-12-10,
  from the plan's scoping)
