package transcript

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nicolaspearson/claude-ephant/internal/dto"
)

const (
	ompMain   = "01a2558b-377c-72e5-86d4-d4037dbab236"
	ompParent = "/x/-b/2026-12-08T12-05-16-796Z_" + ompMain + ".jsonl"
	ompSub    = "01a255a9-d301-73c3-8d1b-e041d585f8e4"
)

func TestEleSkillsAndAgentsListThePlugins(t *testing.T) {
	skills, err := os.ReadDir("../../plugin/skills")
	require.NoError(t, err)
	var names []string
	for _, skill := range skills {
		if skill.IsDir() {
			names = append(names, skill.Name())
		}
	}
	require.Equal(t, names, eleSkills)
	agents, err := os.ReadDir("../../plugin/agents")
	require.NoError(t, err)
	names = nil
	for _, agent := range agents {
		if stem, ok := strings.CutSuffix(agent.Name(), ".md"); ok {
			names = append(names, stem)
		}
	}
	require.Equal(t, names, eleAgents)
}

func TestFormatFilesAnOmpSubagentUnderItsMainSession(t *testing.T) {
	format := ompFormat(t, ompSub, ompParent, "task")
	require.True(t, format.Subagent())
	entries, _ := ompParse(t, format, ompLineAt("f1", `"type":"message","message":{"role":"user","content":[{"type":"text","text":"List files"}],"attribution":"agent"}`))
	require.Len(t, entries, 1)
	require.Equal(t, KindConversation, entries[0].Kind)
	require.Equal(t, ompMain, entries[0].SessionID)
	require.Equal(t, ompSub+"/f1", entries[0].UUID)
	_, events := ompParse(t, format, ompLineAt("f2", `"type":"message","message":{"role":"assistant","content":[{"type":"text","text":"Done."}]}`))
	require.Empty(t, eventNames(events, EventReply))

	require.False(t, ompFormat(t, ompMain, "", "").Subagent())
}

func TestFormatKeepsARewoundOmpSessionItsOwn(t *testing.T) {
	format := ompFormat(t, ompSub, ompParent, "rewind")
	require.False(t, format.Subagent())
	entries, _ := ompParse(t, format, ompLineAt("h1", `"type":"message","message":{"role":"user","content":[{"type":"text","text":"Try again"}],"attribution":"user"}`))
	require.Len(t, entries, 1)
	require.Equal(t, KindPrompt, entries[0].Kind)
	require.Equal(t, ompSub, entries[0].SessionID)
	tokens, ok := ContextTokens(format.Line([]byte(ompLineAt("h2", `"type":"message","message":{"role":"assistant","usage":{"input":1,"output":1,"cacheRead":0,"cacheWrite":0},"content":[]}`))))
	require.True(t, ok)
	require.Equal(t, 2, tokens)
}

func TestFormatKeepsOmpToolCallIDs(t *testing.T) {
	format := ompFormat(t, ompMain, "", "")
	var call struct {
		Message struct {
			Content []struct {
				ID   string `json:"id"`
				Type string `json:"type"`
			} `json:"content"`
		} `json:"message"`
	}
	require.NoError(t, json.Unmarshal(format.Line([]byte(ompLineAt("i1", `"type":"message","message":{"role":"assistant","content":[{"type":"toolCall","id":"toolu_1","name":"edit","arguments":{"input":"[a.go#1A2B]\n[b.go#1A2B]"}}]}`))), &call))
	require.Len(t, call.Message.Content, 2)
	for _, block := range call.Message.Content {
		require.Equal(t, "tool_use", block.Type)
		require.Equal(t, "toolu_1", block.ID)
	}
	var result struct {
		Message struct {
			Content []struct {
				ToolUseID string `json:"tool_use_id"`
			} `json:"content"`
		} `json:"message"`
	}
	require.NoError(t, json.Unmarshal(format.Line([]byte(ompLineAt("i2", `"type":"message","message":{"role":"toolResult","toolCallId":"toolu_1","toolName":"edit","isError":false,"content":[{"type":"text","text":"ok"}]}`))), &result))
	require.Equal(t, "toolu_1", result.Message.Content[0].ToolUseID)
}

func TestFormatLeavesClaudeCodeLinesAsTheyAre(t *testing.T) {
	raw := []byte(`{"type":"user","sessionId":"s1","message":{"content":"hi"}}`)
	format := Detect(raw)
	require.False(t, format.Omp())
	require.Equal(t, raw, format.Line(raw))
	require.False(t, Detect(nil).Omp())
}

