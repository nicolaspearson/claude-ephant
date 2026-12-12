package transcript

import (
	"bytes"
	"encoding/json"
	"regexp"
	"strings"
	"time"
)

var commandArguments = regexp.MustCompile(`(?s)<command-args>(.*?)</command-args>`)

// Prompt is a line that started a turn of the session.
type Prompt struct {
	At time.Time
	// Text is the prompt as typed, a slash command as its name, a space and its arguments.
	Text  string
	Typed bool
}

// Prompts reads a session's transcript for the lines that started its turns, oldest first. As of 2026-12-11, an
// interactive Claude Code 2.1.332 session writes a typed prompt as a user line with origin.kind "human", a plugin's
// slash command among them, its content the command's name and arguments in tags; a SendMessage relay has
// origin.kind "peer" and a background task's wake "task-notification", and each is a prompt that is not typed. A
// prompt sent with rex send is written exactly as a typed one, so Typed says only that no relay and no task wrote
// the line. As of 2026-12-12, same version: a prompt typed beside a pasted image has blocks for its content, whose
// text blocks are its text, and a headless claude -p prompt carries no origin, so a headless session has no typed
// prompt. A human line that is isMeta, a line with no origin, as a skill's body, a tool result's and a built-in
// command's are, and a subagent's, on a sidechain, start no turn of the session.
func Prompts(raw []byte) []Prompt {
	var prompts []Prompt
	for entry := range bytes.SplitSeq(raw, []byte("\n")) {
		if !bytes.Contains(entry, []byte(`"origin"`)) {
			continue
		}
		var parsed line
		if json.Unmarshal(entry, &parsed) != nil || parsed.Type != "user" || parsed.IsSidechain || parsed.Origin == nil || parsed.Message == nil {
			continue
		}
		typed := parsed.Origin.Kind == "human"
		if typed && parsed.IsMeta {
			continue
		}
		// Content is a string, or blocks whose text blocks are the prompt's text.
		var text string
		if json.Unmarshal(parsed.Message.Content, &text) != nil {
			var blocks []block
			_ = json.Unmarshal(parsed.Message.Content, &blocks)
			var said []string
			for _, block := range blocks {
				if block.Type == "text" {
					said = append(said, block.Text)
				}
			}
			text = strings.Join(said, "\n")
		}
		text = strings.TrimSpace(text)
		if name := commandName.FindStringSubmatch(text); typed && name != nil && strings.HasPrefix(text, "<command-") {
			arguments := commandArguments.FindStringSubmatch(text)
			text = "/" + name[1]
			if arguments != nil {
				text = strings.TrimSpace(text + " " + strings.TrimSpace(arguments[1]))
			}
		}
		at, _ := time.Parse(time.RFC3339, parsed.Timestamp)
		prompts = append(prompts, Prompt{At: at, Text: text, Typed: typed})
	}
	return prompts
}
