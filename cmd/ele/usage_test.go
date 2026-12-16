package main

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRunUsageJoinsAnOmpTaskRenamedForARepeatedName(t *testing.T) {
	home := recallFixture(t)
	gateway := filepath.Join(home, "w", "corp", "gateway")
	const session = "01a2558b-377c-72e5-86d4-d4037dbab236"
	sessions := filepath.Join(home, ".omp", "agent", "sessions", "-gateway")
	parent := filepath.Join(sessions, "2026-12-08T12-05-16-796Z_"+session+".jsonl")
	header := func(id string, fork string) string {
		return `{"type":"title","v":1,"title":"","source":"auto","pad":"  "}` + "\n" + `{"type":"session","version":3,"id":"` + id + `","timestamp":"2026-12-08T12:05:16.796Z","cwd":"` + gateway + `"` + fork + "}\n"
	}
	message := func(id string, body string) string {
		return `{"type":"message","id":"` + id + `","parentId":null,"timestamp":"2026-12-08T12:06:00.000Z","message":` + body + "}\n"
	}
	reviewer := `{"agent":"checkpoint-reviewer","name":"BugsReviewer","task":"review"}`
	launch := func(id string, call string, tasks string) string {
		return message(id, `{"role":"assistant","model":"claude-opus-5-5","content":[{"type":"toolCall","id":"`+call+`","name":"task","arguments":{"tasks":[`+tasks+`]}}]}`)
	}
	result := func(id string, call string, names ...string) string {
		var progress []string
		for index, name := range names {
			progress = append(progress, `{"index":`+strconv.Itoa(index)+`,"id":"`+name+`","resolvedModel":"anthropic/claude-opus-5-5:high","resolvedThinkingLevel":"high"}`)
		}
		return `{"type":"custom","id":"` + id + `","parentId":null,"timestamp":"2026-12-08T12:07:00.000Z","customType":"job_result","data":{"toolCallId":"` + call + `","toolName":"task","result":{"content":[],"details":{"progress":[` + strings.Join(progress, ",") + `]}}}}` + "\n"
	}
	// The second call starts two subagents, the reviewer second.
	writeFile(t, parent, header(session, "")+message("p1", `{"role":"user","content":[{"type":"text","text":"review it"}],"attribution":"user"}`)+
		launch("p2", "toolu_a", reviewer)+result("p3", "toolu_a", "BugsReviewer")+
		launch("p4", "toolu_b", `{"agent":"explorer","name":"Other","task":"look"},`+reviewer)+result("p5", "toolu_b", "Other", "BugsReviewer-2"))
	for _, name := range []string{"BugsReviewer", "BugsReviewer-2", "Other"} {
		writeFile(t, filepath.Join(strings.TrimSuffix(parent, ".jsonl"), name+".jsonl"), header("sub-"+name, `,"parentSession":"`+parent+`","forkTrigger":"task"`)+
			message("s1", `{"role":"assistant","model":"claude-opus-5-5","requestControls":{"effort":{"topLevel":"high","tail":"high"}},"usage":{"input":1,"output":2,"cacheRead":100,"cacheWrite":10},"content":[{"type":"text","text":"x"}]}`))
	}

	output, code := runCommand(t, "usage", "--project", "gateway")
	require.Equal(t, 0, code, output)
	require.Regexp(t, `\nele:checkpoint-reviewer +claude-opus-5-5 +high +2 +2 +2 +20 +200 +4\n`, output, "the second launch's subagent, which omp named BugsReviewer-2, is found by its job_result")
	require.Regexp(t, `\nele:explorer +claude-opus-5-5 +high +1 +1 `, output, "each task of a call keeps its own subagent")
	require.NotContains(t, output, "launch not found")
}

