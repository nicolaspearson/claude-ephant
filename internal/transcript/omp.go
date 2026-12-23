package transcript

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// HeadBytes is how much of a file's start Detect needs: omp's title slot and session header.
const HeadBytes = 64 << 10

// launchesLine is ele's own line type for an omp job_result, which Claude Code has no line for.
const launchesLine = "ele-launches"

// The plugin's skill directory and agent file names: omp 19.4.9 drops the plugin prefix as of 2026-12-08, so these names get theirs back.
var (
	eleAgents = []string{"architect", "checkpoint-reviewer", "explorer", "plan-reviewer", "report-reviewer", "researcher", "review-reader", "session-reviewer"}
	eleSkills = []string{"checkpoint", "dev", "diagnose", "flag", "grill", "handoff", "mine", "plan", "plan-audit", "pr", "recall", "recipe", "remember", "research", "review", "setup", "spec", "super-agent", "ticket-audit", "wrap", "write-report"}
)

var (
	// omp's hashline edits head each file `[PATH#TAG]` and name a move's target on an `MV PATH` line; apply_patch and
	// the older sloppy edits name theirs on `***` lines, the latter's ending ` all` to replace every match.
	editPaths = []*regexp.Regexp{
		regexp.MustCompile(`^\[(.+)#[0-9A-F]{4}\]$`),
		regexp.MustCompile(`^MV\s+(.+)$`),
		regexp.MustCompile(`^\*\*\* (?:Add|Update|Delete) File: (.+)$`),
		regexp.MustCompile(`^\*\*\* Move to: (.+)$`),
		regexp.MustCompile(`^\*\*\* Edit File: (.+?)(?i:\s+all)?$`),
	}
	ompToolNames = map[string]string{"ask": "AskUserQuestion", "bash": "Bash", "glob": "Glob", "grep": "Grep", "todo": "TodoWrite", "web_search": "WebSearch"}
	// A session file's name, which a subagent's parentSession path holds for its main session.
	sessionFileName = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}-\d{2}-\d{2}-\d{3}Z_([0-9a-f-]{36})(\.jsonl)?$`)
	skillPath       = regexp.MustCompile(`^skill://(?:ele/)?([a-z0-9-]+)(?::.*)?$`)
	// An `@@:open` whose name ends in a separate `all` opens no file, as omp reads it.
	sloppyAll = regexp.MustCompile(`(?i)(?:^|\s)all$`)
	// As of 2026-12-18 (omp 19.6.1), omp's default edit input: after any blank lines, `@@:begin` or `@@:open PATH`
	// opens it, each file under its own `@@:open PATH` line until `@@:end`; a body line that would read as a header is
	// escaped with a leading backslash, so every `@@:open` at a line's start is one.
	sloppyEdit = regexp.MustCompile(`^(?:[ \t]*\r?\n)*@@:(?:begin(?:\r?\n|$)|open(?: |\r?\n|$))`)
)

// Format says whose lines a transcript holds; the zero value is Claude Code's, whose lines Line returns unchanged.
type Format struct {
	directory string
	omp       bool
	rootID    string
	sessionID string
	subagent  bool
}

type claudeAttachment struct {
	Content   json.RawMessage `json:"content"`
	HookEvent string          `json:"hookEvent"`
	HookName  string          `json:"hookName"`
	Type      string          `json:"type"`
}

type claudeBlock struct {
	Content   json.RawMessage `json:"content,omitempty"`
	ID        string          `json:"id,omitempty"`
	Input     map[string]any  `json:"input,omitempty"`
	IsError   bool            `json:"is_error,omitempty"`
	Name      string          `json:"name,omitempty"`
	Text      string          `json:"text,omitempty"`
	ToolUseID string          `json:"tool_use_id,omitempty"`
	Type      string          `json:"type"`
}

