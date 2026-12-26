package index

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nicolaspearson/claude-ephant/internal/dto"
	"github.com/nicolaspearson/claude-ephant/internal/hookversion"
	"github.com/nicolaspearson/claude-ephant/internal/ownermap"
)

func TestDisputingReplyMatchesEachDisputeWording(t *testing.T) {
	tests := []struct {
		disputed bool
		reply    string
	}{
		{disputed: false, reply: "All done."},
		{disputed: false, reply: "Another session is running the suite; all done here."},
		{disputed: false, reply: "Another session made the suite pass; all done."},
		{disputed: false, reply: "Checkpointing now."},
		{disputed: false, reply: "The checkpoint is recorded."},
		{disputed: false, reply: "The logs are not mined yet; all done."},
		{disputed: false, reply: "We cannot mine those logs; all done."},
		{disputed: true, reply: "A read-only look."},
		{disputed: true, reply: "Another session edited the file."},
		{disputed: true, reply: "Another session or process probably made that edit."},
		{disputed: true, reply: "Mid-task, more to come."},
		{disputed: true, reply: "No file changed."},
		{disputed: true, reply: "No files changed."},
		{disputed: true, reply: "Not mine."},
		{disputed: true, reply: "That file isn't mine."},
		{disputed: true, reply: "That isn't done yet."},
		{disputed: true, reply: "That was an investigation."},
		{disputed: true, reply: "The other session changed these files."},
		{disputed: true, reply: "The other session wrote those files."},
		{disputed: true, reply: "The other session's file, main.go."},
		{disputed: true, reply: "This is not a checkpoint."},
		{disputed: true, reply: "This isn't a checkpoint."},
		{disputed: true, reply: "Those are another session's edits."},
		{disputed: true, reply: "Those aren't mine."},
		{disputed: true, reply: "Waiting on you."},
		{disputed: true, reply: "Work is not done."},
	}
	for _, test := range tests {
		require.Equal(t, test.disputed, disputingReply.MatchString(test.reply), test.reply)
	}
}

