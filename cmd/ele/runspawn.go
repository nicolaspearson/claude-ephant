package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nicolaspearson/claude-ephant/internal/harness"
	"github.com/nicolaspearson/claude-ephant/internal/plan"
	"github.com/nicolaspearson/claude-ephant/internal/redact"
	ledger "github.com/nicolaspearson/claude-ephant/internal/run"
	"github.com/nicolaspearson/claude-ephant/internal/spec"
)

const (
	runDenyVariable     = "ELE_RUN_DENY"
	runReadOnlyVariable = "ELE_RUN_READONLY"
)

var runLauncher ledger.Launcher = ledger.Rex{}

type owedPackage struct {
	group plan.Group
	ref   string
}

// tabGate is a run whose spec is ready to run, with what spawn and next read to place a tab.
type tabGate struct {
	// others holds, by checkout, the refusal naming a live tab another live run has there.
	others map[string]string
	parsed spec.Spec
	resolvedRun
	states map[string]spec.PlanState
}

type tabOpening struct {
	checkout string
	deny     []string
	item     string
	path     string
	remotes  []string
}

// A tab still owed an answer stays open, whatever else it has finished: closing it would lose the question.
func closable(state ledger.State, tab ledger.Tab) bool {
	return tab.Closable() && !state.Awaiting(tab.ID)
}

func closeRun(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("run close", stderr)
	id := flags.String("run", "", "the run the tab is in, instead of this checkout's one live run")
	arguments, err := parseInterspersed(flags, args)
	if err != nil || len(arguments) != 1 {
		return rejectCall(flags, err, stdout, stderr)
	}
	resolved, err := coordinatorRun("close", *id)
	if err != nil {
		return failRun(stderr, err)
	}
	// A commit made since the last status or wait is not in the ledger yet.
	_ = ledger.RecordCommits(ctx, resolved.directory, resolved.state)
	events, err := ledger.Read(resolved.directory)
	if err != nil {
		return failRun(stderr, err)
	}
	state := ledger.Fold(events)
	tab := liveTab(state, arguments[0])
	if tab == nil {
		return failRun(stderr, fmt.Errorf("run %s has no live tab %s", resolved.id, arguments[0]))
	}
	// The user's to close, never the wait's. A tab stopped beside a launch of its own reads working, not idle, until ele
	// run commit commits it.
	onTheirWord := tab.Writes && (tab.State == ledger.TabIdle || tab.Background) && (tab.CommittedShort() || tab.CommittedOutside())
	switch {
	case (tab.Closable() || onTheirWord) && state.Awaiting(tab.ID):
		return failRun(stderr, fmt.Errorf("%s has a question whose answer it has not been given", tab.ID))
	case tab.Closable() || onTheirWord:
	case tab.Writes:
		return failRun(stderr, fmt.Errorf("%s is not reported, committed and idle", tab.ID))
	default:
		return failRun(stderr, fmt.Errorf("%s is not idle with a verdict recorded for each of its plans", tab.ID))
	}
	windowErr, err := closeTab(ctx, resolved.directory, *tab)
	if err != nil {
		return failRun(stderr, err)
	}
	if windowErr != nil {
		return failRun(stderr, fmt.Errorf("%s is recorded closed, but its window would not close: %w", tab.ID, windowErr))
	}
	fmt.Fprintf(stdout, "Closed %s.\n", tab.ID)
	return 0
}

// Recorded closed first: closing the window fires the session's SessionEnd, which then finds the tab not live and
// records no gone.
func closeTab(ctx context.Context, directory string, tab ledger.Tab) (windowErr error, err error) {
	if err = ledger.Append(directory, ledger.Event{Kind: ledger.EventClosed, Tab: tab.ID}); err != nil {
		return nil, err
	}
	return closeWindow(ctx, tab), nil
}

// A tab with no window, which only a ledger written by hand holds, has none to close.
func closeWindow(ctx context.Context, tab ledger.Tab) error {
	if tab.Window == "" {
		return nil
	}
	return runLauncher.Close(ctx, tab.Window)
}

