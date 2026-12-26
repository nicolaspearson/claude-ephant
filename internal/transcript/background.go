package transcript

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
	"time"
)

var handback = regexp.MustCompile(`<tool-use-id>([^<]+)</tool-use-id>|<task-id>([^<]+)</task-id>|<agent-message from="([^"]+)"`)

// Background follows a session's background launches across lines fed one at a time.
type Background struct {
	handed   map[string]bool
	launches []launch
}

type backgroundLine struct {
	Attachment *struct {
		Prompt json.RawMessage `json:"prompt"`
	} `json:"attachment"`
	Content     json.RawMessage `json:"content"`
	IsSidechain bool            `json:"isSidechain"`
	Message     *struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
	Timestamp     string          `json:"timestamp"`
	ToolUseResult json.RawMessage `json:"toolUseResult"`
	Type          string          `json:"type"`
}

type backgroundResult struct {
	AgentID          string `json:"agentId"`
	BackgroundTaskID string `json:"backgroundTaskId"`
	Status           string `json:"status"`
}

type launch struct {
	at      time.Time
	task    string
	toolUse string
}

// Pending lists by tool use id each launch at or after since that no line hands back; an undated launch counts only
// for the zero since.
func (background *Background) Pending(since time.Time) []string {
	var pending []string
	for _, started := range background.launches {
		if !background.handed[started.toolUse] && !background.handed[started.task] && !started.at.Before(since) {
			pending = append(pending, started.toolUse)
		}
	}
	return pending
}

// Read takes one transcript line. As of 2026-12-12 (Claude Code 2.1.332) a launch's result carries an agent's id or a
// command's task id, and its end arrives as a notification or hand-back naming that id or the launch's tool use id, on
// a queued line, its attachment or a user line; a command stopped with TaskStop gets no notification, only the stop's
// own result naming its task id. As of 2026-12-23 (Claude Code 2.1.352) the result line carries its timestamp.
func (background *Background) Read(rawLine []byte) {
	var line backgroundLine
	if json.Unmarshal(rawLine, &line) != nil || line.IsSidechain {
		return
	}
	// An assistant line, or the request blob quoting one, can name an id it has not been handed.
	if line.Type != "attachment" && line.Type != "queue-operation" && line.Type != "user" {
		return
	}
	if background.handed == nil {
		background.handed = map[string]bool{}
	}
	var said []string
	var text string
	if json.Unmarshal(line.Content, &text) == nil {
		said = append(said, text)
	}
	if line.Attachment != nil && json.Unmarshal(line.Attachment.Prompt, &text) == nil {
		said = append(said, text)
	}
	if line.Message != nil {
		if json.Unmarshal(line.Message.Content, &text) == nil {
			said = append(said, text)
		} else if started, ok := launchOf(line); ok {
			background.launches = append(background.launches, started)
		} else if task := stoppedTask(line); task != "" {
			background.handed[task] = true
		}
	}
	for _, text := range said {
		for _, match := range handback.FindAllStringSubmatch(text, -1) {
			background.handed[match[1]+match[2]+match[3]] = true
		}
	}
}

// PendingBackground lists by tool use id each background launch, an agent or a Bash command, no line hands back.
func PendingBackground(raw []byte) []string {
	var background Background
	for line := range bytes.SplitSeq(raw, []byte("\n")) {
		background.Read(line)
	}
	return background.Pending(time.Time{})
}

func launchOf(line backgroundLine) (launch, bool) {
	var result backgroundResult
	if json.Unmarshal(line.ToolUseResult, &result) != nil {
		return launch{}, false
	}
	task := result.BackgroundTaskID
	if result.Status == "async_launched" {
		task = result.AgentID
	}
	if task == "" {
		return launch{}, false
	}
	var blocks []struct {
		ToolUseID string `json:"tool_use_id"`
		Type      string `json:"type"`
	}
	if json.Unmarshal(line.Message.Content, &blocks) != nil {
		return launch{}, false
	}
	at, _ := time.Parse(time.RFC3339Nano, line.Timestamp)
	for _, block := range blocks {
		if block.Type == "tool_result" && block.ToolUseID != "" {
			return launch{at: at, task: task, toolUse: block.ToolUseID}, true
		}
	}
	return launch{}, false
}

func stoppedTask(line backgroundLine) string {
	var result struct {
		Message string `json:"message"`
		TaskID  string `json:"task_id"`
	}
	if json.Unmarshal(line.ToolUseResult, &result) != nil || !strings.HasPrefix(result.Message, "Successfully stopped task") {
		return ""
	}
	return result.TaskID
}