func TestEventsDuringKeepsOnlyARunsEvents(t *testing.T) {
	root := t.TempDir()
	projects := filepath.Join(root, "projects")
	line := func(session string, at string, body string) string {
		return `{"sessionId":"` + session + `","timestamp":"2026-10-15T` + at + `Z","uuid":"` + session + at + `",` + body + "}\n"
	}
	skill := func(session string, at string, name string) string {
		return line(session, at, `"type":"assistant","message":{"content":[{"type":"tool_use","name":"Skill","input":{"skill":"`+name+`"}}]}`)
	}
	command := func(session string, at string, name string) string {
		return line(session, at, `"type":"user","message":{"content":"<command-name>/`+name+`</command-name>"}`)
	}
	prompt := func(at string, text string) string {
		return line("s1", at, `"type":"user","message":{"content":"`+text+`"}`)
	}
	bash := func(at string, command string) string {
		return line("s1", at, `"type":"assistant","message":{"content":[{"type":"tool_use","name":"Bash","input":{"command":"`+command+`"}}]}`)
	}
	failure := func(session string, at string) string {
		return line(session, at, `"type":"user","message":{"content":[{"type":"tool_result","is_error":true,"content":"failed at `+at+`"}]}`)
	}
	write(t, filepath.Join(projects, "-w", "s1.jsonl"), failure("s1", "09:59:00")+skill("s1", "10:00:00", "ele:checkpoint")+failure("s1", "10:01:00")+
		prompt("10:03:00", "yes, fix them")+failure("s1", "10:04:00")+bash("10:06:00", "cd /w; ele checkpoint log /w")+failure("s1", "10:06:30")+
		prompt("10:07:00", "now the next item")+failure("s1", "10:08:00")+
		command("s1", "11:00:00", "ele:checkpoint")+failure("s1", "11:01:00")+prompt("11:02:00", "never mind")+failure("s1", "11:03:00")+
		skill("s1", "14:00:00", "ele:checkpoint")+failure("s1", "14:01:00")+skill("s1", "14:02:00", "ele:remember")+failure("s1", "14:03:00")+
		skill("s1", "14:04:00", "checkpoint")+failure("s1", "16:04:00")+failure("s1", "16:04:01")+
		command("s1", "17:00:00", "ticket-audit")+failure("s1", "17:01:00")+prompt("17:02:00", "thanks")+failure("s1", "17:03:00")+
		skill("s1", "18:00:00", "ele:checkpoint")+failure("s1", "18:01:00")+prompt("18:05:00", "never mind")+failure("s1", "18:10:00")+
		command("s1", "19:00:00", "checkpoint")+failure("s1", "19:10:00")+bash("19:30:00", "ele checkpoint log /w")+failure("s1", "19:31:00")+prompt("19:32:00", "next")+failure("s1", "19:33:00")+
		skill("s1", "21:00:00", "checkpoint")+failure("s1", "21:01:00")+prompt("21:02:00", "yes")+failure("s1", "21:03:00")+
		bash("21:04:00", "~/.claude/hooks/checkpoint-log.sh /w")+prompt("21:05:00", "next")+failure("s1", "21:06:00")+
		skill("s1", "22:00:00", "ele:plan-audit")+failure("s1", "22:01:00")+prompt("22:02:00", "yes, apply them")+failure("s1", "22:03:00")+
		bash("22:04:00", "ele ticket ledger record --manifest m --records r")+prompt("22:05:00", "next")+failure("s1", "22:06:00"))
	write(t, filepath.Join(projects, "-w", "s1", "subagents", "agent-1.jsonl"), failure("s1", "10:02:00")+skill("s1", "10:02:30", "ele:remember")+failure("s1", "10:02:40"))
	write(t, filepath.Join(projects, "-w", "s2.jsonl"), failure("s2", "10:01:00"))
	index := open(t, filepath.Join(root, "ele.db"))
	update(t, index, projects, filepath.Join(root, "archive"), ownermap.OwnerMap{})

	during := func(skill string) []string {
		events, total, err := index.Events(context.Background(), dto.EventQuery{During: skill, Kind: "tool-error"})
		require.NoError(t, err)
		var errors []string
		for _, event := range events {
			errors = append(errors, event.Attributes["error"].(string))
		}
		require.Len(t, errors, total)
		return errors
	}
	require.Equal(t, []string{
		"failed at 10:01:00", "failed at 10:02:00", "failed at 10:02:40", "failed at 10:04:00", "failed at 10:06:30",
		"failed at 11:01:00",
		"failed at 14:01:00", "failed at 16:04:00",
		"failed at 18:01:00", "failed at 19:10:00", "failed at 19:31:00",
		"failed at 21:01:00", "failed at 21:03:00",
	}, during("checkpoint"), "a prompt ends a run only after its own closing call, not a later run's, or where it has none; a subagent's skill call never does")
	require.Equal(t, during("checkpoint"), during("ele:checkpoint"))
	require.Equal(t, []string{"failed at 17:01:00"}, during("ticket-audit"))
	require.Equal(t, []string{"failed at 22:01:00", "failed at 22:03:00"}, during("plan-audit"))
	require.Empty(t, during("point"), "a name matches whole, with or without a plugin")
}

