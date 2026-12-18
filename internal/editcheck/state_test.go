package editcheck

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSettleHintsAFindingFixedAndBroughtBack(t *testing.T) {
	var state State
	finding := Finding{Check: "vet", File: "a.go", Fingerprint: "f1", Text: "a.go:3:1: bad"}
	state.Hold("", state.Settle("", readResult([]string{"a.go"}, finding)).Fresh)

	settled := state.Settle("", readResult([]string{"a.go"}))
	require.Empty(t, settled.Repeated.Findings)
	settled = state.Settle("", readResult([]string{"a.go"}, finding))
	require.Equal(t, []Finding{finding}, settled.Fresh.Findings)
}

func TestSettleHintsAFindingThatChanged(t *testing.T) {
	var state State
	standing := Finding{Check: "vet", File: "a.go", Fingerprint: "f1"}
	state.Hold("", state.Settle("", readResult([]string{"a.go"}, standing)).Fresh)

	changed := Finding{Check: "vet", File: "a.go", Fingerprint: "f2"}
	settled := state.Settle("", readResult([]string{"a.go"}, standing, changed))
	require.Equal(t, []Finding{changed}, settled.Fresh.Findings)
	require.Equal(t, []Finding{standing}, settled.Repeated.Findings)
}

func TestSettleHoldsAFileLeftUnformattedBack(t *testing.T) {
	var state State
	left := Finding{Check: "fmt", File: "a.txt", Fingerprint: fingerprint("fmt", away, ""), Reason: away}
	result := Result{Checks: []CheckRun{{Files: []string{"a.txt"}, Name: "fmt", Status: Read}}, Root: "/r", Unformatted: []Finding{left}}
	state.Hold("", state.Settle("", result).Fresh)

	settled := state.Settle("", result)
	require.Empty(t, settled.Fresh.Unformatted)
	require.Equal(t, []Finding{left}, settled.Repeated.Unformatted)
}

func TestSettleHoldsAFindingForTheAgentItWasSentTo(t *testing.T) {
	var state State
	finding := Finding{Check: "vet", File: "a.go", Fingerprint: "f1"}
	state.Hold("agent-1", state.Settle("agent-1", readResult([]string{"a.go"}, finding)).Fresh)

	require.Equal(t, []Finding{finding}, state.Settle("agent-1", readResult([]string{"a.go"}, finding)).Repeated.Findings)
	require.Equal(t, []Finding{finding}, state.Settle("", readResult([]string{"a.go"}, finding)).Fresh.Findings)
}

func TestSettleHoldsAHintedFindingBackWhileItsCheckReportsIt(t *testing.T) {
	var state State
	finding := Finding{Check: "vet", File: "a.go", Fingerprint: "f1"}
	first := state.Settle("", readResult([]string{"a.go"}, finding))
	require.Equal(t, []Finding{finding}, first.Fresh.Findings)
	state.Hold("", first.Fresh)

	second := state.Settle("", readResult([]string{"a.go"}, finding))
	require.Empty(t, second.Fresh.Findings)
	require.Equal(t, []Finding{finding}, second.Repeated.Findings)
}

func TestSettleKeepsAFindingWhoseCheckWasNotReadHeld(t *testing.T) {
	for _, status := range []string{CutShort, Failed, LeftOut, NotStarted, OverTime, Unread} {
		var state State
		finding := Finding{Check: "vet", File: "a.go", Fingerprint: "f1"}
		state.Hold("", state.Settle("", readResult([]string{"a.go"}, finding)).Fresh)

		state.Settle("", Result{Checks: []CheckRun{{Files: []string{"a.go"}, Name: "vet", Status: status}}, Root: "/r"})
		require.Contains(t, state.Held[heldKey("", "/r", "a.go")], "f1", status)
	}
}

func TestSettleStopsACheckThatRanOverItsOwnLimitAndNotOneCutShort(t *testing.T) {
	var state State
	state.Settle("", Result{Checks: []CheckRun{{Name: "slow", Status: OverTime}, {Name: "late", Status: CutShort}}, Root: "/r"})
	require.Equal(t, map[string][]string{"/r": {"slow"}}, state.Slow)
}

func TestStateCompactedForgetsTheHintsAndKeepsTheStoppedChecks(t *testing.T) {
	path := filepath.Join(t.TempDir(), "s.json")
	require.NoError(t, UpdateState(path, func(state *State) {
		state.Hold("", Result{Findings: []Finding{{Check: "vet", File: "a.go", Fingerprint: "f1"}}, Root: "/r"})
		state.Slow = map[string][]string{"/r": {"slow"}}
	}))
	require.NoError(t, UpdateState(path, func(state *State) { state.Compacted() }))

	require.NoError(t, UpdateState(path, func(state *State) {
		require.Empty(t, state.Held)
		require.Equal(t, map[string][]string{"/r": {"slow"}}, state.Slow)
	}))
}

func readResult(files []string, findings ...Finding) Result {
	return Result{Checks: []CheckRun{{Files: files, Name: "vet", Status: Read}}, Findings: findings, Root: "/r"}
}
