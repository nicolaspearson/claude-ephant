package checkpoint

import (
	"bufio"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/nicolaspearson/claude-ephant/internal/dto"
)

type Finding struct {
	AlsoRaisedBy []string
	AnchorAnswer string
	AnchorKind   string
	Category     string
	Check        string
	Evidence     string
	Kind         string
	Origin       string
	Outcome      string
	PlanLine     string
	Severity     string
	Shared       bool
	Source       string
	Stage        string
	Verdict      string
}

type Loaded struct {
	First                 string
	Runs                  []Run
	TemporaryRepositories []string
	Unreadable            int
}

type Run struct {
	ChangeLines   float64
	ChangeUnknown bool
	Date          string
	Dropped       map[string]float64
	Duration      int64
	Findings      []Finding
	Forge         string
	Mode          string
	Mutations     map[string]float64
	Notes         map[string]float64
	Regate        [][]string
	Replaces      bool
	Repository    string
	Rereview      string
	RereviewFiles []string
	Reviewed      string
	Rework        bool
	ReworkLogged  bool
	Scope         string
	Session       string
	Target        string
	Timed         bool
	Version       int
	When          time.Time
}

// StatsQuery bounds the stats and gives the session index's checkpoint runs, for each logged checkpoint to join one.
type StatsQuery struct {
	JoinTime    bool                     // join every line by repository and time, though it carries a session
	Project     func(root string) string // the session index's project for a log line's repository
	ProjectOnly string                   // where set, only lines whose repository Project names this
	Since       time.Time
	Until       time.Time // the range stops before it
	Windows     []dto.Window
}

type counted[K comparable] struct {
	count int
	key   K
}

// Load counts a line it cannot read as unreadable and skips it. A missing file loads as empty. A zero until bounds nothing.
func Load(path string, since time.Time, until time.Time) (Loaded, error) {
	var loaded Loaded
	file, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return loaded, nil
	}
	if err != nil {
		return loaded, err
	}
	defer file.Close()
	temporary := temporaryRoots()
	reader := bufio.NewReader(file)
	for {
		line, err := reader.ReadString('\n')
		if line != "" {
			run, when, ok := parseRun(line)
			if !ok {
				loaded.Unreadable++
			} else {
				if loaded.First == "" {
					loaded.First = run.Date[:10]
				}
				switch {
				case when.Before(since):
				case !until.IsZero() && !when.Before(until):
				case under(run.Repository, temporary):
					loaded.TemporaryRepositories = append(loaded.TemporaryRepositories, run.Repository)
				default:
					if run.Replaces {
						loaded.Runs = dropReplaced(loaded.Runs, run)
					}
					loaded.Runs = append(loaded.Runs, run)
				}
			}
		}
		if errors.Is(err, io.EOF) {
			return loaded, nil
		}
		if err != nil {
			return loaded, err
		}
	}
}

func Median(values []float64) float64 {
	sorted := slices.Sorted(slices.Values(values))
	middle := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[middle]
	}
	return (sorted[middle-1] + sorted[middle]) / 2
}

