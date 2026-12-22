package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nicolaspearson/claude-ephant/internal/config"
)

func TestEveryAgentFileMapsToAModelOptionAndBack(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "plugin", "agents", "*.md"))
	require.NoError(t, err)
	require.NotEmpty(t, files)

	mapped := map[string]bool{}
	for _, file := range files {
		name, known := modelOption("ele:" + strings.TrimSuffix(filepath.Base(file), ".md"))
		require.True(t, known, "%s has no option %s in internal/config Options", file, name)
		mapped[name] = true
	}
	for _, option := range config.Options {
		if strings.HasPrefix(option.Name, "model_") {
			require.True(t, mapped[option.Name], "option %s maps to no file under plugin/agents", option.Name)
		}
	}
}

func TestEveryAgentFileNamesItsEffort(t *testing.T) {
	efforts := map[string]string{
		"architect":           "high",
		"checkpoint-reviewer": "high",
		"explorer":            "medium",
		"plan-reviewer":       "high",
		"report-reviewer":     "medium",
		"researcher":          "medium",
		"review-reader":       "medium",
		"session-reviewer":    "high",
	}
	files, err := filepath.Glob(filepath.Join("..", "..", "plugin", "agents", "*.md"))
	require.NoError(t, err)
	require.Len(t, files, len(efforts))

	for _, file := range files {
		agent := strings.TrimSuffix(filepath.Base(file), ".md")
		want, known := efforts[agent]
		require.True(t, known, "%s has no effort in this test", file)
		content, err := os.ReadFile(file)
		require.NoError(t, err)
		body, opened := strings.CutPrefix(string(content), "---\n")
		frontMatter, _, closed := strings.Cut(body, "\n---\n")
		require.True(t, opened && closed, "%s has no front matter", file)
		var got []string
		for line := range strings.SplitSeq(frontMatter, "\n") {
			if value, found := strings.CutPrefix(line, "effort: "); found {
				got = append(got, value)
			}
		}
		require.Equal(t, []string{want}, got, "%s effort", file)
	}
}

func TestSubagentModelSetsTheProfilesModelWhereTheDecisionsSay(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("ELE_HOME", filepath.Join(home, "data"))
	hyve := filepath.Join(home, ".claude-hyve")
	require.NoError(t, os.MkdirAll(filepath.Join(hyve, "projects"), 0o700))
	require.NoError(t, os.MkdirAll(filepath.Join(home, ".claude", "projects"), 0o700))
	writeFile(t, filepath.Join(home, "data", "config.json"), `{"profiles": {"hyve": {"model_architect": "fable", "model_review_reader": "haiku"}}}`)

	tests := []struct {
		input   string
		name    string
		profile string
		want    string
	}{
		{input: `{"subagent_type": "ele:explorer"}`, name: "agent with no value set", profile: hyve},
		{input: `{"subagent_type": "other:architect"}`, name: "another plugin's agent", profile: hyve},
		{input: `{"subagent_type": "ele:architect", "model": "opus"}`, name: "architect naming a model", profile: hyve},
		{input: `{"subagent_type": "ele:architect", "model": null}`, name: "architect naming a null model", profile: hyve, want: `{"hookSpecificOutput":{"hookEventName":"PreToolUse","updatedInput":{"model":"fable","subagent_type":"ele:architect"}}}`},
		{input: `{"subagent_type": "ele:architect", "prompt": "<brief> & more"}`, name: "architect naming no model", profile: hyve, want: `{"hookSpecificOutput":{"hookEventName":"PreToolUse","updatedInput":{"model":"fable","prompt":"<brief> & more","subagent_type":"ele:architect"}}}`},
		{input: `{"subagent_type": "ele:architect"}`, name: "architect under another profile", profile: ""},
		{input: `{"subagent_type": "ele:unknown"}`, name: "ele agent with no option", profile: hyve},
		{input: `{"subagent_type": "general-purpose"}`, name: "general-purpose", profile: hyve},
		{input: `{"prompt": "x"}`, name: "no subagent type", profile: hyve},
		{input: `{"subagent_type": "ele:review-reader", "model": "sonnet"}`, name: "review reader naming a model", profile: hyve, want: `{"hookSpecificOutput":{"hookEventName":"PreToolUse","updatedInput":{"model":"haiku","subagent_type":"ele:review-reader"}}}`},
		{input: `{"subagent_type": "ele:review-reader", "model": null}`, name: "review reader naming a null model", profile: hyve},
		{input: `{"subagent_type": "ele:review-reader"}`, name: "review reader naming no model", profile: hyve},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("CLAUDE_CONFIG_DIR", test.profile)
			hook := `{"hook_event_name": "PreToolUse", "tool_input": ` + test.input + `, "tool_name": "Agent"}`
			var stdout, stderr bytes.Buffer
			code := subagentModel(context.Background(), nil, strings.NewReader(hook), &stdout, &stderr)
			require.Equal(t, 0, code, stderr.String())
			require.Empty(t, stderr.String())
			if test.want == "" {
				require.Empty(t, stdout.String())
				return
			}
			require.Equal(t, test.want+"\n", stdout.String())
		})
	}
}

func TestSubagentModelRefusesInputWithNoToolInput(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := subagentModel(context.Background(), nil, strings.NewReader(`{"tool_name": "Agent"}`), &stdout, &stderr)
	require.Equal(t, 1, code)
	require.Empty(t, stdout.String())
	require.Contains(t, stderr.String(), "subagent-model reads a PreToolUse hook's JSON on stdin, with tool_input")
}