func TestEventsFollowAHookBlockToItsReply(t *testing.T) {
	root := t.TempDir()
	projects := filepath.Join(root, "projects")
	line := func(minute string, body string) string {
		return `{"sessionId":"s1","timestamp":"2026-10-15T10:` + minute + `:00Z","uuid":"u` + minute + `",` + body + "}\n"
	}
	said := func(minute string, sidechain bool, text string) string {
		flag := ""
		if sidechain {
			flag = `"isSidechain":true,`
		}
		return line(minute, flag+`"type":"assistant","message":{"content":[{"type":"text","text":"`+text+`"}]}`)
	}
	block := func(minute string) string {
		return line(minute, `"type":"user","isMeta":true,"message":{"content":"Stop hook feedback:\nNo checkpoint was reported.\n\nChanged: a.go"}`)
	}
	prompt := func(minute string, text string) string {
		return line(minute, `"type":"user","origin":{"kind":"human"},"message":{"content":"`+text+`"}`)
	}
	stop := func(minute string, milliseconds string) string {
		at := func(uuid string, fraction string, reason string) string {
			return `{"sessionId":"s1","timestamp":"2026-10-15T10:` + minute + `:00.` + fraction + `Z","uuid":"` + uuid + minute + `","type":"user","isMeta":true,"message":{"content":"Stop hook feedback:\n` + reason + `"}}` + "\n"
		}
		return at("u", "000", `No checkpoint was reported.\n\nChanged: a.go`) + at("n", milliseconds, "Propose notes now.")
	}
	write(t, filepath.Join(projects, "-w", "s1.jsonl"), said("00", false, "All done.")+
		block("01")+said("02", false, "This isn't a checkpoint; the handler is unwired.")+prompt("03", "go on")+
		block("04")+line("05", `"type":"assistant","message":{"content":[{"type":"tool_use","name":"Skill","input":{"skill":"ele:checkpoint"}}]}`)+said("06", false, "Not done until the review is in.")+
		block("07")+prompt("08", "✦ Heads up · go on")+said("09", false, "Answering the prompt.")+
		block("10")+said("11", true, "subagent prose, not a checkpoint")+said("12", false, "Checkpointing now.")+
		prompt("13", "go on")+block("14")+prompt("15", `<command-name>/ele:checkpoint</command-name>`)+
		line("16", `"type":"user","isMeta":true,"message":{"content":"Stop hook feedback:\nPropose notes now."}`)+said("17", false, "Nothing worth keeping, mid-task.")+
		prompt("18", "go on")+block("19")+line("20", `"type":"assistant","message":{"content":[{"type":"tool_use","name":"Bash","input":{"command":"ele checkpoint freeze /w /s --start -- a.go"}}]}`)+
		said("21", false, "Reviewing.")+prompt("22", "go on")+
		stop("23", "002")+said("24", false, "No new notes are needed: the tick line holds the result.")+said("25", false, "This isn't a checkpoint, it waits on you.")+
		prompt("26", "go on")+stop("27", "002")+said("28", false, "Nothing needs a note. Checkpointing now.")+said("29", false, "Reviewing.")+
		prompt("30", "go on")+block("31")+said("32", false, "No new notes are needed.")+said("33", false, "Reviewing.")+
		prompt("34", "go on")+block("35")+line("36", `"type":"assistant","message":{"content":[{"type":"tool_use","name":"Agent","input":{"description":"Small checkpoint review","prompt":"Review."}}]}`)+
		prompt("37", "go on")+block("38")+line("39", `"type":"assistant","message":{"content":[{"type":"tool_use","name":"Bash","input":{"command":"$P/checkpoint-reviewed.sh freeze . /s --start -- a.go"}}]}`)+
		prompt("40", "go on")+block("41")+line("42", `"type":"assistant","message":{"content":[{"type":"tool_use","name":"Task","input":{"description":"Checkpoint review","prompt":"Review."}}]}`)+
		prompt("43", "go on")+stop("44", "002")+said("45", false, "No new notes are needed.")+
		prompt("46", "go on")+stop("47", "000")+said("48", false, "No new notes are needed.")+said("49", false, "Reviewing."))
	index := open(t, filepath.Join(root, "ele.db"))
	update(t, index, projects, filepath.Join(root, "archive"), ownermap.OwnerMap{})

	events, _, err := index.Events(context.Background(), dto.EventQuery{Kind: "hook-block"})
	require.NoError(t, err)
	var follow []map[string]any
	for _, event := range events {
		follow = append(follow, event.Attributes)
	}
	reason := "No checkpoint was reported."
	changed := []any{"a.go"}
	require.Equal(t, []map[string]any{
		{"changed": changed, "checkpointed": false, "disputed": true, "reason": reason, "reply": "This isn't a checkpoint; the handler is unwired.", "replyAt": "2026-10-15T10:02:00Z"},
		{"changed": changed, "checkpointed": true, "disputed": false, "reason": reason, "reply": "Not done until the review is in.", "replyAt": "2026-10-15T10:06:00Z"},
		{"changed": changed, "checkpointed": false, "reason": reason},
		{"changed": changed, "checkpointed": false, "disputed": false, "reason": reason, "reply": "Checkpointing now.", "replyAt": "2026-10-15T10:12:00Z"},
		{"changed": changed, "checkpointed": true, "reason": reason},
		{"reason": "Propose notes now."},
		{"changed": changed, "checkpointed": true, "disputed": false, "reason": reason, "reply": "Reviewing.", "replyAt": "2026-10-15T10:21:00Z"},
		{"changed": changed, "checkpointed": false, "disputed": true, "reason": reason, "reply": "This isn't a checkpoint, it waits on you.", "replyAt": "2026-10-15T10:25:00Z"},
		{"reason": "Propose notes now."},
		{"changed": changed, "checkpointed": false, "disputed": false, "reason": reason, "reply": "Nothing needs a note. Checkpointing now.", "replyAt": "2026-10-15T10:28:00Z"},
		{"reason": "Propose notes now."},
		{"changed": changed, "checkpointed": false, "disputed": false, "reason": reason, "reply": "No new notes are needed.", "replyAt": "2026-10-15T10:32:00Z"},
		{"changed": changed, "checkpointed": true, "reason": reason},
		{"changed": changed, "checkpointed": true, "reason": reason},
		{"changed": changed, "checkpointed": true, "reason": reason},
		{"changed": changed, "checkpointed": false, "disputed": false, "reason": reason, "reply": "No new notes are needed.", "replyAt": "2026-10-15T10:45:00Z"},
		{"reason": "Propose notes now."},
		{"changed": changed, "checkpointed": false, "disputed": false, "reason": reason, "reply": "Reviewing.", "replyAt": "2026-10-15T10:49:00Z"},
		{"reason": "Propose notes now."},
	}, follow)
}

