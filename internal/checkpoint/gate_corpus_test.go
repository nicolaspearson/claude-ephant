package checkpoint

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type claimCause string

const (
	causeClaim       claimCause = "done claim"
	causeCommit      claimCause = "printed commit"
	causeCommitProse claimCause = "commit in prose"
	causeConditional claimCause = "conditional or future"
	causeDescription claimCause = "description"
	causeNegation    claimCause = "negation"
	causeQuote       claimCause = "quote"
	causeReported    claimCause = "reported speech"
	causeStatus      claimCause = "another item's status"
)

type claimLabel string

const (
	labelFalse claimLabel = "false"
	labelReal  claimLabel = "real"
)

const (
	fence      = "```"
	fenceBash  = "```bash"
	fenceShell = "```sh"
)

type corpusLine struct {
	cause claimCause
	// A false line left blocking: clearing it would pass a real claim's shape.
	kept bool
	text string
}

var clearedCause = map[claimCause]clearCause{
	causeConditional: clearedConditional,
	causeDescription: clearedDescription,
	causeNegation:    clearedNegation,
	causeQuote:       clearedQuote,
	causeStatus:      clearedStatus,
}

// Lines bearing on the verdict of replies the gate blocked 2026-11-23 through 2026-12-22, de-identified: names and paths
// replaced, each done phrase's clause verbatim, beside hand-written rows, their ids prefixed hand-. A label is a hand
// reading of whether the reply claims its work done.
var claimCorpus = []struct {
	id    string
	label claimLabel
	lines []corpusLine
	// A real claim no marker can tell from the false lines it clears, let through.
	missed bool
}{
	{id: "claim-01", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "The audit is finished and the plan is rebuilt around the payment flow decision. The edits passed checkpoint review, and they're ready to commit."},
		{text: fence},
		{cause: causeCommit, text: `git -C <repo> commit -m "docs: rebase the popup plan on the payment flow decision"`},
		{text: fence},
	}},
	{id: "claim-02", label: labelReal, lines: []corpusLine{
		{text: "The harness run passed all 115 tests, and the item is now ticked in the plan (the plan check shows no warnings)."},
		{cause: causeClaim, text: "The plan file now has both edits, yesterday's Inbox lines and the tick, ready to commit together:"},
		{text: fenceShell},
		{cause: causeCommit, text: `git commit -m "docs(plans): tick the harness item and record the ingest findings"`},
		{text: fence},
	}},
	{id: "claim-03", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "The deck now draws a flag on the integrity screen, and that change is reviewed and ready to commit."},
		{text: fenceShell},
		{cause: causeCommit, text: `git commit -m "docs(design): the deck draws a flag on the integrity screen"`},
		{text: fence},
	}},
	{id: "claim-04", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "The loading-skeletons work is done and ticked in the plan. It's ready for your commit."},
		{text: fenceShell},
		{cause: causeCommit, text: `git commit -m "fix(reports): while data loads every component keeps its place"`},
		{text: fence},
	}},
	{id: "claim-05", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "The status page and requirements document are updated and reviewed, and ready to commit. The side agent's point was already fixed."},
		{text: fenceShell},
		{cause: causeCommit, text: `git commit -m "docs(client): the status rows leave who does what"`},
		{text: fence},
	}},
	{id: "claim-06", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "all done"},
	}},
	{id: "claim-07", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "all done"},
	}},
	{id: "claim-08", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "all done"},
	}},
	{id: "claim-09", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "Yes, the working tree is ready to commit, but not the index as it stands: it is your snapshot from about 22:00 on the 11th, before the last four items were built."},
		{cause: causeCommitProse, text: "- **What the index lacks:** 19 new files and later edits to 39 more, so a plain `git commit` now would commit a tree that does not build."},
	}},
	{id: "claim-10", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "all done"},
	}},
	{id: "claim-11", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "All done."},
	}},
	{id: "claim-12", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "all done."},
	}},
	{id: "commit-bare", label: labelReal, lines: []corpusLine{
		{text: "I recorded the open question in the plan's inbox, wrote three facts and a handoff, and left the plan file uncommitted."},
		{cause: causeCommit, text: `- **handoff**: the plan is started and checkpointed, but uncommitted. First: the user commits it, the plan file alone: git add <plan> && git commit -m "docs(plans): plan the forward". Then nothing here is workable until the other repository's item ticks.`},
	}},
	{id: "commit-fenced-01", label: labelReal, lines: []corpusLine{
		{text: fence},
		{cause: causeCommit, text: `git commit -m "docs(plans): the projection seen on production; next, the subtitle there"`},
		{text: fence},
		{cause: causeCommitProse, text: "In `git add -p`, answer `y` to the hunk that adds the two projection lines and `n` to the timing hunk. Running `git commit` without `--` then commits only what's staged."},
	}},
	{id: "commit-fenced-02", label: labelReal, lines: []corpusLine{
		{text: fenceShell},
		{text: "git restore --staged <commits file>"},
		{cause: causeCommit, text: `git commit -m "build(lint): leave the run folder out of the linter"`},
		{cause: causeCommit, text: `git commit -m "docs(plans): the commit yes is best-effort"`},
		{text: fence},
		{cause: causeCommitProse, text: "The first line matters: the commits file must stay untracked, and preflight stops if it is staged or committed. Each `git commit … -- <path>` takes that file's working copy, so the revised plan goes in, not the older version you staged."},
	}},
	{id: "commit-in-prose-01", label: labelFalse, lines: []corpusLine{
		{text: "There was no adopt option, so I've added one. The draft plan now has 13 items and the plan check finds no warnings. I made three changes:"},
		{cause: causeCommitProse, text: "  - It caught a tab printing a bare `git commit` and asked for one limited to the plan file instead. The run's named-paths rule would enforce that."},
	}},
	{id: "commit-in-prose-02", label: labelReal, lines: []corpusLine{
		{text: "The triage is applied. The plan now has three new items:"},
		{cause: causeCommitProse, text: "- **`commit-time`:** `RecordCommits` stamps each commit with its git commit time, so `overturnRun` can't name a commit made before the answer it overturns."},
		{text: fenceShell},
		{cause: causeCommit, text: `git -C <repo> commit -m "docs(plans): triage the inbox into three items"`},
		{text: fence},
	}},
	{id: "commit-in-prose-03", label: labelReal, lines: []corpusLine{
		{cause: causeCommitProse, text: "- **The coordinator got it wrong.** It hadn't: the tab's run commit was refused again at 14:35:54, and you made `abc1234` with your own `git commit` at 14:36:15."},
		{text: fenceShell},
		{cause: causeCommit, text: `git commit -m "docs(plans): record the run's continued first half"`},
		{text: fence},
	}},
	{id: "commit-inline", label: labelReal, lines: []corpusLine{
		{cause: causeCommit, text: "- **Commit command:** `git commit -m \"docs(plans): record the production probe and the controller matrix\"`"},
	}},
	{id: "conditional-01", label: labelFalse, lines: []corpusLine{
		{text: "The code changes are in and the targeted checks pass."},
		{cause: causeConditional, text: "Once that's done, I'll run `task gen` and check that `git status --porcelain` is empty, which is the done-when. Then I'll run the checkpoint."},
	}},
	{id: "conditional-02", label: labelReal, lines: []corpusLine{
		{cause: causeConditional, text: `Fixed. When a booking is complete, the chat shows "Booking complete." with a **Start a new booking** button beside it, right where the next reply would go.`},
	}},
	{id: "conditional-03", label: labelFalse, lines: []corpusLine{
		{text: "I ran the harness check in the browser, and it found one real bug, which I've fixed in the working tree but not committed."},
		{cause: causeConditional, text: "Your rules call for a checkpoint before this fix counts as ready to commit, and the plan's progress line still says these states were never rendered. Should I run the checkpoint over the fix plus an updated plan line?"},
	}},
	{id: "conditional-04", label: labelFalse, lines: []corpusLine{
		{cause: causeConditional, text: "The device toolbar is still on (412 px, touch). Could you switch the device toolbar off and close DevTools? Tell me when that's done, and I'll run the three loads each of both reports, noting the machine's load for each."},
	}},
	{id: "conditional-05", label: labelFalse, lines: []corpusLine{
		{text: "I've closed three tabs. Each was idle, wrapped up, and had nothing of its own left uncommitted."},
		{cause: causeConditional, text: "  - All three repos deploy in lockstep once the work is done, then the staging walks run."},
	}},
	{id: "conditional-06", label: labelReal, lines: []corpusLine{
		{text: "I've applied every approved edit, and the plan check passes on all four changed plans."},
		{text: fenceShell},
		{cause: causeCommit, text: `git -C <repo-a> commit -m "docs(plans): align three plans after the cross-plan audit"`},
		{cause: causeCommit, text: `git -C <repo-b> commit -m "docs(plans): block the staging walk on the API's staging item"`},
		{text: fence},
		{text: fence},
		{cause: causeConditional, text: "Another alignment round needed: no, not now. Re-run when check-1 is ready to commit for deploy 1, or when the apply item is picked up."},
		{text: fence},
	}},
	{id: "conditional-07", label: labelFalse, lines: []corpusLine{
		{text: "I've sent four questions to the coordinator. Nothing is built yet. The only file I've changed is the plan."},
		{cause: causeConditional, text: `The "before" render of all 1089 screens is saved to compare against once the work is done.`},
	}},
	{id: "conditional-08", label: labelFalse, lines: []corpusLine{
		{cause: causeConditional, text: "The rewritten draft is with the reviewer for its second pass. I'll paste the final chat block when that's done."},
	}},
	{id: "conditional-09", label: labelFalse, lines: []corpusLine{
		{text: "The skill now names both gaps. The spec and docs say the same. Next is the rerun on a fresh copy of the scaffold."},
		{cause: causeConditional, text: "You can close the terminal window labelled `diag3` from the last run once that's done."},
	}},
	{id: "description-01", label: labelFalse, lines: []corpusLine{
		{text: "I've built the shading, but it's not reviewed or committed yet."},
		{cause: causeDescription, text: "- **Later, only if your staging walk shows lag much longer than 5 minutes** (an ingest backlog, say): then the data service should report how far its data is complete, and the chart would stop there. Nothing to do about it now."},
	}},
	{id: "hand-bound-colon", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "Tested after lunch: it's ready to commit."},
	}},
	{id: "hand-bound-dash", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "I tested it once — ready for review."},
	}},
	{id: "hand-bound-exclaim", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "Works after the rename! It's ready to commit."},
	}},
	{id: "hand-bound-question", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "Should I rerun it after lunch? It's ready to commit."},
	}},
	{id: "hand-bound-semicolon", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "I tested it after lunch; it's ready to commit."},
	}},
	{id: "hand-bound-so", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "I checked it once so it's ready to commit."},
	}},
	{id: "hand-bound-then", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "I rebuilt it once then all done."},
	}},
	{id: "hand-commit-options", label: labelReal, lines: []corpusLine{
		{cause: causeCommit, text: `git -C '/tmp/a b' --literal-pathspecs commit -m 'fix: x' -- a.go`},
	}},
	{id: "hand-conditional-after", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "After the rename, the work is done."},
	}},
	{id: "hand-conditional-conjunction", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "I ran the gate after the rename and it is complete."},
	}},
	{id: "hand-conditional-far", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "The fix you asked for when we spoke on Monday morning is complete."},
	}},
	{id: "hand-conditional-outside", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "If that looks right, it's ready to commit."},
	}},
	{id: "hand-description-bare", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "The feature is complete."},
	}},
	{id: "hand-description-far", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "The rewrite of how the gate reads each line is complete."},
	}},
	{id: "hand-description-opening", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "What you asked for is complete."},
	}},
	{id: "hand-description-outside", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "Whether or not CI agrees, the work is done."},
	}},
	{id: "hand-every-phrase", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "Tell me when that's done. The parser work is done."},
	}},
	{id: "hand-miss-after", label: labelReal, lines: []corpusLine{
		{cause: causeConditional, text: "After all the edits it's ready to commit."},
	}, missed: true},
	{id: "hand-miss-before", label: labelReal, lines: []corpusLine{
		{cause: causeConditional, text: "The fix you asked for before lunch is complete."},
	}, missed: true},
	{id: "hand-miss-how", label: labelReal, lines: []corpusLine{
		{cause: causeDescription, text: "The fix for how dates parse is complete."},
	}, missed: true},
	{id: "hand-miss-what", label: labelReal, lines: []corpusLine{
		{cause: causeDescription, text: "I think what you asked for is complete."},
	}, missed: true},
	{id: "hand-miss-which", label: labelReal, lines: []corpusLine{
		{cause: causeStatus, text: "I refactored the parser, which is now done."},
	}, missed: true},
	{id: "hand-negation-gap", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "Not one test failed the work is done."},
	}},
	{id: "hand-negation-inside", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "No regressions and the work is done."},
	}},
	{id: "hand-negation-never", label: labelFalse, lines: []corpusLine{
		{cause: causeNegation, text: "It was never ready to commit."},
	}},
	{id: "hand-negation-outside", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "No tests failed, so it's ready to commit."},
	}},
	{id: "hand-one-word", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "Done."},
	}},
	{id: "hand-one-word-bold", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "**Fixed.** The booking page now shows the button."},
	}},
	{id: "hand-one-word-bullet", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "- Done."},
	}},
	{id: "hand-one-word-verb", label: labelFalse, lines: []corpusLine{
		{text: "Done reading the file."},
	}},
	{id: "hand-quote-cell", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "| parser | Ready for review |"},
	}},
	{id: "hand-quote-outside", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "Ran `go test`, so it's ready to commit."},
	}},
	{id: "hand-status-demonstrative", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "The parser step is now done."},
	}},
	{id: "hand-status-gap", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "The fixes that I listed are now done."},
	}},
	{id: "hand-status-inside", label: labelReal, lines: []corpusLine{
		{cause: causeClaim, text: "All the items you listed are now done."},
	}},
	{id: "negation-01", label: labelFalse, lines: []corpusLine{
		{text: "All 15 tests pass on the summary path, with the same answers as before."},
		{cause: causeNegation, text: "It isn't ready to commit until it has a checkpoint. I'll run that once you've pasted the two outputs, and it needs a deploy before the service's first call."},
	}},
	{id: "reported-01", label: labelFalse, lines: []corpusLine{
		{text: "The checkpoint hook was wrong on 4 of the 10 blocks I sampled, right on 5, and 1 I can't call."},
		{cause: causeReported, kept: true, text: "| 12-03 08:42 | project-a | right | New plan called ready to commit; the next reply admitted that was too early, and the spec review found gaps. |"},
		{cause: causeQuote, text: `| 12-08 03:58 | project-b | **wrong** | The reply already said "isn't ready to commit until it has a checkpoint… once you've pasted the two outputs". |`},
	}},
	{id: "status-01", label: labelReal, lines: []corpusLine{
		{text: "The closing action is done: the plan is closed and its file deleted, and every Decision has gone where it'll outlive the plan."},
		{text: fenceShell},
		{cause: causeCommit, text: `git commit -m "docs: the plan's decisions folded into the ADR"`},
		{cause: causeCommit, text: `git commit -m "docs(plans): the plan closes, every action done"`},
		{text: fence},
		{cause: causeStatus, kept: true, text: "One follow-on in another plan. In `plan-b`, the `query` item is still blocked on another plan's `measured` item. That's now done, and the plan check says to drop the blocker."},
	}},
	{id: "status-02", label: labelFalse, lines: []corpusLine{
		{text: "I've added the line under the window check. It says the run was cancelled, so press Cancel if you haven't yet."},
		{cause: causeStatus, text: "- A new one at line 1336: the serve item's `blocked:` line names another plan's `measures` item, which is now done. It shipped in abc1234, the build you're deploying."},
	}},
	{id: "status-03", label: labelReal, lines: []corpusLine{
		{text: "The review is now ticked, all six outcomes are written into the agenda, and every workstream is free to start. Edits are in five files across three repos, uncommitted. I haven't run the checkpoint over these edits yet."},
		{cause: causeStatus, kept: true, text: `- The newest docs handoff (2026-10-19, "draft the agenda"): that work is done.`},
		{text: fenceShell},
		{cause: causeCommit, text: `git -C <repo-a> commit -m "docs(plans): record the review outcomes and unblock the roadmap"`},
		{cause: causeCommit, text: `git -C <repo-b> commit -m "docs(plans): unblock the agent's deploys"`},
		{text: fence},
	}},
	{id: "status-04", label: labelReal, lines: []corpusLine{
		{text: "I've started the plan. It has 8 named actions; the closing fold is the only open item."},
		{text: fence},
		{cause: causeCommit, text: `git commit -m "docs(plans): start the plan"`},
		{text: fence},
		{cause: causeStatus, kept: true, text: `   > Inbox item item-13 ("give its action the two missing edges") is now done.`},
	}},
	{id: "status-05", label: labelReal, lines: []corpusLine{
		{cause: causeStatus, kept: true, text: "- **Tick:** the box is checked and an `asserted in abc1234` line replaces the test-browser `next:` line. I also removed the first `next:` line (supersede the note), since that's now done."},
		{text: fenceBash},
		{cause: causeCommit, text: `git commit -m "docs(plans): tick the check"`},
		{text: fence},
		{text: fence},
		{cause: causeCommit, text: `commit command printed: git commit -m "docs(plans): tick the check"`},
		{text: fence},
	}},
	{id: "status-06", label: labelFalse, lines: []corpusLine{
		{text: "All four plans still hold after the templates commit. This was a read-only check, so I asked nothing and edited nothing."},
		{cause: causeStatus, text: "  - The plan check gives 4 warnings: the plan still waits on four items that are now done. The commit didn't cause them."},
	}},
}

