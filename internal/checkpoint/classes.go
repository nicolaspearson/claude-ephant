package checkpoint

import (
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"
)

type findingClass struct {
	category string
	kind     string // the manifest kind placing a gate finding here
	name     string
}

// A name never changes: an edit-time trial compares classes across windows.
var findingClasses = []findingClass{
	{category: "formatting", kind: "format", name: "format and wrap"},
	{category: "lint", kind: "lint", name: "lint"},
	{category: "ordering", name: "ordering"},
}

// WriteClasses counts checkpoints only: a review runs no gate, so its findings have no gate stage to set beside a
// checkpoint's.
func WriteClasses(w io.Writer, logPath string, query StatsQuery) error {
	logged, err := loadQuery(logPath, query)
	if err != nil {
		return err
	}
	modes := map[string]int{}
	var checkpoints []Run
	for _, run := range logged.Runs {
		if !isReviewScope(run.Scope) {
			checkpoints = append(checkpoints, run)
			modes[run.Mode]++
		}
	}
	fmt.Fprintf(w, "%s: %d checkpoint%s logged (%s).\n\n", queryBounds(query), len(checkpoints), plural(len(checkpoints)), joinCounts(modes, "full", "small"))
	fmt.Fprintln(w, "Classes: a finding is placed by its category, a gate finding with a kind by its check's kind")
	for _, class := range findingClasses {
		placedBy := "category " + class.category
		if class.kind != "" {
			placedBy += ", gate kind " + class.kind
		}
		fmt.Fprintf(w, "  %-16s %s\n", class.name, placedBy)
	}
	fmt.Fprintf(w, "  %-16s every other category; every other gate kind; %s\n\n", "none", planCheckName)

	type tally struct {
		mode, origin, stage map[string]int
		total               int
	}
	tallies := map[string]*tally{}
	none, unplaced := 0, 0
	for _, run := range checkpoints {
		for _, finding := range run.Findings {
			class, placed := placeFinding(finding)
			switch {
			case !placed:
				unplaced++
				continue
			case class == "":
				none++
				continue
			}
			counts := tallies[class]
			if counts == nil {
				counts = &tally{mode: map[string]int{}, origin: map[string]int{}, stage: map[string]int{}}
				tallies[class] = counts
			}
			counts.total++
			counts.mode[run.Mode]++
			counts.origin[finding.Origin]++
			counts.stage[finding.Stage]++
		}
	}
	for _, class := range findingClasses {
		counts := tallies[class.name]
		if counts == nil {
			fmt.Fprintf(w, "%s: 0 findings\n", class.name)
			continue
		}
		fmt.Fprintf(w, "%s: %d finding%s\n", class.name, counts.total, plural(counts.total))
		fmt.Fprintf(w, "  %-7s %s\n", "stage", joinCounts(counts.stage, "gate", "mutation", "rereview", "review", "user"))
		fmt.Fprintf(w, "  %-7s %s\n", "origin", joinCounts(counts.origin, "change", "earlier", "fix"))
		fmt.Fprintf(w, "  %-7s %s\n", "mode", joinCounts(counts.mode, "full", "small"))
	}
	fmt.Fprintf(w, "none: %d finding%s\n", none, plural(none))
	fmt.Fprintf(w, "Unplaced: %d gate finding%s with no kind, logged before ele checkpoint log wrote one or by a skill older than log rules %d\n", unplaced, plural(unplaced), vocabularyVersion)
	return nil
}

// Every key listed prints, a zero included, so two windows line up.
func joinCounts(counts map[string]int, keys ...string) string {
	for key := range maps.Keys(counts) {
		if !slices.Contains(keys, key) {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, fmt.Sprintf("%s %d", key, counts[key]))
	}
	return strings.Join(parts, ", ")
}

// An empty class is none; placed false is a gate finding with no kind to place it by.
func placeFinding(finding Finding) (string, bool) {
	if finding.Stage == "gate" {
		switch {
		case isPlanCheck(finding.Check):
			return "", true
		case finding.Kind == "":
			return "", false
		}
		for _, class := range findingClasses {
			if class.kind != "" && class.kind == finding.Kind {
				return class.name, true
			}
		}
		return "", true
	}
	for _, class := range findingClasses {
		if class.category == finding.Category {
			return class.name, true
		}
	}
	return "", true
}
