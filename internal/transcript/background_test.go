package transcript

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestBackgroundPendingLeavesOutALaunchStartedBeforeSince(t *testing.T) {
	var background Background
	for _, line := range []string{
		`{"type":"user","timestamp":"2026-12-23T14:30:00.000Z","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_dev","content":"started"}]},"toolUseResult":{"backgroundTaskId":"bdev"}}`,
		`{"type":"user","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_undated","content":"started"}]},"toolUseResult":{"backgroundTaskId":"bundated"}}`,
		`{"type":"user","timestamp":"2026-12-23T15:16:31.284Z","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_poll","content":"started"}]},"toolUseResult":{"backgroundTaskId":"bpoll"}}`,
	} {
		background.Read([]byte(line))
	}
	require.Equal(t, []string{"toolu_dev", "toolu_undated", "toolu_poll"}, background.Pending(time.Time{}), "the zero time leaves none out")
	require.Equal(t, []string{"toolu_poll"}, background.Pending(time.Date(2026, 12, 23, 15, 13, 11, 0, time.UTC)), "a launch before since, or with no time, is left out")
	require.Equal(t, []string{"toolu_poll"}, background.Pending(time.Date(2026, 12, 23, 15, 16, 31, 284_000_000, time.UTC)), "a launch at since is kept")
}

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
