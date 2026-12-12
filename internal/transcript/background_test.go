package transcript

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPendingBackgroundListsEachLaunchNoLineHandsBack(t *testing.T) {
	agentLaunch := `{"type":"user","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_a1","content":"Async agent launched successfully.\nagentId: a1b2c3"}]},"toolUseResult":{"isAsync":true,"status":"async_launched","agentId":"a1b2c3"}}`
	commandLaunch := `{"type":"user","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_b1","content":"Command running in background with ID: bx1."}]},"toolUseResult":{"stdout":"","stderr":"","backgroundTaskId":"bx1"}}`
	foreground := `{"type":"user","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_c1","content":"ok"}]},"toolUseResult":{"stdout":"ok","stderr":""}}`
	tests := []struct {
		lines   []string
		name    string
		pending []string
	}{
		{lines: []string{commandLaunch, `{"type":"user","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_s1","content":"No task bx1"}]},"toolUseResult":{"message":"No task found","task_id":"bx1"}}`}, name: "a command TaskStop did not stop", pending: []string{"toolu_b1"}},
		{lines: []string{commandLaunch}, name: "a command launched", pending: []string{"toolu_b1"}},
		{lines: []string{commandLaunch, `{"type":"user","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_s1","content":"{\"message\":\"Successfully stopped task: bx1 (sleep 600)\"}"}]},"toolUseResult":{"message":"Successfully stopped task: bx1 (sleep 600)","task_id":"bx1","task_type":"local_bash","command":"sleep 600"}}`}, name: "a command stopped with TaskStop"},
		{lines: []string{commandLaunch, `{"type":"user","message":{"role":"user","content":"<task-notification>\n<tool-use-id>toolu_b1</tool-use-id>\n<status>completed</status>\n</task-notification>"}}`}, name: "a command's notification on a user line, by tool use id"},
		{lines: []string{foreground}, name: "a foreground result"},
		{lines: []string{agentLaunch, "not json"}, name: "a line that is not JSON", pending: []string{"toolu_a1"}},
		{lines: []string{agentLaunch, `{"type":"api-request-blob","message":{"role":"user","content":"<task-id>a1b2c3</task-id>"}}`}, name: "a request blob naming the id", pending: []string{"toolu_a1"}},
		{lines: []string{agentLaunch, `{"type":"queue-operation","isSidechain":true,"content":"<task-id>a1b2c3</task-id>"}`}, name: "a subagent's line naming the id", pending: []string{"toolu_a1"}},
		{lines: []string{`{"type":"user","isSidechain":true,"message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_d1","content":"launched"}]},"toolUseResult":{"status":"async_launched","agentId":"d1"}}`}, name: "a subagent's own launch"},
		{lines: []string{agentLaunch}, name: "an agent launched", pending: []string{"toolu_a1"}},
		{lines: []string{agentLaunch, `{"type":"attachment","isSidechain":false,"attachment":{"type":"queued_command","prompt":"<agent-message from=\"a1b2c3\">\n[Subagent hand-back] done"}}`}, name: "an agent's hand-back in an attachment"},
		{lines: []string{agentLaunch, `{"type":"queue-operation","operation":"enqueue","content":"<task-notification>\n<task-id>a1b2c3</task-id>\n<status>completed</status>\n</task-notification>"}`}, name: "an agent's notification on a queued line, by task id"},
		{lines: []string{agentLaunch, `{"type":"assistant","message":{"role":"assistant","content":"<task-id>a1b2c3</task-id>"}}`}, name: "an assistant line naming the id", pending: []string{"toolu_a1"}},
		{lines: []string{agentLaunch, commandLaunch, `{"type":"queue-operation","operation":"enqueue","content":"<task-notification>\n<task-id>bx1</task-id>\n</task-notification>"}`}, name: "one of two handed back", pending: []string{"toolu_a1"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.pending, PendingBackground([]byte(strings.Join(test.lines, "\n")+"\n")))
		})
	}
}
