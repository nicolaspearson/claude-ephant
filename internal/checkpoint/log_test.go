package checkpoint

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const (
	valid       = `{"change":{"files":3,"lines":40},"findings":[{"category":"stale-claim","evidence":"read","origin":"fix","severity":"quality","source":"prose","stage":"rereview","summary":"Comment names the old flag.","verdict":"fixed"}],"mode":"full","mutations":{"failed":4,"inconclusive":1,"run":5},"notes":{"approved":0,"proposed":1},"rereview":"ran","scope":"delta"}`
	validReview = `{"change":{"files":2,"lines":30},"dropped":{"excluded":3,"minor":5,"raised":1},"findings":[{"anchor":{"answer":"kept","kind":"line"},"category":"absent-value","evidence":"traced","origin":"change","outcome":"drafted","severity":"defect","source":"bugs","stage":"review","summary":"Load dereferences a nil config.","verdict":"confirmed"}],"forge":"gitlab","mode":"full","notes":{"approved":0,"proposed":0},"reviewed":"0123456789abcdef0123456789abcdef01234567","scope":"mr","target":"!12"}`
)

func TestAppendAddsDateHeadRepositoryAndKeepsTheRecord(t *testing.T) {
	root, logPath := repository(t)
	record, problems, err := Problems(strings.NewReader(valid))
	require.NoError(t, err)
	require.Empty(t, problems)

	require.NoError(t, Append(context.Background(), root, record, logPath, time.Date(2026, 10, 20, 9, 5, 7, 0, time.FixedZone("x", 3600))))
	require.NoError(t, Append(context.Background(), root, record, logPath, time.Now()))

	lines := logLines(t, logPath)
	require.Len(t, lines, 2, "appended, not overwritten")
	head, err := git(context.Background(), root, "rev-parse", "HEAD")
	require.NoError(t, err)
	require.Equal(t, "2026-10-20T08:05:07Z", lines[0]["date"])
	require.Equal(t, strings.TrimSpace(head), lines[0]["head"])
	require.Equal(t, root, lines[0]["repository"])
	require.Equal(t, "rereview", lines[0]["findings"].([]any)[0].(map[string]any)["stage"])
	require.NotContains(t, lines[0], "duration", "no duration without a freeze time")
}

func TestAppendCarriesTheSessionInPlaceOfOneSupplied(t *testing.T) {
	root, logPath := repository(t)
	record := map[string]any{"session": "forged"}

	require.NoError(t, Append(context.Background(), root, record, logPath, time.Now()))
	t.Setenv("CLAUDE_CODE_SESSION_ID", "this-session")
	require.NoError(t, Append(context.Background(), root, record, logPath, time.Now()))

	lines := logLines(t, logPath)
	require.NotContains(t, lines[0], "session", "no session where the harness names none")
	require.Equal(t, "this-session", lines[1]["session"])
}

func TestAppendDropsNotesFromAnOlderSkill(t *testing.T) {
	root, logPath := repository(t)
	record, problems, err := Problems(strings.NewReader(valid))
	require.NoError(t, err)
	require.Empty(t, problems)
	require.Contains(t, record, "notes")

	require.NoError(t, Append(context.Background(), root, record, logPath, time.Now()))

	require.NotContains(t, logLines(t, logPath)[0], "notes")
	require.Contains(t, record, "notes", "the caller's record is left as it was")
}

func TestAppendKeepsTheFreezeTimeWhenTheLineIsNotWritten(t *testing.T) {
	root, _ := repository(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "this-session")
	run, err := RunFile(context.Background(), root, "this-session")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(run+".started", []byte("1\n"), 0o600))

	require.Error(t, Append(context.Background(), root, map[string]any{}, t.TempDir(), time.Now()))

	require.FileExists(t, run+".started")
}

func TestAppendKeysTheLineSortedAndCompact(t *testing.T) {
	root, logPath := repository(t)
	record, _, err := Problems(strings.NewReader(`{"z":1.0,"a":{"y":"<&>","b":1e2}}`))
	require.NoError(t, err)

	require.NoError(t, Append(context.Background(), root, record, logPath, time.Date(2026, 10, 20, 0, 0, 0, 0, time.UTC)))

	written, err := os.ReadFile(logPath)
	require.NoError(t, err)
	require.Regexp(t, `^\{"a":\{"b":1e2,"y":"<&>"\},"date":"2026-10-20T00:00:00Z","head":"[0-9a-f]{40}","mutations":\{"credited":0,"failed":0,"inconclusive":0,"run":0\},"repository":"[^"]+","z":1.0\}\n$`, string(written))
}