func TestEventsFollowANotesAskPastAGateBlockWhoseClaimLineNamesRemember(t *testing.T) {
	root := t.TempDir()
	projects := filepath.Join(root, "projects")
	line := func(minute string, body string) string {
		return `{"sessionId":"s1","timestamp":"2026-10-15T10:` + minute + `:00Z","uuid":"u` + minute + `",` + body + "}\n"
	}
	call := func(minute string, name string, input string) string {
		return line(minute, `"type":"assistant","message":{"content":[{"type":"tool_use","name":"`+name+`","input":`+input+`}]}`)
	}
	write(t, filepath.Join(projects, "-w", "s1.jsonl"), call("00", "Skill", `{"skill":"tdd"}`)+call("01", "Edit", `{"file_path":"/w/a.go"}`)+
		line("02", `"type":"attachment","attachment":{"type":"hook_additional_context","hookEvent":"Stop","hookName":"Stop","content":["Files changed this turn, the reply says the work is done, and no checkpoint was reported.\n\nChanged: a.go\n\nClaim: All done; /ele:remember next."]}`)+
		line("03", `"type":"user","isMeta":true,"message":{"content":"Stop hook feedback:\nFollow /ele:remember's Propose section now."}`))
	index := open(t, filepath.Join(root, "ele.db"))
	update(t, index, projects, filepath.Join(root, "archive"), ownermap.OwnerMap{})

	events, _, err := index.Events(context.Background(), dto.EventQuery{Kind: "hook-block"})
	require.NoError(t, err)
	require.Len(t, events, 2)
	require.Equal(t, "All done; /ele:remember next.", events[0].Attributes["claimLine"])
	require.Equal(t, "edits", events[1].Attributes["work"], "the gate's block starts no work window")
	require.Equal(t, "tdd", events[1].Attributes["skill"], "the gate's block bounds no skill lookback")
}

func TestEventsFollowANotesAskSentBesideTheGatesBlock(t *testing.T) {
	root := t.TempDir()
	projects := filepath.Join(root, "projects")
	line := func(at string, body string) string {
		return `{"sessionId":"s1","timestamp":"2026-10-15T10:` + at + `Z","uuid":"u` + at + `",` + body + "}\n"
	}
	attached := func(at string, text string) string {
		return line(at, `"type":"attachment","attachment":{"type":"hook_additional_context","hookEvent":"Stop","hookName":"Stop","content":["`+text+`"]}`)
	}
	// Probe shape, headless on Claude Code 2.1.311: one attachment per hook, the ask's first.
	write(t, filepath.Join(projects, "-w", "s1.jsonl"),
		line("00:00.000", `"type":"assistant","message":{"content":[{"type":"tool_use","name":"Edit","input":{"file_path":"/w/a.go"}}]}`)+
			attached("01:00.000", "This stretch's work has not been proposed as notes; /ele:remember's Propose section covers it.")+
			attached("01:00.001", `Files changed this turn, the reply says the work is done, and no checkpoint was reported.\n\nChanged: a.go`)+
			line("02:00.000", `"type":"assistant","message":{"content":[{"type":"tool_use","name":"Bash","input":{"command":"ele remember --kind fact 'a'"}}]}`))
	index := open(t, filepath.Join(root, "ele.db"))
	update(t, index, projects, filepath.Join(root, "archive"), ownermap.OwnerMap{})

	events, _, err := index.Events(context.Background(), dto.EventQuery{Kind: "hook-block"})
	require.NoError(t, err)
	require.Len(t, events, 2)
	require.Equal(t, "edits", events[0].Attributes["work"], "the ask is followed as an ask")
	require.Equal(t, true, events[0].Attributes["noted"])
	require.Equal(t, []any{"a.go"}, events[1].Attributes["changed"], "the gate's block keeps its own event")
}

