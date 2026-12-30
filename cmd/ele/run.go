package main

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/nicolaspearson/claude-ephant/internal/atomicfile"
	"github.com/nicolaspearson/claude-ephant/internal/datadir"
	"github.com/nicolaspearson/claude-ephant/internal/harness"
	"github.com/nicolaspearson/claude-ephant/internal/redact"
	ledger "github.com/nicolaspearson/claude-ephant/internal/run"
)

const (
	noPeerOnAnotherProfile = ", and a session reaches no peer on another profile"
	runTabVariable         = "ELE_RUN_TAB"
	runVariable            = "ELE_RUN"
)

var errNoRun = errors.New("no run")

var waitPass = time.Second

type resolvedRun struct {
	directory string
	id        string
	state     ledger.State
}

type severalRuns []resolvedRun

func runsCommand(ctx context.Context, args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) int {
	subcommands := map[string]func(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int{
		"abort":    abortRun,
		"action":   actionRun,
		"align":    alignRun,
		"aligned":  alignedRun,
		"answer":   answerRun,
		"close":    closeRun,
		"commit":   commitRun,
		"confirm":  confirmRun,
		"digest":   digestRun,
		"done":     doneRun,
		"hold":     holdRun,
		"left":     leftRun,
		"mode":     modeRun,
		"next":     nextRun,
		"note":     noteRun,
		"overturn": overturnRun,
		"passed":   passedRun,
		"queue":    queueRun,
		"release":  releaseRun,
		"report":   reportRun,
		"spawn":    spawnRun,
		"start":    startRun,
		"status":   statusRun,
		"tab":      showTab,
		"wait":     waitRun,
	}
	if len(args) > 0 && args[0] == "hook" {
		return runHook(args[1:], stdin, stdout, stderr)
	}
	if len(args) == 0 || subcommands[args[0]] == nil {
		return misuse("run", args, stdout, stderr)
	}
	return subcommands[args[0]](ctx, args[1:], stdout, stderr)
}

func abortRun(_ context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("run abort", stderr)
	id := flags.String("run", "", "the run to abort, instead of this checkout's one live run")
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	resolved, err := coordinatorRun("abort", *id)
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	marked := 0
	for _, tab := range resolved.state.Tabs {
		if !tab.Live() {
			continue
		}
		if err = ledger.Append(resolved.directory, ledger.Event{Kind: ledger.EventGone, Reason: ledger.EventAbort, Tab: tab.ID}); err != nil {
			fmt.Fprintf(stderr, "ele: %v\n", err)
			return 1
		}
		marked++
	}
	if err = ledger.Append(resolved.directory, ledger.Event{Kind: ledger.EventAbort}); err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	markEnded(resolved, stderr)
	fmt.Fprintf(stdout, "Aborted run %s: %s marked gone.\n", resolved.id, plural(marked, "tab", "tabs"))
	return 0
}

// A run marked ended is passed by with its ledger unread, so the search does not grow with every run ever made.
func allLiveRuns(dataDirectory string) ([]resolvedRun, error) {
	ids, err := ledger.List(dataDirectory)
	if err != nil {
		return nil, err
	}
	var live []resolvedRun
	for _, id := range ids {
		directory := ledger.Directory(dataDirectory, id)
		if ledger.EndMarked(directory) {
			continue
		}
		events, readErr := ledger.Read(directory)
		if readErr != nil {
			return nil, readErr
		}
		if state := ledger.Fold(events); state.Spec != "" && state.Live() {
			live = append(live, resolvedRun{directory: directory, id: id, state: state})
		}
	}
	return live, nil
}

func answered(question ledger.Question) string {
	if question.Open() {
		return "open"
	}
	answer := fmt.Sprintf("answered by %s: %s", question.By, question.Answer)
	if !question.Delivered {
		answer += ", undelivered"
	}
	switch {
	case question.Provisional():
		answer += ", provisional"
	case question.Settled == ledger.EventConfirm:
		answer += ", confirmed"
	case question.Settled == ledger.EventOverturn:
		answer += ", overturned"
	}
	return answer
}

func answerRun(_ context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("run answer", stderr)
	by := flags.String("by", ledger.ByUser, "who answers: user, or auto-pilot")
	cite := flags.String("cite", "", "the id of the spec's requirement or decision that settles the answer")
	id := flags.String("run", "", "the run the question is in, instead of this checkout's one live run")
	arguments, err := parseInterspersed(flags, args)
	answer := oneLine(strings.Join(arguments[min(1, len(arguments)):], " "))
	if err != nil || answer == "" || *by != ledger.ByUser && *by != ledger.ByAutoPilot {
		return rejectCall(flags, err, stdout, stderr)
	}
	fail := func(failure error) int {
		fmt.Fprintf(stderr, "ele: %v\n", failure)
		return 1
	}
	resolved, err := coordinatorRun("answer", *id)
	if err != nil {
		return fail(err)
	}
	resolved, unlock, err := lockRun(resolved)
	if err != nil {
		return fail(err)
	}
	defer unlock()
	if *by == ledger.ByAutoPilot && resolved.state.Mode != ledger.ModeAutoPilot {
		return fail(fmt.Errorf("auto-pilot is off for run %s", resolved.id))
	}
	at := slices.IndexFunc(resolved.state.Questions, func(question ledger.Question) bool { return question.ID == arguments[0] })
	switch {
	case at < 0 && slices.ContainsFunc(resolved.state.Actions, func(action ledger.Action) bool { return action.ID == arguments[0] }):
		return fail(fmt.Errorf("%s is an action, which only the user settles: ele run action done %s closes it on their word", arguments[0], arguments[0]))
	case at < 0:
		return fail(fmt.Errorf("run %s has no question %s", resolved.id, arguments[0]))
	}
	asked := resolved.state.Questions[at]
	if !asked.Open() {
		return fail(fmt.Errorf("%s is already answered: %s", asked.ID, asked.Answer))
	}
	asker := resolved.state.Tabs[slices.IndexFunc(resolved.state.Tabs, func(tab ledger.Tab) bool { return tab.ID == asked.Tab })]
	if !asker.Live() {
		return fail(fmt.Errorf("tab %s, which asked %s, is %s", asker.ID, asked.ID, asker.State))
	}
	if *by == ledger.ByAutoPilot {
		if err = autoPilotMay(resolved.state, asked, answer, *cite); err != nil {
			return fail(err)
		}
	}
	if err = ledger.Append(resolved.directory, ledger.Event{Answer: answer, By: *by, Cite: *cite, ID: asked.ID, Kind: ledger.EventAnswer}); err != nil {
		return fail(err)
	}
	fmt.Fprintf(stdout, "Answered %s; ring %s so tab %s reads it.\n", asked.ID, asker.Peer, asker.ID)
	return 0
}

func caller() string {
	session, tab := harness.SessionID(os.Getenv), os.Getenv(runTabVariable)
	switch {
	case tab != "":
		return "tab " + tab
	case session != "":
		return "session " + session[:min(8, len(session))]
	}
	return "terminal"
}

// A coordinator's command is refused only in a tab, so the user can run it from a terminal.
func coordinatorRun(subcommand string, id string) (resolvedRun, error) {
	if os.Getenv(runTabVariable) != "" {
		return resolvedRun{}, fmt.Errorf("run %s is the coordinator's; a tab reports and asks", subcommand)
	}
	return liveRun(id)
}

func doneRun(_ context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("run done", stderr)
	id := flags.String("run", "", "the run to end, instead of this checkout's one live run")
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	resolved, err := coordinatorRun("done", *id)
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	if live := liveTabs(resolved.state); len(live) > 0 {
		fmt.Fprintf(stderr, "ele: run %s has live tabs: %s; close them, or ele run abort\n", resolved.id, strings.Join(live, ", "))
		return 1
	}
	if awaiting := resolved.state.Provisional(); len(awaiting) > 0 {
		ids := make([]string, len(awaiting))
		for at, question := range awaiting {
			ids[at] = question.ID
		}
		fmt.Fprintf(stderr, "ele: run %s has auto-pilot answers neither confirmed nor overturned: %s\n", resolved.id, strings.Join(ids, ", "))
		return 1
	}
	unanswered, err := unansweredPlans(resolved.state)
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	if len(unanswered) > 0 {
		// Recorded so the commits short of a boundary fall due: the run's end is the last boundary.
		if resolved.state.EndTried < len(resolved.state.Landed) {
			if err = ledger.Append(resolved.directory, ledger.Event{Kind: ledger.EventEndTried, Landed: len(resolved.state.Landed)}); err != nil {
				fmt.Fprintf(stderr, "ele: %v\n", err)
				return 1
			}
		}
		fmt.Fprintf(stderr, "ele: run %s has commits no alignment verdict answers for, tied to %s; ele run align --run %s opens their passes\n", resolved.id, strings.Join(unanswered, ", "), resolved.id)
		return 1
	}
	if err = ledger.Append(resolved.directory, ledger.Event{Kind: ledger.EventDone}); err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	markEnded(resolved, stderr)
	fmt.Fprintf(stdout, "Run %s is done.\n", resolved.id)
	return 0
}

// Only the run's last-listed coordinator: an earlier one's place was taken already. No run tab's end is recorded,
// since a tab coordinates no run.
func endCoordinator(dataDirectory string, session string, reason string) error {
	if session == "" || reason == "" || os.Getenv(runVariable) != "" {
		return nil
	}
	live, err := allLiveRuns(dataDirectory)
	if err != nil {
		return err
	}
	for _, resolved := range live {
		if lastCoordinator(resolved.state).Session != session {
			continue
		}
		if err = ledger.Append(resolved.directory, ledger.Event{Kind: ledger.EventCoordinatorEnd, Reason: reason, Session: session}); err != nil {
			return err
		}
	}
	return nil
}

func failRun(stderr io.Writer, failure error) int {
	fmt.Fprintf(stderr, "%s\n", redact.Redact("ele: "+failure.Error()))
	return 1
}

func lastCoordinator(state ledger.State) ledger.Coordinator {
	if len(state.Coordinators) == 0 {
		return ledger.Coordinator{}
	}
	return state.Coordinators[len(state.Coordinators)-1]
}

// "" where ele cannot tell: plain claude or a wrapper takes the login shell's profile, ele does not guess what a relative
// directory resolves against, and an env option it does not read may take an argument.
func launcherProfile(launcher string, defaultProfile string) string {
	words := strings.Fields(launcher)
	if len(words) == 0 || filepath.Base(words[0]) != "env" {
		return ""
	}
	profileDirectory := ""
	for at := 1; at < len(words); at++ {
		word := words[at]
		if (word == "-u" || word == "--unset") && at+1 < len(words) {
			at++
			word = "--unset=" + words[at]
		}
		switch {
		case word == "-" || word == "-i" || word == "--ignore-environment" || word == "-uCLAUDE_CONFIG_DIR" || word == "--unset=CLAUDE_CONFIG_DIR":
			profileDirectory = defaultProfile
		case word == "--" || strings.HasPrefix(word, "-u") || strings.HasPrefix(word, "--unset="):
		case strings.HasPrefix(word, "-"):
			return ""
		case strings.HasPrefix(word, "CLAUDE_CONFIG_DIR="):
			profileDirectory = ""
			if value := strings.TrimPrefix(word, "CLAUDE_CONFIG_DIR="); filepath.IsAbs(value) {
				profileDirectory = realPath(value)
			}
		case !assignment.MatchString(word):
			return profileDirectory
		}
	}
	return profileDirectory
}

func leftRuling(tab ledger.Tab) string {
	if !tab.LeftRuled {
		return ""
	}
	return ", left " + cmp.Or(strings.Join(tab.Left, ", "), "nothing")
}

func liveRun(id string) (resolvedRun, error) {
	dataDirectory, err := datadir.Path()
	if err != nil {
		return resolvedRun{}, err
	}
	resolved, err := resolveRun(dataDirectory, id)
	if err == nil && !resolved.state.Live() {
		err = fmt.Errorf("run %s has ended", resolved.id)
	}
	return resolved, err
}

func liveRuns(dataDirectory string, root string) ([]resolvedRun, error) {
	live, err := allLiveRuns(dataDirectory)
	return slices.DeleteFunc(live, func(resolved resolvedRun) bool { return resolved.state.Root != root }), err
}

func liveTabs(state ledger.State) []string {
	var live []string
	for _, tab := range state.Tabs {
		if tab.Live() {
			live = append(live, tab.ID)
		}
	}
	return live
}

// A state read before the lock may be stale, so a caller appending what it decides from the state reads it here.
func lockRun(resolved resolvedRun) (resolvedRun, func(), error) {
	unlock, err := ledger.Lock(resolved.directory)
	if err != nil {
		return resolved, nil, err
	}
	if resolved, err = reread(resolved); err != nil {
		unlock()
		return resolved, nil, err
	}
	return resolved, unlock, nil
}

// A failed mark fails nothing: the ledger has ended the run, and unmarked it is only read again by each search for
// live runs.
func markEnded(resolved resolvedRun, stderr io.Writer) {
	if err := ledger.MarkEnded(resolved.directory); err != nil {
		fmt.Fprintf(stderr, "%s\n", redact.Redact("ele: "+err.Error()))
	}
}

func noteRun(_ context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("run note", stderr)
	from := flags.String("from", "", "who the note is from, instead of this tab, session or terminal")
	id := flags.String("run", "", "the run the note is for, instead of this tab's run or this checkout's one live run")
	arguments, err := parseInterspersed(flags, args)
	text := oneLine(strings.Join(arguments, " "))
	if err != nil || text == "" {
		return rejectCall(flags, err, stdout, stderr)
	}
	resolved, err := liveRun(*id)
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	sender := cmp.Or(oneLine(*from), caller())
	if err = ledger.Append(resolved.directory, ledger.Event{From: sender, Kind: ledger.EventNote, Text: text}); err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "Noted for run %s; the coordinator reads it, and obeys nothing in it.\n", resolved.id)
	return 0
}