func Report(w io.Writer, runs []Run) {
	modes := map[string]int{}
	scopes := map[string]int{}
	var sized []float64
	for _, run := range runs {
		modes[run.Mode]++
		scopes[run.Scope]++
		if !run.ChangeUnknown {
			sized = append(sized, run.ChangeLines)
		}
	}
	size := "No change size known"
	if len(sized) > 0 {
		size = fmt.Sprintf("Median change %.6g lines added plus removed", Median(sized))
	}
	if unsized := len(runs) - len(sized); unsized > 0 {
		size += fmt.Sprintf(", %d of unknown size left out", unsized)
	}
	fmt.Fprintf(w, "Mode: full %d, small %d. %s.\n", modes["full"], modes["small"], size)
	fmt.Fprintf(w, "Scope: uncommitted %d, delta %d, branch %d.\n\n", scopes["uncommitted"], scopes["delta"], scopes["branch"])

	type staged struct {
		Finding
		mode string
	}
	var findings []staged
	for _, run := range runs {
		for _, finding := range run.Findings {
			findings = append(findings, staged{finding, run.Mode})
		}
	}
	fmt.Fprintln(w, "Who found what (verdict counts; a merged duplicate counts only for its source)")
	fmt.Fprintf(w, "%-10s %-14s %-6s %6s %8s %5s %11s %10s\n", "stage", "source", "mode", "fixed", "refuted", "open", "deliberate", "refuted %")
	table := map[[3]string]map[string]int{}
	for _, finding := range findings {
		key := [3]string{finding.Stage, finding.Source, finding.mode}
		if table[key] == nil {
			table[key] = map[string]int{}
		}
		table[key][finding.Verdict]++
	}
	keys := slices.SortedFunc(maps.Keys(table), func(left [3]string, right [3]string) int {
		return cmp.Or(strings.Compare(left[0], right[0]), strings.Compare(left[1], right[1]), strings.Compare(left[2], right[2]))
	})
	for _, key := range keys {
		verdicts := table[key]
		total := 0
		for _, count := range verdicts {
			total += count
		}
		fmt.Fprintf(w, "%-10s %-14s %-6s %6d %8d %5d %11d %10s\n", key[0], key[1], key[2], verdicts["fixed"], verdicts["refuted"], verdicts["open"], verdicts["deliberate"], percent(float64(verdicts["refuted"]), float64(total)))
	}

	fmt.Fprintln(w, "\nConfirmed findings (fixed or deliberate) by source and severity; a merged duplicate counts for each source that raised it")
	fmt.Fprintf(w, "%-14s %8s %7s %8s %4s %8s %7s\n", "source", "blocker", "defect", "quality", "nit", "unrated", "shared")
	severities := map[string]map[string]int{}
	for _, finding := range findings {
		if !confirmed(finding.Finding) {
			continue
		}
		for _, source := range append([]string{finding.Source}, finding.AlsoRaisedBy...) {
			if severities[source] == nil {
				severities[source] = map[string]int{}
			}
			severities[source][finding.Severity]++
			if finding.Shared {
				severities[source]["shared"]++
			}
		}
	}
	for _, source := range slices.Sorted(maps.Keys(severities)) {
		counts := severities[source]
		fmt.Fprintf(w, "%-14s %8d %7d %8d %4d %8d %7d\n", source, counts["blocker"], counts["defect"], counts["quality"], counts["nit"], counts["unrated"], counts["shared"])
	}
	if len(severities) == 0 {
		fmt.Fprintln(w, "  nothing")
	}

	confirmedRereview := func(finding Finding) bool {
		return finding.Stage == "rereview" && confirmed(finding)
	}
	ran, useful, broken, missed := 0, 0, 0, 0
	for _, run := range runs {
		if run.Rereview != "ran" {
			continue
		}
		ran++
		if slices.ContainsFunc(run.Findings, confirmedRereview) {
			useful++
		}
	}
	for _, finding := range findings {
		switch {
		case !confirmedRereview(finding.Finding):
		case finding.Origin == "fix":
			broken++
		default:
			missed++
		}
	}
	fmt.Fprintf(w, "\nRe-reviews: ran in %d of %d checkpoints (skipped when nothing changed after the first review)\n", ran, len(runs))
	fmt.Fprintf(w, "  found something confirmed: %d of %d\n", useful, ran)
	fmt.Fprintf(w, "  broken by a fix: %d\n", broken)
	fmt.Fprintf(w, "  missed by the first review: %d\n", missed)

	fmt.Fprintln(w, "\nCaught after review (gate, mutation, user), by category")
	var late [][2]string
	var older []string
	for _, finding := range findings {
		if slices.Contains([]string{"gate", "mutation", "user"}, finding.Stage) {
			late = append(late, [2]string{finding.Stage, finding.Category})
		}
		if finding.Origin == "earlier" && confirmed(finding.Finding) {
			older = append(older, finding.Category)
		}
	}
	WriteMostCommon(w, late, func(key [2]string) string { return fmt.Sprintf("%-9s %-32s", key[0], key[1]) })
	fmt.Fprintln(w, "\nOlder than the change (origin earlier), by category")
	WriteMostCommon(w, older, func(category string) string { return fmt.Sprintf("%-32s", category) })

	reportReworks(w, runs)

	mutations := map[string]float64{}
	notes := map[string]float64{}
	for _, run := range runs {
		for key, count := range run.Mutations {
			mutations[key] += count
		}
		for key, count := range run.Notes {
			notes[key] += count
		}
	}
	fmt.Fprintf(w, "\nMutations: %s run, %s failed as meant, %s inconclusive (%s), %s credited\n", whole(mutations["run"]), whole(mutations["failed"]), whole(mutations["inconclusive"]), percent(mutations["inconclusive"], mutations["run"]), whole(mutations["credited"]))
	// Only mined runs carry notes; parseRun reads none from the log.
	if len(notes) > 0 {
		fmt.Fprintf(w, "Notes: %s proposed, %s approved\n", whole(notes["proposed"]), whole(notes["approved"]))
	}

	var durations []float64
	byMode := map[string][]float64{}
	unmeasured := 0
	for _, run := range runs {
		switch {
		case run.Timed && run.Duration <= 0:
			unmeasured++
		case run.Timed:
			durations = append(durations, float64(run.Duration))
			byMode[run.Mode] = append(byMode[run.Mode], float64(run.Duration))
		}
	}
	if len(durations) == 0 && unmeasured == 0 {
		fmt.Fprintln(w, "Duration: no checkpoint carries one")
		return
	}
	if len(durations) > 0 {
		var medians []string
		for _, mode := range []string{"full", "small"} {
			if len(byMode[mode]) > 0 {
				medians = append(medians, fmt.Sprintf("%s %.1fm", mode, Median(byMode[mode])/60))
			}
		}
		fmt.Fprintf(w, "Duration, the freeze that opened the run to log line: median %.1fm over %d of %d checkpoints (%s); longest %.1fm\n", Median(durations)/60, len(durations), len(runs), strings.Join(medians, ", "), slices.Max(durations)/60)
	}
	if unmeasured > 0 {
		fmt.Fprintf(w, "Duration of 0 seconds or less, left out of the median: %d checkpoints; %d carry none\n", unmeasured, len(runs)-len(durations)-unmeasured)
	}
}

