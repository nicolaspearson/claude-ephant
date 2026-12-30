package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/nicolaspearson/claude-ephant/internal/datadir"
	ledger "github.com/nicolaspearson/claude-ephant/internal/run"
	"github.com/nicolaspearson/claude-ephant/internal/transcript"
)

const (
	// As of 2026-12-11 (Claude Code 2.1.332), a Notification's notification_type at a permission dialog.
	permissionPrompt = "permission_prompt"
	recommendedMark  = "(Recommended)"
	successorSteps   = 20
)

// A guard judges a tool call of any session in the tab, a nested one too, and of a tab that is no longer live.
var runHooks = map[string]struct {
	event string
	guard bool
	run   func(hook tabHook, stdout io.Writer) error
}{
	"bash":               {event: "PreToolUse", guard: true, run: bashHook},
	"edit":               {event: "PreToolUse", guard: true, run: editHook},
	"end":                {event: "SessionEnd", run: endHook},
	"permission":         {event: "Notification", run: permissionHook},
	"permission-request": {event: "PermissionRequest", run: permissionRequestHook},
	"prompt":             {event: "UserPromptSubmit", run: promptHook},
	"question":           {event: "PreToolUse", run: questionHook},
	"start":              {event: "SessionStart", run: startHook},
	"stop":               {event: "Stop", run: stopHook},
}

var successorStep = 100 * time.Millisecond

type hookToolInput struct {
	Command      string `json:"command"`
	FilePath     string `json:"file_path"`
	NotebookPath string `json:"notebook_path"`
	Questions    []struct {
		Header      string          `json:"header"`
		MultiSelect bool            `json:"multiSelect"`
		Options     []ledger.Option `json:"options"`
		Question    string          `json:"question"`
	} `json:"questions"`
}

type runHookInput struct {
	hookInput
	Directory        string `json:"cwd"`
	Message          string `json:"message"`
	NotificationType string `json:"notification_type"`
	Reason           string `json:"reason"`
	Source           string `json:"source"`
	// ToolInput is decoded by each hook that reads it: the PermissionRequest hook gets every tool's input, an MCP tool's
	// included, whose command or path can be of any type.
	ToolInput json.RawMessage `json:"tool_input"`
	ToolName  string          `json:"tool_name"`
}

type tabHook struct {
	resolvedRun
	input runHookInput
	tab   ledger.Tab
}

type toolDecision struct {
	HookEventName            string `json:"hookEventName"`
	PermissionDecision       string `json:"permissionDecision"`
	PermissionDecisionReason string `json:"permissionDecisionReason"`
}

type toolOutput struct {
	HookSpecificOutput toolDecision `json:"hookSpecificOutput"`
}

func runHook(args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) int {
	if len(args) == 0 || runHooks[args[0]].run == nil {
		return misuse("run hook", args, stdout, stderr)
	}
	name, guard := args[0], runHooks[args[0]].guard
	flags := newFlagSet("run hook "+name, stderr)
	if err := flags.Parse(args[1:]); err != nil || flags.NArg() > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	if isTerminal(stdin) {
		fmt.Fprintf(stderr, "ele: run hook %s reads a %s hook's JSON on stdin\n", name, runHooks[name].event)
		return 1
	}
	tab := os.Getenv(runTabVariable)
	if os.Getenv(runVariable) == "" || tab == "" {
		return 0
	}
	fail := func(err error) int {
		fmt.Fprintf(stderr, "ele: run hook %s: %v\n", name, err)
		return 1
	}
	var hook tabHook
	if !readHookInput(stdin, &hook.input) {
		return fail(errors.New("the hook's input is not JSON"))
	}
	// An input naming no session would pass for the session of a tab not yet bound.
	if hook.input.SessionID == "" && !guard {
		return 0
	}
	dataDirectory, err := datadir.Path()
	if err != nil {
		return fail(err)
	}
	if hook.resolvedRun, err = resolveRun(dataDirectory, ""); errors.Is(err, errNoRun) {
		return 0
	}
	if err != nil {
		return fail(err)
	}
	found := hook.state.Tab(tab)
	// ele run spawn records a tab once Rex has opened it, which the session's SessionStart can beat.
	for step := 0; name == "start" && found == nil && step < successorSteps; step++ {
		time.Sleep(successorStep)
		events, readErr := ledger.Read(hook.directory)
		if readErr != nil {
			return fail(readErr)
		}
		hook.state = ledger.Fold(events)
		found = hook.state.Tab(tab)
	}
	if found == nil || !guard && !found.Live() {
		return 0
	}
	hook.tab = *found
	if err = ledger.Touch(hook.directory, tab); err != nil {
		return fail(err)
	}
	// A nested claude -p inherits the tab's variables under its own session id.
	if !guard && name != "start" && hook.input.SessionID != hook.tab.Session {
		return 0
	}
	if err = runHooks[name].run(hook, stdout); err != nil {
		return fail(err)
	}
	return 0
}

