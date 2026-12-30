package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf16"

	"github.com/stretchr/testify/require"

	"github.com/nicolaspearson/claude-ephant/internal/notes"
	ledger "github.com/nicolaspearson/claude-ephant/internal/run"
)

var notesNow = time.Date(2026, 11, 15, 12, 0, 0, 0, time.Local)

func TestFitListShortensThenCountsAndNeverCutsTheCount(t *testing.T) {
	more := func(hidden int, listed bool) string {
		if !listed {
			return "none\n"
		}
		return fmt.Sprintf("+%d\n", hidden)
	}
	whole := []string{"aaaaaaaaaa\n", "bbbbbbbbbb\n", "c\n"}
	brief := []string{"a\n", "b\n", "C\n"}
	fit := func(brief []string, extra int, room int) (string, bool) {
		return fitList("H\n", whole, brief, extra, more, room)
	}

	text, cut := fit(brief, 0, 100)
	require.Equal(t, "H\naaaaaaaaaa\nbbbbbbbbbb\nc\n", text)
	require.False(t, cut)
	text, cut = fit(brief, 0, utf16Units("H\naaaaaaaaaa\nb\n+1\n"))
	require.Equal(t, "H\naaaaaaaaaa\nb\nC\n", text, "an entry after a shortened one is short too, though it fits whole")
	require.True(t, cut, "a shortened entry is a cut")
	text, cut = fit(nil, 0, utf16Units("H\naaaaaaaaaa\n+2\n"))
	require.Equal(t, "H\naaaaaaaaaa\n+2\n", text, "with no short form the rest is counted")
	require.True(t, cut)
	text, cut = fit(nil, 4, 100)
	require.Equal(t, "H\naaaaaaaaaa\nbbbbbbbbbb\nc\n+4\n", text, "entries never offered are counted")
	require.True(t, cut)
	text, _ = fit(brief, 0, 0)
	require.Equal(t, "H\nnone\n", text, "the header and count are never cut")
}

func TestHandoffSectionListsALoneHandoffTooLongToShowOnce(t *testing.T) {
	dataDirectory := t.TempDir()
	lone := notes.Note{Body: strings.Repeat("Next: a long task. ", 40), Date: "2026-12-10", ID: "20261210-000001", Kind: notes.KindHandoff, Owner: "corp", Project: "gateway", Scope: notes.ScopeProject}
	_, err := notes.Write(filepath.Join(dataDirectory, "notes"), lone)
	require.NoError(t, err)

	section, listed, cut := handoffSection(dataDirectory, []notes.Note{lone}, notesNow, false, 200)
	require.Equal(t, "1 handoff from ele, pending until picked or dropped:\n- note 20261210-000001 of 2026-12-10; ele handoff list shows it\n", section)
	require.True(t, listed, "asked about, as a listed one is")
	require.True(t, cut)
	content, err := os.ReadFile(filepath.Join(dataDirectory, "notes", "corp", lone.ID+".md"))
	require.NoError(t, err)
	require.NotContains(t, string(content), "shown:", "not marked shown while unread")

	section, listed, _ = handoffSection(dataDirectory, []notes.Note{lone}, notesNow, false, blockBudget)
	require.True(t, strings.HasPrefix(section, "Handoff from ele, note 20261210-000001 of 2026-12-10, shown once:\n"), section)
	require.False(t, listed)
}

func TestHandoffSectionShortensOlderHandoffsBeforeCountingThem(t *testing.T) {
	pending := []notes.Note{
		{Body: "Newest next task.", ID: "20261210-000003", Kind: notes.KindHandoff},
		{Body: strings.Repeat("Middle next task. ", 9), ID: "20261210-000002", Kind: notes.KindHandoff},
		{Body: strings.Repeat("Older next task. ", 9), ID: "20261210-000001", Kind: notes.KindHandoff},
		{Body: strings.Repeat("Oldest next task. ", 9), ID: "20261210-000000", Kind: notes.KindHandoff},
	}
	header := "4 handoffs from ele, newest first, each pending until picked or dropped:\n"
	whole := "- note 20261210-000003 of :\n  Newest next task.\n"
	brief := "- note 20261210-000002 of ; ele handoff list shows it\n"
	counted := "+2 more handoffs not shown; ele handoff list shows every one.\n"

	section, listed, cut := handoffSection("", pending, notesNow, true, blockBudget)
	require.Contains(t, section, "- note 20261210-000000 of :\n  "+strings.TrimSpace(strings.Repeat("Oldest next task. ", 9))+"\n", "room for all shows all whole")
	require.True(t, listed)
	require.False(t, cut)
	section, _, cut = handoffSection("", pending, notesNow, true, utf16Units(header+whole+brief+counted))
	require.Equal(t, header+whole+brief+counted, section)
	require.True(t, cut)
	section, _, _ = handoffSection("", pending, notesNow, true, 0)
	require.Equal(t, header+"None shown for room; ele handoff list shows every one.\n", section, "the header and count are never cut")
}

func TestPlanSectionFitsALonePlanByCuttingItsBody(t *testing.T) {
	home := recallFixture(t)
	gateway := filepath.Join(home, "w", "corp", "gateway")
	t.Chdir(gateway)
	path := ".documentation/plans/a-plan-whose-next-item-fills-its-body-budget.md"
	writeFile(t, filepath.Join(gateway, path), "---\nkind: plan\n---\n\n## Actions\n\n- [x] first: First\n- [ ] second: Second\n"+strings.Repeat("  - done when it holds across every case the plan names, measured\n", 60))
	output, code := runCommand(t, "plan", "start", path)
	require.Equal(t, 0, code, output)

	var all []notes.Note
	all, _, err := notes.ReadFor(filepath.Join(home, "data", "notes"), "corp")
	require.NoError(t, err)
	section, _ := planSection(context.Background(), all, "gateway", filepath.Join(home, "data", "notes"), "startup", 2000)
	require.True(t, strings.HasPrefix(section, "Active plan from ele:\nPlan "+path+": "), "the body is cut, not the view: %s", section)
	require.LessOrEqual(t, utf16Units(section), 2000-utf16Units("Ask the user whether to work this plan before starting anything; /ele:plan, which the user runs, picks it up.\n"))
	instruction := utf16Units("Ask the user whether to work this plan before starting anything; /ele:plan, which the user runs, picks it up.\n")
	full, _ := planSection(context.Background(), all, "gateway", filepath.Join(home, "data", "notes"), "startup", blockBudget)
	room := utf16Units(full) + instruction - 5
	section, _ = planSection(context.Background(), all, "gateway", filepath.Join(home, "data", "notes"), "startup", room)
	require.True(t, strings.HasPrefix(section, "Active plan from ele:\nPlan "), "an overrun inside one body line still cuts the body: %s", section)
	require.LessOrEqual(t, utf16Units(section), room-instruction)
	section, _ = planSection(context.Background(), all, "gateway", filepath.Join(home, "data", "notes"), "startup", 150)
	require.Equal(t, "Active plan from ele: "+path+"; ele plan show "+path+" prints it.\n", section, "a room too small for any view names the command")
}

func TestRotateSyncLogKeepsOneFullLogAside(t *testing.T) {
	dataDirectory := t.TempDir()
	path := filepath.Join(dataDirectory, "sync.log")
	writeFile(t, path, "short\n")

	require.NoError(t, rotateSyncLog(path))
	require.FileExists(t, path, "a log under the cap stays")
	require.NoFileExists(t, path+".1")

	full := strings.Repeat("x", syncLogCap-1) + "\n"
	writeFile(t, path, full)
	writeFile(t, path+".1", "older\n")
	require.NoError(t, rotateSyncLog(path))
	require.NoFileExists(t, path)
	content, err := os.ReadFile(path + ".1")
	require.NoError(t, err)
	require.Equal(t, full, string(content), "one kept, the older one replaced")

	require.NoError(t, rotateSyncLog(path), "no log is nothing to rotate")
}

func TestRunSessionStartColoursOnlyTheUsersCopyUnlessColourIsOff(t *testing.T) {
	home := recallFixture(t)
	t.Setenv("NO_COLOR", "")
	gateway := filepath.Join(home, "w", "corp", "gateway")
	t.Chdir(gateway)
	writeFile(t, filepath.Join(gateway, "build.md"), "---\nkind: plan\n---\n\n## Actions\n\n- [x] Parser\n- [ ] Start \033[31mblock\n\n## Inbox\n")
	output, code := runCommand(t, "plan", "start", "build.md")
	require.Equal(t, 0, code, output)

	var raw bytes.Buffer
	require.Equal(t, 0, sessionStart(context.Background(), []string{"--no-sync"}, strings.NewReader(`{"session_id":"s","source":"startup"}`), &raw, &raw), raw.String())
	shown, message := hookOutput(t, raw.String())
	require.Equal(t, "\033[1mActive plan from ele:\033[22m\n\033[1mPlan\033[22m build.md: \033[33m1 open\033[39m, \033[2m0 blocked\033[22m, \033[32m1 done\033[39m, \033[2m0 in the inbox\033[22m.\n\033[33m1 warning\033[39m; \033[36mele plan check build.md\033[39m lists it.\n\033[1mNext, line 8:\033[22m\n- [ ] Start [31mblock", message, "a plan cannot send its own escape sequences")
	require.Contains(t, shown, "Plan build.md: 1 open, 0 blocked, 1 done, 0 in the inbox.\n1 warning; ele plan check build.md lists it.\nNext, line 8:\n- [ ] Start \033[31mblock\n", "the session's copy is plain")

	plain := "Active plan from ele:\nPlan build.md: 1 open, 0 blocked, 1 done, 0 in the inbox.\n1 warning; ele plan check build.md lists it.\nNext, line 8:\n- [ ] Start [31mblock"
	writeFile(t, filepath.Join(home, "data", "config.json"), `{"owners": {"corp": {"colour": false}}}`)
	raw.Reset()
	require.Equal(t, 0, sessionStart(context.Background(), []string{"--no-sync"}, strings.NewReader(`{"session_id":"s","source":"startup"}`), &raw, &raw), raw.String())
	_, message = hookOutput(t, raw.String())
	require.Equal(t, plain, message, "colour off for this owner")

	require.NoError(t, os.Remove(filepath.Join(home, "data", "config.json")))
	t.Setenv("NO_COLOR", "1")
	raw.Reset()
	require.Equal(t, 0, sessionStart(context.Background(), []string{"--no-sync"}, strings.NewReader(`{"session_id":"s","source":"startup"}`), &raw, &raw), raw.String())
	_, message = hookOutput(t, raw.String())
	require.Equal(t, plain, message, "NO_COLOR with colour on")
}

func TestRunSessionStartKeepsALoneHandoffPendingWithTheOption(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	start := func() string {
		var output bytes.Buffer
		code := sessionStart(context.Background(), []string{"--no-sync"}, strings.NewReader(`{"session_id":"s","source":"clear"}`), &output, &output)
		require.Equal(t, 0, code, output.String())
		return output.String()
	}
	_, err := notes.Write(filepath.Join(home, "data", "notes"), notes.Note{Body: "Next: the start block.", Date: "2026-10-17", ID: "20261017-aaaaaa", Kind: notes.KindHandoff, Owner: "corp", Project: "gateway", Scope: notes.ScopeProject, Time: "2026-10-17T09:00:00Z"})
	require.NoError(t, err)
	writeFile(t, filepath.Join(home, "data", "config.json"), `{"lone_handoff_pending": true}`)

	section := "1 handoff from ele, pending until picked or dropped:\n- note 20261017-aaaaaa of 2026-10-17 09:00Z:\n  Next: the start block."
	for range 2 {
		shown, message := hookOutput(t, start())
		require.Equal(t, section, message)
		require.Contains(t, shown, section+"\nAsk the user which handoff to pick up and whether to drop any. Run ele handoff close <id>... for each picked or dropped; the rest return at the next startup or /clear.\n\n")
	}

	writeFile(t, filepath.Join(home, "data", "config.json"), `{"lone_handoff_pending": false}`)
	_, message := hookOutput(t, start())
	require.Equal(t, "Handoff from ele, note 20261017-aaaaaa of 2026-10-17 09:00Z, shown once:\nNext: the start block.", message)
	shown, _ := hookOutput(t, start())
	require.NotContains(t, shown, "20261017-aaaaaa", "off, a lone handoff is marked shown")
}