func ReportReviews(w io.Writer, runs []Run) {
	scopes := map[string]int{}
	dropped := map[string]float64{}
	var sized []float64
	for _, run := range runs {
		scopes[run.Scope]++
		sized = append(sized, run.ChangeLines)
		for key, count := range run.Dropped {
			dropped[key] += count
		}
	}
	fmt.Fprintf(w, "Reviews: mr %d, local-branch %d. Median change %.6g lines added plus removed.\n", scopes["mr"], scopes["local-branch"], Median(sized))
	fmt.Fprintf(w, "Dropped before verification: %s excluded, %s minor, %s already raised\n\n", whole(dropped["excluded"]), whole(dropped["minor"]), whole(dropped["raised"]))

	fmt.Fprintln(w, "Review findings by source; skip rate is skipped of those answered (drafted, published, raw, discarded, skipped)")
	fmt.Fprintf(w, "%-14s %9s %5s %8s %7s %9s %4s %9s %7s %10s %9s\n", "source", "confirmed", "open", "refuted", "drafted", "published", "raw", "discarded", "skipped", "unanswered", "skip rate")
	bySource := map[string]map[string]int{}
	total := map[string]int{}
	for _, run := range runs {
		for _, finding := range run.Findings {
			if bySource[finding.Source] == nil {
				bySource[finding.Source] = map[string]int{}
			}
			for _, counts := range []map[string]int{bySource[finding.Source], total} {
				counts[finding.Verdict]++
				counts[finding.Outcome]++
			}
		}
	}
	row := func(source string, counts map[string]int) {
		answered := counts["drafted"] + counts["published"] + counts["raw"] + counts["discarded"] + counts["skipped"]
		fmt.Fprintf(w, "%-14s %9d %5d %8d %7d %9d %4d %9d %7d %10d %9s\n", source, counts["confirmed"], counts["open"], counts["refuted"], counts["drafted"], counts["published"], counts["raw"], counts["discarded"], counts["skipped"], counts["unanswered"], percent(float64(counts["skipped"]), float64(answered)))
	}
	for _, source := range slices.Sorted(maps.Keys(bySource)) {
		row(source, bySource[source])
	}
	if len(bySource) == 0 {
		fmt.Fprintln(w, "  nothing")
		return
	}
	row("total", total)

	type place struct{ forge, kind string }
	anchors := map[place]map[string]int{}
	for _, run := range runs {
		for _, finding := range run.Findings {
			if finding.AnchorKind == "" {
				continue
			}
			key := place{run.Forge, finding.AnchorKind}
			if anchors[key] == nil {
				anchors[key] = map[string]int{}
			}
			anchors[key]["sent"]++
			anchors[key][finding.AnchorAnswer]++
		}
	}
	fmt.Fprintln(w, "\nAnchors sent, by forge and kind, with the forge's answer")
	fmt.Fprintf(w, "%-8s %-6s %5s %5s %6s %8s %6s\n", "forge", "kind", "sent", "kept", "moved", "refused", "unread")
	places := slices.SortedFunc(maps.Keys(anchors), func(left place, right place) int {
		return cmp.Or(cmp.Compare(left.forge, right.forge), cmp.Compare(left.kind, right.kind))
	})
	for _, key := range places {
		counts := anchors[key]
		fmt.Fprintf(w, "%-8s %-6s %5d %5d %6d %8d %6d\n", key.forge, key.kind, counts["sent"], counts["kept"], counts["moved"], counts["refused"], counts["unread"])
	}
	if len(places) == 0 {
		fmt.Fprintln(w, "  nothing")
	}
}

