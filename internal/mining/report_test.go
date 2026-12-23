package mining

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func judgment(era string, session string, timestamp string, result string) Judgment {
	return Judgment{Classifier: "c", Era: era, Result: json.RawMessage(result), Session: session, Timestamp: timestamp}
}

func TestInlineReadsAnEraFromTheTimestampWhereNoneIsStored(t *testing.T) {
	require.True(t, judgment("", "s1", "2026-10-06T10:00:00Z", `{}`).Inline())
	require.False(t, judgment("", "s1", "2026-10-08T10:00:00Z", `{}`).Inline())
	require.True(t, judgment("inline", "s1", "2026-10-08T10:00:00Z", `{}`).Inline())
	require.False(t, judgment("subagent", "s1", "2026-10-06T10:00:00Z", `{}`).Inline())
}

func TestReportKeepsTheNotesTheMinedRunsProposed(t *testing.T) {
	runs := []Judgment{
		judgment("subagent", "s1", "2026-10-16T10:00:00Z", `{"mode":"full","findings":[],"notes":{"approved":1,"proposed":2}}`),
		judgment("subagent", "s1", "2026-10-17T10:00:00Z", `{"mode":"full","findings":[],"notes":{"approved":0,"proposed":1}}`),
	}
	var report bytes.Buffer

	require.NoError(t, Report(&report, runs, nil, nil, false))

	require.Contains(t, report.String(), "\nNotes: 3 proposed, 1 approved\n")

	report.Reset()
	require.NoError(t, Report(&report, []Judgment{judgment("subagent", "s1", "2026-10-21T10:00:00Z", `{"mode":"full","findings":[],"notes":{"approved":0,"proposed":0}}`)}, nil, nil, false))
	require.Contains(t, report.String(), "\nNotes: 0 proposed, 0 approved\n", "a mined zero is a figure")

	report.Reset()
	require.NoError(t, Report(&report, []Judgment{judgment("subagent", "s1", "2026-10-21T10:00:00Z", `{"mode":"full","findings":[]}`)}, nil, nil, false))
	require.NotContains(t, report.String(), "Notes:")
}

func TestReportLeavesInlineEraCyclesOutOfTheSubagentEra(t *testing.T) {
	cycles := []Judgment{
		judgment("", "s1", "2026-10-06T10:00:00Z", `{"started_by":"before"}`),
		judgment("inline", "s1", "2026-10-06T11:00:00Z", `{"started_by":"before"}`),
		judgment("", "s1", "2026-10-08T10:00:00Z", `{"started_by":"after"}`),
	}
	var report bytes.Buffer

	require.NoError(t, Report(&report, nil, cycles, nil, false))

	require.Contains(t, report.String(), "review-cycle judgments 1,")
	require.Contains(t, report.String(), "Review cycles started by after 1.")
	require.Contains(t, report.String(), "Inline-era review cycles, not reported: 2.")
}

func TestReportLeavesOutACycleInsideAJudgedRunsWindow(t *testing.T) {
	runs := []Judgment{judgment("subagent", "s1", "2026-10-08T10:00:00Z", `{"report_ts":"2026-10-08T10:30:00Z"}`)}
	cycles := []Judgment{
		judgment("", "s1", "2026-10-08T10:30:00Z", `{"started_by":"inside"}`),
		judgment("", "s1", "2026-10-08T10:40:00Z", `{"started_by":"after"}`),
		judgment("", "s2", "2026-10-08T10:10:00Z", `{"started_by":"elsewhere"}`),
	}
	var report bytes.Buffer

	require.NoError(t, Report(&report, runs, cycles, nil, false))

	require.Contains(t, report.String(), "run judgments 1, review-cycle judgments 2, cycles inside a judged run's window left out 1, checkpoints 3.")
	require.Contains(t, report.String(), "Review cycles started by after 1, elsewhere 1.")
}

func TestReportLeavesOutAnInlineRunJudgedWithoutPerPassCounts(t *testing.T) {
	runs := []Judgment{
		judgment("inline", "s1", "2026-09-10T10:00:00Z", `{"findings":{"quality":{"fixed":2,"refuted_or_left":1}},"credited_earlier_passes":true}`),
		judgment("inline", "s1", "2026-09-11T10:00:00Z", `{"findings":[]}`),
		judgment("inline", "s1", "2026-09-12T10:00:00Z", `{"is_checkpoint":false,"findings":{},"after":{"user_said_checkpoint_unwanted":true}}`),
	}
	var report bytes.Buffer

	require.NoError(t, Report(&report, runs, nil, nil, false))

	require.Contains(t, report.String(), "Inline era: run judgments 2, checkpoints 1.")
	require.Contains(t, report.String(), "Inline-era runs judged under the subagent-era prompt, with no per-pass counts, left out: 1.")
	require.Contains(t, report.String(), "Credited passes run earlier in the session: 1. Fixed nothing: 0.")
	require.Contains(t, report.String(), "quality             2                1")
	require.Contains(t, report.String(), "Said a checkpoint was unwanted: units 1.", "a unit judged no checkpoint still counts")
}

