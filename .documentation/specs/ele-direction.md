---
kind: spec
created: 2026-12-28
---

# ele's direction: bookkeeping the binary owns, review where it buys safety, ready for other harnesses

## Why

Plan bookkeeping and the review of it take more of a session than the outcomes they track. As of 2026-12-27:

- **Pickup sessions:** a plan item's cycle took a median 28.7 minutes of agent time. Actual work was 34% of it, the checkpoint's re-review 23% and its first review 20%.
- **Commits:** 40% of non-merge commits in the repositories super-agent runs touch changed only plan files.
- **Alignment:** runs opened 1,133 alignment tabs against 306 item tabs, and 92% of their verdicts were holds.
- **Questions:** 95% of 983 answered questions took the recommended option.

The fix is one principle. The binary owns state and decides what is mechanical. The model judges. The user consents once per unit of work.

The same principle readies ele for other harnesses, omp now and Codex later, and for other model families such as GPT, without a rewrite. Today ele's internal transcript format is Claude Code's undocumented JSONL line, and state machines written as skill prose work only as well as one model follows them.

## Requirements

- R1: cut the effort and time after writing a progress line or ticking an action
  - done when a live pickup's checkpoint drafts the tick before its first review, asks no tick, progress, reword or blocker-removal question but lists each in its final report or commit question with a veto, writes every status line through an `ele plan` subcommand, and raises no style finding on a plan file; and `ele plan tick` writes the tick line from the spec reviewer's recorded verdict and the commit, the model drafting only the claim
  - plans: claude-ephant/plan-status
- R2: review where it buys safety, not the fixer's own wording
  - done when a live checkpoint whose fixes are all wording-only skips the re-review with its reason logged under a new log rule version, and reports its nits unfixed. A live checkpoint with a code fix still runs the re-review. A test of the fix classifier, seen red, places a docs-only wording fix as wording, and a fix to code, skill text, a machine-read plan or spec line, or both kinds together as behaviour
  - plans: claude-ephant/rereview-scope
- R3: super-agent spends its sessions on outcomes, not on re-reading plans
  - done when a live run records holds without opening a tab for a commit that touches nothing a tied plan cites, opens alignment only at boundaries, and `ele run wait` prints each event's next `ele run` command and message for the user; the replay of the recorded verdicts has its hit rate, and how many of the 184 misaligned verdicts the rule would have held, written in the plan, and the user ruled on building the pre-filter with both in hand
  - plans: claude-ephant/run-dispatch
- R4: complexity and features that do not earn their keep go
  - done when:
    - `ele mine`, `ele ticket claims` and `/ele:checkpoint-stats` are gone;
    - `/ele:ticket-audit` and `/ele:pr` are gone, plan-audit audits a tracker, and write-report drafts a pull request body;
    - an `ele` from the handshake's release or later, older than the plugin's minimum, prints one upgrade line from a hook;
    - an ele subagent launched in auto mode is accepted on its first try, or the cause is shown to be Claude Code's and the user has ruled on it
  - plans: claude-ephant/trim
- R5: support other harnesses, such as omp, and other models, such as GPT, in future iterations
  - done when:
    - a test fails a harness branch or `CLAUDE_*` read in `cmd/ele` outside the harness descriptor;
    - the ele hook protocol v1 and the ele transcript event format are documented, each with Claude Code and omp readers;
    - the question tool has a text fallback;
    - with a harness descriptor whose Stop continuation or live-transcript flag is off, ele runs memory only and says so once in the start block
  - plans: claude-ephant/harness-contracts
- R6: skills any capable model can follow
  - done when the skill lint fails a skill folder over its word budget and `plugin/reference/` over its cap, the style rule is in the agent-writing reference, and each skill folder passes the lint at its budget, with the style rule's four points checked once over every skill by the plan's review
  - plans: claude-ephant/skill-budget
- R7: the optimisation is shown, not assumed
  - done when the method in `.documentation/research/ele-direction.md`, its phase markers restated for the new flow before the re-run and a skipped re-review counted as zero, re-run on at least 24 item cycles from sessions on a release carrying R1, R2 and R3, reports the cycle's median agent time and each phase's median beside the baseline's in the plan, with alignment tabs per item tab and the plan-only share of commits beside 1,133 to 306 and 40%; a figure not lower goes to the user, who rules keep, revert or follow-up; and one read of `docs/`, `README.md`, `CONTRIBUTING.md`, `.documentation/specs/` and `plugin/reference/` against that release finds no page still describing behaviour R1 to R3 replaced, the pages read and fixed listed in the plan
  - plans: claude-ephant/plan-status