func TestRunSessionStartListsTheSessionAfterAClearAsCoordinator(t *testing.T) {
	step := successorStep
	t.Cleanup(func() { successorStep = step })
	successorStep = time.Millisecond
	const instruction = "This session coordinates run " + runTestID + ": the user goes on with it by typing /ele:super-agent " + specPath + "; say so.\n"
	cleared, two := ledger.Coordinator{Ended: "clear", Session: "session-one"}, ledger.Coordinator{Session: "session-two"}
	ended := func(session string, reason string) ledger.Event {
		return ledger.Event{Kind: ledger.EventCoordinatorEnd, Reason: reason, Session: session}
	}
	fresh := func(t *testing.T, events ...ledger.Event) string {
		t.Helper()
		gateway, _ := specFixture(t)
		root, err := filepath.EvalSymlinks(gateway)
		require.NoError(t, err)
		return seedRun(t, runTestID, append([]ledger.Event{
			{Kind: ledger.EventStart, Ref: runRef, Root: root, Spec: specPath},
			{Kind: ledger.EventCoordinator, Session: "session-one"},
		}, events...)...)
	}
	start := func(t *testing.T, input string) string {
		t.Helper()
		var output bytes.Buffer
		code := sessionStart(context.Background(), []string{"--no-sync"}, strings.NewReader(input), &output, &output)
		require.Equal(t, 0, code, output.String())
		shown, _ := hookOutput(t, output.String())
		return shown
	}

	tests := []struct {
		events []ledger.Event
		input  string
		name   string
		omp    bool
		tab    bool
		told   bool
		want   []ledger.Coordinator
	}{
		{events: []ledger.Event{ended("session-one", "clear")}, input: `{"session_id":"session-two","source":"clear"}`, name: "a clear after the last coordinator ended with clear", told: true, want: []ledger.Coordinator{cleared, two}},
		{events: []ledger.Event{ended("session-one", "compact")}, input: `{"session_id":"session-two","source":"clear"}`, name: "a clear after the last coordinator ended with compact", told: true, want: []ledger.Coordinator{{Ended: "compact", Session: "session-one"}, two}},
		{events: []ledger.Event{ended("session-one", "other")}, input: `{"session_id":"session-two","source":"clear"}`, name: "a clear after the last coordinator ended with other", want: []ledger.Coordinator{{Ended: "other", Session: "session-one"}}},
		{events: []ledger.Event{ended("session-one", "clear")}, input: `{"session_id":"session-two","source":"clear"}`, name: "a clear in a run tab", tab: true, want: []ledger.Coordinator{cleared}},
		{events: []ledger.Event{ended("session-one", "clear")}, input: `{"session_id":"session-one","source":"clear"}`, name: "a clear in a session already listed", told: true, want: []ledger.Coordinator{cleared}},
		{events: []ledger.Event{ended("session-one", "clear")}, input: `{"source":"clear"}`, name: "a clear naming no session", want: []ledger.Coordinator{cleared}},
		{events: []ledger.Event{ended("session-one", "clear")}, input: `{"session_id":"session-two","source":"clear"}`, name: "a clear under omp after the last coordinator ended with clear", omp: true, want: []ledger.Coordinator{cleared}},
		{events: []ledger.Event{ended("session-one", "clear")}, input: `{"session_id":"session-one","source":"clear"}`, name: "a clear under omp in a session already listed", omp: true, want: []ledger.Coordinator{cleared}},
		{events: []ledger.Event{ended("session-one", "clear"), {Kind: ledger.EventCoordinator, Session: "session-two"}}, input: `{"session_id":"session-three","source":"clear"}`, name: "a clear whose place another session took", want: []ledger.Coordinator{cleared, two}},
		{input: `{"session_id":"session-two","source":"clear"}`, name: "a clear with the last coordinator not ended", want: []ledger.Coordinator{{Session: "session-one"}}},
		{events: []ledger.Event{ended("session-one", "clear")}, input: `{"session_id":"session-two","source":"compact"}`, name: "a compaction after the last coordinator ended with clear", told: true, want: []ledger.Coordinator{cleared, two}},
		{events: []ledger.Event{ended("session-one", "compact")}, input: `{"session_id":"session-two","source":"compact"}`, name: "a compaction after the last coordinator ended with compact", told: true, want: []ledger.Coordinator{{Ended: "compact", Session: "session-one"}, two}},
		{events: []ledger.Event{ended("session-one", "clear")}, input: `{"session_id":"session-two","source":"startup"}`, name: "a startup after the last coordinator ended with clear", want: []ledger.Coordinator{cleared}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			directory := fresh(t, test.events...)
			if test.omp {
				t.Setenv("ELE_HARNESS", "omp")
			}
			if test.tab {
				t.Setenv("ELE_RUN", runTestID)
			}

			shown := start(t, test.input)

			require.Equal(t, test.want, foldRun(t, directory).Coordinators)
			require.Equal(t, test.told, strings.Contains(shown, instruction), shown)
			require.Equal(t, !test.tab, strings.Contains(shown, "Live run from ele: "+runTestID), shown)
		})
	}

	interleaved := func(t *testing.T, event ledger.Event) (string, string) {
		t.Helper()
		directory := fresh(t, ended("session-one", "clear"))
		unlock, err := ledger.Lock(directory)
		require.NoError(t, err)
		reached := make(chan struct{})
		beforeSuccessorLock = func() { close(reached) }
		t.Cleanup(func() { beforeSuccessorLock = func() {} })
		appended := make(chan error, 1)
		go func() {
			defer unlock()
			select {
			case <-reached:
				appended <- ledger.Append(directory, event)
			case <-time.After(10 * time.Second):
				appended <- errors.New("the hook never reached the run's lock")
			}
		}()
		shown := start(t, `{"session_id":"session-two","source":"clear"}`)
		require.NoError(t, <-appended)
		return directory, shown
	}

	t.Run("a clear whose place a rival took between the read and the lock", func(t *testing.T) {
		directory, shown := interleaved(t, ledger.Event{Kind: ledger.EventCoordinator, Session: "session-rival"})
		require.Equal(t, []ledger.Coordinator{cleared, {Session: "session-rival"}}, foldRun(t, directory).Coordinators)
		require.NotContains(t, shown, instruction)
	})

	t.Run("a clear whose run ended between the read and the lock", func(t *testing.T) {
		directory, shown := interleaved(t, ledger.Event{Kind: ledger.EventAbort})
		require.Equal(t, []ledger.Coordinator{cleared}, foldRun(t, directory).Coordinators)
		require.NotContains(t, shown, "Live run from ele", "a run that ended while the hook waited is not shown as live")
	})

	t.Run("a clear under omp waits for no end", func(t *testing.T) {
		successorStep = 200 * time.Millisecond
		fresh(t)
		t.Setenv("ELE_HARNESS", "omp")
		started := time.Now()

		start(t, `{"session_id":"session-two","source":"clear"}`)

		require.Less(t, time.Since(started), successorSteps*successorStep)
	})

	t.Run("a clear whose end is recorded after the next session started", func(t *testing.T) {
		successorStep = 20 * time.Millisecond
		directory := fresh(t)
		recorded := make(chan error, 1)
		go func() {
			time.Sleep(50 * time.Millisecond)
			recorded <- ledger.Append(directory, ended("session-one", "clear"))
		}()

		shown := start(t, `{"session_id":"session-two","source":"clear"}`)

		require.NoError(t, <-recorded)
		require.Equal(t, []ledger.Coordinator{cleared, two}, foldRun(t, directory).Coordinators)
		require.Contains(t, shown, instruction)
	})

	t.Run("a clear in a checkout the run was not started from", func(t *testing.T) {
		directory := fresh(t, ended("session-one", "clear"))
		t.Chdir(filepath.Join(filepath.Dir(os.Getenv("ELE_HOME")), "w", "personal", "notes"))

		start(t, `{"session_id":"session-two","source":"clear"}`)

		require.Equal(t, []ledger.Coordinator{cleared}, foldRun(t, directory).Coordinators)
	})
}

func TestRunSessionStartNamesAPlanItCannotReadByItsCheckoutPath(t *testing.T) {
	home := recallFixture(t)
	gateway := filepath.Join(home, "w", "corp", "gateway")
	writeFile(t, filepath.Join(gateway, "directory.md"), planFile)
	writeFile(t, filepath.Join(gateway, "second.md"), planFile)
	t.Chdir(gateway)
	output, code := runCommand(t, "plan", "start", "directory.md")
	require.Equal(t, 0, code, output)
	require.NoError(t, os.Remove(filepath.Join(gateway, "directory.md")))
	require.NoError(t, os.Mkdir(filepath.Join(gateway, "directory.md"), 0o755))
	start := func() string {
		var hook bytes.Buffer
		exit := sessionStart(context.Background(), []string{"--no-sync"}, strings.NewReader(`{"session_id":"s","source":"startup"}`), &hook, &hook)
		require.Equal(t, 0, exit, hook.String())
		return hook.String()
	}

	shown, message := hookOutput(t, start())
	require.Equal(t, "ele: directory.md: is a directory", message)
	require.NotContains(t, shown, gateway)

	output, code = runCommand(t, "plan", "start", "second.md")
	require.Equal(t, 0, code, output)
	shown, message = hookOutput(t, start())
	require.Contains(t, message, "\n- directory.md: is a directory")
	require.NotContains(t, shown, gateway)
}

func TestRunSessionStartNamesTheSpecs(t *testing.T) {
	home := recallFixture(t)
	gateway := filepath.Join(home, "w", "corp", "gateway")
	t.Chdir(gateway)
	start := func(source string) string {
		var output bytes.Buffer
		code := sessionStart(context.Background(), []string{"--no-sync"}, strings.NewReader(`{"session_id":"s","source":"`+source+`"}`), &output, &output)
		require.Equal(t, 0, code, output.String())
		return output.String()
	}
	writeFile(t, filepath.Join(gateway, ".documentation", "specs", "checkout.md"), "---\nkind: spec\n---\n# Checkout\n")
	writeFile(t, filepath.Join(gateway, ".documentation", "specs", "design.md"), "---\nkind: design\n---\n# Design\n")
	writeFile(t, filepath.Join(gateway, "build.md"), "---\nkind: plan\n---\n\n## Actions\n\n- [ ] parser: Parser\n  - done when it parses\n")
	output, code := runCommand(t, "plan", "start", "build.md")
	require.Equal(t, 0, code, output)

	shown, message := hookOutput(t, start("startup"))

	require.Regexp(t, `(?s)^Active plan from ele:\nPlan build\.md: .*\n----\nSpec from ele: \.documentation/specs/checkout\.md; /ele:spec, which the user runs, picks it up\.`, message, "the specs follow the active plans")
	require.Contains(t, shown, "Spec from ele: .documentation/specs/checkout.md;")
	require.NotContains(t, start("resume"), "Spec from ele", "a resumed transcript already holds the block")
	writeFile(t, filepath.Join(gateway, ".documentation", "specs", "billing.md"), "---\nkind: spec\n---\n# Billing\n")
	for _, source := range []string{"clear", "compact"} {
		_, message = hookOutput(t, start(source))
		require.Contains(t, message, "Specs from ele: .documentation/specs/billing.md, .documentation/specs/checkout.md; /ele:spec", source)
	}
}

func TestRunSessionStartOutsideAnyOwner(t *testing.T) {
	home := recallFixture(t)
	elsewhere := filepath.Join(home, "elsewhere")
	require.NoError(t, os.MkdirAll(elsewhere, 0o700))
	t.Chdir(elsewhere)

	output, code := runCommand(t, "session-start", "--no-sync")
	require.Equal(t, 0, code, output)
	require.Equal(t, "ele shows no notes here: no owner in owner-map.json covers "+elsewhere+". /ele:setup maps it; /ele:recall needs --owner <name> or --all.\n", output)
}