func leftRun(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("run left", stderr)
	id := flags.String("run", "", "the run the tab is in, instead of this checkout's one live run")
	arguments, err := parseInterspersed(flags, args)
	if err != nil || len(arguments) < 1 {
		return rejectCall(flags, err, stdout, stderr)
	}
	resolved, err := coordinatorRun("left", *id)
	if err != nil {
		return failRun(stderr, err)
	}
	tab, paths := resolved.state.Tab(arguments[0]), arguments[1:]
	switch {
	case tab == nil:
		return failRun(stderr, fmt.Errorf("run %s has no tab %s", resolved.id, arguments[0]))
	case !tab.Writes:
		return failRun(stderr, fmt.Errorf("%s only reads, so it leaves nothing", tab.ID))
	case tab.Live():
		return failRun(stderr, fmt.Errorf("%s is live: what it leaves is ruled on once it is closed or gone", tab.ID))
	}
	for _, path := range paths {
		if !filepath.IsLocal(path) {
			return failRun(stderr, fmt.Errorf("%s is not a path inside %s", path, tab.Checkout))
		}
		// A mistyped name would otherwise rule that the tab left nothing.
		changed, changedErr := ledger.Changed(ctx, tab.Checkout, path)
		if changedErr != nil {
			return failRun(stderr, changedErr)
		}
		if changed == 0 {
			return failRun(stderr, fmt.Errorf("%s is not changed in %s, so the tab cannot have left it", path, tab.Checkout))
		}
	}
	if err = ledger.Append(resolved.directory, ledger.Event{Kind: ledger.EventLeft, Paths: paths, Tab: tab.ID}); err != nil {
		return failRun(stderr, err)
	}
	if len(paths) == 0 {
		fmt.Fprintf(stdout, "Recorded that %s left nothing in %s: no changed path there holds a tab.\n", tab.ID, tab.Checkout)
		return 0
	}
	pronoun := "it is"
	if len(paths) > 1 {
		pronoun = "one is"
	}
	fmt.Fprintf(stdout, "Recorded that %s left %s in %s: no tab opens there while %s changed.\n", tab.ID, strings.Join(paths, ", "), tab.Checkout, pronoun)
	return 0
}

func nextRun(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("run next", stderr)
	id := flags.String("run", "", "the run to read, instead of this checkout's one live run")
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	gate, err := openGate(ctx, "next", *id)
	if err != nil {
		fmt.Fprintf(stderr, "%s\n", redact.Redact("ele: "+err.Error()))
		return 1
	}
	var out strings.Builder
	for _, listed := range gate.parsed.Plans {
		opening, refusal, none := gate.free(ctx, gate.state, listed)
		if refusal != "" || none != "" {
			fmt.Fprintf(&out, "%s: %s\n", listed.Ref(), refusal+none)
			continue
		}
		fmt.Fprintf(&out, "%s: %s would take tab %s in %s\n", listed.Ref(), opening.item, nextTab(gate.state), opening.checkout)
	}
	if owed, is := gate.owedPass(gate.state); is {
		fmt.Fprintf(&out, "Package %s of %s, to test locally:\n", owed.group.Name, owed.ref)
		for _, step := range owed.group.Steps {
			fmt.Fprintf(&out, "  %s\n", step)
		}
	}
	fmt.Fprint(stdout, redact.Redact(out.String()))
	return 0
}

func nextTab(state ledger.State) string {
	return fmt.Sprintf("t%d", len(state.Tabs)+1)
}

