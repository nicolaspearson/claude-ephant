package main

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/nicolaspearson/claude-ephant/internal/harness"
	"github.com/nicolaspearson/claude-ephant/internal/highlight"
	"github.com/nicolaspearson/claude-ephant/internal/notes"
	"github.com/nicolaspearson/claude-ephant/internal/redact"
)

func closedReminders(all []notes.Note, project string) []notes.Note {
	superseded := supersededBy(all)
	return slices.DeleteFunc(remindersHere(all, project), func(note notes.Note) bool {
		return note.Closed == "" || superseded[note.ID] != ""
	})
}

// dueAfter is a date for whole days, else the minute rounded up, so a nudge never shows early.
func dueAfter(every time.Duration, from time.Time) string {
	if every%notes.Day == 0 {
		return from.AddDate(0, 0, int(every/notes.Day)).Format(time.DateOnly)
	}
	return from.Add(every + time.Minute - 1).Truncate(time.Minute).Format(notes.DueMinute)
}

func dueReminders(all []notes.Note, project string, now time.Time) []notes.Note {
	minute := now.Format(notes.DueMinute)
	return slices.DeleteFunc(withNextDue(openReminders(all, project), now), func(note notes.Note) bool { return note.Due > minute || isPlanCandidate(note) })
}

func interval(note notes.Note) string {
	if note.Every == 0 {
		return ""
	}
	count, unit := int(note.Every/time.Minute), "minute"
	switch {
	case note.Every%notes.Day == 0:
		count, unit = int(note.Every/notes.Day), "day"
	case note.Every%time.Hour == 0:
		count, unit = int(note.Every/time.Hour), "hour"
	}
	if count != 1 {
		unit += "s"
	}
	return fmt.Sprintf(", every %d %s", count, unit)
}

func listReminders(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("reminder list", stderr)
	listAll := flags.Bool("all", false, "add closed and superseded reminders")
	colour := flags.Bool("colour", false, "highlight the list; the colour option off or NO_COLOR wins")
	owner := flags.String("owner", "", "list this owner's reminders instead of the resolved one's")
	projectName := flags.String("project", "", "list this project's reminders instead of the working directory's")
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	scope, code, err := projectOrEverywhereNotes(ctx, *owner, *projectName)
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return code
	}
	superseded := supersededBy(scope.all)
	byID := notesByID(scope.all)
	now := time.Now()
	minute := now.Format(notes.DueMinute)
	var lines []string
	candidates, nudges := false, false
	for _, note := range withNextDue(remindersHere(scope.all, scope.project), now) {
		state, open := "due", true
		switch {
		case superseded[note.ID] != "":
			state, open = "superseded by "+superseded[note.ID], false
		case note.Closed != "":
			state, open = "closed "+note.Closed, false
		case note.Due > minute:
			state = "open"
		}
		if !open && !*listAll {
			continue
		}
		nudges = nudges || note.Every > 0
		mark := ""
		if isPlanCandidate(note) {
			earliest, snoozes := walkChain(byID, note.ID)
			mark = "plan candidate " + candidateMark(earliest, snoozes)
			candidates = true
		}
		lines = append(lines, fmt.Sprintf("- %s  %sdue %s, reminder %s (%s%s): %s%s\n", state, nudgeMarker(note), note.Due, note.ID, note.Scope, interval(note), mark, strings.Join(strings.Fields(redact.Redact(note.Body)), " ")))
	}
	where := present(scope.owner, scope.project)
	var listing strings.Builder
	switch {
	case len(lines) > 0:
		trailer := "ele reminder close <id>... or ele reminder reopen <id>... to change one.\n"
		if nudges {
			trailer = "ele reminder close <id>... or ele reminder reopen <id>... to change one; closing one with an interval re-arms it, ele forget <id> drops it.\n"
		}
		if candidates {
			trailer += "A plan candidate takes no close: promote it, snooze it with ele reminder snooze <id> <date>, or drop it with a superseding decision giving why; /ele:plan-audit candidates walks all three.\n"
		}
		fmt.Fprintf(&listing, "Reminders for %s, soonest due first:\n%s%s", where, strings.Join(lines, ""), trailer)
	case *listAll:
		fmt.Fprintf(&listing, "ele has no reminders for %s.\n", where)
	default:
		fmt.Fprintf(&listing, "ele has no open reminders for %s; --all adds closed and superseded ones.\n", where)
	}
	if !*colour {
		fmt.Fprint(stdout, highlight.Message(listing.String(), false))
		return 0
	}
	fmt.Fprint(stdout, highlight.Message(listing.String(), colourOn(loadConfig(scope.dataDirectory, stderr), scope.owner)))
	return 0
}

func nextDue(note notes.Note, now time.Time) string {
	if note.DoneFile == "" {
		return note.Due
	}
	info, err := os.Stat(note.DoneFile)
	if err != nil {
		return min(note.Due, now.Format(time.DateOnly))
	}
	return max(note.Due, dueAfter(note.Every, info.ModTime().In(now.Location())))
}

func nudgeMarker(note notes.Note) string {
	if note.Every == 0 {
		return ""
	}
	return "↻ "
}

func openReminders(all []notes.Note, project string) []notes.Note {
	superseded := supersededBy(all)
	return slices.DeleteFunc(remindersHere(all, project), func(note notes.Note) bool {
		return note.Closed != "" || superseded[note.ID] != ""
	})
}

