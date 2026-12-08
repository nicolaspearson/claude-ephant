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
  plan start      work through a plan file, one item per session
  plan show       a plan's counts, previous item, blocked items and next item
  plan list       active plans; --all adds done and superseded
  plan done       close a plan once its last item is done
  plan check      a plan's warnings: blockers, dates, inbox, missing name or done-when, name clashes, ele data cited, closing action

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
  backup          copy the archive, notes, forgotten notes, hook versions, logs, mining runs, config, owner map, closed plans and index elsewhere
  owner           add an owner, or add or remove a path rule or project entry

Config
  config list     each option's value here and where it comes from
  config get      one option's value here
  config set      set an option globally, or for one owner with --owner or one profile with --profile; not from inside a session
  config unset    clear a global value or an owner's or profile's override; not from inside a session

Mining
  mine            list and digest units to judge, or store judgments

Checkpoint
  checkpoint density  comment density of the diff against its file and its peers
  checkpoint log      append a checkpoint's record to the log
  checkpoint stats    what checkpoints found and which stage found it, then reviews apart; --since, default 30d
  checkpoint base     the merge-base a branch checkpoint diffs against
  checkpoint check    whether the last checkpoint covers every changed path
  checkpoint freeze   write the diff for the reviewers and open the run
  checkpoint hash     the changed paths' fingerprint, for the re-review check
  checkpoint record   mark the frozen run reviewed and end it
  checkpoint close    end a run without a record
  checkpoint optout   exempt paths from the gate for this session

Ticket
  ticket claims   open tickets mistyped as a task or granting themselves execution
  ticket corpus   an audit's corpus from a map's tickets, a list of tickets or a plan's items, or read a ticket back
  ticket ledger   record what an audit ran against each item, or show earlier rulings

Hooks
  session-start        the SessionStart block
  stop-check           ask for notes once per stretch of work, again an hour on with work since; suggest /compact or /ele:wrap as context grows
  checkpoint gate      Stop:block a done claim over unreviewed changes
  checkpoint snapshot  UserPromptSubmit: the turn's baseline for the gate
  subagent-model       PreToolUse: an ele subagent's model from its model_ option