func WriteMostCommon[K comparable](w io.Writer, keys []K, format func(K) string) {
	var counts []counted[K]
	at := map[K]int{}
	for _, key := range keys {
		if _, seen := at[key]; !seen {
			at[key] = len(counts)
			counts = append(counts, counted[K]{key: key})
		}
		counts[at[key]].count++
	}
	slices.SortStableFunc(counts, func(left counted[K], right counted[K]) int { return right.count - left.count })
	for _, entry := range counts[:min(15, len(counts))] {
		fmt.Fprintf(w, "  %s %d\n", format(entry.key), entry.count)
	}
	if len(counts) == 0 {
		fmt.Fprintln(w, "  nothing")
	}
}

func WriteStats(w io.Writer, logPath string, query StatsQuery) error {
	logged, err := loadQuery(logPath, query)
	if err != nil {
		return err
	}
	var checkpoints, reviews []Run
	for _, run := range logged.Runs {
		if isReviewScope(run.Scope) {
			reviews = append(reviews, run)
		} else {
			checkpoints = append(checkpoints, run)
		}
	}
	starts := "The log has no readable line."
	if logged.First != "" {
		starts = "The log starts " + logged.First + "."
	}
	runs := fmt.Sprintf("%d checkpoint%s", len(checkpoints), plural(len(checkpoints)))
	if len(reviews) > 0 {
		runs += fmt.Sprintf(" and %d review%s", len(reviews), plural(len(reviews)))
	}
	fmt.Fprintf(w, "%s: %s logged. %s\n\n", queryBounds(query), runs, starts)
	if logged.Unreadable > 0 {
		fmt.Fprintf(w, "%d line%s of the whole log unreadable or missing a field the report reads; skipped.\n\n", logged.Unreadable, plural(logged.Unreadable))
	}
	if temporary := len(logged.TemporaryRepositories); temporary > 0 {
		fmt.Fprintf(w, "%d run%s over a repository under a temp directory left out.\n\n", temporary, plural(temporary))
	}
	if len(checkpoints) > 0 {
		Report(w, checkpoints)
		WriteCost(w, checkpoints, query)
	}
	if len(reviews) > 0 {
		if len(checkpoints) > 0 {
			fmt.Fprintln(w)
		}
		ReportReviews(w, reviews)
	}
	if len(logged.Runs) > 0 {
		fmt.Fprintln(w)
		reportVocabulary(w, logged.Runs)
	}
	if len(logged.Runs) == 0 {
		fmt.Fprintf(w, "Nothing logged in the window. The log is %s.\n", logPath)
	}
	return nil
}