// The Claude Code line Parse and the other readers take, holding only what a translated line sets.
type claudeLine struct {
	AITitle          string            `json:"aiTitle,omitempty"`
	Attachment       *claudeAttachment `json:"attachment,omitempty"`
	CustomTitle      string            `json:"customTitle,omitempty"`
	Effort           string            `json:"effort,omitempty"`
	IsCompactSummary bool              `json:"isCompactSummary,omitempty"`
	IsMeta           bool              `json:"isMeta,omitempty"`
	IsSidechain      bool              `json:"isSidechain,omitempty"`
	Message          *claudeMessage    `json:"message,omitempty"`
	Origin           *claudeOrigin     `json:"origin,omitempty"`
	SessionID        string            `json:"sessionId,omitempty"`
	Timestamp        string            `json:"timestamp,omitempty"`
	ToolUseResult    *claudeToolResult `json:"toolUseResult,omitempty"`
	Type             string            `json:"type"`
	UUID             string            `json:"uuid,omitempty"`
	WorkingDirectory string            `json:"cwd,omitempty"`
}

type claudeMessage struct {
	Content any    `json:"content"`
	ID      string `json:"id,omitempty"`
	Model   string `json:"model,omitempty"`
	Usage   *usage `json:"usage,omitempty"`
}

type claudeOrigin struct {
	Kind string `json:"kind"`
}

type claudeLaunch struct {
	AgentID string `json:"agentId"`
	Effort  string `json:"effort,omitempty"`
	Model   string `json:"model,omitempty"`
	// An omp task's place in its call; a Claude Code launch has none.
	TaskIndex *int   `json:"taskIndex,omitempty"`
	ToolUseID string `json:"toolUseId"`
}

type claudeToolResult struct {
	Launches []claudeLaunch `json:"launches,omitempty"`
	Status   string         `json:"status,omitempty"`
}

type ompBlock struct {
	Arguments map[string]any `json:"arguments"`
	ID        string         `json:"id"`
	Name      string         `json:"name"`
	Text      string         `json:"text"`
	Type      string         `json:"type"`
}

type ompHeader struct {
	Directory     string `json:"cwd"`
	ForkTrigger   string `json:"forkTrigger"`
	ID            string `json:"id"`
	ParentSession string `json:"parentSession"`
	Type          string `json:"type"`
}

type ompLine struct {
	Content    json.RawMessage `json:"content"`
	CustomType string          `json:"customType"`
	Data       struct {
		Result struct {
			Details struct {
				Progress []struct {
					ID                    string `json:"id"`
					Index                 *int   `json:"index"`
					ResolvedModel         string `json:"resolvedModel"`
					ResolvedThinkingLevel string `json:"resolvedThinkingLevel"`
				} `json:"progress"`
			} `json:"details"`
		} `json:"result"`
		ToolCallID string `json:"toolCallId"`
		ToolName   string `json:"toolName"`
	} `json:"data"`
	Details struct {
		Args   string `json:"args"`
		Name   string `json:"name"`
		Source string `json:"source"`
	} `json:"details"`
	ID      string `json:"id"`
	Message *struct {
		Attribution string          `json:"attribution"`
		Content     json.RawMessage `json:"content"`
		Details     struct {
			Async *struct{} `json:"async"`
		} `json:"details"`
		IsError         bool   `json:"isError"`
		Model           string `json:"model"`
		RequestControls struct {
			Effort struct {
				TopLevel string `json:"topLevel"`
			} `json:"effort"`
		} `json:"requestControls"`
		Role       string `json:"role"`
		Synthetic  bool   `json:"synthetic"`
		ToolCallID string `json:"toolCallId"`
		Usage      *struct {
			CacheRead  int `json:"cacheRead"`
			CacheWrite int `json:"cacheWrite"`
			Input      int `json:"input"`
			Output     int `json:"output"`
		} `json:"usage"`
	} `json:"message"`
	Source    string `json:"source"`
	Summary   string `json:"summary"`
	Timestamp string `json:"timestamp"`
	Title     string `json:"title"`
	Type      string `json:"type"`
}

