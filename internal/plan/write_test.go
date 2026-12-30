package plan

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const writePlan = `---
kind: plan
---

## Actions

- [ ] parser: Parser
      across two lines
  - done when it parses
- [ ] wire: Wire
  - blocked: parser,
    start; needs both
  - done when wired
- [ ] start: Start
  - done when started
- [ ] Close
`

func TestBlockMergesNamesIntoAWrappedLineKeepingItsReason(t *testing.T) {
	edited, write, err := Block([]byte(writePlan), "wire", []string{"start", "other/item"}, "and the other")
	require.NoError(t, err)
	require.Contains(t, string(edited), "- [ ] wire: Wire\n  - blocked: parser, start, other/item; needs both; and the other\n  - done when wired\n")
	require.Equal(t, []Change{{After: "  - blocked: parser, start, other/item; needs both; and the other", Before: "  - blocked: parser,\n    start; needs both", Field: "blocked"}}, write.Changes)
	require.Equal(t, "- [ ] wire: Wire\n  - blocked: parser,\n    start; needs both\n  - done when wired", write.ItemBefore)
	require.Equal(t, "- [ ] wire: Wire\n  - blocked: parser, start, other/item; needs both; and the other\n  - done when wired", write.ItemAfter)
}

func TestBlockRefusesProseThatReadsAsNamesAndANameItCannotRead(t *testing.T) {
	for reason, refusal := range map[string]string{
		"":                   "give names to block on, or a reason",
		"start":              `reason "start" would read as a list of item names; give them as names`,
		"vendor, then us":    `reason "vendor, then us" would read as a list of item names; give them as names`,
		"waiting on\nvendor": "a blocked: line is one line of names and reason",
	} {
		_, _, err := Block([]byte(writePlan), "parser", nil, reason)
		require.EqualError(t, err, refusal)
	}
	_, _, err := Block([]byte(writePlan), "parser", []string{"start"}, "first\n- [ ] c: injected")
	require.EqualError(t, err, "a blocked: line is one line of names and reason")
	_, _, err = Block([]byte(writePlan), "parser", []string{"Not A Name"}, "")
	require.EqualError(t, err, `"Not A Name" is not an item name, <plan>/<item> or <project>/<plan>/<item>`)
	_, _, err = Block([]byte(writePlan), "missing", []string{"start"}, "")
	require.EqualError(t, err, "no item named missing")
}

func TestBlockWritesANewLineBeforeTheDoneWhen(t *testing.T) {
	edited, _, err := Block([]byte(writePlan), "parser", []string{"start"}, "")
	require.NoError(t, err)
	require.Contains(t, string(edited), "      across two lines\n  - blocked: start\n  - done when it parses\n")

	edited, _, err = Block([]byte(writePlan), "parser", nil, "waiting on the vendor")
	require.NoError(t, err)
	require.Contains(t, string(edited), "      across two lines\n  - blocked: waiting on the vendor\n  - done when it parses\n")
}

func TestInboxAddsADatedEntryAndUninboxedTakesItBack(t *testing.T) {
	edited, write, err := Inbox([]byte(writePlan), time.Date(2026, 10, 21, 9, 0, 0, 0, time.Local), "from a test: rename a flag")
	require.NoError(t, err)
	require.Equal(t, writePlan+"\n## Inbox\n\n- 2026-10-21, from a test: rename a flag\n", string(edited))
	require.Equal(t, []Change{{After: "- 2026-10-21, from a test: rename a flag", Field: "inbox"}}, write.Changes)

	reverted, err := Uninboxed(edited, "- 2026-10-21, from a test: rename a flag")
	require.NoError(t, err)
	require.Equal(t, writePlan+"\n## Inbox\n", string(reverted))
	_, err = Uninboxed(reverted, "- 2026-10-21, from a test: rename a flag")
	require.EqualError(t, err, `## Inbox holds no line "- 2026-10-21, from a test: rename a flag"`)

	twice := "## Inbox\n\n- 2026-10-21, same\n- 2026-10-20, between\n- 2026-10-21, same\n"
	reverted, err = Uninboxed([]byte("---\nkind: plan\n---\n\n## Actions\n\n- [ ] Close\n\n"+twice), "- 2026-10-21, same")
	require.NoError(t, err)
	require.True(t, strings.HasSuffix(string(reverted), "## Inbox\n\n- 2026-10-21, same\n- 2026-10-20, between\n"), string(reverted))
}

