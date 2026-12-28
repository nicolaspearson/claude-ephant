package transcript

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/nicolaspearson/claude-ephant/internal/dto"
	"github.com/nicolaspearson/claude-ephant/internal/redact"
)

const (
	EventAgent      = "agent"
	EventCommand    = "command"
	EventCompaction = "compaction"
	EventHookBlock  = "hook-block"
	EventInjection  = "injection"
	EventLaunch     = "launch" // never stored: the index folds it into the agent event of the launch it names
	EventReply      = "reply"
	EventSkill      = "skill"
	EventTokens     = "tokens"
	EventToolError  = "tool-error"
)

var (
	// Hook events whose plain stdout reaches the model; for the rest only JSON additionalContext does. As of 2026-10-16
	// no transcript records UserPromptSubmit plain stdout, only additional context.
	plainContextHooks = []string{"SessionStart", "UserPromptSubmit"}
	stopHooks         = []string{"Stop", "SubagentStop"}
)

var (
	// Older checkpoint blocks split the paths into "Tracked, dirty" and "Untracked, new", either alone.
	changedPaths = regexp.MustCompile(`(?m)^(?:Changed|Tracked, dirty|Untracked, new): *(.*\S)`)
	claimLine    = regexp.MustCompile(`(?m)^Claim: *(.*\S)`)
	commandName  = regexp.MustCompile(`<command-name>/?([^<\s]+)</command-name>`)
	hookFeedback = regexp.MustCompile(`^([A-Za-z]+) hook feedback:`)
	reviewerFile = regexp.MustCompile(`reviewers/([a-z-]+)\.md`)
)

// Reviewers names the reviewer files an agent prompt sends its agent to, sorted, each once.
func Reviewers(prompt string) []string {
	var reviewers []string
	for _, match := range reviewerFile.FindAllStringSubmatch(prompt, -1) {
		reviewers = append(reviewers, match[1])
	}
	slices.Sort(reviewers)
	return slices.Compact(reviewers)
}

// StopContext is a Stop or SubagentStop hook's attachment context, which continues the turn as a block does.
func StopContext(attachmentType string, hookEvent string, content json.RawMessage) (string, bool) {
	if attachmentType != "hook_additional_context" || !slices.Contains(stopHooks, hookEvent) {
		return "", false
	}
	var text string
	if json.Unmarshal(content, &text) == nil {
		return text, true
	}
	var parts []string
	_ = json.Unmarshal(content, &parts)
	return strings.Join(parts, "\n"), true
}

// An omp task names its subagent at launch, as agentId; a Claude Code launch's result names it later.
func agentAttributes(id string, message string, input map[string]any) map[string]any {
	attributes := map[string]any{}
	if description, _ := input["description"].(string); description != "" {
		attributes["description"] = Truncate(description)
	}
	if background, _ := input["run_in_background"].(bool); background {
		attributes["background"] = true
	}
	for _, key := range []string{"agentId", "effort", "model"} {
		if value, _ := input[key].(string); value != "" {
			attributes[key] = value
		}
	}
	if id != "" {
		attributes["toolUseId"] = id
	}
	if message != "" {
		attributes["messageId"] = message
	}
	// A translated line's numbers decode as float64.
	if index, ok := input["taskIndex"].(float64); ok {
		attributes["taskIndex"] = int(index)
	}
	prompt, _ := input["prompt"].(string)
	if reviewers := Reviewers(prompt); len(reviewers) > 0 {
		attributes["reviewers"] = reviewers
	}
	return attributes
}

func agentType(input map[string]any) string {
	if name, _ := input["subagent_type"].(string); name != "" {
		return name
	}
	return "general-purpose"
}

