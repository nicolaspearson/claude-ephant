package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nicolaspearson/claude-ephant/internal/checkpoint"
	"github.com/nicolaspearson/claude-ephant/internal/datadir"
	"github.com/nicolaspearson/claude-ephant/internal/editcheck"
)

const (
	editFormatter = `for f in "$@"; do awk '{gsub(/  +/," ")}1' "$f" > "$f.tmp" && cat "$f.tmp" > "$f" && rm "$f.tmp"; done`
	editLinter    = `for f in "$@"; do echo "$f:1:1: lint finding in $f"; done; exit 1`
)

type editFixture struct {
	corp     string
	data     string
	personal string
}

type unreadInput struct {
	read bool
}

func TestEditCheckDropsAFileOfAnOwnerWithoutTheOptionNoOwnerOrOutsideAnyRepository(t *testing.T) {
	fixture := newEditFixture(t, `{"owners": {"corp": {"edit_checks": "format,lint"}}}`)
	storeEditManifest(t, fixture.corp, true)
	storeEditManifest(t, fixture.personal, true)
	unowned := t.TempDir()
	runGit(t, unowned, "init", "-q")
	runGit(t, unowned, "commit", "-q", "--allow-empty", "-m", "first")
	unowned, err := checkpoint.Root(context.Background(), unowned)
	require.NoError(t, err)
	storeEditManifest(t, unowned, true)
	outside := filepath.Join(t.TempDir(), "loose.txt")
	writeTestFile(t, fixture.personal, "b.txt", "b  = 2\n")
	writeTestFile(t, unowned, "d.txt", "d  = 4\n")
	writeTestFile(t, filepath.Dir(outside), "loose.txt", "c  = 3\n")

	output, code := runEditCheck(t, strings.NewReader(editBatch(t, fixture.corp, filepath.Join(fixture.personal, "b.txt"), filepath.Join(unowned, "d.txt"), outside)))
	require.Equal(t, 0, code)
	require.Empty(t, output)
	require.Equal(t, "b  = 2\n", readTestFile(t, fixture.personal, "b.txt"))
	require.Equal(t, "d  = 4\n", readTestFile(t, unowned, "d.txt"))
	require.Equal(t, "c  = 3\n", readTestFile(t, filepath.Dir(outside), "loose.txt"))
}

func TestEditCheckFormatsAndHintsTheEditedFilesOfAnOptedInOwner(t *testing.T) {
	fixture := newEditFixture(t, `{"owners": {"corp": {"edit_checks": "format,lint"}}}`)
	storeEditManifest(t, fixture.corp, true)
	writeTestFile(t, fixture.corp, "a.txt", "a  = 1\n")
	writeTestFile(t, fixture.corp, "untouched.txt", "u  = 1\n")
	// A batch's Reads carry each file's content, which can pass 1 MiB.
	read := `{"tool_name": "Read", "tool_input": {"file_path": "/big"}, "tool_response": "` + strings.Repeat("x", 2<<20) + `"}`
	odd := `{"tool_name": "mcp__x", "tool_input": {"file_path": 7}, "tool_response": "ok"}`

	output, code := runEditCheck(t, strings.NewReader(editBatch(t, fixture.corp, filepath.Join(fixture.corp, "a.txt"), read, odd)))
	require.Equal(t, 0, code)
	var feedback editFeedback
	require.NoError(t, json.Unmarshal([]byte(output), &feedback), output)
	require.Equal(t, "PostToolBatch", feedback.HookSpecificOutput.HookEventName)
	require.Equal(t, "ele's edit checks, after this batch of edits:\nIn "+fixture.corp+":\n- a.txt was formatted by the repository's formatter.\n- lint: a.txt:1:1: lint finding in a.txt", feedback.HookSpecificOutput.AdditionalContext)
	require.Equal(t, "a = 1\n", readTestFile(t, fixture.corp, "a.txt"))
	require.Equal(t, "u  = 1\n", readTestFile(t, fixture.corp, "untouched.txt"))
	require.FileExists(t, filepath.Join(fixture.data, "hook-versions", hookSession))
}

