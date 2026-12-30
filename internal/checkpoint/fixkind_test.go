package checkpoint

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nicolaspearson/claude-ephant/internal/plan"
)

const (
	fixturePlan = `---
kind: plan
created: 2026-12-30
---

# fixture

## Context

- As of 2026-12-30: ` + "`internal/plan` `Parse`" + ` reads it

## Actions

### Build

Run the tests.

- [ ] first: build the thing
  - done when it builds

### Ship

Ship it.

- [ ] second: ship the thing
  - blocked: first
  - after: 2027-01-07
  - done when it ships

## Inbox

## Out of scope
`
	fixtureSpec = `---
kind: spec
created: 2026-12-30
---

# fixture spec

## Requirements

- R1: deliver it
  - done when it is delivered
  - plans: g/p

## Decisions

- D1: build it this way

## Open questions

- Q1: which way?
  - blocks: R1

## Plans

- g/p: the plan
  - deny: task deploy*

## Lockstep

- ship: g/p/a, n/q/b
`
	planPath = ".documentation/plans/fixture.md"
	specPath = ".documentation/specs/fixture.md"
)

func TestFreezeGoesOnOverAnUnreadableRecord(t *testing.T) {
	ticked, tick, err := plan.Ticked([]byte(fixturePlan), "first", "first", "built")
	require.NoError(t, err)
	root := project(t)
	out := t.TempDir()
	record, err := WritesFile(context.Background(), root, session)
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Dir(record), 0o700))
	require.NoError(t, os.WriteFile(record, []byte("{not json\n"), 0o600))
	writeFile(t, root, planPath, fixturePlan)
	freeze(t, root, FreezeOptions{OutDir: out, StartsRun: true}, planPath)
	writeFile(t, root, planPath, string(ticked))
	require.Contains(t, freeze(t, root, FreezeOptions{OutDir: out}, planPath), "; fixes: behaviour", "an unreadable record at the reviewed freeze")

	root = project(t)
	out = t.TempDir()
	writeFile(t, root, planPath, fixturePlan)
	freeze(t, root, FreezeOptions{OutDir: out, StartsRun: true}, planPath)
	writeFile(t, root, planPath, string(ticked))
	require.NoError(t, RecordWrite(context.Background(), root, session, recorded(0, tick)))
	record, err = WritesFile(context.Background(), root, session)
	require.NoError(t, err)
	appended, err := os.OpenFile(record, os.O_APPEND|os.O_WRONLY, 0o600)
	require.NoError(t, err)
	_, err = appended.WriteString("{not json\n")
	require.NoError(t, err)
	require.NoError(t, appended.Close())
	require.Contains(t, freeze(t, root, FreezeOptions{OutDir: out}, planPath), "; fixes: behaviour", "a record unreadable past a recorded tick replays none of it")
}

func TestFreezePrintsTheFixKindAndStoresIt(t *testing.T) {
	root := project(t)
	out := t.TempDir()
	run, err := RunFile(context.Background(), root, session)
	require.NoError(t, err)
	paths := []string{"CLAUDE.md", "docs/page.md", "main.go"}
	writeFile(t, root, "CLAUDE.md", "Old rule.\n")
	writeFile(t, root, "docs/page.md", "# Page\n\nOld words.\n")
	writeFile(t, root, "main.go", "package main // one\n")
	freeze(t, root, FreezeOptions{OutDir: out, StartsRun: true}, paths...)

	writeFile(t, root, "docs/page.md", "# Page\n\nNew words.\n")
	require.Contains(t, freeze(t, root, FreezeOptions{OutDir: out}, paths...), "; fixes: wording")
	require.Equal(t, fixWording, storedKind(t, run))

	writeFile(t, root, "CLAUDE.md", "New rule.\n")
	require.Contains(t, freeze(t, root, FreezeOptions{OutDir: out}, paths...), "; fixes: behaviour", "both kinds, the behaviour path sorting first")
	require.Equal(t, fixBehaviour, storedKind(t, run))

	writeFile(t, root, "CLAUDE.md", "Old rule.\n")
	writeFile(t, root, "main.go", "package main // two\n")
	require.Contains(t, freeze(t, root, FreezeOptions{OutDir: out}, paths...), "; fixes: behaviour", "both kinds, the behaviour path sorting last")

	writeFile(t, root, "docs/page.md", "# Page\n\nOld words.\n")
	writeFile(t, root, "main.go", "package main // one\n")
	require.NotContains(t, freeze(t, root, FreezeOptions{OutDir: out}, paths...), "fixes:")
	require.Empty(t, storedKind(t, run), "nothing moved stores no kind")
}