func TestEventsFollowANotesAskToItsWorkAndNote(t *testing.T) {
	root := t.TempDir()
	projects := filepath.Join(root, "projects")
	line := func(minute string, body string) string {
		return `{"sessionId":"s1","timestamp":"2026-10-15T10:` + minute + `:00Z","uuid":"u` + minute + `",` + body + "}\n"
	}
	call := func(minute string, name string, input string) string {
		return line(minute, `"type":"assistant","message":{"content":[{"type":"tool_use","name":"`+name+`","input":`+input+`}]}`)
	}
	bash := func(minute string, command string) string {
		return call(minute, "Bash", `{"command":"`+command+`"}`)
	}
	edit := func(minute string) string {
		return call(minute, "Edit", `{"file_path":"/w/a.go"}`)
	}
	ask := func(minute string) string {
		return line(minute, `"type":"user","isMeta":true,"message":{"content":"Stop hook feedback:\nFollow /ele:remember's Propose section now."}`)
	}
	prompt := func(minute string, text string) string {
		return line(minute, `"type":"user","origin":{"kind":"human"},"message":{"content":"`+text+`"}`)
	}
	write(t, filepath.Join(projects, "-w", "s1.jsonl"), call("00", "Skill", `{"skill":"tdd"}`)+edit("01")+bash("02", "go test ./...")+ask("03")+
		call("04", "AskUserQuestion", `{"questions":[]}`)+bash("05", "SID=s1 ele remember --kind fact 'a'")+call("06", "AskUserQuestion", `{"questions":[]}`)+
		bash("07", "go test ./...")+ask("08")+prompt("09", "✦ Heads up · write it")+bash("10", "ele remember --kind fact 'b'")+
		edit("11")+call("12", "Skill", `{"skill":"ele:checkpoint"}`)+bash("13", "go vet ./...")+ask("14")+bash("15", "ele remember --help")+
		prompt("16", "go on")+call("17", "AskUserQuestion", `{"questions":[]}`)+ask("18")+
		prompt("19", "<command-name>/ele:handoff</command-name>")+bash("20", "cd /w && ele remember --kind handoff 'c'")+ask("21")+
		prompt("22", "go on")+edit("23")+ask("24")+
		prompt("25", "go on")+call("26", "AskUserQuestion", `{"questions":[]}`)+ask("27")+bash("28", "grep 'ele remember ' a.md")+
		prompt("29", "go on")+bash("30", "cd /w\\nele remember --kind fact 'd'")+ask("31")+
		edit("32")+bash("33", "cd /w; ele remember --kind fact 'e'")+ask("34")+bash("35", "grep -c 'ele remember' a.md"))
	write(t, filepath.Join(projects, "-w", "s1", "subagents", "agent-1.jsonl"), `{"sessionId":"s1","isSidechain":true,"timestamp":"2026-10-15T10:17:30Z","uuid":"a1","type":"assistant","message":{"content":[{"type":"tool_use","name":"Write","input":{"file_path":"/w/b.go"}}]}}`+"\n")
	index := open(t, filepath.Join(root, "ele.db"))
	update(t, index, projects, filepath.Join(root, "archive"), ownermap.OwnerMap{})

	events, _, err := index.Events(context.Background(), dto.EventQuery{Kind: "hook-block"})
	require.NoError(t, err)
	var follow []map[string]any
	for _, event := range events {
		follow = append(follow, event.Attributes)
	}
	reason := "Follow /ele:remember's Propose section now."
	require.Equal(t, []map[string]any{
		{"noted": true, "notedOnReply": true, "reason": reason, "skill": "tdd", "subagentEdits": false, "work": "edits"},
		{"noted": false, "notedOnReply": true, "reason": reason, "subagentEdits": false, "work": "bash"},
		{"noted": false, "notedOnReply": false, "reason": reason, "skill": "ele:checkpoint", "subagentEdits": false, "work": "edits"},
		{"noted": false, "notedOnReply": false, "reason": reason, "subagentEdits": true, "work": "question"},
		{"noted": false, "notedOnReply": false, "reason": reason, "skill": "ele:handoff", "subagentEdits": false, "work": "none"},
		{"noted": false, "notedOnReply": true, "reason": reason, "subagentEdits": false, "work": "edits"},
		{"noted": true, "notedOnReply": true, "reason": reason, "subagentEdits": false, "work": "question"},
		{"noted": true, "notedOnReply": false, "reason": reason, "subagentEdits": false, "work": "bash"},
		{"noted": false, "notedOnReply": false, "reason": reason, "subagentEdits": false, "work": "none"},
	}, follow)
}