func TestEditCheckHintsAFunctionOutOfOrderOnlyWithOrderingTurnedOn(t *testing.T) {
	for options, on := range map[string]bool{"format,lint": false, "lint,ordering": true} {
		t.Run(options, func(t *testing.T) {
			fixture := newEditFixture(t, `{"owners": {"corp": {"edit_checks": "`+options+`"}}}`)
			storeEditManifest(t, fixture.corp, true)
			writeTestFile(t, fixture.corp, "a.go", "package a\n\nfunc b() {}\n\nfunc a() {}\n")

			output, code := runEditCheck(t, strings.NewReader(editBatch(t, fixture.corp, filepath.Join(fixture.corp, "a.go"))))
			require.Equal(t, 0, code)
			require.Equal(t, on, strings.Contains(output, `- ordering: a.go:5: func a sits after b, out of byte order.`), output)
			var findings []string
			for _, line := range readEditLog(t, fixture.data) {
				if line.Event == editcheck.EventFinding {
					findings = append(findings, line.Check+" "+line.File+" "+line.Status)
				}
			}
			if on {
				require.Equal(t, []string{"ordering a.go hinted"}, findings)
				return
			}
			require.Empty(t, findings)
		})
	}
}

func TestEditCheckHintsALongMarkdownLineOnlyWithWrapTurnedOn(t *testing.T) {
	for options, on := range map[string]bool{"format,ordering": false, "lint,wrap": true} {
		t.Run(options, func(t *testing.T) {
			fixture := newEditFixture(t, `{"owners": {"corp": {"edit_checks": "`+options+`"}}}`)
			head := strings.Repeat(strings.Repeat("abcd ", 13)+"abc\n", 10)
			writeTestFile(t, fixture.corp, "a.md", head)
			runGit(t, fixture.corp, "add", "a.md")
			runGit(t, fixture.corp, "commit", "-qm", "prose")
			storeEditManifest(t, fixture.corp, true)
			writeTestFile(t, fixture.corp, "a.md", head+"\n"+strings.Repeat("abcd ", 15)+"a\n")

			output, code := runEditCheck(t, strings.NewReader(editBatch(t, fixture.corp, filepath.Join(fixture.corp, "a.md"))))
			require.Equal(t, 0, code)
			require.Equal(t, on, strings.Contains(output, `- wrap: a.md:12: line runs to 76 columns, past the file's 70.`), output)
			var findings []string
			for _, line := range readEditLog(t, fixture.data) {
				if line.Event == editcheck.EventFinding {
					findings = append(findings, line.Check+" "+line.File+" "+line.Status)
				}
			}
			if on {
				require.Equal(t, []string{"wrap a.md hinted"}, findings)
				return
			}
			require.Empty(t, findings)
		})
	}
}

func TestEditCheckHintsASubagentAndItsParentEachOnce(t *testing.T) {
	fixture := newEditFixture(t, `{"owners": {"corp": {"edit_checks": "lint"}}}`)
	storeEditManifest(t, fixture.corp, true)
	writeTestFile(t, fixture.corp, "a.txt", "a = 1\n")
	parent := editBatch(t, fixture.corp, filepath.Join(fixture.corp, "a.txt"))
	subagent := strings.Replace(parent, `"session_id"`, `"agent_id": "agent-1", "session_id"`, 1)

	for index, batch := range []string{subagent, subagent, parent, parent} {
		output, _ := runEditCheck(t, strings.NewReader(batch))
		require.Equal(t, index%2 == 0, strings.Contains(output, "- lint: a.txt:1:1: lint finding in a.txt"), index)
	}
}