func TestFormatMarksAnOmpAsyncTaskLaunch(t *testing.T) {
	format := ompFormat(t, ompMain, "", "")
	status := func(details string) string {
		var line struct {
			ToolUseResult struct {
				Status string `json:"status"`
			} `json:"toolUseResult"`
		}
		require.NoError(t, json.Unmarshal(format.Line([]byte(ompLineAt("i1", `"type":"message","message":{"role":"toolResult","toolCallId":"toolu_1","toolName":"task","isError":false,"content":[{"type":"text","text":"Spawned agent"}],"details":`+details+`}`))), &line))
		return line.ToolUseResult.Status
	}
	require.Equal(t, "async_launched", status(`{"async":{"state":"running","jobId":"Reviewer","type":"task"},"results":[]}`))
	require.Empty(t, status(`{"results":[{"id":"Reviewer"}]}`))
}

func TestFormatNamesEachFileAnOmpEditTouches(t *testing.T) {
	format := ompFormat(t, ompMain, "", "")
	call := func(name string, arguments string) []string {
		entries, _ := ompParse(t, format, ompLineAt("c1", `"type":"message","message":{"role":"assistant","content":[{"type":"toolCall","id":"t1","name":"`+name+`","arguments":`+arguments+`}]}`))
		var texts []string
		for _, entry := range entries {
			texts = append(texts, entry.Text)
		}
		return texts
	}
	require.Equal(t, []string{"Edit: /w/repo/a.go", "Edit: /w/repo/sub/b.go"}, call("edit", `{"input":"[a.go#1A2B]\nPUT 1.=1:\n+x\n[sub/b.go#00FF]\nCUT 2\n[a.go#1A2B]\nPUT 3.=3:\n+y"}`))
	require.Equal(t, []string{"Edit: /w/repo/a.go", "Edit: /w/repo/c.go"}, call("edit", `{"input":"[a.go#1A2B]\nMV c.go"}`))
	require.Equal(t, []string{"Edit: /abs/x.go"}, call("edit", `{"path":"/abs/x.go","old_text":"a","new_text":"b"}`))
	require.Equal(t, []string{"Edit: /w/repo/n.go", "Edit: /w/repo/o.go", "Edit: /w/repo/p.go"}, call("apply_patch", `{"input":"*** Begin Patch\n*** Add File: n.go\n+x\n*** Update File: \"o.go\"\n*** Move to: p.go\n*** End Patch"}`))
	require.Equal(t, []string{"Edit: /w/repo/a.go", "Edit: /w/repo/sub/b c.go"}, call("edit", `{"input":"\n@@:open a.go\n@@:find\nx\n@@:rep\n[z.go#1A2B]\n\\@@:open fake.go\n@@:open \"sub/b c.go\"\n@@:after\ny\n@@:end\n@@:open after.go"}`))
	require.Equal(t, []string{"Edit: /w/repo/d.go"}, call("edit", `{"input":"@@:begin\n@@:open x.go all\n@@:open d.go\n@@:find\nx\n@@:repn\ny"}`))
	require.Equal(t, []string{"Edit: /w/repo/e.go"}, call("edit", `{"input":"*** Begin Patch\n*** Edit File: e.go all\nx"}`))
	require.Equal(t, []string{`Edit: {"file_path":""}`}, call("edit", `{"input":"nothing named"}`))
	require.Equal(t, []string{"Write: /w/repo/w.md"}, call("write", `{"path":"w.md","content":"x"}`))
	require.Equal(t, []string{"Read: local://plan.md"}, call("read", `{"path":"local://plan.md"}`))
	require.Equal(t, []string{"Bash: ast_edit src/**/*.go"}, call("ast_edit", `{"ops":[],"paths":["src/**/*.go"]}`))
	require.Equal(t, []string{"Grep: needle"}, call("grep", `{"pattern":"needle"}`))
}