// openGate refuses what no tab of the run can open under, in the order ele run spawn names them.
func openGate(ctx context.Context, subcommand string, id string) (tabGate, error) {
	resolved, err := coordinatorRun(subcommand, id)
	if err != nil {
		return tabGate{}, err
	}
	gate := tabGate{others: map[string]string{}, resolvedRun: resolved}
	if harness.Current(os.Getenv) == harness.Omp {
		return gate, fmt.Errorf("run %s needs a Claude Code coordinator: the commit's yes is read from Claude Code's picker record and a tab is rung with SendMessage, and omp has neither", subcommand)
	}
	if words := strings.Fields(resolved.state.Launcher); len(words) > 0 && filepath.Base(words[0]) == harness.Omp {
		return gate, fmt.Errorf("launcher %s starts omp, and omp tabs are not built", resolved.state.Launcher)
	}
	root, err := checkoutRoot()
	if err != nil {
		return gate, err
	}
	if root != resolved.state.Root {
		return gate, fmt.Errorf("run %s is of a spec in %s; ele run %s runs there", resolved.id, resolved.state.Root, subcommand)
	}
	notReady := fmt.Errorf("%s is not ready to run; ele spec check --run %s lists why", resolved.state.Spec, resolved.state.Spec)
	if gate.parsed, err = readSpec(root, resolved.state.Spec); err != nil {
		return gate, err
	}
	if len(gate.parsed.ReadyToPlan()) > 0 {
		return gate, notReady
	}
	scope, _, err := projectNotes(ctx, "", "")
	if err != nil {
		return gate, err
	}
	var problems []spec.Problem
	if gate.states, problems, err = runProblems(ctx, root, scope, resolved.state.Spec, gate.parsed); err != nil {
		return gate, err
	}
	if len(problems) > 0 {
		return gate, notReady
	}
	ids, err := ledger.List(scope.dataDirectory)
	if err != nil {
		return gate, err
	}
	for _, other := range ids {
		events, readErr := ledger.Read(ledger.Directory(scope.dataDirectory, other))
		if readErr != nil {
			return gate, readErr
		}
		state := ledger.Fold(events)
		for _, tab := range state.Tabs {
			if other != resolved.id && state.Live() && tab.Live() && gate.others[tab.Checkout] == "" {
				gate.others[tab.Checkout] = fmt.Sprintf("run %s has live tab %s in %s", other, tab.ID, tab.Checkout)
			}
		}
	}
	gate.state.Ties, gate.state.Waits = planTies(gate.parsed, gate.states), planWaits(gate.parsed, gate.states)
	return gate, nil
}

func passedRun(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("run passed", stderr)
	id := flags.String("run", "", "the run the package is in, instead of this checkout's one live run")
	arguments, err := parseInterspersed(flags, args)
	if err != nil || len(arguments) < 2 {
		return rejectCall(flags, err, stdout, stderr)
	}
	ref, group := arguments[0], strings.Join(arguments[1:], " ")
	if group == "" {
		return rejectCall(flags, nil, stdout, stderr)
	}
	gate, err := openGate(ctx, "passed", *id)
	if err != nil {
		return failRun(stderr, err)
	}
	if !slices.ContainsFunc(gate.parsed.Plans, func(listed spec.Plan) bool { return listed.Ref() == ref }) {
		return failRun(stderr, fmt.Errorf("%s lists no plan %s", gate.state.Spec, ref))
	}
	items, done := gate.states[ref].Parsed.GroupItems(group)
	switch {
	case len(items) == 0:
		return failRun(stderr, fmt.Errorf("%s has no group %s holding an item but the closing action", ref, group))
	case !done:
		return failRun(stderr, fmt.Errorf("package %s of %s has items not done, and a pass is for a finished package", group, ref))
	}
	resolved, unlock, err := lockRun(gate.resolvedRun)
	if err != nil {
		return failRun(stderr, err)
	}
	defer unlock()
	if resolved.state.Passed(ref, group, items) {
		return failRun(stderr, fmt.Errorf("package %s of %s is already passed for its items", group, ref))
	}
	if err = ledger.Append(resolved.directory, ledger.Event{Group: group, Items: items, Kind: ledger.EventPassed, Plan: ref}); err != nil {
		return failRun(stderr, err)
	}
	fmt.Fprint(stdout, redact.Redact(fmt.Sprintf("Passed package %s of %s: ele run next goes on past it.\n", group, ref)))
	return 0
}