func TestRunSessionStartPrintsARunsBlockInItsCheckoutOnly(t *testing.T) {
	gateway, notesRepository := specFixture(t)
	root, err := filepath.EvalSymlinks(gateway)
	require.NoError(t, err)
	peer := "ele-" + runTestID + "-t1"
	directory := seedRun(t, runTestID,
		ledger.Event{Kind: ledger.EventStart, Ref: runRef, Root: root, Spec: specPath},
		ledger.Event{Kind: ledger.EventCoordinator, Session: "session-one"},
		ledger.Event{Kind: ledger.EventCoordinatorEnd, Reason: "clear", Session: "session-one"},
		ledger.Event{Item: "add-endpoint", Kind: ledger.EventSpawn, Peer: peer, Plan: "gateway/checkout-flow", Tab: "t1", Writes: true},
		ledger.Event{Kind: ledger.EventBind, Session: "s1", Tab: "t1"},
		ledger.Event{ID: "q1", Kind: ledger.EventQuestion, Tab: "t1", Text: "Tea?"},
		ledger.Event{Action: "deploy", ID: "a1", Kind: ledger.EventAction, Text: "Deploy the gateway."},
	)
	start := func(t *testing.T, session string, source string) (string, string) {
		t.Helper()
		var output bytes.Buffer
		code := sessionStart(context.Background(), []string{"--no-sync"}, strings.NewReader(`{"session_id":"`+session+`","source":"`+source+`"}`), &output, &output)
		require.Equal(t, 0, code, output.String())
		return hookOutput(t, output.String())
	}
	headline := "Live run from ele: " + runTestID + " of " + runRef + ", manual: 1 tab live, 1 question open.\n"
	sections := "Tabs:\n- t1 gateway/checkout-flow add-endpoint: working, peer " + peer + ", q1 open\nQuestions:\n- q1 t1: Tea? (open)\nActions:\n- a1 deploy: Deploy the gateway.\n" +
		"Open:\n- question q1 from t1 (gateway/checkout-flow add-endpoint): Tea?\n" + waitTell("[q1 gateway/checkout-flow add-endpoint] Tea?") + waitNext("ele run answer --run "+runTestID+` q1 -- "<label>"`)
	instruction := "This session coordinates run " + runTestID + ": the user goes on with it by typing /ele:super-agent " + specPath + "; say so.\n"

	shown, message := start(t, "session-two", "clear")
	require.Contains(t, shown, headline+sections+instruction+"\nele has no notes", "the coordinator's next session reads the run from the ledger")
	require.Equal(t, "Spec from ele: "+specPath+"; /ele:spec, which the user runs, picks it up.\n----\n"+headline+strings.TrimSuffix(sections, "\n"), message, "the instruction is the session's, not the user's")

	for _, source := range []string{"compact", "startup"} {
		shown, _ = start(t, "session-nine", source)
		require.Contains(t, shown, headline+sections+"\nele has no notes", "a session that does not coordinate the run is shown it and told nothing: %s", source)
	}
	shown, _ = start(t, "session-two", "resume")
	require.NotContains(t, shown, "Live run from ele", "a resumed transcript already holds the block")

	t.Run("not in a run tab", func(t *testing.T) {
		t.Setenv("ELE_RUN", runTestID)
		block, _ := start(t, "session-two", "clear")
		require.NotContains(t, block, "Live run from ele")
	})

	t.Run("not in another checkout", func(t *testing.T) {
		t.Chdir(notesRepository)
		block, _ := start(t, "session-two", "clear")
		require.NotContains(t, block, "Live run from ele")
	})

	require.NoError(t, ledger.Append(directory, ledger.Event{Hash: "abc", Kind: ledger.EventMode, Mode: ledger.ModeAutoPilot}))
	require.NoError(t, ledger.Append(directory, ledger.Event{Answer: "Tea", By: ledger.ByAutoPilot, ID: "q1", Kind: ledger.EventAnswer}))
	for at := 2; at <= 40; at++ {
		require.NoError(t, ledger.Append(directory, ledger.Event{ID: fmt.Sprintf("q%d", at), Kind: ledger.EventQuestion, Tab: "t1", Text: strings.Repeat("x", 100)}))
	}
	shown, _ = start(t, "session-two", "clear")
	awaiting := "Live run from ele: " + runTestID + " of " + runRef + ", auto-pilot: 1 tab live, 39 questions open, 1 auto-pilot answer awaiting you.\n"
	require.Contains(t, shown, awaiting+"Tabs:\n")
	status, stderr, code := runSplit(t, "run", "status")
	require.Equal(t, 0, code, stderr)
	lines := strings.SplitAfter(status, "\n")
	lines = lines[1 : len(lines)-1]
	_, rest, _ := strings.Cut(shown, awaiting)
	body, pointer, cut := strings.Cut(rest, "[")
	require.True(t, cut, shown)
	kept := strings.Count(body, "\n")
	require.Equal(t, strings.Join(lines[:kept], ""), body, "the block's sections are ele run status's, from the first line on")
	require.LessOrEqual(t, len(body), runBodyBudget)
	require.Greater(t, len(body)+len(lines[kept]), runBodyBudget, "it is cut at the first line that would pass the budget")
	require.True(t, strings.HasPrefix(pointer, fmt.Sprintf("%d lines of the run not shown; ele run status --run %s prints it whole]\n", len(lines)-kept, runTestID)+instruction), "the pointer counts the lines left out and names the command that prints them: %s", pointer)

	require.NoError(t, ledger.Append(directory, ledger.Event{Kind: ledger.EventAbort}))
	shown, _ = start(t, "session-two", "clear")
	require.NotContains(t, shown, "Live run from ele", "an ended run is not shown, with no file marking it ended")
}

func TestRunSessionStartRecordsTheRunningVersion(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	var output bytes.Buffer

	code := sessionStart(context.Background(), []string{"--no-sync"}, strings.NewReader(`{"session_id":"s1","source":"startup"}`), &output, &output)

	require.Equal(t, 0, code, output.String())
	recorded, err := os.ReadFile(filepath.Join(home, "data", "hook-versions", "s1"))
	require.NoError(t, err)
	require.Regexp(t, `^\S+\tdevel\n$`, string(recorded))
}

func TestRunSessionStartSaysWhenTheSessionCompacted(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	compacted := regexp.MustCompile(`(?m)^This session compacted at \d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ; what came before that is a summary, not the conversation\.$`)

	tests := []struct {
		input string
		name  string
		want  bool
	}{
		{input: `{"session_id":"s","source":"clear"}`, name: "clear", want: false},
		{input: `{"session_id":"s","source":"compact"}`, name: "compact", want: true},
		{input: "", name: "no hook input", want: false},
		{input: "not json", name: "not JSON", want: false},
		{input: `{"session_id":"s","source":"startup"}`, name: "startup", want: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var output bytes.Buffer
			code := sessionStart(context.Background(), []string{"--no-sync"}, strings.NewReader(test.input), &output, &output)
			require.Equal(t, 0, code, output.String())
			require.Equal(t, test.want, compacted.MatchString(output.String()), output.String())
			require.Contains(t, output.String(), "ele has no notes for corp · gateway.\n")
		})
	}
}

func TestRunSessionStartSeparatesTheUsersSectionsOnly(t *testing.T) {
	home := recallFixture(t)
	t.Setenv("NO_COLOR", "1")
	gateway := filepath.Join(home, "w", "corp", "gateway")
	t.Chdir(gateway)
	writeFile(t, filepath.Join(gateway, "build.md"), "---\nkind: plan\n---\n\n## Actions\n\n- [x] Parser\n- [ ] Start block\n\n## Inbox\n")
	output, code := runCommand(t, "plan", "start", "build.md")
	require.Equal(t, 0, code, output)
	output, code = runCommand(t, "remember", "--kind", "handoff", "--session", "abcdef0123", "Next: wire the reviewer agent type.")
	require.Equal(t, 0, code, output)
	handoff := readRemembered(t, output)
	noteDirectory := filepath.Join(home, "data", "notes")
	today := time.Now().Format(time.DateOnly)
	_, err := notes.Write(noteDirectory, notes.Note{Body: "Run the measurement.", Date: "2026-10-01", Due: today, ID: "20261001-rrrrrr", Kind: notes.KindReminder, Owner: "corp", Scope: notes.ScopeGlobal})
	require.NoError(t, err)
	candidateDate := time.Now().AddDate(0, 0, -20).Format(time.DateOnly)
	_, err = notes.Write(noteDirectory, notes.Note{Body: "Plan candidate: start-block layout.", Date: candidateDate, ID: "20261114-cccccc", Kind: notes.KindQuestion, Owner: "corp", Scope: notes.ScopeGlobal})
	require.NoError(t, err)
	writeFile(t, filepath.Join(home, "data", "move-notice"), "ele moved its data directory from /old to /new.\n")

	var raw bytes.Buffer
	require.Equal(t, 0, sessionStart(context.Background(), []string{"--no-sync"}, strings.NewReader(`{"session_id":"s","source":"startup"}`), &raw, &raw), raw.String())
	block, message := hookOutput(t, raw.String())
	written, err := time.Parse(time.RFC3339, handoff.Time)
	require.NoError(t, err)
	handoffSection := "Handoff from ele, note " + handoff.ID + " of " + written.UTC().Format("2006-01-02 15:04") + "Z, session abcdef01, shown once:\nNext: wire the reviewer agent type.\n"
	planSection := "Active plan from ele:\nPlan build.md: 1 open, 0 blocked, 1 done, 0 in the inbox.\n1 warning; ele plan check build.md lists it.\nNext, line 8:\n- [ ] Start block\n"
	reminderSection := "Reminders from ele, due:\n- due " + today + ", reminder 20261001-rrrrrr: Run the measurement.\n"
	candidateSection := "Plan candidates due from ele, oldest by chain age first:\n- due undated, question 20261114-cccccc: since " + candidateDate + ", 0 snoozes: Plan candidate: start-block layout.\n"
	candidateLine := "1 plan candidate, 1 due, oldest " + candidateDate + "; /ele:plan-audit groups them, ele context lists them.\n"
	require.Equal(t, "ele moved its data directory from /old to /new.\n----\n"+handoffSection+"----\n"+planSection+"----\n"+reminderSection+"----\n"+candidateSection+"----\nNotes from ele:\n"+candidateLine[:len(candidateLine)-1], message)

	require.NotContains(t, block, "----")
	require.Contains(t, block, "ele moved its data directory from /old to /new.\n")
	require.Contains(t, block, handoffSection+"\n")
	require.Contains(t, block, planSection)
	require.Contains(t, block, reminderSection)
	require.Contains(t, block, candidateSection)
	require.Contains(t, block, "Notes from ele for corp · gateway:\n"+candidateLine, "the session's copy keeps its own notes header")

	t.Setenv("NO_COLOR", "")
	writeFile(t, filepath.Join(home, "data", "move-notice"), "ele moved its data directory from /old to /new.\n")
	raw.Reset()
	require.Equal(t, 0, sessionStart(context.Background(), []string{"--no-sync"}, strings.NewReader(`{"session_id":"s","source":"startup"}`), &raw, &raw), raw.String())
	_, message = hookOutput(t, raw.String())
	require.True(t, strings.HasPrefix(message, "ele moved its data directory from /old to /new.\n\033[2m----\033[22m\n\033[1mActive plan from ele:\033[22m\n"), message)
	require.Contains(t, message, "\n\033[2m----\033[22m\n\033[1mNotes from ele:\033[22m\n")
}