## Decisions

- D1: plan status lines (tick, progress, inbox entry, blocker) are written only by `ele plan tick|progress|inbox|block`, in a fixed format `ele plan check` validates; their format and spelling stay out of model review, while the spec lens still judges what a tick claims (D2, D5). Intent (Requirements, Decisions, done-whens) stays reviewed prose in the plan file. Reason: status stays diffable in git and visible to teammates, and the binary owns the mechanical part
  - rejected: status in ele's store with the plan holding intent only, because status would leave git, teammates and other machines
  - rejected: design.md Plans' "The binary parses and reports; every judgement is in the skill", because a status line's spelling is not a judgement
- D2: claim first. The tick line is drafted before checkpoint §4, so the spec reviewer judges code and claim together, and a written tick no longer counts as a fix checkpoint §8 must re-review. The binary generating the tick from recorded verdicts follows once D1's subcommands exist. Reason: the checkpoint §8 second check of tick lines found 1 defect in 35 checkpoints from 2026-12-23 to 2026-12-27, and a reviewer other than the author still judges the claim
  - rejected: keeping the tick as a checkpoint §8 fix, as design.md's checkpoint Plans bullet and checkpoint-and-ticket-audit.md's Plans bullets have it, because the second read restates a verdict already given
- D3: in a checkpoint and in `/ele:plan` pickup's premise check, ticks, progress lines, rewords and blocker removals are applied and listed in the final report or commit question, with a veto, not asked one by one; `/ele:wrap`'s questions are unchanged, since there the user chooses what to keep before `/clear`. Inbox items and an added blocker keep their question. Reason: 128 of 128 tick, reword and blocker-removal questions took the recommendation in the 30 days to 2026-12-27, a progress line is dated and corrected by the next one, while inbox items were changed 5 of 58 times, and the user's global rule that deferred work is asked before it is written stays as written
  - rejected: design.md Pickup's "Pickup asks each approval as its own question" and the checkpoint's "written on approval", because the veto keeps the user's say at a fraction of the waiting
  - rejected: applying inbox items too, because it would need the user's global deferring rule changed
  - When plan-status's D3 item lands, the user rewords omp-support's Requirement 3 with omp-support/plan-todos where they rest on a question D3 removes; `/ele:spec plans` proposes a `blocked:` line on each naming that item, written on the user's approval. rex-mode/rex-ask-checkpoint, whose done-when showed a tick as a picker, is out of scope and needs no reword
- D4: checkpoint §8 runs only when a fix changes behaviour, a recorded spec verdict fails, there is a held tick that no `ele plan` subcommand recorded, or a file outside git changed, and then covers every fix: code, tests and skill text are behaviour, since skill text is behaviour in this repository. Nits are reported, not fixed inside the loop. The binary classifies a fix from the paths its fixes diff touches: wording-only when every path is Markdown under `docs/` or `.documentation/`, or `README.md` or `CONTRIBUTING.md`; anything else, skill, agent and reference text, `CLAUDE.md` and `AGENTS.md` included, is behaviour, as is a fix touching both kinds. In a plan or spec, a fix is behaviour when it changes one of these fields as `ele plan check` and `ele spec check` parse them, compared before and after the fix: front matter, a checkbox's state, an item's kebab name, a `###` group heading, a `blocked:` or `after:` line, a `## Plans` entry, an id, a `plans:`, `deny:` or `blocks:` line, or a Lockstep member. Text fields, an item's title and body, a requirement's, decision's or question's words, and the paths and identifiers a plan cites, are wording. A line written by `ele plan tick|progress|inbox|block` is no fix for the classifier, since the binary records each write it makes. The classifier is proved by a test seen red on each case, not by a seeded eval. Reason: 87% of re-review findings, 860 of 992, were about the fixer's own edits, and 490 of those were prose nits or quality notes, while the 81 bug defects a month found at re-review are kept
  - rejected: checkpoint-cost's ruling of 2026-12-16 against thinning review, because it weighed thinning by diff size, not by kind of fix
  - rejected: a seeded eval comparing the old and new rules, because with a path classifier both rules re-review every fix outside the docs alike, so the eval could differ only on where its seeds sit
  - rejected: edit-time-checks' Out of scope wait on the checkpoint's fix-loop lines, because D4 sends wording fixes nowhere, not to the edit checks (D18)
