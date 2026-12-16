package checkpoint

import (
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nicolaspearson/claude-ephant/internal/dto"
)

func TestWriteCostJoinsByTimeTheRunWhoseLogCallCameLast(t *testing.T) {
	at := func(seconds int, milliseconds int) time.Time {
		return time.Date(2026, 10, 15, 10, 0, seconds, milliseconds*int(time.Millisecond), time.UTC)
	}
	// Two sessions' runs in one project are open at the line's time; the other logged first.
	windows := []dto.Window{
		{Closings: []time.Time{at(5, 0)}, End: at(59, 0), Project: "gateway", Session: "other", Skill: "checkpoint", Start: at(0, 0), ToolCalls: 9},
		{Closings: []time.Time{at(30, 200)}, End: at(59, 0), Project: "gateway", Session: "own", Skill: "checkpoint", Start: at(1, 0), ToolCalls: 4},
	}
	runs := []Run{{Mode: "small", Repository: "/w/gateway", When: at(30, 0)}}
	var output bytes.Buffer

	WriteCost(&output, runs, StatsQuery{Project: func(string) string { return "gateway" }, Windows: windows})

	require.Regexp(t, `\nsmall +1 +4 `, output.String(), "the line's date, cut to the second, still follows its own log call stamped later in that second")
}