// Detect reads a file's first bytes. Omp when the first line is its session header, or the first is its title slot and
// the second that header; anything else, an empty head included, is Claude Code's.
func Detect(head []byte) Format {
	first, rest, _ := bytes.Cut(head, []byte("\n"))
	header, ok := sessionHeader(first)
	if !ok {
		var title struct {
			Type string `json:"type"`
		}
		if json.Unmarshal(first, &title) != nil || title.Type != "title" {
			return Format{}
		}
		second, _, _ := bytes.Cut(rest, []byte("\n"))
		if header, ok = sessionHeader(second); !ok {
			return Format{}
		}
	}
	format := Format{directory: header.Directory, omp: true, rootID: header.ID, sessionID: header.ID}
	// As of 2026-12-08, omp 19.4.9 also writes parentSession on a rewound, forked or continued main session; only a
	// subagent's header says "task".
	if header.ForkTrigger != "task" {
		return format
	}
	format.subagent = true
	for component := range strings.SplitSeq(filepath.ToSlash(header.ParentSession), "/") {
		if match := sessionFileName.FindStringSubmatch(component); match != nil {
			format.rootID = match[1]
			break
		}
	}
	return format
}

// DetectAt leaves the file's offset alone, so the caller then reads it from the start.
func DetectAt(reader io.ReaderAt) (Format, error) {
	head := make([]byte, HeadBytes)
	read, err := reader.ReadAt(head, 0)
	if err != nil && !errors.Is(err, io.EOF) {
		return Format{}, err
	}
	return Detect(head[:read]), nil
}

// DetectReader peeks at the head, so the reader still starts at the file's first byte.
func DetectReader(reader *bufio.Reader) Format {
	head, _ := reader.Peek(HeadBytes)
	return Detect(head)
}

// Line returns raw for Claude Code; for omp, a Claude Code-shaped line, ele's own launchesLine for a task's
// job_result, or nil when the line holds nothing ele reads.
func (f Format) Line(raw []byte) []byte {
	if !f.omp {
		return raw
	}
	var parsed ompLine
	if json.Unmarshal(raw, &parsed) != nil {
		return nil
	}
	out := claudeLine{IsSidechain: f.subagent, SessionID: f.rootID, Timestamp: parsed.Timestamp, WorkingDirectory: f.directory}
	if parsed.ID != "" {
		out.UUID = f.sessionID + "/" + parsed.ID
	}
	switch parsed.Type {
	case "title", "title_change":
		title := strings.TrimSpace(parsed.Title)
		switch {
		case title == "":
			return nil
		case parsed.Source == "user":
			out.Type, out.CustomTitle = "custom-title", title
		default:
			out.Type, out.AITitle = "ai-title", title
		}
	case "compaction":
		out.Type, out.IsCompactSummary, out.Message = "user", true, &claudeMessage{Content: parsed.Summary}
	case "custom_message":
		if !f.customMessage(parsed, &out) {
			return nil
		}
	case "custom":
		if parsed.CustomType != "job_result" || parsed.Data.ToolName != "task" {
			return nil
		}
		result := &claudeToolResult{}
		for _, task := range parsed.Data.Result.Details.Progress {
			result.Launches = append(result.Launches, claudeLaunch{AgentID: task.ID, Effort: task.ResolvedThinkingLevel, Model: task.ResolvedModel, TaskIndex: task.Index, ToolUseID: parsed.Data.ToolCallID})
		}
		out.Type, out.ToolUseResult = launchesLine, result
	case "message":
		if parsed.Message == nil || !f.message(parsed, &out) {
			return nil
		}
	default:
		return nil
	}
	translated, err := json.Marshal(out)
	if err != nil {
		return nil
	}
	return translated
}

func (f Format) Omp() bool {
	return f.omp
}

func (f Format) Subagent() bool {
	return f.subagent
}