func TestProgressReplacesTheEarlierNextLineAndLeavesItsAsOf(t *testing.T) {
	day := time.Date(2026, 10, 21, 9, 0, 0, 0, time.Local)
	edited, _, err := Progress([]byte(writePlan), "start", day, "read the code", "write the test")
	require.NoError(t, err)
	require.Contains(t, string(edited), "- [ ] start: Start\n  - done when started\n  - as of 2026-10-21: read the code\n  - next: write the test\n- [ ] Close\n")

	_, _, err = Progress(edited, "start", day.AddDate(0, 0, 1), "wrote the test,\nred", "make it green")
	require.EqualError(t, err, "progress needs one line of what was done and one of what is next")
	edited, write, err := Progress(edited, "start", day.AddDate(0, 0, 1), "wrote the test", "make it green")
	require.NoError(t, err)
	require.Contains(t, string(edited), "  - done when started\n  - as of 2026-10-21: read the code\n  - as of 2026-10-22: wrote the test\n  - next: make it green\n- [ ] Close\n")
	require.Equal(t, []Change{
		{Before: "  - next: write the test", Field: "next"},
		{After: "  - as of 2026-10-22: wrote the test", Field: "as of"},
		{After: "  - next: make it green", Field: "next"},
	}, write.Changes)
}

func TestRevertPutsTheItemBackOnlyWhileItIsAsWritten(t *testing.T) {
	edited, write, err := Ticked([]byte(writePlan), "start", "start", "the test passes")
	require.NoError(t, err)
	reverted, err := Revert(edited, "start", write.ItemBefore, write.ItemAfter)
	require.NoError(t, err)
	require.Equal(t, writePlan, string(reverted))

	moved := []byte(string(edited[:len(edited)-len("- [ ] Close\n")]) + "  - as of 2026-10-21: edited by hand\n- [ ] Close\n")
	_, err = Revert(moved, "start", write.ItemBefore, write.ItemAfter)
	require.EqualError(t, err, "start changed since its last recorded write; put it back by hand from:\n- [ ] start: Start\n  - done when started")
}

func TestStatusLinesInFormDrawNoWarning(t *testing.T) {
	now := time.Date(2026, 10, 21, 12, 0, 0, 0, time.Local)
	content := "---\nkind: plan\n---\n\n## Actions\n\n" +
		"- [x] parser: Parser\n  - asserted in the parser commit, at the unit\n    boundary: it parses\n" +
		"- [x] wire: Wire\n  - asserted at 148dbb6: it wires\n" +
		"- [ ] start: Start\n  - as of 2026-10-20: a dated note alone\n  - as of 2026-10-21: read the code\n    across two lines\n  - next: write the test\n  - done when started\n" +
		"- [ ] Close\n\n## Inbox\n\n- 2026-10-21, from a test: rename a flag\n"
	parsed, err := Parse([]byte(content))
	require.NoError(t, err)
	require.Empty(t, parsed.Resolve(now, nil).Check(now))
}