func TestAppendLeavesAnOpenRunsClockWhenLoggingAReview(t *testing.T) {
	root, logPath := repository(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "this-session")
	run, err := RunFile(context.Background(), root, "this-session")
	require.NoError(t, err)
	now := time.Now()
	started := strconv.FormatInt(now.Unix()-90, 10) + "\n"
	require.NoError(t, os.WriteFile(run+".started", []byte(started), 0o600))
	record, problems, err := Problems(strings.NewReader(validReview))
	require.NoError(t, err)
	require.Empty(t, problems)

	require.NoError(t, Append(context.Background(), root, record, logPath, now))

	require.NotContains(t, logLines(t, logPath)[0], "duration")
	content, err := os.ReadFile(run + ".started")
	require.NoError(t, err)
	require.Equal(t, started, string(content))
}

func TestAppendLeavesHeadEmptyBeforeTheFirstCommit(t *testing.T) {
	root := t.TempDir()
	runGit(t, root, "init", "-q")
	root, err := Root(context.Background(), root)
	require.NoError(t, err)
	t.Setenv("CHECKPOINT_REVIEWED_DIR", filepath.Join(t.TempDir(), "reviewed"))
	logPath := filepath.Join(t.TempDir(), "checkpoints.jsonl")

	require.NoError(t, Append(context.Background(), root, map[string]any{}, logPath, time.Now()))

	require.Equal(t, "", logLines(t, logPath)[0]["head"])
}

func TestAppendStoresAReworkLineTheStatsRead(t *testing.T) {
	root, logPath := repository(t)
	record, problems, err := Problems(strings.NewReader(with(t, func(record map[string]any) {
		delete(record, "mutations")
		record["regate"] = []any{[]any{"lint", "test"}}
		record["rereview_files"] = []any{"bugs"}
		record["rework"], record["version"] = true, recordVersion
	})))
	require.NoError(t, err)
	require.Empty(t, problems)

	require.NoError(t, Append(context.Background(), root, record, logPath, time.Now()))

	stored := logLines(t, logPath)[0]
	require.Equal(t, true, stored["rework"])
	require.Equal(t, []any{[]any{"lint", "test"}}, stored["regate"])
	require.Equal(t, []any{"bugs"}, stored["rereview_files"])
	written, err := os.ReadFile(logPath)
	require.NoError(t, err)
	// Stats leave out a run over a temp directory, which the test repository is.
	moved := strings.Replace(string(written), `"repository":"`+root+`"`, `"repository":"/r"`, 1)
	require.NotEqual(t, string(written), moved)
	output := writeStats(t, writeStatsLog(t, strings.TrimSuffix(moved, "\n")), 30)
	require.Contains(t, output, "\nReworks: 1 of 1 checkpoints logging them were one\n")
	require.Contains(t, output, "\nRe-gates: 1 rounds in 1 of 1 checkpoints; checks rerun: lint 1, test 1\n")
}

func TestAppendTimesTheRunFromTheFirstFreezeAndEndsIt(t *testing.T) {
	root, logPath := repository(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "this-session")
	run, err := RunFile(context.Background(), root, "this-session")
	require.NoError(t, err)
	other, err := RunFile(context.Background(), root, "another-session")
	require.NoError(t, err)
	now := time.Now()
	for _, started := range []string{"", "0x10\n", "12\n34\n"} {
		require.NoError(t, os.WriteFile(run+".started", []byte(started), 0o600))
		require.NoError(t, Append(context.Background(), root, map[string]any{}, logPath, now))
	}
	require.NoError(t, os.WriteFile(other+".started", []byte(strconv.FormatInt(now.Unix()-5, 10)+"\n"), 0o600))
	require.NoError(t, os.WriteFile(run+".started", []byte(strconv.FormatInt(now.Unix()-90, 10)+"\n"), 0o600))
	require.NoError(t, Append(context.Background(), root, map[string]any{}, logPath, now))

	lines := logLines(t, logPath)
	for _, line := range lines[:3] {
		require.NotContains(t, line, "duration", "an unreadable freeze time is logged without a duration")
	}
	require.Equal(t, json.Number("90"), lines[3]["duration"], "another session's run on the same repository keeps its own clock")
	require.NoFileExists(t, run+".started", "freeze time removed once logged")
	require.FileExists(t, other+".started")
}

