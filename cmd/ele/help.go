package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"
)

const overview = `ele: memory across Claude Code and omp sessions.

Notes
  remember                     save a decision, fact, question, handoff, dated reminder or nudge
  context                      the project's live notes and pending handoffs, unbudgeted
  handoff list                 pending handoffs; --all adds closed and superseded
  handoff close                mark handoffs picked up or dropped
  handoff reopen               make closed handoffs pending again
  reminder list                open reminders; --all adds closed and superseded, --colour highlights them
  reminder close               mark reminders done or dropped; a nudge comes back after its interval
  reminder reopen              make closed reminders open again
  reminder snooze              look at a plan candidate again on a later date, at most 3 times
  reminder convert-candidates  date plan candidates still saved as questions; dry run unless --apply
  flag good|bad                stamp a session moment for later study, kept out of the start block
  flag list                    the project's flags, newest first
  forget                       move mistaken notes out of the index; --restore brings them back

Plans
  plan start      work through a plan file, one item or one group's batch per session
  plan show       a plan's counts, previous item, blocked items, next item and its group
  plan list       active plans; --all adds done and superseded
  plan done       close a plan once its last item is done
  plan check      a plan's warnings: blockers, dates, inbox, missing name or done-when, groups, name clashes, ele data cited, closing action
  spec check      whether a spec is ready to plan, or with --run ready to run
  spec show       a spec's requirements against the plans delivering each

Runs
  run start       start a run of a spec, or resume its live one, with this session coordinating
  run status      a run's mode, tabs, questions, actions, alignment and notes, from its ledger; --tab prints one tab's report and questions whole
  run mode        switch a run to auto-pilot, on the user's typed prompt in the coordinator, or back to manual
  run wait        block until a run has something for its coordinator, and print it
  run answer      record the answer to a tab's question, for its next prompt to deliver
  run digest      the auto-pilot answers the user has neither confirmed nor overturned
  run confirm     confirm auto-pilot answers the user has read
  run overturn    overturn an auto-pilot answer, writing its plan an inbox line
  run next        each plan's next free item and the tab that would take it, or why none opens
  run spawn       open a tab for a plan's next free item, in its checkout
  run close       close a tab whose item is reported and committed, or whose verdicts are in
  run left        record what an ended tab left uncommitted, on the user's word, so its checkout takes the next tab
  run align       open a read-only tab for each plan due an alignment pass, and a tab to edit a misaligned one
  run aligned     record whether a plan still holds after another plan's commit
  run passed      record the user's pass of a finished package, so the run goes on past it
  run queue       each checkout's unpushed commits and how many a push may carry; --push prints the command
  run hold        hold a commit, so its checkout's queue stops before it
  run release     release a held commit
  run action      add an action waiting on the user, a deploy, a message or an approval, or mark one done
  run report      a tab's report of its item, with its decisions and keep lines
  run commit      a tab's one commit of its item, on the user's yes in the coordinator or under auto-pilot
  run tab         a run tab's own plan and item, and the run's mode; exit 1 in any other session
  run note        file a message for a run's coordinator, read and never obeyed
  run abort       mark every live tab gone and end the run
  run done        end a run with no live tab

History
  recall          search past sessions and notes
  show            a session's entries, or a note's discussion
  events          agent, command, hook, skill and other session events
  usage           tool calls, injected bytes and tokens across sessions

Index
  sync            archive transcripts and update the index
  reindex         rebuild the index from the archive and notes
  status          data directory, sync state, owner here, config, plugins, sync log
  stats           index counts and disk use
  version         the release tag this binary was built from, the version Go stamped, or devel; also --version and -v
  backup          copy the archive, notes, forgotten notes, hook versions, logs, mining runs, config, owner map, closed plans, runs and index elsewhere
  owner           add an owner, or add or remove a path rule or project entry

Config
  config list     each option's value here and where it comes from
  config get      one option's value here
  config set      set an option globally, or for one owner with --owner or one profile with --profile; not from inside a session
  config unset    clear a global value or an owner's or profile's override; not from inside a session

Mining
  mine            list and digest units to judge, or store judgments

Checkpoint
  checkpoint cleared  the lines the Stop gate cleared in replies it found no done claim in, with each cause; --since, default 30 days before --until or today
  checkpoint density  comment density of the diff against its file and its peers
  checkpoint log      append a checkpoint's record to the log
  checkpoint stats    what checkpoints found, which stage found it and what each cost, then reviews apart; --since, default 30 days before --until or today
  checkpoint base     the merge-base a branch checkpoint diffs against
  checkpoint check    whether a checkpoint covers every changed path
  checkpoint ci       store the CI check list, or print it back until a CI file moves
  checkpoint commits  the add and commit commands over the last freeze's uncommitted paths, split by glob
  checkpoint conventions  the convention files in force over the changed paths, for the reviewers' brief
  checkpoint freeze   write the diff for the reviewers and open the run
  checkpoint gate-run run the stored checks into the gate logs, each with its own exit status
  checkpoint hash     the changed paths' fingerprint, for the re-review check
  checkpoint record   mark the frozen run reviewed and end it
  checkpoint regate   the gate-run call a rerun round makes, from the files edited since the last round
  checkpoint scope    the change list, staged-differently and rename lists and size, refusing unmerged paths
  checkpoint close    end a run without a record
  mutate              break the code a test covers, run the tests, restore, and count the result in the open run
  checkpoint optout   exempt paths from the gate for this session

Ticket
  ticket claims   open tickets mistyped as a task or granting themselves execution
  ticket corpus   an audit's corpus from a map's tickets, a list of tickets or a plan's items, or read a ticket back
  ticket ledger   record what an audit ran against each item, or show earlier rulings

Hooks
  session-start        the SessionStart block
  stop-check           ask for notes once per stretch of work, again an hour on with work since; suggest /compact or /ele:wrap as context grows; tell a run's coordinator of an unarmed wait
  checkpoint gate      Stop:block a done claim over unreviewed changes
  checkpoint snapshot  UserPromptSubmit: the turn's baseline for the gate
  checkpoint end       SessionEnd: forget the ending session's edited paths
  edit-check           PostToolBatch: format and lint the batch's edited files, for an owner with edit_checks set
  subagent-model       PreToolUse: an ele subagent's model from its model_ option
  plan audit-gate      PreToolUse: refuse a plan reviewer's launch where the review loop's previous pass has no ele:plan-audit drafts call with settled after it
  run hook             in a run tab: bind, prompt, question, permission request, permission prompt, stop and end, each recorded in the run's ledger, and the bash and edit guards

ele <command> --help says what each flag does.`

