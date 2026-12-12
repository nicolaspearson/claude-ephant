package transcript

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"
	"time"
)

const pickerTool = "AskUserQuestion"

// PickerAnswer is one question of a picker with the label the user chose, at the time the result was written.
type PickerAnswer struct {
	Answer   string
	At       time.Time
	Question string
}

type pickerLine struct {
	IsSidechain bool `json:"isSidechain"`
	Message     *struct {
		Content []struct {
			ID        string `json:"id"`
			Name      string `json:"name"`
			ToolUseID string `json:"tool_use_id"`
			Type      string `json:"type"`
		} `json:"content"`
	} `json:"message"`
	Timestamp     string          `json:"timestamp"`
	ToolUseResult json.RawMessage `json:"toolUseResult"`
	Type          string          `json:"type"`
}

// PickerAnswers reads a session's transcript for the answers its pickers got. As of 2026-12-11, Claude Code 2.1.332
// writes one as a user line whose toolUseResult is an object holding answers, question to label, and whose first
// content block is the tool_result of an AskUserQuestion call an assistant line made; on another tool's line
// toolUseResult is an object without answers, or a string for an error. A result naming no such call, and a
// subagent's, on a sidechain, is none of the session's. The lines are unsigned: this reads what the file says, which
// a session that writes to it can make say anything.
func PickerAnswers(raw []byte) []PickerAnswer {
	var answers []PickerAnswer
	var calls []string
	for entry := range bytes.SplitSeq(raw, []byte("\n")) {
		// Every tool's result has a toolUseResult, a file's whole text among them: only a line that could be a picker's is parsed.
		if !bytes.Contains(entry, []byte(`"`+pickerTool+`"`)) && (!bytes.Contains(entry, []byte(`"toolUseResult"`)) || !bytes.Contains(entry, []byte(`"answers"`))) {
			continue
		}
		var parsed pickerLine
		if json.Unmarshal(entry, &parsed) != nil || parsed.IsSidechain || parsed.Message == nil || len(parsed.Message.Content) == 0 {
			continue
		}
		if parsed.Type == "assistant" {
			for _, block := range parsed.Message.Content {
				if block.Type == "tool_use" && block.Name == pickerTool && block.ID != "" {
					calls = append(calls, block.ID)
				}
			}
			continue
		}
		result := parsed.Message.Content[0]
		if parsed.Type != "user" || result.Type != "tool_result" || !slices.Contains(calls, result.ToolUseID) {
			continue
		}
		var picked struct {
			Answers map[string]string `json:"answers"`
		}
		if json.Unmarshal(parsed.ToolUseResult, &picked) != nil {
			continue
		}
		at, _ := time.Parse(time.RFC3339, parsed.Timestamp)
		for _, question := range slices.Sorted(maps.Keys(picked.Answers)) {
			answers = append(answers, PickerAnswer{Answer: picked.Answers[question], At: at, Question: question})
		}
	}
	return answers
}