func TestReportLeavesOutAndCountsAJudgmentItCannotRead(t *testing.T) {
	runs := []Judgment{
		judgment("subagent", "s1", "2026-10-08T10:00:00Z", `{"is_checkpoint":"yes"}`),
		judgment("subagent", "s2", "2026-10-08T10:00:00Z", `{"change":{"lines":"12"}}`),
		judgment("subagent", "s3", "2026-10-08T10:00:00Z", `{"report_ts":"yesterday"}`),
		judgment("subagent", "s4", "2026-10-08T10:00:00Z", `{}`),
	}
	cycles := []Judgment{judgment("", "s3", "2026-10-08T10:10:00Z", `{"started_by":"after"}`)}
	var report bytes.Buffer

	require.NoError(t, Report(&report, runs, cycles, nil, false))

	require.Contains(t, report.String(), "run judgments 2, review-cycle judgments 1, cycles inside a judged run's window left out 0")
	require.Contains(t, report.String(), "Judgments whose result the report cannot read, left out: 2; a report_ts it cannot read, so covering no cycle: 1.")
}

func TestReportMapsTheClassifiersCategoriesAndGateSourcesOntoTheLogsList(t *testing.T) {
	runs := []Judgment{
		judgment("inline", "s1", "2026-09-10T10:00:00Z", `{"findings":{"quality":{"fixed":1,"refuted_or_left":0}},"finding_categories":["test-coverage"]}`),
		judgment("subagent", "s2", "2026-10-08T10:00:00Z", `{"mode":"full","findings":[{"category":"flaky-timeout","origin":"change","source":"task lint","stage":"gate","verdict":"fixed"},{"category":"stale-comment","origin":"change","source":"prose","stage":"review","verdict":"fixed"}]}`),
	}
	var report bytes.Buffer

	require.NoError(t, Report(&report, runs, nil, nil, false))

	require.Contains(t, report.String(), "\nFindings by category\n  untested                         1\n")
	require.Contains(t, report.String(), "\nFindings by category, 2 in all\n  flaky-test                       1\n  stale-claim                      1\n")
	require.Contains(t, report.String(), "\ngate       gate           full        1        0     0           0         0%\n")
}

func TestReportReadsTheLastStoredJudgmentPerUnit(t *testing.T) {
	runs := []Judgment{
		judgment("subagent", "s1", "2026-10-08T10:00:00Z", `{"mode":"full","findings":[{"source":"bugs","stage":"review","verdict":"refuted","category":"naming"}]}`),
		judgment("subagent", "s1", "2026-10-08T10:00:00Z", `{"mode":"small","findings":[]}`),
	}
	var report bytes.Buffer

	require.NoError(t, Report(&report, runs, nil, nil, false))

	require.Contains(t, report.String(), "Subagent era: run judgments 1, review-cycle judgments 0")
	require.Contains(t, report.String(), "Mode: full 0, small 1.")
	require.Contains(t, report.String(), "Refuted: 0 of 0 findings")
}

func TestReportShareableLeavesOutEachReportedProblemsSessionDateAndSummary(t *testing.T) {
	runs := []Judgment{
		judgment("subagent", "subagent-session", "2026-10-08T10:00:00Z", `{"after":{"user_reported_problem":true,"category":"routing","should_have_been_caught_by":"bugs","what":"Acme checkout screen broke"}}`),
		judgment("inline", "inline-session", "2026-09-10T10:00:00Z", `{"findings":{},"after":{"user_reported_problem":true,"category":"layout","should_have_been_caught_by":"spec","what":"Globex invoice page broke"}}`),
	}
	var report bytes.Buffer

	require.NoError(t, Report(&report, runs, nil, nil, false))

	require.Contains(t, report.String(), "  - subagent 2026-10-08 [routing/bugs] Acme checkout screen broke\n")
	require.Contains(t, report.String(), "  - inline-s 2026-09-10 [layout/spec] Globex invoice page broke\n")

	report.Reset()
	require.NoError(t, Report(&report, runs, nil, nil, true))

	require.Contains(t, report.String(), "\nUser reported a problem after 1 of 1 checkpoints; should have been caught by bugs 1\nUser disputed")
	require.Contains(t, report.String(), "\nUser reported a problem after 1 of 1 checkpoints; should have been caught by spec 1\nUser disputed")
	for _, leaked := range []string{"subagent ", "inline-s", "2026-10-08", "2026-09-10", "Acme", "Globex"} {
		require.NotContains(t, report.String(), leaked)
	}
}

func TestReportTimesTheUnitsItHasATimingFor(t *testing.T) {
	runs := []Judgment{
		judgment("subagent", "s1", "2026-10-08T10:00:00Z", `{}`),
		judgment("subagent", "s1", "2026-10-08T11:00:00Z", `{}`),
	}
	seconds := 90.0
	timings := map[UnitKey]Timing{{Analysis: "checkpoint-runs", Session: "s1", Timestamp: "2026-10-08T10:00:00Z"}: {
		ParentBash: 60, ParentGate: 30, Reviewers: []ReviewerTiming{{ConventionReads: 2, GateRuns: 1, Role: "bugs", Round: 1, Seconds: &seconds, Tools: 7}}, Seconds: 600,
	}}
	var report bytes.Buffer

	require.NoError(t, Report(&report, runs, nil, timings, false))

	require.Contains(t, report.String(), "units timed 1 of 2.")
	require.Contains(t, report.String(), "Window, opening to last line: median 10.0m")
	require.Contains(t, report.String(), "Bash in the main thread: median 60s, gate median 30s")
	require.Contains(t, report.String(), "bugs 1                      1      1      90     -           1                2      7")
}