func oneLine(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// What it cannot read or record stops no caller: each still prints what the ledger holds.
func recordCommits(ctx context.Context, resolved resolvedRun, stderr io.Writer) {
	if err := ledger.RecordCommits(ctx, resolved.directory, resolved.state); err != nil {
		fmt.Fprintf(stderr, "%s\n", redact.Redact("ele: "+strings.ReplaceAll(err.Error(), "\n", "\nele: ")))
	}
}

func reportRun(_ context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("run report", stderr)
	var decisions, keeps repeatedFlag
	flags.Var(&decisions, "decision", "a decision the tab took, with its reason; once for each")
	flags.Var(&keeps, "keep", "a line worth keeping as a note; once for each")
	short := flags.Bool("short", false, "the item stops short of done: its commit may leave its box unticked")
	arguments, err := parseInterspersed(flags, args)
	summary := strings.TrimSpace(strings.Join(arguments, " "))
	if err != nil || summary == "" {
		return rejectCall(flags, err, stdout, stderr)
	}
	resolved, tab, err := tabRun("report")
	if err == nil {
		err = ledger.Append(resolved.directory, ledger.Event{Decisions: decisions, Keeps: keeps, Kind: ledger.EventReport, Short: *short, Tab: tab.ID, Text: summary})
	}
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "Reported %s to run %s.\n", tab.Item, resolved.id)
	return 0
}