func TestFreezeTakesARecordedTickAsWordingOnlyAfterTheReviewedFreeze(t *testing.T) {
	ticked, tick, err := plan.Ticked([]byte(fixturePlan), "first", "first", "built")
	require.NoError(t, err)
	for name, frozen := range map[string][]string{
		"a plan the reviewed freeze did not": {"main.go"},
		"a plan the reviewed freeze named":   {planPath, "main.go"},
	} {
		t.Run(name, func(t *testing.T) {
			root := project(t)
			out := t.TempDir()
			writeFile(t, root, planPath, fixturePlan)
			runGit(t, root, "add", planPath)
			runGit(t, root, "commit", "-qm", "plan")
			writeFile(t, root, planPath, fixturePlan+"\n")
			writeFile(t, root, "main.go", "package main // one\n")
			freeze(t, root, FreezeOptions{OutDir: out, StartsRun: true}, frozen...)

			writeFile(t, root, planPath, string(ticked)+"\n")
			require.NoError(t, RecordWrite(context.Background(), root, session, recorded(0, tick)))
			require.Contains(t, freeze(t, root, FreezeOptions{OutDir: out}, planPath, "main.go"), "; fixes: wording")
		})
	}

	root := project(t)
	out := t.TempDir()
	writeFile(t, root, planPath, fixturePlan)
	writeFile(t, root, "main.go", "package main // one\n")
	require.NoError(t, RecordWrite(context.Background(), root, session, recorded(0, tick)))
	freeze(t, root, FreezeOptions{OutDir: out, StartsRun: true}, planPath, "main.go")
	writeFile(t, root, planPath, string(ticked))
	require.Contains(t, freeze(t, root, FreezeOptions{OutDir: out}, planPath, "main.go"), "; fixes: behaviour", "a write recorded before the reviewed freeze is no cover for a hand tick after it")
}