func TestEditCheckHoldsAHintBackInItsSessionAndHintsItInAnother(t *testing.T) {
	fixture := newEditFixture(t, `{"owners": {"corp": {"edit_checks": "lint"}}}`)
	storeEditManifest(t, fixture.corp, true)
	writeTestFile(t, fixture.corp, "a.txt", "a = 1\n")
	batch := editBatch(t, fixture.corp, filepath.Join(fixture.corp, "a.txt"))

	output, _ := runEditCheck(t, strings.NewReader(batch))
	require.Contains(t, output, "- lint: a.txt:1:1: lint finding in a.txt")
	output, _ = runEditCheck(t, strings.NewReader(batch))
	require.Empty(t, output)
	output, _ = runEditCheck(t, strings.NewReader(strings.ReplaceAll(batch, hookSession, "another-session")))
	require.Contains(t, output, "- lint: a.txt:1:1: lint finding in a.txt")
	var statuses []string
	for _, line := range readEditLog(t, fixture.data) {
		if line.Event == editcheck.EventFinding {
			statuses = append(statuses, line.Session+" "+line.Status)
		}
	}
	require.Equal(t, []string{hookSession + " hinted", hookSession + " repeated", "another-session hinted"}, statuses)
}

func TestEditCheckHoldsOnlyTheFindingsItSent(t *testing.T) {
	fixture := newEditFixture(t, `{"owners": {"corp": {"edit_checks": "lint"}}}`)
	scripts := t.TempDir()
	writeTestFile(t, scripts, "many.sh", `for n in $(seq 1 300); do echo "a.txt:$n:1: finding number $n of a long run of findings"; done; exit 1`+"\n")
	manifest := `{"checks": [{"command": "task check", "forced": "task check", "kind": "test", "name": "check", "whole_tree": true}], "edit": [{"file": "sh ` + filepath.Join(scripts, "many.sh") + ` {files}", "name": "many", "suffixes": [".txt"]}], "files": ["Taskfile.yml"], "forms": 1}`
	_, err := checkpoint.StoreManifest(context.Background(), fixture.corp, strings.NewReader(manifest), time.Now())
	require.NoError(t, err)
	writeTestFile(t, fixture.corp, "a.txt", "a = 1\n")
	batch := editBatch(t, fixture.corp, filepath.Join(fixture.corp, "a.txt"))

	first, _ := runEditCheck(t, strings.NewReader(batch))
	second, _ := runEditCheck(t, strings.NewReader(batch))
	require.Contains(t, first, "more lines left out.")
	sentLines := regexp.MustCompile(`(?m)^- many: .*$`)
	unescaped := func(output string) string { return strings.ReplaceAll(output, `\n`, "\n") }
	again := sentLines.FindAllString(unescaped(second), -1)
	require.NotEmpty(t, again, "a finding cut from the first hint was never sent, so it is not held")
	for _, line := range again {
		require.NotContains(t, unescaped(first), line+"\n")
	}
}

func TestEditCheckLeavesBeforeReadingItsInputWithNoOwnerOptedIn(t *testing.T) {
	fixture := newEditFixture(t, `{"owners": {"corp": {"checkpoint_gate": false, "edit_checks": ""}}, "edit_checks": "format"}`)
	input := &unreadInput{}

	output, code := runEditCheck(t, input)
	require.Equal(t, 0, code)
	require.Empty(t, output)
	require.False(t, input.read)
	require.NoDirExists(t, filepath.Join(fixture.data, "hook-versions"))
}