func TestRunSessionStartShowsAHandoffOnce(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	start := func(source string) string {
		var output bytes.Buffer
		code := sessionStart(context.Background(), []string{"--no-sync"}, strings.NewReader(`{"session_id":"s","source":"`+source+`"}`), &output, &output)
		require.Equal(t, 0, code, output.String())
		return output.String()
	}
	output, code := runCommand(t, "remember", "--kind", "decision", "--session", "", "Reviews stay in subagents.")
	require.Equal(t, 0, code, output)
	output, code = runCommand(t, "remember", "--kind", "handoff", "--session", "abcdef0123", "Next: wire the reviewer agent type.")
	require.Equal(t, 0, code, output)
	first := readRemembered(t, output)

	require.NotContains(t, start("compact"), "Handoff", "a compaction continues the session that wrote it")
	require.NotContains(t, start("resume"), "Handoff")
	shown, message := hookOutput(t, start("startup"))
	written, err := time.Parse(time.RFC3339, first.Time)
	require.NoError(t, err)
	section := "Handoff from ele, note " + first.ID + " of " + written.UTC().Format("2006-01-02 15:04") + "Z, session abcdef01, shown once:\nNext: wire the reviewer agent type."
	require.Equal(t, section, message, "the user sees what the session loaded")
	require.True(t, strings.HasPrefix(shown, section+"\n\nNotes from ele for corp · gateway:\n- "+first.Date+" decision "), shown)
	require.Equal(t, 1, strings.Count(shown, first.ID), "not listed again among the notes")
	require.NotContains(t, start("clear"), "Handoff")

	output, code = runCommand(t, "remember", "--kind", "handoff", "Next: measure the checkpoint.")
	require.Equal(t, 0, code, output)
	second := readRemembered(t, output)
	output, code = runCommand(t, "reindex")
	require.Equal(t, 0, code, output)
	require.Contains(t, start("clear"), "note "+second.ID)
	output, code = runCommand(t, "reindex")
	require.Equal(t, 0, code, output)
	require.NotContains(t, start("startup"), "Handoff", "the mark is in the note's file, which a rebuild of the index keeps")
	content, err := os.ReadFile(filepath.Join(home, "data", "notes", "corp", second.ID+".md"))
	require.NoError(t, err)
	require.Regexp(t, `\nshown: \d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ\n---\n`, string(content))

	// Ids that sort against the times written.
	for _, note := range []notes.Note{
		{Body: "Older next task.\nResume from cmd/ele/mine.go.", Date: "2026-10-17", ID: "20261017-ffffff", Kind: notes.KindHandoff, Owner: "corp", Project: "gateway", Scope: notes.ScopeProject, Time: "2026-10-17T09:00:00Z"},
		{Body: "Newer next task.", Date: "2026-10-17", ID: "20261017-000000", Kind: notes.KindHandoff, Owner: "corp", Project: "gateway", Scope: notes.ScopeProject, Session: "0123456789", Time: "2026-10-17T10:00:00Z"},
	} {
		_, err = notes.Write(filepath.Join(home, "data", "notes"), note)
		require.NoError(t, err)
	}
	section = "2 handoffs from ele, newest first, each pending until picked or dropped:\n" +
		"- note 20261017-000000 of 2026-10-17 10:00Z, session 01234567:\n  Newer next task.\n" +
		"- note 20261017-ffffff of 2026-10-17 09:00Z:\n  Older next task.\n  Resume from cmd/ele/mine.go."
	for range 2 {
		shown, message = hookOutput(t, start("startup"))
		require.Equal(t, section, message, "each pending handoff, for the user to choose from, until one is closed")
		require.True(t, strings.HasPrefix(shown, section+"\nAsk the user which handoff to pick up and whether to drop any. Run ele handoff close <id>... for each picked or dropped; the rest return at the next startup or /clear.\n\n"), shown)
	}

	output, code = runCommand(t, "handoff", "close", "20261017-000000")
	require.Equal(t, 0, code, output)
	require.Equal(t, "Closed handoff 20261017-000000.\n", output)
	_, message = hookOutput(t, start("clear"))
	require.Equal(t, "Handoff from ele, note 20261017-ffffff of 2026-10-17 09:00Z, shown once:\nOlder next task.\nResume from cmd/ele/mine.go.", message, "the one not picked returns")
	shown, message = hookOutput(t, start("startup"))
	require.Empty(t, message, "a lone handoff is used up once shown")
	require.NotContains(t, shown, "20261017-000000")
	require.NotContains(t, shown, "20261017-ffffff")
}

func TestRunSessionStartShowsAMoveNoticeOnce(t *testing.T) {
	home := recallFixture(t)
	elsewhere := filepath.Join(home, "elsewhere")
	require.NoError(t, os.MkdirAll(elsewhere, 0o700))
	t.Chdir(elsewhere)
	notice := "ele moved its data directory from /old to /new."
	writeFile(t, filepath.Join(home, "data", "move-notice"), "ele moved its data directory from /old\x1b to /new.\n")

	output, code := runCommand(t, "session-start", "--no-sync")
	require.Equal(t, 0, code, output)
	additional, shown := hookOutput(t, output)
	require.True(t, strings.HasPrefix(additional, "ele moved its data directory from /old\x1b to /new.\n"), additional)
	require.Equal(t, notice, shown)

	output, code = runCommand(t, "session-start", "--no-sync")
	require.Equal(t, 0, code, output)
	require.NotContains(t, output, notice)
}

func TestRunSessionStartShowsANudgeItsIntervalAfterItsDoneFileChanged(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	noteDirectory := filepath.Join(home, "data", "notes")
	now := time.Now()
	nudge := func(id string, due time.Time, doneFile string, body string) notes.Note {
		note := notes.Note{Body: body, Date: "2026-10-22", DoneFile: doneFile, Due: due.Format(time.DateOnly), Every: 7 * 24 * time.Hour, ID: id, Kind: notes.KindReminder, Owner: "corp", Project: "gateway", Scope: notes.ScopeProject, Time: "2026-10-22T09:00:00Z"}
		_, err := notes.Write(noteDirectory, note)
		require.NoError(t, err)
		return note
	}
	marked := func(name string, when time.Time) string {
		path := filepath.Join(home, name)
		writeFile(t, path, "")
		require.NoError(t, os.Chtimes(path, when, when))
		return path
	}
	fresh := nudge("20261022-aaaaaa", now.AddDate(0, 0, -30), marked("fresh", now.AddDate(0, 0, -6)), "Done six days ago.")
	stale := nudge("20261022-bbbbbb", now.AddDate(0, 0, -30), marked("stale", now.AddDate(0, 0, -8)), "Done eight days ago.")
	missing := nudge("20261022-cccccc", now.AddDate(0, 0, 30), filepath.Join(home, "never-written"), "Never done.")
	closedRecently := nudge("20261022-dddddd", now.AddDate(0, 0, 3), marked("rearmed", now.AddDate(0, 0, -30)), "Closed four days ago.")
	plain := nudge("20261022-eeeeee", now, "", "Due today.")
	overdue := nudge("20261022-ffffff", now.AddDate(0, 0, -20), "", "Due twenty days ago.")
	start := func() string {
		var output bytes.Buffer
		code := sessionStart(context.Background(), []string{"--no-sync"}, strings.NewReader(`{"session_id":"s","source":"startup"}`), &output, &output)
		require.Equal(t, 0, code, output.String())
		shown, _ := hookOutput(t, output.String())
		return shown
	}

	shown := start()
	require.Contains(t, shown, "Reminders from ele, due:\n"+
		"- ↻ due "+overdue.Due+", reminder "+overdue.ID+", every 7 days: Due twenty days ago.\n"+
		"- ↻ due "+now.AddDate(0, 0, -1).Format(time.DateOnly)+", reminder "+stale.ID+", every 7 days: Done eight days ago.\n"+
		"- ↻ due "+now.Format(time.DateOnly)+", reminder "+plain.ID+", every 7 days: Due today.\n"+
		"- ↻ due "+now.Format(time.DateOnly)+", reminder "+missing.ID+", every 7 days: Never done.\n"+
		"Tell the user each is due. Once the user says one is done or dropped, run ele reminder close <id>...; until then it shows at every startup, /clear and compaction.\n"+
		"Closing one shown with an interval re-arms it for that interval; ele forget <id> drops it for good.\n\n")
	require.NotContains(t, shown, fresh.ID, "done six days ago, it waits a seventh")
	require.NotContains(t, shown, closedRecently.ID, "closed, it waits for its due date though its done file is older")

	marked("stale", now)
	require.NotContains(t, start(), stale.ID, "a change to the done file marks the nudge done")

	writeFile(t, filepath.Join(home, "data", "config.json"), `{"owners": {"corp": {"reminders": false}}}`)
	require.NotContains(t, start(), "Reminders from ele")
}

func hookOutput(t *testing.T, raw string) (additionalContext string, systemMessage string) {
	t.Helper()
	if !strings.HasPrefix(raw, "{") {
		return raw, ""
	}
	var output struct {
		HookSpecificOutput struct {
			AdditionalContext string `json:"additionalContext"`
			HookEventName     string `json:"hookEventName"`
		} `json:"hookSpecificOutput"`
		SystemMessage string `json:"systemMessage"`
	}
	decoder := json.NewDecoder(strings.NewReader(raw))
	decoder.DisallowUnknownFields()
	require.NoError(t, decoder.Decode(&output), raw)
	require.False(t, decoder.More(), "one JSON object and nothing after it: %s", raw)
	require.Equal(t, "SessionStart", output.HookSpecificOutput.HookEventName)
	return output.HookSpecificOutput.AdditionalContext, output.SystemMessage
}

func TestRunSessionStartShowsAReminderDueAtATimeOnlyFromThatTime(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	dataDirectory := filepath.Join(home, "data")
	output, code := runCommand(t, "remember", "--kind", "reminder", "--due", "2026-11-01T15:30", "--session", "", "Join the call.")
	require.Equal(t, 0, code, output)
	reminder := readRemembered(t, output)
	require.Equal(t, "2026-11-01T15:30", reminder.Due)

	start := func(now time.Time) string {
		var output bytes.Buffer
		_, _, err := writeSessionStart(context.Background(), &output, dataDirectory, now, "startup", "")
		require.NoError(t, err)
		return output.String()
	}
	require.NotContains(t, start(time.Date(2026, 11, 1, 15, 29, 59, 0, time.Local)), reminder.ID, "a second before its time")
	require.Contains(t, start(time.Date(2026, 11, 1, 15, 30, 0, 0, time.Local)), "- due 2026-11-01T15:30, reminder "+reminder.ID+": Join the call.\n")
	require.Contains(t, start(time.Date(2026, 11, 2, 8, 0, 0, 0, time.Local)), reminder.ID, "overdue the next day")
}