func TestLogPathDefaultsToTheDataDirectory(t *testing.T) {
	directory := t.TempDir()
	t.Setenv("CHECKPOINT_LOG", "")
	t.Setenv("ELE_HOME", directory)

	path, err := LogPath()

	require.NoError(t, err)
	require.Equal(t, filepath.Join(directory, "logs", "checkpoints.jsonl"), path)
}

func TestLogPathPrefersCheckpointLog(t *testing.T) {
	override := filepath.Join(t.TempDir(), "elsewhere.jsonl")
	t.Setenv("CHECKPOINT_LOG", override)
	t.Setenv("ELE_HOME", t.TempDir())

	path, err := LogPath()

	require.NoError(t, err)
	require.Equal(t, override, path)
}

func TestProblemsAcceptsAValidRecord(t *testing.T) {
	for name, record := range map[string]string{
		"a finding no other reviewer raised": with(t, func(record map[string]any) { finding(record)["also_raised_by"] = []any{} }),
		"a finding raised by two reviewers":  with(t, func(record map[string]any) { finding(record)["also_raised_by"] = []any{"bugs"} }),
		"an older skill's with no mutations": with(t, func(record map[string]any) { delete(record, "mutations") }),
		"an older version with no rework fields": with(t, func(record map[string]any) {
			delete(record, "mutations")
			record["version"] = mutateVersion
		}),
		"empty findings":            with(t, func(record map[string]any) { record["findings"] = []any{} }),
		"no notes":                  with(t, func(record map[string]any) { delete(record, "notes") }),
		"notes from an older skill": with(t, func(record map[string]any) { record["notes"] = "x" }),
		"review":                    validReview,
		"review of this version":    withReview(t, func(record map[string]any) { record["version"] = recordVersion }),
		"review on a local branch": withReview(t, func(record map[string]any) {
			record["scope"], record["target"] = "local-branch", "feature/x"
			delete(record, "forge")
			finding(record)["outcome"] = "raw"
			delete(finding(record), "anchor")
		}),
		"review on github":                  withReview(t, func(record map[string]any) { record["forge"] = "github" }),
		"review replacing its earlier line": withReview(t, func(record map[string]any) { record["replaces"] = true }),
		"review with a declined finding": withReview(t, func(record map[string]any) {
			finding(record)["outcome"] = "discarded"
			delete(finding(record), "anchor")
		}),
		"review with a moved range": withReview(t, func(record map[string]any) {
			finding(record)["anchor"] = map[string]any{"answer": "moved", "kind": "range"}
		}),
		"review with a refused range": withReview(t, func(record map[string]any) {
			finding(record)["outcome"] = "discarded"
			finding(record)["anchor"] = map[string]any{"answer": "refused", "kind": "range"}
		}),
		"review with a refuted finding": withReview(t, func(record map[string]any) {
			finding(record)["verdict"] = "refuted"
			delete(finding(record), "anchor")
			delete(finding(record), "outcome")
		}),
		"review with an unanchored finding": withReview(t, func(record map[string]any) {
			finding(record)["anchor"] = map[string]any{"kind": "none"}
		}),
		"review with an unread pending anchor": withReview(t, func(record map[string]any) {
			record["forge"] = "github"
			finding(record)["anchor"] = map[string]any{"answer": "unread", "kind": "line"}
		}),
		"review with no notes":                     withReview(t, func(record map[string]any) { delete(record, "notes") }),
		"review written by a skill that publishes": withReview(t, func(record map[string]any) { finding(record)["outcome"] = "published" }),
		"this version with a rework and two re-gates": with(t, func(record map[string]any) {
			delete(record, "mutations")
			record["regate"] = []any{[]any{"lint", "test"}, []any{"plan check .documentation/plans/a.md"}}
			record["rereview_files"] = []any{"bugs", "spec"}
			record["rework"], record["version"] = true, recordVersion
		}),
		"this version with a skipped re-review": with(t, func(record map[string]any) {
			delete(record, "mutations")
			record["regate"], record["rereview"] = []any{}, "skipped"
			record["rework"], record["version"] = false, recordVersion
		}),
		"this version with mutations made by hand": with(t, func(record map[string]any) {
			delete(record, "mutations")
			record["hand_mutations"] = map[string]any{"failed": 1, "inconclusive": 0, "run": 2}
			record["regate"], record["rereview_files"] = []any{}, []any{"bugs"}
			record["rework"], record["version"] = false, recordVersion
		}),
		"valid": valid,
	} {
		t.Run(name, func(t *testing.T) {
			_, problems, err := Problems(strings.NewReader(record))
			require.NoError(t, err)
			require.Empty(t, problems)
		})
	}
}

