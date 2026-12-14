package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nicolaspearson/claude-ephant/internal/plan"
	"github.com/nicolaspearson/claude-ephant/internal/redact"
	"github.com/nicolaspearson/claude-ephant/internal/spec"
)

const specDirectory = ".documentation/specs"

func specCommand(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	subcommands := map[string]func(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int{
		"check": checkSpec,
		"show":  showSpec,
	}
	if len(args) == 0 || subcommands[args[0]] == nil {
		return misuse("spec", args, stdout, stderr)
	}
	return subcommands[args[0]](ctx, args[1:], stdout, stderr)
}

func checkSpec(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("spec check", stderr)
	toRun := flags.Bool("run", false, "also check whether a spec ready to plan is ready to run")
	arguments, err := parseInterspersed(flags, args)
	if err != nil || len(arguments) > 1 {
		return rejectCall(flags, err, stdout, stderr)
	}
	root, err := checkoutRoot()
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	var paths []string
	if len(arguments) == 1 {
		relative, pathErr := planPath(root, arguments[0])
		if pathErr != nil {
			fmt.Fprintf(stderr, "ele: %v\n", pathErr)
			return 1
		}
		paths = []string{relative}
	} else {
		if paths, err = specFiles(root); err != nil {
			fmt.Fprintf(stderr, "%s\n", redact.Redact("ele: "+err.Error()))
			return 1
		}
		if len(paths) == 0 {
			fmt.Fprintf(stdout, "No kind: spec file under %s in %s.\n", specDirectory, root)
			return 0
		}
	}
	report := func(relative string, level string, problems []spec.Problem) {
		var out strings.Builder
		fmt.Fprintf(&out, "Spec %s: not ready to %s, %s.\n", relative, level, plural(len(problems), "problem", "problems"))
		for _, problem := range problems {
			if problem.Line > 0 {
				fmt.Fprintf(&out, "- line %d: %s\n", problem.Line, problem.Text)
			} else {
				fmt.Fprintf(&out, "- %s\n", problem.Text)
			}
		}
		fmt.Fprint(stdout, redact.Redact(out.String()))
	}
	var scope projectScope
	code := 0
	for _, relative := range paths {
		parsed, readErr := readSpec(root, relative)
		if readErr != nil {
			fmt.Fprintf(stderr, "%s\n", redact.Redact("ele: "+readErr.Error()))
			code = 1
			continue
		}
		if problems := parsed.ReadyToPlan(); len(problems) > 0 {
			report(relative, "plan", problems)
			code = 1
			continue
		}
		fmt.Fprintf(stdout, "Spec %s: ready to plan.\n", relative)
		if !*toRun {
			continue
		}
		if scope.project == "" {
			var scopeCode int
			if scope, scopeCode, err = projectNotes(ctx, "", ""); err != nil {
				fmt.Fprintf(stderr, "ele: %v\n", err)
				return scopeCode
			}
		}
		_, problems, stateErr := runProblems(ctx, root, scope, relative, parsed)
		if stateErr != nil {
			fmt.Fprintf(stderr, "%s\n", redact.Redact("ele: "+stateErr.Error()))
			return 1
		}
		if len(problems) > 0 {
			report(relative, "run", problems)
			code = 1
			continue
		}
		fmt.Fprintf(stdout, "Spec %s: ready to run.\n", relative)
	}
	return code
}

func closedPlanState(stored plan.Stored, listed spec.Plan) spec.PlanState {
	if stored.Programme == "" {
		return spec.PlanState{Reason: fmt.Sprintf("plan %s of %s was closed with no programme recorded; starting it again and closing it records one", listed.Name, listed.Project)}
	}
	var undone []string
	state := spec.PlanState{Delivered: true, Parsed: plan.Plan{Programme: stored.Programme}}
	for _, item := range stored.Items {
		state.Parsed.Actions = append(state.Parsed.Actions, plan.Item{Done: item.Done, Name: item.Name})
		if !item.Done {
			undone = append(undone, item.Name)
		}
	}
	if len(undone) > 0 {
		return spec.PlanState{Reason: fmt.Sprintf("plan %s of %s was closed with %s undone", listed.Name, listed.Project, strings.Join(undone, ", "))}
	}
	return state
}

func foreignState(ctx context.Context, set planSet, listed spec.Plan) (spec.PlanState, string) {
	owner, relative, closed, reason := set.foreignStarted(plan.Edge{Plan: listed.Name, Project: listed.Project})
	if closed {
		stored, closedReason := set.foreignClosed(owner, listed.Project, listed.Name)
		if closedReason != "" {
			return spec.PlanState{Reason: closedReason}, owner
		}
		return closedPlanState(stored, listed), owner
	}
	if reason != "" {
		return spec.PlanState{Reason: reason}, owner
	}
	checkout, parsed, reason := set.foreignPlan(ctx, listed.Project, owner, relative)
	if reason != "" {
		return spec.PlanState{Reason: reason}, owner
	}
	return spec.PlanState{Checkout: checkout, Parsed: parsed, Path: relative}, owner
}

func localState(set planSet, root string, listed spec.Plan) spec.PlanState {
	name := listed.Name
	for _, relative := range set.activePaths {
		if planBase(relative) == name {
			return spec.PlanState{Checkout: root, Parsed: set.active[relative], Path: relative}
		}
	}
	// An active plan whose file is missing or unreadable is the plan as it stands, not one closed before it.
	for _, unchecked := range set.unchecked {
		if planBase(unchecked.path) == name && unchecked.active {
			return spec.PlanState{Reason: unchecked.reason}
		}
	}
	for _, stored := range set.closed {
		if planBase(stored.Path) == name {
			return closedPlanState(stored, listed)
		}
	}
	for _, unchecked := range set.unchecked {
		if planBase(unchecked.path) == name {
			return spec.PlanState{Reason: unchecked.reason}
		}
	}
	return spec.PlanState{Reason: "not started; ele plan start <path> starts it"}
}

func readSpec(root string, relative string) (spec.Spec, error) {
	content, err := readPlan(root, relative)
	if errors.Is(err, fs.ErrNotExist) {
		return spec.Spec{}, fmt.Errorf("%s is not in this checkout", relative)
	}
	if err != nil {
		return spec.Spec{}, err
	}
	parsed, err := spec.Parse(content)
	if err != nil {
		return spec.Spec{}, fmt.Errorf("%s: %w", relative, err)
	}
	return parsed, nil
}

// runProblems is what holds a spec that is ready to plan from running, with each listed plan as it stands.
func runProblems(ctx context.Context, root string, scope projectScope, relative string, parsed spec.Spec) (map[string]spec.PlanState, []spec.Problem, error) {
	states, strays, err := specStates(ctx, root, scope, relative, parsed)
	if err != nil {
		return nil, nil, err
	}
	return states, parsed.ReadyToRun(scope.project+":"+relative, states, strays), nil
}

func showSpec(_ context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("spec show", stderr)
	arguments, err := parseInterspersed(flags, args)
	if err != nil || len(arguments) > 1 {
		return rejectCall(flags, err, stdout, stderr)
	}
	root, err := checkoutRoot()
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	var relative string
	if len(arguments) == 1 {
		if relative, err = planPath(root, arguments[0]); err != nil {
			fmt.Fprintf(stderr, "ele: %v\n", err)
			return 1
		}
	} else {
		paths, filesErr := specFiles(root)
		switch {
		case filesErr != nil:
			fmt.Fprintf(stderr, "%s\n", redact.Redact("ele: "+filesErr.Error()))
			return 1
		case len(paths) == 0:
			fmt.Fprintln(stderr, "ele: no kind: spec file here")
			return 1
		case len(paths) > 1:
			fmt.Fprintf(stderr, "ele: several specs here; name one: %s\n", strings.Join(paths, ", "))
			return 1
		}
		relative = paths[0]
	}
	parsed, err := readSpec(root, relative)
	if err != nil {
		fmt.Fprintf(stderr, "%s\n", redact.Redact("ele: "+err.Error()))
		return 1
	}
	var out strings.Builder
	fmt.Fprintf(&out, "Spec %s: %s, %s, %s.\n", relative,
		plural(len(parsed.Requirements), "requirement", "requirements"),
		plural(len(parsed.Plans), "plan", "plans"),
		plural(len(parsed.Questions), "open question", "open questions"))
	for _, requirement := range parsed.Requirements {
		fmt.Fprintf(&out, "%s: %s\n", requirement.ID, requirement.Text)
		for _, name := range requirement.Plans {
			fmt.Fprintf(&out, "  %s\n", name)
		}
		if len(requirement.Plans) == 0 {
			fmt.Fprintln(&out, "  (no plan)")
		}
	}
	fmt.Fprint(stdout, redact.Redact(out.String()))
	return 0
}

// The kind: spec files under specDirectory; a file with no front matter, or of another kind, is skipped.
func specFiles(root string) ([]string, error) {
	matches, err := filepath.Glob(filepath.Join(root, filepath.FromSlash(specDirectory), "*.md"))
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, match := range matches {
		relative := specDirectory + "/" + filepath.Base(match)
		content, readErr := readPlan(root, relative)
		if readErr != nil {
			return nil, readErr
		}
		lines := strings.Split(strings.TrimPrefix(string(content), "\xef\xbb\xbf"), "\n")
		if strings.TrimSpace(lines[0]) != "---" {
			continue
		}
		for _, line := range lines[1:] {
			if strings.TrimSpace(line) == "---" {
				break
			}
			if key, value, _ := strings.Cut(line, ":"); strings.TrimSpace(key) == "kind" && strings.TrimSpace(value) == "spec" {
				paths = append(paths, relative)
				break
			}
		}
	}
	return paths, nil
}

// specStates reads each plan the spec lists where it is started, in this checkout or its project's, its held items
// marked, and names the strays: active plans whose programme: is this spec, which does not list them.
func specStates(ctx context.Context, root string, scope projectScope, relative string, parsed spec.Spec) (map[string]spec.PlanState, []string, error) {
	set := loadPlanSet(root, scope.all, scope.project, scope.noteDirectory)
	byOwner, err := set.foreign.ownerNotes(scope.noteDirectory)
	if err != nil {
		return nil, nil, err
	}
	states := map[string]spec.PlanState{}
	sets := map[string]planSet{root: set}
	projects := []string{scope.project}
	for _, listed := range parsed.Plans {
		if !slices.Contains(projects, listed.Project) {
			projects = append(projects, listed.Project)
		}
		var state spec.PlanState
		if listed.Project == scope.project {
			state = localState(set, root, listed)
		} else {
			var owner string
			if state, owner = foreignState(ctx, set, listed); state.Reason == "" && !state.Delivered {
				if _, loaded := sets[state.Checkout]; !loaded {
					other := loadPlanSet(state.Checkout, byOwner[owner], listed.Project, scope.noteDirectory)
					other.foreign = set.foreign
					sets[state.Checkout] = other
				}
			}
		}
		if state.Reason == "" && !state.Delivered {
			state.Blockers = unresolved(ctx, sets[state.Checkout], state.Parsed)
			state.Parsed = sets[state.Checkout].resolve(ctx, state.Parsed)
		}
		states[listed.Ref()] = state
	}
	var strays []string
	stray := func(project string, path string, started plan.Plan) {
		ref := project + "/" + planBase(path)
		if _, listed := states[ref]; listed {
			return
		}
		if specProject, specPath, ok := started.ProgrammeSpec(); ok && specProject == scope.project && specPath == relative {
			strays = append(strays, ref)
		}
	}
	for _, project := range projects {
		if project == scope.project {
			for _, path := range set.activePaths {
				stray(project, path, set.active[path])
			}
			continue
		}
		for _, owner := range slices.Sorted(maps.Keys(byOwner)) {
			for _, note := range activePlans(byOwner[owner], project) {
				if _, started, reason := set.foreignPlan(ctx, project, owner, note.Body); reason == "" {
					stray(project, note.Body, started)
				}
			}
		}
	}
	return states, strays, nil
}

// Each open item's blocker in another plan that nothing can tick as things stand.
func unresolved(ctx context.Context, set planSet, parsed plan.Plan) []string {
	var blockers []string
	for _, action := range parsed.Actions {
		if action.Done {
			continue
		}
		for _, edge := range action.Edges {
			if edge.Plan == "" {
				continue
			}
			words := ""
			switch blocker, reason := set.lookup(ctx, edge); blocker {
			case plan.BlockerMissing:
				words = "does not exist"
			case plan.BlockerNoPlan:
				words = "names no started or closed plan"
			case plan.BlockerAbandoned:
				words = "is in a closed plan and was never done"
			case plan.BlockerUnreachable:
				words = "cannot be reached: " + reason
			default:
				continue
			}
			blockers = append(blockers, fmt.Sprintf("%s: blocker %s %s", cmp.Or(action.Name, "action"), edge, words))
		}
	}
	return blockers
}
