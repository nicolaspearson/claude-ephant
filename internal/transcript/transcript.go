package transcript

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/nicolaspearson/claude-ephant/internal/dto"
	"github.com/nicolaspearson/claude-ephant/internal/redact"
)

const (
	KindConversation = "conversation"
	KindHeadsUp      = "heads-up"
	KindPrompt       = "prompt"
	KindTool         = "tool"
)

// Claude Code marks a heads-up only by its text: once sent, its line is a typed prompt's. It arrives as the note's own
// line, or, sent with Chat in main session, quoted under an intro.
var headsUpPrefixes = []string{"✦ Heads up ·", "Here is a note offered by a side agent:\n\n> Heads up ·"}

const (
	// A review loop's plan-audit call names every draft before its settled file.
	argsLimit  = 2000
	inputLimit = 300
)

var cdPrefix = regexp.MustCompile(`^(\s*cd\s+("[^"]*"|'[^']*'|[^\s;&|]+)\s*(;|&&)\s*)+`)

// Marks harness text on user lines that carry no origin.
var harnessTags = []string{"<bash-stderr>", "<bash-stdout>", "<fork-boilerplate>", "<local-command-caveat>", "<local-command-stderr>", "<local-command-stdout>", "<system-reminder>", "<task-notification>", "[Request interrupted"}

// Priority order.
var primaryInputs = []string{"command", "file_path", "path", "pattern", "query", "url", "skill", "description", "prompt"}

type Entry struct {
	// A Bash call's whole command, unredacted: Text collapses whitespace and truncates it, which can hide a write.
	Command          string
	Entrypoint       string
	Kind             string
	SessionID        string
	Text             string
	Timestamp        string
	UUID             string
	WorkingDirectory string
}

type block struct {
	Content   json.RawMessage `json:"content"`
	ID        string          `json:"id"`
	Input     map[string]any  `json:"input"`
	IsError   bool            `json:"is_error"`
	Name      string          `json:"name"`
	Text      string          `json:"text"`
	ToolUseID string          `json:"tool_use_id"`
	Type      string          `json:"type"`
}

// launchResult is what a launch's result names of the subagent it started: Claude Code's toolUseResult, or, as
// launches, each task an omp job_result reports, which Format translates.
type launchResult struct {
	AgentID       string         `json:"agentId"`
	Launches      []claudeLaunch `json:"launches"`
	ResolvedModel string         `json:"resolvedModel"`
}