ele <command> --help says what each flag does.`

var purposes = map[string]string{
	"backup":                      "Copy the archive, notes, forgotten notes, each session's hook versions, the checkpoint log and ticket-audit ledger, mining runs, config, owner map, closed plans' item names and the index into a new or empty directory.",
	"checkpoint base":             "Print the merge-base of HEAD with its upstream, else with origin/HEAD, for a branch checkpoint; refuses with neither or with no shared history.",
	"checkpoint check":            "Exit 0 when every changed path is what the last checkpoint recorded, staged or committed since included; 1 when anything changed since, none ran, nothing is changed, or over 200 paths are changed.",
	"checkpoint close":            "End this session's open checkpoint run without a record, stopping its clock.",
	"checkpoint density":          "Per file in the diff since --ref, the share of added lines that are comments, beside the file's own share and the median of its nearest peers of the same suffix; flags the outliers.",
	"checkpoint freeze":           "Write each named path's diff against HEAD, or --base, into <dir> with the fingerprint the re-review compares, print its line count and mode, and how many dirty paths past 200 went unfingerprinted, and open or extend this session's run for two hours; --start, or a freeze two hours after the last, restarts the run's clock. Takes each path literally, never as a glob, and diffs its bytes, never a textconv, though a file git's attributes mark binary still diffs as binary; refuses one with no change, one holding a newline, a repository with no commit yet, a directory, an untracked symlink to one, an untracked one inside a nested repository, one inside .git, one not relative to the root as git prints it, and a <dir> holding another root's checkpoint files.",
	"checkpoint gate":             "The Stop hook: block, once per turn, a turn whose reply claims done after changing files since the prompt's snapshot, unless a checkpoint is recorded or open, the skill ran that turn, the reply names both a quality and a prose pass, or the paths are opted out; nothing with the checkpoint_gate option off.",
	"checkpoint hash":             "Print the fingerprint of the working tree's changed paths, a symlink hashed by its link text as git does, to compare with a freeze's.",
	"checkpoint log":              "Read a checkpoint's or review's record on stdin, refuse one the stats would misread, and append it with its date, HEAD, repository and, for a checkpoint, duration since the freeze that opened the run. A review, scope mr or local-branch, leaves an open checkpoint run's clock running.",
	"checkpoint optout":           "Exempt the paths matching each glob from the checkpoint gate for this session; refuses a glob matching an arbitrary path, such as * or **, or over half the repository's tracked and untracked paths.",
	"checkpoint record":           "Mark what this session's open run froze as reviewed, as its last freeze saw it, and end the run; refuses with no open run, or when a frozen path moved since that freeze.",
	"checkpoint snapshot":         "The UserPromptSubmit hook: save the working tree's state at the turn's first prompt, the baseline the gate compares against.",
	"checkpoint stats":            "What the log's checkpoints found and which stage found it since --since, 30 days back by default; then review runs apart, with how often the user skipped their findings and what the filter dropped.",
	"config get":                  "One option's value: the override for the owner, or the profile where the option varies by profile, else the global value, else the default. A config.json that does not parse, or holds a known option of the wrong kind, reads as defaults, said on stderr.",
	"config list":                 "Each option's value, where it comes from and what it does, and any stored key no option takes or set for an axis its option does not vary by.",
	"config set":                  "Store an option's value in config.json, globally, for --owner, or for --profile where the option varies by profile. Refuses inside a Claude Code or omp session.",
	"config unset":                "Remove a global value, or the override of --owner or --profile, so the next level down applies. Refuses inside a Claude Code or omp session.",
	"context":                     "The project's live notes and pending handoffs, with no budget.",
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
	"owner add":                   "List a new owner in owner-map.json.",
	"owner add-path":              "Map a directory and everything under it to a listed owner, printing the projects that change owner.",
	"owner add-project":           "Map a project to a listed owner, ahead of any path rule, printing the projects that change owner.",
	"owner remove-path":           "Drop a path rule, printing the projects that change owner.",
	"owner remove-project":        "Drop a project entry, printing the projects that change owner.",
	"plan check":                  "A plan's warnings, each with its line: a blocker done, missing, left undone by a closed plan, or in another repository's plan that cannot be reached, with the reason, a blocked: list it cannot read, a blocker cycle, a ticked item with an open blocker, a checkbox or inbox line it reads no item from, an unknown front matter key, a created or after: date it cannot read, an after: date passed, an as of line past 14 days, an inbox item past 7 days or undated, an open action with no name or no done when line, a name another plan holds, a line citing a note id, a session UUID or an ele show of an id that ele resolves (every one when the index cannot be read), readiness to close, the closing action ticked while another action is open or the inbox holds items; with no path, every active plan. Exits 1 when any plan it checks has a warning, does not parse or cannot be read; a plan it cannot read or parse is named and the next one checked; an active plan missing from the checkout is not a warning.",
	"plan done":                   "Close active plans once their last item is done; given a closed plan with no readable record, store its item names from its file or last commit.",
	"plan list":                   "Active plans for the project, newest first.",
	"plan show":                   "A plan's counts, previous item, blocked items and next item; with no path, the project's active plan.",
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
	"session-start":               "Print the SessionStart block and start a background sync.",
	"show":                        "A session's entries, or the discussion a note came from.",
	"stats":                       "Index counts and disk use.",
	"status":                      "Data directory, the last sync and what it skipped, whether a sync is running, the owner here, the options off their defaults, plugins and the sync log.",
	"subagent-model":              "Read a PreToolUse hook's input on a subagent launch and, for an ele agent whose model_ option is set for the session's profile, print the launch's input with that model: on a launch naming no model, or for ele:review-reader on one naming a model, as /ele:review's Conventions and Spec reviewers do. Prints nothing otherwise, so the launch runs as it would.",
	"stop-check":                  "Read a Stop hook's input. Block once per stretch between checkpoints, and again an hour after the ask when work happened since, to ask for notes on unproposed work, and suggest /compact or /ele:wrap once per 100k of context past the compact_hint_at option, unless it is 0; ask for no notes with the notes_ask option off. With --replay, print for each Stop of the archived main transcripts with a line in the window whether the hook as built would ask for notes, and why not when it would not.",
	"sync":                        "Archive new transcripts and update the index.",
	"ticket claims":               "Flag open GitHub tickets labelled wayfinder:map that grant themselves execution, and wayfinder:task tickets naming a source path; with numbers, only those tickets.",
	"ticket corpus":               "Write each ticket of a map or a list, or each Actions and Inbox item of one or more plans, twice, whitespace collapsed and raw, with a manifest of keys and hashes and a table of each ticket's blockers; with --compare, read a ticket back after a write.",
	"ticket ledger":               "With record, append a line per audited item carrying the hash of the text the audit read, refusing the whole set on a key or method the audit did not read or run; with rulings, print each earlier ruling on a manifest item and whether its text has changed since.",
	"usage":                       "Tool calls, injected bytes and tokens across sessions, main and subagents.",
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
