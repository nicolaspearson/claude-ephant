package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/nicolaspearson/claude-ephant/internal/config"
	"github.com/nicolaspearson/claude-ephant/internal/datadir"
)

const reviewReaderOption = "model_review_reader"

type launchUpdate struct {
	HookEventName string                     `json:"hookEventName"`
	UpdatedInput  map[string]json.RawMessage `json:"updatedInput"`
}

type launchOutput struct {
	HookSpecificOutput launchUpdate `json:"hookSpecificOutput"`
}

func modelOption(subagentType string) (string, bool) {
	agent, ok := strings.CutPrefix(subagentType, "ele:")
	if !ok {
		return "", false
	}
	name := "model_" + strings.ReplaceAll(agent, "-", "_")
	_, known := config.Lookup(name)
	return name, known
}

func subagentModel(_ context.Context, args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("subagent-model", stderr)
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	var hook struct {
		ToolInput map[string]json.RawMessage `json:"tool_input"`
	}
	if !readHookInput(stdin, &hook) || hook.ToolInput == nil {
		fmt.Fprintln(stderr, "ele: subagent-model reads a PreToolUse hook's JSON on stdin, with tool_input")
		return 1
	}
	var subagentType string
	if raw, ok := hook.ToolInput["subagent_type"]; !ok || json.Unmarshal(raw, &subagentType) != nil {
		return 0
	}
	name, ok := modelOption(subagentType)
	if !ok {
		return 0
	}
	raw, named := hook.ToolInput["model"]
	named = named && string(raw) != "null"
	// A model a session passes on purpose wins; review's Conventions and Spec reviewers always pass one, its Bugs reviewer none.
	if named != (name == reviewReaderOption) {
		return 0
	}
	dataDirectory, err := datadir.Path()
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	value, err := loadConfig(dataDirectory, io.Discard).Value(name, config.Scope{Profile: noteProfile()})
	alias, _ := value.Value.(string)
	if err != nil || alias == "" {
		return 0
	}
	encoded, err := json.Marshal(alias)
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	hook.ToolInput["model"] = encoded
	encoder := json.NewEncoder(stdout)
	encoder.SetEscapeHTML(false)
	if err = encoder.Encode(launchOutput{HookSpecificOutput: launchUpdate{HookEventName: "PreToolUse", UpdatedInput: hook.ToolInput}}); err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	return 0
}
