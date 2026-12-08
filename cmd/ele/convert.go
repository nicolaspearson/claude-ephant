package main

import (
	"cmp"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/nicolaspearson/claude-ephant/internal/datadir"
	"github.com/nicolaspearson/claude-ephant/internal/notes"
	"github.com/nicolaspearson/claude-ephant/internal/ownermap"
	"github.com/nicolaspearson/claude-ephant/internal/redact"
)

const (
	conversionBatch = 5
	conversionWeek  = 7
)

type conversion struct {
	candidate planCandidate
	due       string
	group     string
}

type conversionGroup struct {
	label string
	order string
}

// Owners in name order: each owner's projects, then its project-less group; everywhere last.
func conversionGroupOf(note notes.Note) conversionGroup {
	switch {
	case note.Owner == notes.OwnerEverywhere:
		return conversionGroup{label: "everywhere", order: "\xff"}
	case note.Scope == notes.ScopeProject:
		return conversionGroup{label: present(note.Owner, note.Project), order: note.Owner + "\x00\x00" + note.Project}
	default:
		return conversionGroup{label: note.Owner + ", project-less", order: note.Owner + "\x00\x01"}
	}
}

func conversionOwners(ownerMap ownermap.OwnerMap, owner string, all bool) ([]string, int, error) {
	switch {
	case all:
		return slices.Clone(ownerMap.Owners), 0, nil
	case owner != "" && !slices.Contains(ownerMap.Owners, owner):
		listed := "no owners"
		if len(ownerMap.Owners) > 0 {
			listed = strings.Join(ownerMap.Owners, ", ")
		}
		return nil, 2, fmt.Errorf("unknown owner %q; owner-map.json lists %s", owner, listed)
	case owner != "":
		return []string{owner}, 0, nil
	}
	resolved, err := currentOwner(ownerMap)
	if err != nil {
		return nil, 1, err
	}
	return []string{resolved}, 0, nil
}

func convertCandidates(args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("reminder convert-candidates", stderr)
	all := flags.Bool("all", false, "convert every owner's candidates")
	apply := flags.Bool("apply", false, "write the reminders; without it, only show them")
	owner := flags.String("owner", "", "convert this owner's candidates instead of the current directory's")
	positional, err := parseInterspersed(flags, args)
	if err != nil || len(positional) > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	if *all && *owner != "" {
		fmt.Fprintln(stderr, "ele: pass --all or --owner, not both")
		return 2
	}
	dataDirectory, err := datadir.Path()
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	ownerMap, err := ownermap.Load(filepath.Join(dataDirectory, "owner-map.json"))
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	owners, code, err := conversionOwners(ownerMap, *owner, *all)
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return code
	}
	noteDirectory := filepath.Join(dataDirectory, "notes")
	var loaded []notes.Note
	for _, folder := range append(owners, notes.OwnerEverywhere) {
		owned, _, readErr := notes.ReadOwner(noteDirectory, folder)
		if readErr != nil {
			fmt.Fprintf(stderr, "ele: %v\n", readErr)
			return 1
		}
		loaded = append(loaded, owned...)
	}
	scope := "everywhere"
	if len(owners) > 0 {
		scope = strings.Join(owners, ", ") + " and everywhere"
	}
	candidates := func(count int) string { return plural(count, "plan candidate", "plan candidates") }
	now := time.Now()
	planned := plannedConversions(loaded, now)
	if len(planned) == 0 {
		fmt.Fprintf(stdout, "ele has no plan candidates saved as questions for %s; nothing to convert.\n", scope)
		return 0
	}
	if !*apply {
		fmt.Fprintf(stdout, "Would convert %s of %s to reminders, oldest first, %d due a week in each group from today, or a week after its earlier conversions' latest due if later:\n", candidates(len(planned)), scope, conversionBatch)
		writeGrouped(stdout, planned, func(planned conversion) string {
			body := redact.Redact(strings.Join(strings.Fields(planned.candidate.note.Body), " "))
			return fmt.Sprintf("- %s due %s, since %s: %s\n", planned.candidate.note.ID, planned.due, planned.candidate.earliest, body)
		})
		fmt.Fprintln(stdout, "Nothing written; --apply writes them, and ele forget <id> on a written reminder brings its question back.")
		return 0
	}
	written := map[string]string{}
	var failure error
	for _, planned := range planned {
		var id string
		if id, failure = writeConversion(noteDirectory, planned, now); failure != nil {
			break
		}
		written[planned.candidate.note.ID] = id
	}
	var done []conversion
	var left []string
	for _, planned := range planned {
		if written[planned.candidate.note.ID] == "" {
			left = append(left, planned.candidate.note.ID)
			continue
		}
		done = append(done, planned)
	}
	if failure == nil {
		fmt.Fprintf(stdout, "Converted %s of %s to reminders:\n", candidates(len(planned)), scope)
	} else {
		fmt.Fprintf(stdout, "Converted %d of %s of %s to reminders:\n", len(done), candidates(len(planned)), scope)
	}
	writeGrouped(stdout, done, func(planned conversion) string {
		return fmt.Sprintf("- %s became reminder %s, due %s\n", planned.candidate.note.ID, written[planned.candidate.note.ID], planned.due)
	})
	if failure == nil {
		fmt.Fprintln(stdout, "ele forget <id> on one of these reminders brings its question back.")
		return 0
	}
	fmt.Fprintf(stderr, "ele: %v; %s left as questions: %s; the same command converts them\n", failure, candidates(len(left)), strings.Join(left, ", "))
	return 1
}