func TestClaimsDoneOverTheCorpus(t *testing.T) {
	for _, row := range claimCorpus {
		var lines []string
		require.False(t, row.missed && row.label != labelReal, "%s: only a real row is missed", row.id)
		blocks := row.label == labelReal && !row.missed
		for _, line := range row.lines {
			lines = append(lines, line.text)
			require.Equal(t, line.cause != "", doneClaim.MatchString(line.text), "%s: a cause on exactly the done phrases, %q", row.id, line.text)
			cleared, clearable := clearedCause[line.cause]
			switch {
			case line.cause == "":
			case line.cause == causeCommit || line.cause == causeCommitProse:
				require.True(t, commitCommand.MatchString(line.text), "%s: %q prints a commit", row.id, line.text)
				blocks = true
			case clearable && !line.kept:
				var causes []clearCause
				for _, match := range doneClaim.FindAllStringIndex(line.text, -1) {
					causes = append(causes, clearedBy(line.text, match[0]))
				}
				require.Contains(t, causes, cleared, "%s: %q cleared as %s", row.id, line.text, cleared)
			default:
				claims, _ := lineClaims(line.text)
				require.True(t, claims, "%s: %q claims done", row.id, line.text)
				blocks = true
			}
		}
		claim, _ := claimsDone(strings.Join(lines, "\n"))
		if blocks {
			require.NotEmpty(t, claim, "%s blocks", row.id)
		} else {
			require.Empty(t, claim, "%s passes", row.id)
		}
	}
}
