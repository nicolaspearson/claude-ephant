package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/nicolaspearson/claude-ephant/internal/notes"
	"github.com/nicolaspearson/claude-ephant/internal/redact"
)

const (
	candidatesShown = 3
	maxSnoozes      = 3
)

type planCandidate struct {
	due      string
	earliest string
	note     notes.Note
	snoozes  int
}

func candidateCounts(due []planCandidate) string {
	if len(due) == 0 {
		return "No plan candidates due."
	}
	byGroup := map[string]int{}
	for _, candidate := range due {
		byGroup[candidateGroup(candidate.note)]++
	}
	var projects []string
	for group := range byGroup {
		if group != notes.ScopeGlobal && group != notes.ScopeEverywhere {
			projects = append(projects, group)
		}
	}
	slices.Sort(projects)
	var counts []string
	for _, group := range append(projects, notes.ScopeGlobal, notes.ScopeEverywhere) {
		if count := byGroup[group]; count > 0 {
			counts = append(counts, fmt.Sprintf("%s %d", group, count))
		}
	}
	return "Due plan candidates: " + strings.Join(counts, ", ") + "; /ele:plan-audit candidates in each project walks them."
}

func candidateDue(candidate planCandidate, now time.Time) bool {
	if candidate.due == "" {
		return candidate.earliest < now.AddDate(0, 0, -candidateAgeDays).Format(time.DateOnly)
	}
	return candidate.due <= now.Format(notes.DueMinute)
}

func candidateEntry(candidate planCandidate) string {
	due := cmp.Or(candidate.due, "undated")
	return fmt.Sprintf("- due %s, %s %s: %s%s\n", due, candidate.note.Kind, candidate.note.ID, candidateMark(candidate.earliest, candidate.snoozes), redact.Redact(strings.Join(strings.Fields(candidate.note.Body), " ")))
}

// A global note keeps the project it was written in, so scope decides.
func candidateGroup(note notes.Note) string {
	if note.Scope == notes.ScopeProject {
		return note.Project
	}
	return note.Scope
}

func candidateMark(earliest string, snoozes int) string {
	return fmt.Sprintf("since %s, %s: ", earliest, plural(snoozes, "snooze", "snoozes"))
}

func candidateSection(due []planCandidate, room int) string {
	shown := due[:min(len(due), candidatesShown)]
	entries := make([]string, len(shown))
	for index, candidate := range shown {
		entries[index] = candidateEntry(candidate)
	}
	section, _ := fitList("Plan candidates due from ele, oldest by chain age first:\n", entries, nil, len(due)-len(shown), func(hidden int, listed bool) string {
		if !listed {
			return "None shown for room; /ele:plan-audit candidates.\n"
		}
		return fmt.Sprintf("+%d more due; /ele:plan-audit candidates.\n", hidden)
	}, room)
	return section
}

func dueCandidates(candidates []planCandidate, now time.Time) []planCandidate {
	var due []planCandidate
	for _, candidate := range candidates {
		if candidateDue(candidate, now) {
			due = append(due, candidate)
		}
	}
	return due
}

func everyNote(notes.Note) bool { return true }

func inProject(project string) func(notes.Note) bool {
	return func(note notes.Note) bool { return note.Scope != notes.ScopeProject || note.Project == project }
}

// Chains are walked over all, not the kept notes: a member in another project still dates its chain.
func planCandidates(all []notes.Note, keep func(notes.Note) bool) []planCandidate {
	superseded := supersededBy(all)
	byID := notesByID(all)
	var found []planCandidate
	for _, note := range all {
		open := note.Kind == notes.KindQuestion || note.Kind == notes.KindReminder && note.Closed == ""
		if !open || superseded[note.ID] != "" || !isPlanCandidate(note) || !keep(note) {
			continue
		}
		earliest, snoozes := walkChain(byID, note.ID)
		candidate := planCandidate{earliest: earliest, note: note, snoozes: snoozes}
		if note.Kind == notes.KindReminder {
			candidate.due = note.Due
		}
		found = append(found, candidate)
	}
	slices.SortFunc(found, func(a, b planCandidate) int {
		return cmp.Or(cmp.Compare(a.earliest, b.earliest), cmp.Compare(a.note.ID, b.note.ID))
	})
	return found
}