// A done item's blocked: line ties too: it built on what it waited for.
func planTies(parsed spec.Spec, states map[string]spec.PlanState) map[string][]string {
	tied := map[string]map[string]bool{}
	for _, listed := range parsed.Plans {
		// A delivered plan has no file left to judge, so no commit makes it due.
		if !states[listed.Ref()].Delivered {
			tied[listed.Ref()] = map[string]bool{}
		}
	}
	tie := func(one string, other string) {
		if one != other && tied[one] != nil && tied[other] != nil {
			tied[one][other], tied[other][one] = true, true
		}
	}
	for _, one := range parsed.Plans {
		for _, other := range parsed.Plans {
			if one.Project == other.Project {
				tie(one.Ref(), other.Ref())
			}
		}
		for _, item := range states[one.Ref()].Parsed.Actions {
			for _, edge := range item.Edges {
				tie(one.Ref(), cmp.Or(edge.Project, one.Project)+"/"+cmp.Or(edge.Plan, one.Name))
			}
		}
	}
	for _, group := range parsed.Lockstep {
		for _, one := range group.Members {
			for _, other := range group.Members {
				tie(one.Project+"/"+one.Plan, other.Project+"/"+other.Plan)
			}
		}
	}
	ties := map[string][]string{}
	for ref, others := range tied {
		ties[ref] = slices.Sorted(maps.Keys(others))
	}
	return ties
}

// Open items only: a done item waits on nothing, though its blocked: line still ties.
func planWaits(parsed spec.Spec, states map[string]spec.PlanState) map[string][]string {
	waits := map[string][]string{}
	for _, one := range parsed.Plans {
		for _, item := range states[one.Ref()].Parsed.Actions {
			if item.Done {
				continue
			}
			for _, edge := range item.Edges {
				ref := cmp.Or(edge.Project, one.Project) + "/" + cmp.Or(edge.Plan, one.Name)
				if ref != one.Ref() && !slices.Contains(waits[ref], edge.Name) {
					waits[ref] = append(waits[ref], edge.Name)
				}
			}
		}
	}
	for ref := range waits {
		slices.Sort(waits[ref])
	}
	return waits
}

func spawnRun(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("run spawn", stderr)
	id := flags.String("run", "", "the run to open the tab in, instead of this checkout's one live run")
	arguments, err := parseInterspersed(flags, args)
	if err != nil || len(arguments) != 1 {
		return rejectCall(flags, err, stdout, stderr)
	}
	gate, err := openGate(ctx, "spawn", *id)
	if err != nil {
		return failRun(stderr, err)
	}
	at := slices.IndexFunc(gate.parsed.Plans, func(listed spec.Plan) bool { return listed.Ref() == arguments[0] })
	if at < 0 {
		return failRun(stderr, fmt.Errorf("%s lists no plan %s", gate.state.Spec, arguments[0]))
	}
	// Held from choosing the tab's id to its spawn event, so two spawns at once neither share an id nor a checkout.
	locked, unlock, err := gate.lock()
	if err != nil {
		return failRun(stderr, err)
	}
	defer unlock()
	ref := gate.parsed.Plans[at].Ref()
	opening, refusal, none := gate.free(ctx, locked.state, gate.parsed.Plans[at])
	switch {
	case refusal != "":
		return failRun(stderr, errors.New(refusal))
	case none != "":
		return failRun(stderr, fmt.Errorf("%s: %s", ref, none))
	}
	base, err := ledger.Head(ctx, opening.checkout)
	if err != nil {
		return failRun(stderr, err)
	}
	tab := nextTab(locked.state)
	prompt := fmt.Sprintf("/ele:plan run tab %s of run %s: pick up %s in %s.", tab, gate.id, opening.item, opening.path)
	opened, err := gate.openTab(ctx, locked, ledger.Event{Base: base, Checkout: opening.checkout, Deny: opening.deny, Item: opening.item, Path: opening.path, Plan: ref, Tab: tab, Writes: true}, prompt)
	if err != nil {
		return failRun(stderr, err)
	}
	peer := opened.Peer
	fmt.Fprint(stdout, redact.Redact(fmt.Sprintf("Spawned %s for %s %s in %s: peer %s.\n", tab, ref, opening.item, opening.checkout, peer)))
	return 0
}

