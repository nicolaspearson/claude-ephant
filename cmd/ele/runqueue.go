package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/nicolaspearson/claude-ephant/internal/redact"
	ledger "github.com/nicolaspearson/claude-ephant/internal/run"
	"github.com/nicolaspearson/claude-ephant/internal/spec"
)

const (
	alignItem     = "alignment"
	alignOneOff   = "align-"
	foreignCommit = "foreign: not this run's"
)

var (
	actionKinds = []string{"approval", "deploy", "message"}
	plainWord   = regexp.MustCompile(`^[A-Za-z0-9_@%+=:,./-]+$`)
)

type owedAlignment struct {
	ledger.Alignment
	ref string
}

type runCheckout struct {
	path    string
	project string
}

func actionRun(_ context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	subcommands := map[string]func(args []string, stdout io.Writer, stderr io.Writer) int{
		"add":  addAction,
		"done": doneAction,
	}
	if len(args) == 0 || subcommands[args[0]] == nil {
		return misuse("run action", args, stdout, stderr)
	}
	return subcommands[args[0]](args[1:], stdout, stderr)
}

func addAction(args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("run action add", stderr)
	id := flags.String("run", "", "the run the action is for, instead of this checkout's one live run")
	arguments, err := parseInterspersed(flags, args)
	text := oneLine(strings.Join(arguments[min(1, len(arguments)):], " "))
	if err != nil || text == "" || !slices.Contains(actionKinds, arguments[0]) {
		return rejectCall(flags, err, stdout, stderr)
	}
	resolved, err := coordinatorRun("action", *id)
	if err != nil {
		return failRun(stderr, err)
	}
	// Held from choosing the action's id to its event, so two adds at once take two ids.
	resolved, unlock, err := lockRun(resolved)
	if err != nil {
		return failRun(stderr, err)
	}
	defer unlock()
	action := fmt.Sprintf("a%d", len(resolved.state.Actions)+1)
	if err = ledger.Append(resolved.directory, ledger.Event{Action: arguments[0], ID: action, Kind: ledger.EventAction, Text: text}); err != nil {
		return failRun(stderr, err)
	}
	fmt.Fprintf(stdout, "Action %s open until ele run action done %s.\n", action, action)
	return 0
}

