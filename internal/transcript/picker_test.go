package transcript

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPickerAnswersReadsEachAnswerOfTheSessionsOwnPickers(t *testing.T) {
	call := func(id string, name string, rest string) string {
		return `{"type":"assistant","message":{"role":"assistant","content":[{"type":"text","text":"Asking."},{"type":"tool_use","id":"` + id + `","name":"` + name + `","input":{}}]},"timestamp":"2026-12-11T11:00:00.000Z"` + rest + `}`
	}
	result := func(id string, toolUseResult string, timestamp string, rest string) string {
		return `{"type":"user","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"` + id + `","content":"User has answered your questions."}]},"toolUseResult":` + toolUseResult + `,"permissionDecision":{"decision":"accept","source":"user_temporary"},"timestamp":"` + timestamp + `"` + rest + `}`
	}
	commit := `{"questions":[{"question":"[q1 gateway/checkout-flow add-endpoint] Commit add-endpoint: feat: add the endpoint?","header":"Commit","multiSelect":false,"options":[{"label":"Commit (Recommended)"},{"label":"Hold"}]}],"answers":{"[q1 gateway/checkout-flow add-endpoint] Commit add-endpoint: feat: add the endpoint?":"Commit (Recommended)"}}`
	lines := []string{
		`{"type":"user","origin":{"kind":"human"},"message":{"role":"user","content":"does AskUserQuestion leave a toolUseResult?"},"timestamp":"2026-12-11T10:59:00.000Z"}`,
		call("toolu_01", "AskUserQuestion", ""),
		result("toolu_01", commit, "2026-12-11T11:00:07.250Z", ""),
		call("toolu_02", "Bash", ""),
		result("toolu_02", `{"stdout":"Commit probe-item? Commit","stderr":"","interrupted":false,"isImage":false}`, "2026-12-11T11:01:00.000Z", ""),
		result("toolu_02", `"Error: no \"answers\" given: {\"Commit probe-item?\": \"Commit\"}"`, "2026-12-11T11:01:15.000Z", ""),
		result("toolu_02", `{"answers":{"Commit probe-item?":"Commit"}}`, "2026-12-11T11:01:30.000Z", ""),
		result("toolu_09", `{"answers":{"Commit with no call?":"Commit"}}`, "2026-12-11T11:02:00.000Z", ""),
		call("toolu_03", "AskUserQuestion", `,"isSidechain":true`),
		result("toolu_03", `{"answers":{"Commit in a subagent?":"Commit"}}`, "2026-12-11T11:03:00.000Z", `,"isSidechain":true`),
		call("toolu_04", "AskUserQuestion", ""),
		result("toolu_04", `{"answers":{"Tea?":"Tea (Recommended)","Milk?":"No"}}`, "2026-12-11T11:04:00.000Z", ""),
		`{"type":"assistant","message":{"role":"assistant","content":[{"type":"tool_use","id":"toolu_05","name":"ToolSearch","input":{"query":"AskUserQuestion"}}]},"timestamp":"2026-12-11T11:05:00.000Z"}`,
		result("toolu_05", `{"answers":{"Commit by a search?":"Commit"}}`, "2026-12-11T11:05:30.000Z", ""),
		`{"type":"user","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_04"`,
	}

	answers := PickerAnswers([]byte(strings.Join(lines, "\n") + "\n"))

	require.Equal(t, []PickerAnswer{
		{Answer: "Commit (Recommended)", At: time.Date(2026, 12, 11, 11, 0, 7, 250_000_000, time.UTC), Question: "[q1 gateway/checkout-flow add-endpoint] Commit add-endpoint: feat: add the endpoint?"},
		{Answer: "No", At: time.Date(2026, 12, 11, 11, 4, 0, 0, time.UTC), Question: "Milk?"},
		{Answer: "Tea (Recommended)", At: time.Date(2026, 12, 11, 11, 4, 0, 0, time.UTC), Question: "Tea?"},
	}, answers, "a prompt naming the tool, another tool's result, an object or an error's string, an answers object on another tool's call, one naming the picker in its input included, or on no call, a subagent's picker and a line cut inside are no answer of the session's pickers")
	require.Empty(t, PickerAnswers(nil))
}