func TestFormatNamesOmpAgentsAndSkillsAsEleDoes(t *testing.T) {
	format := ompFormat(t, ompMain, "", "")
	_, events := ompParse(t, format, ompLineAt("d1", `"type":"message","message":{"role":"assistant","content":[{"type":"toolCall","id":"t1","name":"task","arguments":{"context":"Read /p/reviewers/bugs.md first.","tasks":[{"name":"Look","agent":"explorer","task":"List files"},{"name":"Scan","agent":"scout","task":"Scan"},{"name":"Plain","task":"Do"}]}}]}`))
	require.Equal(t, []string{"ele:explorer", "scout", "task"}, eventNames(events, EventAgent))
	require.Equal(t, []string{"bugs"}, events[0].Attributes["reviewers"])
	require.Equal(t, "Look", events[0].Attributes["description"])

	_, events = ompParse(t, format, ompLineAt("d2", `"type":"message","message":{"role":"assistant","content":[{"type":"toolCall","id":"t1","name":"read","arguments":{"path":"skill://checkpoint"}},{"type":"toolCall","id":"t2","name":"read","arguments":{"path":"skill://ele/remember"}},{"type":"toolCall","id":"t3","name":"read","arguments":{"path":"skill://other"}}]}`))
	require.Equal(t, []string{"ele:checkpoint", "ele:remember", "other"}, eventNames(events, EventSkill))

	entries, events := ompParse(t, format, ompLineAt("d3", `"type":"custom_message","customType":"skill-prompt","content":"# Checkpoint\n...","display":true,"attribution":"user","details":{"name":"checkpoint","args":"quick"}`))
	require.Len(t, entries, 1)
	require.Equal(t, KindPrompt, entries[0].Kind)
	require.Equal(t, []string{"ele:checkpoint"}, eventNames(events, EventCommand))
}

func TestFormatNamesOmpTaskSubagentsAndWhatEachRanAt(t *testing.T) {
	format := ompFormat(t, ompMain, "", "")
	_, events := ompParse(t, format, ompLineAt("j1", `"type":"message","message":{"role":"assistant","model":"claude-opus-5-5","requestControls":{"effort":{"topLevel":"medium","tail":"high"}},"usage":{"input":1,"output":1,"cacheRead":0,"cacheWrite":0},"content":[{"type":"toolCall","id":"toolu_9","name":"task","arguments":{"tasks":[{"agent":"explorer","name":"Premise","task":"look"},{"name":"Other","task":"look"}]}}]}`))
	require.Equal(t, "medium", events[0].Attributes["effort"], "a message's top-level effort")
	require.Equal(t, []string{"ele:explorer", "task"}, eventNames(events, EventAgent))
	require.Equal(t, "Premise", events[1].Attributes["agentId"], "a task's name is its subagent's file name")
	require.Equal(t, "toolu_9", events[2].Attributes["toolUseId"])

	_, events = ompParse(t, format, ompLineAt("j2", `"type":"custom","customType":"job_result","data":{"toolCallId":"toolu_9","toolName":"task","result":{"content":[],"details":{"progress":[{"id":"Premise","resolvedModel":"anthropic/claude-opus-5-5:medium","resolvedThinkingLevel":"medium","status":"completed"}]}}}`))
	require.Len(t, events, 1)
	require.Equal(t, EventLaunch, events[0].Kind)
	require.Equal(t, map[string]any{"agentId": "Premise", "resolvedEffort": "medium", "resolvedModel": "anthropic/claude-opus-5-5:medium", "toolUseId": "toolu_9"}, events[0].Attributes)

	require.Nil(t, format.Line([]byte(ompLineAt("j3", `"type":"custom","customType":"other","data":{}`))))
}

func TestFormatReadsOmpTitles(t *testing.T) {
	format := ompFormat(t, ompMain, "", "")
	generated, custom := Title(format.Line([]byte(`{"type":"title","v":1,"title":"Omp support","source":"auto","pad":"  "}`)))
	require.Equal(t, []string{"Omp support", ""}, []string{generated, custom})
	generated, custom = Title(format.Line([]byte(ompLineAt("g1", `"type":"title_change","title":"Mine","source":"user"`))))
	require.Equal(t, []string{"", "Mine"}, []string{generated, custom})
	require.Nil(t, format.Line([]byte(`{"type":"title","v":1,"title":"","pad":"  "}`)))
}

func TestFormatTranslatesOmpAssistantMessages(t *testing.T) {
	format := ompFormat(t, ompMain, "", "")
	entries, events := ompParse(t, format, ompLineAt("b1", `"type":"message","message":{"role":"assistant","model":"claude-opus-5-5","usage":{"input":4,"output":10,"cacheRead":100,"cacheWrite":20},"content":[{"type":"thinking","thinking":"hm"},{"type":"text","text":"Running the tests."},{"type":"toolCall","id":"t1","name":"bash","arguments":{"command":"go test ./..."}}]}`))
	require.Equal(t, []string{"Running the tests.", "Bash: go test ./..."}, []string{entries[0].Text, entries[1].Text})
	require.Equal(t, KindConversation, entries[0].Kind)
	require.Equal(t, "go test ./...", entries[1].Command)
	require.Equal(t, []string{""}, eventNames(events, EventReply))
	require.Equal(t, []string{"claude-opus-5-5"}, eventNames(events, EventTokens))
	for _, event := range events {
		if event.Kind == EventTokens {
			require.Equal(t, "message:"+ompMain+"/b1", event.Key)
			require.Equal(t, map[string]any{"cacheRead": 100, "cacheWrite": 20, "input": 4, "output": 10}, event.Attributes)
		}
	}
	tokens, ok := ContextTokens(format.Line([]byte(ompLineAt("b1", `"type":"message","message":{"role":"assistant","usage":{"input":4,"output":10,"cacheRead":100,"cacheWrite":20},"content":[]}`))))
	require.True(t, ok)
	require.Equal(t, 134, tokens)
}

