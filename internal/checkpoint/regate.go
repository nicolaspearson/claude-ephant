package checkpoint

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/nicolaspearson/claude-ephant/internal/datadir"
)

const plansDirectory = ".documentation/plans/"

// Files that decide what the build or the checks do: an edit to one leaves no bound on its readers.
var unboundedNames = []string{
	".editorconfig", ".eslintrc", ".eslintrc.cjs", ".eslintrc.js", ".eslintrc.json", ".eslintrc.yml",
	".golangci.yaml", ".golangci.yml", ".markdownlint.json", ".markdownlint.jsonc", ".markdownlint.yaml",
	".markdownlint.yml", ".prettierrc", ".prettierrc.json", ".prettierrc.yaml", ".rumdl.toml", ".shellcheckrc",
	"Cargo.lock", "Cargo.toml", "GNUmakefile", "Makefile", "Taskfile.dist.yml", "Taskfile.yaml", "Taskfile.yml",
	"biome.json", "bun.lock", "bun.lockb", "eslint.config.js", "eslint.config.mjs", "go.mod", "go.sum", "go.work",
	"go.work.sum", "package-lock.json", "package.json", "pnpm-lock.yaml", "poetry.lock", "pyproject.toml",
	"requirements.txt", "ruff.toml", "rumdl.toml", "staticcheck.conf", "tsconfig.json", "uv.lock", "yarn.lock",
}

var resultLine = regexp.MustCompile(`^== (.+?) exit -?\d+(;.*)?$`)

type Regate struct {
	Checks []RegateCheck
	Edited []string
	// Full holds why the round must be the full gate; empty, the round is Checks.
	Full    []string
	LeftOut []string
	Plans   []string
	Reads   []string
}

type RegateCheck struct {
	Name string
	// Packages are root-relative directories; none runs the check whole.
	Packages []string
	Why      []string
}

type regatePlanner struct {
	graph     *goGraph
	last      roundMark
	lastFile  string
	listed    []string
	manifest  Manifest
	root      string
	selected  map[string]*RegateCheck
	testFiles map[string][]string
	tracked   map[string]bool
	whole     map[string]bool
}

// PlanRegate names the checks the next rerun round runs: those reading a file edited since the last round's start mark, and those the logs hold no result for.
func PlanRegate(ctx context.Context, manifest Manifest, root string, scratchpad string) (Regate, error) {
	gateFile := filepath.Join(scratchpad, "gate.start")
	gate, err := readMark(gateFile)
	if errors.Is(err, fs.ErrNotExist) {
		return Regate{}, fmt.Errorf("%s holds no gate.start: run the gate first with ele checkpoint gate-run", scratchpad)
	}
	if err != nil {
		return Regate{}, err
	}
	planner := &regatePlanner{last: gate, lastFile: gateFile, manifest: manifest, root: root, selected: map[string]*RegateCheck{}, whole: map[string]bool{}}
	regateFile := filepath.Join(scratchpad, "regate.start")
	switch last, readErr := readMark(regateFile); {
	case readErr == nil:
		planner.last, planner.lastFile = last, regateFile
	case !errors.Is(readErr, fs.ErrNotExist):
		return Regate{}, readErr
	}
	result := Regate{Reads: gate.Reads}
	var gatePlans []string
	for _, name := range gate.Checks {
		if plan, onDisk := planner.plan(name); onDisk {
			gatePlans = append(gatePlans, plan)
		}
	}
	now, err := WriteState(ctx, root)
	if err != nil {
		return Regate{}, err
	}
	switch {
	case now.Capped > 0 || planner.last.Capped > 0:
		result.Full = append(result.Full, fmt.Sprintf("more than %d changed paths, past what a round's mark lists", pathCap))
	case now.Head != planner.last.Head:
		result.Full = append(result.Full, "HEAD moved since the last round's mark")
	}
	if len(result.Full) > 0 {
		result.Plans = gatePlans
		return result, nil
	}
	if result.Edited, err = planner.edited(ctx, now); err != nil {
		return Regate{}, err
	}
	for _, edited := range result.Edited {
		if reason := planner.unbounded(edited); reason != "" {
			result.Full = append(result.Full, reason)
			continue
		}
		if strings.HasPrefix(edited, plansDirectory) && strings.HasSuffix(edited, ".md") && planner.onDisk(edited) {
			result.Plans = append(result.Plans, edited)
		}
		if reason := planner.route(ctx, edited); reason != "" {
			result.Full = append(result.Full, reason)
		}
	}
	result.Plans = append(result.Plans, planner.unrun(scratchpad, gate)...)
	if len(result.Full) == 0 {
		for _, check := range manifest.Checks {
			chosen, ok := planner.selected[check.Name]
			switch {
			case !ok:
			case len(gate.Reads) > 0 && !slices.Contains(gate.Checks, check.Name):
				result.LeftOut = append(result.LeftOut, check.Name)
			default:
				result.Checks = append(result.Checks, *chosen)
			}
		}
		if len(result.Checks) == 0 && len(result.Plans) > 0 {
			// gate-run without --only is a full gate, so a plan check cannot rerun alone.
			result.Full = append(result.Full, "a plan check reruns only beside a check, and no check is due")
		}
	}
	if len(result.Full) > 0 {
		result.Checks, result.LeftOut = nil, nil
		result.Plans = append(result.Plans, gatePlans...)
	}
	slices.Sort(result.Plans)
	result.Plans = slices.Compact(result.Plans)
	return result, nil
}

