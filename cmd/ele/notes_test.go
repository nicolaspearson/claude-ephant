package main

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nicolaspearson/claude-ephant/internal/notes"
)

func TestNewestOfKindSortsByTimeNotTheLocalDate(t *testing.T) {
	east := notes.Note{Date: "2026-11-02", ID: "20261102-aaaaaa", Kind: notes.KindHandoff, Project: "gateway", Time: "2026-11-01T22:00:00Z"}
	west := notes.Note{Date: "2026-11-01", ID: "20261101-bbbbbb", Kind: notes.KindHandoff, Project: "gateway", Time: "2026-11-01T23:00:00Z"}
	require.Equal(t, []notes.Note{west, east}, newestOfKind([]notes.Note{east, west}, notes.KindHandoff, "gateway"))
}

func TestWalkChainGivesTheEarliestDateAndSnoozeCount(t *testing.T) {
	question := func(id string, date string, supersedes ...string) notes.Note {
		return notes.Note{Body: "Plan candidate: x", Date: date, ID: id, Kind: notes.KindQuestion, Supersedes: supersedes}
	}
	reminder := func(id string, date string, supersedes ...string) notes.Note {
		return notes.Note{Body: "Plan candidate: x", Date: date, Due: date, ID: id, Kind: notes.KindReminder, Supersedes: supersedes}
	}
	tests := []struct {
		all          []notes.Note
		head         string
		name         string
		wantEarliest string
		wantSnoozes  int
	}{
		{
			all:          []notes.Note{question("q", "2026-10-01"), reminder("r", "2026-10-20", "q")},
			head:         "r",
			name:         "a converted candidate has no snooze",
			wantEarliest: "2026-10-01",
		},
		{
			all:          []notes.Note{reminder("a", "2026-11-01", "b"), reminder("b", "2026-10-25", "c"), reminder("c", "2026-10-28", "b")},
			head:         "a",
			name:         "a cycle ends the walk",
			wantEarliest: "2026-10-25",
			wantSnoozes:  2,
		},
		{
			all:          []notes.Note{reminder("r2", "2026-11-01", "r1"), reminder("r3", "2026-11-10", "r2")},
			head:         "r3",
			name:         "a forgotten link ends the walk",
			wantEarliest: "2026-11-01",
			wantSnoozes:  1,
		},
		{
			all:          []notes.Note{question("q", "2026-11-02")},
			head:         "q",
			name:         "a lone question has no snooze",
			wantEarliest: "2026-11-02",
		},
		{
			all:          []notes.Note{question("q1", "2026-10-03"), question("q2", "2026-10-19"), question("q3", "2026-11-01"), question("m", "2026-11-14", "q2", "q1", "q3")},
			head:         "m",
			name:         "a merge keeps its oldest member's date",
			wantEarliest: "2026-10-03",
		},
		{
			all: []notes.Note{
				question("qa", "2026-09-01"), reminder("ra1", "2026-09-10", "qa"), reminder("ra2", "2026-09-24", "ra1"), reminder("ra3", "2026-10-08", "ra2"),
				reminder("rb1", "2026-10-05"), reminder("rb2", "2026-10-19", "rb1"),
				reminder("m", "2026-11-12", "ra3", "rb2"),
			},
			head:         "m",
			name:         "a merge of reminder candidates takes the highest count",
			wantEarliest: "2026-09-01",
			wantSnoozes:  2,
		},
		{
			all:          []notes.Note{reminder("r1", "2026-10-01"), reminder("m", "2026-10-20", "r1", "gone")},
			head:         "m",
			name:         "a merge with a forgotten member adds no snooze",
			wantEarliest: "2026-10-01",
		},
		{
			all:          []notes.Note{reminder("r1", "2026-10-01"), question("q", "2026-10-10", "r1"), reminder("r2", "2026-10-24", "q")},
			head:         "r2",
			name:         "a question between reminders adds none",
			wantEarliest: "2026-10-01",
			wantSnoozes:  1,
		},
		{
			all:          []notes.Note{reminder("r", "2026-10-01"), question("q", "2026-10-10", "r")},
			head:         "q",
			name:         "a question over a reminder has no snooze",
			wantEarliest: "2026-10-01",
		},
		{
			all:          []notes.Note{question("q1", "2026-10-01"), question("q2", "2026-10-08"), reminder("m", "2026-10-20", "q1", "q2"), reminder("s", "2026-11-03", "m")},
			head:         "s",
			name:         "a reminder merging questions is the conversion",
			wantEarliest: "2026-10-01",
			wantSnoozes:  1,
		},
		{
			all:          []notes.Note{reminder("r1", "2026-10-01"), reminder("r2", "2026-10-15", "r1"), reminder("r3", "2026-10-29", "r2")},
			head:         "r3",
			name:         "two snoozes",
			wantEarliest: "2026-10-01",
			wantSnoozes:  2,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			earliest, snoozes := walkChain(notesByID(test.all), test.head)
			require.Equal(t, test.wantEarliest, earliest)
			require.Equal(t, test.wantSnoozes, snoozes)
		})
	}
}