func TestFormatTranslatesOmpHookAndSessionLines(t *testing.T) {
	format := ompFormat(t, ompMain, "", "")
	_, events := ompParse(t, format, ompLineAt("e1", `"type":"custom_message","customType":"session-stop-continuation","content":"Files changed this turn.\n\nChanged: a.go","display":false`))
	require.Equal(t, []string{"Stop"}, eventNames(events, EventHookBlock))
	require.Equal(t, "Files changed this turn.", events[0].Attributes["reason"])
	require.Equal(t, []string{"a.go"}, events[0].Attributes["changed"])

	_, events = ompParse(t, format, ompLineAt("e2", `"type":"custom_message","customType":"ele-session-start","content":"Live notes","display":false,"details":{"source":"clear"}`))
	require.Equal(t, []string{"SessionStart:clear"}, eventNames(events, EventInjection))
	require.Equal(t, map[string]any{"bytes": 10}, events[0].Attributes)

	_, events = ompParse(t, format, ompLineAt("e3", `"type":"compaction","summary":"Earlier work","firstKeptEntryId":"x"`))
	require.Equal(t, []string{""}, eventNames(events, EventCompaction))

	_, events = ompParse(t, format, ompLineAt("e4", `"type":"message","message":{"role":"toolResult","toolCallId":"t1","toolName":"bash","isError":true,"content":[{"type":"text","text":"exit 1"}]}`))
	require.Equal(t, []string{""}, eventNames(events, EventToolError))
	require.Equal(t, "exit 1", events[0].Attributes["error"])
}

func TestFormatTranslatesOmpPrompts(t *testing.T) {
	format := ompFormat(t, ompMain, "", "")
	entries, _ := ompParse(t, format, ompLineAt("a1", `"type":"message","message":{"role":"user","content":[{"type":"text","text":"Fix the gate"}],"attribution":"user"}`))
	require.Len(t, entries, 1)
	require.Equal(t, KindPrompt, entries[0].Kind)
	require.Equal(t, ompMain, entries[0].SessionID)
	require.Equal(t, ompMain+"/a1", entries[0].UUID)
	require.Equal(t, "/w/repo", entries[0].WorkingDirectory)

	for _, body := range []string{
		`"type":"message","message":{"role":"user","content":[{"type":"text","text":"nudge"}],"attribution":"agent"}`,
		`"type":"message","message":{"role":"user","content":[{"type":"text","text":"made up"}],"attribution":"user","synthetic":true}`,
	} {
		entries, _ = ompParse(t, format, ompLineAt("a2", body))
		require.Empty(t, entries, body)
	}
	require.Nil(t, format.Line([]byte(ompLineAt("a3", `"type":"message","message":{"role":"developer","content":[{"type":"text","text":"x"}]}`))))
	require.Nil(t, format.Line([]byte(ompLineAt("a4", `"type":"custom","customType":"tool_execution_start"`))))
}

func eventNames(events []dto.TranscriptEvent, kind string) []string {
	var names []string
	for _, event := range events {
		if event.Kind == kind {
			names = append(names, event.Name)
		}
	}
	return names
}

func ompFormat(t *testing.T, id string, parent string, trigger string) Format {
	t.Helper()
	header := `{"type":"session","version":3,"id":"` + id + `","timestamp":"2026-12-08T12:05:16.796Z","cwd":"/w/repo"`
	if parent != "" {
		header += `,"parentSession":"` + parent + `","forkTrigger":"` + trigger + `"`
	}
	format := Detect([]byte(`{"type":"title","v":1,"title":"","source":"auto","updatedAt":"2026-12-08T12:05:16.800Z","pad":"      "}` + "\n" + header + "}\n"))
	require.True(t, format.Omp())
	return format
}

func ompLineAt(id string, body string) string {
	return `{"id":"` + id + `","parentId":"00000000","timestamp":"2026-12-08T12:06:00.000Z",` + body + `}`
}

func ompParse(t *testing.T, format Format, raw string) ([]Entry, []dto.TranscriptEvent) {
	t.Helper()
	translated := format.Line([]byte(raw))
	require.NotNil(t, translated, raw)
	entries, events, err := Parse(translated)
	require.NoError(t, err)
	return entries, events
}