// Write prints which files called each check, then the gate-run call to make, if any.
func (r Regate) Write(w io.Writer, root string, scratchpad string) {
	switch {
	case len(r.Edited) > 0:
		fmt.Fprintf(w, "Edited since the last round: %s.\n", strings.Join(r.Edited, ", "))
	case len(r.Full) == 0:
		fmt.Fprintln(w, "Edited since the last round: nothing.")
	}
	command := []string{"ele", "checkpoint", "gate-run", shellWord(root), shellWord(scratchpad)}
	if len(r.Full) > 0 {
		fmt.Fprintf(w, "Full gate: %s.\n", strings.Join(r.Full, "; "))
		for _, read := range r.Reads {
			command = append(command, "--reads", shellWord(filepath.Join(root, filepath.FromSlash(read))))
		}
	}
	for _, check := range r.Checks {
		only := check.Name
		if len(check.Packages) > 0 {
			only += "=" + strings.Join(packageArguments(check.Packages), ",")
		}
		fmt.Fprintf(w, "- %s: %s\n", only, strings.Join(check.Why, ", "))
		command = append(command, "--only", shellWord(only))
	}
	if len(r.LeftOut) > 0 {
		fmt.Fprintf(w, "Left out, not in the gate --reads narrowed: %s.\n", strings.Join(r.LeftOut, ", "))
	}
	if len(r.Full) == 0 && len(r.Checks) == 0 {
		fmt.Fprintln(w, "No check to rerun.")
		return
	}
	for _, plan := range r.Plans {
		command = append(command, "--plan", shellWord(filepath.Join(root, filepath.FromSlash(plan))))
	}
	fmt.Fprintln(w, strings.Join(command, " "))
}

func (p *regatePlanner) add(check Check, packages []string, why string) {
	chosen, ok := p.selected[check.Name]
	if !ok {
		chosen = &RegateCheck{Name: check.Name}
		p.selected[check.Name] = chosen
	}
	if packages == nil || !check.splits() {
		p.whole[check.Name] = true
	}
	if p.whole[check.Name] {
		chosen.Packages = nil
	} else {
		chosen.Packages = slices.Compact(slices.Sorted(slices.Values(slices.Concat(chosen.Packages, packages))))
	}
	if !slices.Contains(chosen.Why, why) {
		chosen.Why = append(chosen.Why, why)
	}
}

// addTests adds the test checks over each Go test file naming the path in a string, per package where the graph places it.
func (p *regatePlanner) addTests(ctx context.Context, named string, why string) bool {
	if p.testFiles == nil {
		p.testFiles = map[string][]string{}
		for _, listed := range p.listed {
			if strings.HasSuffix(listed, "_test.go") {
				if content, err := os.ReadFile(filepath.Join(p.root, filepath.FromSlash(listed))); err == nil {
					p.testFiles[listed] = stringLiterals(content)
				}
			}
		}
	}
	var hits []string
	for testFile, literals := range p.testFiles {
		if slices.ContainsFunc(literals, func(literal string) bool { return namesPath(literal, named, path.Dir(testFile)) }) {
			hits = append(hits, testFile)
		}
	}
	if len(hits) == 0 {
		return false
	}
	slices.Sort(hits)
	graph := p.goGraph(ctx)
	var packages []string
	for _, hit := range hits {
		if graph == nil {
			packages = nil
			break
		}
		if _, ok := graph.directories[path.Dir(hit)]; !ok {
			packages = nil
			break
		}
		packages = append(packages, path.Dir(hit))
	}
	for _, check := range p.manifest.Checks {
		if check.Kind == "test" && (check.WholeTree || check.ReadsAny(hits)) {
			p.add(check, packages, why)
		}
	}
	return true
}