func TestRunSessionStartShowsActivePlansEveryTime(t *testing.T) {
	home := recallFixture(t)
	gateway := filepath.Join(home, "w", "corp", "gateway")
	t.Chdir(gateway)
	start := func(source string) string {
		var output bytes.Buffer
		code := sessionStart(context.Background(), []string{"--no-sync"}, strings.NewReader(`{"session_id":"s","source":"`+source+`"}`), &output, &output)
		require.Equal(t, 0, code, output.String())
		return output.String()
	}
	long := strings.Repeat("  as of 2026-10-17: "+strings.Repeat("x", 80)+"\n", 30)
	writeFile(t, filepath.Join(gateway, "build.md"), "---\nkind: plan\n---\n\n## Actions\n\n- [x] Parser\n- [ ] Start block\n  token=abc123secret\n"+long+"\n## Inbox\n")
	output, code := runCommand(t, "plan", "start", "build.md")
	require.Equal(t, 0, code, output)
	output, code = runCommand(t, "remember", "--kind", "handoff", "--session", "", "Next: the start block.")
	require.Equal(t, 0, code, output)
	handoff := readRemembered(t, output)

	require.NotContains(t, start("resume"), "plan", "a resumed transcript already holds the block")
	section := "Active plan from ele:\nPlan build.md: 1 open, 0 blocked, 1 done, 0 in the inbox.\n1 warning; ele plan check build.md lists it.\nNext, line 8:\n- [ ] Start block\n  token=[redacted:assignment]\n"
	shown, message := hookOutput(t, start("startup"))
	require.True(t, strings.HasPrefix(message, "Handoff from ele, note "+handoff.ID), message)
	require.Contains(t, message, "Next: the start block.\n----\n"+section)
	require.Equal(t, 19, strings.Count(message, "as of 2026-10-17"), "the body is cut at about 2,000 bytes")
	require.True(t, strings.HasSuffix(message, "\n  [11 lines of the body not shown; ele plan show prints it whole]"), message)
	require.Contains(t, shown, "[11 lines of the body not shown; ele plan show prints it whole]\nAsk the user whether to work this plan before starting anything; /ele:plan, which the user runs, picks it up.\n\nele has no notes", "the instruction is the session's, not the user's")
	for _, source := range []string{"clear", "compact"} {
		_, message = hookOutput(t, start(source))
		require.True(t, strings.HasPrefix(message, section), "a plan is not used up when shown: %s", message)
	}
	shown, _ = hookOutput(t, start("compact"))
	require.Contains(t, shown, "whole]\nIf this session was mid-task when it compacted, carry on, re-reading the plan item from its file if it was one. Otherwise ask the user whether to work this plan", "a compacted session continues its work rather than stopping to ask")

	writeFile(t, filepath.Join(gateway, "broken.md"), "---\nkind: plan\n---\n\n## Actions\n\n- [ ] Only item\n")
	output, code = runCommand(t, "plan", "start", "broken.md")
	require.Equal(t, 0, code, output)
	writeFile(t, filepath.Join(gateway, "broken.md"), "---\ntoken=abc123secret\n---\n")
	output, code = runCommand(t, "plan", "start", "gone.md")
	require.Equal(t, 1, code, output)
	_, err := notes.Write(filepath.Join(home, "data", "notes"), notes.Note{Body: "gone.md", Date: "2026-10-17", ID: "20261017-aaaaaa", Kind: notes.KindPlan, Owner: "corp", Project: "gateway", Scope: notes.ScopeProject})
	require.NoError(t, err)

	shown, message = hookOutput(t, start("clear"))
	require.Regexp(t, `^3 active plans from ele, newest first:\n`, message)
	require.Contains(t, message, "\n- build.md: 1 open, 0 blocked, 1 done, 0 in the inbox. 1 warning; ele plan check lists it. Next: Start block\n")
	require.Contains(t, message, "\n- broken.md: invalid plan: front matter line ")
	require.Contains(t, message, "\n- plan gone.md is not in this checkout; switch to its branch, or ele plan done gone.md closes it")
	require.NotContains(t, message, "as of 2026-10-17", "several plans are one line each")
	require.NotContains(t, message, "abc123secret")
	require.Contains(t, shown, "\nAsk the user whether to work a plan, and which, before starting anything; ele plan show <path> prints one.\n\nele has no notes")
	shown, _ = hookOutput(t, start("compact"))
	require.Contains(t, shown, "\nIf this session was mid-task when it compacted, carry on, re-reading the plan item from its file if it was one. Otherwise ask the user whether to work a plan, and which,", "several plans on a compaction")

	output, code = runCommand(t, "plan", "done", "build.md", "gone.md")
	require.Equal(t, 0, code, output)
	shown, message = hookOutput(t, start("startup"))
	require.True(t, strings.HasPrefix(message, "ele: broken.md: invalid plan: front matter line "), message)
	require.NotContains(t, shown, "abc123secret", "a parse error quotes the file")
	require.NotContains(t, shown, "/ele:plan", "no instruction for a plan that cannot be read")
}

func TestRunSessionStartShowsAnEverywhereNoteInEverySession(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	t.Setenv("CLAUDE_CODE_SESSION_ID", "")
	output, code := runCommand(t, "remember", "--kind", "reminder", "--everywhere", "--due", "2026-10-01", "--every", "7", "Ask the user to run /hook-stats.")
	require.Equal(t, 0, code, output)
	nudge := readRemembered(t, output)
	require.Equal(t, notes.OwnerEverywhere, nudge.Owner)
	require.Equal(t, notes.ScopeEverywhere, nudge.Scope)
	output, code = runCommand(t, "remember", "--kind", "fact", "--everywhere", "The machine runs macOS.")
	require.Equal(t, 0, code, output)
	fact := readRemembered(t, output)

	team := filepath.Join(home, "w", "team", "api")
	elsewhere := filepath.Join(home, "elsewhere")
	for _, directory := range []string{team, elsewhere} {
		require.NoError(t, os.MkdirAll(directory, 0o700))
	}
	output, code = runCommand(t, "owner", "add", "team", "--no-sync")
	require.Equal(t, 0, code, output)
	output, code = runCommand(t, "owner", "add-path", filepath.Join(home, "w", "team"), "team", "--no-sync")
	require.Equal(t, 0, code, output)

	for _, directory := range []string{filepath.Join(home, "w", "corp", "gateway"), filepath.Join(home, "w", "personal", "notes"), team, elsewhere} {
		t.Run(filepath.Base(directory), func(t *testing.T) {
			t.Chdir(directory)
			startOutput, startCode := runCommand(t, "session-start", "--no-sync")
			require.Equal(t, 0, startCode, startOutput)
			shown, _ := hookOutput(t, startOutput)
			require.Contains(t, shown, "Reminders from ele, due:\n- ↻ due 2026-10-01, reminder "+nudge.ID+", every 7 days: Ask the user to run /hook-stats.\n")
			require.Contains(t, shown, " fact "+fact.ID+": The machine runs macOS.\n")
			require.Equal(t, directory == elsewhere, strings.Contains(shown, "ele shows only everywhere notes here: no owner in owner-map.json covers "+elsewhere+". /ele:setup maps it; /ele:recall needs --owner <name> or --all.\n"), shown)
		})
	}

	t.Chdir(filepath.Join(home, "w", "personal", "notes"))
	output, code = runCommand(t, "context")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, " fact "+fact.ID+": The machine runs macOS.\n")
	output, code = runCommand(t, "recall", "macOS")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, fact.ID)
	output, code = runCommand(t, "remember", "--kind", "fact", "--everywhere", "--supersedes", fact.ID, "The machine runs macOS 26.")
	require.Equal(t, 0, code, output)
	output, code = runCommand(t, "remember", "--kind", "decision", "--supersedes", fact.ID, "Owner notes never supersede everywhere ones.")
	require.Equal(t, 2, code, output)
	require.Equal(t, "ele: personal has no note "+fact.ID+" to supersede\n", output)
}

func TestRunSessionStartShowsOpenQuestionsThenNewestNotes(t *testing.T) {
	home := recallFixture(t)
	noteDirectory := filepath.Join(home, "data", "notes")
	for _, note := range []notes.Note{
		{Body: "Should ele index\ntool output?", Date: "2026-10-10", ID: "20261010-aaaaaa", Kind: notes.KindQuestion, Owner: "corp", Project: "gateway", Scope: notes.ScopeProject},
		{Body: "Old question.", Date: "2026-10-09", ID: "20261009-bbbbbb", Kind: notes.KindQuestion, Owner: "corp", Project: "gateway", Scope: notes.ScopeProject},
		{Body: "Decided: no.", Date: "2026-10-12", ID: "20261012-cccccc", Kind: notes.KindDecision, Owner: "corp", Project: "gateway", Scope: notes.ScopeProject, Supersedes: []string{"20261009-bbbbbb"}},
		{Body: "Pin pydantic below 2.14; token=abc123secret", Date: "2026-10-14", ID: "20261014-dddddd", Kind: notes.KindDecision, Owner: "corp", Project: "gateway", Scope: notes.ScopeProject},
		{Body: "Corp deploys on Tuesdays.", Date: "2026-10-13", ID: "20261013-eeeeee", Kind: notes.KindFact, Owner: "corp", Project: "proxy", Scope: notes.ScopeGlobal},
		{Body: "Proxy only.", Date: "2026-10-15", ID: "20261015-ffffff", Kind: notes.KindDecision, Owner: "corp", Project: "proxy", Scope: notes.ScopeProject},
		{Body: "Personal only.", Date: "2026-10-15", ID: "20261015-111111", Kind: notes.KindDecision, Owner: "personal", Scope: notes.ScopeGlobal},
	} {
		_, err := notes.Write(noteDirectory, note)
		require.NoError(t, err)
	}
	writeFile(t, filepath.Join(noteDirectory, "corp", "broken.md"), "no front matter\n")
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))

	output, code := runCommand(t, "session-start", "--no-sync")
	require.Equal(t, 0, code, output)
	require.Equal(t, "Notes from ele for corp · gateway:\n"+
		"- 2026-10-10 question 20261010-aaaaaa: Should ele index tool output?\n"+
		"- 2026-10-14 decision 20261014-dddddd: Pin pydantic below 2.14; token=[redacted:assignment]\n"+
		"- 2026-10-13 fact 20261013-eeeeee: Corp deploys on Tuesdays.\n"+
		"- 2026-10-12 decision 20261012-cccccc: Decided: no.\n"+
		"1 invalid note skipped; ele sync names each; 1 past session indexed for gateway; search with /ele:recall.\n", output)
}

func TestRunSessionStartShowsRemindersFromTheirDueDateUntilClosed(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	noteDirectory := filepath.Join(home, "data", "notes")
	now := time.Now()
	reminder := func(id string, due time.Time, scope string, project string, body string) notes.Note {
		note := notes.Note{Body: body, Date: "2026-10-22", Due: due.Format(time.DateOnly), ID: id, Kind: notes.KindReminder, Owner: "corp", Project: project, Scope: scope, Time: "2026-10-22T09:00:00Z"}
		_, err := notes.Write(noteDirectory, note)
		require.NoError(t, err)
		return note
	}
	tomorrow := reminder("20261022-aaaaaa", now.AddDate(0, 0, 1), notes.ScopeProject, "gateway", "Not yet.")
	dueToday := reminder("20261022-bbbbbb", now, notes.ScopeProject, "gateway", "Due today.")
	overdue := reminder("20261022-cccccc", now.AddDate(0, 0, -3), notes.ScopeGlobal, "", "Overdue, every project.")
	closed := reminder("20261022-dddddd", now.AddDate(0, 0, -1), notes.ScopeProject, "gateway", "Already done.")
	require.NoError(t, notes.MarkClosed(noteDirectory, closed, now))
	elsewhere := reminder("20261022-eeeeee", now, notes.ScopeProject, "billing", "Another project's.")
	replaced := reminder("20261022-ffffff", now, notes.ScopeProject, "gateway", "Reworded below.")
	_, err := notes.Write(noteDirectory, notes.Note{Body: "Reworded.", Date: "2026-10-22", Due: now.AddDate(0, 0, 7).Format(time.DateOnly), ID: "20261022-ababab", Kind: notes.KindReminder, Owner: "corp", Project: "gateway", Scope: notes.ScopeProject, Supersedes: []string{replaced.ID}})
	require.NoError(t, err)
	// Fills the notes budget, which reminders sit outside.
	for index := range 80 {
		_, err := notes.Write(noteDirectory, notes.Note{Body: strings.Repeat("filler ", 12), Date: "2026-10-01", ID: "20261001-" + strings.Repeat("0", 4) + string(rune('a'+index/26)) + string(rune('a'+index%26)), Kind: notes.KindFact, Owner: "corp", Project: "gateway", Scope: notes.ScopeProject})
		require.NoError(t, err)
	}
	start := func(source string) (string, string) {
		var output bytes.Buffer
		code := sessionStart(context.Background(), []string{"--no-sync"}, strings.NewReader(`{"session_id":"s","source":"`+source+`"}`), &output, &output)
		require.Equal(t, 0, code, output.String())
		return hookOutput(t, output.String())
	}
	section := "Reminders from ele, due:\n" +
		"- due " + overdue.Due + ", reminder " + overdue.ID + ": Overdue, every project.\n" +
		"- due " + dueToday.Due + ", reminder " + dueToday.ID + ": Due today.\n"

	for _, source := range []string{"clear", "compact", "startup"} {
		shown, message := start(source)
		require.Contains(t, shown, section+"Tell the user each is due. Once the user says one is done or dropped, run ele reminder close <id>...; until then it shows at every startup, /clear and compaction.\n\nNotes from ele", source)
		require.Contains(t, message, strings.TrimSuffix(section, "\n"), "the user sees the reminders the session loaded")
		require.Contains(t, shown, "older notes not shown", "the notes budget is spent")
		for _, hidden := range []notes.Note{tomorrow, closed, elsewhere, replaced} {
			require.NotContains(t, shown, hidden.ID, hidden.Body)
		}
	}

	writeFile(t, filepath.Join(home, "data", "config.json"), `{"owners": {"corp": {"reminders": false}}}`)
	shown, message := start("startup")
	require.NotContains(t, shown, "Reminders from ele")
	require.NotContains(t, message, "Reminders from ele")
	require.Contains(t, shown, "Config from ele, off its defaults: reminders false")
}