- D5: plan files get no prose style review in a checkpoint. They keep `ele plan check`, the docs lint and the spec lens on whether their claims hold. Reason: a plan is deleted at close, so wording polish buys nothing lasting
  - rejected: no model review of plans at all, because tick-line overclaims came through the spec lens
  - rejected: design.md's "A plan change keeps the checkpoint's reviewers as small or full mode sets them", because the reviewer set stays and only the style lens goes
- D6: `ele run align` records holds without a session when a commit touches nothing the plan cites: paths, `blocked:` targets, identifiers. Alignment runs only at boundaries: when an item other plans wait on is ticked, once per batch, or when `ele run done` is tried. The pre-filter is built only once a replay of the 2,189 recorded verdicts has measured its hit rate and how many of the 184 misaligned it would have held, and the user has ruled on building it. Reason: 92% of verdicts were holds, and fixing misalignments fed more plan commits
  - rejected: the super-agent spec's Alignment rule, "Nothing narrower is safe to derive", and that only a read-only session records a verdict, because the verdicts show most passes were derivable
  - rejected: dropping alignment tabs, because drift between plans would go unseen until pickup
- D7: super-agent's Judge dispatch moves into the binary. `ele run wait` prints each event's next `ele run` command and the message for the user, and the auto-pilot eligibility rule becomes tested code. The skill keeps only judgement calls. Reason: the run family's fix rate was 41% (30 of 73 commits) as of 2026-12-27, the Judge is about 2,210 words loaded on every coordinator wake, and dispatch in the binary is a prerequisite for a coordinator that is not Claude
  - rejected: keeping the prose Judge, because its drift shows in that fix rate
- D8: the cuts and merges:
  - Cut `/ele:mine` with `ele mine` and `internal/mining`.
  - Cut `ele ticket claims` with `/ele:ticket-claims`.
  - Cut the `/ele:checkpoint-stats` slash command; `ele checkpoint stats` stays.
  - Plan candidates that only re-measure ele become self-audit runs on demand. The user gives each its disposition through `/ele:plan-audit candidates`; no plan item carries this.
  - Merge ticket-audit into plan-audit, as one audit engine over plans or a tracker.
  - Merge pr into write-report as a format; its draft-only rule stays.

  Reason, as of 2026-12-27: mine last ran 2026-10-17; ticket claims had no calls in 60 days; `/ele:checkpoint-stats` was typed 3 times; ticket-audit ran 12 times ever while plan-audit loads all of it; pr shares write-report's skeleton, reviewer and voice
  - rejected: keeping mine, because the checkpoint log has covered what it back-filled since 2026-10-15
- D9: ele-owned contracts before more harnesses, in this order:
  1. A harness descriptor with capability flags, replacing the harness branch sites in `cmd/ele` and the direct `CLAUDE_*` reads.
  2. A documented ele hook protocol, with Claude Code's shape as v1.
  3. An ele transcript event format, building on `transcript.Entry`.
  4. A text fallback for the question tool.

  A Codex adapter waits until a GPT need is real, and super-agent stays Claude Code and Rex only. Under a harness whose Stop hook cannot continue the turn, or whose transcript ele cannot read live, ele is memory only (notes, recall, the start block and the skills), and it says once at session start that the gates are off. Reason: every adapter today squeezes into Claude Code's undocumented line shape, so a change on Claude Code's side breaks every harness at once
  - rejected: parity across harnesses now, because Codex's transcript format and ask tool are unconfirmed
  - rejected: refusing to install where the gates cannot run, because most of ele's value outside this repository is memory
- D10: the skill lint caps each skill's total words, with budgets set from each skill's size after the deterministic steps move into the binary (D1, D3, D7), then held. All skill text follows one style rule: one rule per concern, scope stated, no contradictions, no shouted emphasis. Reason: only SKILL.md is capped today, at 500 lines, and super-agent grew to 6.3k words and checkpoint to 12.7k under that cap; both vendors' prompting guides say current models follow instructions literally and that contradictions and emphasis hurt
  - rejected: moving the steps with no budget, because size creeps back under a line cap alone
- D11: an `ele` older than the plugin is caught by a version handshake. Each hook command passes the minimum version in an environment variable an older binary ignores, and a binary below it prints one upgrade line instead of usage text and exit 2. Reason: `internal/hookversion` only records versions; an unknown flag or subcommand makes an older `ele` exit 2, while an unknown environment variable does not
  - rejected: an `engines.claude-code` floor or a `version` in the plugin manifest, because `engines` is honoured only from Claude Code 2.1.323, above the stated 2.1.295 minimum, and the catalog declares no version for omp's upgrade path
  - rejected: shipping `ele` in the plugin's `bin/`, because `bin/` is Claude Code's alone while a binary on `PATH` serves every harness