func TestResetRebuildsAnEventsTableOfAnOlderShape(t *testing.T) {
	root := t.TempDir()
	projects := filepath.Join(root, "projects")
	write(t, filepath.Join(projects, "-w", "s1.jsonl"), `{"type":"assistant","sessionId":"s1","timestamp":"2026-10-15T10:00:00Z","uuid":"u1","message":{"content":[{"type":"tool_use","name":"Skill","input":{"skill":"checkpoint"}}]}}`+"\n")
	index := open(t, filepath.Join(root, "ele.db"))
	_, err := index.db.Exec(`DROP TABLE events; CREATE TABLE events (attributes TEXT NOT NULL, id INTEGER PRIMARY KEY, kind TEXT NOT NULL, name TEXT NOT NULL, owner TEXT NOT NULL, profile TEXT NOT NULL, project TEXT NOT NULL, session TEXT NOT NULL, source TEXT NOT NULL, subagent INTEGER NOT NULL, timestamp TEXT NOT NULL, uuid TEXT NOT NULL)`)
	require.NoError(t, err)
	require.NoError(t, index.SetSetting(context.Background(), "index-version", "2"))

	require.NoError(t, index.Reset(context.Background()))
	summary := update(t, index, projects, filepath.Join(root, "archive"), ownermap.OwnerMap{})
	require.Equal(t, 1, summary.Events)
	version, err := index.Setting(context.Background(), "index-version")
	require.NoError(t, err)
	require.Equal(t, "2", version, "Reset keeps settings")
}

func TestUpdateGivesHookEventsTheEleVersionRunningThen(t *testing.T) {
	root := t.TempDir()
	projects := filepath.Join(root, "projects")
	line := func(minute string, body string) string {
		return `{"cwd":"/w","entrypoint":"cli","sessionId":"s1","timestamp":"2026-10-15T10:` + minute + `:00.500Z","uuid":"u` + minute + `",` + body + "}\n"
	}
	write(t, filepath.Join(projects, "-w", "s1.jsonl"),
		line("00", `"type":"attachment","attachment":{"type":"hook_additional_context","hookEvent":"SessionStart","hookName":"SessionStart","content":["notes"]}`)+
			line("01", `"type":"attachment","attachment":{"type":"hook_additional_context","hookEvent":"Stop","hookName":"Stop","content":["Files changed this turn."]}`)+
			line("02", `"type":"assistant","message":{"content":[{"type":"tool_use","name":"Skill","input":{"skill":"checkpoint"}}]}`)+
			line("03", `"type":"attachment","attachment":{"type":"hook_additional_context","hookEvent":"Stop","hookName":"Stop","content":["Ask for notes."]}`))
	versions := filepath.Join(root, hookversion.Directory)
	require.NoError(t, hookversion.Record(versions, "s1", "v1.0.0", time.Date(2026, 10, 15, 10, 0, 0, 0, time.UTC)))
	require.NoError(t, hookversion.Record(versions, "s1", "devel", time.Date(2026, 10, 15, 10, 2, 30, 0, time.UTC)))
	index := open(t, filepath.Join(root, "ele.db"))

	update(t, index, projects, filepath.Join(root, "archive"), ownermap.OwnerMap{})

	events, _, err := index.Events(context.Background(), dto.EventQuery{})
	require.NoError(t, err)
	got := map[string]any{}
	for _, event := range events {
		got[event.Kind+" "+event.Timestamp] = event.Attributes["eleVersion"]
	}
	require.Equal(t, map[string]any{
		"hook-block 2026-10-15T10:01:00.500Z": "v1.0.0",
		"hook-block 2026-10-15T10:03:00.500Z": "devel",
		"injection 2026-10-15T10:00:00.500Z":  "v1.0.0",
		"skill 2026-10-15T10:02:00.500Z":      nil,
	}, got)
}

