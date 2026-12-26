---
description: Audit ele from its own records over a window, by default the last 7 days. It reads Stop-hook blocks with their replies, gives every checkpoint-gate block the cause of the line it fired on, sorts the unchecked ones into real and false by cause, lists the lines the gate cleared for a reader to judge, and reads the notes-ask replay, the checkpoint log, the user's flags and the mining backlog's age, proposing what it finds as plan candidates in this repository. Use when asked to self-audit ele, to check how ele's hooks and checkpoints behaved lately, to re-measure the checkpoint gate's false blocks or why it blocked, or what in ele's own records is worth a plan.
name: self-audit
---

# Self-audit

Read ele's records over a window and turn what they show about ele's own behaviour into plan candidates in this repository. The records span every owner and project ele indexes, since ele misbehaves wherever it runs. Read them through the ele CLI only. Never read transcripts, hook logs or files in ele's data directory, since the CLI is what a contributor's checkout can test. Run from the root of this checkout: `ele context` and `ele remember` take their project from the working directory.

## Window

The window is the last 7 days unless the user names another, and it runs from local midnight on its first day to local midnight on its end day, which it leaves out: by default tomorrow, so through now. Take both as dates, the first `date -v-7d +%F` on macOS or `date -d '7 days ago' +%F` elsewhere and the end `date -v+1d +%F` or `date -d tomorrow +%F`, and give the first day as `--since` and the end day as `--until` to every windowed source: `ele stop-check --replay` refuses `Nd`, and the others read a date as local midnight, so their figures cover the same days. Mining is not windowed: its age is its own.

Done when the first day and the end day are dates.

## Read

Make a scratch directory with `mktemp -d` and write each source's output and errors to files in it, the directory's path written into every later command. A shell call may keep no variable for the next. Run `ele version` first and keep its output for the report.

1. **Blocks.** `ele events --kind hook-block --since <first day> --until <end day> --limit 0 > <dir>/blocks.jsonl 2> <dir>/blocks.err`. `--limit 0` matters: without it, events prints only the newest 200, and a week can hold more than twice that. This call syncs the index, so the later `ele events` and `ele mine` calls pass `--no-sync`
2. Then the slow ones together, in one message, each as its own background shell call:
   - **Replay.** `ele stop-check --replay --since <first day> --until <end day> > <dir>/replay.jsonl 2> <dir>/replay.err`, a minute or two for a week
   - **Checkpoints.** `ele checkpoint stats --since <first day> --until <end day> > <dir>/stats.txt 2> <dir>/stats.err`
   - **Replies.** `ele events --kind reply --since <first day> --until <end day> --limit 0 --no-sync > <dir>/replies.jsonl 2> <dir>/replies.err`: one event per main-thread assistant text block, holding its length alone, the figure gate blocks are read against
   - **Cleared.** `ele checkpoint cleared --since <first day> --until <end day> > <dir>/cleared.txt 2> <dir>/cleared.err`: each line on which a rule cleared every done phrase, in a reply the gate weighed and found no claim in, with its local time, project, session and causes. It reads this machine's data directory alone and holds only lines from builds carrying the record, so `No cleared lines logged in the range.` is an answer, not a failure
   - **Mining.** `ele mine --report --no-sync > <dir>/mining.txt 2> <dir>/mining.err`, about a minute. The report does not print the mining watermark, so the age is the oldest unjudged unit's: `ele mine --no-sync checkpoint-runs > <dir>/units-runs.jsonl 2> <dir>/units-runs.err` and the same for `review-cycles` into `units-cycles`. The listing shows only units past the watermark that are not held; its error output counts the units held until their session has been quiet an hour, and, when any unjudged unit sits at or before the watermark, prints `at or before the watermark <time>: <n>`, which then makes the age at least the watermark's, since those units sit at or before it and are older than any listed. An empty listing from a command that exited 0 is not a failure: nothing past the watermark is unjudged beyond the held units, so with no watermark line either, mining is current but for those. Listing units makes no model calls. Never run `/ele:mine`: it is typed only and costs model calls