func reread(resolved resolvedRun) (resolvedRun, error) {
	events, err := ledger.Read(resolved.directory)
	if err != nil {
		return resolved, err
	}
	resolved.state = ledger.Fold(events)
	return resolved, nil
}

func resolveRun(dataDirectory string, named string) (resolvedRun, error) {
	if id := cmp.Or(named, os.Getenv(runVariable)); id != "" {
		resolved := resolvedRun{directory: ledger.Directory(dataDirectory, id), id: id}
		// An id is one directory name under runs/, so --run reads nothing outside it and no file beside the runs.
		if info, statErr := os.Stat(resolved.directory); id != filepath.Base(id) || strings.HasPrefix(id, ".") || statErr == nil && !info.IsDir() {
			return resolved, fmt.Errorf("%w %s", errNoRun, id)
		}
		events, err := ledger.Read(resolved.directory)
		if err != nil {
			return resolved, err
		}
		if resolved.state = ledger.Fold(events); resolved.state.Spec == "" {
			return resolved, fmt.Errorf("%w %s", errNoRun, id)
		}
		return resolved, nil
	}
	root, err := checkoutRoot()
	if err != nil {
		return resolvedRun{}, err
	}
	live, err := liveRuns(dataDirectory, root)
	switch {
	case err != nil:
		return resolvedRun{}, err
	case len(live) == 0:
		return resolvedRun{}, errors.New("no live run here; --run <id> names one")
	case len(live) > 1:
		return resolvedRun{}, severalRuns(live)
	}
	return live[0], nil
}