func TestPathFixKind(t *testing.T) {
	ticked, tick, err := plan.Ticked([]byte(fixturePlan), "first", "first", "built")
	require.NoError(t, err)
	blocked, block, err := plan.Block([]byte(fixturePlan), "first", []string{"third"}, "")
	require.NoError(t, err)
	unblocked, unblock, err := plan.Unblock([]byte(fixturePlan), "second", nil)
	require.NoError(t, err)
	handTicked, handTick, err := plan.Ticked([]byte(replaced(t, fixturePlan, "  - done when it builds", "  - after: 2027-02-01\n  - done when it builds")), "first", "first", "built")
	require.NoError(t, err)
	undo := StatusWrite{Item: tick.Item, ItemAfter: tick.ItemBefore, ItemBefore: tick.ItemAfter, Plan: planPath, Sequence: 2, Undoes: 1}
	planEdit := func(old string, new string) string { return replaced(t, fixturePlan, old, new) }
	specEdit := func(old string, new string) string { return replaced(t, fixtureSpec, old, new) }
	crlf := func(content string) string { return strings.ReplaceAll(content, "\n", "\r\n") }
	design := "# Design\n\nkind: spec\n\nOld words.\n"
	for _, row := range []struct {
		after     string
		afterLink bool
		before    string
		name      string
		path      string
		want      fixKind
		writes    []StatusWrite
	}{
		{name: "AGENTS.md", path: "AGENTS.md", before: "Old words.\n", after: "New words.\n", want: fixBehaviour},
		{name: "CLAUDE.md", path: "CLAUDE.md", before: "Old words.\n", after: "New words.\n", want: fixBehaviour},
		{name: "CONTRIBUTING.md", path: "CONTRIBUTING.md", before: "Old words.\n", after: "New words.\n", want: fixWording},
		{name: "a code fix", path: "internal/plan/plan.go", before: "package plan\n", after: "package plan // fixed\n", want: fixBehaviour},
		{name: "a deleted or renamed-from plan", path: planPath, before: fixturePlan, want: fixBehaviour},
		{name: "a deleted or renamed-from spec", path: specPath, before: fixtureSpec, want: fixBehaviour},
		{name: "a design spec with no front matter", path: ".documentation/specs/design.md", before: design, after: strings.Replace(design, "Old", "New", 1), want: fixWording},
		{name: "a docs page", path: "docs/page.md", before: "Old words.\n", after: "New words.\n", want: fixWording},
		{name: "a hand edit to a blocked: line beside a recorded tick", path: planPath, before: fixturePlan, after: replaced(t, string(ticked), "blocked: first", "blocked: first; later"), writes: []StatusWrite{recorded(1, tick)}, want: fixBehaviour},
		{name: "a hand edit to an item a recorded write then rewrote", path: planPath, before: fixturePlan, after: string(handTicked), writes: []StatusWrite{recorded(1, handTick)}, want: fixBehaviour},
		{name: "a malformed item line added to a plan", path: planPath, before: fixturePlan, after: planEdit("## Inbox", "* [ ] third: a starred item\n\n## Inbox"), want: fixBehaviour},
		{name: "a nested README.md", path: "plugin/README.md", before: "Old words.\n", after: "New words.\n", want: fixBehaviour},
		{name: "a non-Markdown file under .documentation", path: ".documentation/data.json", before: "{}\n", after: "[]\n", want: fixBehaviour},
		{name: "a non-Markdown file under docs", path: "docs/data.txt", before: "Old words.\n", after: "New words.\n", want: fixBehaviour},
		{name: "a page whose front matter names another kind", path: ".documentation/research/r.md", before: "---\nkind: research\n---\nOld words.\n", after: "---\nkind: research\n---\nNew words.\n", want: fixWording},
		{name: "a path a plan cites", path: planPath, before: fixturePlan, after: planEdit("`internal/plan`", "`internal/spec`"), want: fixWording},
		{name: "a plan item's done-when text", path: planPath, before: fixturePlan, after: planEdit("done when it builds", "done when it builds clean"), want: fixWording},
		{name: "a plan unparsable before and after", path: planPath, before: planEdit("## Actions", "## Steps"), after: replaced(t, planEdit("## Actions", "## Steps"), "build the thing", "make the thing"), want: fixBehaviour},
		{name: "a plan with CRLF line endings ticked by hand", path: planPath, before: crlf(fixturePlan), after: crlf(string(ticked)), want: fixBehaviour},
		{name: "a plan with a BOM ticked by hand", path: planPath, before: "\ufeff" + fixturePlan, after: "\ufeff" + string(ticked), want: fixBehaviour},
		{name: "a plan's after: line", path: planPath, before: fixturePlan, after: planEdit("2027-01-07", "2027-01-08"), want: fixBehaviour},
		{name: "a plan's blocked: line by hand", path: planPath, before: fixturePlan, after: string(blocked), want: fixBehaviour},
		{name: "a plan's blocked: line removed by hand", path: planPath, before: fixturePlan, after: string(unblocked), want: fixBehaviour},
		{name: "a plan's blocked: reason", path: planPath, before: fixturePlan, after: planEdit("blocked: first", "blocked: first; waits on review"), want: fixBehaviour},
		{name: "a plan's checkbox by hand", path: planPath, before: fixturePlan, after: string(ticked), want: fixBehaviour},
		{name: "a plan's front matter", path: planPath, before: fixturePlan, after: planEdit("created: 2026-12-30", "created: 2026-12-29"), want: fixBehaviour},
		{name: "a plan's group heading", path: planPath, before: fixturePlan, after: planEdit("### Build", "### Make"), want: fixBehaviour},
		{name: "a plan's group heading added with no item", path: planPath, before: fixturePlan, after: planEdit("## Inbox", "### Later\n\nLater.\n\n## Inbox"), want: fixBehaviour},
		{name: "a plan's kebab name", path: planPath, before: fixturePlan, after: planEdit("first: build", "start: build"), want: fixBehaviour},
		{name: "a plan's kind: front matter broken", path: planPath, before: fixturePlan, after: planEdit("kind: plan", "kind plan"), want: fixBehaviour},
		{name: "a plan's kind: front matter removed", path: planPath, before: fixturePlan, after: planEdit("kind: plan\n", ""), want: fixBehaviour},
		{name: "a plan's unreadable after: line", path: planPath, before: planEdit("2027-01-07", "soon"), after: planEdit("2027-01-07", "later"), want: fixBehaviour},
		{name: "a recorded block --remove", path: planPath, before: fixturePlan, after: string(unblocked), writes: []StatusWrite{recorded(1, unblock)}, want: fixWording},
		{name: "a recorded blocked: line", path: planPath, before: fixturePlan, after: string(blocked), writes: []StatusWrite{recorded(1, block)}, want: fixWording},
		{name: "a recorded tick", path: planPath, before: fixturePlan, after: string(ticked), writes: []StatusWrite{recorded(1, tick)}, want: fixWording},
		{name: "a recorded tick and its --undo", path: planPath, before: fixturePlan, after: fixturePlan, writes: []StatusWrite{recorded(1, tick), undo}, want: fixWording},
		{name: "a recorded tick on another plan", path: planPath, before: fixturePlan, after: string(ticked), writes: []StatusWrite{{Item: tick.Item, ItemAfter: tick.ItemAfter, ItemBefore: tick.ItemBefore, Plan: ".documentation/plans/other.md", Sequence: 1}}, want: fixBehaviour},
		{name: "a reference file", path: "plugin/reference/asking.md", before: "Old words.\n", after: "New words.\n", want: fixBehaviour},
		{name: "a spec decision's words", path: specPath, before: fixtureSpec, after: specEdit("this way", "that way"), want: fixWording},
		{name: "a spec unparsable before and after", path: specPath, before: specEdit("## Requirements", "## Needs"), after: replaced(t, specEdit("## Requirements", "## Needs"), "this way", "that way"), want: fixBehaviour},
		{name: "a spec with a malformed plans: entry added", path: specPath, before: fixtureSpec, after: specEdit("plans: g/p", "plans: g/p, G/P"), want: fixBehaviour},
		{name: "a spec's Lockstep member", path: specPath, before: fixtureSpec, after: specEdit("n/q/b", "n/q/c"), want: fixBehaviour},
		{name: "a spec's Plans entry", path: specPath, before: fixtureSpec, after: specEdit("- g/p: the plan", "- g/q: the plan"), want: fixBehaviour},
		{name: "a spec's blocks: line", path: specPath, before: fixtureSpec, after: specEdit("blocks: R1", "blocks: D1"), want: fixBehaviour},
		{name: "a spec's deny: line", path: specPath, before: fixtureSpec, after: specEdit("deny: task deploy*", "deny: none"), want: fixBehaviour},
		{name: "a spec's front matter", path: specPath, before: fixtureSpec, after: specEdit("created: 2026-12-30", "created: 2026-12-29"), want: fixBehaviour},
		{name: "a spec's id", path: specPath, before: fixtureSpec, after: specEdit("- D1:", "- D2:"), want: fixBehaviour},
		{name: "a spec's kind: front matter removed", path: specPath, before: fixtureSpec, after: specEdit("kind: spec\n", ""), want: fixBehaviour},
		{name: "a spec's plans: line", path: specPath, before: fixtureSpec, after: specEdit("plans: g/p", "plans: g/p, n/q"), want: fixBehaviour},
		{name: "a symlink", path: "docs/link.md", before: "Old words.\n", afterLink: true, want: fixBehaviour},
		{name: "a tick undone by hand after it was recorded", path: planPath, before: fixturePlan, after: fixturePlan, writes: []StatusWrite{recorded(1, tick)}, want: fixBehaviour},
		{name: "an added docs page", path: "docs/new.md", after: "New words.\n", want: fixWording},
		{name: "an added or renamed-to plan", path: planPath, after: fixturePlan, want: fixBehaviour},
		{name: "an added or renamed-to spec", path: specPath, after: fixtureSpec, want: fixBehaviour},
		{name: "an agent file", path: "plugin/agents/explorer.md", before: "Old words.\n", after: "New words.\n", want: fixBehaviour},
		{name: "an item moved to another group", path: planPath, before: fixturePlan, after: replaced(t, planEdit("### Ship\n\nShip it.\n\n", ""), "## Inbox", "### Ship\n\nShip it.\n\n## Inbox"), want: fixBehaviour},
		{name: "an unparsable plan", path: planPath, before: fixturePlan, after: planEdit("## Actions", "## Steps"), want: fixBehaviour},
		{name: "an unparsable spec", path: specPath, before: fixtureSpec, after: specEdit("## Requirements", "## Needs"), want: fixBehaviour},
		{name: "skill text", path: "plugin/skills/plan/SKILL.md", before: "Old words.\n", after: "New words.\n", want: fixBehaviour},
		{name: "the root CHANGELOG.md", path: "CHANGELOG.md", before: "Old words.\n", after: "New words.\n", want: fixBehaviour},
		{name: "the root README.md", path: "README.md", before: "Old words.\n", after: "New words.\n", want: fixWording},
	} {
		t.Run(row.name, func(t *testing.T) {
			after := fixSide{content: []byte(row.after), link: row.afterLink}
			require.Equal(t, row.want, pathFixKind(row.path, fixSide{content: []byte(row.before)}, after, row.writes))
		})
	}
}

func TestReadSideTakesALinkAsALink(t *testing.T) {
	staging := t.TempDir()
	require.NoError(t, os.Symlink("target.md", filepath.Join(staging, "link.md")))
	side, err := readSide(staging, "link.md")
	require.NoError(t, err)
	require.True(t, side.link)
	side, err = readSide(staging, devNull)
	require.NoError(t, err)
	require.Equal(t, fixSide{}, side)
}

func recorded(sequence int, write plan.Write) StatusWrite {
	record := StatusWrite{Item: write.Item, ItemAfter: write.ItemAfter, ItemBefore: write.ItemBefore, Plan: planPath, Sequence: sequence}
	for _, change := range write.Changes {
		record.Changes = append(record.Changes, FieldChange{After: change.After, Before: change.Before, Field: change.Field})
	}
	return record
}

func replaced(t *testing.T, content string, old string, new string) string {
	t.Helper()
	require.Contains(t, content, old)
	return strings.Replace(content, old, new, 1)
}

func storedKind(t *testing.T, run string) fixKind {
	t.Helper()
	kind, err := readFixKind(run)
	require.NoError(t, err)
	return kind
}
