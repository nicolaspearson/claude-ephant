package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const runHookGate = `[ -z "$ELE_RUN" ] || `

type hookCommand struct {
	Command   string `json:"command"`
	OnFailure string `json:"onFailure"`
}

type hookGroup struct {
	Hooks   []hookCommand `json:"hooks"`
	Matcher string        `json:"matcher"`
}

func TestFailClosedHooksBlockOnTimeout(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "..", "plugin", "hooks", "hooks.json"))
	require.NoError(t, err)

	commands, failOpen := failClosedHooks(t, content)
	require.Equal(t, []string{
		runHookGate + "ELE_HARNESS=claude ele run hook bash || exit 2",
		runHookGate + "ELE_HARNESS=claude ele run hook edit || exit 2",
		runHookGate + "ELE_HARNESS=claude ele run hook question || exit 2",
	}, commands)
	require.Empty(t, failOpen, "a timed-out hook with onFailure continue lets its call run")

	_, failOpen = failClosedHooks(t, []byte(`{"hooks": {"PreToolUse": [{"hooks": [
		{"command": "ele run hook bash || exit 2"},
		{"command": "ele run hook edit || exit 2", "onFailure": "block"},
		{"command": "ele subagent-model || exit 1"}
	]}]}}`))
	require.Equal(t, []string{"ele run hook bash || exit 2"}, failOpen)
}

func TestRunHookEntriesAreGatedOnELERUN(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "..", "plugin", "hooks", "hooks.json"))
	require.NoError(t, err)

	entries, ungated := runHookEntries(t, content)
	require.Empty(t, ungated, "outside a run tab, where ELE_RUN is unset, a run hook starts no ele")
	require.Equal(t, map[string]string{
		"Notification permission_prompt":               runHookGate + "ELE_HARNESS=claude ele run hook permission || exit 1",
		"PreToolUse AskUserQuestion":                   runHookGate + "ELE_HARNESS=claude ele run hook question || exit 2",
		"PreToolUse Bash":                              runHookGate + "ELE_HARNESS=claude ele run hook bash || exit 2",
		"PreToolUse Edit|MultiEdit|NotebookEdit|Write": runHookGate + "ELE_HARNESS=claude ele run hook edit || exit 2",
		"SessionEnd ":                                  runHookGate + "ELE_HARNESS=claude ele run hook end || exit 1",
		"SessionStart clear|compact|startup":           runHookGate + "ELE_HARNESS=claude ele run hook start || exit 1",
		"Stop ":                                        runHookGate + "ELE_HARNESS=claude ele run hook stop || exit 1",
		"UserPromptSubmit ":                            runHookGate + "ELE_HARNESS=claude ele run hook prompt || exit 1",
	}, entries)
	for entry, command := range entries {
		event, _, _ := strings.Cut(entry, " ")
		name := strings.Fields(strings.TrimPrefix(command, runHookGate))[4]
		require.Equal(t, event, runHooks[name].event, "ele run hook %s reads the event its entry is under", name)
	}

	_, ungated = runHookEntries(t, []byte(`{"hooks": {"Stop": [{"hooks": [
		{"command": "[ -z \"$ELE_RUN\" ] || ELE_HARNESS=claude ele run hook stop || exit 1"},
		{"command": "ELE_HARNESS=claude ele run hook stop || exit 1"},
		{"command": "[ -n \"$ELE_RUN\" ] || ele run hook stop"},
		{"command": "ELE_HARNESS=claude ele stop-check || exit 1"}
	]}]}}`))
	require.Equal(t, []string{"ELE_HARNESS=claude ele run hook stop || exit 1", `[ -n "$ELE_RUN" ] || ele run hook stop`}, ungated)
}

func failClosedHooks(t *testing.T, content []byte) ([]string, []string) {
	t.Helper()
	var commands, failOpen []string
	for _, groups := range hookGroups(t, content) {
		for _, group := range groups {
			for _, hook := range group.Hooks {
				if !strings.HasSuffix(hook.Command, "|| exit 2") {
					continue
				}
				commands = append(commands, hook.Command)
				if hook.OnFailure != "block" {
					failOpen = append(failOpen, hook.Command)
				}
			}
		}
	}
	slices.Sort(commands)
	slices.Sort(failOpen)
	return commands, failOpen
}

func hookGroups(t *testing.T, content []byte) map[string][]hookGroup {
	t.Helper()
	var file struct {
		Hooks map[string][]hookGroup `json:"hooks"`
	}
	require.NoError(t, json.Unmarshal(content, &file))
	return file.Hooks
}

func runHookEntries(t *testing.T, content []byte) (map[string]string, []string) {
	t.Helper()
	entries := map[string]string{}
	var ungated []string
	for event, groups := range hookGroups(t, content) {
		for _, group := range groups {
			for _, hook := range group.Hooks {
				if !strings.Contains(hook.Command, "ele run") {
					continue
				}
				entries[event+" "+group.Matcher] = hook.Command
				if !strings.HasPrefix(hook.Command, runHookGate) {
					ungated = append(ungated, hook.Command)
				}
			}
		}
	}
	return entries, ungated
}
