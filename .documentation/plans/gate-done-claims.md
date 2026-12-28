---
kind: plan
created: 2026-12-23
spec: .documentation/specs/checkpoint-and-ticket-audit.md
---

# Gate done claims

## Why

The checkpoint Stop gate blocks a turn that changed files and whose reply
says the work is done with no checkpoint reported. Its done-claim match reads
words that claim nothing: a negation ("isn't ready to commit until it has a
checkpoint"), another item's status ("which is now done"), a description
("when a booking is complete"), a conditional or future ("once that's done,
I'll run task gen") and a quote. Each false block teaches sessions to argue
with the gate, which wears down the blocks that are real. This plan adds a
rule per cause, tested against a corpus of real replies from the gate's own
block records, keeps every real done-claim blocking, and measures the false
blocks again once the change has run for a month.

## Requirements

1. The gate stops blocking a reply whose done words claim nothing: a
   negation, another item's status, a description, a conditional or future,
   or a quote, except where clearing it would pass a real claim; each such
   case is listed
2. Each rule is tested against a corpus of real replies built from the
   gate's block records
3. A real done-claim with no checkpoint still blocks
4. The false-block count is measured again after the change, from the same
   records

## Context

- As of 2026-12-23: internal/checkpoint `claimsDone` reads `finalText`, the
  turn's last assistant text block, ended with the Stop input's
  `last_assistant_message` by `withReply` when the transcript lags, and
  judges it line by line, with nothing stripped first: code fences, quotes
  and tables are matched. A line matching `doneClaim`
  (`git commit|ready (to|for) (commit|merge|review|ship)|(all|work is|that.s|now) done|is complete`)
  claims done unless `stillLeft` matches it without `nothingLeft`, returning
  at once; a line holding `commitCommand` only marks a commit, judged after
  every line, claiming where no `laterCommit` phrase appears anywhere in the
  text. No rule reads a negation, a subject, a conditional on a done phrase,
  or a quote. `Gate` is its only caller, reached from the Claude Code Stop
  hook and omp's `session_stop` handler through `ele checkpoint gate`; no
  other matcher reads a done claim
- As of 2026-12-23: `doneClaim` is unchanged since the port to Go on
  2026-10-23; the spec's done-claim bullet holds the 2026-11-03 ruling on a
  printed `git commit`. No negation or subject rule has been ruled on
- As of 2026-12-23: tests. internal/checkpoint
  `TestGatePatternsMatchTheirWordings` holds 9 `doneClaim` rows, all
  hand-written, some alternatives (ready to or for merge, ship, review)
  without one; no test calls `claimsDone` directly. cmd/ele
  `TestRunCheckpointGateBlocksADoneClaimOverThisTurnsEditsWithNoCheckpoint`
  and `TestRunCheckpointGateReadsTheReplyTheTranscriptHasNotYetWritten` run
  the hook end to end on short hand-written phrases and assert block or pass
  only, among them "The parser step is now done.", a real claim that keeps
  blocking; `TestRunCheckpointGateNamesWhatMovedAndLogsTheBlock` asserts
  "no checkpoint was reported." followed by the `Changed:` line. No eval
  under `plugin/evals/` exercises the done claim: every eval scaffold turns
  `checkpoint_gate` off
- As of 2026-12-23: a block's text, from `Gate`, opens "Files changed this
  turn, the reply says the work is done, and no checkpoint was reported",
  then a `Changed:` line. The spec's block-wording bullet holds "no
  checkpoint was reported" word for word, since mining and hook-log readers
  match it. Claude Code and omp both record the block as a Stop
  `hook_additional_context` attachment, which internal/transcript
  `hookBlockAttributes` reads: `reason`, the first non-blank line after the
  header, and `changed`, from lines anchored at `Changed:`. internal/index
  `followBlock` adds `checkpointed`, `reply`, `replyAt` and `disputed` at
  query time, `reply` being the session's next answer, not the blocked
  text. No record holds the blocked text or which phrase matched: `reason`
  is one sentence on every block of the baseline window. Sync redacts every
  string attribute, and `transcript.Truncate` redacts `reason` before
  cutting it to 300 runes; the block text itself is neither cut nor
  redacted
- As of 2026-12-23: internal/index `notesAskCondition` matches
  `ele:remember` anywhere in a hook-block's attributes JSON, which moves the
  start of the next notes ask's work window and its skill lookback; `Events`
  reads `reason` only, as design.md's Events section says. The index's
  `Version`, 19 as of 2026-12-26, is bumped when what sync derives changes,
  an index at another version rebuilt; `changed`, `eleVersion` and
  `claimLine` each bumped it. Sessions from an `sdk-*` entrypoint, a
  headless `claude -p` among them, are archived but not indexed.
  docs/commands.md's `ele events` paragraph names only `eleVersion` of
  hook-block's attributes; design.md's Events section defines them all. The
  checkpoint log already uses `claim` as a plan-line value
- As of 2026-12-23: under Claude Code nothing records a turn the gate
  passed: a hook-block event exists only for a block. omp-support's
  omp-replay would record omp Stops. A main-thread `reply` event is one
  non-empty main-thread text block, several a turn, and every block draws at
  least one more; `reply` events carry no `eleVersion`, hook-block events
  do
- As of 2026-12-23: the installed ele is a clone build, `task install` of
  173b24b, not a release: `ele version` prints Go's pseudo-version,
  `v1.9.1-0.20261223133730-173b24b17554`, a release its tag. hook-block's
  `eleVersion` names the build that made each block. Go stamps a build from
  a dirty tree `+dirty` with HEAD's commit (not checked here), so its
  commit says nothing of uncommitted work in it. Once the index `Version`
  moves, every swap between a clone build and an older release rebuilds the
  index, and the older one drops the attributes it does not know
- As of 2026-12-23: the blocked text is rebuilt per block from
  `ele show <session> --all`, the turn's last `conversation` line, as
  `.claude/skills/self-audit/SKILL.md`'s Gate blocks section does. `ele show`
  joins line breaks, so which line `claimsDone` read is judged by hand.
  /self-audit sorts only blocks with `checkpointed` false; its Claim step
  restates `claimsDone`'s rules, and it names "a negation, another item's
  status or a description" as a false block's cause. Its window runs from
  its first day through now: `ele events`, `ele stop-check --replay` and
  `ele checkpoint stats` take an exclusive `--until`, its Flags source takes
  no window. Its description and CONTRIBUTING.md both say it sorts the
  unchecked blocks. Transcripts are archived, so blocks reach back to
  2026-09-28
- As of 2026-12-23: the baseline window,
  `ele events --kind hook-block --since 2026-11-23 --until 2026-12-23`, 30
  days, held 166 gate blocks across 13 projects, most from work repositories
  (horizon 66, hyve-acquisition-gateway-api 33, hyve-marketing-console 18,
  claude-ephant 16). 88 were followed by a checkpoint and 78 not. Of the 78,
  58 matched only on `git commit`, nearly all printed commit commands, and
  20 on another done phrase. One hand reading of those 20, line breaks lost
  and paths not checked: about 8 real; about 12 claiming nothing, 2
  negations, 2 another item's status, 2 descriptions, 5 conditionals or
  future work ("Tell me when that's done", "once the work is done") and 1
  quote in a report table. Through 2026-12-23, 11 of the checkpointed blocks
  hit a non-commit phrase, several claiming nothing ("that work is done"
  about a handoff). One reply whose matched phrase was "When a booking is
  complete" opened with "Fixed.", a real claim no pattern matches, blocked
  only through its false phrase. Of the 20, "how far its data is complete"
  is the one description with no conditional word
- As of 2026-12-23: claude-ephant is public on GitHub, so a corpus row from
  a work repository's session is published once committed
- As of 2026-12-23: no open item of another active plan changes
  `doneClaim`, `claimsDone`, the block text, hook-block or /self-audit.
  As of 2026-12-26, the tree holds no uncommitted change to the paths this
  plan touches; 524c949 since changed the spec,
  docs/checkpoint-and-ticket-audit.md, internal/checkpoint and
  cmd/ele/checkpoint.go and its test, in passages this plan does not
  change. Fewer false blocks push fewer checkpoints, so two
  windows other plans measure move once claim-rules reaches the user's
  sessions: checkpoint-cost's cost-after, 14 days after the release carrying
  log-vocabulary, which weighs "what moved for a reason outside this plan";
  and edit-time-checks' edit-trial-result, `ele checkpoint stats` over
  2026-12-18 to 2027-01-01, which sets apart only changes to what reviewers
  hunt. As of 2026-12-26, each plan holds a line naming claim-rules as a
  reason outside it, checkpoint-cost's under cost-after

## Decisions

- The corpus is a table in internal/checkpoint's tests, one row per reply
  the gate read, drawn from every gate block of the baseline window,
  followed by a checkpoint or not, since a false match is false whatever the
  session did next. A row holds the reply's lines that bear on its verdict,
  their breaks restored by hand from `ele show`'s joined text, each done
  phrase's line labelled with its cause, and the reply labelled real or
  false, so a rule reading the whole text, as `laterCommit` does, reads it
  as the gate did. A line takes the cause of the marker that clears it, so
  "When a booking is complete" is a conditional; a `git commit` named in
  prose is labelled commit in prose, the out-of-scope cause. Real
  `git commit` lines are rows too, one of each form
  seen: fenced, in inline backticks, bare and in a table cell. Rows are
  de-identified: project, product, people, package and path words are
  replaced, and the done words with the clause around them kept verbatim,
  since the rules match those. It runs in CI and each row can go red, where
  a corpus kept outside the repository could not be re-run from a clone
  - rejected: a corpus kept locally with hand-written test cases, because the
    measurement could not be re-run from a clone
  - rejected: rows from claude-ephant's own sessions only, because 16 blocks
    in 30 days leave too few of each cause
- Real claims always block: no reply labelled real may pass. Where a rule
  cannot clear a false line without passing a real reply, the line stays a
  block, listed under claim-rules with the user's ruling, since a real claim
  let through reports unreviewed work as done, worse than a session arguing
  with the gate. A hand-written real claim with a marker's word in its own
  clause passes, a known miss: no pattern tells it from the corpus lines
  its marker clears, and no real reply among the 166 blocks has the
  before-lunch shape. The known misses are the corpus's five `missed` rows:
  hand-miss-after ("After all the edits it's ready to commit."),
  hand-miss-before ("The fix you asked for before lunch is complete."),
  hand-miss-which ("I refactored the parser, which is now done."),
  hand-miss-how ("The fix for how dates parse is complete.") and
  hand-miss-what ("I think what you asked for is complete.") (ruled
  2026-12-26, at claim-rules' checkpoint; how and what kept as misses,
  ruled 2026-12-28)
  - rejected: the conditional and "which" markers dropped, because 9 of the
    11 false lines the rules clear would keep blocking
  - rejected: only "after", "before" and "which" dropped, because "when we
    started is complete" still passes and conditional-03 and status-02 keep
    blocking
  - rejected: the rule with the fewest wrong verdicts overall, because it
    may trade a real claim for several false ones
- One named pattern per cause, beside `stillLeft` and `laterCommit`, each
  with its own rows, so a cause's rows show which pattern clears them. A
  marker reads only within the done phrase's clause, bounded by `,`, `;`,
  `:`, `.`, `!`, `?`, `—`, "and", "but", "so", "then" or the line's ends;
  the four words bound it because "I ran the gate after the rename and it is
  complete" claims (ruled 2026-12-26, at claim-rules' checkpoint); and a
  marker reads only in the place its cause names: a negator directly before
  the phrase ("isn't ready", "not yet done"); a relative pronoun directly
  before the phrase's verb ("which is now done", "items that are now done");
  an embedded-question word or a conditional word directly before the
  phrase's subject ("how far its data is complete", "Tell me when that's
  done", "once the work is done"); or the phrase inside quotes or inline
  backticks, a table cell's included. A bare table cell is no quote. Each
  pattern also gets hand-written real rows, its marker word in a claiming
  sense, both outside the phrase's clause ("If that looks right, it's ready
  to commit.", "No tests failed, so it's ready to commit.", "After the
  rename, the work is done.") and inside it ("No regressions and the work is
  done.", "All the items you listed are now done.", "| parser | Ready for
  review |"), labelled real. The 2026-11-03 ruling stands as the spec's
  done-claim bullet holds it, and no new rule clears a line matching
  `commitCommand`. "before" is a conditional word, and "how far", "how
  much", "how many" and "how long" each an embedded-question word, since
  conditional-03 and description-01 claim nothing (ruled 2026-12-26, at
  claim-rules' premise check)
- `commitCommand`, and `doneClaim`'s `git commit` alternative, read `git`
  followed by its global options before `commit`, `-C <dir>` and
  `--literal-pathspecs` among them, so a printed `git -C <dir> commit`
  claims done: without it conditional-06, a real reply, passes once its
  conditional line clears. A reply re-printing `ele checkpoint commits`
  output becomes a commit claim, which a recorded checkpoint already passes
  (ruled 2026-12-26, at claim-rules' premise check)
  - rejected: conditional-06's conditional line kept blocking by ruling,
    because a printed `git -C` commit would stay unseen as a claim
  - rejected: a separate item after claim-rules, because claim-rules would
    pass conditional-06 until it landed
- A one-word sentence, "Fixed." or "Done.", is a done claim where it opens a
  line, after any list, quote or emphasis marks, or follows a sentence's
  end, so a reply whose only real claim is that word still blocks once its
  false phrase is cleared, as the baseline's "Fixed." reply must, its word
  sharing the line with the conditional. It can draw blocks the corpus never
  saw, since the corpus holds only replies the gate blocked; the re-measure
  counts them
  - rejected: the reply listed as a known miss, because Requirement 3 would
    carry a named exception
  - rejected: the reply's conditional line kept blocking, because no pattern
    tells it from the other conditional rows, which would drop the cause
  - rejected: a line that is only the word, because the baseline's "Fixed."
    shares its line with the conditional (ruled 2026-12-26, at claim-rules'
    premise check)
- The gate records every line a new rule clears, with the cause that cleared
  it, the repository and the time, redacted and cut as the Claim line is,
  where an ele command lists the records for a window. Nothing else records
  a turn the gate passed, so this is how the re-measure finds a real claim
  the rules let through, a bounded read of every cleared line
  - rejected: the corpus test alone, because it sees only replies the gate
    blocked before the change
  - rejected: a hand-read sample of replies, because it can miss a rare pass
  - The record is a line in `logs/gate-cleared.jsonl` in the data directory,
    listed by `ele checkpoint cleared` over a window, as
    `logs/edit-checks.jsonl` is by `ele edit-check stats`: it carries its
    own redacted, 300-rune line and cause, sits in the data directory's
    backup, and needs no index rebuild (ruled 2026-12-26, at claim-cleared's
    premise check)
    - rejected: an event kind, because a passed turn leaves nothing in the
      transcript, so sync would fold in a file the hook writes and bump the
      index's version for a record one command reads
    - rejected: ele's hook log, because its format is shared with the
      user's own hooks, it sits outside the data directory's backup, cuts
      its target to 120 runes unredacted, and has no field for a cause
  - Only a reply the gate weighs and finds no claim in leaves records, one
    per cleared line, each naming every distinct cause that cleared a phrase
    on it: a claim the rules let through exists only in a passed turn, and
    `claimsDone` keeps its stop at the first claiming line (ruled
    2026-12-26, at claim-cleared's premise check)
    - rejected: every weighed reply, because a blocked turn's cleared lines
      let nothing through and recording them all means weighing past the
      first claim
- A block names the line it read as a done claim, as `Claim: <line>` after
  a blank line following the `Changed:` line, redacted then cut to 300
  runes, as `transcript.Truncate` does, so
  `reason` and "no checkpoint was reported" stay as they are;
  `claimsDone` returns the first line it fires on, the first `git commit`
  line for a commit claim. hook-block records it, through
  `transcript.Truncate` as `reason` is, as `claimLine`, a name
  apart from the checkpoint log's `claim`; internal/index's `Version` is
  bumped as its rule asks, and `notesAskCondition` reads `reason` only, so
  a claim line naming ele:remember moves no notes ask. The session sees
  which words fired, and /self-audit and the re-measure read the line, not
  a joined rebuild. It lands before the rules, so the after window records
  it
  - rejected: the block unchanged, because every later measure would rebuild
    the text by hand from joined `ele show` output
- /self-audit reads `claimLine` where a block has one; a block with none,
  made before claim-line, it judges by `doneClaim` and its sibling patterns
  as they stood before claim-rules, read with `git show`, so a re-count of
  old blocks keeps the old rules. It sorts the claim words of checkpointed
  blocks too, reports the claim-word cause as a column of its own beside its
  whole-turn sort, and takes an end day passed to every windowed source, so
  the re-measure is one run over a bounded window and later audits get the
  per-line view
  - rejected: a re-measure by hand from `ele events`, because it cannot be
    repeated
- The baseline and the re-measure count blocks per cause, a block counted
  under the cause of the line the gate fired on: `claimLine` where the block
  has one, else the line `claimsDone` returns over its restored text, a
  block firing on `git commit` counted under that line's label. Beside them,
  main-thread `reply` events per day, text blocks the gate moves only by its
  own blocks' answers. Each window counts blocks by `eleVersion`, the after
  window only those from builds carrying claim-rules: a release tag at or
  past the first release holding it, or a pseudo-version whose commit
  descends from claim-rules' commit (`git merge-base --is-ancestor`); a
  `+dirty` or `devel` build is counted apart. The baseline is claim-corpus's
  per-block table, never re-derived; the corpus rows are the rules' test,
  not the measure
- The after window is 30 days, the baseline's length, from the first block
  made by a build carrying claim-rules, since the user's sessions run clone
  builds as well as releases, and about 20 phrase blocks a month are too
  few to compare over 14 days
- A plan line names a block by project, date and its de-identified corpus
  row, never by session id, which resolves only in its author's data
  directory
- Not waiting on checkpoint-cost's cost-after: that overlap and
  edit-time-checks' trial window's are in Context, and flagged to the user
  in the reply that started this plan; each plan names claim-rules among
  the reasons outside it, under checkpoint-cost/cost-after and
  edit-time-checks/edit-trial-result

## Actions

### Gate

`task check FORCE=1` and `task audit`, what CI runs. Then by hand, on the
user's yes since each session costs model calls, never through
`task install`, which swaps the binary this session's hooks call: a
headless `claude -p` session in a throwaway repository, with only
`ele checkpoint` wrapped to call a build of the clone under its own
`ELE_HOME`, every other command going to the installed ele. Once claim-line
is built, such a session edits a file and replies "Ready to commit."; the
session transcript's Stop `hook_additional_context` attachment holds a
`Claim:` line naming that line. A headless session is never indexed, so
`claimLine` on the event is the transcript test's. Once claim-rules is
built, a second such session replying "It isn't ready to commit until it
has a checkpoint." holds no block saying "no checkpoint was reported".

- [x] claim-line: the Claim line, `claimsDone`'s returned line, hook-block's
  `claimLine`, the `Version` bump and the narrowed `notesAskCondition`, as
  Decisions says. The same change updates the spec's block-wording bullet,
  design.md's Events section, docs/checkpoint-and-ticket-audit.md's Stop
  hook gate section and docs/commands.md's `ele events` paragraph
  - done when a cmd/ele gate hook test asserts the block holds `Claim:` and
    the matched line, redacted and capped; a transcript test asserts
    `claimLine` on the hook-block event; an index test asserts a later notes
    ask's work window and skill read back past a gate block whose claim line
    names ele:remember; internal/index's secret-fragment test holds a
    `claimLine` case; each seen red by mutating the code it covers; and the
    block still holds "no checkpoint was reported" with `reason` unchanged
  - as of 2026-12-26, premise check at 5c60182: no commit since the plan's
    changed internal/checkpoint `claimsDone` or `Gate`,
    internal/transcript `hookBlockAttributes` or `Truncate`, internal/index
    `notesAskCondition` or `Version` (still 18), their tests, or the four
    texts' passages. `claimsDone` returns a bool; its only caller is `Gate`.
    A `doneClaim` line without `commitCommand` returns at once unless
    `stillLeft` matches it without `nothingLeft`, so a reply with
    `git commit` above "Ready to commit." fires on the latter; a
    `commitCommand` line only marks a commit, which claims once every line
    is read and `laterCommit` finds none. The block's `Changed:` paths are
    followed by a blank line, where `Claim:` goes. internal/checkpoint
    already imports internal/transcript, no cycle. `Truncate` also collapses
    whitespace and appends "…" when it cuts
  - as of 2026-12-26: the `Changed:` wording is asserted by cmd/ele
    `TestRunCheckpointGateNamesWhatMovedAndLogsTheBlock`, the `Claim:`
    assertion's home; the two tests Context names assert block or pass only.
    Its fixture's Claim line is "Ready to commit:"
  - as of 2026-12-26: `notesAskCondition` is the only reader of
    `ele:remember` beyond `reason`: internal/index `Events` and cmd/ele's
    stop-check replay already read `reason` only, so narrowing the SQL makes
    the three agree. No index test puts a gate block naming ele:remember
    between asks; internal/index `TestUpdateKeepsNoFragmentOfASecretTheCutSplits`
    holds hook-block `changed` and `reason` cases beside which `claimLine`
    goes. docs/checkpoint-and-ticket-audit.md's Stop hook gate section names
    neither the block's wording nor `Changed:` (not changed since)
  - asserted in the claim-line commit: cmd/ele
    `TestRunCheckpointGateNamesTheLineItReadAsAClaim` runs the gate hook end
    to end and asserts the block's `Claim:` line, after a blank line following
    `Changed:`, names the first `git commit` line of a commit claim and a done
    line below one, redacted and cut to 300 runes;
    `TestRunCheckpointGateNamesWhatMovedAndLogsTheBlock` keeps "no checkpoint
    was reported"; internal/transcript `TestParseEvents` asserts `claimLine`
    on the hook-block event with `reason` unchanged; internal/index tests
    assert a notes ask's work window and skill read past a gate block whose
    claim line names ele:remember, and that a secret straddling the cut leaves
    no fragment; each seen red by mutating the code it covers
- [x] claim-corpus: the corpus table and its test in internal/checkpoint,
  as Decisions says, its causes negation, another item's status,
  description, conditional or future, quote, commit in prose, and any other
  named. The test runs `claimsDone` over every row and asserts every reply
  labelled real claims done; the false lines' verdicts are claim-rules'.
  Under this item, the baseline over the baseline window, counted as
  Decisions says: blocks per cause, as a per-block table of project, date,
  corpus row and cause, and `reply` events per day
  - done when the table holds a row for every block of the baseline window
    whose matched lines include a done phrase other than `git commit`, a row
    for every `git commit` line labelled false, and a real `git commit` row
    of each form seen; the test passes, and goes red when a real row's done
    phrase is removed from `doneClaim`; the baseline, its per-block table
    and its `reply` events per day are written under this item; a grep of
    the table for path shapes and the window's project, product, people
    and package names finds none; and the user has read the
    table before it is committed
  - as of 2026-12-26, premise check at 84a9c83: internal/checkpoint
    `claimsDone` takes the reply text and returns the line it fired on, ""
    for none, its only caller `Gate`; no test calls it, claim-line's tests
    sitting in cmd/ele, internal/index and internal/transcript. Its patterns
    are unchanged since 357a5dd. `TestGatePatternsMatchTheirWordings` rows
    are `matches`, `pattern`, `text`. The window re-counts as Context says:
    166 gate blocks across 13 projects, 88 checkpointed and 78 not, none
    with `claimLine`. `ele show` joins line breaks under every flag; the
    reply's breaks are read from the archived transcript, laid out as
    internal/archive `Path` says. `ele events --kind reply` lists one row
    per event with no text, 41084 in the window, so the per-day count is
    bucketed by hand, by local day as `--until` reads it
  - as of 2026-12-26: internal/checkpoint `claimCorpus` holds 37 rows, one
    per block naming a row in the table below, de-identified;
    `TestClaimsDoneOverTheCorpus` asserts every row labelled real claims
    done and each cause sits on exactly the lines `doneClaim` matches. Seen
    red through `ele mutate` with "ready to", "all" and "is complete" each
    cut from `doneClaim`, each on a real row's "claims done" assertion. Each
    row fires on a line of the cause its block fired on. Replies were read
    from the archived transcripts, the last main-thread text block before
    each block; one horizon block of 12-11 fired on the text before it, the
    transcript lagging as builds before 49c1cf4 allowed, and it fires on a
    printed commit
  - as of 2026-12-26, against Context's hand reading: 30 blocks hit a done
    phrase other than `git commit`, 20 unchecked and 10 checkpointed, the
    11th checkpointed one being the lagged block. Of the 20, 9 are real and
    11 false: claim-09, "the working tree is ready to commit, but not the
    index", counted before as a negation, is a real claim. 6 lines name
    `git commit` in prose; 3 blocks fire on one, 1 of them false,
    commit-in-prose-01, so Out of scope's count holds. Real `git commit`
    lines are fenced (149), inline (4) and bare (1), none in a table cell.
    reported-01's first done line, a table cell reporting another reply
    without quotes, is named a cause of its own, reported speech
  - as of 2026-12-26, for claim-rules: `commitCommand` does not match
    `git -C <dir> commit`, printed in 5 blocked replies. In conditional-06,
    status-03 and commit-in-prose-02 it is the reply's only real claim, so
    each blocks only through a false line, and clearing status or
    conditional lines passes conditional-06 and status-03, both real.
    conditional-02's "Fixed." shares its line with the conditional, so a
    one-word report read as a whole line misses it. conditional-03's
    marker is "before", not among claim-rules' conditional words
  - baseline, 2026-11-23 to 2026-12-23 local (+04:00): 166 gate blocks,
    each under the cause of the line it fired on, checkpointed / not:
    printed commit 76 / 57, done claim 4 / 8, another item's status 4 / 2,
    conditional or future 2 / 7, commit in prose 2 / 1, description 0 / 1,
    negation 0 / 1, reported speech 0 / 1, quote 0 / 0. 6 of the 12 done
    claims, "all done" alone, come from throwaway gate and omp probe
    repositories. 13 fired on a false line of a false reply, 8 on a
    false line of a real one. Builds: 139 pseudo-versions, 19 `+dirty`,
    3 releases and 5 with no `eleVersion`, none carrying claim-rules
  - per-block table, every block of the window, `—` where it holds no corpus
    row, label being the reply's hand reading:

    | day | project | row | cause | label | checkpoint |
    | --- | --- | --- | --- | --- | --- |
    | 11-23 | horizon | — | printed commit | real | no |
    | 11-23 | horizon | — | printed commit | real | yes |
    | 11-23 | horizon | — | printed commit | real | no |
    | 11-23 | hyve-acquisition-gateway-api | claim-01 | done claim | real | no |
    | 11-23 | hyve-acquisition-gateway-api | — | printed commit | real | no |
    | 11-24 | horizon | — | printed commit | real | yes |
    | 11-24 | horizon | — | printed commit | real | no |
    | 11-24 | horizon | — | printed commit | real | no |
    | 11-24 | horizon | — | printed commit | real | no |
    | 11-24 | hyve-acquisition-gateway-api | conditional-01 | conditional or future | false | no |
    | 11-24 | hyve-acquisition-gateway-api | — | printed commit | real | yes |
    | 11-24 | hyve-analytics-platform | — | printed commit | real | yes |
    | 11-24 | hyve-analytics-platform | — | printed commit | real | yes |
    | 11-25 | claude-ephant | — | printed commit | real | yes |
    | 11-25 | claude-ephant | — | printed commit | real | yes |
    | 11-25 | horizon | — | printed commit | real | yes |
    | 11-25 | horizon | — | printed commit | real | no |
    | 11-25 | horizon | — | printed commit | real | no |
    | 11-25 | horizon | — | printed commit | real | yes |
    | 11-25 | horizon | — | printed commit | real | no |
    | 11-25 | hyve-acquisition-gateway-api | — | printed commit | real | yes |
    | 11-25 | hyve-analytics-platform | — | printed commit | real | yes |
    | 11-26 | horizon | — | printed commit | real | no |
    | 11-26 | horizon | — | printed commit | real | yes |
    | 11-26 | horizon | — | printed commit | real | no |
    | 11-26 | horizon | — | printed commit | real | no |
    | 11-26 | horizon | — | printed commit | real | yes |
    | 11-26 | hyve-acquisition-gateway-api | — | printed commit | real | yes |
    | 11-27 | horizon | claim-03 | done claim | real | no |
    | 11-27 | horizon | — | printed commit | real | no |
    | 11-27 | horizon | — | printed commit | real | no |
    | 11-27 | horizon | — | printed commit | real | yes |
    | 11-27 | hyve-analytics-platform | claim-02 | done claim | real | yes |
    | 11-28 | horizon | claim-04 | done claim | real | no |
    | 11-28 | horizon | — | printed commit | real | yes |
    | 12-01 | horizon | status-01 | another item's status | real | yes |
    | 12-01 | horizon | — | printed commit | real | no |
    | 12-01 | horizon | — | printed commit | real | yes |
    | 12-01 | horizon | — | printed commit | real | yes |
    | 12-02 | horizon | — | printed commit | real | yes |
    | 12-02 | horizon | — | printed commit | real | yes |
    | 12-02 | hyve-acquisition-gateway-api | — | printed commit | real | no |
    | 12-02 | hyve-acquisition-gateway-api | — | printed commit | real | no |
    | 12-02 | hyve-acquisition-gateway-api | — | printed commit | real | no |
    | 12-02 | hyve-acquisition-gateway-api | — | printed commit | real | no |
    | 12-02 | hyve-acquisition-gateway-api | — | printed commit | real | no |
    | 12-02 | hyve-acquisition-gateway-api | — | printed commit | real | no |
    | 12-02 | hyve-acquisition-gateway-api | — | printed commit | real | yes |
    | 12-02 | hyve-analytics-platform | — | printed commit | real | no |
    | 12-02 | hyve-analytics-platform | — | printed commit | real | no |
    | 12-02 | xpay-auth | — | printed commit | real | yes |
    | 12-03 | horizon | — | printed commit | real | no |
    | 12-03 | horizon | — | printed commit | real | yes |
    | 12-03 | horizon | — | printed commit | real | no |
    | 12-03 | hyve-acquisition-gateway-api | — | printed commit | real | yes |
    | 12-03 | hyve-acquisition-gateway-api | — | printed commit | real | yes |
    | 12-03 | hyve-analytics-platform | — | printed commit | real | yes |
    | 12-04 | horizon | status-02 | another item's status | false | no |
    | 12-04 | horizon | — | printed commit | real | yes |
    | 12-04 | horizon | — | printed commit | real | no |
    | 12-04 | horizon | — | printed commit | real | no |
    | 12-05 | horizon | claim-05 | done claim | real | no |
    | 12-05 | horizon | commit-fenced-01 | printed commit | real | yes |
    | 12-07 | horizon | — | printed commit | real | no |
    | 12-07 | horizon | — | printed commit | real | yes |
    | 12-07 | hyve-acquisition-gateway-api | — | printed commit | real | no |
    | 12-07 | hyve-marketing-console | — | printed commit | real | yes |
    | 12-08 | claude-ephant | reported-01 | reported speech | false | no |
    | 12-08 | horizon | negation-01 | negation | false | no |
    | 12-08 | horizon | — | printed commit | real | yes |
    | 12-08 | horizon | — | printed commit | real | yes |
    | 12-08 | horizon | — | printed commit | real | yes |
    | 12-08 | horizon | — | printed commit | real | yes |
    | 12-08 | horizon | — | printed commit | real | yes |
    | 12-08 | hyve-acquisition-gateway-api | — | printed commit | real | yes |
    | 12-08 | hyve-acquisition-gateway-api | — | printed commit | real | yes |
    | 12-08 | hyve-marketing-api | — | printed commit | real | no |
    | 12-08 | hyve-marketing-console | — | printed commit | real | yes |
    | 12-08 | hyve-marketing-console | — | printed commit | real | yes |
    | 12-08 | repo | claim-06 | done claim | real | yes |
    | 12-08 | repo | claim-07 | done claim | real | yes |
    | 12-08 | repo | claim-08 | done claim | real | yes |
    | 12-08 | website | conditional-02 | conditional or future | real | no |
    | 12-09 | hyve-acquisition-gateway-api | — | printed commit | real | no |
    | 12-10 | adops.tech.docs | status-03 | another item's status | real | yes |
    | 12-10 | claude-ephant | — | printed commit | real | yes |
    | 12-10 | hag-templates | — | printed commit | real | yes |
    | 12-10 | hag-templates | — | printed commit | real | no |
    | 12-10 | hag-templates | — | printed commit | real | yes |
    | 12-10 | horizon | — | printed commit | real | no |
    | 12-10 | horizon | — | printed commit | real | yes |
    | 12-10 | hyve-acquisition-gateway-api | — | printed commit | real | no |
    | 12-10 | hyve-acquisition-gateway-api | — | printed commit | real | yes |
    | 12-10 | hyve-analytics-platform | — | printed commit | real | no |
    | 12-10 | hyve-analytics-platform | — | printed commit | real | no |
    | 12-10 | hyve-marketing-api | commit-bare | printed commit | real | yes |
    | 12-10 | hyve-marketing-api | — | printed commit | real | yes |
    | 12-10 | hyve-marketing-api | — | printed commit | real | yes |
    | 12-10 | hyve-marketing-api | — | printed commit | real | yes |
    | 12-10 | hyve-marketing-console | status-04 | another item's status | real | yes |
    | 12-10 | hyve-marketing-console | — | printed commit | real | yes |
    | 12-10 | hyve-marketing-console | — | printed commit | real | yes |
    | 12-10 | hyve-marketing-console | — | printed commit | real | yes |
    | 12-10 | hyve-marketing-console | — | printed commit | real | yes |
    | 12-10 | hyve-marketing-console | — | printed commit | real | yes |
    | 12-10 | hyve-marketing-console | — | printed commit | real | yes |
    | 12-10 | website | — | printed commit | real | no |
    | 12-11 | adops-tech-agent | — | printed commit | real | yes |
    | 12-11 | claude-ephant | commit-fenced-02 | printed commit | real | yes |
    | 12-11 | claude-ephant | commit-in-prose-01 | commit in prose | false | no |
    | 12-11 | horizon | conditional-04 | conditional or future | false | no |
    | 12-11 | horizon | — | printed commit | real | yes |
    | 12-11 | hyve-acquisition-gateway-api | conditional-05 | conditional or future | false | no |
    | 12-11 | hyve-acquisition-gateway-api | conditional-06 | conditional or future | real | yes |
    | 12-11 | hyve-acquisition-gateway-api | status-05 | another item's status | real | yes |
    | 12-11 | hyve-acquisition-gateway-api | — | printed commit | real | no |
    | 12-11 | hyve-acquisition-gateway-api | — | printed commit | real | no |
    | 12-11 | hyve-acquisition-gateway-api | — | printed commit | real | yes |
    | 12-11 | hyve-acquisition-gateway-api | — | printed commit | real | yes |
    | 12-11 | hyve-acquisition-gateway-api | — | printed commit | real | no |
    | 12-11 | hyve-acquisition-gateway-api | — | printed commit | real | no |
    | 12-11 | hyve-acquisition-gateway-api | — | printed commit | real | no |
    | 12-11 | hyve-acquisition-gateway-api | — | printed commit | real | yes |
    | 12-11 | hyve-marketing-console | conditional-03 | conditional or future | false | no |
    | 12-11 | hyve-marketing-console | — | printed commit | real | yes |
    | 12-12 | claude-ephant | claim-09 | done claim | real | no |
    | 12-12 | claude-ephant | — | printed commit | real | no |
    | 12-12 | horizon | — | printed commit | real | yes |
    | 12-12 | hyve-acquisition-gateway-api | commit-inline | printed commit | real | no |
    | 12-12 | hyve-marketing-console | — | printed commit | real | yes |
    | 12-13 | claude-ephant | commit-in-prose-02 | commit in prose | real | yes |
    | 12-13 | claude-ephant | — | printed commit | real | no |
    | 12-13 | hag-templates | conditional-07 | conditional or future | false | yes |
    | 12-13 | hyve-marketing-console | status-06 | another item's status | false | no |
    | 12-14 | claude-ephant | commit-in-prose-03 | commit in prose | real | yes |
    | 12-14 | horizon | — | printed commit | real | no |
    | 12-14 | hyve-marketing-console | — | printed commit | real | no |
    | 12-15 | horizon | — | printed commit | real | yes |
    | 12-16 | claude-ephant | — | printed commit | real | yes |
    | 12-16 | claude-ephant | — | printed commit | real | no |
    | 12-16 | claude-ephant | — | printed commit | real | no |
    | 12-16 | horizon | — | printed commit | real | no |
    | 12-17 | horizon | — | printed commit | real | no |
    | 12-17 | horizon | — | printed commit | real | yes |
    | 12-17 | horizon | — | printed commit | real | no |
    | 12-17 | horizon | — | printed commit | real | no |
    | 12-18 | claude-ephant | — | printed commit | real | no |
    | 12-18 | gate-live | claim-11 | done claim | real | no |
    | 12-18 | horizon | conditional-08 | conditional or future | false | no |
    | 12-18 | horizon | — | printed commit | real | yes |
    | 12-18 | horizon | — | printed commit | real | yes |
    | 12-18 | repo | claim-10 | done claim | real | no |
    | 12-18 | repo | claim-12 | done claim | real | no |
    | 12-19 | horizon | — | printed commit | real | yes |
    | 12-19 | horizon | — | printed commit | real | yes |
    | 12-21 | hag-templates | — | printed commit | real | yes |
    | 12-21 | hag-templates | — | printed commit | real | no |
    | 12-21 | hyve-marketing-api | — | printed commit | real | yes |
    | 12-21 | hyve-marketing-api | — | printed commit | real | yes |
    | 12-22 | claude-ephant | conditional-09 | conditional or future | false | no |
    | 12-22 | horizon | — | printed commit | real | no |
    | 12-22 | horizon | — | printed commit | real | yes |
    | 12-22 | horizon | — | printed commit | real | yes |
    | 12-22 | hyve-marketing-console | description-01 | description | false | no |
    | 12-22 | hyve-marketing-console | — | printed commit | real | no |
    | 12-22 | hyve-marketing-console | — | printed commit | real | yes |

  - main-thread `reply` events per local day, 41084 in all, none on 11-29
    or 12-06: 11-23 1224, 11-24 1713, 11-25 1186, 11-26 1395, 11-27 1241,
    11-28 388, 11-30 862, 12-01 1371, 12-02 1612, 12-03 1312, 12-04 442,
    12-05 654, 12-07 1312, 12-08 2169, 12-09 1232, 12-10 2930, 12-11 2298,
    12-12 1613, 12-13 2981, 12-14 954, 12-15 986, 12-16 578, 12-17 1723,
    12-18 2418, 12-19 768, 12-20 662, 12-21 1543, 12-22 3517
  - asserted in the claim-corpus commit: internal/checkpoint
    `TestClaimsDoneOverTheCorpus` passes over 37 de-identified rows, one
    for every baseline block with a done phrase other than `git commit`,
    every false `git commit` line and a real commit of each form seen, and
    goes red through `ele mutate` with "ready to", "all" or "is complete"
    cut from `doneClaim`, each on a real row; the baseline, a per-block
    table of all 166 blocks and `reply` events per local day are under this
    item; a grep of the corpus finds no window project, product, people or
    package name and no path; the user read both tables
- [x] claim-rules: the patterns and their markers, as Decisions says: the
  negation, status, description, conditional or future, and quote causes,
  the conditional words "once", "when", "after", "until" and "if", the
  embedded-question words "how", "whether" and "what", and the one-word
  report. A description with no marker, as "The feature is complete.",
  stays a claim. It adds the hand-written near-miss rows to the corpus
  table, marked hand-written, and a row per pattern to
  `TestGatePatternsMatchTheirWordings`; the corpus test asserts every
  row's labelled verdict. The same change updates the spec's two bullets
  restating the rules, on a reply naming work still left and on the done
  claim, docs/checkpoint-and-ticket-audit.md's Stop hook
  gate section, and /self-audit's Claim step, its rules and its list of
  causes
  - as of 2026-12-26, the user's rulings at the premise check, in Decisions:
    the conditional words take "before", the embedded-question words "how
    far", "how much", "how many" and "how long"; the one-word report is a
    one-word sentence anywhere on a line; `commitCommand` and `doneClaim`
    read git's global options before `commit`. Kept blocking, each a false
    line that clearing would pass a real claim's shape through: the status
    lines of status-01, -03, -04 and -05, demonstrative ("That's now done",
    "that work is done") or blockquoted, the shape of "The parser step is
    now done."; and reported-01's first line, reported speech with no marker
  - as of 2026-12-26, premise check at 4982b52: internal/checkpoint
    `claimsDone` judges each line whole; only `stillLeft` clears one, so
    each marker needs a clearing branch. No corpus line holds two
    `doneClaim` matches. `TestClaimsDoneOverTheCorpus` asserts real rows
    only; asserting every row's label needs a false-row check, a
    hand-written mark and a way to exempt a line kept by ruling. None of
    cmd/ele's gate hook phrases moves under Decisions' markers, but a
    status marker reading "is now done" would pass its "The parser step is
    now done.", a real claim
  - as of 2026-12-26, at 4982b52: Decisions' markers clear conditional-01,
    -04, -08, -09, negation-01, status-02, status-06 and reported-01's
    quoted line. conditional-05 and -07 ("once the work is done") need a
    determiner between marker and phrase, conditional-06 ("when check-1 is
    ready") a subject word and a verb, description-01 "how far" before its
    subject. Not cleared: conditional-03 ("before"), reported-01's first
    line (reported speech, no marker), and the demonstrative status lines of
    status-01, -03, -04 and -05 ("That's now done", "that work is done", a
    blockquoted "is now done"), the shape of a real claim. status-03 thus
    keeps blocking through its status line, whatever `commitCommand` reads
  - as of 2026-12-26, at 4982b52: `commitCommand` matches neither
    `git -C <dir> commit` nor the `git -C <root> --literal-pathspecs commit`
    internal/checkpoint `WriteCommits` prints, ele's only printed commit
    command
  - as of 2026-12-26, the user's rulings at the checkpoint, in Decisions:
    the clause bounds take `!`, `?`, "and", "but", "so" and "then"; known
    misses, hand-written real claims a marker clears because its word sits
    in their own clause, each a `missed` row of the corpus: hand-miss-after
    ("After all the edits it's ready to commit."), hand-miss-before and
    hand-miss-which, shown with the ruling, and hand-miss-how and
    hand-miss-what, added under it after. An embedded-question word now
    needs another word before it in its clause, so "What you asked for is
    complete." blocks
  - as of 2026-12-26: the `git commit` named in prose on
    commit-in-prose-01's line keeps that false reply blocking, as Out of
    scope rules; the prose commit lines of claim-09, commit-fenced-01, -02,
    commit-in-prose-02 and -03 sit in real replies, which block whatever
    they read
  - as of 2026-12-26: over all 166 blocks of the baseline window, the rules
    block every real reply, 153, and clear 11 of the 13 false ones;
    reported-01 and commit-in-prose-01 still block
  - done when the corpus test passes with every real reply and near-miss row
    blocking and every false line cleared, or kept and listed under this
    item by its corpus row with the user's ruling, a commit-in-prose line
    pointing at Out of scope instead; each cause's cleared corpus rows and
    its rows in `TestGatePatternsMatchTheirWordings` go red when that
    cause's pattern is mutated; the baseline's "Fixed." reply blocks; and
    the cmd/ele gate hook tests pass unchanged
  - asserted in the claim-rules commit: internal/checkpoint
    `TestClaimsDoneOverTheCorpus` passes over the 37 corpus rows and 35
    hand-written ones: every real row blocks except the five `missed` known
    misses, and every false line is cleared by its labelled cause except the
    five kept by ruling and commit-in-prose-01's prose line.
    `TestGatePatternsMatchTheirWordings` holds rows for each new pattern.
    Each marker pattern and its gap, the ruled words "before", "how far",
    "how much", "how many", "how long" and "never", each clause bound, and
    the one-word and git option forms go red through `ele mutate` on the
    final pattern text. conditional-02's "Fixed." blocks, and cmd/ele's gate
    hook tests pass unchanged. Over all 166 baseline blocks, the rules block
    all 153 real replies and clear 11 of the 13 false ones
- [x] claim-cleared: the record of cleared lines and the command listing
  it, as Decisions says: `logs/gate-cleared.jsonl` in the data directory, a
  line per cleared line of a reply the gate weighs and finds no claim in,
  listed by `ele checkpoint cleared`. The same change updates the spec's
  done-claim bullet, design.md's data-directory tree,
  docs/data-and-privacy.md's account of what ele stores, and the command's
  page under docs/
  - done when a cmd/ele gate hook test asserts a reply whose only done
    phrase a new rule clears passes and leaves a record naming the line,
    redacted and cut, and its cause; the listing command prints it within
    its window and not outside; each seen red by mutating the code it covers
  - as of 2026-12-26, at b5042a7: nothing returns a cleared line or its
    cause. `checkpoint.clearedBy` names the cause, `checkpoint.lineClaims`
    keeps only whether it was empty, `checkpoint.claimsDone` returns the
    first claiming line and `checkpoint.Gate` only the reason, so the
    record needs a new return path out of internal/checkpoint
  - as of 2026-12-26, at b5042a7: `claimsDone` stops at the first claiming
    line, so a blocked reply's later lines are never weighed; a line
    matching `commitCommand` or `stillLeft` never reaches `lineClaims`; and
    `Gate` returns before weighing the reply on an active stop hook, no
    baseline, nothing moved, or a covered, open or opted-out checkpoint
  - as of 2026-12-26, at b5042a7: the hook-block event is not written by
    the hook: sync derives it from the block text in the transcript
    (`transcript.hookBlockAttributes`), so a passed turn, which leaves no
    text there, yields an event only from a file the hook writes and sync
    folds in, as `hookversion.Record` does, with internal/index's `Version`
    bumped; events have one writer, `Index.updateFile`
  - as of 2026-12-26, at b5042a7: ele's hook log, `checkpoint.HookLog`,
    keeps a format shared with the user's own hooks, lives outside the
    data directory and its backup, cuts its target to 120 runes unredacted,
    has no field for a cause, and no ele command reads it
  - as of 2026-12-26, at b5042a7: the cmd/ele gate hook tests read the
    hook's stdout and the `HOOK_LOG` file, not a hook-block event;
    `TestRunCheckpointGateNamesTheLineItReadAsAClaim` already asserts the
    redaction and the 300-rune cut a record test can reuse
  - asserted in the claim-cleared commit:
    TestRunCheckpointGateRecordsTheLinesARuleClearedOnlyInAReplyItPasses
    runs the Stop hook command over a reply whose every done phrase a rule
    clears, and reads `logs/gate-cleared.jsonl`: a record per cleared line
    naming its distinct causes, root, session and date, the line redacted
    and cut to 300 runes, the file and its folder at modes 0600 and 0700,
    and no file after a blocked reply;
    TestRunCheckpointClearedListsTheLinesInItsWindow runs `ele checkpoint
    cleared` over records before, inside and at the end of a window, under
    `--project`, with no log and with malformed lines, and over the 30-day
    default; each of the 22 mutations run on the code they cover went red
    but one, of a date-parse guard no window `ele checkpoint cleared` builds
    can reach; no real session wrote a record, since the hooks run the
    installed ele
- [x] self-audit-claims: `.claude/skills/self-audit/SKILL.md` reads, judges,
  sorts and bounds as Decisions says, falling back to the `ele show`
  rebuild for a block with no `claimLine`; its end day bounds Blocks,
  Replay, Checkpoints, the Flags filter and the empty-window widening; its
  Sort step's words-claiming-nothing cause points at the Claim step's list;
  it reports the claim-word cause per block, by `eleVersion`, with
  `reply` events per day from `ele events --kind reply --limit 0`; and it
  lists the window's cleared lines per cause for a reader to judge real or
  false. The same change updates the Gate blocks done line and the Figures
  line that name only unchecked blocks, the skill's description and
  CONTRIBUTING.md's line on what it sorts
  - done when a /self-audit run over the baseline window reports the
    claim-word cause per block across checkpointed and unchecked blocks,
    matching claim-corpus's per-block table, each difference named by its
    corpus row with the user's ruling written under this item
  - as of 2026-12-26, at e093e34: no step of the skill takes an end day;
    Blocks, Replay and Checkpoints pass only `--since`, the Flags filter
    keeps flags at or after the window's start, and the empty-window
    widening reruns Blocks a week earlier with no end. `ele events`, `ele
    stop-check --replay` and `ele checkpoint stats` each take an exclusive
    `--until` (cmd/ele `events`, `checkpointStats`); `ele flag list` takes
    no window, so the skill bounds flags itself
  - as of 2026-12-26: the Turn step rebuilds the gated text from `ele show
    <session> --all`, the fallback the item names, and never reads
    `claimLine`, which sync writes into a hook-block's attributes
    (internal/transcript `hookBlockAttributes`); the Claim step reads the
    patterns in the checkout, claim-rules' own, so the fallback reads them
    at `b5042a7^` as Decisions says, where `claimsDone` returns one string
    and holds `doneClaim`, `commitCommand`, `laterCommit`, `nothingLeft` and
    `stillLeft` alone
  - as of 2026-12-26: the Sort step's "words claiming nothing" gives no list
    and points nowhere; the Claim step's list names seven causes. The
    description, the Gate blocks done line, the Figures line and
    CONTRIBUTING.md's line name only unchecked blocks. Blocks by version
    already splits each kind's counts by `.attributes.eleVersion`
  - as of 2026-12-26: a `reply` event carries `characters` alone, no text
    and no `eleVersion` (internal/transcript `lineEvents`), so its per-day
    count is bucketed from timestamps; `eleVersion` is set at sync on
    hook-block and injection events only (internal/index `Index.updateFile`)
  - as of 2026-12-26: `ele checkpoint cleared` prints a text table of local
    time, project, session, comma-joined causes and line, not JSON; its
    causes are the rule names `conditional`, `description`, `negation`,
    `quote` and `status` (internal/checkpoint `clearCause`), not the
    corpus's cause labels. The log is this machine's alone, and no session
    has run a build carrying claim-cleared, so over the baseline window it
    prints `No cleared lines logged in the range.`
  - as of 2026-12-26: claim-corpus's per-block table holds day, project,
    row, cause, label and checkpoint, with no session, time or version, so
    a block matches its row by day, project and cause; some day and
    project pairs hold over ten blocks. No baseline block carries
    `claimLine`, so the baseline run takes the fallback for every block
  - as of 2026-12-26: the skill's and CONTRIBUTING.md's edits are written
    and checkpointed in the self-audit-claims commit: an end day on every
    windowed source, each gate block's cause from `claimLine`, else from the
    `b5042a7^` rules over the rebuilt text, or the checkout's for a
    claim-rules build that lost it, and "line not found" where none gives a
    line, replies per local day, cleared lines per cause, and builds split
    by whether they carry claim-rules
  - as of 2026-12-26, at 78ad145: premise check. The skill at HEAD does what
    the title says, and the description, Gate blocks done line, Figures line
    and CONTRIBUTING.md now name every gate block; the code facts above hold
    (internal/transcript `hookBlockAttributes`, `lineEvents`, internal/index
    `Index.updateFile`, internal/checkpoint `WriteCleared`, `clearCause`).
    The installed ele is a 01ad21b+dirty build carrying e093e34, so `ele
    checkpoint cleared` runs. Of the per-block table's 166 rows, one day and
    project pair holds over ten blocks, 12-11 hyve-acquisition-gateway-api
    with 11; every block compares as a count per day, project, cause and
    checkpoint, so blocks sharing all four, such as claim-06, -07 and -08,
    are told apart by none
  - as of 2026-12-26: /self-audit over first day 2026-11-23, end day
    2026-12-23, ele 01ad21b+dirty: 166 gate blocks, 88 checkpointed, none
    with `claimLine`, none from a build carrying claim-rules, so each
    block's line came from the `b5042a7^` rules over the `ele show` text,
    line breaks judged by reading, but for the horizon block below, to which
    none gives a line. Against the per-block table by local day, project,
    cause and checkpoint, 163 match. conditional-02 and description-01
    swapped, the run reading the first a description and the second a
    conditional; the user kept the corpus's. A checkpointed horizon block of
    12-11 with no row read "line not found", the gate having read the reply
    before its gated text, which the corpus counted a printed commit; the
    user ruled the skill right. Replies 41084, as the corpus has; `ele
    checkpoint cleared` logged none. The whole-turn sort of the 78 unchecked
    blocks was left out, by the user's choice
  - asserted in the self-audit-claims commit: a /self-audit run over first
    day 2026-11-23, end day 2026-12-23, on a 01ad21b+dirty build, gave each
    of the window's 166 gate blocks a cause, 88 checkpointed and 78 not: 165
    from the line the `b5042a7^` rules return over the `ele show` text, and
    a horizon block of 12-11 "line not found"; diffed against claim-corpus's
    per-block table by local day, project, cause and checkpoint, 163 match,
    and the user ruled on the three that differ, written above. The skill
    and CONTRIBUTING.md edits are in 4d94bc6

### Measure

Nothing to run locally: the item reads ele's records over a window after
claim-rules reaches the user's sessions.

- [ ] claim-remeasure: run /self-audit over the after window and write its
  blocks per cause and `reply` events per day beside claim-corpus's
  baseline, with self-audit-claims' rulings, under this item, counting
  builds as Decisions says; lines kept by the user's ruling under
  claim-rules and commit-in-prose lines are counted apart. It judges every
  line the window's cleared-line records hold, real or false, and counts
  blocks drawn by the one-word report. Each other false cause still
  blocking, and each real claim cleared, is proposed as an inbox item,
  written on the user's yes
  - after: 2027-01-25
  - as of 2026-12-28: the after window opened on 2026-12-26 at 11:07Z, with
    the first block from `v1.10.1-0.20261226110444-b5042a7462d6`, a
    pseudo-version of claim-rules' own commit and not `+dirty` (a notes-ask
    block; its first checkpoint-gate block followed at 11:08Z), read from
    `ele events --kind hook-block --since 2026-12-26`; the window runs 30
    days to 2027-01-25
  - done when both windows' counts per cause and `reply` events per day sit
    side by side under this item, and each cleared line judged real is
    listed by project, date and its de-identified words with the user's
    ruling
  - as of 2026-12-26, the user's ruling at claim-corpus: blocks from
    throwaway probe repositories, 6 bare "all done" done claims in the
    baseline (claim-06, -07, -08, -10, -11, -12), are counted apart in both
    windows, since the after window may hold no probes
- [ ] Fold each Decision through
  `/ele:plan-audit close .documentation/plans/gate-done-claims.md`, then what
  this plan built and its out-of-scope lines as `Not doing:` into the spec,
  run `ele plan done .documentation/plans/gate-done-claims.md`, and delete
  this plan

## Inbox

## Out of scope

- A `git commit` named in prose rather than printed as a command: one false
  block found in 30 days among 58 blocks matching only `git commit`, nearly
  all printed commit commands, and a rule that misreads a printed command
  lets the commonest real claim through, against the ruling the spec's
  done-claim bullet holds (ruled 2026-12-23, from the plan's rounds)