func attachmentEvents(parsed line) []dto.TranscriptEvent {
	attachment := parsed.Attachment
	// Before the injection cases: a Stop hook's context is a block.
	if text, ok := StopContext(attachment.Type, attachment.HookEvent, attachment.Content); ok {
		return []dto.TranscriptEvent{{
			Attributes:       hookBlockAttributes(attachment.HookEvent + " hook feedback:\n" + text),
			Entrypoint:       parsed.Entrypoint,
			Kind:             EventHookBlock,
			Name:             attachment.HookEvent,
			SessionID:        parsed.SessionID,
			Timestamp:        parsed.Timestamp,
			UUID:             parsed.UUID,
			WorkingDirectory: parsed.WorkingDirectory,
		}}
	}
	var name string
	switch {
	case attachment.Type == "hook_additional_context":
		name = attachment.HookName
	case attachment.Type == "hook_success" && slices.Contains(plainContextHooks, attachment.HookEvent):
		name = attachment.HookName
	case attachment.Type == "skill_listing":
		name = "skills"
	default:
		return nil
	}
	bytes := contentBytes(attachment.Content)
	if bytes == 0 {
		return nil
	}
	return []dto.TranscriptEvent{{
		Attributes:       map[string]any{"bytes": bytes},
		Entrypoint:       parsed.Entrypoint,
		Kind:             EventInjection,
		Name:             name,
		SessionID:        parsed.SessionID,
		Timestamp:        parsed.Timestamp,
		UUID:             parsed.UUID,
		WorkingDirectory: parsed.WorkingDirectory,
	}}
}

func contentBytes(content json.RawMessage) int {
	var text string
	if json.Unmarshal(content, &text) == nil {
		return len(text)
	}
	var parts []string
	if json.Unmarshal(content, &parts) != nil {
		return 0
	}
	total := 0
	for _, part := range parts {
		total += len(part)
	}
	return total
}

func firstLineAfter(text string) string {
	_, rest, _ := strings.Cut(text, "\n")
	for candidate := range strings.SplitSeq(rest, "\n") {
		if strings.TrimSpace(candidate) != "" {
			return Truncate(candidate)
		}
	}
	return ""
}

func hookBlockAttributes(said string) map[string]any {
	attributes := map[string]any{"reason": firstLineAfter(said)}
	var changed []string
	for _, match := range changedPaths.FindAllStringSubmatch(said, -1) {
		changed = append(changed, strings.Fields(match[1])...)
	}
	if changed != nil {
		attributes["changed"] = changed
	}
	if match := claimLine.FindStringSubmatch(said); match != nil {
		attributes["claimLine"] = Truncate(match[1])
	}
	return attributes
}

func launchEvents(parsed line, blocks []block) []dto.TranscriptEvent {
	var result launchResult
	if len(parsed.ToolUseResult) == 0 || json.Unmarshal(parsed.ToolUseResult, &result) != nil {
		return nil
	}
	launches := result.Launches
	if result.AgentID != "" {
		for _, block := range blocks {
			if block.Type == "tool_result" && block.ToolUseID != "" {
				launches = append(launches, claudeLaunch{AgentID: result.AgentID, Model: result.ResolvedModel, ToolUseID: block.ToolUseID})
				break
			}
		}
	}
	var events []dto.TranscriptEvent
	for _, launch := range launches {
		if launch.ToolUseID == "" || launch.AgentID == "" {
			continue
		}
		attributes := map[string]any{"agentId": launch.AgentID, "toolUseId": launch.ToolUseID}
		if launch.Model != "" {
			attributes["resolvedModel"] = launch.Model
		}
		if launch.Effort != "" {
			attributes["resolvedEffort"] = launch.Effort
		}
		if launch.TaskIndex != nil {
			attributes["taskIndex"] = *launch.TaskIndex
		}
		events = append(events, dto.TranscriptEvent{Attributes: attributes, Kind: EventLaunch, SessionID: parsed.SessionID, Timestamp: parsed.Timestamp, UUID: parsed.UUID})
	}
	return events
}