func TestUpdateIndexesEventsThatEntriesLack(t *testing.T) {
	root := t.TempDir()
	repository := filepath.Join(root, "w", "gateway")
	require.NoError(t, os.MkdirAll(filepath.Join(repository, ".git"), 0o700))
	projects := filepath.Join(root, "projects")
	line := func(entrypoint string, minute string, body string) string {
		return `{"cwd":"` + repository + `","entrypoint":"` + entrypoint + `","sessionId":"s1","timestamp":"2026-10-15T10:` + minute + `:00Z","uuid":"u` + minute + `",` + body + "}\n"
	}
	content := line("cli", "00", `"type":"assistant","message":{"content":[{"type":"tool_use","name":"Skill","input":{"skill":"checkpoint"}}]}`) +
		line("cli", "01", `"type":"assistant","message":{"content":[{"type":"tool_use","name":"Agent","input":{"description":"review ghp_abcdefghijklmnopqrstuvwxyz0123456789","prompt":"Read reviewers/bugs.md","subagent_type":"general-purpose"}}]}`) +
		line("cli", "02", `"type":"user","isMeta":true,"message":{"content":"Stop hook feedback:\nFiles changed this turn."}`) +
		line("sdk-ts", "03", `"type":"assistant","message":{"content":[{"type":"tool_use","name":"Skill","input":{"skill":"automated"}}]}`) +
		line("cli", "04", `"type":"user","isCompactSummary":true,"message":{"content":"continued"}`) +
		line("cli", "05", `"type":"user","message":{"content":"<command-name>/ghp_abcdefghijklmnopqrstuvwxyz0123456789</command-name>"}`)
	write(t, filepath.Join(projects, "-gateway", "s1.jsonl"), content)
	// The same lines archived a second time, as a transcript rewritten in place would be.
	write(t, filepath.Join(projects, "-gateway-copy", "s1.jsonl"), content)
	index := open(t, filepath.Join(root, "ele.db"))
	ownerMap := ownermap.OwnerMap{Owners: []string{"corp"}, Projects: map[string]string{"gateway": "corp"}}
	summary := update(t, index, projects, filepath.Join(root, "archive"), ownerMap)
	require.Equal(t, 5, summary.Events)

	events, total, err := index.Events(context.Background(), dto.EventQuery{})
	require.NoError(t, err)
	require.Equal(t, 5, total)
	require.Equal(t, []dto.Event{
		{Kind: "skill", Name: "checkpoint", Owner: "corp", Profile: "claude", Project: "gateway", Session: "s1", Source: "claude/-gateway/s1.jsonl.gz", Timestamp: "2026-10-15T10:00:00Z"},
		{Attributes: map[string]any{"description": "review [redacted:github]", "reviewers": []any{"bugs"}}, Kind: "agent", Name: "general-purpose", Owner: "corp", Profile: "claude", Project: "gateway", Session: "s1", Source: "claude/-gateway/s1.jsonl.gz", Timestamp: "2026-10-15T10:01:00Z"},
		{Attributes: map[string]any{"reason": "Files changed this turn."}, Kind: "hook-block", Name: "Stop", Owner: "corp", Profile: "claude", Project: "gateway", Session: "s1", Source: "claude/-gateway/s1.jsonl.gz", Timestamp: "2026-10-15T10:02:00Z"},
		{Kind: "compaction", Owner: "corp", Profile: "claude", Project: "gateway", Session: "s1", Source: "claude/-gateway/s1.jsonl.gz", Timestamp: "2026-10-15T10:04:00Z"},
		{Kind: "command", Name: "[redacted:github]", Owner: "corp", Profile: "claude", Project: "gateway", Session: "s1", Source: "claude/-gateway/s1.jsonl.gz", Timestamp: "2026-10-15T10:05:00Z"},
	}, events)

	events, total, err = index.Events(context.Background(), dto.EventQuery{Kind: "skill", Name: "checkpoint", Since: time.Date(2026, 10, 15, 0, 0, 0, 0, time.UTC)})
	require.NoError(t, err)
	require.Equal(t, 1, total)
	require.Len(t, events, 1)
	events, total, err = index.Events(context.Background(), dto.EventQuery{Limit: 2})
	require.NoError(t, err)
	require.Equal(t, 5, total)
	require.Equal(t, []string{"compaction", "command"}, []string{events[0].Kind, events[1].Kind}, "the newest two, oldest first")
	events, _, err = index.Events(context.Background(), dto.EventQuery{Since: time.Date(2026, 10, 15, 10, 5, 0, 0, time.UTC)})
	require.NoError(t, err)
	require.Len(t, events, 1)
	events, _, err = index.Events(context.Background(), dto.EventQuery{Since: time.Date(2026, 10, 15, 14, 4, 30, 0, time.FixedZone("UTC+4", 4*60*60))})
	require.NoError(t, err)
	require.Len(t, events, 1, "14:04:30 at UTC+4 is 10:04:30Z")
	events, _, err = index.Events(context.Background(), dto.EventQuery{Since: time.Date(2026, 10, 16, 0, 0, 0, 0, time.UTC)})
	require.NoError(t, err)
	require.Empty(t, events)

	require.NoError(t, index.Reset(context.Background()))
	_, total, err = index.Events(context.Background(), dto.EventQuery{})
	require.NoError(t, err)
	require.Zero(t, total)
}

func TestUpdateKeysEventsByLineAndPlace(t *testing.T) {
	root := t.TempDir()
	projects := filepath.Join(root, "projects")
	keyless := `{"type":"assistant","sessionId":"s1","timestamp":"2026-10-15T10:00:00Z","message":{"content":[{"type":"tool_use","name":"Skill","input":{"skill":"checkpoint"}}]}}` + "\n"
	twice := `{"type":"assistant","sessionId":"s1","timestamp":"2026-10-15T10:01:00Z","uuid":"u1","message":{"content":[{"type":"tool_use","name":"Skill","input":{"skill":"checkpoint"}},{"type":"tool_use","name":"Skill","input":{"skill":"checkpoint"}}]}}` + "\n"
	write(t, filepath.Join(projects, "-w", "s1.jsonl"), keyless+keyless+twice)
	index := open(t, filepath.Join(root, "ele.db"))
	summary := update(t, index, projects, filepath.Join(root, "archive"), ownermap.OwnerMap{})
	require.Equal(t, 4, summary.Events, "two lines without an id, and two calls on one line")
}