func TestProblemsRefusesARecordTheStatsWouldMisread(t *testing.T) {
	for _, test := range []struct {
		name    string
		record  string
		problem string
	}{
		{"also_raised_by names a source twice", with(t, func(record map[string]any) { finding(record)["also_raised_by"] = []any{"bugs", "bugs"} }), "findings[0].also_raised_by names a source twice"},
		{"also_raised_by not a list", with(t, func(record map[string]any) { finding(record)["also_raised_by"] = "bugs" }), "findings[0].also_raised_by is not a list of sources"},
		{"also_raised_by repeats the source, first", with(t, func(record map[string]any) { finding(record)["also_raised_by"] = []any{"prose", "bugs"} }), `findings[0].also_raised_by repeats its source "prose"`},
		{"also_raised_by with an empty source", with(t, func(record map[string]any) { finding(record)["also_raised_by"] = []any{""} }), "findings[0].also_raised_by is not a list of sources"},
		{"category not kebab-case", with(t, func(record map[string]any) { finding(record)["category"] = "Stale Comment" }), `findings[0].category "Stale Comment" is not kebab-case`},
		{"category with a trailing newline", with(t, func(record map[string]any) { finding(record)["category"] = "stale-comment\n" }), `findings[0].category "stale-comment\n" is not kebab-case`},
		{"change missing", with(t, func(record map[string]any) { delete(record, "change") }), "change.files is not a whole number"},
		{"checkpoint with a confirmed verdict", with(t, func(record map[string]any) { finding(record)["verdict"] = "confirmed" }), `findings[0].verdict "confirmed" is not one of deliberate, fixed, open, refuted`},
		{"checkpoint with a forge", with(t, func(record map[string]any) { record["forge"] = "gitlab" }), "forge belongs to a review scope; leave it out"},
		{"checkpoint with an anchor", with(t, func(record map[string]any) { finding(record)["anchor"] = map[string]any{"kind": "none"} }), "findings[0].anchor belongs to a finding sent to the forge; leave it out"},
		{"checkpoint with an outcome", with(t, func(record map[string]any) { finding(record)["outcome"] = "published" }), "findings[0].outcome belongs to a review scope; leave it out"},
		{"checkpoint with dropped", with(t, func(record map[string]any) { record["dropped"] = map[string]any{"excluded": 1} }), "dropped belongs to a review scope; leave it out"},
		{"checkpoint with replaces", with(t, func(record map[string]any) { record["replaces"] = true }), "replaces belongs to a review scope; leave it out"},
		{"checkpoint with reviewed", with(t, func(record map[string]any) { record["reviewed"] = "0123456789abcdef0123456789abcdef01234567" }), "reviewed belongs to a review scope; leave it out"},
		{"checkpoint with target", with(t, func(record map[string]any) { record["target"] = "!12" }), "target belongs to a review scope; leave it out"},
		{"duration supplied", with(t, func(record map[string]any) { record["duration"] = 60 }), "duration is derived from the freeze that opened the run; leave it out"},
		{"empty stdin", "", "no record on stdin"},
		{"finding not an object", with(t, func(record map[string]any) { record["findings"] = []any{"x"} }), "findings[0] is not an object"},
		{"finding without source", with(t, func(record map[string]any) { finding(record)["source"] = "" }), "findings[0] has no source"},
		{"finding without summary", with(t, func(record map[string]any) { delete(finding(record), "summary") }), "findings[0] has no summary"},
		{"findings not a list", with(t, func(record map[string]any) { record["findings"] = "x" }), "findings is not a list"},
		{"fractional count", with(t, func(record map[string]any) { record["change"].(map[string]any)["lines"] = 1.5 }), "change.lines is not a whole number"},
		{"hand mutations failed past run", with(t, func(record map[string]any) {
			record["hand_mutations"] = map[string]any{"failed": 3, "inconclusive": 0, "run": 2}
		}), "hand_mutations.failed plus hand_mutations.inconclusive exceeds hand_mutations.run"},
		{"hand mutations not counts", with(t, func(record map[string]any) { record["hand_mutations"] = 2 }), "hand_mutations.run is not a whole number"},
		{"local-branch review with a forge", withReview(t, func(record map[string]any) {
			record["scope"], record["target"] = "local-branch", "feature/x"
			finding(record)["outcome"] = "raw"
			delete(finding(record), "anchor")
		}), "forge belongs to an mr review; leave it out"},
		{"more mutations failed than run", with(t, func(record map[string]any) { record["mutations"].(map[string]any)["failed"] = 9 }), "mutations.failed plus mutations.inconclusive exceeds mutations.run"},
		{"mr review missing forge", withReview(t, func(record map[string]any) { delete(record, "forge") }), "forge null is not one of github, gitlab"},
		{"mr review with an unknown forge", withReview(t, func(record map[string]any) { record["forge"] = "bitbucket" }), `forge "bitbucket" is not one of github, gitlab`},
		{"mutations not an object", with(t, func(record map[string]any) { record["mutations"] = "x" }), "mutations.failed is not a whole number"},
		{"mutations one over run", with(t, func(record map[string]any) { record["mutations"].(map[string]any)["failed"] = 5 }), "mutations.failed plus mutations.inconclusive exceeds mutations.run"},
		{"negative count", with(t, func(record map[string]any) { record["mutations"].(map[string]any)["run"] = -1 }), "mutations.run is not a whole number"},
		{"not an object", "[]", "the record is not an object"},
		{"regate not a list", with(t, func(record map[string]any) { record["regate"] = "test" }), "regate is not a list of rounds"},
		{"regate with an empty check", with(t, func(record map[string]any) { record["regate"] = []any{[]any{"test", ""}} }), "regate[0] is not a list of the check names its round printed"},
		{"regate with an empty round", with(t, func(record map[string]any) { record["regate"] = []any{[]any{}} }), "regate[0] is not a list of the check names its round printed"},
		{"rereview missing", with(t, func(record map[string]any) { delete(record, "rereview") }), "rereview null is not one of ran, skipped"},
		{"rereview_files empty", with(t, func(record map[string]any) { record["rereview_files"] = []any{} }), "rereview_files is not a list of the reviewer files the re-review read"},
		{"rereview_files naming an unknown file", with(t, func(record map[string]any) { record["rereview_files"] = []any{"prose"} }), `rereview_files[0] "prose" is not one of bugs, conventions-prose, spec`},
		{"rereview_files of lists", with(t, func(record map[string]any) { record["rereview_files"] = []any{[]any{}, []any{}} }), `rereview_files[0] [] is not one of bugs, conventions-prose, spec`},
		{"rereview_files on a skipped re-review", with(t, func(record map[string]any) {
			record["rereview"], record["rereview_files"] = "skipped", []any{"bugs"}
		}), "rereview_files belongs to a re-review that ran; leave it out"},
		{"rereview_files repeating a file", with(t, func(record map[string]any) { record["rereview_files"] = []any{"bugs", "bugs"} }), `rereview_files[1] repeats "bugs"`},
		{"review in small mode", withReview(t, func(record map[string]any) { record["mode"] = "small" }), `mode "small" is not one of full`},
		{"review missing dropped", withReview(t, func(record map[string]any) { delete(record, "dropped") }), "dropped.excluded is not a whole number"},
		{"review missing outcome on a confirmed finding", withReview(t, func(record map[string]any) { delete(finding(record), "outcome") }), "findings[0].outcome null is not one of discarded, drafted, published, raw, skipped, unanswered"},
		{"review missing outcome on an open finding", withReview(t, func(record map[string]any) {
			finding(record)["verdict"] = "open"
			delete(finding(record), "outcome")
		}), "findings[0].outcome null is not one of discarded, drafted, published, raw, skipped, unanswered"},
		{"review missing target", withReview(t, func(record map[string]any) { delete(record, "target") }), "a review has no target"},
		{"review with a drafted finding and no anchor", withReview(t, func(record map[string]any) { delete(finding(record), "anchor") }), "findings[0].anchor is required on a drafted finding"},
		{"review with a fix origin", withReview(t, func(record map[string]any) { finding(record)["origin"] = "fix" }), `findings[0].origin "fix" is not one of change`},
		{"review with a fixed verdict", withReview(t, func(record map[string]any) { finding(record)["verdict"] = "fixed" }), `findings[0].verdict "fixed" is not one of confirmed, open, refuted`},
		{"review with a kept anchor on a discarded finding", withReview(t, func(record map[string]any) { finding(record)["outcome"] = "discarded" }), `findings[0].anchor.answer "kept" is not one of refused`},
		{"review with a published finding and no anchor", withReview(t, func(record map[string]any) {
			finding(record)["outcome"] = "published"
			delete(finding(record), "anchor")
		}), "findings[0].anchor is required on a published finding"},
		{"review with a published finding read unread", withReview(t, func(record map[string]any) {
			finding(record)["outcome"] = "published"
			finding(record)["anchor"] = map[string]any{"answer": "unread", "kind": "line"}
		}), `findings[0].anchor.answer "unread" is not one of kept, moved`},
		{"review with a refused anchor on a drafted finding", withReview(t, func(record map[string]any) {
			finding(record)["anchor"] = map[string]any{"answer": "refused", "kind": "line"}
		}), `findings[0].anchor.answer "refused" is not one of kept, moved, unread`},
		{"review with a rereview stage", withReview(t, func(record map[string]any) { finding(record)["stage"] = "rereview" }), `findings[0].stage "rereview" is not one of review`},
		{"review with a short reviewed SHA", withReview(t, func(record map[string]any) { record["reviewed"] = "0123456" }), `reviewed "0123456" is not a full commit SHA`},
		{"review with an anchor missing its answer", withReview(t, func(record map[string]any) {
			finding(record)["anchor"] = map[string]any{"kind": "range"}
		}), "findings[0].anchor.answer null is not one of kept, moved, unread"},
		{"review with an anchor on a raw finding", withReview(t, func(record map[string]any) { finding(record)["outcome"] = "raw" }), "findings[0].anchor belongs to a finding sent to the forge; leave it out"},
		{"review with an anchor that is not an object", withReview(t, func(record map[string]any) { finding(record)["anchor"] = "line" }), "findings[0].anchor is not an object"},
		{"review with an answer on an unanchored finding", withReview(t, func(record map[string]any) {
			finding(record)["anchor"] = map[string]any{"answer": "kept", "kind": "none"}
		}), "findings[0].anchor.answer is absent on an unanchored finding; leave it out"},
		{"review with an answer on an unanchored published finding", withReview(t, func(record map[string]any) {
			finding(record)["outcome"] = "published"
			finding(record)["anchor"] = map[string]any{"answer": "kept", "kind": "none"}
		}), "findings[0].anchor.answer is absent on an unanchored finding; leave it out"},
		{"review with an outcome on a refuted finding", withReview(t, func(record map[string]any) { finding(record)["verdict"] = "refuted" }), "findings[0].outcome is absent on a refuted finding, which is never shown; leave it out"},
		{"review with an unanchored discarded finding", withReview(t, func(record map[string]any) {
			finding(record)["outcome"] = "discarded"
			finding(record)["anchor"] = map[string]any{"kind": "none"}
		}), `findings[0].anchor.kind "none" is not one of line, range`},
		{"review with an unknown anchor kind", withReview(t, func(record map[string]any) {
			finding(record)["anchor"] = map[string]any{"answer": "kept", "kind": "file"}
		}), `findings[0].anchor.kind "file" is not one of line, none, range`},
		{"review with an unknown outcome", withReview(t, func(record map[string]any) { finding(record)["outcome"] = "posted" }), `findings[0].outcome "posted" is not one of discarded, drafted, published, raw, skipped, unanswered`},
		{"review with hand mutations", withReview(t, func(record map[string]any) {
			record["hand_mutations"] = map[string]any{"failed": 0, "inconclusive": 0, "run": 0}
		}), "hand_mutations is absent on a review; leave it out"},
		{"review with mutations", withReview(t, func(record map[string]any) {
			record["mutations"] = map[string]any{"failed": 0, "inconclusive": 0, "run": 0}
		}), "mutations is absent on a review, since none runs; leave it out"},
		{"review with regate", withReview(t, func(record map[string]any) { record["regate"] = []any{} }), "regate is absent on a review, since none runs; leave it out"},
		{"review with replaces false", withReview(t, func(record map[string]any) { record["replaces"] = false }), "replaces is true or absent"},
		{"review with rereview", withReview(t, func(record map[string]any) { record["rereview"] = "ran" }), "rereview is absent on a review, since none runs; leave it out"},
		{"review with rework", withReview(t, func(record map[string]any) { record["rework"] = false }), "rework is absent on a review, since none runs; leave it out"},
		{"rework not a boolean", with(t, func(record map[string]any) { record["rework"] = "yes" }), "rework is true or false"},
		{"scope missing", with(t, func(record map[string]any) { delete(record, "scope") }), "scope null is not one of branch, delta, local-branch, mr, uncommitted"},
		{"severity missing", with(t, func(record map[string]any) { delete(finding(record), "severity") }), "findings[0].severity null is not one of blocker, defect, nit, quality"},
		{"this version sending mutations", with(t, func(record map[string]any) { record["version"] = recordVersion }), "mutations come from ele mutate's counts in this session's runs; leave it out, and send mutations made by hand as hand_mutations"},
		{"this version without regate", with(t, func(record map[string]any) { record["version"] = recordVersion }), "regate is required: the check names each re-gate round printed, [] for none"},
		{"this version without rereview_files", with(t, func(record map[string]any) { record["version"] = recordVersion }), "rereview_files is required on a re-review that ran: each reviewer file it read"},
		{"this version without rework", with(t, func(record map[string]any) { record["version"] = recordVersion }), "rework is required: true where this checkpoint reviews a change asked for after the last one's report, else false"},
		{"two records", valid + " " + valid, "2 records on stdin; send one per checkpoint"},
		{"unknown mode", with(t, func(record map[string]any) { record["mode"] = "medium" }), `mode "medium" is not one of full, small`},
		{"unknown origin", with(t, func(record map[string]any) { finding(record)["origin"] = "unknown" }), `findings[0].origin "unknown" is not one of change, earlier, fix`},
		{"unknown scope", with(t, func(record map[string]any) { record["scope"] = "staged" }), `scope "staged" is not one of branch, delta, local-branch, mr, uncommitted`},
		{"unknown severity", with(t, func(record map[string]any) { finding(record)["severity"] = "major" }), `findings[0].severity "major" is not one of blocker, defect, nit, quality`},
		{"unknown stage", with(t, func(record map[string]any) { finding(record)["stage"] = "lint" }), `findings[0].stage "lint" is not one of gate, mutation, rereview, review, user`},
		{"unknown verdict", with(t, func(record map[string]any) { finding(record)["verdict"] = "wontfix" }), `findings[0].verdict "wontfix" is not one of deliberate, fixed, open, refuted`},
		{"version newer than this ele's", with(t, func(record map[string]any) { record["version"] = recordVersion + 1 }), fmt.Sprintf("version %d is newer than this ele's %d; upgrade ele", recordVersion+1, recordVersion)},
		{"version not whole", with(t, func(record map[string]any) { record["version"] = 1.5 }), "version 1.5 is not a whole number"},
		{"whitespace stdin", "  ", "no record on stdin"},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, problems, err := Problems(strings.NewReader(test.record))
			require.NoError(t, err)
			require.Contains(t, problems, test.problem)
		})
	}
}

