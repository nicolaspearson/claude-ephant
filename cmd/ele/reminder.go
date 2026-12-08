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
	if args[0] == "list" {
		return listReminders(ctx, args[1:], stdout, stderr)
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

// Sorts by Due in place; a done file moves Due to its interval after the file changed, or today while it is unreadable.
func withNextDue(reminders []notes.Note, now time.Time) []notes.Note {
	for at := range reminders {
		reminders[at].Due = nextDue(reminders[at], now)
	}
	slices.SortStableFunc(reminders, func(a, b notes.Note) int { return cmp.Compare(a.Due, b.Due) })
	return reminders
}