func resumeOn(profileDirectory string, defaultProfile string) string {
	start := "env CLAUDE_CONFIG_DIR=" + shellQuote(profileDirectory) + " claude"
	if profileDirectory == defaultProfile {
		start = "env -u CLAUDE_CONFIG_DIR claude"
	}
	return ": resume from a session started with " + start
}

func runHeadline(resolved resolvedRun) string {
	state := resolved.state
	headline := fmt.Sprintf("Run %s of %s: %s, %s live", resolved.id, state.Ref, state.Mode, plural(len(liveTabs(state)), "tab", "tabs"))
	if state.Launcher != ledger.DefaultLauncher {
		headline += ", launcher " + state.Launcher
	}
	if !state.Live() {
		headline += ", ended by " + state.Ended
	}
	return headline + "."
}

// With no tab bound there is no transcript to read: only the launcher says where the first tab lands.
func sameProfileAsLauncher(resolved resolvedRun) error {
	coordinator, defaultProfile, err := sessionProfile()
	if err != nil {
		return err
	}
	launcher := launcherProfile(resolved.state.Launcher, defaultProfile)
	if launcher == "" || launcher == coordinator {
		return sameProfileAsTabs(resolved)
	}
	return fmt.Errorf("run %s's launcher %s starts tabs on %s, another Claude profile than this session's %s%s%s",
		resolved.id, resolved.state.Launcher, launcher, coordinator, noPeerOnAnotherProfile, resumeOn(launcher, defaultProfile))
}

// As of 2026-12-17 (Claude Code 2.1.345) a session reaches peers only on its own CLAUDE_CONFIG_DIR: a coordinator on
// another profile rings no tab.
func sameProfileAsTabs(resolved resolvedRun) error {
	coordinator, defaultProfile, err := sessionProfile()
	if err != nil {
		return err
	}
	byProfile := map[string][]string{}
	count := 0
	for _, tab := range resolved.state.Tabs {
		if profileDirectory := transcriptProfile(tab.Transcript); tab.Live() && profileDirectory != "" && profileDirectory != coordinator {
			byProfile[profileDirectory] = append(byProfile[profileDirectory], tab.ID)
			count++
		}
	}
	if count == 0 {
		return nil
	}
	profiles := slices.Sorted(maps.Keys(byProfile))
	parts := make([]string, 0, len(profiles))
	for _, profileDirectory := range profiles {
		parts = append(parts, strings.Join(byProfile[profileDirectory], ", ")+" on "+profileDirectory)
	}
	tabs := "tabs on another Claude profile"
	switch {
	case count == 1:
		tabs = "a tab on another Claude profile"
	case len(profiles) > 1:
		tabs = "tabs on other Claude profiles"
	}
	message := fmt.Sprintf("run %s has %s than this session's %s (%s)%s", resolved.id, tabs, coordinator, strings.Join(parts, "; "), noPeerOnAnotherProfile)
	if len(profiles) == 1 {
		message += resumeOn(profiles[0], defaultProfile)
	}
	return errors.New(message)
}

func sessionProfile() (string, string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", "", err
	}
	defaultProfile := realPath(filepath.Join(home, ".claude"))
	directory := os.Getenv("CLAUDE_CONFIG_DIR")
	if directory == "" {
		return defaultProfile, defaultProfile, nil
	}
	if directory, err = filepath.Abs(directory); err != nil {
		return "", "", err
	}
	return realPath(directory), defaultProfile, nil
}