func confirmed(finding Finding) bool {
	return finding.Verdict == "deliberate" || finding.Verdict == "fixed"
}

func dropReplaced(runs []Run, replacement Run) []Run {
	for index, earlier := range slices.Backward(runs) {
		if earlier.Repository == replacement.Repository && earlier.Target == replacement.Target && earlier.Reviewed == replacement.Reviewed {
			return slices.Delete(runs, index, index+1)
		}
	}
	return runs
}

func integral(value any) (int64, bool) {
	literal, ok := value.(json.Number)
	if !ok {
		return 0, false
	}
	parsed, err := literal.Int64()
	return parsed, err == nil
}

func loadQuery(logPath string, query StatsQuery) (Loaded, error) {
	logged, err := Load(logPath, query.Since, query.Until)
	if err != nil || query.ProjectOnly == "" {
		return logged, err
	}
	outside := func(repository string) bool { return query.Project(repository) != query.ProjectOnly }
	logged.Runs = slices.DeleteFunc(logged.Runs, func(run Run) bool { return outside(run.Repository) })
	logged.TemporaryRepositories = slices.DeleteFunc(logged.TemporaryRepositories, outside)
	return logged, nil
}

func parseCounts(value any, required string) (map[string]float64, bool) {
	object, ok := value.(map[string]any)
	if _, present := object[required]; !ok || !present {
		return nil, false
	}
	counts := map[string]float64{}
	for key, count := range object {
		parsed, ok := number(count)
		if !ok {
			return nil, false
		}
		counts[key] = parsed
	}
	return counts, true
}

func parseFinding(value any, version int) (Finding, bool) {
	object, ok := value.(map[string]any)
	if !ok {
		return Finding{}, false
	}
	var finding Finding
	for key, field := range map[string]*string{"category": &finding.Category, "origin": &finding.Origin, "source": &finding.Source, "stage": &finding.Stage, "verdict": &finding.Verdict} {
		if *field, ok = object[key].(string); !ok {
			return Finding{}, false
		}
	}
	finding.Category = MapCategory(finding.Category)
	finding.Check, _ = object["check"].(string)
	finding.Evidence, _ = object["evidence"].(string)
	finding.Kind, _ = object["kind"].(string)
	finding.PlanLine, _ = object["plan_line"].(string)
	if version < vocabularyVersion && finding.Stage == "gate" && finding.Source != gateSource {
		finding.Check, finding.Source = finding.Source, gateSource
	}
	finding.Outcome, _ = object["outcome"].(string)
	if anchor, ok := object["anchor"].(map[string]any); ok {
		finding.AnchorAnswer, _ = anchor["answer"].(string)
		finding.AnchorKind, _ = anchor["kind"].(string)
	}
	finding.Severity = "unrated"
	if severity, present := object["severity"]; present {
		finding.Severity, _ = severity.(string)
	}
	if others, ok := object["also_raised_by"].([]any); ok {
		finding.Shared = len(others) > 0
		for _, other := range others {
			if source, ok := other.(string); ok {
				finding.AlsoRaisedBy = append(finding.AlsoRaisedBy, source)
			}
		}
	}
	return finding, true
}