func TestStatusLinesOutOfFormEachDrawAWarning(t *testing.T) {
	now := time.Date(2026, 10, 21, 12, 0, 0, 0, time.Local)
	plan := func(body string) string {
		return "---\nkind: plan\n---\n\n## Actions\n\n" + body + "- [ ] Close\n"
	}
	for name, test := range map[string]struct {
		content string
		warning Warning
	}{
		"a blocked: line that is not a list": {
			content: plan("- [ ] parser: Parser\n  - done when it parses\n  - blocked: wire start, other\n- [ ] wire: Wire\n  - done when wired\n- [ ] start: Start\n  - done when started\n"),
			warning: Warning{Line: 9, Text: `parser: blocked: "wire start, other" is not a list of item names; it holds an open item until fixed`},
		},
		"a next: line after a blocked: line": {
			content: plan("- [ ] parser: Parser\n  - done when it parses\n  - blocked: wire\n  - next: read the code\n- [ ] wire: Wire\n  - done when wired\n"),
			warning: Warning{Line: 10, Text: "parser: next: follows no as of <date>: line; ele plan progress writes the pair"},
		},
		"a next: line after an as of with a comma": {
			content: plan("- [ ] parser: Parser\n  - done when it parses\n  - as of 2026-10-20, from a probe: it reads\n  - next: read the code\n"),
			warning: Warning{Line: 10, Text: "parser: next: follows no as of <date>: line; ele plan progress writes the pair"},
		},
		"a next: line under the checkbox": {
			content: plan("- [ ] parser: Parser\n      across two lines\n  - next: read the code\n  - done when it parses\n"),
			warning: Warning{Line: 9, Text: "parser: next: follows no as of <date>: line; ele plan progress writes the pair"},
		},
		"a tick line with no colon": {
			content: plan("- [x] parser: Parser\n  - asserted in the parser commit, it parses\n"),
			warning: Warning{Line: 8, Text: "parser: tick line does not read asserted <where>: <claim>; ele plan tick writes one"},
		},
		"a tick line with no where": {
			content: plan("- [x] parser: Parser\n  - asserted: it parses\n"),
			warning: Warning{Line: 8, Text: "parser: tick line does not read asserted <where>: <claim>; ele plan tick writes one"},
		},
		"an inbox line with a date that does not parse": {
			content: plan("- [ ] parser: Parser\n  - done when it parses\n") + "\n## Inbox\n\n- 2026-13-40, from a test: rename\n",
			warning: Warning{Line: 13, Text: "inbox item has no date; lead it with the date and where it came from"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			parsed, err := Parse([]byte(test.content))
			require.NoError(t, err)
			require.Contains(t, parsed.Resolve(now, nil).Check(now), test.warning)
		})
	}
}

func TestTickedWritesTheTickLineAndRefusesATickedItem(t *testing.T) {
	edited, write, err := Ticked([]byte(writePlan), "parser", "wire", "it parses, at the unit boundary")
	require.NoError(t, err)
	require.Contains(t, string(edited), "- [x] parser: Parser\n      across two lines\n  - done when it parses\n  - asserted in the wire commit: it parses, at the unit boundary\n- [ ] wire")
	require.Equal(t, []Change{
		{After: "- [x] parser: Parser", Before: "- [ ] parser: Parser", Field: "checkbox"},
		{After: "  - asserted in the wire commit: it parses, at the unit boundary", Field: "tick"},
	}, write.Changes)

	_, _, err = Ticked(edited, "parser", "parser", "again")
	require.EqualError(t, err, "parser is already ticked")
	_, _, err = Ticked([]byte(writePlan), "start", "start", "")
	require.EqualError(t, err, "a tick claim is one line of what was asserted, at which boundary")
	_, _, err = Ticked([]byte(writePlan), "start", "plan/start", "it starts")
	require.EqualError(t, err, `commit "plan/start" is not an item name`)
}

func TestUnblockDropsNamesAndDeletesALineOnceItsLastGoes(t *testing.T) {
	edited, write, err := Unblock([]byte(writePlan), "wire", []string{"parser"})
	require.NoError(t, err)
	require.Contains(t, string(edited), "- [ ] wire: Wire\n  - blocked: start; needs both\n  - done when wired\n")
	require.Equal(t, []Change{{After: "  - blocked: start; needs both", Before: "  - blocked: parser,\n    start; needs both", Field: "blocked"}}, write.Changes)

	edited, _, err = Unblock(edited, "wire", []string{"start"})
	require.NoError(t, err)
	require.Contains(t, string(edited), "- [ ] wire: Wire\n  - done when wired\n")

	edited, _, err = Unblock([]byte(writePlan), "wire", nil)
	require.NoError(t, err)
	require.Contains(t, string(edited), "- [ ] wire: Wire\n  - done when wired\n")

	_, _, err = Unblock([]byte(writePlan), "wire", []string{"other"})
	require.EqualError(t, err, "wire is not blocked on other")
	_, _, err = Unblock([]byte(writePlan), "start", nil)
	require.EqualError(t, err, "start has no blocked: line")
}
