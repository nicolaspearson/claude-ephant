package index

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nicolaspearson/claude-ephant/internal/dto"
)

func TestRunWindowsJoinsAFreezeToItsSkillCallAndSplitsALaterCheckpoint(t *testing.T) {
	// The skill call, its first freeze a minute on, a typed approval, the log call, then a second checkpoint's freeze
	// with no prompt between, its log call, and the next prompt.
	runs := runWindows("s1", []timelineItem{skillCall(0), freeze(1), prompt(5), logCall(10), freeze(12), logCall(20), prompt(30)})

	require.Len(t, runs, 2, "the freeze inside the skill's run joins it; the one after its log call starts another")
	require.Equal(t, minute(0), runs[0].Start)
	require.Equal(t, minute(12), runs[0].End, "the first run is cut where the second opens")
	require.False(t, runs[0].EndInclusive)
	require.Equal(t, []time.Time{minute(10)}, runs[0].Closings)
	require.Equal(t, minute(12), runs[1].Start)
	require.Equal(t, minute(30), runs[1].End, "the prompt after its own log call ends the second")
	require.Equal(t, []time.Time{minute(20)}, runs[1].Closings)
}

func TestRunWindowsKeepsOneRunAcrossPromptsBeforeItsLogCall(t *testing.T) {
	// The skill call, a typed answer, the first freeze, a typed approval of fixes, the log call and the next prompt.
	runs := runWindows("s1", []timelineItem{skillCall(0), prompt(1), freeze(2), prompt(5), logCall(10), prompt(30)})

	require.Len(t, runs, 1, "the freeze is the run's own, so the skill call keeps its log call and no prompt before it ends the run")
	require.Equal(t, minute(0), runs[0].Start)
	require.Equal(t, minute(30), runs[0].End)
}

func TestRunWindowsSplitsACheckpointThatNeverLoggedFromTheNext(t *testing.T) {
	// A freeze, a prompt, no log call, then a second checkpoint's freeze, its log call and the next prompt.
	runs := runWindows("s1", []timelineItem{freeze(0), prompt(5), freeze(30), logCall(40), prompt(50)})

	require.Len(t, runs, 2, "the second freeze passes --start after a prompt, so it is a later checkpoint, not the first's")
	require.Equal(t, minute(5), runs[0].End, "with no log call of its own, the first ends at its first prompt")
	require.Empty(t, runs[0].Closings, "the second's log call is not the first's")
	require.Equal(t, minute(30), runs[1].Start)
	require.Equal(t, []time.Time{minute(40)}, runs[1].Closings)
}

func TestStartsCheckpointReadsAFreezeCutBeforeItsPaths(t *testing.T) {
	require.True(t, startsCheckpoint("Bash: ele checkpoint freeze /w /s --start -- a.go"))
	require.True(t, startsCheckpoint("Bash: S=/tmp/x; ele checkpoint freeze /w $S --sta…"), "cut before --start could show")
	require.False(t, startsCheckpoint("Bash: ele checkpoint freeze /w /s -- a.go b.go c.…"), "cut after the separator, so no --start")
	require.False(t, startsCheckpoint("Bash: ele checkpoint freeze /w /s -- a.go"))
	require.False(t, startsCheckpoint("Bash: git commit -m 'pass --start' …"))
}

func TestWindowAtLooksBackOverRunsOpenedAtTheSameInstant(t *testing.T) {
	// Two skills opened at the same instant: the run sorted last ended first.
	windows := []dto.Window{{End: minute(10), Skill: "a", Start: minute(0)}, {End: minute(2), Skill: "b", Start: minute(0)}}

	require.Equal(t, 0, windowAt(windows, minute(5)))
	require.Equal(t, -1, windowAt(windows, minute(10)), "an end is outside the run")
	require.Equal(t, -1, windowAt(windows, minute(0).Add(-time.Second)))
}

func minute(n int) time.Time { return time.Date(2026, 10, 15, 10, n, 0, 0, time.UTC) }

func skillCall(n int) timelineItem {
	return timelineItem{at: minute(n), kind: itemOpener, skill: "checkpoint"}
}

// freeze is a freeze passing --start.
func freeze(n int) timelineItem {
	return timelineItem{at: minute(n), freeze: true, kind: itemOpener, skill: "checkpoint", start: true}
}

func logCall(n int) timelineItem {
	return timelineItem{at: minute(n), kind: itemCall, text: "Bash: ele checkpoint log /w"}
}

func prompt(n int) timelineItem { return timelineItem{at: minute(n), kind: itemPrompt} }