func TestRunUsageJoinsSubagentCallsToTheirLaunch(t *testing.T) {
	home := recallFixture(t)
	gateway := filepath.Join(home, "w", "corp", "gateway")
	line := func(uuid string, body string) string {
		return `{"cwd":"` + gateway + `","sessionId":"s2","timestamp":"2026-10-15T11:00:00Z","uuid":"` + uuid + `",` + body + "}\n"
	}
	// The subagent's calls are the next day's, after its launch.
	call := func(uuid string, model string, effort string, cacheRead string) string {
		return strings.Replace(line(uuid, `"type":"assistant","isSidechain":true,"effort":"`+effort+`","message":{"id":"m-`+uuid+`","model":"`+model+`","usage":{"input_tokens":1,"cache_creation_input_tokens":10,"cache_read_input_tokens":`+cacheRead+`,"output_tokens":2},"content":[{"type":"text","text":"x"}]}`), "2026-10-15T", "2026-10-16T", 1)
	}
	writeFile(t, filepath.Join(home, ".claude", "projects", "-gateway", "s2.jsonl"),
		line("a", `"type":"user","message":{"content":"review it"}`)+
			line("b", `"type":"assistant","message":{"content":[{"type":"tool_use","id":"toolu_1","name":"Agent","input":{"description":"Premise","prompt":"go","subagent_type":"ele:explorer"}}]}`)+
			line("c", `"type":"user","toolUseResult":{"agentId":"abc","resolvedModel":"claude-opus-5-5","status":"async_launched"},"message":{"content":[{"type":"tool_result","tool_use_id":"toolu_1","content":"Launched"}]}`)+
			strings.Replace(line("g", `"type":"user","message":{"content":"and the next"}`), "2026-10-15T", "2026-10-16T", 1))
	writeFile(t, filepath.Join(home, ".claude", "projects", "-gateway", "s2", "subagents", "agent-abc.jsonl"), call("d", "claude-opus-5-5", "medium", "100")+call("e", "claude-opus-5-5", "medium", "200"))
	writeFile(t, filepath.Join(home, ".claude", "projects", "-gateway", "s2", "subagents", "agent-zzz.jsonl"), call("f", "claude-haiku-5-5", "low", "50"))

	output, code := runCommand(t, "usage", "--project", "gateway")
	require.Equal(t, 0, code, output)
	require.Regexp(t, `\nele:explorer +claude-opus-5-5 +medium +1 +2 +2 +20 +300 +4\n`, output, "both calls of the subagent the launch's result names, by that subagent's file")
	require.Regexp(t, `\nlaunch not found +claude-haiku-5-5 +low +1 +1 +1 +10 +50 +2\n`, output, "a subagent no launch names")
	output, code = runCommand(t, "usage", "--project", "gateway", "--since", "2026-10-16", "--no-sync")
	require.Equal(t, 0, code, output)
	require.Regexp(t, `\nele:explorer +claude-opus-5-5 +medium +1 +2 `, output, "a launch the day before the range still names its subagent's calls inside it")

	output, code = runCommand(t, "events", "--kind", "agent", "--session", "s2", "--no-sync")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, `"agentId":"abc"`)
	require.Contains(t, output, `"resolvedModel":"claude-opus-5-5"`)
}

func TestRunUsageRefusesBadInput(t *testing.T) {
	recallFixture(t)
	for _, test := range []struct {
		args    []string
		message string
	}{
		{args: []string{"usage", "--owner", "nobody"}, message: `ele: unknown owner "nobody"; owner-map.json lists corp, personal`},
		{args: []string{"usage", "--since", "soon"}, message: "ele: "},
		{args: []string{"usage", "extra"}, message: "ele usage [--owner"},
	} {
		output, code := runCommand(t, test.args...)
		require.Equal(t, 2, code, test.args)
		require.Contains(t, output, test.message, test.args)
	}
}

