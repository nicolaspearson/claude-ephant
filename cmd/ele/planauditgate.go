package main

import (
	"context"
	"fmt"
	"io"
	"regexp"
	"slices"
	"time"

	"github.com/nicolaspearson/claude-ephant/internal/transcript"
)

const (
	// Facts, not orders: a refusal worded as a command can read as a prompt injection.
	auditGateReason = "ele plan audit-gate: the review loop's previous pass of plan reviewers has no ele:plan-audit Skill call after it whose args start drafts and carry settled. The loop's Audit step runs the ele:plan-audit skill as drafts <path>... settled <base>/settled.md over the revised drafts before a pass's reviewers launch. Claude Code writes the transcript asynchronously, so a call made moments ago may not be read yet: launching again then passes."
	// Under the hook entry's 5 s timeout, which would kill a slower scan and let the launch go ahead anyway.
	auditGateBudget = 3 * time.Second
)

var (
	auditArgs  = regexp.MustCompile(`^drafts\s.*\bsettled\s+\S`)
	auditNames = []string{"ele:plan-audit", "plan-audit"}
	// Not bare plan or spec: Claude Code's own /plan is one.
	loopOpeners = []string{"ele:plan", "ele:spec"}
)

type reviewerLaunch struct {
	message   string
	position  int
	toolUseID string
}

func planAuditGate(_ context.Context, args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("plan audit-gate", stderr)
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	var hook struct {
		ToolInput *struct {
			Prompt       string `json:"prompt"`
			SubagentType string `json:"subagent_type"`
		} `json:"tool_input"`
		ToolUseID      string `json:"tool_use_id"`
		TranscriptPath string `json:"transcript_path"`
	}
	if !readHookInput(stdin, &hook) || hook.ToolInput == nil || hook.TranscriptPath == "" {
		fmt.Fprintln(stderr, "ele: plan audit-gate reads a PreToolUse hook's JSON on stdin, with tool_input and transcript_path")
		return 1
	}
	if !planReviewer(hook.ToolInput.SubagentType, transcript.Reviewers(hook.ToolInput.Prompt)) {
		return 0
	}
	unaudited, err := unauditedPass(hook.TranscriptPath, hook.ToolUseID, time.Now().Add(auditGateBudget))
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	if !unaudited {
		return 0
	}
	if err = encodeHook(stdout, toolOutput{HookSpecificOutput: toolDecision{HookEventName: "PreToolUse", PermissionDecision: "deny", PermissionDecisionReason: auditGateReason}}); err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	return 0
}

// From pass 2 plan-audit's own subagents name reviewers/plan.md too, so the file alone does not make a reviewer.
func planReviewer(subagentType string, reviewers []string) bool {
	return subagentType == "ele:plan-reviewer" && slices.Contains(reviewers, "plan")
}

// A launch with no result naming its subagent, refused or not yet run, is no pass; the current launch's own message is its pass.
func unauditedPass(path string, current string, deadline time.Time) (bool, error) {
	file, format, err := openTranscript(path)
	if err != nil {
		return false, err
	}
	defer file.Close()
	var audits []int
	var launches []reviewerLaunch
	currentMessage := ""
	position := 0
	started := map[string]bool{}
	_, behind, err := consumeLines(file, 0, deadline, func(line []byte) {
		_, events, parseErr := transcript.Parse(format.Line(line))
		if parseErr != nil {
			return
		}
		for _, event := range events {
			position++
			toolUseID, _ := event.Attributes["toolUseId"].(string)
			switch {
			case (event.Kind == transcript.EventCommand || event.Kind == transcript.EventSkill) && slices.Contains(loopOpeners, event.Name):
				audits, launches = nil, nil
			case event.Kind == transcript.EventSkill && slices.Contains(auditNames, event.Name):
				if args, _ := event.Attributes["args"].(string); auditArgs.MatchString(args) {
					audits = append(audits, position)
				}
			case event.Kind == transcript.EventLaunch:
				started[toolUseID] = true
			case event.Kind == transcript.EventAgent:
				reviewers, _ := event.Attributes["reviewers"].([]string)
				if !planReviewer(event.Name, reviewers) {
					continue
				}
				message, _ := event.Attributes["messageId"].(string)
				if toolUseID != "" && toolUseID == current {
					currentMessage = message
					continue
				}
				launches = append(launches, reviewerLaunch{message: message, position: position, toolUseID: toolUseID})
			}
		}
	})
	if err != nil {
		return false, err
	}
	if behind {
		return false, nil
	}
	previous := -1
	for _, launch := range launches {
		if started[launch.toolUseID] && (currentMessage == "" || launch.message != currentMessage) {
			previous = launch.position
		}
	}
	if previous < 0 {
		return false, nil
	}
	return !slices.ContainsFunc(audits, func(audit int) bool { return audit > previous }), nil
}