func TestEditCheckLeavesTheFileAndLogsWhyWithoutACurrentManifestDerivedWithTheForms(t *testing.T) {
	for name, prepare := range map[string]func(t *testing.T, fixture editFixture){
		"a manifest whose hash moved": func(t *testing.T, fixture editFixture) {
			storeEditManifest(t, fixture.corp, true)
			writeTestFile(t, fixture.corp, "Taskfile.yml", "tasks: {moved: {}}\n")
		},
		"a manifest with entries but no forms number": func(t *testing.T, fixture editFixture) {
			setManifestForms(t, fixture.corp, nil)
		},
		"a manifest with entries of a later forms number": func(t *testing.T, fixture editFixture) {
			setManifestForms(t, fixture.corp, 2)
		},
		"no manifest": func(*testing.T, editFixture) {},
	} {
		t.Run(name, func(t *testing.T) {
			fixture := newEditFixture(t, `{"owners": {"corp": {"edit_checks": "format,lint"}}}`)
			prepare(t, fixture)
			writeTestFile(t, fixture.corp, "a.txt", "a  = 1\n")

			output, code := runEditCheck(t, strings.NewReader(editBatch(t, fixture.corp, filepath.Join(fixture.corp, "a.txt"))))
			require.Equal(t, 0, code)
			require.Empty(t, output)
			require.Equal(t, "a  = 1\n", readTestFile(t, fixture.corp, "a.txt"))
			lines := readEditLog(t, fixture.data)
			require.Len(t, lines, 1)
			want := editcheck.StaleManifest
			if name == "no manifest" {
				want = editcheck.NoManifest
			}
			require.Equal(t, want, lines[0].Ended)
		})
	}
}

func TestEditCheckLogsABatchItCannotPlaceWithNoOwnerWhereTheOwnerMapIsUnreadable(t *testing.T) {
	fixture := newEditFixture(t, `{"owners": {"corp": {"edit_checks": "lint"}}}`)
	writeFile(t, filepath.Join(fixture.data, "owner-map.json"), `{"owners": `)

	output, code := runEditCheck(t, strings.NewReader(editBatch(t, fixture.corp, filepath.Join(fixture.corp, "a.txt"))))
	require.Equal(t, 0, code)
	require.Empty(t, output)
	lines := readEditLog(t, fixture.data)
	require.Len(t, lines, 1)
	require.Equal(t, editcheck.NoOwnerMap, lines[0].Ended)
	require.Empty(t, lines[0].Owner)
}

func TestEditCheckLogsABatchNoCheckTakesAsUntaken(t *testing.T) {
	prose := strings.Repeat(strings.Repeat("abcd ", 13)+"abc\n", 10)
	for file, want := range map[string]struct{ ended, why string }{
		"a.json": {editcheck.Untaken, "no edit entry takes a .json file and wrap reads only .md"},
		"a.md":   {editcheck.Clean, "wrap reads a .md file HEAD holds, though no edit entry names it"},
	} {
		t.Run(file, func(t *testing.T) {
			fixture := newEditFixture(t, `{"owners": {"corp": {"edit_checks": "lint,wrap"}}}`)
			writeTestFile(t, fixture.corp, file, prose)
			runGit(t, fixture.corp, "add", file)
			runGit(t, fixture.corp, "commit", "-qm", "prose")
			storeEditManifest(t, fixture.corp, true)
			writeTestFile(t, fixture.corp, file, prose+"\n"+strings.Repeat("abcd ", 13)+"abc\n")

			_, code := runEditCheck(t, strings.NewReader(editBatch(t, fixture.corp, filepath.Join(fixture.corp, file))))
			require.Equal(t, 0, code)
			var endings []string
			for _, line := range readEditLog(t, fixture.data) {
				if line.Event == editcheck.EventBatch {
					endings = append(endings, line.Ended)
				}
			}
			require.Equal(t, []string{want.ended}, endings, want.why)
		})
	}
}