func (s severalRuns) Error() string {
	ids := make([]string, len(s))
	for at, resolved := range s {
		ids[at] = resolved.id
	}
	return fmt.Sprintf("several live runs here: %s; --run <id> names one", strings.Join(ids, ", "))
}

func short(sha string) string {
	return sha[:min(7, len(sha))]
}

func showTab(_ context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("run tab", stderr)
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	resolved, tab, err := tabRun("tab")
	if err != nil {
		// One answer whatever the cause: a skill asks only whether it runs in a tab.
		fmt.Fprintln(stderr, "ele: not a run tab")
		return 1
	}
	line := fmt.Sprintf("Run %s tab %s: item %s of %s; %s", resolved.id, tab.ID, tab.Item, cmp.Or(tab.Path, strings.Join(tab.Paths, " ")), resolved.state.Mode)
	if !tab.Writes {
		line += "; read-only"
	}
	fmt.Fprintln(stdout, line)
	return 0
}

func startRun(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("run start", stderr)
	launcher := flags.String("launcher", "", "the command that starts each tab's session, instead of claude")
	pluginDirectory := flags.String("plugin-dir", "", "a plugin directory each tab's session loads")
	arguments, err := parseInterspersed(flags, args)
	if err != nil || len(arguments) != 1 {
		return rejectCall(flags, err, stdout, stderr)
	}
	if os.Getenv(runVariable) != "" {
		return failRun(stderr, errors.New("a run tab starts no run"))
	}
	session := harness.SessionID(os.Getenv)
	if session == "" {
		return failRun(stderr, fmt.Errorf("%s is unset", harness.SessionVariable(os.Getenv)))
	}
	root, err := checkoutRoot()
	if err != nil {
		return failRun(stderr, err)
	}
	relative, err := planPath(root, arguments[0])
	if err != nil {
		return failRun(stderr, err)
	}
	if _, err = readSpec(root, relative); err != nil {
		return failRun(stderr, err)
	}
	named := false
	flags.Visit(func(set *flag.Flag) { named = named || set.Name == "launcher" })
	words := strings.Fields(*launcher)
	command := strings.Join(words, " ")
	// The scan drops an operator, a redirect, a comment and a quote without a trace, and a later step hands the words
	// to Rex as arguments: only a first command the scan read exactly as written, whole, is safe to keep.
	if scan, ok := scanShell(command); named && (!ok || len(scan.commands) == 0 || assignment.MatchString(scan.commands[0][0]) || !slices.Equal(scan.commands[0], words) || slices.ContainsFunc(words, func(word string) bool { return strings.ContainsAny(word, "$~*?[{") })) {
		return failRun(stderr, errors.New("--launcher takes one command and its arguments, with no quoting and no other shell syntax, and no variable, ~ or glob, which nothing expands: env NAME=value <command> sets a variable, and a wrapper script carries an argument holding a space or a quote"))
	}
	if *pluginDirectory != "" {
		if *pluginDirectory, err = filepath.Abs(*pluginDirectory); err != nil {
			return failRun(stderr, err)
		}
	}
	scope, code, err := projectNotes(ctx, "", "")
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return code
	}
	ref := scope.project + ":" + relative
	// Held from the search for a live run to the new run's start event, so two starts at once neither share an id
	// nor open two runs of one spec.
	unlock, err := atomicfile.Lock(filepath.Join(scope.dataDirectory, "runs", ".lock"))
	if err != nil {
		return failRun(stderr, err)
	}
	defer unlock()
	live, err := liveRuns(scope.dataDirectory, root)
	if err != nil {
		return failRun(stderr, err)
	}
	if at := slices.IndexFunc(live, func(resolved resolvedRun) bool { return resolved.state.Ref == ref }); at >= 0 {
		resumed := live[at]
		if named && command != resumed.state.Launcher {
			return failRun(stderr, fmt.Errorf("run %s was started with launcher %s", resumed.id, resumed.state.Launcher))
		}
		if err = sameProfileAsTabs(resumed); err != nil {
			return failRun(stderr, err)
		}
		if !resumed.state.Coordinates(session) {
			if err = ledger.Append(resumed.directory, ledger.Event{Kind: ledger.EventCoordinator, Session: session}); err != nil {
				return failRun(stderr, err)
			}
		}
		fmt.Fprintf(stdout, "Resumed run %s of %s.\n", resumed.id, ref)
		return 0
	}
	if profileDirectory := os.Getenv("CLAUDE_CONFIG_DIR"); profileDirectory != "" && !named {
		// A relative directory would resolve in each tab's own checkout.
		if absolute, absErr := filepath.Abs(profileDirectory); absErr == nil {
			profileDirectory = absolute
		}
		return failRun(stderr, fmt.Errorf("CLAUDE_CONFIG_DIR is set, and no tab of the run is given it: pass --launcher \"env CLAUDE_CONFIG_DIR=%s claude\" for this profile's, a wrapper script where the directory holds a space, or --launcher claude for the login shell's", profileDirectory))
	}
	id := ledger.NewID(planBase(relative), ledger.Clock(), func(candidate string) bool {
		_, statErr := os.Lstat(ledger.Directory(scope.dataDirectory, candidate))
		return statErr == nil
	})
	directory := ledger.Directory(scope.dataDirectory, id)
	err = ledger.Append(directory, ledger.Event{Kind: ledger.EventStart, Launcher: command, PluginDir: *pluginDirectory, Ref: ref, Root: root, Spec: relative})
	if err == nil {
		err = ledger.Append(directory, ledger.Event{Kind: ledger.EventCoordinator, Session: session})
	}
	if err != nil {
		return failRun(stderr, err)
	}
	fmt.Fprintf(stdout, "Started run %s of %s; ele run status prints it.\n", id, ref)
	return 0
}

