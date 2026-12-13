package transcript

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStopSummaryLineReadsEachStopOfTheSessionAndWhetherAHookContinuedIt(t *testing.T) {
	lines := []string{
		`{"type":"user","message":{"role":"user","content":"what is a stop_hook_summary line?"},"timestamp":"2026-12-11T11:08:00.000Z","uuid":"u1"}`,
		`{"type":"system","subtype":"stop_hook_summary","hookCount":6,"hookInfos":[{"command":"ele stop-check","durationMs":371}],"hookErrors":[],"preventedContinuation":false,"stopReason":"","hasOutput":true,"hookAdditionalContext":["Checkpoint the change first."],"timestamp":"2026-12-11T11:08:33.176Z","uuid":"u2"}`,
		`{"type":"system","subtype":"stop_hook_summary","isSidechain":true,"hookAdditionalContext":[],"timestamp":"2026-12-11T11:09:00.000Z","uuid":"u3"}`,
		`{"type":"system","subtype":"turn_duration","about":"stop_hook_summary","timestamp":"2026-12-11T11:09:30.000Z","uuid":"u4"}`,
		`{"type":"system","subtype":"stop_hook_summary","hookAdditionalCon`,
		`{"type":"system","subtype":"stop_hook_summary","hookCount":6,"hookErrors":[],"hasOutput":false,"hookAdditionalContext":[],"isSidechain":false,"timestamp":"2026-12-11T11:10:02.004Z","uuid":"u5"}`,
	}

	var summaries []StopSummary
	for _, line := range append(lines, "") {
		if summary, ok := StopSummaryLine([]byte(line)); ok {
			summaries = append(summaries, summary)
		}
	}

	require.Equal(t, []StopSummary{
		{Continued: true, Timestamp: "2026-12-11T11:08:33.176Z", UUID: "u2"},
		{Timestamp: "2026-12-11T11:10:02.004Z", UUID: "u5"},
	}, summaries, "a prompt naming the line, a subagent's summary, another system line, a line cut inside and an empty one are no stop of the session")
}