func TestEditCheckLogsABatchOfTwoOwnersFilesAsTwoLinesAndItsStatsLeaveOutAnotherOwnersLines(t *testing.T) {
	fixture := newEditFixture(t, `{"owners": {"corp": {"edit_checks": "lint"}, "personal": {"edit_checks": "lint"}}}`)
	for _, root := range []string{fixture.corp, fixture.personal} {
		storeEditManifest(t, root, true)
		writeTestFile(t, root, "a.txt", "a = 1\n")
	}

	_, code := runEditCheck(t, strings.NewReader(editBatch(t, fixture.corp, filepath.Join(fixture.corp, "a.txt"), filepath.Join(fixture.personal, "a.txt"))))
	require.Equal(t, 0, code)
	var batches []string
	for _, line := range readEditLog(t, fixture.data) {
		if line.Event == editcheck.EventBatch {
			batches = append(batches, line.Owner+" "+line.Root+" "+line.Project+" "+strings.Join(line.Files, ","))
		}
	}
	require.Equal(t, []string{"corp " + fixture.corp + " repository a.txt", "personal " + fixture.personal + " repository a.txt"}, slices.Sorted(slices.Values(batches)))

	t.Chdir(fixture.corp)
	var stdout, stderr bytes.Buffer
	require.Equal(t, 0, editCheck(context.Background(), []string{"stats"}, strings.NewReader(""), &stdout, &stderr), stderr.String())
	require.Contains(t, stdout.String(), fixture.corp+": batches 1 hinted")
	require.NotContains(t, stdout.String(), fixture.personal)
	stdout.Reset()
	require.Equal(t, 0, editCheck(context.Background(), []string{"stats", "--owner", "personal"}, strings.NewReader(""), &stdout, &stderr), stderr.String())
	require.Contains(t, stdout.String(), fixture.personal+": batches 1 hinted")
	require.NotContains(t, stdout.String(), fixture.corp)
}

func TestEditCheckLogsABatchWhoseStateItCannotLockAsNoState(t *testing.T) {
	fixture := newEditFixture(t, `{"owners": {"corp": {"edit_checks": "lint"}}}`)
	storeEditManifest(t, fixture.corp, true)
	writeTestFile(t, fixture.corp, "a.txt", "a = 1\n")
	writeFile(t, filepath.Join(fixture.data, editStateDirectory), "not a directory")

	output, code := runEditCheck(t, strings.NewReader(editBatch(t, fixture.corp, filepath.Join(fixture.corp, "a.txt"))))
	require.Equal(t, 0, code)
	require.Empty(t, output)
	lines := readEditLog(t, fixture.data)
	require.Len(t, lines, 1)
	require.Equal(t, editcheck.NoState, lines[0].Ended)
	require.Equal(t, "corp", lines[0].Owner)
	require.NotEmpty(t, lines[0].Root)
}

func TestEditCheckLogsUnreadableInputUnderTheWorkingDirectorysOwner(t *testing.T) {
	fixture := newEditFixture(t, `{"owners": {"corp": {"edit_checks": "lint"}}}`)
	t.Chdir(fixture.corp)

	output, code := runEditCheck(t, strings.NewReader(`{"session_id": `))
	require.Equal(t, 0, code)
	require.Empty(t, output)
	lines := readEditLog(t, fixture.data)
	require.Len(t, lines, 1)
	require.Equal(t, editcheck.Line{Batch: lines[0].Batch, Date: lines[0].Date, Ended: "unreadable-input", Event: editcheck.EventBatch, Owner: "corp", Profile: lines[0].Profile}, lines[0])
}

func TestEditCheckReadsNoInputInARunTabAndLogsItsBatch(t *testing.T) {
	fixture := newEditFixture(t, `{"owners": {"corp": {"edit_checks": "format,lint"}}}`)
	t.Setenv("ELE_RUN", "run-1")
	input := &unreadInput{}

	output, code := runEditCheck(t, input)
	require.Equal(t, 0, code)
	require.Empty(t, output)
	require.False(t, input.read)
	require.NoDirExists(t, filepath.Join(fixture.data, "hook-versions"))
	lines := readEditLog(t, fixture.data)
	require.Len(t, lines, 1)
	require.Equal(t, editcheck.RunTab, lines[0].Ended)
}

