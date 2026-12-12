package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const runHookGate = `[ -z "$ELE_RUN" ] || `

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

func runHookEntries(t *testing.T, content []byte) (map[string]string, []string) {
	t.Helper()
	var file struct {
		Hooks map[string][]struct {
			Hooks []struct {
				Command string `json:"command"`
			} `json:"hooks"`
			Matcher string `json:"matcher"`
		} `json:"hooks"`
	}
	require.NoError(t, json.Unmarshal(content, &file))
	entries := map[string]string{}
	var ungated []string
	for event, groups := range file.Hooks {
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