func TestSessionStartNamesAProfileOverrideUnderThatProfileOnly(t *testing.T) {
	home := recallFixture(t)
	hyve := withProfileOption(t, home)
	writeFile(t, filepath.Join(home, "data", "config.json"), `{"profiles": {"hyve": {"trial_by_profile": true}}}`)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))

	t.Setenv("CLAUDE_CONFIG_DIR", hyve)
	output, code := runCommand(t, "session-start", "--no-sync")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, "Config from ele, off its defaults: trial_by_profile true (profile hyve; default false).\n")

	t.Setenv("CLAUDE_CONFIG_DIR", "")
	output, code = runCommand(t, "session-start", "--no-sync")
	require.Equal(t, 0, code, output)
	require.NotContains(t, output, "Config from ele")
}

func TestSessionStartNamesOptionsOffTheirDefaults(t *testing.T) {
	home := recallFixture(t)
	writeFile(t, filepath.Join(home, "data", "config.json"), `{"checkpoint_gate": false}`)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))

	output, code := runCommand(t, "session-start", "--no-sync")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, "Config from ele, off its defaults: checkpoint_gate false (global).\n")

	writeFile(t, filepath.Join(home, "data", "config.json"), `{"checkpoint_gate": true}`)
	output, code = runCommand(t, "session-start", "--no-sync")
	require.Equal(t, 0, code, output)
	require.NotContains(t, output, "Config from ele")
}

func TestUserMessageDropsColourPastTheBlockBudget(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	line := "- note 20261210-000001 of 2026-12-10; ele handoff list shows it\n"
	text := strings.Repeat(line, blockBudget/len(line))
	require.LessOrEqual(t, utf16Units(text), blockBudget)

	message, coloured := userMessage(line, true)
	require.True(t, coloured)
	require.Contains(t, message, "\033[", "a short message keeps its colour")
	message, coloured = userMessage(text, true)
	require.False(t, coloured, "colour would push it past the budget")
	require.Equal(t, text, message)
}

func TestWriteNotesCountsPlanCandidates(t *testing.T) {
	var output bytes.Buffer
	writeNotes(&output, "corp", "gateway", []notes.Note{
		{Body: "Plan candidate: colon form.", Date: "2026-11-12", ID: "c1", Kind: notes.KindQuestion, Scope: notes.ScopeGlobal},
		{Body: "Should the plan candidate prefix change?", Date: "2026-11-11", ID: "q1", Kind: notes.KindQuestion, Scope: notes.ScopeGlobal},
		{Body: "Plan candidate (stop-check), topic form.", Date: "2026-11-10", ID: "c2", Kind: notes.KindQuestion, Scope: notes.ScopeGlobal},
		{Body: "Plan candidates are many; group them?", Date: "2026-11-09", ID: "q2", Kind: notes.KindQuestion, Scope: notes.ScopeGlobal},
		{Body: "Plan candidate, 2026-11-01, comma form.", Date: "2026-11-01", ID: "c3", Kind: notes.KindQuestion, Scope: notes.ScopeGlobal},
		{Body: "PLAN CANDIDATE: upper case.", Date: "2026-10-20", ID: "c4", Kind: notes.KindQuestion, Scope: notes.ScopeGlobal},
		{Body: "  plan Candidate  : spaced.", Date: "2026-10-19", ID: "c5", Kind: notes.KindQuestion, Scope: notes.ScopeGlobal},
	}, 0, 0, blockBudget, notesNow)
	require.Equal(t, "Notes from ele for corp · gateway:\n"+
		"5 plan candidates, 2 due, oldest 2026-10-19; /ele:plan-audit groups them, ele context lists them.\n"+
		"- 2026-11-11 question q1: Should the plan candidate prefix change?\n"+
		"- 2026-11-09 question q2: Plan candidates are many; group them?\n"+
		"search with /ele:recall.\n", output.String())
}

func TestWriteNotesCountsPlanCandidatesAlone(t *testing.T) {
	var output bytes.Buffer
	writeNotes(&output, "corp", "gateway", []notes.Note{
		{Body: "Plan candidate: the only note.", Date: "2026-11-12", ID: "c1", Kind: notes.KindQuestion, Scope: notes.ScopeGlobal},
	}, 0, 0, blockBudget, notesNow)
	require.Equal(t, "Notes from ele for corp · gateway:\n"+
		"1 plan candidate, 0 due, oldest 2026-11-12; /ele:plan-audit groups them, ele context lists them.\n"+
		"search with /ele:recall.\n", output.String())
}

func TestWriteNotesCountsReminderCandidatesByChainAge(t *testing.T) {
	var output bytes.Buffer
	writeNotes(&output, "corp", "gateway", []notes.Note{
		{Body: "Plan candidate: first wording.", Date: "2026-09-30", ID: "q1", Kind: notes.KindQuestion, Scope: notes.ScopeGlobal},
		{Body: "Plan candidate: converted.", Date: "2026-11-10", Due: "2026-11-24", ID: "r1", Kind: notes.KindReminder, Scope: notes.ScopeGlobal, Supersedes: []string{"q1"}},
		{Body: "Plan candidate: due.", Date: "2026-11-12", Due: "2026-11-14", ID: "r2", Kind: notes.KindReminder, Scope: notes.ScopeGlobal},
	}, 0, 0, blockBudget, notesNow)
	require.Equal(t, "Notes from ele for corp · gateway:\n"+
		"2 plan candidates, 1 due, oldest 2026-09-30; /ele:plan-audit groups them, ele context lists them.\n"+
		"search with /ele:recall.\n", output.String())
}

func TestWriteNotesCutsDecisionsBeforeQuestions(t *testing.T) {
	var all []notes.Note
	for i := range 40 {
		all = append(all, notes.Note{Body: strings.Repeat("decision ", 20), Date: fmt.Sprintf("2026-09-%02d", i%28+1), ID: fmt.Sprintf("d%02d", i), Kind: notes.KindDecision, Scope: notes.ScopeGlobal})
	}
	for i := range 10 {
		all = append(all, notes.Note{Body: strings.Repeat("question ", 20), Date: "2026-01-01", ID: fmt.Sprintf("q%02d", i), Kind: notes.KindQuestion, Scope: notes.ScopeGlobal})
	}
	var output bytes.Buffer
	writeNotes(&output, "corp", "gateway", all, 0, 0, blockBudget, notesNow)

	text := output.String()
	require.Len(t, regexp.MustCompile(`(?m)^- \S+ question q\d+:`).FindAllString(text, -1), 10)
	shown := len(regexp.MustCompile(`(?m)^- \S+ decision d\d+:`).FindAllString(text, -1))
	require.Positive(t, shown)
	require.Less(t, shown, 40)
	require.Contains(t, text, fmt.Sprintf("%d older notes not shown", 40-shown))
	require.Contains(t, text, "decision d27:", "the newest decision is kept")
}

func TestWriteNotesCutsOldestQuestionsPastTheRoomLeft(t *testing.T) {
	var all []notes.Note
	for i := range 40 {
		all = append(all, notes.Note{Body: strings.Repeat("😀 open ", 40), Date: fmt.Sprintf("2026-09-%02d", i%28+1), ID: fmt.Sprintf("q%02d", i), Kind: notes.KindQuestion, Scope: notes.ScopeGlobal})
	}
	all = append(all, notes.Note{Body: "Decided.", Date: "2026-10-15", ID: "d00", Kind: notes.KindDecision, Scope: notes.ScopeGlobal})
	var output bytes.Buffer
	writeNotes(&output, "corp", "gateway", all, 0, 12, 5000, notesNow)

	text := output.String()
	require.LessOrEqual(t, len(utf16.Encode([]rune(text))), 5000)
	shown := len(regexp.MustCompile(`(?m)^- \S+ question q\d+:`).FindAllString(text, -1))
	require.Positive(t, shown)
	require.Less(t, shown, 40)
	require.Contains(t, text, "question q27:", "the newest question is kept")
	require.NotContains(t, text, "decision d00:")
	require.True(t, strings.HasSuffix(text, fmt.Sprintf("1 older note not shown; %d older questions not shown, ele context lists them; 12 past sessions indexed for gateway; search with /ele:recall.\n", 40-shown)), text)
}

func TestWriteNotesFitsTheLongestClosingLine(t *testing.T) {
	var all []notes.Note
	for i := range 200 {
		all = append(all, notes.Note{Body: "Open?", Date: "2026-10-15", ID: fmt.Sprintf("q%03d", i), Kind: notes.KindQuestion, Scope: notes.ScopeGlobal, Session: "abc1"})
	}
	all = append(all, notes.Note{Body: "Decided.", Date: "2026-10-15", ID: "d00", Kind: notes.KindDecision, Scope: notes.ScopeGlobal})
	var output bytes.Buffer
	writeNotes(&output, "corp", strings.Repeat("long-project-name-", 6), all, 3, 140, 3000, notesNow)
	require.Contains(t, output.String(), "older questions not shown, ele context lists them; 3 invalid notes skipped")
	require.True(t, strings.HasSuffix(output.String(), sessionHint))
	require.LessOrEqual(t, len(utf16.Encode([]rune(output.String()))), 3000)
}

func TestWriteNotesHintsOnlyForShownSessions(t *testing.T) {
	question := notes.Note{Body: "Open?", Date: "2026-10-15", ID: "20261015-qqqqqq", Kind: notes.KindQuestion, Scope: notes.ScopeGlobal, Session: "abc1"}
	var output bytes.Buffer
	writeNotes(&output, "corp", "gateway", []notes.Note{question}, 0, 0, blockBudget, notesNow)
	require.Contains(t, output.String(), "(session abc1)")
	require.True(t, strings.HasSuffix(output.String(), sessionHint), output.String())

	var all []notes.Note
	for i := range 40 {
		all = append(all, notes.Note{Body: strings.Repeat("word ", 30), Date: "2026-10-15", ID: fmt.Sprintf("n%02d", i), Kind: notes.KindFact, Scope: notes.ScopeGlobal})
	}
	output.Reset()
	writeNotes(&output, "corp", "gateway", all, 0, 0, blockBudget, notesNow)
	shown := strings.Count(output.String(), " fact n")
	require.Less(t, shown, len(all))
	// Newest first by id, so the first note the budget cuts is the one at index len-1-shown.
	all[len(all)-1-shown].Session = "abc1"
	output.Reset()
	writeNotes(&output, "corp", "gateway", all, 0, 0, blockBudget, notesNow)
	require.NotContains(t, output.String(), sessionHint)

	var crowded []notes.Note
	for i := range 200 {
		crowded = append(crowded, notes.Note{Body: "x", Date: "2026-10-15", ID: fmt.Sprintf("n%03d", i), Kind: notes.KindFact, Scope: notes.ScopeGlobal, Session: "abc1"})
	}
	output.Reset()
	writeNotes(&output, "corp", strings.Repeat("long-project-name-", 3), crowded, 3, 12, blockBudget, notesNow)
	require.True(t, strings.HasSuffix(output.String(), sessionHint), output.String())
	require.LessOrEqual(t, output.Len(), contextBudget)
}

func TestWriteNotesKeepsQuestionsOverPlanCandidates(t *testing.T) {
	var all []notes.Note
	for i := range 30 {
		all = append(all, notes.Note{Body: "Plan candidate: " + strings.Repeat("later ", 40), Date: "2026-11-12", ID: fmt.Sprintf("c%02d", i), Kind: notes.KindQuestion, Scope: notes.ScopeGlobal})
	}
	for i := range 3 {
		all = append(all, notes.Note{Body: "Open?", Date: "2026-10-01", ID: fmt.Sprintf("q%02d", i), Kind: notes.KindQuestion, Scope: notes.ScopeGlobal})
	}
	var output bytes.Buffer
	writeNotes(&output, "corp", "gateway", all, 0, 0, 2000, notesNow)
	require.Len(t, regexp.MustCompile(`(?m)^- \S+ question q\d+:`).FindAllString(output.String(), -1), 3)
	require.NotContains(t, output.String(), "older question")

	for i := 3; i < 40; i++ {
		all = append(all, notes.Note{Body: strings.Repeat("open ", 40), Date: "2026-10-01", ID: fmt.Sprintf("q%02d", i), Kind: notes.KindQuestion, Scope: notes.ScopeGlobal})
	}
	output.Reset()
	writeNotes(&output, "corp", "gateway", all, 0, 0, 5000, notesNow)
	text := output.String()
	shown := len(regexp.MustCompile(`(?m)^- \S+ question q\d+:`).FindAllString(text, -1))
	require.Positive(t, shown)
	require.Contains(t, text, fmt.Sprintf("\n%d older questions not shown, ele context lists them", 40-shown), text)
	require.NotContains(t, text, "later")
}