func (f Format) absolute(path string) string {
	if path == "" || strings.Contains(path, "://") || filepath.IsAbs(path) || f.directory == "" {
		return path
	}
	return filepath.Join(f.directory, path)
}

func (f Format) customMessage(parsed ompLine, out *claudeLine) bool {
	switch parsed.CustomType {
	case "ele-session-start":
		out.Type = "attachment"
		out.Attachment = &claudeAttachment{Content: parsed.Content, HookEvent: "SessionStart", HookName: "SessionStart:" + parsed.Details.Source, Type: "hook_additional_context"}
	case "session-stop-continuation":
		out.Type = "attachment"
		out.Attachment = &claudeAttachment{Content: parsed.Content, HookEvent: "Stop", HookName: "Stop", Type: "hook_additional_context"}
	case "skill-prompt":
		name := strings.TrimPrefix(parsed.Details.Name, "ele/")
		if name == "" {
			return false
		}
		text := "<command-name>/" + skillName(name) + "</command-name>"
		if parsed.Details.Args != "" {
			text += "\n<command-args>" + parsed.Details.Args + "</command-args>"
		}
		out.Type, out.Origin, out.Message = "user", &claudeOrigin{Kind: "human"}, &claudeMessage{Content: text}
	default:
		return false
	}
	return true
}

func (f Format) message(parsed ompLine, out *claudeLine) bool {
	message := parsed.Message
	switch message.Role {
	case "user":
		out.Type, out.Message = "user", &claudeMessage{Content: message.Content}
		switch {
		// A subagent's user lines are its brief, which Parse files as conversation only without an origin.
		case f.subagent:
		case message.Attribution == "user" && !message.Synthetic:
			out.Origin = &claudeOrigin{Kind: "human"}
		default:
			out.IsMeta = true
		}
	case "assistant":
		var blocks []ompBlock
		if json.Unmarshal(message.Content, &blocks) != nil {
			return false
		}
		content := []claudeBlock{}
		for _, block := range blocks {
			switch block.Type {
			case "text":
				content = append(content, claudeBlock{Text: block.Text, Type: "text"})
			case "toolCall":
				content = append(content, f.toolUses(block)...)
			}
		}
		out.Type, out.Message = "assistant", &claudeMessage{Content: content, ID: out.UUID, Model: message.Model}
		out.Effort = message.RequestControls.Effort.TopLevel
		if counts := message.Usage; counts != nil {
			out.Message.Usage = &usage{CacheCreationInputTokens: counts.CacheWrite, CacheReadInputTokens: counts.CacheRead, InputTokens: counts.Input, OutputTokens: counts.Output}
		}
	case "toolResult":
		result := claudeBlock{Content: message.Content, IsError: message.IsError, ToolUseID: message.ToolCallID, Type: "tool_result"}
		out.Type, out.Message = "user", &claudeMessage{Content: []claudeBlock{result}}
		// An async call's result, a task's or a background bash's, is only its launch: marked as Claude Code marks one, so mining does not read a task's as the agents' handback.
		if message.Details.Async != nil {
			out.ToolUseResult = &claudeToolResult{Status: "async_launched"}
		}
	default:
		return false
	}
	return true
}