- D12: items that change the checkpoint's flow carry `after: 2027-01-07`. Reason: checkpoint-cost/cost-after reads re-review rounds until 2027-01-06, and edit-time-checks/edit-trial-result reads them until 2027-01-01
  - rejected: landing them now and naming them in cost-after, because edit-trial-result's figures would be muddied
- D13: run-dispatch's D7 and D6 items come before super-agent/two-repo-run runs again. When this spec's plans are started, `/ele:spec plans` proposes a `blocked:` line on two-repo-run naming those run-dispatch items, written on the user's approval. The user rewords the super-agent plan's Requirement 11 and two-repo-run's done-when when D6 lands. Reason: a run before them tests a dispatch and an alignment rule about to change
  - rejected: finishing super-agent's open items first, because their tests of the prose Judge and per-commit alignment would go stale
- D14: mine is cut. The user rewords omp-support/async-results, omp-support's Requirement 2, and rex-mode/rex-narrow-skills and rex-open's naming of pr, when trim's cut and merge land; trim's cut item is ticked only once those rewords are made, since async-results cannot be ticked against a removed `ele mine`. Reason: async-results' done-when reads a mining digest, which the transcript index can stand in for
  - rejected: keeping mining until async-results closes, because 2.3k Go lines would stay for one check
- D15: harness-contracts is blocked on omp-support/harness-pick, which builds the harness descriptor with capability flags, replacing the harness branch sites in `cmd/ele` and the direct `CLAUDE_*` reads. Detection itself still comes from omp-support's nesting probe. omp's `session_stop` can continue the turn, so omp keeps the full gates. Reason: omp-support's Decision has the user approve detection after a live probe, and D9 fixes only the shape
  - rejected: moving harness-pick into harness-contracts, because it would rewrite omp-support's items and Decision
- D16: the word budget counts each skill's own folder, every Markdown file in it, and one total cap counts `plugin/reference/`. Reason: the skill lint already walks a skill's folder, and ticket-audit's cross-skill load goes with D8's merge
  - rejected: counting every file a skill loads, because the lint would have to resolve cross-skill paths
  - rejected: the folder only, because the shared reference files, 10,176 words as of 2026-12-28, would grow unseen
- D17: each item's done-when asserts behaviour at a boundary. The programme's time effect is measured once, at R7, by the method `.documentation/research/ele-direction.md` records; no new measuring command is built. Reason: D8 moves self-measurement out of plan work, and none of the outcome measures has an ele command today
  - rejected: building measuring commands (a paths field in the checkpoint log, a fix-kind field, a run statistics command), because self-measuring code is what D8 trims
- D18: a wording-only fix gets no second review unless one of D4's exceptions holds, and a new checkpoint log rule version records the skip with its reason. Reason: the edit-time checks cover only format, lint, ordering and wrap, are off by default and never run in a run tab, so they cannot take wording; the cost is about 4 prose defects a month as of 2026-12-27
  - rejected: checkpoint-and-ticket-audit.md's log version 3 rule refusing a skipped re-review once any path moved, because a wording-only fix is the case it was not written for
  - rejected: waiting for edit-time-checks/edit-trial-result and default-on edit checks, because D4 would wait weeks and grow
  - rejected: re-reviewing wording fixes to user docs only, because specs and plans carry the same wording risk as user docs
- D19: D5 applies to checkpoint review only; `/ele:plan new`'s review loop is unchanged. Reason: that loop reviews a draft's design, not its style
- D20: each item updates the spec, the `docs/` page and any `plugin/reference/` file that describe its behaviour in the same change, each command or flag checked against `ele <command> --help`, as the repository's CLAUDE.md requires; each plan under `## Plans` names its pages, which the plan's draft carries into the items that change them. Each plan's last item reads its pages, and `docs/` for any command it changes, against a release carrying it, and lists the pages read and fixed in the plan, catching a page an item missed; plan-status's read is R7's, over R1 to R3. Reason: the same-change rule holds only where an item knows which pages describe its behaviour
  - rejected: a documentation item at the end of the programme, because the docs would describe replaced behaviour for as long as D12 and harness-pick hold items back, and items would leave their own updates to it

## Plans