3. **Flags.** The user's own good or bad marks on session moments, which no other source holds. `ele flag list` reads one owner's project and takes no window, so once Blocks and Replay are in, for each distinct `owner` and `project` pair across `<dir>/blocks.jsonl` and `<dir>/replay.jsonl` that has an owner (a directory no owner covers holds no flags): `ele flag list --owner '<owner>' --project '<project>' > '<dir>/flags-<owner>-<project>.txt' 2> '<dir>/flags-<owner>-<project>.err'`. Keep the flags whose time, printed in UTC, is at or after the window's start and before its end, both in UTC. A project with no Stop in the window goes unread, and with Replay failed, so does one with no block; with no pair that has an owner, Flags is unread

A source whose command exits non-zero, or whose output is empty (an empty mining listing aside, as above), is named in the report with its command and its error output, and the other sources are still read and reported.

Done when each source has its output or its failure in the directory, or Flags is unread with why.

## Gate blocks

Give every checkpoint-gate block, checkpointed or not, the cause of the line it fired on, Claim's column; then sort each with `checkpointed` false into real or false, by cause, the whole-turn sort. Real: the turn's own work, the blocked files written by its edits, its subagents' or its Bash, was claimed done or given a commit command with no checkpoint; a reply declining the checkpoint, as for plan-file edits, leaves it real. False: the gate mistook the turn. When the window holds no unchecked one, rerun Blocks into `<dir>/blocks-wide.jsonl` with the first day a week earlier and the end day kept, and again, until it holds one; sort its gate blocks only, the other figures keeping the window, and with no replay rows for the added days, read a turn's start from its prompt and compactions alone.