func TestEditCheckReleasesAPackageRunsHeldFindingOnceItsFileIsClean(t *testing.T) {
	fixture := newEditFixture(t, `{"owners": {"corp": {"edit_checks": "lint"}}}`)
	scripts := t.TempDir()
	output := filepath.Join(scripts, "output.txt")
	writeTestFile(t, scripts, "vet.sh", `cat "`+output+`"; exit 1`+"\n")
	manifest := `{"checks": [{"command": "task check", "forced": "task check", "kind": "test", "name": "check", "whole_tree": true}], "edit": [{"name": "vet", "package": "sh ` + filepath.Join(scripts, "vet.sh") + ` {packages}", "suffixes": [".txt"]}], "files": ["Taskfile.yml"], "forms": 1}`
	_, err := checkpoint.StoreManifest(context.Background(), fixture.corp, strings.NewReader(manifest), time.Now())
	require.NoError(t, err)
	writeTestFile(t, fixture.corp, "p/a.txt", "a = 1\n")
	batch := editBatch(t, fixture.corp, filepath.Join(fixture.corp, "p", "a.txt"))
	finding := "- vet: p/a.txt:1:1: a is unused"

	var hints []bool
	for _, named := range []string{"p/a.txt:1:1: a is unused", "p/c.txt:1:1: c is unused", "p/a.txt:1:1: a is unused"} {
		writeTestFile(t, scripts, "output.txt", named+"\n")
		hint, code := runEditCheck(t, strings.NewReader(batch))
		require.Equal(t, 0, code)
		hints = append(hints, strings.Contains(hint, finding))
	}
	require.Equal(t, []bool{true, false, true}, hints, "the run naming only an unedited file of the package releases the held finding, so it is hinted when it returns")
	var statuses []string
	for _, line := range readEditLog(t, fixture.data) {
		if line.Event == editcheck.EventFinding {
			statuses = append(statuses, line.File+" "+line.Status)
		}
	}
	require.Equal(t, []string{"p/a.txt hinted", "p/a.txt hinted"}, statuses)
}

func TestEditCheckRunsAFormOnlyForTheChecksTheOwnerTurnedOn(t *testing.T) {
	for options, want := range map[string][2]string{
		"format": {"a = 1\n", "- a.txt was formatted"},
		"lint":   {"a  = 1\n", "- lint: a.txt:1:1"},
	} {
		t.Run(options, func(t *testing.T) {
			fixture := newEditFixture(t, `{"owners": {"corp": {"edit_checks": "`+options+`"}}}`)
			storeEditManifest(t, fixture.corp, true)
			writeTestFile(t, fixture.corp, "a.txt", "a  = 1\n")

			output, code := runEditCheck(t, strings.NewReader(editBatch(t, fixture.corp, filepath.Join(fixture.corp, "a.txt"))))
			require.Equal(t, 0, code)
			require.Equal(t, want[0], readTestFile(t, fixture.corp, "a.txt"))
			require.Contains(t, output, want[1])
			require.Equal(t, 1, strings.Count(output, "\\n- "), output)
		})
	}
}

func TestEditCheckSaysNothingForABatchOfReadsOrInputItCannotRead(t *testing.T) {
	fixture := newEditFixture(t, `{"owners": {"corp": {"edit_checks": "format,lint"}}}`)
	storeEditManifest(t, fixture.corp, true)
	reads := editBatch(t, fixture.corp, `{"tool_name": "Read", "tool_input": {"file_path": "`+filepath.Join(fixture.corp, "Taskfile.yml")+`"}, "tool_response": "tasks"}`)
	writeTestFile(t, fixture.corp, "a.txt", "a  = 1\n")
	tooLarge := editBatch(t, fixture.corp, filepath.Join(fixture.corp, "a.txt"), `{"tool_name": "Read", "tool_input": {"file_path": "/big"}, "tool_response": "`+strings.Repeat("x", 16<<20)+`"}`)

	for name, input := range map[string]string{"a batch of Reads": reads, "input past 16 MiB holding an Edit": tooLarge, "malformed input": `{"session_id": `} {
		output, code := runEditCheck(t, strings.NewReader(input))
		require.Equal(t, 0, code, name)
		require.Empty(t, output, name)
	}
	require.Equal(t, "a  = 1\n", readTestFile(t, fixture.corp, "a.txt"))
}