- claude-ephant/plan-status: R1 and R7. `ele plan tick|progress|inbox|block` with `ele plan check` reading what they write; claim-first ticks; ticks, progress lines, rewords and blocker removals applied and listed with a veto; no style review of plan files; then the binary-written tick; and last, the remeasure and the read of the docs against the release R7 names, blocked on rereview-scope and run-dispatch. Pages: `.documentation/specs/checkpoint-and-ticket-audit.md`, `.documentation/specs/design.md`, `.documentation/specs/super-agent.md`, `docs/checkpoint-and-ticket-audit.md`, `docs/commands.md`, `docs/plans.md`, `docs/super-agent.md`
  - deny: task install*; replaces the ele on PATH that every session's hooks call
  - deny: task uninstall*
  - deny: task upgrade*
  - deny: task release*
  - deny: task plugin*; installs the plugin into omp
  - deny: task eval*; real sessions on the user's account, run on the user's word only
  - deny: task dev*; runs task install first
  - deny: gh release*
  - deny: gh workflow run*
  - deny: gh pr merge*; merging the release PR drafts a release
  - deny: claude plugin*; what task eval, install:local and upgrade run
  - deny: omp plugin*; what task plugin:omp runs
  - deny: sh ./install.sh*; what task release:script runs
  - deny: brew *; what task release:brew runs
  - deny: go install github.com/nicolaspearson/claude-ephant*; what task release:go runs
  - deny: go build *.local/bin*; what task install runs, into the default install directory, matching any flags; task build writes to dist/
  - deny: rm *.local/bin/ele*; what task uninstall runs, from the default install directory, matching any flags
- claude-ephant/rereview-scope: R2. The fix classifier with its test, a re-review only when a fix is behaviour, nits reported unfixed, and the new log rule version. Pages: `.documentation/specs/checkpoint-and-ticket-audit.md`, `.documentation/specs/super-agent.md`, `README.md`, `docs/checkpoint-and-ticket-audit.md`, `docs/commands.md`, `docs/improving-ele.md`
- claude-ephant/run-dispatch: R3. `ele run wait` printing each event's next command and auto-pilot as code, boundary-only alignment, the replay of the recorded alignment verdicts and then, on the user's ruling, the pre-filter, and the super-agent spec's Alignment section rewritten. Pages: `.documentation/specs/super-agent.md`, `docs/commands.md`, `docs/plans.md`, `docs/super-agent.md`
- claude-ephant/trim: R4. The D8 cuts and merges with their docs, specs and skill-lint rows, the D11 version handshake, and the auto-mode refusal of ele subagent launches: find its cause; where it is ele's subagent-model hook, stop the launch tripping auto mode, else show it is Claude Code's and bring it to the user. Pages: `.documentation/specs/checkpoint-and-ticket-audit.md`, `.documentation/specs/checkpoint-cost.md`, `.documentation/specs/design.md`, `.documentation/specs/pr.md`, `.documentation/specs/report.md`, `.documentation/specs/review.md`, `.documentation/specs/stop-check.md`, `.documentation/specs/super-agent.md`, `CONTRIBUTING.md`, `README.md`, `docs/checkpoint-and-ticket-audit.md`, `docs/commands.md`, `docs/data-and-privacy.md`, `docs/improving-ele.md`, `docs/notes-and-recall.md`, `docs/plans.md`, `docs/pr.md`, `docs/reports.md`, `docs/review.md`, `plugin/reference/explorer.md`; and in this spec, the citations in D8, D14 and this line that the cuts leave unresolved, with an entry in cmd/ele `foreignCommands`, its reason saying D8 removed the command, for each cut command R4 still names, since R4's reword is the user's
- claude-ephant/harness-contracts: R5. Blocked on omp-support/harness-pick, which builds the harness descriptor with capability flags; on it, the ele hook protocol v1, the ele transcript event format with Claude Code and omp readers, the question-tool text fallback, and memory-only mode. Pages: `.documentation/specs/checkpoint-and-ticket-audit.md`, `.documentation/specs/design.md`, `.documentation/specs/stop-check.md`, `.documentation/specs/super-agent.md`, `README.md`, `docs/checkpoint-and-ticket-audit.md`, `docs/commands.md`, `docs/data-and-privacy.md`, `docs/notes-and-recall.md`, `docs/super-agent.md`, `plugin/reference/asking.md`, `plugin/reference/harness.md`, and a new page under `docs/` for the hook protocol and the transcript event format
- claude-ephant/skill-budget: R6. Its word budgets wait on plan-status, run-dispatch and trim. Word budgets per skill folder and a cap on `plugin/reference/` in the skill lint, and the style rule in the agent-writing reference. Pages: `CONTRIBUTING.md`, `plugin/reference/writing-for-agents.md`

## Lockstep

## Open questions