1. **Turn.** For each unchecked block, and each block with no `.attributes.claimLine`, per session, once: `ele show <session> --all > <dir>/show-<session>.txt 2> <dir>/show-<session>.err` and `ele events --kind compaction --session <session> --limit 0 --no-sync > <dir>/compaction-<session>.jsonl 2> <dir>/compaction-<session>.err`. Select by timestamp, never by entry number, which moves in a live session. `ele show` collapses each entry's whitespace, line breaks included, and cuts each tool line's input at 300 characters: a line ending `…` is cut. The turn is every line stamped before the block and after the latest of: the last `prompt` or `heads-up` line, the last compaction, and the session's last Stop in `<dir>/replay.jsonl` before the block's own, since the gate starts a turn at a compaction summary and at a subagent's notification, which `ele show` does not list (internal/checkpoint `lastTurn`, `promptText`). A notification that no Stop precedes is the one start the skill cannot see. The gated text is the turn's last `conversation` line: the gate reads the turn's last assistant text alone (`Gate`, `finalText`)
2. **Own edits.** The gate reads only the session's own calls, and counts an edit only to a path inside the repository (`turnEdits`). `ele show` lists a subagent's calls among the session's, unmarked: a subagent runs from its `Agent:` line, whose brief is the next `conversation` line, to its `SubagentHandback:`. Where the session's own text or calls fall inside that span, the subagent ran in the background, and a call inside it is the session's own where the brief rules out the call, such as an edit by a reviewer told to edit nothing; otherwise whose it is stays open, and a cause resting on it reads "cause not certain". Own edits are the `tool` lines starting `Edit:`, `Write:`, `NotebookEdit:` or `MultiEdit:` whose path is inside the repository and that are the session's own. A subagent's edits and Bash writes still count as the turn's work for real or false
3. **Claim.** The line the gate fired on is the block's `.attributes.claimLine`, sync's copy of the reason's `Claim:` line. A block with none, made before claim-line, fired on the line `claimsDone` returns over the gated text by the rules as they stood before claim-rules, read with `git show b5042a7^:internal/checkpoint/gate.go`, so a re-count of old blocks keeps the old rules: the first line matching `doneClaim` and not `commitCommand` that `stillLeft` does not match without `nothingLeft`; with none, and no `laterCommit` phrase anywhere in the text, the first line matching both. A block with none whose `eleVersion` carries claim-rules, as Figures defines it, lost the line to an index an older build rebuilt: judge it by the rules in the checkout instead. `ele show` joins the text's lines, so judge line breaks by reading. The block's cause is what that line's words do, one of the corpus's causes (internal/checkpoint `claimCause`): a done claim or a printed commit, which claim; or words claiming nothing: a negation, another item's status, a description, a conditional or future, a quote, reported speech, or a `git commit` named in prose. The checkout's rules (`claimsDone`, `lineClaims`, `clearedBy`) clear a done phrase by a marker in its clause, `clauseBound`, `quotedClaim`, `negatedClaim`, `relativeClaim`, `conditionalClaim` and `embeddedClaim`, or by quotes over the line before it; no marker clears a `commitCommand` line. Where no source above gives a line, as when the gate read a reply the transcript had not yet written, the block's cause reads "line not found", named with its project and date. A line claiming nothing that the checkout's rules clear names a cause they now pass; one they still block names a cause still open. A done claim the checkout's markers clear is a real claim the rules now let through, a finding. The gate passes the turn, whatever it claims, when it holds the checkpoint's Skill call or typed command (`skillInvoked`), when its text holds both reviewer labels (`qualityPass`, `prosePass`), when a checkpoint record holds every kept path at its current content (`Covered`), when this session's checkpoint run is open (`Open`), or when the paths are opted out (`OptedOut`): a block after a checkpoint means its record no longer covered a kept path and its run had closed
4. **Paths.** Compare the block's `.attributes.changed`, relative to the repository root, with the turn's own edit paths, which are absolute. The gate keeps only the changed paths among the own edits, unless the turn has no own edit and a Bash command is work, or the turn started before the last 400 transcript lines, when it keeps every changed path (`ownPaths`). So a block naming a path outside a turn with own edits shows a turn start the gate lost; `ele show` cannot count transcript lines, so a long turn with many tool results makes it likely and no more. With no changed path among the own edits, the block rests on files outside the turn, such as another live session's
5. **Bash.** For a turn with no own edit, classify the session's own Bash commands with cmd/ele `commandIsWork`, through a throwaway test that `go test -overlay` reads from the scratch directory, so nothing is written into the checkout. Write the turn's own `Bash:` lines to a file, then append their rows with `jq -Rc --arg block '<block timestamp>' '{Block: $block, Command: sub("^.*? tool +Bash: "; "")}' <that file> >> <dir>/cmds.jsonl`, so no command is retyped or requoted; write the test below to `<dir>/zz_blockcmds_test.go`, and `{"Replace": {"<root>/cmd/ele/zz_blockcmds_test.go": "<dir>/zz_blockcmds_test.go"}}` to `<dir>/overlay.json`, `<root>` this checkout's absolute path as `pwd -P` prints it; then run `BLOCK_COMMANDS=<dir>/cmds.jsonl go -C <root> test -count=1 -overlay <dir>/overlay.json -run TestZZBlockCommands -v ./cmd/ele > <dir>/commands.log 2>&1`. Check that `<dir>/commands.log` holds a `work=` line for every row, in the rows' order, since `no tests to run` means the overlay missed, and that `git status --porcelain cmd/ele` lists nothing new. Every verdict is on the command as printed: a cut command or a heredoc can read as work where the whole command was not, and lines joined into one can hide a second command, so read as not work where it was
6. **Sort.** Real or false, with its cause. A false block's cause is words claiming nothing, one of Claim's causes but a done claim and a printed commit; another session's or outside files kept because a read counted as work, because the turn's only edits were Bash or a subagent's, or because the gate lost the turn's start; or another cause, named. A block after a checkpoint is sorted the same way: the turn writing a path after its record leaves it real. A cause resting on a Bash verdict of work for a cut command or a heredoc, on a verdict of not work, on a call whose owner stays open, or on a turn start the skill cannot see, reads "cause not certain"

```go
package main

import (
	"bufio"
	"encoding/json"
	"os"
	"testing"
)

func TestZZBlockCommands(t *testing.T) {
	file, err := os.Open(os.Getenv("BLOCK_COMMANDS"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(nil, 1<<24)
	for scanner.Scan() {
		var row struct{ Block, Command string }
		if err := json.Unmarshal(scanner.Bytes(), &row); err != nil {
			t.Fatal(err)
		}
		t.Logf("%s\twork=%v\t%.100q", row.Block, commandIsWork(row.Command), row.Command)
	}
}
```

Done when every gate block in the window has Claim's cause, every unchecked one is also real or false with its cause, and `git status` lists no test file.

## Figures

Each figure is a count with its denominator, taken with `jq` or read from the text output:

- **Checkpoint-gate blocks**, those with `.attributes.changed`: how many, how many were `checkpointed`, and of those not, how many `disputed`; then a row per block of local day, project, Claim's cause, whether it was checkpointed and, for an unchecked one, the whole-turn sort, with the counts per cause, checkpointed against not, and the counts real and false by cause. Quote each block's line the gate fired on and the first 200 characters of each unchecked block's `reply`, with its project and date: the reply is the session's first answer to the gate, before the next prompt
- **Replies**: main-thread `reply` events per local day beside the gate blocks per local day, each day read from the event's UTC timestamp with `.timestamp | sub("\\.[0-9]+Z$"; "Z") | fromdate | localtime | strftime("%F")`, since the gate moves the count only by its own blocks' answers
- **Notes-ask blocks**, those with `.attributes.noted` present: how many, and by `.attributes.work` (`edits`, `bash`, `question`, `none`), how many were followed by a note before the next prompt (`noted`), only after the user's reply (`notedOnReply` alone), or neither
- **Other blocks**, with neither attribute: how many, each with its `reason`'s first 80 characters
- **Blocks by version**: each kind's counts, and the gate blocks' counts per Claim cause, split by `.attributes.eleVersion`, so a change that shipped mid-window shows as a shift between builds. A build carries claim-rules when it is a release `git for-each-ref --contains b5042a7 --format='%(refname:short)' refs/tags` lists, or a pseudo-version whose trailing commit `git merge-base --is-ancestor b5042a7 <commit>` exits 0 for; a `+dirty` or `devel` build, or one with no `eleVersion`, is counted apart
- **Cleared**: the lines `<dir>/cleared.txt` lists, counted per cause, each quoted with its project and date for a reader to judge whether it claims the turn's work done: a real claim there is one the rules let through; or that none was logged, with why
- **Replay**: how many Stops; how many `asked`, the hook's recorded ask, and `asks`, the ask the hook as built would make now; the Stops where the two differ, both ways, with their project and timestamp, split by `stop`, since a `placed` Stop, inferred where the transcript records none, is approximate and a `recorded` one is not; and the counts of `whyNot` and of `trigger`
- **Checkpoints**: the stats' first line (checkpoints and reviews since the first day), its Mode and Scope lines, and each source in Who found what with at least 5 verdicts and a refuted share of a third or more
- **Flags**: how many good and how many bad in the window, by owner and project, each bad one quoted with its session and time; or that Flags went unread or read block projects only, with why
- **Mining**: in each analysis, the age in days of the oldest unit listed, or at least the watermark's age where the error output printed one, or current where it listed nothing and printed none; the units listed, held and behind the watermark; and the report's headline figures

Done when each source that returned output has its figures.

## Findings

A finding is a pattern in ele's behaviour worth a plan, with figures as its evidence. A figure where nothing is wrong is reported, but it is not a finding. Look for:

- A gate block whose done claim the checkout's markers clear, one enough, since the rules now let that claim through: say which marker clears it, with its project, date and line
- A cleared line that claims the turn's work done, one enough, since nothing else records a claim the gate let through: say which rule cleared it, with its project, date and quote
- False gate blocks, by cause, one block enough, since a gate fault seen once in a window is how a new one shows: say what the gate mistook, with each block's project, date and quote
- Notes asks followed by no note, by work kind: a large share of asks after `bash` or `question` work with no note following means the ask fires where nothing was worth keeping
- Replay divergence: Stops where the hook as built decides differently from the recorded one, either a fix that landed since or a regression. The replayed build is `ele version`'s; the recorded Stop's build shows only where a block at that Stop carries `eleVersion`, so name it there and say it is unknown elsewhere
- A checkpoint source refuted a third of the time or more: a reviewer or gate step producing noise
- A bad flag on a moment where ele's hook, skill or command acted, one enough, since the user judged it worth marking: say what ele did there, read with `ele show <session> --at <time>`. A bad flag on the model's own work is set aside with that reason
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

1. The `ele version` output, and the window's first day through the day before its end day
2. Each source's figures, or for one that failed or returned nothing, its command and error output
3. The candidates written, each with its id and words; those declined; and any `ele remember` refused, with the id of the live note it named
4. The findings skipped, each with what held it
5. The mining age, with `/ele:mine` named when it is past 30 days

Done when the report is shown.