func TestUpdateNamesAToolErrorByItsCall(t *testing.T) {
	root := t.TempDir()
	projects := filepath.Join(root, "projects")
	transcript := filepath.Join(projects, "-w", "s1.jsonl")
	line := func(minute string, uuid string, body string) string {
		return `{"sessionId":"s1","timestamp":"2026-10-15T10:` + minute + `:00Z","uuid":"` + uuid + `",` + body + "}\n"
	}
	call := func(minute string, uuid string, command string) string {
		return line(minute, uuid, `"type":"assistant","message":{"content":[{"type":"tool_use","name":"Bash","input":{"command":"`+command+`"}}]}`)
	}
	edit := func(minute string, uuid string) string {
		return line(minute, uuid, `"type":"assistant","message":{"content":[{"type":"tool_use","name":"Edit","input":{"file_path":"/w/a.go","old_string":"`+uuid+`"}}]}`)
	}
	failure := func(minute string, uuid string, source string, text string) string {
		return line(minute, uuid, `"type":"user"`+source+`,"message":{"content":[{"type":"tool_result","is_error":true,"content":"`+text+`"}]}`)
	}
	long := "echo " + strings.Repeat("y", 400)
	write(t, transcript, call("00", "a1", "ele checkpoint log /w")+failure("01", "r1", `,"sourceToolAssistantUUID":"a1"`, "Exit code 2")+call("02", "a2", "ele checkpoint log /w"))
	index := open(t, filepath.Join(root, "ele.db"))
	update(t, index, projects, filepath.Join(root, "archive"), ownermap.OwnerMap{})
	// Resumed past the call: the second failure's call was indexed by the first sync.
	appendTo(t, transcript, failure("03", "r2", `,"sourceToolAssistantUUID":"a2"`, "Exit code 2 ghp_abcdefghijklmnopqrstuvwxyz0123456789")+call("04", "a3", "ele checkpoint log --help /w")+failure("05", "r3", "", "Exit code 1")+
		edit("06", "e1")+failure("07", "r4", `,"sourceToolAssistantUUID":"e1"`, "String to replace not found")+edit("08", "e2")+
		call("09", "b1", "echo first")+call("09", "b2", "echo sibling")+failure("10", "r5", `,"sourceToolAssistantUUID":"b1"`, "Exit code 1")+call("11", "b3", "echo first")+
		call("12", "c1", long)+failure("13", "r6", `,"sourceToolAssistantUUID":"c1"`, "Exit code 1")+call("14", "c2", long+"z")+
		call("15", "d1", "echo last")+failure("16", "r7", `,"sourceToolAssistantUUID":"d1"`, "Exit code 1"))
	update(t, index, projects, filepath.Join(root, "archive"), ownermap.OwnerMap{})

	events, _, err := index.Events(context.Background(), dto.EventQuery{Kind: "tool-error"})
	require.NoError(t, err)
	place := dto.Event{Kind: "tool-error", Profile: "claude", Session: "s1", Source: "claude/-w/s1.jsonl.gz"}
	at := func(minute string, name string, attributes map[string]any) dto.Event {
		event := place
		event.Attributes, event.Name, event.Timestamp = attributes, name, "2026-10-15T10:"+minute+":00Z"
		return event
	}
	require.Equal(t, []dto.Event{
		at("01", "Bash", map[string]any{"call": "Bash: ele checkpoint log /w", "callLine": "a1", "error": "Exit code 2", "retried": true}),
		at("03", "Bash", map[string]any{"call": "Bash: ele checkpoint log /w", "callLine": "a2", "error": "Exit code 2 [redacted:github]", "retried": false}),
		at("05", "", map[string]any{"error": "Exit code 1"}),
		at("07", "Edit", map[string]any{"call": "Edit: /w/a.go", "callLine": "e1", "error": "String to replace not found"}),
		at("10", "Bash", map[string]any{"call": "Bash: echo first", "callLine": "b1", "error": "Exit code 1", "retried": true}),
		at("13", "Bash", map[string]any{"call": "Bash: " + long[:300] + "…", "callLine": "c1", "error": "Exit code 1"}),
		at("16", "Bash", map[string]any{"call": "Bash: echo last", "callLine": "d1", "error": "Exit code 1"}),
	}, events)
}