func alignRun(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("run align", stderr)
	id := flags.String("run", "", "the run to open alignment tabs in, instead of this checkout's one live run")
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	gate, err := openGate(ctx, "align", *id)
	if err != nil {
		return failRun(stderr, err)
	}
	// Commits made since the last status or wait are not in the ledger yet, and a boundary among them is what makes a plan due.
	_ = ledger.RecordCommits(ctx, gate.directory, gate.state)
	// Held from reading what is due to the last spawn event, so two aligns at once open no tab twice.
	locked, unlock, err := gate.lock()
	if err != nil {
		return failRun(stderr, err)
	}
	defer unlock()
	// Ties written beside a spawn alone leave status going by stale ones, a plan delivered since included.
	if err = gate.recordTies(locked); err != nil {
		return failRun(stderr, err)
	}
	type reading struct {
		checkout string
		due      []owedAlignment
		latest   ledger.Alignment
		paths    []string
		project  string
	}
	var readings []reading
	var misaligned []spec.Plan
	// Taken now: a commit wait records while a reading tab launches can pass the verdict before its fixing tab opens.
	verdicts := map[string]string{}
	for _, listed := range gate.parsed.Plans {
		owed, is := due(locked.state, listed.Ref())
		if !is {
			continue
		}
		if owed.Verdict != nil {
			misaligned, verdicts[listed.Ref()] = append(misaligned, listed), owed.Verdict.ID
			continue
		}
		started := gate.states[listed.Ref()]
		at := slices.IndexFunc(readings, func(one reading) bool { return one.checkout == started.Checkout })
		if at < 0 {
			at, readings = len(readings), append(readings, reading{checkout: started.Checkout, latest: owed, project: listed.Project})
		}
		one := &readings[at]
		one.due, one.paths = append(one.due, owedAlignment{Alignment: owed, ref: listed.Ref()}), append(one.paths, started.Path)
		if owed.Order > one.latest.Order {
			one.latest = owed
		}
	}
	liveIn := func(checkout string, writes bool) *ledger.Tab {
		for at, tab := range locked.state.Tabs {
			if tab.Checkout == checkout && tab.Writes == writes && tab.Live() {
				return &locked.state.Tabs[at]
			}
		}
		return nil
	}
	// Counted here, under the lock and with what is due: the spawn event is appended only once the window is open, and
	// a commit a wait records in between is one the tab's prompt never named.
	landed := len(locked.state.Landed)
	var out strings.Builder
	finish := func(failure error) int {
		fmt.Fprint(stdout, redact.Redact(out.String()))
		return failRun(stderr, failure)
	}
	for _, one := range readings {
		if tab := liveIn(one.checkout, false); tab != nil {
			for _, owed := range one.due {
				// The live tab clears a plan only if it was opened to judge it, has not yet, and was opened after the
				// commit: for any other the next tab opens once this one has closed.
				if slices.Contains(tab.Unjudged(), owed.ref) && owed.Order < tab.Landed {
					fmt.Fprintf(&out, "%s: tab %s is reading in %s\n", owed.ref, tab.ID, one.checkout)
				} else {
					fmt.Fprintf(&out, "%s: waits for tab %s, reading in %s, to close\n", owed.ref, tab.ID, one.checkout)
				}
			}
			continue
		}
		tab := nextTab(locked.state)
		refs, named := make([]string, len(one.due)), make([]string, len(one.due))
		for at, owed := range one.due {
			refs[at], named[at] = owed.ref, owed.ref+" is "+one.paths[at]
		}
		// The tab is told where each commit is and each plan's ref: nothing it can run prints another project's checkout,
		// and ele run aligned takes the ref as the spec lists it.
		prompt := fmt.Sprintf("/ele:plan-audit %s run tab %s of run %s: after %s, say whether each plan still holds: %s.",
			strings.Join(one.paths, " "), tab, gate.id, passRange(locked.state.Landed, one.due), strings.Join(named, ", "))
		opened, openErr := gate.openTab(ctx, locked, ledger.Event{Checkout: one.checkout, Deny: gate.denied(one.project), Item: alignItem, Landed: landed, Paths: one.paths, Plans: refs, Tab: tab}, prompt)
		if openErr != nil {
			return finish(openErr)
		}
		fmt.Fprintf(&out, "Opened %s, read-only, to judge %s in %s after %s: peer %s.\n", tab, strings.Join(refs, ", "), one.checkout, short(one.latest.Commit), opened.Peer)
		if locked, err = reread(locked); err != nil {
			return finish(err)
		}
	}
	for _, listed := range misaligned {
		ref, started := listed.Ref(), gate.states[listed.Ref()]
		if tab := liveIn(started.Checkout, true); tab != nil {
			fmt.Fprintf(&out, "%s: its finding goes to tab %s, writing in %s, at that tab's next prompt\n", ref, tab.ID, started.Checkout)
			continue
		}
		if refusal := gate.held(ctx, locked.state, started.Checkout); refusal != "" {
			fmt.Fprintf(&out, "%s: %s\n", ref, refusal)
			continue
		}
		base, headErr := ledger.Head(ctx, started.Checkout)
		if headErr != nil {
			return finish(headErr)
		}
		count := 1
		for _, tab := range locked.state.Tabs {
			if strings.HasPrefix(tab.Item, alignOneOff) {
				count++
			}
		}
		tab := nextTab(locked.state)
		var findings []string
		if verdicts[ref] != "" {
			findings = []string{verdicts[ref]}
		}
		prompt := fmt.Sprintf("/ele:plan run tab %s of run %s: apply the alignment findings for %s, the plan only.", tab, gate.id, started.Path)
		opened, openErr := gate.openTab(ctx, locked, ledger.Event{
			Base: base, Checkout: started.Checkout, Deny: gate.denied(listed.Project), Findings: findings, Item: fmt.Sprintf("%s%d", alignOneOff, count), Path: started.Path, Plan: ref, Tab: tab, Writes: true,
		}, prompt)
		if openErr != nil {
			return finish(openErr)
		}
		fmt.Fprintf(&out, "Opened %s to apply the findings for %s in %s: peer %s.\n", tab, ref, started.Checkout, opened.Peer)
		if locked, err = reread(locked); err != nil {
			return finish(err)
		}
	}
	if out.Len() == 0 {
		fmt.Fprintln(&out, "Nothing is due.")
	}
	fmt.Fprint(stdout, redact.Redact(out.String()))
	return 0
}

