package main

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	auditGateBrief   = "Follow /p/skills/plan/reviewers/plan.md over /r/.documentation/plans/a.md"
	auditGateCurrent = "toolu_now"
	// plan-audit briefs its subagents with the plan reviewer file from pass 2.
	auditGateExplorerBrief = "Follow /p/reference/explorer.md, then /p/skills/plan-audit/SKILL.md; settled /tmp/x/settled.md, read by the rule in /p/skills/plan/reviewers/plan.md"
)

func TestPlanAuditGateFailsOnInputItCannotRead(t *testing.T) {
	for name, input := range map[string]string{
		"a missing transcript":   `{"tool_input":{"prompt":"` + auditGateBrief + `","subagent_type":"ele:plan-reviewer"},"transcript_path":"/nonexistent/session.jsonl"}`,
		"input that is not JSON": `not json`,
		"no tool input":          `{"transcript_path":"/tmp/session.jsonl"}`,
		"no transcript path":     `{"tool_input":{"prompt":"` + auditGateBrief + `"}}`,
	} {
		t.Run(name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			code := planAuditGate(context.Background(), nil, strings.NewReader(input), &stdout, &stderr)
			require.Equal(t, 1, code)
			require.Empty(t, stdout.String())
			require.Contains(t, stderr.String(), "ele: ")
		})
	}
}

func TestPlanAuditGateRefusesAPassWhoseAuditIsMissing(t *testing.T) {
	opening := `{"type":"user","message":{"content":"<command-name>/ele:plan</command-name>"}}`
	firstAudit := auditGateSkill("m1", "ele:plan-audit", "drafts /r/.documentation/plans/a.md")
	secondAudit := auditGateSkill("m3", "ele:plan-audit", "drafts /r/.documentation/plans/a.md settled /tmp/x/settled.md")
	afterFirstPass := func(lines ...string) []string {
		return append([]string{opening, firstAudit, auditGateLaunch("m2", "toolu_r1", auditGateBrief), auditGateStarted("toolu_r1")}, lines...)
	}
	for _, test := range []struct {
		agent  string
		brief  string
		lines  []string
		name   string
		refuse bool
	}{
		{
			brief: auditGateBrief,
			lines: afterFirstPass(auditGateSkill("m3", "ele:remember", "drafts /r/a.md settled /tmp/x/settled.md")),
			name:  "a later pass after another skill call is refused", refuse: true,
		},
		{
			brief: auditGateBrief,
			lines: afterFirstPass(secondAudit, auditGateLaunchOf("ele:explorer", "m3e", "toolu_e2", auditGateExplorerBrief), auditGateStarted("toolu_e2")),
			name:  "a later pass after the audit subagents passes",
		},
		{
			brief: auditGateBrief,
			lines: afterFirstPass(auditGateSkill("m3", "plan-audit", "drafts /r/a.md settled /tmp/x/settled.md")),
			name:  "a later pass audited by the bare skill name passes",
		},
		{
			brief: auditGateBrief,
			lines: afterFirstPass(auditGateSkill("m3", "ele:plan-audit", "settled /tmp/x/settled.md drafts /r/a.md")),
			name:  "a later pass audited with args not starting drafts is refused", refuse: true,
		},
		{
			brief: auditGateBrief,
			lines: afterFirstPass(secondAudit),
			name:  "a later pass audited with drafts and settled passes",
		},
		{
			brief: auditGateBrief,
			lines: afterFirstPass(auditGateSkill("m3", "ele:plan-audit", "drafts /r/.documentation/plans/a.md")),
			name:  "a later pass audited with no settled file is refused", refuse: true,
		},
		{
			brief: auditGateBrief,
			lines: afterFirstPass(),
			name:  "a later pass with no audit is refused", refuse: true,
		},
		{
			brief: "Follow /p/reference/explorer.md",
			lines: afterFirstPass(),
			name:  "a launch that is no plan reviewer passes",
		},
		{
			brief: auditGateBrief,
			lines: afterFirstPass(opening),
			name:  "a new ele:plan command starts a new loop",
		},
		{
			brief: auditGateBrief,
			lines: []string{opening, firstAudit, auditGateLaunch("m2", "toolu_r1", auditGateBrief), `{"type":"user","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_r1","is_error":true,"content":"PreToolUse:Agent hook error: refused"}]}}`},
			name:  "a refused launch is no earlier pass",
		},
		{
			brief: auditGateBrief,
			lines: afterFirstPass(auditGateLaunch("m2", auditGateCurrent, auditGateBrief)),
			name:  "a sibling launch in the current message passes",
		},
		{
			brief: "Follow /p/skills/spec/reviewers/spec.md over /r/.documentation/specs/s.md",
			lines: afterFirstPass(),
			name:  "a spec reviewer is never refused",
		},
		{
			brief: auditGateBrief,
			lines: afterFirstPass(secondAudit, auditGateLaunch("m4", "toolu_r2", auditGateBrief), auditGateStarted("toolu_r2")),
			name:  "a third pass with no audit after the second is refused", refuse: true,
		},
		{
			brief: auditGateBrief,
			lines: afterFirstPass(`{"type":"user","message":{"content":"keep the line rule"}}`),
			name:  "a typed answer does not end the loop", refuse: true,
		},
		{
			brief: auditGateBrief,
			lines: []string{opening, firstAudit, auditGateLaunch("m2", "toolu_e1", "Follow /p/reference/explorer.md"), auditGateStarted("toolu_e1")},
			name:  "an earlier launch that is no plan reviewer is no pass",
		},
		{
			brief: auditGateBrief,
			lines: afterFirstPass(auditGateSkill("m3", "ele:spec", "plans /r/.documentation/specs/s.md")),
			name:  "an ele:spec Skill call starts a new loop",
		},
		{
			agent: "ele:explorer",
			brief: auditGateExplorerBrief,
			lines: afterFirstPass(),
			name:  "another agent naming the plan reviewer file passes",
		},
		{
			brief: auditGateBrief,
			lines: []string{opening, firstAudit},
			name:  "the first pass passes",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			code, stdout, stderr := auditGateRun(t, cmp.Or(test.agent, "ele:plan-reviewer"), test.brief, test.lines...)
			require.Equal(t, 0, code, stderr)
			require.Empty(t, stderr)
			if !test.refuse {
				require.Empty(t, stdout)
				return
			}
			var output toolOutput
			decoder := json.NewDecoder(strings.NewReader(stdout))
			decoder.DisallowUnknownFields()
			require.NoError(t, decoder.Decode(&output), stdout)
			require.Equal(t, "PreToolUse", output.HookSpecificOutput.HookEventName)
			require.Equal(t, "deny", output.HookSpecificOutput.PermissionDecision)
			require.Contains(t, output.HookSpecificOutput.PermissionDecisionReason, "drafts <path>... settled <base>/settled.md")
		})
	}
}