// edited lists paths whose content moved since the mark, and any whose mtime passed it: a mutation restored to the marked bytes may have been what a check read.
func (p *regatePlanner) edited(ctx context.Context, now State) ([]string, error) {
	info, err := os.Stat(p.lastFile)
	if err != nil {
		return nil, err
	}
	edited := MovedPaths(State{Head: p.last.Head, Paths: p.last.Paths}, now)
	listed, err := git(ctx, p.root, "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	tracked, err := git(ctx, p.root, "ls-files", "-z", "--cached")
	if err != nil {
		return nil, err
	}
	p.tracked = map[string]bool{}
	for named := range strings.SplitSeq(tracked, "\x00") {
		p.tracked[named] = true
	}
	for named := range strings.SplitSeq(listed, "\x00") {
		if named != "" {
			p.listed = append(p.listed, named)
		}
	}
	if directory, err := datadir.Path(); err == nil {
		p.listed = outside(p.listed, p.root, directory)
	}
	for _, named := range p.listed {
		if stat, statErr := os.Lstat(filepath.Join(p.root, filepath.FromSlash(named))); statErr == nil && stat.ModTime().After(info.ModTime()) {
			edited = append(edited, named)
		}
	}
	slices.Sort(edited)
	return slices.Compact(edited), nil
}

func (p *regatePlanner) goGraph(ctx context.Context) *goGraph {
	if p.graph == nil {
		graph, err := loadGoGraph(ctx, p.root)
		if err != nil {
			graph = &goGraph{}
		}
		p.graph = graph
	}
	if p.graph.directories == nil {
		return nil
	}
	return p.graph
}

func (p *regatePlanner) onDisk(named string) bool {
	_, err := os.Stat(filepath.Join(p.root, filepath.FromSlash(named)))
	return err == nil
}

// plan returns the path a plan check's name holds, "" for another check's, and whether that plan is still on disk: gate-run fails a round on a plan it cannot read.
func (p *regatePlanner) plan(name string) (string, bool) {
	plan, ok := strings.CutPrefix(name, planCheckName+" ")
	if !ok {
		return "", false
	}
	return plan, p.onDisk(plan)
}

// previousGo is the file as the last round checked it: the mark's copy where it was dirty then, else HEAD's.
func (p *regatePlanner) previousGo(ctx context.Context, named string) ([]byte, bool) {
	if content, err := os.ReadFile(filepath.Join(p.lastFile+markCopies, filepath.FromSlash(named))); err == nil {
		return content, true
	}
	if slices.ContainsFunc(p.last.Paths, func(entry StatePath) bool { return entry.Path == named }) {
		return nil, false
	}
	content, err := git(ctx, p.root, "show", p.last.Head+":"+named)
	return []byte(content), err == nil
}

// route adds the checks reading one edited path, or returns why its readers cannot be bounded.
func (p *regatePlanner) route(ctx context.Context, named string) string {
	graph := p.goGraph(ctx)
	if strings.HasSuffix(named, ".go") && graph != nil {
		if importPath, ok := graph.directories[path.Dir(named)]; ok {
			p.routeGo(ctx, named, importPath)
			return ""
		}
		if !p.onDisk(named) {
			return named + " is a Go file deleted with no package left to list its dependents"
		}
	}
	found := false
	for _, check := range p.manifest.Checks {
		switch {
		case check.ReadsAny([]string{named}):
			p.add(check, nil, named)
			found = true
		case check.WholeTree && (check.PerPackage == "" || graph == nil):
			p.add(check, nil, named)
			found = true
		}
	}
	if p.addTests(ctx, named, named) {
		found = true
	}
	if !found && p.tracked[named] {
		return named + " has no check or test found reading it"
	}
	return ""
}

func (p *regatePlanner) routeGo(ctx context.Context, named string, importPath string) {
	previous, ok := p.previousGo(ctx, named)
	current, err := os.ReadFile(filepath.Join(p.root, filepath.FromSlash(named)))
	// Equal bytes are a mutation restored after the mark: a check may have read the mutated ones.
	if ok && err == nil && !bytes.Equal(previous, current) && goCommentOnly(previous, current) {
		for _, check := range p.manifest.Checks {
			if (check.Kind == "lint" || check.Kind == "format") && (check.WholeTree || check.ReadsAny([]string{named})) {
				p.add(check, []string{path.Dir(named)}, named+", comment only")
			}
		}
		p.addTests(ctx, named, named+", comment only")
		return
	}
	packages := []string{path.Dir(named)}
	if !strings.HasSuffix(named, "_test.go") {
		packages = p.graph.dependents(importPath)
	}
	for _, check := range p.manifest.Checks {
		// A dependent package inside a check's reads calls the check, though it reads not the edited file.
		inReads := slices.DeleteFunc(slices.Clone(packages), func(directory string) bool {
			return !check.WholeTree && !check.ReadsAny([]string{path.Join(directory, "_.go")})
		})
		switch {
		case check.WholeTree || check.ReadsAny([]string{named}):
			if len(inReads) == 0 {
				inReads = []string{path.Dir(named)}
			}
			p.add(check, inReads, named)
		case check.splits() && len(inReads) > 0:
			p.add(check, inReads, named)
		}
	}
}

func (p *regatePlanner) unbounded(named string) string {
	switch {
	case slices.Contains(unboundedNames, path.Base(named)):
		return named + " decides what the build or the checks do"
	case slices.Contains(p.manifest.Files, named) || slices.ContainsFunc(p.manifest.Directories, func(directory string) bool {
		return strings.HasPrefix(named, directory+"/")
	}):
		return named + " is CI configuration"
	}
	return ""
}

// unrun adds each check a round was due to run and holds no result for, and returns such plan paths: the gate's from any round's log, the last rerun round's from its own block, since an older result is of older bytes.
func (p *regatePlanner) unrun(scratchpad string, gate roundMark) []string {
	gateLines, _ := readLines(filepath.Join(scratchpad, "gate.log"))
	regateLines, _ := readLines(filepath.Join(scratchpad, "regate.log"))
	gateResults := resultNames(slices.Concat(gateLines, regateLines))
	due := []string{}
	for _, name := range gate.Checks {
		if !gateResults[name] {
			due = append(due, name)
		}
	}
	if p.lastFile != filepath.Join(scratchpad, "gate.start") {
		lastRound := regateLines
		for at, line := range slices.Backward(regateLines) {
			if strings.HasPrefix(line, "== round:") {
				lastRound = regateLines[at:]
				break
			}
		}
		lastResults := resultNames(lastRound)
		for _, name := range p.last.Checks {
			if !lastResults[name] {
				due = append(due, name)
			}
		}
	}
	var plans []string
	for _, name := range due {
		if plan, onDisk := p.plan(name); plan != "" {
			if onDisk {
				plans = append(plans, plan)
			}
		} else if check, ok := p.manifest.check(name); ok {
			p.add(check, nil, "no result in the gate logs")
		}
	}
	return plans
}

func containsAtBoundary(text string, needle string) bool {
	nameByte := func(at int) bool {
		if at < 0 || at >= len(text) {
			return false
		}
		character := text[at]
		return character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' || character >= '0' && character <= '9' || strings.IndexByte("_.-", character) >= 0
	}
	for offset := 0; ; {
		at := strings.Index(text[offset:], needle)
		if at < 0 {
			return false
		}
		start := offset + at
		if !nameByte(start-1) && !nameByte(start+len(needle)) {
			return true
		}
		offset = start + 1
	}
}

// namesPath reads a string as a path from the test's own directory, where `go test` runs it, and as one from the root, which a path joined to a root variable is. A bare one-word string is too common to name a directory from the root, so there it takes two segments or more.
func namesPath(literal string, named string, testDirectory string) bool {
	if containsAtBoundary(literal, named) || containsAtBoundary(literal, path.Base(named)) {
		return true
	}
	if literal != "" && literal != "." {
		if resolved := path.Join(testDirectory, literal); resolved != "." && !strings.HasPrefix(resolved, "../") && takesPath(resolved, named) {
			return true
		}
	}
	for directory := path.Dir(named); directory != "."; directory = path.Dir(directory) {
		if strings.Contains(directory, "/") && containsAtBoundary(literal, directory) {
			return true
		}
	}
	return strings.ContainsAny(literal, "*?[") && takesPath(strings.TrimPrefix(literal, "./"), named)
}

func packageArguments(directories []string) []string {
	arguments := make([]string, 0, len(directories))
	for _, directory := range directories {
		if directory == "." {
			arguments = append(arguments, ".")
			continue
		}
		arguments = append(arguments, "./"+directory)
	}
	return arguments
}

func readMark(file string) (roundMark, error) {
	content, err := os.ReadFile(file)
	if err != nil {
		return roundMark{}, err
	}
	var mark roundMark
	if err = json.Unmarshal(content, &mark); err != nil {
		return roundMark{}, fmt.Errorf("%s does not parse: %w", file, err)
	}
	return mark, nil
}

func resultNames(lines []string) map[string]bool {
	names := map[string]bool{}
	for _, line := range lines {
		if match := resultLine.FindStringSubmatch(line); match != nil {
			names[match[1]] = true
		}
	}
	return names
}

// shellWord quotes a word only where the shell would read it otherwise.
func shellWord(word string) string {
	if word != "" && strings.Trim(word, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_./,:=@%+-") == "" {
		return word
	}
	return shellQuote(word)
}

// takesPath holds where a root-relative path is the file, a directory above it, or a glob taking it.
func takesPath(candidate string, named string) bool {
	if candidate == named || strings.HasPrefix(named, candidate+"/") {
		return true
	}
	matched, _ := path.Match(candidate, named)
	return matched
}