func alignedRun(_ context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("run aligned", stderr)
	id := flags.String("run", "", "the run a ruled verdict is for, instead of this checkout's one live run")
	arguments, err := parseInterspersed(flags, args)
	if err != nil || len(arguments) < 2 || !slices.Contains([]string{ledger.VerdictHolds, ledger.VerdictMisaligned, ledger.VerdictRuled}, arguments[1]) {
		return rejectCall(flags, err, stdout, stderr)
	}
	ref, verdict, text := arguments[0], arguments[1], oneLine(strings.Join(arguments[2:], " "))
	// A finding with no words gives the tab that edits the plan nothing to apply.
	if verdict == ledger.VerdictMisaligned && text == "" {
		return rejectCall(flags, nil, stdout, stderr)
	}
	event := ledger.Event{Kind: ledger.EventAligned, Plan: ref, Text: text, Verdict: verdict}
	var resolved resolvedRun
	var opened int
	if verdict == ledger.VerdictRuled {
		if resolved, err = coordinatorRun("aligned ruled", *id); err != nil {
			return failRun(stderr, err)
		}
		refs, refsErr := specRefs(resolved.state)
		if refsErr != nil {
			return failRun(stderr, refsErr)
		}
		if !slices.Contains(refs, ref) {
			return failRun(stderr, fmt.Errorf("%s lists no plan %s", resolved.state.Spec, ref))
		}
	} else {
		var tab ledger.Tab
		if resolved, tab, err = tabRun("aligned " + verdict); err != nil {
			return failRun(stderr, err)
		}
		at := slices.Index(tab.Plans, ref)
		switch {
		case tab.Writes:
			return failRun(stderr, fmt.Errorf("run aligned %s is a read-only tab's; %s writes", verdict, tab.ID))
		case at < 0:
			return failRun(stderr, fmt.Errorf("%s was not opened to judge %s", tab.ID, ref))
		}
		event.Checkout, event.Tab, opened = tab.Checkout, tab.ID, tab.Landed
		if at < len(tab.Paths) {
			event.Path = tab.Paths[at]
		}
	}
	// Held from choosing the verdict's id to its event, so two verdicts at once take two ids.
	resolved, unlock, err := lockRun(resolved)
	if err != nil {
		return failRun(stderr, err)
	}
	defer unlock()
	if verdict == ledger.VerdictRuled {
		owed, is := due(resolved.state, ref)
		if !is {
			return failRun(stderr, fmt.Errorf("%s is not due an alignment pass", ref))
		}
		event.Commit, event.Landed = owed.Commit, owed.Ruled()
		event.Checkout, event.Path = placedPlan(resolved.state, ref)
	} else if at := resolved.state.Overtook(ref, opened); at >= 0 {
		// A tab answers for the commit it was opened after, whatever has landed while it read.
		event.Commit = resolved.state.Landed[at].SHA
	}
	event.Hash, event.ID = fileHash(event.Checkout, event.Path), fmt.Sprintf("v%d", len(resolved.state.Verdicts)+1)
	if err = ledger.Append(resolved.directory, event); err != nil {
		return failRun(stderr, err)
	}
	fmt.Fprintf(stdout, "Recorded %s %s for run %s.\n", ref, verdict, resolved.id)
	return 0
}

// None where the states cannot be read, which holds a lockstep group rather than releasing it. Read only from the
// run's own checkout: the plans resolve against its project.
func deliveredPlans(ctx context.Context, state ledger.State, parsed spec.Spec, stderr io.Writer) map[string]bool {
	none := func(why string) map[string]bool {
		fmt.Fprintf(stderr, "%s\n", redact.Redact("ele: no plan counted delivered for lockstep: "+why))
		return nil
	}
	root, err := checkoutRoot()
	switch {
	case err != nil:
		return none(err.Error())
	case root != state.Root:
		return none("the plans are read in " + state.Root)
	}
	scope, _, err := projectNotes(ctx, "", "")
	if err != nil {
		return none(err.Error())
	}
	states, _, err := specStates(ctx, root, scope, state.Spec, parsed)
	if err != nil {
		return none(err.Error())
	}
	delivered := map[string]bool{}
	for ref, planState := range states {
		delivered[ref] = planState.Delivered
	}
	return delivered
}