func auditGateLaunch(message string, id string, brief string) string {
	return auditGateLaunchOf("ele:plan-reviewer", message, id, brief)
}

func auditGateLaunchOf(agent string, message string, id string, brief string) string {
	input, _ := json.Marshal(map[string]string{"description": "review", "prompt": brief, "subagent_type": agent})
	return fmt.Sprintf(`{"type":"assistant","message":{"id":%q,"content":[{"type":"tool_use","id":%q,"name":"Agent","input":%s}]}}`, message, id, input)
}

func auditGateRun(t *testing.T, agent string, brief string, lines ...string) (int, string, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "session.jsonl")
	writeFile(t, path, strings.Join(lines, "\n")+"\n")
	input, err := json.Marshal(map[string]any{
		"cwd":             t.TempDir(),
		"hook_event_name": "PreToolUse",
		"session_id":      "0123456789abcdef",
		"tool_input":      map[string]string{"description": "review", "prompt": brief, "subagent_type": agent},
		"tool_name":       "Agent",
		"tool_use_id":     auditGateCurrent,
		"transcript_path": path,
	})
	require.NoError(t, err)
	var stdout, stderr bytes.Buffer
	code := planAuditGate(context.Background(), nil, bytes.NewReader(input), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func auditGateSkill(message string, name string, args string) string {
	input, _ := json.Marshal(map[string]string{"args": args, "skill": name})
	return fmt.Sprintf(`{"type":"assistant","message":{"id":%q,"content":[{"type":"tool_use","id":"toolu_%s","name":"Skill","input":%s}]}}`, message, message, input)
}

func auditGateStarted(id string) string {
	return fmt.Sprintf(`{"type":"user","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":%q,"content":"Async agent launched successfully."}]},"toolUseResult":{"isAsync":true,"status":"async_launched","agentId":"a%s"}}`, id, id)
}