func statusRun(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("run status", stderr)
	id := flags.String("run", "", "the run to print, instead of this tab's run or this checkout's one live run")
	only := flags.String("tab", "", "print this tab's report, decisions and keep lines, and its questions with their options, instead of the run")
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	dataDirectory, err := datadir.Path()
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	resolved, err := resolveRun(dataDirectory, *id)
	var out strings.Builder
	var several severalRuns
	if errors.As(err, &several) {
		// One tab is one run's: which of several is not guessed.
		if *only != "" {
			return failRun(stderr, several)
		}
		for _, live := range several {
			fmt.Fprintln(&out, runHeadline(live))
		}
		fmt.Fprint(stdout, redact.Redact(out.String()))
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	if *only != "" {
		tab := resolved.state.Tab(*only)
		if tab == nil {
			return failRun(stderr, fmt.Errorf("run %s has no tab %s", resolved.id, *only))
		}
		writeRunTab(&out, resolved, *tab)
		fmt.Fprint(stdout, redact.Redact(out.String()))
		return 0
	}
	if resolved.state.Live() {
		recordCommits(ctx, resolved, stderr)
		if resolved, err = withStopEnds(resolved); err != nil {
			fmt.Fprintf(stderr, "ele: %v\n", err)
			return 1
		}
	}
	fmt.Fprintln(&out, runHeadline(resolved))
	owed, err := writeRunSections(&out, resolved.state)
	if err != nil {
		fmt.Fprintf(stderr, "%s\n", redact.Redact("ele: alignment is not printed: "+err.Error()))
	}
	writeRunOpen(&out, resolved, owed)
	writeRunNotes(&out, resolved.state.Notes)
	fmt.Fprint(stdout, redact.Redact(out.String()))
	return 0
}

func tabRun(subcommand string) (resolvedRun, ledger.Tab, error) {
	notATab := fmt.Errorf("run %s is a run tab's; this session is not one", subcommand)
	id := os.Getenv(runTabVariable)
	if os.Getenv(runVariable) == "" {
		return resolvedRun{}, ledger.Tab{}, notATab
	}
	resolved, err := liveRun("")
	if err != nil {
		return resolved, ledger.Tab{}, err
	}
	tab := liveTab(resolved.state, id)
	if session := harness.SessionID(os.Getenv); tab == nil || session == "" || session != tab.Session {
		return resolved, ledger.Tab{}, notATab
	}
	return resolved, *tab, nil
}

func tabState(tab ledger.Tab) string {
	switch {
	case tab.State == ledger.TabPermission && tab.Asks != "":
		return fmt.Sprintf("%s (%s)", tab.State, tab.Asks)
	case tab.Background:
		return tab.State + " (its own launch out)"
	}
	return tab.State
}

// An unreadable data directory or ledger reads as no other writer in the checkout.
func tabWritesIn(session string, root string) bool {
	dataDirectory, err := datadir.Path()
	if err != nil {
		return false
	}
	live, err := allLiveRuns(dataDirectory)
	if err != nil {
		return false
	}
	return slices.ContainsFunc(live, func(resolved resolvedRun) bool {
		return resolved.state.Coordinates(session) && slices.ContainsFunc(resolved.state.Tabs, func(tab ledger.Tab) bool {
			return tab.Writes && tab.Live() && tab.Checkout == root
		})
	})
}

func transcriptProfile(transcript string) string {
	for directory := filepath.Dir(transcript); directory != filepath.Dir(directory); directory = filepath.Dir(directory) {
		if filepath.Base(directory) == "projects" {
			return realPath(filepath.Dir(directory))
		}
	}
	return ""
}

// With no wait armed, nothing a tab records reaches the coordinator.
func unarmedWaits(dataDirectory string, session string) (string, error) {
	live, err := allLiveRuns(dataDirectory)
	if err != nil {
		return "", err
	}
	var lines []string
	for _, resolved := range live {
		tabs := liveTabs(resolved.state)
		if len(tabs) == 0 || !resolved.state.Coordinates(session) {
			continue
		}
		release, free, lockErr := ledger.TryWait(resolved.directory)
		if lockErr != nil {
			return "", lockErr
		}
		if !free {
			continue
		}
		release()
		lines = append(lines, fmt.Sprintf("Run %s has %s and no ele run wait armed: ele run wait --run %s, run in the background, wakes this session when a tab records something.", resolved.id, plural(len(tabs), "live tab", "live tabs"), resolved.id))
	}
	return strings.Join(lines, "\n"), nil
}

func waitRun(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("run wait", stderr)
	limit := flags.String("for", "", "return with nothing new after this long, as 90s or 10m, instead of waiting on")
	id := flags.String("run", "", "the run to wait on, instead of this checkout's one live run")
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	within, _ := time.ParseDuration(*limit)
	if *limit != "" && within <= 0 {
		fmt.Fprintf(stderr, "ele: --for takes a time like 90s or 10m, not %q\n", *limit)
		return 2
	}
	resolved, err := coordinatorRun("wait", *id)
	if err != nil {
		return failRun(stderr, err)
	}
	unlock, held, err := ledger.TryWait(resolved.directory)
	if err != nil {
		return failRun(stderr, err)
	}
	if !held {
		return failRun(stderr, fmt.Errorf("a wait is armed for run %s", resolved.id))
	}
	defer unlock()
	started := time.Now()
	var events []ledger.Event
	var reader ledger.StopReader
	for pass := 0; ; pass++ {
		if events, err = ledger.Read(resolved.directory); err != nil {
			return failRun(stderr, err)
		}
		state := ledger.Fold(events)
		if state.Ended != "" {
			fmt.Fprintf(stdout, "Run %s has ended.\n", resolved.id)
			return 0
		}
		appended := pass%5 == 0
		if appended {
			// ele run status names what it cannot read or record; a wait goes on with the tabs it can.
			_ = ledger.RecordCommits(ctx, resolved.directory, state)
		}
		for _, tab := range state.Tabs {
			if tab.State != ledger.TabStopped {
				continue
			}
			outcome, ended := reader.StopOutcome(tab)
			if !ended {
				continue
			}
			if err = ledger.Append(resolved.directory, outcome); err != nil {
				return failRun(stderr, err)
			}
			appended = true
		}
		if appended {
			if events, err = ledger.Read(resolved.directory); err != nil {
				return failRun(stderr, err)
			}
			state = ledger.Fold(events)
		}
		var closed []ledger.Line
		var marks []ledger.Event
		// Worded once the ledger holds the closes: closing an align tab can change what is due.
		closedAt := map[int]ledger.Tab{}
		for _, tab := range state.Tabs {
			if !closable(state, tab) {
				continue
			}
			var closeErr error
			if closeErr, err = closeTab(ctx, resolved.directory, tab); err != nil {
				return failRun(stderr, err)
			}
			if closeErr != nil {
				if line, mark, tell := ledger.Unclosed(state, tab, closeErr, ledger.Clock()); tell {
					closed, marks = append(closed, line), append(marks, mark)
				}
				continue
			}
			closedAt[len(closed)] = tab
			closed = append(closed, ledger.Line{})
		}
		if len(closed) > 0 {
			if events, err = ledger.Read(resolved.directory); err != nil {
				return failRun(stderr, err)
			}
		}
		if len(closedAt) > 0 {
			alignmentDue := anyDue(ledger.Fold(events))
			for at, tab := range closedAt {
				closed[at] = ledger.Closed(resolved.id, tab, alignmentDue)
			}
		}
		wake := ledger.Attention(resolved.directory, resolved.id, events, ledger.Clock())
		if lines := append(wake.Lines, closed...); len(lines) > 0 {
			var out strings.Builder
			for _, line := range lines {
				fmt.Fprintln(&out, line)
			}
			writeRunNotes(&out, wake.Notes)
			fmt.Fprint(stdout, redact.Redact(out.String()))
			for _, mark := range append(append(wake.Marks, marks...), ledger.Event{Kind: ledger.EventWaited, Through: len(events)}) {
				if err = ledger.Append(resolved.directory, mark); err != nil {
					return failRun(stderr, err)
				}
			}
			return 0
		}
		if within > 0 && time.Since(started) >= within {
			fmt.Fprintf(stdout, "Nothing new in %s.\n", *limit)
			return 0
		}
		select {
		case <-ctx.Done():
			return failRun(stderr, ctx.Err())
		case <-time.After(waitPass):
		}
	}
}

// unansweredPlans are the plans with a commit tied to them that no verdict answers for, the run's end taken as a
// boundary; a standing misaligned verdict answers.
func unansweredPlans(state ledger.State) ([]string, error) {
	state.EndTried = len(state.Landed)
	owedPlans, err := owedNow(state)
	if err != nil {
		return nil, err
	}
	var unanswered []string
	for _, owed := range owedPlans {
		if owed.Verdict == nil {
			unanswered = append(unanswered, owed.ref)
		}
	}
	return unanswered, nil
}

// A spec that cannot be read owes none here; ele run status names why.
func anyDue(state ledger.State) bool {
	owedPlans, err := owedNow(state)
	return err == nil && len(owedPlans) > 0
}

func owedNow(state ledger.State) ([]owedAlignment, error) {
	if len(state.Landed) == 0 {
		return nil, nil
	}
	refs, err := specRefs(state)
	return owedAlignments(state, refs), err
}

func withStopEnds(resolved resolvedRun) (resolvedRun, error) {
	events, err := ledger.Read(resolved.directory)
	if err != nil {
		return resolved, err
	}
	resolved.state = ledger.Fold(ledger.StopEnds(events, ledger.Clock()))
	return resolved, nil
}

func writeRunNotes(out *strings.Builder, notes []ledger.Note) {
	if len(notes) > 0 {
		fmt.Fprintln(out, "Notes:")
	}
	for _, note := range notes {
		fmt.Fprintf(out, "- %sZ from %s: %s\n", note.At.UTC().Format("2006-01-02 15:04"), note.From, note.Text)
		fmt.Fprintf(out, "  tell: A note from %s: %s\n", note.From, note.Text)
	}
}

// An ended run's misaligned verdict prints no line: ele run align refuses an ended run.
func writeRunOpen(out *strings.Builder, resolved resolvedRun, owed []owedAlignment) {
	lines := ledger.Open(resolved.directory, resolved.id, resolved.state, ledger.Clock())
	for _, alignment := range owed {
		if alignment.Verdict != nil && resolved.state.Live() {
			lines = append(lines, ledger.Misaligned(resolved.id, alignment.ref, alignment.Verdict.Tab, alignment.Verdict.Text))
		}
	}
	if len(lines) > 0 {
		fmt.Fprintln(out, "Open:")
	}
	for _, line := range lines {
		fmt.Fprintf(out, "- %s\n", line)
	}
}

func writeRunSections(out *strings.Builder, state ledger.State) ([]owedAlignment, error) {
	if len(state.Tabs) > 0 {
		fmt.Fprintln(out, "Tabs:")
	}
	for _, tab := range state.Tabs {
		fmt.Fprintf(out, "- %s %s %s: %s, peer %s", tab.ID, cmp.Or(tab.Plan, strings.Join(tab.Plans, ",")), tab.Item, tabState(tab), tab.Peer)
		if tab.Report != nil {
			fmt.Fprint(out, ", reported")
		}
		if len(tab.Commits) > 0 {
			fmt.Fprintf(out, ", %s", plural(len(tab.Commits), "commit", "commits"))
		}
		outside := 0
		for _, commit := range tab.Commits {
			if commit.Outside() {
				outside++
			}
		}
		if outside > 0 {
			fmt.Fprintf(out, ", %d outside ele run commit", outside)
		}
		if tab.CommitRefused != "" {
			fmt.Fprint(out, ", commit refused")
		}
		fmt.Fprint(out, leftRuling(tab))
		for _, question := range state.Questions {
			if question.Tab == tab.ID && question.Open() {
				fmt.Fprintf(out, ", %s open", question.ID)
			}
		}
		fmt.Fprintln(out)
	}
	if len(state.Questions) > 0 {
		fmt.Fprintln(out, "Questions:")
	}
	for _, question := range state.Questions {
		fmt.Fprintf(out, "- %s %s: %s (%s)\n", question.ID, question.Tab, question.Text, answered(question))
	}
	writeRunActions(out, state)
	owed, err := owedNow(state)
	writeRunAlignment(out, owed)
	return owed, err
}

// Labels print as the ledger holds them, (Recommended) included: the coordinator relays them unchanged, and ele run
// commit matches the picker's record against them.
func writeRunTab(out *strings.Builder, resolved resolvedRun, tab ledger.Tab) {
	fmt.Fprintf(out, "Tab %s of run %s: %s %s, %s, peer %s%s.\n", tab.ID, resolved.id, cmp.Or(tab.Plan, strings.Join(tab.Plans, ",")), tab.Item, tabState(tab), tab.Peer, leftRuling(tab))
	if tab.Report != nil {
		fmt.Fprintf(out, "Report:\n%s\n", tab.Report.Text)
		if len(tab.Report.Decisions) > 0 {
			fmt.Fprintln(out, "Decisions:")
		}
		for _, decision := range tab.Report.Decisions {
			fmt.Fprintf(out, "- %s\n", decision)
		}
		if len(tab.Report.Keeps) > 0 {
			fmt.Fprintln(out, "Keep lines:")
		}
		for _, keep := range tab.Report.Keeps {
			fmt.Fprintf(out, "- %s\n", keep)
		}
	}
	if len(tab.Commits) > 0 {
		fmt.Fprintln(out, "Commits:")
	}
	for _, commit := range tab.Commits {
		fmt.Fprintf(out, "- %s %s", short(commit.SHA), commit.Subject)
		if commit.Outside() {
			fmt.Fprint(out, " (made outside ele run commit)")
		}
		fmt.Fprintln(out)
	}
	if tab.CommitRefused != "" {
		fmt.Fprintf(out, "Commit refused: ele %s\n", tab.CommitRefused)
	}
	titled := false
	for _, question := range resolved.state.Questions {
		if question.Tab != tab.ID {
			continue
		}
		if !titled {
			fmt.Fprintln(out, "Questions:")
			titled = true
		}
		fmt.Fprintf(out, "- %s (%s): %s\n", question.ID, answered(question), question.Text)
		if question.Header != "" {
			fmt.Fprintf(out, "  header: %s\n", question.Header)
		}
		if question.MultiSelect {
			fmt.Fprintln(out, "  multi-select: the user may pick several")
		}
		for _, option := range question.Options {
			fmt.Fprintf(out, "  option: %s\n", option.Label)
			if option.Description != "" {
				fmt.Fprintf(out, "    %s\n", oneLine(option.Description))
			}
		}
	}
}