func reminderCommand(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	now := time.Now()
	changes := map[string]noteChange{
		"close": {
			apply: func(directory string, note notes.Note) error {
				if note.Every > 0 {
					return notes.SetDue(directory, note, dueAfter(note.Every, now))
				}
				return notes.MarkClosed(directory, note, now)
			},
			confirmation: "Closed",
			detail: func(note notes.Note) string {
				if note.Every == 0 {
					return ""
				}
				if _, err := os.Stat(note.DoneFile); note.DoneFile != "" && err != nil {
					return "; its done file cannot be read, so it is due again now"
				}
				return "; due again " + dueAfter(note.Every, now)
			},
			eligible: openReminders,
			lister:   "ele reminder list",
			load:     projectOrEverywhereNotes,
			refusal: func(note notes.Note) string {
				if !isPlanCandidate(note) {
					return ""
				}
				return note.ID + " is a plan candidate, and close would drop it without a reason; promote it, snooze it with ele reminder snooze " + note.ID + " <date>, or drop it with a superseding decision giving why: /ele:plan-audit candidates walks all three"
			},
			wanted: "an open reminder",
		},
		"reopen": {
			apply:        notes.ClearClosed,
			confirmation: "Reopened",
			eligible:     closedReminders,
			lister:       "ele reminder list --all",
			load:         projectOrEverywhereNotes,
			wanted:       "a closed reminder",
		},
	}
	if len(args) == 0 {
		return misuse("reminder", args, stdout, stderr)
	}
	switch args[0] {
	case "convert-candidates":
		return convertCandidates(args[1:], stdout, stderr)
	case "list":
		return listReminders(ctx, args[1:], stdout, stderr)
	case "snooze":
		return snoozeCandidate(ctx, args[1:], stdout, stderr)
	}
	change, ok := changes[args[0]]
	if !ok {
		return misuse("reminder", args, stdout, stderr)
	}
	return applyChange(ctx, "reminder", args, change, stdout, stderr)
}

func remindersHere(all []notes.Note, project string) []notes.Note {
	var matched []notes.Note
	for _, note := range all {
		if note.Kind == notes.KindReminder && (note.Scope != notes.ScopeProject || note.Project == project) {
			matched = append(matched, note)
		}
	}
	slices.SortFunc(matched, func(a, b notes.Note) int {
		return cmp.Or(cmp.Compare(a.Due, b.Due), cmp.Compare(a.Time, b.Time), cmp.Compare(a.ID, b.ID))
	})
	return matched
}

// Not through remember: it refuses a reminder repeating an unsuperseded reminder's words, the target's own.
func snoozeCandidate(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("reminder snooze", stderr)
	owner := flags.String("owner", "", "snooze this owner's candidate instead of the resolved one's")
	projectName := flags.String("project", "", "snooze this project's candidate instead of the working directory's")
	positional, err := parseInterspersed(flags, args)
	if err != nil || len(positional) != 2 {
		return rejectCall(flags, err, stdout, stderr)
	}
	id, due := positional[0], positional[1]
	now := time.Now()
	if !notes.ValidDue(due) {
		fmt.Fprintf(stderr, "ele: %q is not YYYY-MM-DD or YYYY-MM-DDTHH:MM\n", due)
		return 2
	}
	if due[:len(time.DateOnly)] <= now.Format(time.DateOnly) {
		fmt.Fprintf(stderr, "ele: snooze to a date after today, not %s: one to today or earlier leaves the candidate due today and still spends a snooze\n", due)
		return 2
	}
	session := harness.SessionID(os.Getenv)
	if !notes.ValidSession(session) {
		session = ""
	}
	scope, code, err := projectOrEverywhereNotes(ctx, *owner, *projectName)
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return code
	}
	candidates := planCandidates(scope.all, inProject(scope.project))
	at := slices.IndexFunc(candidates, func(candidate planCandidate) bool { return candidate.note.ID == id })
	if at < 0 {
		fmt.Fprintf(stderr, "ele: %s is not a live plan candidate of %s. ele context lists them, and --project <name> looks in another project.\n", id, present(scope.owner, scope.project))
		return 1
	}
	target := candidates[at]
	if target.snoozes >= maxSnoozes {
		fmt.Fprintf(stderr, "ele: %s has been snoozed %d times, the most it takes; promote it, or drop it with a superseding decision giving why: /ele:plan-audit candidates walks both\n", id, target.snoozes)
		return 1
	}
	newID, err := notes.NewID(now)
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	note := notes.Note{
		Body:       target.note.Body,
		Date:       now.Format(time.DateOnly),
		Due:        due,
		ID:         newID,
		Kind:       notes.KindReminder,
		Owner:      target.note.Owner,
		Profile:    noteProfile(),
		Project:    target.note.Project,
		Scope:      target.note.Scope,
		Session:    session,
		Supersedes: []string{id},
		Time:       now.UTC().Format(time.RFC3339),
	}
	if _, err = notes.Write(scope.noteDirectory, note); err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	_, snoozes := walkChain(notesByID(append(scope.all, note)), newID)
	fmt.Fprintf(stdout, "Snoozed %s until %s as reminder %s; %d of %d snoozes used.\n", id, due, newID, snoozes, maxSnoozes)
	return 0
}

// Sorts by Due in place; a done file moves Due to its interval after the file changed, or today while it is unreadable.
func withNextDue(reminders []notes.Note, now time.Time) []notes.Note {
	for at := range reminders {
		reminders[at].Due = nextDue(reminders[at], now)
	}
	slices.SortStableFunc(reminders, func(a, b notes.Note) int { return cmp.Compare(a.Due, b.Due) })
	return reminders
}
