package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nicolaspearson/claude-ephant/internal/editcheck"
)

const (
	// Five times the slowest guard call seen, 11 s on 2026-12-13.
	guardFloorSeconds = 55
	runHookGate       = `[ -z "$ELE_RUN" ] || `
)

type hookCommand struct {
	Command   string `json:"command"`
	OnFailure string `json:"onFailure"`
	Timeout   int    `json:"timeout"`
}

type hookGroup struct {
	Hooks   []hookCommand `json:"hooks"`
	Matcher string        `json:"matcher"`
}

func TestEditCheckEntrySkipsARunTabNeverFailsAndOutlastsItsCall(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "..", "plugin", "hooks", "hooks.json"))
	require.NoError(t, err)

	groups := hookGroups(t, content)["PostToolBatch"]
	require.Len(t, groups, 1)
	require.Len(t, groups[0].Hooks, 1)
	hook := groups[0].Hooks[0]
	// As of 2026-12-16 (Claude Code 2.1.345) a PostToolBatch exit 2, which an ele without the command gives, ends the turn.
	require.Equal(t, `[ -n "$ELE_RUN" ] || ELE_HARNESS=claude ele edit-check 2>/dev/null || true`, hook.Command)
	require.Empty(t, hook.OnFailure)
	require.Greater(t, time.Duration(hook.Timeout)*time.Second, editcheck.CallLimit)
}

func TestFailClosedHooksBlockOnTimeout(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "..", "plugin", "hooks", "hooks.json"))
	require.NoError(t, err)

	commands, failOpen, blocking := failClosedHooks(t, content)
	require.Equal(t, []string{
		runHookGate + "ELE_HARNESS=claude ele run hook bash || exit 2",
		runHookGate + "ELE_HARNESS=claude ele run hook edit || exit 2",
		runHookGate + "ELE_HARNESS=claude ele run hook question || exit 2",
	}, commands)
	require.Empty(t, failOpen, "a timed-out hook with onFailure continue lets its call run")
	require.Empty(t, blocking, "a hook that only records must not refuse its call, or its permission request, on a fault")

	_, failOpen, blocking = failClosedHooks(t, []byte(`{"hooks": {"PreToolUse": [{"hooks": [
		{"command": "ele run hook bash || exit 2"},
		{"command": "ele run hook edit || exit 2", "onFailure": "block"},
		{"command": "ele run hook permission-request || exit 1", "onFailure": "block"},
		{"command": "ele subagent-model || exit 1"}
	]}]}}`))
	require.Equal(t, []string{"ele run hook bash || exit 2"}, failOpen)
	require.Equal(t, []string{"ele run hook permission-request || exit 1"}, blocking)
}

func TestGuardHooksOutlastTheSlowestRun(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "..", "plugin", "hooks", "hooks.json"))
	require.NoError(t, err)

	timeouts := guardTimeouts(t, content)
	require.Len(t, timeouts, 2, "the bash and edit guards")
	for command, timeout := range timeouts {
		require.GreaterOrEqual(t, timeout, guardFloorSeconds, command)
	}

	require.Equal(t, map[string]int{"ele run hook bash || exit 2": 5}, guardTimeouts(t, []byte(`{"hooks": {"PreToolUse": [{"hooks": [
		{"command": "ele run hook bash || exit 2", "timeout": 5},
		{"command": "ele run hook question || exit 2", "timeout": 10}
	]}]}}`)))
}

func TestRunHookEntriesAreGatedOnELERUN(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "..", "plugin", "hooks", "hooks.json"))
	require.NoError(t, err)

	entries, ungated := runHookEntries(t, content)
	require.Empty(t, ungated, "outside a run tab, where ELE_RUN is unset, a run hook starts no ele")
	require.Equal(t, map[string]string{
		"Notification permission_prompt":               runHookGate + "ELE_HARNESS=claude ele run hook permission || exit 1",
		"PermissionRequest ":                           runHookGate + "ELE_HARNESS=claude ele run hook permission-request || exit 1",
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

func failClosedHooks(t *testing.T, content []byte) (commands []string, failOpen []string, blocking []string) {
	t.Helper()
	for _, groups := range hookGroups(t, content) {
		for _, group := range groups {
			for _, hook := range group.Hooks {
				if !strings.HasSuffix(hook.Command, "|| exit 2") {
					if hook.OnFailure == "block" {
						blocking = append(blocking, hook.Command)
					}
					continue
				}
				commands = append(commands, hook.Command)
				if hook.OnFailure != "block" {
					failOpen = append(failOpen, hook.Command)
				}
			}
		}
	}
	slices.Sort(blocking)
	slices.Sort(commands)
	slices.Sort(failOpen)
	return commands, failOpen, blocking
}

func guardTimeouts(t *testing.T, content []byte) map[string]int {
	t.Helper()
	timeouts := map[string]int{}
	for _, groups := range hookGroups(t, content) {
		for _, group := range groups {
			for _, hook := range group.Hooks {
				if strings.Contains(hook.Command, "ele run hook bash") || strings.Contains(hook.Command, "ele run hook edit") {
					timeouts[hook.Command] = hook.Timeout
				}
			}
		}
	}
	return timeouts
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