func TestRunUsageReportsPerOwner(t *testing.T) {
	home := recallFixture(t)
	gateway := filepath.Join(home, "w", "corp", "gateway")
	line := func(uuid string, body string) string {
		return `{"cwd":"` + gateway + `","sessionId":"abc3","timestamp":"2026-10-15T11:00:00Z","uuid":"` + uuid + `",` + body + "}\n"
	}
	writeFile(t, filepath.Join(home, ".claude", "projects", "-gateway", "abc3.jsonl"),
		line("a", `"type":"user","message":{"content":"run the tests"}`)+
			line("b", `"type":"assistant","message":{"id":"m1","usage":{"input_tokens":10,"cache_creation_input_tokens":2000,"cache_read_input_tokens":30000,"output_tokens":400},"content":[{"type":"tool_use","name":"Bash","input":{"command":"go test"}},{"type":"tool_use","name":"mcp__linear__get_issue","input":{"id":"X-1"}}]}`)+
			line("c", `"type":"attachment","attachment":{"type":"skill_listing","content":"`+strings.Repeat("s", 8000)+`"}`)+
			line("d", `"type":"assistant","message":{"content":[{"type":"text","text":"All pass."}]}`)+
			line("f", `"type":"user","message":{"content":"and lint"}`)+
			line("g", `"type":"attachment","attachment":{"type":"hook_additional_context","hookName":"PostToolUse:Write","content":["ok"]}`))
	writeFile(t, filepath.Join(home, ".claude", "projects", "-gateway", "abc3", "subagents", "agent-1.jsonl"),
		line("e", `"type":"attachment","isSidechain":true,"attachment":{"type":"skill_listing","content":"`+strings.Repeat("s", 4000)+`"}`)+
			line("h", `"type":"assistant","isSidechain":true,"message":{"id":"m2","usage":{"input_tokens":4,"cache_creation_input_tokens":1000,"cache_read_input_tokens":0,"output_tokens":100},"content":[{"type":"text","text":"Reviewed."}]}`))

	output, code := runCommand(t, "usage", "--owner", "corp")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, "2 sessions, 3 prompts for corp.\n")
	require.Regexp(t, `\nBash +1 +0\n`, output)
	require.Regexp(t, `\nmcp__linear__get_issue +1 +0\n`, output, "MCP tools by their full name")
	require.Regexp(t, `\nskills +7\.8 KiB +3\.9 KiB +1500\n`, output, "12000 bytes, main and subagents, over 2 sessions is about 1500 tokens each")
	require.Regexp(t, `\nPostToolUse:Write +2 B +0 B +<1\n`, output, "a cost too small to round to a token is not shown as none")
	require.Regexp(t, `\ninput, uncached +10 +4 +7\n`, output)
	require.Regexp(t, `\ncache write +2,000 +1,000 +1,500\n`, output)
	require.Regexp(t, `\ncache read +30,000 +0 +15,000\n`, output)
	require.Regexp(t, `\noutput +400 +100 +250\n`, output)
	require.Contains(t, output, "\nInput read from cache: main 93.7%, subagents 0.0%.\n")
	require.Contains(t, output, "\nReplies: 34 characters in 2 text blocks, 11 per prompt.\n")

	output, code = runCommand(t, "usage", "--owner", "personal", "--no-sync")
	require.Equal(t, 0, code, output)
	require.Equal(t, "1 session, 1 prompt for personal.\n\nReplies: 0 characters in 0 text blocks, 0 per prompt.\n", output, "no table without rows")

	output, code = runCommand(t, "usage", "--project", "gateway", "--since", "2026-10-16", "--no-sync")
	require.Equal(t, 0, code, output)
	require.Equal(t, "0 sessions, 0 prompts in gateway since 2026-10-16.\n", output)
}

func TestRunUsageSplitsMainThreadCallsBySkillRun(t *testing.T) {
	checkpointCostFixture(t)

	output, code := runCommand(t, "usage", "--project", "gateway", "--no-sync")
	require.Equal(t, 0, code, output)
	// Contexts 1,110 to 6,110 by 1,000: quartiles interpolate between the nearest two of the six.
	require.Regexp(t, `\ncheckpoint +6 +2,360 +3,610 +4,860 +60 +600 +21,000 +30\n`, output, "both runs, the one a freeze opened included; the subagent's call is not the main thread's")
	require.Regexp(t, `\nin no run +1 +7,110 +7,110 +7,110 +10 +100 +7,000 +5\n`, output)
	require.Contains(t, output, "\nA call's context is the tokens it read: uncached input, cache write and cache read.\n")

	output, code = runCommand(t, "usage", "--project", "gateway", "--since", "2026-10-14", "--until", "2026-10-15", "--no-sync")
	require.Equal(t, 0, code, output)
	require.Equal(t, "0 sessions, 0 prompts in gateway since 2026-10-14 before 2026-10-15.\n", output, "--until stops the range before its day")
}