func (gate tabGate) denied(project string) []string {
	deny := []string{}
	for _, other := range gate.parsed.Plans {
		if other.Project != project {
			continue
		}
		for _, glob := range other.Deny {
			if !slices.Contains(deny, glob) {
				deny = append(deny, glob)
			}
		}
	}
	return deny
}

// free gives the item a new writing tab would take for the plan and where, or why none opens: refusal for the
// checkout's state, none for a plan with no item to take.
func (gate tabGate) free(ctx context.Context, state ledger.State, listed spec.Plan) (opening tabOpening, refusal string, none string) {
	started := gate.states[listed.Ref()]
	opening = tabOpening{checkout: started.Checkout, deny: gate.denied(listed.Project), path: started.Path}
	if started.Delivered {
		return opening, "", "delivered, closed with every named item done"
	}
	// One package waiting on the user's test stops every plan, so the run's tabs drain and nothing moves while they test.
	if owed, is := gate.owedPass(state); is {
		return opening, fmt.Sprintf("package %s of %s waits on the user's pass; ele run passed %s %s records it", owed.group.Name, owed.ref, owed.ref, owed.group.Name), ""
	}
	if refusal = gate.held(ctx, state, opening.checkout); refusal != "" {
		return opening, refusal, ""
	}
	// A plan another plan's boundary commit may have overtaken takes no new item until a read-only tab says it still holds, its
	// plan file is edited after a misaligned finding, or the user rules.
	if owed, is := due(state, listed.Ref()); is && owed.Verdict != nil {
		return opening, fmt.Sprintf("%s is misaligned: %s; its plan changes or the user rules first", listed.Ref(), owed.Verdict.Text), ""
	} else if is {
		return opening, fmt.Sprintf("%s is due an alignment pass after %s; ele run align opens it", listed.Ref(), short(owed.Commit)), ""
	}
	next, found := started.Parsed.Next()
	switch {
	case !found && started.Parsed.Counts().Blocked > 0:
		return opening, "", "every open item is blocked"
	case !found:
		return opening, "", "every item is done"
	case next.Name == "":
		return opening, "", "its next item has no name, as a closing action has none, and a tab takes a named item"
	}
	// Packages run in file order: Next skips a held item, so one in an earlier group would let the run start a later one.
	first := started.Parsed.Actions[slices.IndexFunc(started.Parsed.Actions, func(action plan.Item) bool { return !action.Done })]
	switch {
	case next.Group == first.Group:
	case first.Group == "":
		return opening, "", fmt.Sprintf("%s, above the first group heading, cannot start yet, and packages run in order", cmp.Or(first.Name, first.Title))
	default:
		return opening, "", fmt.Sprintf("package %s holds %s, which cannot start yet, and packages run in order", first.Group, cmp.Or(first.Name, first.Title))
	}
	opening.item = next.Name
	return opening, "", ""
}

// held is why no writing tab opens in the checkout, empty where one may.
func (gate tabGate) held(ctx context.Context, state ledger.State, checkout string) string {
	if other := gate.others[checkout]; other != "" {
		return other
	}
	var last *ledger.Tab
	for at, tab := range state.Tabs {
		if tab.Checkout != checkout || !tab.Writes {
			continue
		}
		if tab.Live() {
			return fmt.Sprintf("tab %s is writing in %s; one writing tab per checkout", tab.ID, tab.Checkout)
		}
		last = &state.Tabs[at]
	}
	// An ended tab writes nothing more, so only what the user ruled it left can still be its own.
	var left []string
	if last != nil && last.LeftRuled {
		if len(last.Left) == 0 {
			return ""
		}
		left = last.Left
	}
	changed, err := ledger.Changed(ctx, checkout, left...)
	if err != nil {
		return err.Error()
	}
	return unsettled(last, changed, checkout)
}