func doneAction(args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("run action done", stderr)
	id := flags.String("run", "", "the run the action is in, instead of this checkout's one live run")
	arguments, err := parseInterspersed(flags, args)
	if err != nil || len(arguments) != 1 {
		return rejectCall(flags, err, stdout, stderr)
	}
	resolved, err := coordinatorRun("action", *id)
	if err != nil {
		return failRun(stderr, err)
	}
	at := slices.IndexFunc(resolved.state.Actions, func(action ledger.Action) bool { return action.ID == arguments[0] })
	switch {
	case at < 0:
		return failRun(stderr, fmt.Errorf("run %s has no action %s", resolved.id, arguments[0]))
	case resolved.state.Actions[at].Done:
		return failRun(stderr, fmt.Errorf("%s is already done", arguments[0]))
	}
	if err = ledger.Append(resolved.directory, ledger.Event{ID: arguments[0], Kind: ledger.EventActionDone}); err != nil {
		return failRun(stderr, err)
	}
	fmt.Fprintf(stdout, "Action %s is done.\n", arguments[0])
	return 0
}

// due is the alignment the plan is still owed. A misaligned verdict stands only while the plan file is as the verdict
// read it: the edit that answers the finding is what clears it, and a file that cannot be read, then or now, is no
// edit.
func due(state ledger.State, ref string) (ledger.Alignment, bool) {
	owed, is := state.Alignment(ref)
	if is && owed.Verdict != nil && owed.Verdict.Hash != "" {
		if current := fileHash(owed.Verdict.Checkout, owed.Verdict.Path); current != "" && current != owed.Verdict.Hash {
			return ledger.Alignment{}, false
		}
	}
	return owed, is
}