var purposes = map[string]string{
	"backup":                      "Copy the archive, notes, forgotten notes, each session's hook versions, the checkpoint log, edit-check log, gate's cleared-line log and ticket-audit ledger, mining runs, config, owner map, closed plans' item names, each run's ledger and the index into a new or empty directory. The hooks' per-session state, under checkpoint-state/, stop-check/ and edit-check/, is left out.",
	"checkpoint base":             "Print the merge-base of HEAD with its upstream, else with origin/HEAD, for a branch checkpoint; refuses with neither or with no shared history.",
	"checkpoint check":            "Exit 0 when every changed path is what a checkpoint recorded, staged or committed since included; 1 when anything changed since, none ran, nothing is changed, or over 200 paths are changed.",
	"checkpoint ci":               "Store the CI check list a session derived, with the entries ele edit-check runs, apart from the checks, each a fixing, file or package form, and the forms number saying the list was derived with them, read as JSON from --store, with a hash of each CI and task file it read and of each CI directory's listing; else print the stored list back, exiting 1 to say re-derive where none is stored, a hash moved, --refresh is given, or the list lacks the forms number and the repository's owner has edit_checks set, 1 where the stored manifest cannot be read, and 2 where --store's file is unreadable or refused.",
	"checkpoint cleared":          "Print each line on which a rule cleared every done phrase in a reply the Stop gate weighed and found no done claim in, from --since, by default 30 days back from --until or from today, to before --until: its local time, project, session, the causes that cleared it and the line, redacted and cut to 300 characters. --project keeps the lines of one project.",
	"checkpoint close":            "End this session's open checkpoint run without a record, stopping its clock.",
	"checkpoint commits":          "Print the git add and commit commands for the paths this session's last freeze in the root named that are still uncommitted, never a dirty path it did not name: each untracked path in an add, each path in exactly one commit, a rename by both its paths, each path a literal pathspec. A path no --split's glob takes, * crossing / as in bash's [[ path == glob ]], goes to the --subject commit, printed first; each --split glob=subject commit follows in the order given, a rename going where either path's glob takes it. Refuses, exit 1, with no freeze since the last record or close, or in a week, no frozen path still uncommitted, unmerged paths, a split whose glob takes no path, a path two splits take, and a freeze naming one side of a rename. In a run tab, as ele run tab tells one, where ele run commit commits, it prints no command and exits 0.",
	"checkpoint conventions":      "Print, one path a line, the convention files in force over each named path: CLAUDE.md under $CLAUDE_CONFIG_DIR, else ~/.claude; then each CLAUDE.md and AGENTS.md from the root down to each path's directory; each with the files its @ imports name, outside code spans and fences, relative to the importing file, four hops deep; and in those directories each linter, formatter and .editorconfig file known by name. Files the instructions point to in prose are left to the reader; refuses, exit 2, a path outside the root.",
	"checkpoint density":          "Per file in the diff since --ref, the share of added lines that are comments, beside the file's own share and the median of its nearest peers of the same suffix; flags the outliers.",
	"checkpoint end":              "The SessionEnd hook: delete the ending session's lists of edited paths, which keep its uncommitted files out of other sessions' gates; nothing when the session ended by /clear or /resume, whose process carries on.",
	"checkpoint freeze":           "Write each named path's diff against HEAD, or --base, into <dir> with the fingerprint the re-review compares, print its line count and mode, and how many dirty paths past 200 went unfingerprinted, and open or extend this session's run for two hours; --start, or a freeze two hours after the last, restarts the run's clock. A freeze that starts the run keeps copies of its paths and its fingerprint for the session, which outlast a record until ele checkpoint log or close; a later freeze in the run writes checkpoint-<repo>.fixes.diff, what moved since the copies over both freezes' paths, a path returned to HEAD or deleted included, or, where nothing moved, says so and writes none. A --base freeze, or one past 200 dirty paths, keeps no copies and writes no fixes diff. Takes each path literally, never as a glob, and diffs its bytes, never a textconv, though a file git's attributes mark binary still diffs as binary; refuses one with no change, one holding a newline, a repository with no commit yet, a directory, an untracked symlink to one, an untracked one inside a nested repository, one inside .git, one not relative to the root as git prints it, and a <dir> holding another root's checkpoint files; and refuses while an ele mutate runs in the repository or a killed one's journal is left.",
	"checkpoint gate":             "The Stop hook: block, once per turn, a turn whose reply claims done after changing files since the prompt's snapshot, unless a checkpoint is recorded or open, the skill ran that turn, the reply names both a quality and a prose pass, or the paths are opted out; nothing with the checkpoint_gate option off. At every stop with the gate on it saves the paths the session's edit calls named and left dirty, which other sessions' gates leave unweighed.",
	"checkpoint gate-run":         "Run one gate round of each check's forced form from the stored CI manifest, printing each command first and capturing each check with its own exit status: without --only, every check, or with --reads those reading a path given, into a fresh gate.log, deleting regate.log and regate.start with its copies; with --only, each named check, per package where given and the check has a per-package form and no coverage threshold, appended to regate.log. Each round writes its start mark with the path list, its checks and its --reads, beside a copy of each dirty Go file, adds ele plan check per --plan without its warnings failing the round, and ends in gate exit, non-zero naming each failed check. Refuses, exit 2, where no manifest is stored or a hash it holds moved, and --only with --reads.",
	"checkpoint hash":             "Print the fingerprint of the working tree's changed paths, a symlink hashed by its link text as git does, to compare with a freeze's.",
	"checkpoint log":              "Read a checkpoint's or review's record on stdin, refuse one the stats would misread, and append it with its date, HEAD, repository, the session where the harness names one and, for a checkpoint, duration since the freeze that opened the run and, unless an older skill's record sent its own, mutations from ele mutate's counts in this session's runs, clearing them. Refuses a version above this ele's; from version 1, a sent mutations; from version 2, a checkpoint without rework, regate, or rereview_files where its re-review ran; and from version 3, a skipped re-review where the run's last freeze found a path moved since the reviewed freeze. A review, scope mr or local-branch, leaves an open checkpoint run's clock running.",
	"checkpoint optout":           "Exempt the paths matching each glob from the checkpoint gate for this session; refuses a glob matching an arbitrary path, such as * or **, or over half the repository's tracked and untracked paths.",
	"checkpoint record":           "Mark what this session's open run froze as reviewed, as its last freeze saw it, and end the run; refuses with no open run, or when a frozen path moved since that freeze.",
	"checkpoint regate":           "Print the gate-run call the next rerun round makes, with each check it names and the files that called it. A check reruns where it reads a path whose content moved since the last round's start mark, or whose mtime passed it, deletions included: by the stored manifest's reads; a whole-tree check without a Go per-package form for any edit but a Go comment-only one; a Go edit by the package graph, its package and every package whose code or tests depend on it, directly or not, each per-package check over those its reads hold, where it has no coverage threshold; a Go edit in comments or layout alone, no changed comment a compiler or test-runner directive and the file holding no example output and no cgo, only the lint and format checks and the tests naming it, a Go file whose bytes match the mark's counting as code; any other file the test checks whose Go test sources name it in a string, or in strings passed side by side joined by /: its path or file name, read from the test's directory or from the root, a directory of two segments or more above it, or a glob taking it. Each check, and each plan check still on disk, a round's mark lists and its logs hold no result for is added, the last rerun round's read from its own block, and each plan file edited under .documentation/plans/ and still on disk adds --plan. A gate narrowed by --reads adds no check it was not to run. The full gate, repeating its --reads and --plan, where HEAD moved, over 200 paths changed, a build, task, lock, lint or CI file was edited, a tracked file has no reader found, a Go file went with its package, or a plan check is due with no check due. Refuses, exit 2, where no manifest is stored, a hash it holds moved, or no gate.start is in the scratchpad.",
	"checkpoint scope":            "Against HEAD with anything changed, print whether a checkpoint covers the change; then the change list against HEAD, or against --base, a commit, as a branch freeze takes it, headed by its path and line counts, untracked files marked ? and expanded, renames by both paths; then the paths staged differently from the working tree, and the renames. A path under ele's data directory is left off. On a clean tree against HEAD it prints the commits ahead of the upstream, else origin/HEAD, or why that is unknown, and any path staged differently. With --base, no coverage line, since a record never covers a branch review. Refuses unmerged paths, exit 1, naming each, and a --base that is not a commit.",
	"checkpoint snapshot":         "The UserPromptSubmit hook: save the working tree's state at the turn's first prompt, the baseline the gate compares against.",
	"checkpoint stats":            "What the log's checkpoints found and which stage found it, from --since, by default 30 days back from --until or from today, to before --until; what each cost, by mode, from the checkpoint run in the session index that logged it, found by the line's session or by repository and time; then review runs apart, with how often the user skipped their findings and what the filter dropped. --project keeps the lines of one project. --classes prints instead the checkpoints' findings in each mechanical class, format and wrap, lint and ordering, by stage, origin and mode: a finding is placed by its category, a gate finding by the kind ele checkpoint log wrote from the CI manifest, a plan-file check's in none, and one with no kind, logged before ele wrote one or by an older skill, counted unplaced.",
	"config get":                  "One option's value: the override for the owner, or the profile where the option varies by profile, else the global value unless the option is set per owner only, else the default. A list drops a stored member the option no longer takes. A config.json that does not parse, or holds a known option of the wrong kind, reads as defaults, said on stderr.",
	"config list":                 "Each option's value, where it comes from and what it does, and any stored key no option takes, set for an axis its option does not vary by or globally for an option set per owner only, and any stored list member its option no longer takes.",
	"config set":                  "Store an option's value in config.json, globally, for --owner, or for --profile where the option varies by profile; a list as comma-separated members, each one the option takes. Refuses an option set per owner only without --owner, and refuses inside a Claude Code or omp session.",
	"config unset":                "Remove a global value, or the override of --owner or --profile, so the next level down applies; a global value of an option set per owner only, which nothing reads, is removed too. Refuses inside a Claude Code or omp session.",
	"context":                     "The project's live notes and pending handoffs, with no budget.",
	"edit-check":                  "The PostToolBatch hook: for each file an Edit or Write call of the batch changed, in a repository whose owner has the edit_checks option set and whose CI manifest is current and derived with the forms, run the manifest's edit entries over it. With format, each fixing entry rewrites the files its suffixes take, its result kept only where every hunk it changed touches or adjoins a line changed since HEAD, or git lists the file as untracked or added, else put back, and named where its diffs ran; a run that fails or is stopped puts every file back. With lint, each file and package entry runs with no fix, and the lines naming an edited file go back as one additionalContext, cut at 9,500 UTF-16 units. Each check stops at 5 seconds, and none runs past 10 seconds from the first's start. With ordering, ele's own check, a Go file's top-level functions, a type's methods, a struct's fields or an interface's methods in byte order at HEAD and not after the batch are hinted, naming the first out of place. With wrap, also ele's own, a .md file's width is its cut, the longest prose line at HEAD once the longest tenth are set aside, rounded up to a multiple of 10; where the cut is at least 60 and the width at most 100, a prose line changed since HEAD running past the width is hinted unless it holds one unbreakable word, code span or link, and so is a ragged one, changed or just before a changed line, 10 columns or more short of that cut and able to take the next line's first word, code span or link within it. A file HEAD lacks, ordering checks whole and wrap leaves alone. Both run inside ele and stop at the call's 10 seconds. A finding already hinted to the session, or to the subagent whose batch it is, by its fingerprint, a hash of the check, its message and the text of the line it names, is not hinted again until a later batch of that session or subagent editing its file, its check run and read, no longer reports it; a check that ran over its own 5 seconds is not run again in the session. Both are kept in the data directory's edit-check/<session>.json, removed after 7 days; session-start forgets the hints at a compaction and keeps the stopped checks. Each batch past the option, each finding, file formatted, file left unformatted and check not run to the end is appended to logs/edit-checks.jsonl, with no source text. With no owner opted in it leaves before reading its input; in a run tab, which the plugin's entry skips, it logs the batch and does nothing else. Past its flags, exits 0 with no output on any error of its own.",
	"edit-check stats":            "What the edit-check log holds for an owner, by default the working directory's, from --since to --until, by default every batch logged: per repository the batches by how they ended, and per check the hints, those whose file a later batch of the session edited, those still standing at the session's last such batch where the check ran and was read, their share, the hints whose file was never edited again, findings held back as repeated, files formatted, files left unformatted by reason, and checks left out, not started, cut short, over their time, unread or failed.",
	"events":                      "Agent, command, hook, skill and other events from session transcripts.",
	"flag":                        "Flag a session moment as good or bad, or list the project's flags.",
	"flag bad":                    "Save a flag note marking a bad moment: now in the running session, or with --session the last entry of one indexed earlier, or the entry at --at; the start block never shows it.",
	"flag good":                   "Save a flag note marking a good moment: now in the running session, or with --session the last entry of one indexed earlier, or the entry at --at; the start block never shows it.",
	"flag list":                   "The project's flags, newest first, each with the time ele show <session> --at <time> opens it at.",
	"forget":                      "Move mistaken notes out of the index into forgotten/, or bring them back with --restore.",
	"handoff close":               "Mark pending handoffs picked up or dropped, so the start block stops showing them.",
	"handoff list":                "Pending handoffs for the project, newest first.",
	"handoff reopen":              "Make closed handoffs pending, so the next startup or /clear shows them.",
	"mine":                        "List an analysis's unjudged units as JSON Lines, store judgments made from their digests, or report figures from the stored judgments.",
	"mutate":                      "Check every mutation names a file, an anchor and an expected test in one repository, and each --test an existing file, then, holding a per-repository lock the system releases when the call ends, run the test command once unmutated, refusing where it fails or runs past --timeout and skipping it where every mutation is credited; then per mutation journal the file's bytes, replace the anchor, which must occur exactly once, run the command with its output captured to --log, kill its process group, restore the bytes and clear the journal, and print red with the failing line naming --expect, green, other where only another test failed, or inconclusive for a build failure, a time-out, a failure it cannot read or an anchor not written. A red counted in an open run with --test files is credited later in the session, until a freeze sweeps them a week after the last red was kept: the same mutation with the same --test files, while its file and each of them hash as they did then, prints credited without running and counts in credited, not run; an edit to any of them runs it again, and one with no --test always reruns. With this session's checkpoint run open in the file's repository, adds each result to that run's counts as it lands, which ele checkpoint log takes; else says they are not counted. An interrupt kills the command and restores the file. A journal left by a killed call is restored where the file still holds the mutation, cleared where it holds its original bytes, and refused where it was edited since until --discard clears it; ele checkpoint freeze refuses while a journal is there or a call runs.",
	"owner add":                   "List a new owner in owner-map.json.",
	"owner add-path":              "Map a directory and everything under it to a listed owner, printing the projects that change owner.",
	"owner add-project":           "Map a project to a listed owner, ahead of any path rule, printing the projects that change owner.",
	"owner remove-path":           "Drop a path rule, printing the projects that change owner.",
	"owner remove-project":        "Drop a project entry, printing the projects that change owner.",
	"plan audit-gate":             "Read a PreToolUse hook's input on a subagent launch and, for an ele:plan-reviewer launch whose brief names reviewers/plan.md, refuse it where the review loop's previous pass of such launches, counted from the transcript's latest /ele:plan or /ele:spec command or Skill call, has no ele:plan-audit Skill call after it whose args start drafts and carry settled. A pass is one message's launches; a launch with no result naming its subagent, refused or not yet run, is none, and the current launch's own message is its pass. Prints nothing otherwise, and nothing where the transcript cannot be read in 3 seconds, so the launch runs as it would.",
	"plan check":                  "A plan's warnings, each with its line: a blocker done, missing, left undone by a closed plan, or in another repository's plan that cannot be reached, with the reason, a blocked: list it cannot read, a blocker cycle, a ticked item with an open blocker, a checkbox or inbox line it reads no item from, an unknown front matter key, a created or after: date it cannot read, an after: date passed, an as of line past 14 days, an inbox item past 7 days or undated, an open action with no name or no done when line, an action under no ### group heading in a plan with one, a group with a second heading after another group, a group with no test steps between its heading and its first item, unless it holds no action but the closing one or a single item, a name another plan holds, a line citing a note id, a session UUID or an ele show of an id that ele resolves (every one when the index cannot be read), readiness to close, the closing action ticked while another action is open or the inbox holds items; with no path, every active plan. Exits 1 when any plan it checks has a warning, does not parse or cannot be read; a plan it cannot read or parse is named and the next one checked; an active plan missing from the checkout is not a warning.",
	"plan done":                   "Close active plans once their last item is done; given a closed plan with no readable record, store its item names from its file or last commit.",
	"plan list":                   "Active plans for the project, newest first.",
	"plan show":                   "A plan's counts, previous item, blocked items and next item, then each item of the next item's group not yet done, a held one with what holds it and the closing action marked; with no path, the project's active plan.",
	"plan start":                  "Start working through a plan file in this checkout, refusing an item name another plan holds; names the active plans missing, unreadable or not parsing, and the closed plans with no readable record, that it could not check.",
	"recall":                      "Search past sessions and notes.",
	"reindex":                     "Rebuild the index from the archive and notes.",
	"remember":                    "Save a note that later sessions start with; a reminder, from its --due date or time; with --every, a nudge, again that long after each close; a plan candidate only as a reminder with --due and no --every.",
	"reminder":                    "List, close or reopen reminders, snooze a plan candidate, or convert plan candidates still saved as questions, undone by ele forget on a written reminder; save one with ele remember --kind reminder --due <YYYY-MM-DD[THH:MM]>, or --every <interval> for a nudge; close takes no plan candidate.",
	"reminder close":              "Mark open reminders done or dropped, so the start block stops showing them; a nudge is re-armed for its interval instead; a plan candidate is refused: promote, snooze or drop it.",
	"reminder convert-candidates": "Turn each plan candidate still saved as a question into a reminder superseding it, keeping its words and date, due 5 a week per group oldest first, from today, or a week after the latest due of the group's earlier conversions if later; the current directory's owner and the everywhere notes unless --owner or --all; a dry run unless --apply; ele forget <id> on a written reminder brings its question back.",
	"reminder list":               "Open reminders for the project, the owner's global ones and the everywhere ones, soonest due first.",
	"reminder reopen":             "Make closed reminders open, so the start block shows them again from their due date.",
	"reminder snooze":             "Write a reminder superseding a live plan candidate, a question one included, due on a date after today; a candidate snoozed 3 times is refused: promote or drop it.",
	"run abort":                   "Mark every live tab of a run gone and end the run; refused where ELE_RUN_TAB is set and on a run already ended.",
	"run action add":              "Record an action only the user can take, a deploy, a message to send or an approval to get, under the run's next id, a<n>; ele run status and ele run queue list it until ele run action done closes it. Refused where ELE_RUN_TAB is set, on a run already ended, and for a kind that is none of the three.",
	"run action done":             "Mark an action of the run done, on the user's word, so it is listed no more. Refused where ELE_RUN_TAB is set, on a run already ended, for an id that is no action of the run, and for one already done.",
	"run align":                   "Open the tabs alignment calls for, after recording new commits: a commit makes due each plan tied to its own, by one repository, one lockstep group or a blocked: line of either, recorded as ties at each align and beside a tab's spawn. For each checkout holding a plan due a pass with no verdict yet, one read-only tab on /ele:plan-audit over the checkout's due plans, its prompt naming the commit, the checkout the commit is in and each plan's <project>/<plan> beside its path; for each misaligned plan whose checkout has no live writing tab, one writing tab, its item align-<n>, to apply the findings to the plan only, which keeps them past a later commit while it is live and no ruling follows. A checkout with a live read-only tab opens no second one: each due plan is printed as being read by that tab, where the tab was opened after the commit to judge it and has not yet, else as waiting for that tab to close. A misaligned plan whose checkout has a live writing tab opens none: that tab is given the finding at its next prompt. Prints a line for each plan, or Nothing is due. Refused as ele run spawn is: where ELE_RUN_TAB is set, on a run already ended, under omp, with a launcher whose command is omp, outside the checkout the run's spec is in, and on a spec not ready to run; a tab on another Claude profile than this session's, or for a checkout whose remote sets a pushurl under a git older than 2.46, fails as spawn refuses one.",
	"run aligned":                 "Record an alignment verdict on a plan of the run's spec, with the plan file's sha256. holds and misaligned are a read-only tab's, in the session it is bound to and for a plan it was opened to judge, misaligned with its finding, after -- where the finding holds a word starting with -; the verdict answers for the commits recorded when the tab was opened, and is recorded with the last of them made for a plan tied to it. ruled is the coordinator's, for a plan that is due, refused where ELE_RUN_TAB is set, and answers for every commit recorded before it. A plan is due once a commit is recorded for a plan tied to it; the newest holds or ruled verdict that answers for that commit clears it; misaligned leaves it due until the plan file changes or ruled follows.",
	"run answer":                  "Record the answer to a question a run's tab asked, by the user unless --by says otherwise, for the tab's next prompt to deliver. Refused where ELE_RUN_TAB is set, on a run already ended, for an id that is an action's or no question of the run, for a question already answered, and for one whose tab is gone or closed. With --by auto-pilot the answer is provisional until ele run confirm or ele run overturn settles it, and is refused while the run's mode is manual; for a commit question, one opening Commit and a space; for a question letting the user pick several; unless it is the question's recommended option or, with --cite, another of its options with the id a requirement or decision of the run's spec; and once the spec file differs from the one auto-pilot was granted against.",
	"run close":                   "Close a run's tab: record the tab closed and close its Rex window, after recording new commits as ele run status does. Refused where ELE_RUN_TAB is set, on a run already ended, for a tab that is no live tab of the run, for a writing tab that is not idle with its item reported and a commit ele run commit made, not a short one, recorded at or after its first report, or, idle or stopped beside a launch of its own still out, with its item committed short of done or reported with a commit since its report that ele run commit did not make, for a read-only tab that is not idle with a verdict recorded for each plan it was opened for, and for a tab with a question whose answer it has not been given. It fails where Rex does not close the window, the tab recorded closed all the same.",
	"run commit":                  "Commit a run tab's item: one commit of the named paths as they stand, and nothing else the index holds, adding those git does not track and does not ignore, and unstaging them again where the commit fails; it never pushes. Refused anywhere but in the session a live tab of a live run is bound to; then, each refusal recorded with its reason for the run's coordinator, for a read-only tab and, in this order: while the run_commits option is off; for a message that is no conventional commit subject; for a path outside the tab's checkout, a directory, and a path whose bytes the checkpoint's record does not cover; unless the tab's plan file is among the paths and, against the plan as last committed, ticks the tab's item and flips no other box, or for an align-<n> tab changes and flips none, or the change flips no box, the plan file among the paths or not, and the tab's report is --short or its item is ticked as last committed; for a tab that has not reported; and, with the run's mode manual, or under auto-pilot for a change naming a control path (a path with a .claude, .claude-plugin, .github or .husky component, a file under .gitlab/ci/ ending .yml, or a file named .gitlab-ci.yml, .mcp.json, .pre-commit-config.yaml, AGENTS.md, CLAUDE.md, CLAUDE.local.md, GNUmakefile, Makefile, Taskfile.yml, Taskfile.yaml, Taskfile.<name>.yml or Taskfile.<name>.yaml, at any depth and in any letter case), or under auto-pilot for a tab that asked its commit question at or after its report and its last commit through this command, unless a picker answer that is one of the commit question's own options starting Commit, to a question holding [<qid> of the tab's last commit question and the item's name, sits in the transcript of a session the run lists as a coordinator, at or after the tab's report and its last commit through this command.",
	"run confirm":                 "Confirm auto-pilot answers the user has read, by question id, so ele run digest lists them no more and ele run done no longer waits on them. Refused where ELE_RUN_TAB is set, on a run already ended, for an id that is no question of the run and for an answer that is not auto-pilot's or is already confirmed or overturned; with one id refused, none is confirmed.",
	"run digest":                  "Print each auto-pilot answer the user has neither confirmed nor overturned, with its question, tab, item and what settled it, the tab's recommended option or the requirement or decision it cites; or that none awaits the user. Refused where ELE_RUN_TAB is set and on a run already ended.",
	"run done":                    "End a run none of whose tabs is live; refused where ELE_RUN_TAB is set, on a run already ended, while a tab is live, and while an auto-pilot answer is neither confirmed nor overturned.",
	"run hold":                    "Hold a commit, named by a prefix of its sha or any name git resolves in a checkout a tab of the run has written in, with a reason: ele run queue then counts nothing from it on as pushable. Refused where ELE_RUN_TAB is set, on a run already ended, for a commit no such checkout holds, and for one already held; an empty name is misuse.",
	"run hook bash":               "The PreToolUse hook of a run tab on Bash: print a deny for a git write, for rex, for ele run mode, for a command matching one of the tab's deny globs and, in a read-only tab, for ele run commit and for a write the shell scan places inside the tab's checkout; print a deny too, with a reason saying how to rewrite it, for a command the scan cannot parse, for eval, and for a shell or an interpreter reading its commands on stdin. A shell script a shell runs, source or . names, or that is run by path with a shell's #! or none, is read and each line of one it can parse judged, and one the same command writes is denied; one missing, and what it cannot read inside one, passes. Print nothing for any other command, and never an allow or an ask. It judges every session in the tab, a nested one too, and still judges once the tab is gone or closed or the run has ended. Silent, exit 0, where ELE_RUN or ELE_RUN_TAB is unset, or the run or the tab is unknown.",
	"run hook edit":               "The PreToolUse hook of a run tab on Edit, MultiEdit, NotebookEdit and Write: in a read-only tab, print a deny for a file inside the tab's checkout, and nothing for any other; in a writing tab, nothing. It judges every session in the tab, a nested one too, and still judges once the tab is gone or closed or the run has ended. Silent, exit 0, where ELE_RUN or ELE_RUN_TAB is unset, or the run or the tab is unknown.",
	"run hook end":                "The SessionEnd hook of a run tab: record the tab's session cleared where the reason is clear, else the tab gone with the reason. Silent, exit 0, where ELE_RUN or ELE_RUN_TAB is unset, the run is unknown or ended, the tab is unknown, gone or closed, or the session is not the one the tab is bound to.",
	"run hook permission":         "The Notification hook of a run tab: record that the tab waits on a permission prompt, where its type is permission_prompt, with the tool call the PermissionRequest hook recorded in this turn, or else the notification's message. Silent, exit 0, where ELE_RUN or ELE_RUN_TAB is unset, the run is unknown or ended, the tab is unknown, gone or closed, or the session is not the one the tab is bound to.",
	"run hook permission-request": "The PermissionRequest hook of a run tab: record the tool call a permission dialog asks about as the tool's name and its command, path or other main input, or its whole input as JSON where it has none, redacted and cut at 300 characters, for the permission prompt's Notification to name, which wakes the coordinator. Print nothing, which leaves the dialog to the user; record nothing where the input names no tool. Silent, exit 0, where ELE_RUN or ELE_RUN_TAB is unset, the run is unknown or ended, the tab is unknown, gone or closed, or the session is not the one the tab is bound to.",
	"run hook prompt":             "The UserPromptSubmit hook of a run tab: record the prompt, print as the prompt's additional context each answer to a question of the tab not yet delivered and, in a writing tab, each standing misaligned verdict on a plan in its checkout not yet delivered, and mark each delivered. Silent, exit 0, where ELE_RUN or ELE_RUN_TAB is unset, the run is unknown or ended, the tab is unknown, gone or closed, or the session is not the one the tab is bound to.",
	"run hook question":           "The PreToolUse hook of a run tab on AskUserQuestion: record each question with its header, options, recommended option and whether it lets the user pick several, one the tab already has unanswered kept as it is, and refuse the dialog, naming the question ids; refuse a call holding a question that opens with Commit and a space but not Commit <item>: for the tab's item, recording none of its questions; exit 1 where the input names no question. Silent, exit 0, where ELE_RUN or ELE_RUN_TAB is unset, the run is unknown or ended, the tab is unknown, gone or closed, or the session is not the one the tab is bound to.",
	"run hook start":              "The SessionStart hook of a run tab: bind the tab to its first session on startup, and after /clear to the cleared session's successor, each with its transcript path, waiting up to 2 seconds for the cleared session's end to be recorded; every other start records nothing. It waits up to 2 seconds for a tab the ledger does not hold yet, which ele run spawn records once Rex has opened it. Silent, exit 0, where ELE_RUN or ELE_RUN_TAB is unset, the input names no session, the run is unknown or ended, or the tab is unknown, gone or closed.",
	"run hook stop":               "The Stop hook of a run tab: record the stop with the session's transcript path; or, once a tab, where the stop is no continuation, a writing tab's item has no report or a read-only tab lacks a verdict on a plan it was opened for, the tab has no question awaiting an answer or its delivery, and no background agent or command of its own is still out, record the stop refused and keep the turn going to ask for one. Silent, exit 0, where ELE_RUN or ELE_RUN_TAB is unset, the run is unknown or ended, the tab is unknown, gone or closed, or the session is not the one the tab is bound to.",
	"run left":                    "Record, on the user's word, which changed paths an ended writing tab, closed or gone, left uncommitted in its checkout, each relative to the checkout and taken literally; with no path, that it left nothing. ele run next and ele run spawn then count only those paths still changed against that tab, so another session's files there, now or later, hold no tab; with none, the checkout is not held for what that tab left. A later ruling for the tab replaces the earlier one. Refused where ELE_RUN_TAB is set, on a run already ended, for a tab the run does not have, a read-only tab, a live tab, a path outside the checkout, and a path git does not list as changed there; no tab is misuse.",
	"run mode":                    "Switch a run between manual and auto-pilot. manual is taken from anywhere but a run tab. auto-pilot is granted only to a session the run lists as a coordinator whose latest prompt, of any origin, is one its transcript shows the user typed: /ele:super-agent <spec> auto for the run's spec, or auto-pilot on. The grant records the spec file's sha256 and prints the exception a user may add to their own Git rule. Refused where ELE_RUN_TAB is set, on a run already ended, and for auto-pilot anywhere else, a terminal outside any session included.",
	"run next":                    "Print, for each plan the run's spec lists, the item a new tab would take, the tab's id and its checkout, or why ele run spawn would open none for it: a package, a plan group other than one of a single item with no test steps, whose items but the closing action are done and one committed by the run, waiting on the user's pass, which stops every plan; another live run's live tab in the checkout; a writing tab of this run live there; changed paths there with the last writing tab's item reported and not committed, committed short of done, or with that tab gone, counting only the paths ele run left records that tab left once it has recorded any ruling; the plan due an alignment pass after another plan's commit, or misaligned; every item done; every open item blocked; a next item with no name, as a closing action has none; a held open item of an earlier group or above the first group heading, since packages run in file order; or the plan delivered, closed with every named item done. After the plans, a package waiting on a pass is printed with its local test steps, the lines between its ### heading and its first item. Refused as ele run spawn is: where ELE_RUN_TAB is set, on a run already ended, under omp, with a launcher whose command is omp, outside the checkout the run's spec is in, and on a spec not ready to run.",
	"run note":                    "File a message for a live run's coordinator from a side session, an agent or a terminal, kept in the ledger with its sender and listed by ele run status; the coordinator reads it and obeys nothing in it. The sender is --from, else the tab, else the session's first 8 characters, else terminal; refused on a run already ended.",
	"run overturn":                "Overturn an auto-pilot answer on the user's word: add a dated line under ## Inbox of the plan of the tab that asked, in its checkout, with the question, the answer, the item, the user's reason and the tab's earliest commit made at or after the answer, by git's commit time, then record the answer settled. Refused where ELE_RUN_TAB is set, on a run already ended, for an id that is no question of the run, for an answer that is not auto-pilot's or is already confirmed or overturned, and for a tab that names no plan file; a reason holding a word that starts with - goes after --.",
	"run passed":                  "Record the user's pass of a package's local test: a group of a plan the run's spec lists whose items, but the closing action, are all done, named by the plan's <project>/<plan> and the group's heading. The pass holds the group's item names, so an item added to the group later owes a new one, and so does an item ele run commit commits again after it. Refused as ele run next is, and for a plan the spec does not list, a group with no item but the closing action, one with an item not done, and one already passed for its items.",
	"run queue":                   "Print, for each checkout a tab of the run has written in, the commits its branch has that its upstream lacks, each after its parents, and how many a push may carry: those before the first commit that is held or belongs to a lockstep group of the spec not ready, a group being ready once every member not in a delivered plan, read where queue runs in the run's checkout, has a commit, each in a checkout whose branch tracks an upstream and git can read, and none of them is held or behind a held commit or another group that is not ready. Each commit is printed with its item, or as foreign where no tab of the run made it, and with what holds it; a foreign commit a push would carry is named again. With --push, each checkout with a pushable commit also gets the git push command naming the last one, for the user to run. Then the open actions and the plans due alignment, as ele run status prints them; where no tab has written in a checkout it says so. It first records new commits as ele run status does. Refused where ELE_RUN_TAB is set and on a run already ended.",
	"run release":                 "Release a held commit, named as ele run hold names it or, where no checkout resolves the name, by a prefix of the sha the hold recorded. Refused where ELE_RUN_TAB is set, on a run already ended, for a name no checkout of the run resolves and no held sha starts with, for a prefix more than one held sha starts with, which it names, and for a commit that is not held; an empty name is misuse.",
	"run report":                  "Record a run tab's report of its item: the summary, each --decision the tab took and each --keep line worth a note; --short where the item stops short of done, so its commit may leave the box unticked. Refused where ELE_RUN or ELE_RUN_TAB is unset, on a run that is unknown or ended, for a tab that is unknown, gone or closed, and in a session other than the one the tab is bound to.",
	"run spawn":                   "Open a tab for the next free item of one of the run's plans: a Rex window in the plan's checkout running the run's launcher with -n <peer>, --model with run_tab_model for the coordinator's profile where it is set and the launcher carries no --model, --plugin-dir where the run has one, and the opening prompt /ele:plan run tab <tab> of run <id>: pick up <item> in <plan path>., under ELE_RUN, ELE_RUN_TAB, ELE_RUN_DENY, git settings that fail every push, through each remote's pushurl too, and ELE_HOME where it is set; then record the tab, with the checkout's HEAD as its base. Refused where ELE_RUN_TAB is set, on a run already ended, under omp, with a launcher whose command is omp, outside the checkout the run's spec is in, on a spec not ready to run, for a plan the spec does not list, wherever ele run next says why no tab opens for the plan, where the tab would run on another Claude profile than this session's, the one an env launcher sets CLAUDE_CONFIG_DIR to, ~/.claude where it unsets it, or a live tab's, since no session reaches a peer on another profile, and in a checkout whose remote sets a pushurl under a git older than 2.46, which cannot clear it; a launch Rex fails records nothing, and a tab it cannot record has its window closed again.",
	"run start":                   "Start a run of a kind: spec file in this checkout with this session as its coordinator, keeping --launcher as the command every tab of the run starts with, claude by default; with a live run of that spec, list this session as a coordinator of it instead. Refused in a run tab, with no session id, on a path outside the checkout or a file that does not parse as a spec, on a launcher that is not one command and its unquoted arguments or whose words are not the live run's, on a resume from another Claude profile than a live tab's, read from its transcript, since no session reaches a peer on another profile, naming, where the tabs share one, the command that starts a session on theirs, in a directory no owner covers, and for a new run with CLAUDE_CONFIG_DIR set and no --launcher, since no tab would start on that profile.",
	"run status":                  "Print a run's mode, the number of live tabs, its launcher where it is not claude and how it ended, each tab's plan, item and state, a tab stopped beside a launch of its own shown as working (its own launch out), a permission state with the call it waits on or else the prompt's message, peer name, whether it reported, commits, how many of them ele run commit did not make, whether its last ele run commit was refused, the paths ele run left ruled it left or that it left nothing, and open questions, each question with its answer, an auto-pilot answer marked provisional, confirmed or overturned, each open action, each plan of the spec due an alignment pass or misaligned, and its notes, after recording each commit past a live writing tab's base, a checkout git cannot read named on stderr; with several live runs here and none named, one line each. With --tab, print that tab alone and record no commit: its plan, item, state, a permission state with the call it waits on or else the prompt's message, peer name, and the paths ele run left ruled it left or that it left nothing, its report whole with each decision and keep line, each commit recorded for it, one ele run commit did not make marked so, why its last ele run commit was refused, and each question it asked with its answer or open, its header, whether it lets the user pick several, and its options in the order and words the tab gave them, an option's description indented under it; refused for a tab the run never had, and with several live runs here and none named.",
	"run tab":                     "Print a run tab's assignment, Run <id> tab <tab>: item <item> of <plan path>; <mode>, and exit 0; a read-only tab, one that changes nothing in its checkout, prints the plan paths it was opened for, space-separated, in the plan path's place, and ; read-only after the mode. In any other session, one where ELE_RUN or ELE_RUN_TAB is unset, the run is unknown or ended, the tab is not a live one of the run or the session is not the one the tab is bound to, print ele: not a run tab and exit 1. A skill reads from the exit code whether it runs in a run tab.",
	"run wait":                    "Block until a run has something for its coordinator, print it and exit 0: a question, a report, a permission wait with the call it waits on, a tab gone other than by abort, a commit, one ele run commit did not make marked as made outside it, a refused ele run commit with its reason, or a misaligned verdict still standing, each recorded since the last wait returned; a writing tab idle with no report, or reported with no commit by ele run commit recorded since its first report, or with its item committed short of done, which it does not close, or a read-only one idle short of a verdict, and no question awaiting an answer or its delivery, each told again only once the tab has reported, asked a question, been given an answer or a finding, recorded a verdict or been refused a commit; a tab not bound within 2m of its spawn or its /clear; a working tab with nothing recorded and no line added to its transcript for 15m, or a stopped one whose transcript records no end to that stop for 15m; an answer undelivered for 5m; a tab it closed; a finished tab whose Rex window would not close, told once, the tab recorded closed; then the notes filed since the last wait. Each second it reads the ledger and only what each stopped tab's transcript gained since its last look; for each whose transcript records the stop's end, records the tab idle, or working again where a hook continued the turn or a background agent or command of its own is still out and ele run commit has not yet committed its item, or, read-only, it has not given each verdict; and closes each tab ele run close would close but one committed short of done and one whose only commit since its report ele run commit did not make, its Rex window after it. Every fifth second it records new commits. With --for it returns after that long with nothing new, and it returns when the run ends. Refused where ELE_RUN_TAB is set, on a run already ended, and while another wait holds the run.",
	"session-start":               "Print the SessionStart block and start a background sync.",
	"show":                        "A session's entries, or the discussion a note came from.",
	"spec check":                  "Exit 0 when each spec is ready to plan: it has a requirement, every requirement has a done-when and a plan under ## Plans, every open question is ruled blocks: none, no id repeats and no line is malformed; with --run also ready to run: each plan started, or delivered (closed with every named item done), with its programme: pointing back, each repository's deny: lines or deny: none, no unresolved cross-plan blocker, no missing lockstep member, no cycle, no started plan with an open action but the closing one under no ### group, and no started plan names the spec without being listed.",
	"spec show":                   "Print a spec's requirements, each with the plans it is assigned to.",
	"stats":                       "Index counts and disk use.",
	"status":                      "Data directory, the last sync and what it skipped, whether a sync is running, the owner here, the options off their defaults, plugins and the sync log.",
	"subagent-model":              "Read a PreToolUse hook's input on a subagent launch and, for an ele agent whose model_ option is set for the session's profile, print the launch's input with that model: on a launch naming no model, or for ele:review-reader on one naming a model, as /ele:review's Conventions and Spec reviewers do. Prints nothing otherwise, so the launch runs as it would.",
	"stop-check":                  "Read a Stop hook's input. Block once per stretch between checkpoints, and again an hour after the ask when work happened since, to ask for notes on unproposed work, and suggest /compact or /ele:wrap once per 100k of context past the compact_hint_at option, unless it is 0; ask for no notes with the notes_ask option off. Tell a session that coordinates a run with tabs live when no ele run wait is armed. With --replay, print for each Stop of the archived main transcripts with a line in the window whether the hook as built would ask for notes, and why not when it would not.",
	"sync":                        "Archive new transcripts and update the index.",
	"ticket claims":               "Flag open GitHub tickets labelled wayfinder:map that grant themselves execution, and wayfinder:task tickets naming a source path; with numbers, only those tickets.",
	"ticket corpus":               "Write each ticket of a map or a list, or each Actions and Inbox item of one or more plans, twice, whitespace collapsed and raw, with a manifest of keys and hashes and a table of each ticket's blockers; with --compare, read a ticket back after a write.",
	"ticket ledger":               "With record, append a line per audited item carrying the hash of the text the audit read, refusing the whole set on a key or method the audit did not read or run; with rulings, print each earlier ruling on a manifest item and whether its text has changed since.",
	"usage":                       "Tool calls, injected bytes and tokens across sessions, main and subagents; the main thread's model calls by the skill or command run holding them; and the subagents' calls by the agent type of the launch that started each subagent, model and effort.",
	"version":                     "The release tag stamped at build; otherwise the version Go stamped, or devel where it stamped none.",
}