func TestWriteNotesNamesEachNotesSession(t *testing.T) {
	var output bytes.Buffer
	writeNotes(&output, "corp", "gateway", []notes.Note{
		{Body: "With a session.", Date: "2026-10-15", ID: "20261015-aaaaaa", Kind: notes.KindDecision, Scope: notes.ScopeGlobal, Session: "010a2385-feef-4623-a164-763f5a52ec9b"},
		{Body: "Without.", Date: "2026-10-14", ID: "20261014-bbbbbb", Kind: notes.KindFact, Scope: notes.ScopeGlobal},
	}, 0, 0, blockBudget, notesNow)
	require.Equal(t, "Notes from ele for corp · gateway:\n"+
		"- 2026-10-15 decision 20261015-aaaaaa (session 010a2385): With a session.\n"+
		"- 2026-10-14 fact 20261014-bbbbbb: Without.\n"+
		"search with /ele:recall.\n"+
		"A note's discussion: ele show --note <id>.\n", output.String())
}

func TestWriteNotesStaysWithinTheBudget(t *testing.T) {
	var all []notes.Note
	for i := range 200 {
		all = append(all, notes.Note{Body: strings.Repeat("word ", 30), Date: "2026-10-15", ID: fmt.Sprintf("n%03d", i), Kind: notes.KindFact, Scope: notes.ScopeGlobal})
	}
	var output bytes.Buffer
	writeNotes(&output, "corp", "gateway", all, 0, 12, blockBudget, notesNow)
	require.LessOrEqual(t, output.Len(), contextBudget)
	require.True(t, strings.HasSuffix(output.String(), "older notes not shown; 12 past sessions indexed for gateway; search with /ele:recall.\n"))
}

func TestWriteSessionStartFitsEverySectionToTheBlock(t *testing.T) {
	gateway, _ := specFixture(t)
	t.Setenv("NO_COLOR", "")
	root, err := filepath.EvalSymlinks(gateway)
	require.NoError(t, err)
	noteDirectory := filepath.Join(filepath.Dir(filepath.Dir(filepath.Dir(gateway))), "data", "notes")
	long := strings.Repeat("Check the gate, then the docs, then the plan file. ", 6)
	write := func(note notes.Note) {
		t.Helper()
		note.Date, note.Owner, note.Project, note.Scope = "2026-12-10", "corp", "gateway", notes.ScopeProject
		_, err := notes.Write(noteDirectory, note)
		require.NoError(t, err)
	}
	for i := range 7 {
		write(notes.Note{Body: long + "\n" + long + "\n" + long, ID: fmt.Sprintf("20261210-h%05d", i), Kind: notes.KindHandoff, Time: fmt.Sprintf("2026-12-10T%02d:00:00Z", 10+i)})
	}
	for i := range 80 {
		write(notes.Note{Body: long, Due: "2026-12-10", ID: fmt.Sprintf("20261210-r%05d", i), Kind: notes.KindReminder})
	}
	for i := range 12 {
		write(notes.Note{Body: "Plan candidate: " + long + long, Due: "2026-12-10", ID: fmt.Sprintf("20261210-c%05d", i), Kind: notes.KindReminder})
	}
	for i := range 40 {
		write(notes.Note{Body: long, ID: fmt.Sprintf("20261210-q%05d", i), Kind: notes.KindQuestion})
	}
	for i := range 20 {
		path := fmt.Sprintf(".documentation/plans/a-plan-with-a-long-name-to-crowd-the-block-%02d.md", i)
		writeFile(t, filepath.Join(gateway, path), fmt.Sprintf("---\nkind: plan\n---\n\n## Actions\n\n- [ ] parser-%02d: Parser\n  - done when it parses\n", i))
		output, code := runCommand(t, "plan", "start", path)
		require.Equal(t, 0, code, output)
	}
	for i := range 40 {
		writeFile(t, filepath.Join(gateway, fmt.Sprintf(".documentation/specs/a-spec-with-a-long-name-%02d.md", i)), "---\nkind: spec\n---\n# Spec\n")
	}
	for i := range 12 {
		id := fmt.Sprintf("checkout-20261211-%02d", i+1)
		events := []ledger.Event{
			{Kind: ledger.EventStart, Ref: runRef, Root: root, Spec: specPath},
			{Item: "add-endpoint", Kind: ledger.EventSpawn, Peer: "ele-" + id + "-t1", Plan: "gateway/checkout-flow", Tab: "t1", Writes: true},
		}
		for question := range 40 {
			events = append(events, ledger.Event{ID: fmt.Sprintf("q%d", question), Kind: ledger.EventQuestion, Tab: "t1", Text: long})
		}
		seedRun(t, id, events...)
	}

	var raw bytes.Buffer
	require.Equal(t, 0, sessionStart(context.Background(), []string{"--no-sync"}, strings.NewReader(`{"session_id":"s","source":"startup"}`), &raw, &raw), raw.String())
	block, message := hookOutput(t, raw.String())
	require.LessOrEqual(t, len(utf16.Encode([]rune(block))), blockBudget)
	require.Less(t, len(utf16.Encode([]rune(message))), 10000, "as of 2026-12-18 Claude Code previews each field past 10,000")
	require.Regexp(t, `\+\d+ more plans not shown; ele plan list shows every one\.\n`, block)
	require.Contains(t, block, "Specs from ele: 41 specs in this checkout; /ele:spec, which the user runs, picks one up.\n")
	require.Regexp(t, `\[ele run status --run checkout-20261211-\d\d prints it whole\]\n`, block)
	require.Regexp(t, `\+\d+ more live runs? not shown; ele run status shows every one\.\n`, block)
	require.Regexp(t, `\+\d+ more reminders not shown; ele reminder list shows every one\.\n`, block)
	require.Less(t, strings.Count(block, "- due 2026-12-10, reminder 20261210-c"), 3, "the candidates are fitted below their three")
	require.Contains(t, block, "7 handoffs from ele")
	require.Contains(t, block, "Read any handoff not shown in full with ele handoff list before you ask.\n")
	require.Contains(t, block, "Notes from ele for corp · gateway:\n")
}

func TestWriteSessionStartFitsHandoffsToTheRoomLeft(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	noteDirectory := filepath.Join(home, "data", "notes")
	line := strings.Repeat("Next: pick up the plan, commit its file first, then triage the inbox. ", 7)
	var ids []string
	for i := range 7 {
		note := notes.Note{Body: line + "\n" + line + "\n" + line, Date: "2026-12-10", ID: fmt.Sprintf("20261210-h%05d", i), Kind: notes.KindHandoff, Owner: "corp", Project: "gateway", Scope: notes.ScopeProject, Time: fmt.Sprintf("2026-12-10T%02d:00:00Z", 10+i)}
		_, err := notes.Write(noteDirectory, note)
		require.NoError(t, err)
		ids = append([]string{note.ID}, ids...)
	}
	_, err := notes.Write(noteDirectory, notes.Note{Body: "Should the budget cover the whole block?", Date: "2026-12-10", ID: "20261210-qqqqqq", Kind: notes.KindQuestion, Owner: "corp", Project: "gateway", Scope: notes.ScopeProject})
	require.NoError(t, err)

	var raw bytes.Buffer
	require.Equal(t, 0, sessionStart(context.Background(), []string{"--no-sync"}, strings.NewReader(`{"session_id":"s","source":"startup"}`), &raw, &raw), raw.String())
	block, message := hookOutput(t, raw.String())
	require.LessOrEqual(t, len(utf16.Encode([]rune(block))), blockBudget)
	require.Less(t, len(utf16.Encode([]rune(message))), 10000, "as of 2026-12-18 Claude Code previews each field past 10,000")
	require.Contains(t, block, "- note "+ids[0]+" of 2026-12-10 16:00Z:\n  "+line+"\n  "+line+"\n  "+strings.TrimSpace(line)+"\n", "the newest whole")
	require.Contains(t, block, "Should the budget cover the whole block?", "the notes keep their floor")
	whole, brief := 0, 0
	for _, id := range ids {
		switch {
		case regexp.MustCompile(`- note ` + id + ` of [^\n]*Z:\n`).MatchString(block):
			whole++
		case regexp.MustCompile(`- note ` + id + ` of [^\n]*; ele handoff list shows it\n`).MatchString(block):
			brief++
		}
	}
	require.Less(t, whole, len(ids), "seven whole handoffs cannot fit")
	if counted := len(ids) - whole - brief; counted > 0 {
		require.Contains(t, block, fmt.Sprintf("+%s not shown; ele handoff list shows every one.\n", plural(counted, "more handoff", "more handoffs")), "every handoff listed or counted")
	}
}

func TestWriteSessionStartFitsHookOutputCap(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	dataDirectory := filepath.Join(home, "data")
	noteDirectory := filepath.Join(dataDirectory, "notes")
	_, err := notes.Write(noteDirectory, notes.Note{Body: "Run the measurement.", Date: "2026-10-01", Due: "2026-10-01", ID: "20261001-rrrrrr", Kind: notes.KindReminder, Owner: "corp", Scope: notes.ScopeGlobal})
	require.NoError(t, err)
	for i := range 60 {
		_, err = notes.Write(noteDirectory, notes.Note{Body: strings.Repeat("Should ele index tool output? ", 10), Date: "2026-10-10", ID: fmt.Sprintf("20261010-q%05d", i), Kind: notes.KindQuestion, Owner: "corp", Scope: notes.ScopeGlobal})
		require.NoError(t, err)
	}

	var output bytes.Buffer
	_, _, err = writeSessionStart(context.Background(), &output, dataDirectory, time.Now(), "startup", "")
	require.NoError(t, err)
	require.LessOrEqual(t, len(utf16.Encode([]rune(output.String()))), blockBudget)
	require.Regexp(t, `\d+ older questions not shown, ele context lists them`, output.String())
}

func TestWriteSessionStartKeepsNotesWhenTheIndexFails(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	dataDirectory := filepath.Join(home, "data")
	_, err := notes.Write(filepath.Join(dataDirectory, "notes"), notes.Note{Body: "Pin pydantic.", Date: "2026-10-14", ID: "20261014-dddddd", Kind: notes.KindDecision, Owner: "corp", Scope: notes.ScopeGlobal})
	require.NoError(t, err)
	database := filepath.Join(dataDirectory, "ele.db")
	require.NoError(t, os.Remove(database))
	require.NoError(t, os.Mkdir(database, 0o700))

	var output bytes.Buffer
	_, _, err = writeSessionStart(context.Background(), &output, dataDirectory, time.Now(), "startup", "")
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(output.String(), "ele could not count past sessions: "), output.String())
	require.True(t, strings.HasSuffix(output.String(), "\n- 2026-10-14 decision 20261014-dddddd: Pin pydantic.\nsearch with /ele:recall.\n"), output.String())
}

