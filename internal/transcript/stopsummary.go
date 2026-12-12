package transcript

import (
	"bytes"
	"encoding/json"
)

// StopSummarySubtype marks the system line that, as of 2026-11-16, Claude Code 2.1.311 writes once per Stop, none for
// a Stop whose hooks Esc cancels.
const StopSummarySubtype = "stop_hook_summary"

type StopSummary struct {
	// Continued is whether a Stop hook's additionalContext kept the turn going.
	Continued bool
	Timestamp string
	UUID      string
}

type stopSummaryLine struct {
	HookAdditionalContext []string `json:"hookAdditionalContext"`
	IsSidechain           bool     `json:"isSidechain"`
	Subtype               string   `json:"subtype"`
	Timestamp             string   `json:"timestamp"`
	Type                  string   `json:"type"`
	UUID                  string   `json:"uuid"`
}

func StopSummaries(raw []byte) []StopSummary {
	var summaries []StopSummary
	for line := range bytes.SplitSeq(raw, []byte("\n")) {
		if summary, ok := StopSummaryLine(line); ok {
			summaries = append(summaries, summary)
		}
	}
	return summaries
}

// StopSummaryLine reads the line a session's own stop leaves; a subagent's, on a sidechain, is not one.
func StopSummaryLine(raw []byte) (StopSummary, bool) {
	if !bytes.Contains(raw, []byte(`"`+StopSummarySubtype+`"`)) {
		return StopSummary{}, false
	}
	var parsed stopSummaryLine
	if json.Unmarshal(raw, &parsed) != nil || parsed.Type != "system" || parsed.Subtype != StopSummarySubtype || parsed.IsSidechain {
		return StopSummary{}, false
	}
	return StopSummary{Continued: len(parsed.HookAdditionalContext) > 0, Timestamp: parsed.Timestamp, UUID: parsed.UUID}, true
}