// fileHash is the file's sha256, empty for one that cannot be read: a verdict on such a plan stands until the
// coordinator rules.
func fileHash(checkout string, path string) string {
	if checkout == "" || path == "" {
		return ""
	}
	content, err := os.ReadFile(filepath.Join(checkout, filepath.FromSlash(path)))
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

func heldFor(reason string) string {
	if reason == "" {
		return ""
	}
	return ": " + reason
}

func holdRun(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("run hold", stderr)
	id := flags.String("run", "", "the run whose queue the commit is in, instead of this checkout's one live run")
	arguments, err := parseInterspersed(flags, args)
	if err != nil || len(arguments) == 0 || arguments[0] == "" {
		return rejectCall(flags, err, stdout, stderr)
	}
	resolved, err := coordinatorRun("hold", *id)
	if err != nil {
		return failRun(stderr, err)
	}
	checkout, sha, err := runCommit(ctx, resolved, arguments[0])
	if err != nil {
		return failRun(stderr, err)
	}
	if reason, held := resolved.state.Holds[sha]; held {
		return failRun(stderr, fmt.Errorf("%s is already held%s", short(sha), heldFor(reason)))
	}
	if err = ledger.Append(resolved.directory, ledger.Event{Checkout: checkout, Commit: sha, Kind: ledger.EventHold, Reason: oneLine(strings.Join(arguments[1:], " "))}); err != nil {
		return failRun(stderr, err)
	}
	fmt.Fprint(stdout, redact.Redact(fmt.Sprintf("Held %s in %s: nothing from it on is pushable until ele run release %s.\n", short(sha), checkout, short(sha))))
	return 0
}

func owedAlignments(state ledger.State, refs []string) []owedAlignment {
	var owed []owedAlignment
	for _, ref := range refs {
		if alignment, is := due(state, ref); is {
			owed = append(owed, owedAlignment{Alignment: alignment, ref: ref})
		}
	}
	return owed
}

// placedPlan is where the ledger places the plan's file: a tab opened for the plan names it. Empty where none has been.
func placedPlan(state ledger.State, ref string) (checkout string, path string) {
	for _, tab := range state.Tabs {
		if at := slices.Index(tab.Plans, ref); at >= 0 && at < len(tab.Paths) {
			return tab.Checkout, tab.Paths[at]
		}
		if tab.Plan == ref && tab.Path != "" {
			return tab.Checkout, tab.Path
		}
	}
	return "", ""
}

// passRange names the commits a pass over these plans answers for, in the order recorded, a checkout's together.
func passRange(landed []ledger.Landed, owedPlans []owedAlignment) string {
	answers := map[string]bool{}
	for _, owed := range owedPlans {
		for _, one := range owed.Range {
			answers[one.SHA] = true
		}
	}
	type checkoutCommits struct {
		checkout string
		project  string
		shas     []string
	}
	var places []checkoutCommits
	count := 0
	for _, one := range landed {
		if !answers[one.SHA] {
			continue
		}
		answers[one.SHA] = false
		at := slices.IndexFunc(places, func(place checkoutCommits) bool { return place.checkout == one.Checkout })
		if at < 0 {
			project, _, _ := strings.Cut(one.Plan, "/")
			at, places = len(places), append(places, checkoutCommits{checkout: one.Checkout, project: project})
		}
		places[at].shas, count = append(places[at].shas, short(one.SHA)), count+1
	}
	named := make([]string, len(places))
	for at, place := range places {
		named[at] = fmt.Sprintf("%s in %s (%s)", strings.Join(place.shas, ", "), place.project, place.checkout)
	}
	word := "commits"
	if count == 1 {
		word = "commit"
	}
	return word + " " + strings.Join(named, "; ")
}

func planRefs(parsed spec.Spec) []string {
	refs := make([]string, len(parsed.Plans))
	for at, listed := range parsed.Plans {
		refs[at] = listed.Ref()
	}
	return refs
}

func queueRun(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("run queue", stderr)
	push := flags.Bool("push", false, "also print, for each checkout with a pushable commit, the git push that carries them and no more")
	id := flags.String("run", "", "the run whose queue to print, instead of this checkout's one live run")
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	resolved, err := coordinatorRun("queue", *id)
	if err != nil {
		return failRun(stderr, err)
	}
	recordCommits(ctx, resolved, stderr)
	if resolved, err = reread(resolved); err != nil {
		return failRun(stderr, err)
	}
	parsed, err := readSpec(resolved.state.Root, resolved.state.Spec)
	if err != nil {
		return failRun(stderr, err)
	}
	groups := make([]ledger.Group, len(parsed.Lockstep))
	for at, group := range parsed.Lockstep {
		groups[at].Name = group.Name
		for _, member := range group.Members {
			groups[at].Members = append(groups[at].Members, member.Project+"/"+member.Plan+"/"+member.Name)
		}
	}
	checkouts := runCheckouts(resolved.state)
	queues := make([]ledger.Queue, 0, len(checkouts))
	projects := make([]string, 0, len(checkouts))
	for _, checkout := range checkouts {
		queue, queueErr := ledger.Unpushed(ctx, checkout.path)
		if queueErr != nil {
			fmt.Fprintf(stderr, "%s\n", redact.Redact("ele: "+queueErr.Error()))
			continue
		}
		queues, projects = append(queues, queue), append(projects, checkout.project)
	}
	var delivered map[string]bool
	if len(groups) > 0 {
		delivered = deliveredPlans(ctx, resolved.state, parsed, stderr)
	}
	ledger.Cut(resolved.state, queues, groups, delivered)
	var out strings.Builder
	fmt.Fprintf(&out, "Queue for run %s:\n", resolved.id)
	if len(checkouts) == 0 {
		fmt.Fprintln(&out, "No tab has written in a checkout, so nothing is queued.")
	}
	for at, queue := range queues {
		if queue.Upstream == "" {
			fmt.Fprintf(&out, "%s: no upstream, so nothing is queued\n", projects[at])
			continue
		}
		fmt.Fprintf(&out, "%s (%s), %s to %s: %d unpushed, %d pushable.\n", projects[at], queue.Checkout, queue.Branch, queue.Upstream, len(queue.Commits), queue.Pushable)
		var carried []string
		for index, queued := range queue.Commits {
			label := queued.Item
			if queued.Foreign {
				label = foreignCommit
				if index < queue.Pushable {
					carried = append(carried, fmt.Sprintf("  carries a commit that is not this run's: %s %s\n", short(queued.SHA), queued.Subject))
				}
			}
			fmt.Fprintf(&out, "  %s %s  %s", short(queued.SHA), queued.Subject, label)
			if queued.Held {
				fmt.Fprintf(&out, "  held%s", heldFor(queued.Reason))
			}
			if queued.Group != "" {
				fmt.Fprintf(&out, "  lockstep %s: waits on %s", queued.Group, queued.Waits)
			}
			fmt.Fprintln(&out)
		}
		fmt.Fprint(&out, strings.Join(carried, ""))
		if *push && queue.Pushable > 0 {
			fmt.Fprintf(&out, "  push: git -C %s push %s %s:%s\n", shellWord(queue.Checkout), shellWord(queue.Remote), queue.Commits[queue.Pushable-1].SHA, shellWord(queue.Merge))
		}
	}
	writeRunActions(&out, resolved.state)
	writeRunAlignment(&out, owedAlignments(resolved.state, planRefs(parsed)))
	fmt.Fprint(stdout, redact.Redact(out.String()))
	return 0
}

func releaseRun(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("run release", stderr)
	id := flags.String("run", "", "the run whose queue the commit is in, instead of this checkout's one live run")
	arguments, err := parseInterspersed(flags, args)
	if err != nil || len(arguments) != 1 || arguments[0] == "" {
		return rejectCall(flags, err, stdout, stderr)
	}
	resolved, err := coordinatorRun("release", *id)
	if err != nil {
		return failRun(stderr, err)
	}
	_, sha, err := runCommit(ctx, resolved, arguments[0])
	if err != nil {
		// A held commit is still released where its checkout no longer resolves it, by the sha the hold recorded.
		var held []string
		for candidate := range resolved.state.Holds {
			if strings.HasPrefix(candidate, arguments[0]) {
				held = append(held, candidate)
			}
		}
		if len(held) > 1 {
			// Cut where the shas first all differ, at seven characters or past them.
			slices.Sort(held)
			length := 7
			for at := 1; at < len(held); at++ {
				for length < min(len(held[at]), len(held[at-1])) && held[at][:length] == held[at-1][:length] {
					length++
				}
			}
			for at := range held {
				held[at] = held[at][:min(length, len(held[at]))]
			}
			return failRun(stderr, fmt.Errorf("%s starts more than one held sha: %s; give more of it", arguments[0], strings.Join(held, ", ")))
		}
		if len(held) == 0 {
			return failRun(stderr, err)
		}
		sha = held[0]
	}
	if _, held := resolved.state.Holds[sha]; !held {
		return failRun(stderr, fmt.Errorf("%s is not held", short(sha)))
	}
	if err = ledger.Append(resolved.directory, ledger.Event{Commit: sha, Kind: ledger.EventRelease}); err != nil {
		return failRun(stderr, err)
	}
	fmt.Fprintf(stdout, "Released %s.\n", short(sha))
	return 0
}

// runCheckouts are the checkouts a tab of the run has written in, in the order first opened: where its commits are.
func runCheckouts(state ledger.State) []runCheckout {
	var checkouts []runCheckout
	for _, tab := range state.Tabs {
		if !tab.Writes || tab.Checkout == "" || slices.ContainsFunc(checkouts, func(seen runCheckout) bool { return seen.path == tab.Checkout }) {
			continue
		}
		project, _, _ := strings.Cut(tab.Plan, "/")
		checkouts = append(checkouts, runCheckout{path: tab.Checkout, project: project})
	}
	return checkouts
}

// runCommit resolves a commit, by a prefix of its sha or any name git reads, in the first of the run's checkouts that
// holds it.
func runCommit(ctx context.Context, resolved resolvedRun, name string) (checkout string, sha string, err error) {
	for _, candidate := range runCheckouts(resolved.state) {
		if sha, ok := ledger.Resolve(ctx, candidate.path, name); ok {
			return candidate.path, sha, nil
		}
	}
	return "", "", fmt.Errorf("no checkout of run %s holds a commit %s", resolved.id, name)
}

// shellWord quotes a word of the push command unless every character is one no shell treats specially.
func shellWord(text string) string {
	if plainWord.MatchString(text) {
		return text
	}
	return shellQuote(text)
}

func specRefs(state ledger.State) ([]string, error) {
	if state.Root == "" {
		return nil, errors.New("the run names no checkout")
	}
	parsed, err := readSpec(state.Root, state.Spec)
	if err != nil {
		return nil, err
	}
	return planRefs(parsed), nil
}

func writeRunActions(out *strings.Builder, state ledger.State) {
	headed := false
	for _, action := range state.Actions {
		if action.Done {
			continue
		}
		if !headed {
			fmt.Fprintln(out, "Actions:")
			headed = true
		}
		fmt.Fprintf(out, "- %s %s: %s\n", action.ID, action.Kind, action.Text)
	}
}

func writeRunAlignment(out *strings.Builder, owed []owedAlignment) {
	if len(owed) > 0 {
		fmt.Fprintln(out, "Alignment:")
	}
	for _, one := range owed {
		if one.Verdict != nil {
			fmt.Fprintf(out, "- %s: misaligned: %s\n", one.ref, one.Verdict.Text)
			continue
		}
		fmt.Fprintf(out, "- %s: due after %s\n", one.ref, short(one.Commit))
	}
}