func isHelpFlag(argument string) bool {
	return slices.Contains([]string{"--h", "--help", "-h", "-help"}, argument)
}

// A group such as `ele handoff` has no FlagSet, so --help and a bad subcommand are caught here.
func misuse(group string, args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) > 0 && isHelpFlag(args[0]) {
		writeCommandHelp(stdout, group, nil)
		return 0
	}
	if len(args) > 0 {
		fmt.Fprintf(stderr, "ele: unknown %s subcommand %q\n", group, args[0])
	}
	writeCommandHelp(stderr, group, nil)
	return 2
}

// Empty Usage: flag prints only the parse error; rejectCall adds the help.
func newFlagSet(name string, stderr io.Writer) *flag.FlagSet {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {}
	return flags
}

func rejectCall(flags *flag.FlagSet, err error, stdout io.Writer, stderr io.Writer) int {
	if errors.Is(err, flag.ErrHelp) {
		writeCommandHelp(stdout, flags.Name(), flags)
		return 0
	}
	writeCommandHelp(stderr, flags.Name(), flags)
	return 2
}

func synopses(name string) []string {
	var matched []string
	for _, line := range strings.Split(usage, "\n")[1:] {
		synopsis := strings.TrimSpace(line)
		if synopsis == "ele "+name || strings.HasPrefix(synopsis, "ele "+name+" ") {
			matched = append(matched, synopsis)
		}
	}
	return matched
}