func TestEditCheckStopsACheckThatRanOverItsOwnLimitForTheRestOfTheSession(t *testing.T) {
	fixture := newEditFixture(t, `{"owners": {"corp": {"edit_checks": "lint"}}}`)
	scripts := t.TempDir()
	runs := filepath.Join(scripts, "runs")
	writeTestFile(t, scripts, "slow.sh", `echo run >> "`+runs+`"; sleep 5`+"\n")
	manifest := `{"checks": [{"command": "task check", "forced": "task check", "kind": "test", "name": "check", "whole_tree": true}], "edit": [{"file": "sh ` + filepath.Join(scripts, "slow.sh") + ` {files}", "name": "slow", "suffixes": [".txt"]}], "files": ["Taskfile.yml"], "forms": 1}`
	_, err := checkpoint.StoreManifest(context.Background(), fixture.corp, strings.NewReader(manifest), time.Now())
	require.NoError(t, err)
	writeTestFile(t, fixture.corp, "a.txt", "a = 1\n")
	t.Cleanup(func(limit time.Duration) func() { return func() { editcheck.CheckLimit = limit } }(editcheck.CheckLimit))
	editcheck.CheckLimit = 300 * time.Millisecond
	batch := editBatch(t, fixture.corp, filepath.Join(fixture.corp, "a.txt"))

	runEditCheck(t, strings.NewReader(batch))
	runEditCheck(t, strings.NewReader(batch))
	require.Equal(t, "run\n", readTestFile(t, scripts, "runs"))
	var statuses []string
	for _, line := range readEditLog(t, fixture.data) {
		if line.Event == editcheck.EventCheck {
			statuses = append(statuses, line.Status)
		}
	}
	require.Equal(t, []string{editcheck.OverTime, editcheck.LeftOut}, statuses)
}

func TestRunCheckpointCIReDerivesAManifestWithoutTheFormsForAnOptedInOwner(t *testing.T) {
	fixture := newEditFixture(t, `{"owners": {"personal": {"edit_checks": "lint"}}}`)
	storeEditManifest(t, fixture.corp, false)
	storeEditManifest(t, fixture.personal, false)

	t.Chdir(fixture.corp)
	output, code := runCheckpoint(t, "ci")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, "Edit hook: not derived with forms 1")
	t.Chdir(fixture.personal)
	output, code = runCheckpoint(t, "ci")
	require.Equal(t, 1, code, output)
	require.Contains(t, output, "re-derive: "+fixture.personal+"'s owner has edit_checks set and the manifest was not derived with the edit hook's forms")
}

func TestSessionStartAtACompactionForgetsTheEditHintsAndKeepsTheStoppedChecks(t *testing.T) {
	fixture := newEditFixture(t, `{}`)
	path := filepath.Join(fixture.data, editStateDirectory, hookSession+".json")
	require.NoError(t, editcheck.UpdateState(path, func(state *editcheck.State) {
		state.Hold("", editcheck.Result{Findings: []editcheck.Finding{{Check: "lint", File: "a.txt", Fingerprint: "f1"}}, Root: fixture.corp})
		state.Slow = map[string][]string{fixture.corp: {"slow"}}
	}))
	var output bytes.Buffer

	require.Equal(t, 0, sessionStart(context.Background(), []string{"--no-sync"}, strings.NewReader(`{"session_id":"`+hookSession+`","source":"compact"}`), &output, &output), output.String())
	require.NoError(t, editcheck.UpdateState(path, func(state *editcheck.State) {
		require.Empty(t, state.Held)
		require.Equal(t, map[string][]string{fixture.corp: {"slow"}}, state.Slow)
	}))
}

func editBatch(t *testing.T, directory string, calls ...string) string {
	t.Helper()
	var entries []string
	for _, call := range calls {
		if strings.HasPrefix(call, "{") {
			entries = append(entries, call)
			continue
		}
		entries = append(entries, `{"tool_name": "Edit", "tool_input": {"file_path": "`+call+`"}, "tool_response": "The file `+call+` has been updated successfully."}`)
	}
	return `{"cwd": "` + directory + `", "session_id": "` + hookSession + `", "tool_calls": [` + strings.Join(entries, ", ") + `]}`
}