// lockRun's state holds the ties last recorded; the plan files may have moved since.
func (gate tabGate) lock() (resolvedRun, func(), error) {
	locked, unlock, err := lockRun(gate.resolvedRun)
	locked.state.Ties, locked.state.Waits = gate.state.Ties, gate.state.Waits
	return locked, unlock, err
}

// openTab launches the tab the event describes and records it; a window left with no spawn event is closed.
func (gate tabGate) openTab(ctx context.Context, resolved resolvedRun, event ledger.Event, prompt string) (ledger.Event, error) {
	if err := sameProfileAsLauncher(resolved); err != nil {
		return event, err
	}
	remotes, err := ledger.Remotes(ctx, event.Checkout)
	if err != nil {
		return event, err
	}
	launch, err := tabLaunch(resolved, event.Tab, tabOpening{checkout: event.Checkout, deny: event.Deny, remotes: remotes}, event.Writes, prompt)
	if err != nil {
		return event, err
	}
	launched, err := runLauncher.Open(ctx, launch)
	if err == nil {
		event.Block, event.Kind, event.Peer, event.Window = launched.Block, ledger.EventSpawn, launch.Label, launched.Window
		// After the launch, so a refusal or a failed launch writes no ties.
		if err = gate.recordTies(resolved); err == nil {
			err = ledger.Append(resolved.directory, event)
		}
	}
	if err != nil && launched.Window != "" {
		// A window with no spawn event holds a session no guard judges and no command closes.
		if closeErr := runLauncher.Close(ctx, launched.Window); closeErr != nil {
			err = fmt.Errorf("%w; and its window %s would not close: %w", err, launched.Window, closeErr)
		}
	}
	return event, err
}

// owedPass is the first package, in the spec's plan order, that waits on the user's pass: a plan group whose items, but
// the closing action, are done, one of them committed by this run, with no pass for those items since the run last
// committed one of them. A group finished before the run owes none, nor does a one-item group with no test steps, such
// as a walk's, whose item's tick on the user's evidence is its pass.
func (gate tabGate) owedPass(state ledger.State) (owedPackage, bool) {
	for _, listed := range gate.parsed.Plans {
		started := gate.states[listed.Ref()]
		if started.Delivered {
			continue
		}
		for _, group := range started.Parsed.Groups {
			items, done := started.Parsed.GroupItems(group.Name)
			if len(group.Steps) == 0 && len(items) == 1 {
				continue
			}
			committed := slices.ContainsFunc(state.Tabs, func(tab ledger.Tab) bool {
				return tab.Plan == listed.Ref() && slices.Contains(items, tab.Item) && tab.Committed()
			})
			if len(items) > 0 && done && committed && !state.Passed(listed.Ref(), group.Name, items) {
				return owedPackage{group: group, ref: listed.Ref()}, true
			}
		}
	}
	return owedPackage{}, false
}

// recordTies keeps the gate's ties, where they changed, for the readers that parse no plan file.
func (gate tabGate) recordTies(locked resolvedRun) error {
	events, err := ledger.Read(locked.directory)
	if err != nil {
		return err
	}
	recorded := ledger.Fold(events)
	if maps.EqualFunc(gate.state.Ties, recorded.Ties, slices.Equal) && maps.EqualFunc(gate.state.Waits, recorded.Waits, slices.Equal) {
		return nil
	}
	return ledger.Append(locked.directory, ledger.Event{Kind: ledger.EventTies, Ties: gate.state.Ties, Waits: gate.state.Waits})
}