func parseRun(line string) (Run, time.Time, bool) {
	decoder := json.NewDecoder(strings.NewReader(line))
	decoder.UseNumber()
	var value any
	if decoder.Decode(&value) != nil || decoder.Decode(new(any)) != io.EOF {
		return Run{}, time.Time{}, false
	}
	object, ok := value.(map[string]any)
	if !ok {
		return Run{}, time.Time{}, false
	}
	var run Run
	if run.Date, ok = object["date"].(string); !ok {
		return Run{}, time.Time{}, false
	}
	when, err := time.Parse(time.RFC3339, run.Date)
	if err != nil {
		return Run{}, time.Time{}, false
	}
	mode, modeOK := object["mode"].(string)
	lines, linesOK := number(valueAt(object, "change", "lines"))
	entries, findingsOK := object["findings"].([]any)
	if !modeOK || !linesOK || !findingsOK {
		return Run{}, time.Time{}, false
	}
	run.ChangeLines, run.Mode = lines, mode
	if IsReview(object) {
		if run.Dropped, ok = parseCounts(object["dropped"], "excluded"); !ok {
			return Run{}, time.Time{}, false
		}
	} else {
		var mutationsOK, rereviewOK bool
		run.Mutations, mutationsOK = parseCounts(object["mutations"], "run")
		run.Rereview, rereviewOK = object["rereview"].(string)
		if !mutationsOK || !rereviewOK {
			return Run{}, time.Time{}, false
		}
	}
	// Problems takes 4.0 as 4, so stats must too.
	if wholeNumber(object["version"]) {
		version, _ := number(object["version"])
		run.Version = int(version)
	}
	for _, entry := range entries {
		finding, ok := parseFinding(entry, run.Version)
		if !ok {
			return Run{}, time.Time{}, false
		}
		run.Findings = append(run.Findings, finding)
	}
	run.ChangeUnknown, _ = object["change_unknown"].(bool)
	run.Duration, run.Timed = integral(object["duration"])
	run.Forge, _ = object["forge"].(string)
	run.Regate = stringLists(object["regate"])
	run.Replaces, _ = object["replaces"].(bool)
	run.Repository, _ = object["repository"].(string)
	if files := stringLists([]any{object["rereview_files"]}); len(files) == 1 {
		run.RereviewFiles = files[0]
	}
	run.Reviewed, _ = object["reviewed"].(string)
	run.Rework, run.ReworkLogged = object["rework"].(bool)
	run.Session, _ = object["session"].(string)
	run.Target, _ = object["target"].(string)
	run.When = when
	run.Scope = "uncommitted"
	if scope, present := object["scope"]; present {
		run.Scope, _ = scope.(string)
	}
	return run, when, true
}

func percent(part float64, total float64) string {
	if total == 0 {
		return "-"
	}
	return fmt.Sprintf("%.0f%%", math.Floor(100*part/total))
}

func plural(count int) string {
	if count == 1 {
		return ""
	}
	return "s"
}

func queryBounds(query StatsQuery) string {
	bounds := "Since " + query.Since.Format(time.DateOnly)
	if !query.Until.IsZero() {
		bounds += ", before " + query.Until.Format(time.DateOnly)
	}
	if query.ProjectOnly != "" {
		bounds += ", project " + query.ProjectOnly
	}
	return bounds
}

// A line without `rework` predates it, not a run without one.
func reportReworks(w io.Writer, runs []Run) {
	logged, reworks, rounds, regated, read := 0, 0, 0, 0, 0
	checks, files := map[string]int{}, map[string]int{}
	durations := map[bool][]float64{}
	for _, run := range runs {
		if !run.ReworkLogged {
			continue
		}
		logged++
		if run.Rework {
			reworks++
		}
		if len(run.Regate) > 0 {
			regated++
		}
		rounds += len(run.Regate)
		for _, round := range run.Regate {
			for _, check := range round {
				checks[check]++
			}
		}
		if len(run.RereviewFiles) > 0 {
			read++
		}
		for _, file := range run.RereviewFiles {
			files[file]++
		}
		if run.Timed && run.Duration > 0 {
			durations[run.Rework] = append(durations[run.Rework], float64(run.Duration))
		}
	}
	if logged == 0 {
		fmt.Fprintln(w, "\nReworks, re-gates and re-review files: no checkpoint logs them")
		return
	}
	fmt.Fprintf(w, "\nReworks: %d of %d checkpoints logging them were one", reworks, logged)
	for _, held := range []bool{true, false} {
		label := map[bool]string{false: "others", true: "reworks"}[held]
		if len(durations[held]) > 0 {
			fmt.Fprintf(w, "; median duration of %s %.1fm over %d", label, Median(durations[held])/60, len(durations[held]))
		}
	}
	fmt.Fprintln(w)
	rerun := "none"
	if len(checks) > 0 {
		names := slices.SortedFunc(maps.Keys(checks), func(left string, right string) int {
			return cmp.Or(checks[right]-checks[left], strings.Compare(left, right))
		})
		counted := make([]string, 0, len(names))
		for _, name := range names {
			counted = append(counted, fmt.Sprintf("%s %d", name, checks[name]))
		}
		rerun = strings.Join(counted, ", ")
	}
	fmt.Fprintf(w, "Re-gates: %d rounds in %d of %d checkpoints; checks rerun: %s\n", rounds, regated, logged, rerun)
	counts := make([]string, 0, len(rereviewFiles))
	for _, file := range rereviewFiles {
		counts = append(counts, fmt.Sprintf("%s %d", file, files[file]))
	}
	fmt.Fprintf(w, "Re-review files read, over %d re-reviews: %s\n", read, strings.Join(counts, ", "))
}