func TestWriteSessionStartShowsDueCandidatesInTheirOwnSection(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	dataDirectory := filepath.Join(home, "data")
	noteDirectory := filepath.Join(dataDirectory, "notes")
	write := func(note notes.Note) notes.Note {
		note.Owner, note.Scope = "corp", notes.ScopeGlobal
		_, err := notes.Write(noteDirectory, note)
		require.NoError(t, err)
		return note
	}
	candidate := func(id string, date string, due string, body string) notes.Note {
		return write(notes.Note{Body: "Plan candidate: " + body, Date: date, Due: due, ID: id, Kind: notes.KindReminder})
	}
	oldest := candidate("20261020-aaaaaa", "2026-10-20", "2026-11-03", "oldest.")
	snoozedFrom := candidate("20261021-bbbbbb", "2026-10-21", "2026-11-04", "snoozed.")
	snoozed := write(notes.Note{Body: "Plan candidate: snoozed.", Date: "2026-11-04", Due: "2026-11-11", ID: "20261104-bbbbbb", Kind: notes.KindReminder, Supersedes: []string{snoozedFrom.ID}})
	undated := write(notes.Note{Body: "Plan candidate: undated and old.", Date: "2026-10-25", ID: "20261025-cccccc", Kind: notes.KindQuestion})
	fourth := candidate("20261026-dddddd", "2026-10-26", "2026-11-09", "fourth.")
	fifth := candidate("20261027-eeeeee", "2026-10-27", "2026-11-15", "fifth.")
	notYet := candidate("20261028-ffffff", "2026-10-28", "2026-11-16", "not yet.")
	young := write(notes.Note{Body: "Plan candidate: undated and young.", Date: "2026-11-05", ID: "20261105-111111", Kind: notes.KindQuestion})
	plain := write(notes.Note{Body: "Run the measurement.", Date: "2026-11-01", Due: "2026-11-01", ID: "20261101-222222", Kind: notes.KindReminder})

	start := func() (string, string) {
		var output bytes.Buffer
		shown, _, err := writeSessionStart(context.Background(), &output, dataDirectory, notesNow, "resume", "")
		require.NoError(t, err)
		return output.String(), shown
	}
	section := "Plan candidates due from ele, oldest by chain age first:\n" +
		"- due 2026-11-03, reminder " + oldest.ID + ": since 2026-10-20, 0 snoozes: Plan candidate: oldest.\n" +
		"- due 2026-11-11, reminder " + snoozed.ID + ": since 2026-10-21, 1 snooze: Plan candidate: snoozed.\n" +
		"- due undated, question " + undated.ID + ": since 2026-10-25, 0 snoozes: Plan candidate: undated and old.\n" +
		"+2 more due; /ele:plan-audit candidates.\n"
	instruction := "Tell the user each is due. Each stays until promoted to a plan's inbox or a new plan, snoozed with ele reminder snooze <id> <date>, or dropped with a superseding decision giving why; /ele:plan-audit candidates walks them, and ele reminder close refuses one.\n"
	countLine := "7 plan candidates, 5 due, oldest 2026-10-20; /ele:plan-audit groups them, ele context lists them.\n"

	block, shown := start()
	require.Contains(t, block, "Reminders from ele, due:\n- due 2026-11-01, reminder "+plain.ID+": Run the measurement.\nTell the user")
	require.Contains(t, block, section+instruction+"\nNotes from ele for corp · gateway:\n"+countLine)
	for _, hidden := range []notes.Note{fourth, fifth, notYet, young, snoozedFrom} {
		require.NotContains(t, block, hidden.ID, hidden.Body)
	}
	require.Equal(t, 1, strings.Count(block, oldest.ID), "a candidate is not also a reminder")
	require.Contains(t, shown, strings.TrimSuffix(section, "\n"))
	require.Contains(t, shown, "Notes from ele:\n"+strings.TrimSuffix(countLine, "\n"))

	writeFile(t, filepath.Join(dataDirectory, "config.json"), `{"owners": {"corp": {"reminders": false}}}`)
	block, shown = start()
	require.NotContains(t, block, "Reminders from ele")
	require.Contains(t, block, section+instruction)
	require.Contains(t, shown, strings.TrimSuffix(section, "\n"), "the reminders option does not hide a candidate")
}

func TestWriteSessionStartAppendsDueCandidateCountsToTheReviewNudge(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	dataDirectory := filepath.Join(home, "data")
	noteDirectory := filepath.Join(dataDirectory, "notes")
	write := func(note notes.Note) notes.Note {
		note.Date = "2026-11-01"
		_, err := notes.Write(noteDirectory, note)
		require.NoError(t, err)
		return note
	}
	candidate := func(id string, owner string, scope string, project string, due string) {
		write(notes.Note{Body: "Plan candidate: " + id + ".", Due: due, ID: id, Kind: notes.KindReminder, Owner: owner, Project: project, Scope: scope})
	}
	candidate("20261101-aaaaaa", "corp", notes.ScopeProject, "gateway", "2026-11-03")
	candidate("20261101-bbbbbb", "corp", notes.ScopeProject, "gateway", "2026-11-04")
	candidate("20261101-cccccc", "corp", notes.ScopeProject, "billing", "2026-11-05")
	candidate("20261101-dddddd", "corp", notes.ScopeProject, "billing", "2026-12-01")
	candidate("20261101-eeeeee", "corp", notes.ScopeGlobal, "gateway", "2026-11-06")
	candidate("20261101-ffffff", notes.OwnerEverywhere, notes.ScopeEverywhere, "", "2026-11-07")
	candidate("20261101-111111", "personal", notes.ScopeProject, "notes", "2026-11-02")
	nudge := write(notes.Note{Body: "Candidate review: walk the due plan candidates.", Due: "2026-11-15", Every: 7 * 24 * time.Hour, ID: "20261101-222222", Kind: notes.KindReminder, Owner: "corp", Project: "gateway", Scope: notes.ScopeGlobal})
	plain := write(notes.Note{Body: "Run the measurement.", Due: "2026-11-01", ID: "20261101-333333", Kind: notes.KindReminder, Owner: "corp", Project: "gateway", Scope: notes.ScopeProject})
	write(notes.Note{Body: "Candidate review trial baseline: 12 older than 14 days.", ID: "20261101-444444", Kind: notes.KindFact, Owner: "corp", Project: "gateway", Scope: notes.ScopeProject})
	write(notes.Note{Body: "Candidate review: a project nudge is not the owner's.", Due: "2026-11-15", ID: "20261101-555555", Kind: notes.KindReminder, Owner: "corp", Project: "gateway", Scope: notes.ScopeProject})

	start := func() (string, string) {
		var output bytes.Buffer
		shown, _, err := writeSessionStart(context.Background(), &output, dataDirectory, notesNow, "resume", "")
		require.NoError(t, err)
		return output.String(), shown
	}
	line := "- ↻ due 2026-11-15, reminder " + nudge.ID + ", every 7 days: Candidate review: walk the due plan candidates. Due plan candidates: billing 1, gateway 2, global 1, everywhere 1; /ele:plan-audit candidates in each project walks them.\n"

	block, shown := start()
	require.Contains(t, block, line)
	require.Contains(t, block, "- due 2026-11-01, reminder "+plain.ID+": Run the measurement.\n")
	require.Contains(t, block, "- due 2026-11-15, reminder 20261101-555555: Candidate review: a project nudge is not the owner's.\n")
	require.Contains(t, shown, strings.TrimSuffix(line, "\n"))

	writeFile(t, filepath.Join(dataDirectory, "config.json"), `{"owners": {"corp": {"reminders": false}}}`)
	block, shown = start()
	require.Contains(t, block, "Reminders from ele, due:\n"+line+"Tell the user", "the reminders option does not hide the review nudge")
	require.NotContains(t, block, plain.ID)
	require.NotContains(t, block, "20261101-555555")
	require.Contains(t, shown, strings.TrimSuffix(line, "\n"))
}

func TestWriteSessionStartShowsTheReviewNudgeBeforeOlderReminders(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	noteDirectory := filepath.Join(home, "data", "notes")
	write := func(note notes.Note) notes.Note {
		note.Date, note.Kind, note.Owner, note.Project = "2026-11-01", notes.KindReminder, "corp", "gateway"
		_, err := notes.Write(noteDirectory, note)
		require.NoError(t, err)
		return note
	}
	long := write(notes.Note{Body: "Long. " + strings.Repeat("word ", 300), Due: "2026-11-01", ID: "20261101-aaaaaa", Scope: notes.ScopeProject})
	nudge := write(notes.Note{Body: "Candidate review: walk them.", Due: "2026-11-15", Every: 7 * 24 * time.Hour, ID: "20261101-bbbbbb", Scope: notes.ScopeGlobal})

	var output bytes.Buffer
	_, _, err := writeSessionStart(context.Background(), &output, filepath.Join(home, "data"), notesNow, "resume", "")
	require.NoError(t, err)
	require.Contains(t, output.String(), "Reminders from ele, due:\n- ↻ due 2026-11-15, reminder "+nudge.ID+", every 7 days: Candidate review: walk them. No plan candidates due.\n+1 more reminder")
	require.NotContains(t, output.String(), long.ID)
}

func TestWriteSessionStartShowsPlanCandidatesToTheUser(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	dataDirectory := filepath.Join(home, "data")
	noteDirectory := filepath.Join(dataDirectory, "notes")
	_, err := notes.Write(noteDirectory, notes.Note{Body: "Should ele index tool output?", Date: "2026-10-10", ID: "20261010-qqqqqq", Kind: notes.KindQuestion, Owner: "corp", Scope: notes.ScopeGlobal})
	require.NoError(t, err)
	var output bytes.Buffer
	shown, _, err := writeSessionStart(context.Background(), &output, dataDirectory, time.Now(), "resume", "")
	require.NoError(t, err)
	require.Empty(t, shown)

	candidateDate := time.Now().AddDate(0, 0, -20).Format(time.DateOnly)
	_, err = notes.Write(noteDirectory, notes.Note{Body: "Plan candidate: start-block layout.", Date: candidateDate, ID: "20261114-cccccc", Kind: notes.KindQuestion, Owner: "corp", Scope: notes.ScopeGlobal})
	require.NoError(t, err)
	output.Reset()
	shown, _, err = writeSessionStart(context.Background(), &output, dataDirectory, time.Now(), "resume", "")
	require.NoError(t, err)
	candidateMessage := "Notes from ele:\n1 plan candidate, 1 due, oldest " + candidateDate + "; /ele:plan-audit groups them, ele context lists them."
	require.Equal(t, "Plan candidates due from ele, oldest by chain age first:\n- due undated, question 20261114-cccccc: since "+candidateDate+", 0 snoozes: Plan candidate: start-block layout.\n----\n"+candidateMessage, shown)

	_, err = notes.Write(noteDirectory, notes.Note{Body: "Run the measurement.", Date: "2026-10-01", Due: "2026-10-01", ID: "20261001-rrrrrr", Kind: notes.KindReminder, Owner: "corp", Scope: notes.ScopeGlobal})
	require.NoError(t, err)
	output.Reset()
	shown, _, err = writeSessionStart(context.Background(), &output, dataDirectory, time.Now(), "startup", "")
	require.NoError(t, err)
	require.Contains(t, shown, "Run the measurement.")
	require.True(t, strings.HasSuffix(shown, "\n----\n"+candidateMessage), shown)
}

func TestWriteSessionStartWarnsWhenSyncIsStale(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	dataDirectory := filepath.Join(home, "data")
	stamp := filepath.Join(dataDirectory, "last-sync")
	tail := "; " + filepath.Join(dataDirectory, "sync.log") + " holds the background syncs' output, newest last.\n"

	var output bytes.Buffer
	_, _, err := writeSessionStart(context.Background(), &output, dataDirectory, time.Now(), "startup", "")
	require.NoError(t, err)
	require.NotContains(t, output.String(), "sync")

	output.Reset()
	_, _, err = writeSessionStart(context.Background(), &output, dataDirectory, time.Now().Add(25*time.Hour), "startup", "")
	require.NoError(t, err)
	require.Regexp(t, `^ele last synced \d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ`+regexp.QuoteMeta(tail), output.String())

	writeFile(t, stamp, "garbage\n")
	output.Reset()
	_, _, err = writeSessionStart(context.Background(), &output, dataDirectory, time.Now(), "startup", "")
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(output.String(), "ele's sync stamp is malformed"+tail), output.String())

	require.NoError(t, os.Remove(stamp))
	output.Reset()
	_, _, err = writeSessionStart(context.Background(), &output, dataDirectory, time.Now(), "startup", "")
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(output.String(), "ele has no record of a successful sync"+tail), output.String())
}