func TestProblemsReportsInputThatIsNotJSON(t *testing.T) {
	_, _, err := Problems(strings.NewReader(`{"mode":`))
	require.Error(t, err)
}

func TestReviewedFileKeysByTheRepositoryRootAsRecordsWrittenBeforeThePort(t *testing.T) {
	root, _ := repository(t)
	require.NoError(t, os.MkdirAll(filepath.Join(root, "sub"), 0o700))

	fromRoot, err := ReviewedFile(context.Background(), root)
	require.NoError(t, err)
	fromSubdirectory, err := ReviewedFile(context.Background(), filepath.Join(root, "sub"))
	require.NoError(t, err)

	require.Equal(t, fromRoot, fromSubdirectory)
	shasum, err := exec.Command("sh", "-c", `printf '%s' "$1" | shasum | cut -d' ' -f1`, "sh", root).Output()
	require.NoError(t, err)
	require.Equal(t, filepath.Join(os.Getenv("CHECKPOINT_REVIEWED_DIR"), strings.TrimSpace(string(shasum))), fromRoot)
}

func TestRootKeepsATrailingSpaceInThePath(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "repository ")
	require.NoError(t, os.Mkdir(directory, 0o700))
	runGit(t, directory, "init", "-q")

	root, err := Root(context.Background(), directory)

	require.NoError(t, err)
	require.True(t, strings.HasSuffix(root, "repository "), root)
}

