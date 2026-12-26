package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nicolaspearson/claude-ephant/internal/notes"
)

func TestPlanCandidatesDropsEveryWordingOfACandidateClosedAsDone(t *testing.T) {
	all := []notes.Note{
		{Body: "Plan candidate: first wording.", Date: "2026-10-01", ID: "q-first", Kind: notes.KindQuestion, Scope: notes.ScopeGlobal},
		{Body: "Plan candidate: reworded.", Date: "2026-10-02", Due: "2026-10-16", ID: "r-reworded", Kind: notes.KindReminder, Scope: notes.ScopeGlobal, Supersedes: []string{"q-first"}},
		{Body: "Done: cmd/ele; reworded.", Date: "2026-11-01", ID: "d-done", Kind: notes.KindDecision, Scope: notes.ScopeGlobal, Supersedes: []string{"r-reworded"}},
	}

	require.Empty(t, planCandidates(all, everyNote), "a decision on the newest wording keeps every earlier one closed")
}

func TestPlanCandidatesGathersLiveCandidatesOldestByChainAge(t *testing.T) {
	all := []notes.Note{
		{Body: "Plan candidate: live question.", Date: "2026-11-01", ID: "q-live", Kind: notes.KindQuestion, Scope: notes.ScopeGlobal},
		{Body: "Plan candidate: answered.", Date: "2026-10-01", ID: "q-old", Kind: notes.KindQuestion, Scope: notes.ScopeGlobal},
		{Body: "Plan candidate: converted.", Date: "2026-11-10", Due: "2026-11-20", ID: "r-converted", Kind: notes.KindReminder, Scope: notes.ScopeGlobal, Supersedes: []string{"q-old"}},
		{Body: "Plan candidate: snoozed.", Date: "2026-11-02", Due: "2026-11-09", ID: "r-first", Kind: notes.KindReminder, Project: "gateway", Scope: notes.ScopeProject},
		{Body: "Plan candidate: snoozed.", Date: "2026-11-09", Due: "2026-11-14", ID: "r-snoozed", Kind: notes.KindReminder, Project: "gateway", Scope: notes.ScopeProject, Supersedes: []string{"r-first"}},
		{Body: "Plan candidate: closed.", Closed: "2026-11-03T09:00:00Z", Date: "2026-09-01", Due: "2026-09-15", ID: "r-closed", Kind: notes.KindReminder, Scope: notes.ScopeGlobal},
		{Body: "Plan candidate: another project's.", Date: "2026-09-02", ID: "q-billing", Kind: notes.KindQuestion, Project: "billing", Scope: notes.ScopeProject},
		{Body: "Plan candidate: moved here from billing.", Date: "2026-11-11", Due: "2026-11-25", ID: "r-moved", Kind: notes.KindReminder, Scope: notes.ScopeGlobal, Supersedes: []string{"q-billing-old"}},
		{Body: "Plan candidate: billing's first wording.", Date: "2026-08-20", ID: "q-billing-old", Kind: notes.KindQuestion, Project: "billing", Scope: notes.ScopeProject},
		{Body: "Renew the certificate.", Date: "2026-08-01", Due: "2026-08-01", ID: "r-plain", Kind: notes.KindReminder, Scope: notes.ScopeGlobal},
		{Body: "Should the prefix change?", Date: "2026-08-01", ID: "q-plain", Kind: notes.KindQuestion, Scope: notes.ScopeGlobal},
		{Body: "Plan candidate: decided.", Date: "2026-08-01", ID: "d-plain", Kind: notes.KindDecision, Scope: notes.ScopeGlobal},
	}
	ids := func(candidates []planCandidate) []string {
		var found []string
		for _, candidate := range candidates {
			found = append(found, candidate.note.ID)
		}
		return found
	}

	here := planCandidates(all, inProject("gateway"))
	require.Equal(t, []string{"r-moved", "r-converted", "q-live", "r-snoozed"}, ids(here))
	require.Equal(t, planCandidate{due: "2026-11-25", earliest: "2026-08-20", note: all[7]}, here[0], "a member in another project still dates the chain")
	require.Equal(t, planCandidate{due: "2026-11-20", earliest: "2026-10-01", note: all[2]}, here[1])
	require.Equal(t, planCandidate{earliest: "2026-11-01", note: all[0]}, here[2], "a question is undated")
	require.Equal(t, planCandidate{due: "2026-11-14", earliest: "2026-11-02", note: all[4], snoozes: 1}, here[3])

	require.Equal(t, []string{"r-moved", "q-billing", "r-converted", "q-live", "r-snoozed"}, ids(planCandidates(all, everyNote)))
}

func TestCandidateIsDueOnItsDateOrUndatedPastFourteenDays(t *testing.T) {
	now := time.Date(2026, 11, 15, 12, 0, 0, 0, time.Local)
	for _, test := range []struct {
		candidate planCandidate
		name      string
		want      bool
	}{
		{candidate: planCandidate{due: "2026-11-15T11:59", earliest: "2026-11-01"}, name: "due a minute ago", want: true},
		{candidate: planCandidate{due: "2026-11-15T12:01", earliest: "2026-11-01"}, name: "due in a minute"},
		{candidate: planCandidate{due: "2026-11-15T12:00", earliest: "2026-11-01"}, name: "due this minute", want: true},
		{candidate: planCandidate{due: "2026-11-15", earliest: "2026-11-01"}, name: "due today", want: true},
		{candidate: planCandidate{due: "2026-11-16", earliest: "2026-09-01"}, name: "due tomorrow, however old"},
		{candidate: planCandidate{earliest: "2026-11-01"}, name: "undated, 14 days old"},
		{candidate: planCandidate{earliest: "2026-10-31"}, name: "undated, 15 days old", want: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.want, candidateDue(test.candidate, now))
		})
	}
}

func TestCandidateSectionCountsWhatItsRoomLeavesOut(t *testing.T) {
	due := []planCandidate{
		{due: "2026-12-10", earliest: "2026-12-01", note: notes.Note{Body: "Plan candidate: one.", ID: "20261201-000001", Kind: notes.KindReminder}},
		{due: "2026-12-10", earliest: "2026-12-02", note: notes.Note{Body: "Plan candidate: two.", ID: "20261202-000002", Kind: notes.KindReminder}},
	}
	header := "Plan candidates due from ele, oldest by chain age first:\n"
	first := candidateEntry(due[0])

	require.Equal(t, header+"None shown for room; /ele:plan-audit candidates.\n", candidateSection(due, 0))
	require.Equal(t, header+first+"+1 more due; /ele:plan-audit candidates.\n", candidateSection(due, utf16Units(header+first+"+1 more due; /ele:plan-audit candidates.\n")))
}