type usage struct {
	CacheCreationInputTokens int `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     int `json:"cache_read_input_tokens"`
	InputTokens              int `json:"input_tokens"`
	OutputTokens             int `json:"output_tokens"`
}

type line struct {
	AITitle    string `json:"aiTitle"`
	Attachment *struct {
		Content   json.RawMessage `json:"content"`
		HookEvent string          `json:"hookEvent"`
		HookName  string          `json:"hookName"`
		Type      string          `json:"type"`
	} `json:"attachment"`
	CustomTitle      string `json:"customTitle"`
	Effort           string `json:"effort"`
	Entrypoint       string `json:"entrypoint"`
	IsCompactSummary bool   `json:"isCompactSummary"`
	IsMeta           bool   `json:"isMeta"`
	IsSidechain      bool   `json:"isSidechain"`
	Message          *struct {
		Content json.RawMessage `json:"content"`
		ID      string          `json:"id"`
		Model   string          `json:"model"`
		Usage   *usage          `json:"usage"`
	} `json:"message"`
	Origin *struct {
		Kind string `json:"kind"`
	} `json:"origin"`
	SessionID               string `json:"sessionId"`
	SourceToolAssistantUUID string `json:"sourceToolAssistantUUID"`
	Timestamp               string `json:"timestamp"`
	// Raw: a tool's result is a string for some tools and an object for others.
	ToolUseResult    json.RawMessage `json:"toolUseResult"`
	Type             string          `json:"type"`
	UUID             string          `json:"uuid"`
	WorkingDirectory string          `json:"cwd"`
}

// ContextTokens is what a main-thread response read and wrote: the context the next turn starts from.
func ContextTokens(raw []byte) (int, bool) {
	var parsed line
	if json.Unmarshal(raw, &parsed) != nil || parsed.Type != "assistant" || parsed.IsSidechain || parsed.Message == nil || parsed.Message.Usage == nil {
		return 0, false
	}
	counts := parsed.Message.Usage
	total := counts.CacheCreationInputTokens + counts.CacheReadInputTokens + counts.InputTokens + counts.OutputTokens
	return total, total > 0
}

func Parse(raw []byte) ([]Entry, []dto.TranscriptEvent, error) {
	var parsed line
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, nil, fmt.Errorf("parse transcript line: %w", err)
	}
	if parsed.Type == "attachment" && parsed.Attachment != nil {
		return nil, attachmentEvents(parsed), nil
	}
	if parsed.Type == launchesLine {
		return nil, launchEvents(parsed, nil), nil
	}
	if parsed.Message == nil || (parsed.Type != "user" && parsed.Type != "assistant") {
		return nil, nil, nil
	}
	var text string
	var blocks []block
	if err := json.Unmarshal(parsed.Message.Content, &text); err != nil {
		if err = json.Unmarshal(parsed.Message.Content, &blocks); err != nil {
			if parsed.IsMeta || parsed.IsCompactSummary {
				return nil, nil, nil
			}
			return nil, nil, fmt.Errorf("parse message content: %w", err)
		}
	}
	events := lineEvents(parsed, text, blocks)
	if parsed.IsMeta || parsed.IsCompactSummary {
		return nil, events, nil
	}
	if parsed.Type == "user" && parsed.Origin != nil && parsed.Origin.Kind != "human" {
		return nil, events, nil
	}
	base := Entry{Entrypoint: parsed.Entrypoint, SessionID: parsed.SessionID, Timestamp: parsed.Timestamp, UUID: parsed.UUID, WorkingDirectory: parsed.WorkingDirectory}
	typed := func(text string) bool {
		return strings.TrimSpace(text) != "" && (parsed.Origin != nil || !harnessWritten(text))
	}
	// A subagent's user lines are its parent agent's brief, not the user's words.
	userKind := KindPrompt
	if parsed.IsSidechain && parsed.Origin == nil {
		userKind = KindConversation
	}

	userEntry := func(text string) Entry {
		trimmed := strings.TrimSpace(text)
		if userKind == KindPrompt && slices.ContainsFunc(headsUpPrefixes, func(prefix string) bool { return strings.HasPrefix(trimmed, prefix) }) {
			return with(base, KindHeadsUp, text)
		}
		return with(base, userKind, text)
	}

	if blocks == nil {
		if parsed.Type != "user" || !typed(text) {
			return nil, events, nil
		}
		return []Entry{userEntry(text)}, events, nil
	}
	var entries []Entry
	for _, block := range blocks {
		switch {
		case block.Type == "text" && parsed.Type == "user" && typed(block.Text):
			entries = append(entries, userEntry(block.Text))
		case block.Type == "text" && parsed.Type == "assistant" && strings.TrimSpace(block.Text) != "":
			entries = append(entries, with(base, KindConversation, block.Text))
		case block.Type == "tool_use" && parsed.Type == "assistant":
			entry := with(base, KindTool, ToolLine(block.Name, block.Input))
			if block.Name == "Bash" {
				entry.Command, _ = block.Input["command"].(string)
			}
			entries = append(entries, entry)
		}
	}
	return entries, events, nil
}

// Prompted reports whether an entry of this kind starts a turn.
func Prompted(kind string) bool {
	return kind == KindPrompt || kind == KindHeadsUp
}

func StartsCommand(command string, prefix string) bool {
	return strings.HasPrefix(cdPrefix.ReplaceAllString(strings.TrimSpace(command), ""), prefix)
}

// Title reads one title line. Claude Code re-appends them through a session, so the last of each kind is current.
func Title(raw []byte) (generated string, custom string) {
	var parsed line
	if json.Unmarshal(raw, &parsed) != nil {
		return "", ""
	}
	switch parsed.Type {
	case "ai-title":
		return redact.Redact(strings.TrimSpace(parsed.AITitle)), ""
	case "custom-title":
		return "", redact.Redact(strings.TrimSpace(parsed.CustomTitle))
	}
	return "", ""
}

func ToolLine(name string, input map[string]any) string {
	return name + ": " + primaryInput(input)
}

// Truncate collapses whitespace and cuts to 300 runes, redacting first: a token
// the cut splits no longer matches a pattern.
func Truncate(value string) string {
	return truncateTo(value, inputLimit)
}

func harnessWritten(text string) bool {
	trimmed := strings.TrimSpace(text)
	for _, tag := range harnessTags {
		if strings.HasPrefix(trimmed, tag) {
			return true
		}
	}
	return false
}

func primaryInput(input map[string]any) string {
	for _, key := range primaryInputs {
		if value, ok := input[key].(string); ok && value != "" {
			return Truncate(value)
		}
	}
	encoded, err := json.Marshal(input)
	if err != nil {
		return ""
	}
	return Truncate(string(encoded))
}

func truncateTo(value string, limit int) string {
	value = strings.Join(strings.Fields(redact.Redact(value)), " ")
	if runes := []rune(value); len(runes) > limit {
		return string(runes[:limit]) + "…"
	}
	return value
}

func with(base Entry, kind string, text string) Entry {
	base.Kind = kind
	base.Text = redact.Redact(text)
	return base
}