func TestRunProblemsHoldsOnlyASkippedReReviewOfThisVersionToTheLastFreezesMoves(t *testing.T) {
	root := project(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", session)
	record := func(rereview string, version int) map[string]any {
		t.Helper()
		parsed, problems, err := Problems(strings.NewReader(with(t, func(record map[string]any) {
			delete(record, "mutations")
			record["regate"], record["rereview"] = []any{}, rereview
			record["rework"], record["version"] = false, version
			if rereview == "ran" {
				record["rereview_files"] = []any{"bugs"}
			}
		})))
		require.NoError(t, err)
		require.Empty(t, problems)
		return parsed
	}
	runProblems := func(record map[string]any) []string {
		t.Helper()
		problems, err := RunProblems(context.Background(), root, record)
		require.NoError(t, err)
		return problems
	}
	require.Empty(t, runProblems(record("skipped", skipVersion)), "no run, no moves")
	writeFile(t, root, "main.go", "package main // reviewed\n")
	freeze(t, root, FreezeOptions{StartsRun: true}, "main.go")
	writeFile(t, root, "main.go", "package main // fixed\n")
	writeFile(t, root, "new.go", "package main // new\n")
	freeze(t, root, FreezeOptions{}, "main.go", "new.go")

	require.Equal(t, []string{"rereview is skipped, but main.go, new.go moved since the reviewed freeze; have the fixes re-reviewed, freeze again, record, and log rereview ran"}, runProblems(record("skipped", skipVersion)))
	require.Empty(t, runProblems(record("ran", skipVersion)))
	require.Empty(t, runProblems(record("skipped", reworkVersion)), "an older version is held to no rule it predates")

	writeFile(t, root, "main.go", "package main // reviewed\n")
	require.NoError(t, os.Remove(filepath.Join(root, "new.go")))
	freeze(t, root, FreezeOptions{}, "main.go")
	require.Empty(t, runProblems(record("skipped", skipVersion)), "a fix undone moves nothing the review did not see")

	writeFile(t, root, "main.go", "package main // fixed again\n")
	freeze(t, root, FreezeOptions{}, "main.go")
	require.NotEmpty(t, runProblems(record("skipped", skipVersion)))
	freeze(t, root, FreezeOptions{StartsRun: true}, "main.go")
	require.Empty(t, runProblems(record("skipped", skipVersion)), "a new run drops the unlogged run's moves")
}

func edited(t *testing.T, base string, change func(record map[string]any)) string {
	t.Helper()
	var record map[string]any
	require.NoError(t, json.Unmarshal([]byte(base), &record))
	change(record)
	encoded, err := json.Marshal(record)
	require.NoError(t, err)
	return string(encoded)
}

func finding(record map[string]any) map[string]any {
	return record["findings"].([]any)[0].(map[string]any)
}

func logLines(t *testing.T, path string) []map[string]any {
	t.Helper()
	written, err := os.ReadFile(path)
	require.NoError(t, err)
	var lines []map[string]any
	for line := range strings.SplitSeq(strings.TrimSuffix(string(written), "\n"), "\n") {
		decoder := json.NewDecoder(strings.NewReader(line))
		decoder.UseNumber()
		var decoded map[string]any
		require.NoError(t, decoder.Decode(&decoded))
		lines = append(lines, decoded)
	}
	return lines
}

func repository(t *testing.T) (string, string) {
	t.Helper()
	directory := t.TempDir()
	runGit(t, directory, "init", "-q")
	runGit(t, directory, "commit", "-q", "--allow-empty", "-m", "first")
	root, err := Root(context.Background(), directory)
	require.NoError(t, err)
	t.Setenv("CHECKPOINT_REVIEWED_DIR", filepath.Join(t.TempDir(), "reviewed"))
	return root, filepath.Join(t.TempDir(), "logs", "checkpoints.jsonl")
}

func runGit(t *testing.T, root string, args ...string) {
	t.Helper()
	command := exec.Command("git", append([]string{"-C", root, "-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"}, args...)...)
	output, err := command.CombinedOutput()
	require.NoError(t, err, string(output))
}

func with(t *testing.T, change func(record map[string]any)) string {
	t.Helper()
	return edited(t, valid, change)
}

func withReview(t *testing.T, change func(record map[string]any)) string {
	t.Helper()
	return edited(t, validReview, change)
}