// An edit naming several files is one Edit per file; each block keeps the call's id, which its result names.
func (f Format) toolUses(call ompBlock) []claudeBlock {
	use := func(name string, input map[string]any) claudeBlock {
		return claudeBlock{ID: call.ID, Input: input, Name: name, Type: "tool_use"}
	}
	argument := func(key string) string {
		value, _ := call.Arguments[key].(string)
		return value
	}
	switch call.Name {
	case "read":
		if match := skillPath.FindStringSubmatch(argument("path")); match != nil {
			return []claudeBlock{use("Skill", map[string]any{"skill": skillName(match[1])})}
		}
		return []claudeBlock{use("Read", map[string]any{"file_path": f.absolute(argument("path"))})}
	case "write":
		return []claudeBlock{use("Write", map[string]any{"file_path": f.absolute(argument("path"))})}
	case "edit", "apply_patch":
		paths := editedPaths(argument("path"), argument("input"))
		if len(paths) == 0 {
			return []claudeBlock{use("Edit", map[string]any{"file_path": ""})}
		}
		var uses []claudeBlock
		for _, path := range paths {
			uses = append(uses, use("Edit", map[string]any{"file_path": f.absolute(path)}))
		}
		return uses
	case "ast_edit":
		// It writes but names globs, so it counts as a writing command that names no path.
		var globs []string
		if listed, ok := call.Arguments["paths"].([]any); ok {
			for _, glob := range listed {
				if text, ok := glob.(string); ok {
					globs = append(globs, text)
				}
			}
		}
		return []claudeBlock{use("Bash", map[string]any{"command": strings.TrimSpace("ast_edit " + strings.Join(globs, " "))})}
	case "task":
		shared := argument("context")
		tasks, _ := call.Arguments["tasks"].([]any)
		var uses []claudeBlock
		for index, item := range tasks {
			task, _ := item.(map[string]any)
			agent, _ := task["agent"].(string)
			description, _ := task["name"].(string)
			brief, _ := task["task"].(string)
			if shared != "" {
				brief = shared + "\n\n" + brief
			}
			// As of 2026-12-16 (omp 19.6.1), a task's name is its subagent's file name unless the session already used
			// it, when omp adds -2; its job_result, matched by the task's place in the call, gives the name used.
			uses = append(uses, use("Agent", map[string]any{"agentId": description, "description": description, "prompt": brief, "subagent_type": agentName(agent), "taskIndex": index}))
		}
		return uses
	}
	name := call.Name
	if claude, ok := ompToolNames[name]; ok {
		name = claude
	}
	return []claudeBlock{use(name, call.Arguments)}
}

func agentName(agent string) string {
	switch {
	case slices.Contains(eleAgents, agent):
		return "ele:" + agent
	case agent != "":
		return agent
	}
	return "task"
}

func editedPaths(path string, input string) []string {
	if path != "" {
		return []string{path}
	}
	if sloppyEdit.MatchString(input) {
		return sloppyPaths(input)
	}
	var paths []string
	for line := range strings.SplitSeq(input, "\n") {
		line = strings.TrimRight(line, "\r")
		for _, pattern := range editPaths {
			match := pattern.FindStringSubmatch(line)
			if match == nil {
				continue
			}
			if named := unquote(strings.TrimSpace(match[1])); named != "" && !slices.Contains(paths, named) {
				paths = append(paths, named)
			}
			break
		}
	}
	return paths
}

func sessionHeader(raw []byte) (ompHeader, bool) {
	var header ompHeader
	if json.Unmarshal(raw, &header) != nil || header.Type != "session" || header.ID == "" {
		return ompHeader{}, false
	}
	return header, true
}

func skillName(name string) string {
	if slices.Contains(eleSkills, name) {
		return "ele:" + name
	}
	return name
}

// sloppyPaths names each file a sloppy edit opens, as omp's own reader does.
func sloppyPaths(input string) []string {
	var paths []string
	for line := range strings.SplitSeq(input, "\n") {
		line = strings.TrimRight(line, "\r")
		if line == "@@:end" {
			break
		}
		named, ok := strings.CutPrefix(line, "@@:open ")
		if !ok {
			continue
		}
		named = strings.TrimSpace(named)
		if sloppyAll.MatchString(named) {
			continue
		}
		if named = unquote(named); named != "" && !slices.Contains(paths, named) {
			paths = append(paths, named)
		}
	}
	return paths
}

func unquote(path string) string {
	if len(path) >= 2 && (path[0] == '"' || path[0] == '\'') && path[len(path)-1] == path[0] {
		return path[1 : len(path)-1]
	}
	return path
}