func lineEvents(parsed line, text string, blocks []block) []dto.TranscriptEvent {
	base := dto.TranscriptEvent{Entrypoint: parsed.Entrypoint, SessionID: parsed.SessionID, Timestamp: parsed.Timestamp, UUID: parsed.UUID, WorkingDirectory: parsed.WorkingDirectory}
	event := func(kind string, name string, attributes map[string]any) dto.TranscriptEvent {
		base.Attributes, base.Kind, base.Name = attributes, kind, name
		return base
	}
	if parsed.IsCompactSummary {
		return []dto.TranscriptEvent{event(EventCompaction, "", nil)}
	}
	var events []dto.TranscriptEvent
	if parsed.Type == "user" {
		for _, said := range userTexts(text, blocks) {
			if match := hookFeedback.FindStringSubmatch(said); match != nil {
				events = append(events, event(EventHookBlock, match[1], hookBlockAttributes(said)))
			}
			if match := commandName.FindStringSubmatch(said); match != nil {
				events = append(events, event(EventCommand, match[1], nil))
			}
		}
		for _, block := range blocks {
			if block.Type == "tool_result" && block.IsError {
				events = append(events, event(EventToolError, "", toolErrorAttributes(parsed, block)))
			}
		}
		return append(events, launchEvents(parsed, blocks)...)
	}
	if tokens, ok := tokenEvent(parsed, base); ok {
		events = append(events, tokens)
	}
	for _, block := range blocks {
		// The only filter keeping subagent prose out of replies; older transcripts hold it in the parent's file too.
		if block.Type == "text" && !parsed.IsSidechain && strings.TrimSpace(block.Text) != "" {
			events = append(events, event(EventReply, "", map[string]any{"characters": utf8.RuneCountInString(block.Text)}))
		}
		if block.Type != "tool_use" {
			continue
		}
		switch block.Name {
		case "Skill":
			if skill, _ := block.Input["skill"].(string); skill != "" {
				events = append(events, event(EventSkill, skill, skillAttributes(block.Input)))
			}
		case "Agent", "Task":
			events = append(events, event(EventAgent, agentType(block.Input), agentAttributes(block.ID, parsed.Message.ID, block.Input)))
		}
	}
	return events
}

func resultText(content json.RawMessage) string {
	var text string
	if json.Unmarshal(content, &text) == nil {
		return text
	}
	var parts []block
	if json.Unmarshal(content, &parts) != nil {
		return ""
	}
	var texts []string
	for _, part := range parts {
		if part.Type == "text" {
			texts = append(texts, part.Text)
		}
	}
	return strings.Join(texts, "\n")
}

func skillAttributes(input map[string]any) map[string]any {
	args, _ := input["args"].(string)
	if strings.TrimSpace(args) == "" {
		return nil
	}
	return map[string]any{"args": truncateTo(args, argsLimit)}
}

// A response is written one line per content block, each with its usage, so the message id keys it.
func tokenEvent(parsed line, base dto.TranscriptEvent) (dto.TranscriptEvent, bool) {
	message := parsed.Message
	if message.ID == "" || message.Usage == nil {
		return dto.TranscriptEvent{}, false
	}
	counts := message.Usage
	if counts.CacheCreationInputTokens+counts.CacheReadInputTokens+counts.InputTokens+counts.OutputTokens == 0 {
		return dto.TranscriptEvent{}, false
	}
	base.Attributes = map[string]any{
		"cacheRead":  counts.CacheReadInputTokens,
		"cacheWrite": counts.CacheCreationInputTokens,
		"input":      counts.InputTokens,
		"output":     counts.OutputTokens,
	}
	if parsed.Effort != "" {
		base.Attributes["effort"] = parsed.Effort
	}
	base.Key = "message:" + message.ID
	base.Kind = EventTokens
	base.Name = message.Model
	return base, true
}

// A chain's failing command usually reports last, hence errorTail.
func toolErrorAttributes(parsed line, result block) map[string]any {
	// Before either cut: a cut token no longer matches a pattern.
	text := redact.Redact(resultText(result.Content))
	attributes := map[string]any{"error": Truncate(text)}
	runes := []rune(strings.Join(strings.Fields(text), " "))
	switch rest := runes[min(inputLimit, len(runes)):]; {
	case len(rest) > inputLimit:
		attributes["errorTail"] = "…" + string(rest[len(rest)-inputLimit:])
	case len(rest) > 0:
		attributes["errorTail"] = string(rest)
	}
	if parsed.SourceToolAssistantUUID != "" {
		attributes["callLine"] = parsed.SourceToolAssistantUUID
	}
	return attributes
}

func userTexts(text string, blocks []block) []string {
	if blocks == nil {
		return []string{text}
	}
	var texts []string
	for _, block := range blocks {
		if block.Type == "text" {
			texts = append(texts, block.Text)
		}
	}
	return texts
}