func writeCommandHelp(w io.Writer, name string, flags *flag.FlagSet) {
	matched := synopses(name)
	fmt.Fprintln(w, strings.Join(matched, "\n"))
	if purpose := purposes[name]; purpose != "" {
		fmt.Fprintln(w, purpose)
	}
	if flags == nil {
		return
	}
	var names, descriptions []string
	flags.VisitAll(func(defined *flag.Flag) {
		placeholder, description := flag.UnquoteUsage(defined)
		flagName := "--" + defined.Name
		if placeholder != "" {
			if match := regexp.MustCompile(`--` + regexp.QuoteMeta(defined.Name) + ` (<[^>]*>(?:\.\.\.)?|[^\s\]]+)`).FindStringSubmatch(strings.Join(matched, "\n")); match != nil {
				placeholder = match[1]
			} else {
				placeholder = "<" + placeholder + ">"
			}
			flagName += " " + placeholder
		}
		names = append(names, flagName)
		descriptions = append(descriptions, description)
	})
	width := 0
	for _, flagName := range names {
		width = max(width, len(flagName))
	}
	for at, flagName := range names {
		fmt.Fprintf(w, "  %-*s   %s\n", width, flagName, descriptions[at])
	}
}

func writeOverview(stdout io.Writer) int {
	fmt.Fprintf(stdout, "%s\n\n%s\n", overview, usage)
	return 0
}