// tabLaunch builds a tab's launch: the run's launcher, named for SendMessage, under the run's variables and the git
// block. Nothing here reads ELE_RUN_DENY or ELE_RUN_READONLY: the hooks take both from the ledger, and the
// variables tell the session and its scripts what the tab is.
func tabLaunch(resolved resolvedRun, tab string, opening tabOpening, writes bool, prompt string) (ledger.Launch, error) {
	denied, err := json.Marshal(opening.deny)
	if err != nil {
		return ledger.Launch{}, err
	}
	peer := "ele-" + resolved.id + "-" + tab
	words := strings.Fields(resolved.state.Launcher)
	launch := ledger.Launch{
		Arguments:   append(words, "-n", peer),
		Directory:   opening.checkout,
		Environment: append([]string{runVariable + "=" + resolved.id, runTabVariable + "=" + tab, runDenyVariable + "=" + string(denied)}, ledger.GitBlock(opening.remotes...)...),
		Label:       peer,
	}
	if !writes {
		launch.Environment = append(launch.Environment, runReadOnlyVariable+"=1")
	}
	// A tab starts from the login shell's environment, where a data directory set only for this session is unset.
	if home := os.Getenv("ELE_HOME"); home != "" {
		launch.Environment = append(launch.Environment, "ELE_HOME="+home)
	}
	// A launcher's own --model wins: which of two --model flags Claude Code takes is not checked. The option is read in
	// the coordinator's profile: spawn and align run in its session, whatever profile the launcher gives the tab.
	if !slices.ContainsFunc(words, func(word string) bool { return word == "--model" || strings.HasPrefix(word, "--model=") }) {
		model, err := profileModel("run_tab_model")
		if err != nil {
			return ledger.Launch{}, err
		}
		if model != "" {
			launch.Arguments = append(launch.Arguments, "--model", model)
		}
	}
	if resolved.state.PluginDir != "" {
		launch.Arguments = append(launch.Arguments, "--plugin-dir", resolved.state.PluginDir)
	}
	launch.Arguments = append(launch.Arguments, "--", prompt)
	return launch, nil
}

func unsettled(last *ledger.Tab, changed int, checkout string) string {
	// No changed path, or none the user ruled the tab left: nothing a commit is still owed for.
	if last == nil || changed == 0 {
		return ""
	}
	// The coordinator matches both endings.
	wayPast := "or ele run left " + last.ID + " records what the tab left"
	rulesAgain := "or ele run left " + last.ID + " rules again"
	var refusal string
	switch {
	case last.CommittedShort() && !last.Committed():
		refusal = fmt.Sprintf("%s was committed short of done, and %s left uncommitted in %s; settle them first, %s", last.Item, plural(changed, "changed path is", "changed paths are"), checkout, wayPast)
	// A tab closed over a commit ele run commit did not make was closed on the user's word that its item is committed.
	case last.State == ledger.TabClosed && last.CommittedOutside():
	case last.Report != nil && !last.Committed():
		refusal = fmt.Sprintf("%s is reported and not committed in %s; commit it, %s", last.Item, checkout, wayPast)
	case last.State == ledger.TabGone:
		refusal = fmt.Sprintf("%s is dirty and tab %s, which worked there, is gone: %s; settle them first, %s", checkout, last.ID, plural(changed, "changed path", "changed paths"), wayPast)
	}
	// The user has ruled already: asking again would ask at every wake.
	if refusal == "" || !last.LeftRuled {
		return refusal
	}
	ruled := fmt.Sprintf("%s: the user ruled tab %s left %s", last.Item, last.ID, strings.Join(last.Left, ", "))
	if len(last.Left) == 1 {
		return fmt.Sprintf("%s, and it is still changed in %s; commit or discard it, %s", ruled, checkout, rulesAgain)
	}
	return fmt.Sprintf("%s, and %s still in %s; commit or discard them, %s", ruled, plural(changed, "changed path under them is", "changed paths under them are"), checkout, rulesAgain)
}