func reportVocabulary(w io.Writer, runs []Run) {
	var checks []string
	total, other := 0, 0
	planLines := map[string]int{}
	evidence := map[string]map[string]int{}
	var first time.Time
	for _, run := range runs {
		if run.Version >= vocabularyVersion && (first.IsZero() || run.When.Before(first)) {
			first = run.When
		}
		for _, finding := range run.Findings {
			total++
			if finding.Category == otherCategory {
				other++
			}
			if finding.Stage == "gate" {
				check := cmp.Or(finding.Check, "unnamed")
				if isPlanCheck(check) {
					check = planCheckName
				}
				checks = append(checks, check)
			}
			planLines[finding.PlanLine]++
			if run.Version < vocabularyVersion {
				continue
			}
			if evidence[finding.Source] == nil {
				evidence[finding.Source] = map[string]int{}
			}
			evidence[finding.Source][finding.Evidence]++
		}
	}
	fmt.Fprintf(w, "Categories, records before log rules %d mapped through ele's table: other %d of %d findings (%s)\n", vocabularyVersion, other, total, percent(float64(other), float64(total)))
	fmt.Fprintln(w, "Gate findings by check")
	WriteMostCommon(w, checks, func(check string) string { return fmt.Sprintf("%-32s", check) })
	fmt.Fprintf(w, "Plan-line findings: form %d, claim %d\n", planLines["form"], planLines["claim"])
	fmt.Fprintf(w, "Evidence by source, over records of log rules %d\n", vocabularyVersion)
	fmt.Fprintf(w, "%-14s %5s %7s %4s\n", "source", "read", "traced", "run")
	for _, source := range slices.Sorted(maps.Keys(evidence)) {
		counts := evidence[source]
		fmt.Fprintf(w, "%-14s %5d %7d %4d\n", source, counts["read"], counts["traced"], counts["run"])
	}
	if len(evidence) == 0 {
		fmt.Fprintln(w, "  nothing")
	}
	if first.IsZero() {
		fmt.Fprintf(w, "Records of log rules %d: none in the window\n", vocabularyVersion)
		return
	}
	older, since := 0, 0
	for _, run := range runs {
		if run.When.Before(first) {
			continue
		}
		since++
		if run.Version < vocabularyVersion {
			older++
		}
	}
	fmt.Fprintf(w, "Since the first record of log rules %d, %s: %d of %d records an older skill's\n", vocabularyVersion, first.UTC().Format(time.DateOnly), older, since)
}

func stringLists(value any) [][]string {
	outer, ok := value.([]any)
	if !ok {
		return nil
	}
	lists := make([][]string, 0, len(outer))
	for _, entry := range outer {
		inner, ok := entry.([]any)
		if !ok {
			return nil
		}
		list := make([]string, 0, len(inner))
		for _, item := range inner {
			text, ok := item.(string)
			if !ok {
				return nil
			}
			list = append(list, text)
		}
		lists = append(lists, list)
	}
	return lists
}

// The log holds git's physical toplevel: /tmp's and TMPDIR's symlink-resolved forms must match too.
func temporaryRoots() []string {
	roots := []string{"/private/tmp", "/tmp", filepath.Clean(os.TempDir())}
	if resolved, err := filepath.EvalSymlinks(os.TempDir()); err == nil {
		roots = append(roots, resolved)
	}
	return roots
}

func under(path string, roots []string) bool {
	return path != "" && slices.ContainsFunc(roots, func(root string) bool {
		return path == root || strings.HasPrefix(path, strings.TrimSuffix(root, "/")+"/")
	})
}

func whole(count float64) string {
	return strconv.FormatFloat(count, 'f', -1, 64)
}