func bashHook(hook tabHook, stdout io.Writer) error {
	tool, err := hook.input.tool()
	if err != nil {
		return err
	}
	decision, reason := guardVerdict(tool.Command, hook.rules())
	return guardOutput(stdout, decision, reason)
}

func editHook(hook tabHook, stdout io.Writer) error {
	tool, err := hook.input.tool()
	if err != nil {
		return err
	}
	if rules := hook.rules(); rules.readOnly && rules.holds(cmp.Or(tool.FilePath, tool.NotebookPath)) {
		return guardOutput(stdout, guardDeny, guardReadOnly)
	}
	return nil
}

func encodeHook(stdout io.Writer, output any) error {
	encoder := json.NewEncoder(stdout)
	encoder.SetEscapeHTML(false)
	return encoder.Encode(output)
}

func endHook(hook tabHook, _ io.Writer) error {
	if hook.input.Reason == "clear" {
		return ledger.Append(hook.directory, ledger.Event{Kind: ledger.EventCleared, Tab: hook.tab.ID})
	}
	return ledger.Append(hook.directory, ledger.Event{Kind: ledger.EventGone, Reason: hook.input.Reason, Tab: hook.tab.ID})
}

// An empty decision prints nothing, which leaves the call to the user's own permission rules.
func guardOutput(stdout io.Writer, decision string, reason string) error {
	if decision == "" {
		return nil
	}
	return encodeHook(stdout, toolOutput{HookSpecificOutput: toolDecision{HookEventName: "PreToolUse", PermissionDecision: decision, PermissionDecisionReason: "ele run: " + reason}})
}

// Claude Code sends stop_hook_active as a boolean; the string "true" reads as true too.
func hookActive(raw json.RawMessage) bool {
	return string(raw) == "true" || string(raw) == `"true"`
}

// An ended run has no live tab: abort marks each gone, and done refuses one live.
func liveTab(state ledger.State, id string) *ledger.Tab {
	if tab := state.Tab(id); tab != nil && tab.Live() {
		return tab
	}
	return nil
}

// The Notification names no tool, so the call the dialog asks about is the one the PermissionRequest hook recorded.
func permissionHook(hook tabHook, _ io.Writer) error {
	if hook.input.NotificationType != permissionPrompt {
		return nil
	}
	return ledger.Append(hook.directory, ledger.Event{Kind: ledger.EventPermission, Tab: hook.tab.ID, Text: cmp.Or(hook.tab.Asks, oneLine(hook.input.Message))})
}

// The wake waits for the Notification, as of 2026-12-11 (Claude Code 2.1.332) 6 s after the dialog opens: a dialog the
// user answers first wakes nobody. The line is redacted and cut as it is stored, since a command can carry a token.
func permissionRequestHook(hook tabHook, _ io.Writer) error {
	if hook.input.ToolName == "" {
		return nil
	}
	var input map[string]any
	if len(hook.input.ToolInput) > 0 {
		if err := json.Unmarshal(hook.input.ToolInput, &input); err != nil {
			return fmt.Errorf("the hook's tool_input is not an object: %w", err)
		}
	}
	return ledger.Append(hook.directory, ledger.Event{Kind: ledger.EventPermissionRequest, Tab: hook.tab.ID, Text: transcript.ToolLine(hook.input.ToolName, input)})
}