// A rerun starts each group a week after the latest due already given there, so batches never pile onto one day.
// A conversion copies its question's date and time; a snooze of a question stamps now, so it moves no start.
func plannedConversions(all []notes.Note, now time.Time) []conversion {
	byID := notesByID(all)
	today := now.Format(time.DateOnly)
	starts := map[string]string{}
	for _, note := range all {
		converted := note.Kind == notes.KindReminder && isPlanCandidate(note) && slices.ContainsFunc(note.Supersedes, func(id string) bool {
			target := byID[id]
			return target.Kind == notes.KindQuestion && target.Date == note.Date && target.Time == note.Time
		})
		if !converted {
			continue
		}
		due, err := time.ParseInLocation(time.DateOnly, note.Due[:len(time.DateOnly)], now.Location())
		if err != nil {
			continue
		}
		group := conversionGroupOf(note).label
		starts[group] = max(starts[group], due.AddDate(0, 0, conversionWeek).Format(time.DateOnly))
	}
	var planned []conversion
	for _, candidate := range planCandidates(all, everyNote) {
		if candidate.note.Kind == notes.KindQuestion {
			planned = append(planned, conversion{candidate: candidate, group: conversionGroupOf(candidate.note).label})
		}
	}
	slices.SortStableFunc(planned, func(a, b conversion) int {
		return cmp.Compare(conversionGroupOf(a.candidate.note).order, conversionGroupOf(b.candidate.note).order)
	})
	placed := map[string]int{}
	for at := range planned {
		group := planned[at].group
		start, err := time.ParseInLocation(time.DateOnly, max(today, starts[group]), now.Location())
		if err != nil {
			start = now
		}
		planned[at].due = start.AddDate(0, 0, conversionWeek*(placed[group]/conversionBatch)).Format(time.DateOnly)
		placed[group]++
	}
	return planned
}

func writeConversion(noteDirectory string, planned conversion, now time.Time) (string, error) {
	id, err := notes.NewID(now)
	if err != nil {
		return "", err
	}
	note := planned.candidate.note
	note.Due = planned.due
	note.ID = id
	note.Kind = notes.KindReminder
	note.Supersedes = []string{planned.candidate.note.ID}
	if _, err = notes.Write(noteDirectory, note); err != nil {
		return "", err
	}
	return id, nil
}

func writeGrouped(stdout io.Writer, planned []conversion, line func(conversion) string) {
	group := ""
	for _, each := range planned {
		if each.group != group {
			group = each.group
			fmt.Fprintf(stdout, "%s:\n", group)
		}
		fmt.Fprint(stdout, line(each))
	}
}