func newEditFixture(t *testing.T, config string) editFixture {
	t.Helper()
	home := t.TempDir()
	data := filepath.Join(home, "data")
	t.Setenv("ELE_HOME", data)
	t.Setenv("ELE_RUN", "")
	t.Setenv("CHECKPOINT_REVIEWED_DIR", filepath.Join(t.TempDir(), "reviewed"))
	repositories := map[string]string{}
	for _, owner := range []string{"corp", "personal"} {
		directory := filepath.Join(home, "w", owner, "repository")
		require.NoError(t, os.MkdirAll(directory, 0o700))
		runGit(t, directory, "init", "-q")
		writeTestFile(t, directory, "Taskfile.yml", "tasks: {}\n")
		runGit(t, directory, "add", "-A")
		runGit(t, directory, "commit", "-qm", "first")
		root, err := checkpoint.Root(context.Background(), directory)
		require.NoError(t, err)
		repositories[owner] = root
	}
	resolvedHome := filepath.Dir(filepath.Dir(filepath.Dir(repositories["corp"])))
	writeFile(t, filepath.Join(data, "owner-map.json"), `{"owners": ["corp", "personal"], "paths": {"`+filepath.Join(resolvedHome, "w", "corp")+`": "corp", "`+filepath.Join(resolvedHome, "w", "personal")+`": "personal"}}`)
	writeFile(t, filepath.Join(data, "config.json"), config)
	return editFixture{corp: repositories["corp"], data: data, personal: repositories["personal"]}
}

func readEditLog(t *testing.T, data string) []editcheck.Line {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(data, "logs", datadir.EditCheckLog))
	require.NoError(t, err)
	var lines []editcheck.Line
	for line := range strings.SplitSeq(strings.TrimSpace(string(content)), "\n") {
		var parsed editcheck.Line
		require.NoError(t, json.Unmarshal([]byte(line), &parsed))
		lines = append(lines, parsed)
	}
	return lines
}

func readTestFile(t *testing.T, root string, name string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(root, name))
	require.NoError(t, err)
	return string(content)
}

func runEditCheck(t *testing.T, input io.Reader) (string, int) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := editCheck(context.Background(), nil, input, &stdout, &stderr)
	require.Empty(t, stderr.String())
	return stdout.String(), code
}

func setManifestForms(t *testing.T, root string, forms any) {
	t.Helper()
	storeEditManifest(t, root, true)
	file, err := checkpoint.ReviewedFile(context.Background(), root)
	require.NoError(t, err)
	content, err := os.ReadFile(file + ".ci")
	require.NoError(t, err)
	var manifest map[string]any
	require.NoError(t, json.Unmarshal(content, &manifest))
	manifest["forms"] = forms
	content, err = json.Marshal(manifest)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(file+".ci", content, 0o600))
}

func storeEditManifest(t *testing.T, root string, forms bool) {
	t.Helper()
	scripts := t.TempDir()
	writeTestFile(t, scripts, "fmt.sh", editFormatter+"\n")
	writeTestFile(t, scripts, "lint.sh", editLinter+"\n")
	manifest := map[string]any{
		"checks": []map[string]any{{"command": "task check", "forced": "task check", "kind": "test", "name": "check", "whole_tree": true}},
		"files":  []string{"Taskfile.yml"},
	}
	if forms {
		manifest["edit"] = []map[string]any{
			{"fix": "sh " + filepath.Join(scripts, "fmt.sh") + " {files}", "name": "fmt", "ran": []int{0}, "suffixes": []string{".txt"}},
			{"file": "sh " + filepath.Join(scripts, "lint.sh") + " {files}", "name": "lint", "suffixes": []string{".txt"}},
		}
		manifest["forms"] = 1
	}
	content, err := json.Marshal(manifest)
	require.NoError(t, err)
	_, err = checkpoint.StoreManifest(context.Background(), root, bytes.NewReader(content), time.Now())
	require.NoError(t, err)
}

func (u *unreadInput) Read([]byte) (int, error) {
	u.read = true
	return 0, os.ErrClosed
}