// The answers are printed before they are marked delivered: a hook that fails after printing has its output dropped, so
// an answer marked first could be lost, and one marked late is only given again.
func promptHook(hook tabHook, stdout io.Writer) error {
	if err := ledger.Append(hook.directory, ledger.Event{Kind: ledger.EventPrompt, Tab: hook.tab.ID}); err != nil {
		return err
	}
	var delivered []string
	context := fmt.Sprintf("From the coordinator of run %s:", hook.id)
	for _, question := range hook.state.Questions {
		if question.Tab != hook.tab.ID || question.Open() || question.Delivered {
			continue
		}
		context += fmt.Sprintf("\n- %s %q: %s (answered by %s)", question.ID, question.Text, question.Answer, question.By)
		delivered = append(delivered, question.ID)
	}
	if hook.tab.Writes {
		// A finding against a plan in this checkout is this tab's to apply, as the one session that writes here.
		judged := map[string]bool{}
		for at := len(hook.state.Verdicts) - 1; at >= 0; at-- {
			ref := hook.state.Verdicts[at].Plan
			if judged[ref] {
				continue
			}
			judged[ref] = true
			owed, is := due(hook.state, ref)
			if !is || owed.Verdict == nil || owed.Verdict.ID == "" || owed.Verdict.Delivered || owed.Verdict.Checkout != hook.tab.Checkout {
				continue
			}
			context += fmt.Sprintf("\n- %s: %s is misaligned after %s: %s (found by %s)", owed.Verdict.ID, ref, short(cmp.Or(owed.Verdict.Commit, owed.Commit)), owed.Verdict.Text, owed.Verdict.Tab)
			delivered = append(delivered, owed.Verdict.ID)
		}
	}
	if len(delivered) == 0 {
		return nil
	}
	var output struct {
		HookSpecificOutput struct {
			AdditionalContext string `json:"additionalContext"`
			HookEventName     string `json:"hookEventName"`
		} `json:"hookSpecificOutput"`
	}
	output.HookSpecificOutput.AdditionalContext = context
	output.HookSpecificOutput.HookEventName = "UserPromptSubmit"
	if err := encodeHook(stdout, output); err != nil {
		return err
	}
	for _, id := range delivered {
		if err := ledger.Append(hook.directory, ledger.Event{ID: id, Kind: ledger.EventDelivered, Tab: hook.tab.ID}); err != nil {
			return err
		}
	}
	return nil
}

func questionHook(hook tabHook, stdout io.Writer) error {
	tool, err := hook.input.tool()
	if err != nil {
		return err
	}
	if len(tool.Questions) == 0 {
		return errors.New("the hook's input names no question")
	}
	// ele run commit finds the commit question by this opening; one worded otherwise would leave the user's yes unread.
	opening := commitQuestion + hook.tab.Item + ":"
	for _, asked := range tool.Questions {
		if text := oneLine(asked.Question); strings.HasPrefix(text, commitQuestion) && !strings.HasPrefix(text, opening) {
			return guardOutput(stdout, guardDeny, fmt.Sprintf("a commit question opens %q, with the item's name alone, as ele run commit reads it; ask it again opening that way, or open a question that is not this item's commit question with a word other than Commit. Nothing was recorded.", opening))
		}
	}
	locked, unlock, err := lockRun(hook.resolvedRun)
	if err != nil {
		return err
	}
	defer unlock()
	var ids []string
	for _, asked := range tool.Questions {
		text := oneLine(asked.Question)
		// Asked again while still unanswered, as a tab told to stop and ask may, it is the question already recorded.
		if at := slices.IndexFunc(locked.state.Questions, func(question ledger.Question) bool {
			return question.Tab == hook.tab.ID && question.Open() && question.Text == text
		}); at >= 0 {
			ids = append(ids, locked.state.Questions[at].ID)
			continue
		}
		id := fmt.Sprintf("q%d", len(locked.state.Questions)+1)
		ids = append(ids, id)
		event := ledger.Event{Header: asked.Header, ID: id, Kind: ledger.EventQuestion, MultiSelect: asked.MultiSelect, Options: asked.Options, Tab: hook.tab.ID, Text: text}
		if len(asked.Options) > 0 && strings.HasSuffix(asked.Options[0].Label, recommendedMark) {
			event.Recommended = asked.Options[0].Label
		}
		if err = ledger.Append(hook.directory, event); err != nil {
			return err
		}
		locked.state.Questions = append(locked.state.Questions, ledger.Question{ID: id, Tab: hook.tab.ID, Text: text})
	}
	return encodeHook(stdout, toolOutput{HookSpecificOutput: toolDecision{
		HookEventName:            "PreToolUse",
		PermissionDecision:       "deny",
		PermissionDecisionReason: fmt.Sprintf("ele run: sent to the coordinator as %s; the coordinator asks the user, and no dialog opens in a run tab. Do not ask again: end your turn, and the answer arrives as your next prompt.", strings.Join(ids, ", ")),
	}})
}

// startHook binds the tab's first session, and after /clear the cleared session's successor. Every other start is
// left alone: a nested session's, a compaction's, and a second startup in a tab already bound.
func startHook(hook tabHook, _ io.Writer) error {
	tab := &hook.tab
	// SessionEnd's cleared may land after the successor's SessionStart fires.
	for step := 0; hook.input.Source == "clear" && tab.State != ledger.TabCleared && step < successorSteps; step++ {
		time.Sleep(successorStep)
		events, err := ledger.Read(hook.directory)
		if err != nil {
			return err
		}
		if tab = liveTab(ledger.Fold(events), tab.ID); tab == nil {
			return nil
		}
	}
	if tab.State == ledger.TabSpawned && hook.input.Source == "startup" || tab.State == ledger.TabCleared && hook.input.Source == "clear" {
		return ledger.Append(hook.directory, ledger.Event{Kind: ledger.EventBind, Session: hook.input.SessionID, Tab: tab.ID, Transcript: hook.input.TranscriptPath})
	}
	return nil
}

func stopHook(hook tabHook, stdout io.Writer) error {
	owes := hook.tab.Report == nil
	ask := fmt.Sprintf("ele run: %s has neither a report nor an open question. Run ele run report with what was done, the decisions taken and any keep lines, or ask what holds you; then stop.", hook.tab.Item)
	// A read-only tab reports nothing: what it owes is a verdict on each plan it was opened for.
	if !hook.tab.Writes {
		unjudged := strings.Join(hook.tab.Unjudged(), ", ")
		owes = unjudged != ""
		ask = fmt.Sprintf("ele run: %s has no verdict on %s and no open question. For each plan named, run ele run aligned <plan> holds, or ele run aligned <plan> misaligned -- <finding>; then stop.", hook.tab.ID, unjudged)
	}
	if hookActive(hook.input.StopHookActive) || hook.tab.Refused || !owes || hook.state.Awaiting(hook.tab.ID) || waitsOnItsOwn(hook.input.TranscriptPath) {
		return ledger.Append(hook.directory, ledger.Event{Kind: ledger.EventStop, Tab: hook.tab.ID, Transcript: hook.input.TranscriptPath})
	}
	if err := ledger.Append(hook.directory, ledger.Event{Kind: ledger.EventRefused, Tab: hook.tab.ID}); err != nil {
		return err
	}
	return encodeHook(stdout, stopOutput{HookSpecificOutput: continueWith(ask)})
}

func unmarked(label string) string {
	return strings.TrimSpace(strings.TrimSuffix(label, recommendedMark))
}

func (hook tabHook) rules() guardRules {
	return guardRules{checkout: hook.tab.Checkout, deny: hook.tab.Deny, directory: hook.input.Directory, readOnly: !hook.tab.Writes}
}

func (input runHookInput) tool() (hookToolInput, error) {
	var tool hookToolInput
	if len(input.ToolInput) == 0 {
		return tool, nil
	}
	if err := json.Unmarshal(input.ToolInput, &tool); err != nil {
		return tool, fmt.Errorf("the hook's tool_input is not the shape its tool takes: %w", err)
	}
	return tool, nil
}

// A tab with a launch of its own still out is not refused yet: an agent's hand-back starts its next turn.
func waitsOnItsOwn(path string) bool {
	raw, err := os.ReadFile(path)
	return err == nil && len(transcript.PendingBackground(raw)) > 0
}
