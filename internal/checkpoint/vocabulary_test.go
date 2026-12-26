package checkpoint

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestGateProblemsHoldsAGateCheckToItsRepositorysManifestOrThePlanCheck(t *testing.T) {
	root, _ := repository(t)
	other, _ := repository(t)
	unparsed, _ := repository(t)
	mistyped, _ := repository(t)
	stored := t.TempDir()
	runGit(t, stored, "init", "-q")
	storedRoot, err := Root(context.Background(), stored)
	require.NoError(t, err)
	ctx := context.Background()
	for _, path := range []string{root, storedRoot, unparsed, mistyped} {
		_, err = StoreManifest(ctx, path, strings.NewReader(`{"checks": [{"command": "task lint", "forced": "task lint", "kind": "lint", "name": "lint", "whole_tree": true}]}`), time.Now())
		require.NoError(t, err)
	}
	unparsedFile, err := manifestFile(ctx, unparsed)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(unparsedFile, []byte("{"), 0o600))
	mistypedFile, err := manifestFile(ctx, mistyped)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(mistypedFile, []byte(`{"checks": "x"}`), 0o600))
	require.NoError(t, os.MkdirAll(filepath.Join(storedRoot, "sub"), 0o700))
	gate := func(check string, named string) map[string]any {
		finding := map[string]any{"category": "lint", "check": check, "evidence": "run", "origin": "change", "severity": "nit", "source": gateSource, "stage": "gate", "summary": "s", "verdict": "fixed"}
		if named != "" {
			finding["repository"] = named
		}
		return finding
	}
	record := func(version int, findings ...any) map[string]any {
		return map[string]any{"findings": findings, "version": jsonNumber(version)}
	}
	gateProblems := func(record map[string]any) []string {
		t.Helper()
		problems, _, err := GateProblems(ctx, root, record)
		require.NoError(t, err)
		return problems
	}

	require.Empty(t, gateProblems(record(recordVersion, gate("lint", ""), gate("ele plan check", ""), gate("ele plan check .documentation/plans/a.md", other), gate("lint", storedRoot), gate("lint", filepath.Join(storedRoot, "sub")))))
	require.Equal(t, []string{
		`findings[0].check "test" is not a check the CI manifest of ` + root + ` stores, nor ele plan check; name one of lint, ele plan check`,
		`findings[1].check "lint": no CI manifest is stored for ` + other + `; ele checkpoint ci stores one`,
	}, gateProblems(record(recordVersion, gate("test", ""), gate("lint", other))))
	outside := t.TempDir()
	require.Equal(t, []string{`findings[0].check "lint": ` + outside + ` is not inside a git repository`}, gateProblems(record(recordVersion, gate("lint", outside))))
	for named, file := range map[string]string{mistyped: mistypedFile, unparsed: unparsedFile} {
		problems := gateProblems(record(recordVersion, gate("lint", named)))
		require.Len(t, problems, 1)
		require.True(t, strings.HasPrefix(problems[0], `findings[0].check "lint": the CI manifest `+file+` does not parse: `), problems[0])
		require.True(t, strings.HasSuffix(problems[0], "; ele checkpoint ci --store replaces it"), problems[0])
	}
	require.Empty(t, gateProblems(record(skipVersion, gate("test", ""))), "an older record is held to no rule it predates")
	require.Empty(t, gateProblems(record(recordVersion, gate("test", "relative/path"))), "Problems refuses a relative repository")
}

func TestGateProblemsKindsAreTheManifestsThatWithKindsWritesOverASentOne(t *testing.T) {
	root, _ := repository(t)
	ctx := context.Background()
	_, err := StoreManifest(ctx, root, strings.NewReader(`{"checks": [{"command": "task fmt", "forced": "task fmt", "kind": "format", "name": "fmt", "whole_tree": true}]}`), time.Now())
	require.NoError(t, err)
	finding := func(stage string, check string) map[string]any {
		finding := map[string]any{"category": "formatting", "evidence": "run", "kind": "test", "origin": "change", "severity": "nit", "source": gateSource, "stage": stage, "summary": "s", "verdict": "fixed"}
		if check != "" {
			finding["check"] = check
		}
		return finding
	}
	record := map[string]any{"findings": []any{finding("gate", "fmt"), finding("gate", "ele plan check"), finding("review", "")}, "version": jsonNumber(recordVersion)}

	problems, kinds, err := GateProblems(ctx, root, record)

	require.NoError(t, err)
	require.Empty(t, problems)
	require.Equal(t, map[int]string{0: "format"}, kinds)
	stamped := WithKinds(record, kinds)["findings"].([]any)
	require.Equal(t, "format", stamped[0].(map[string]any)["kind"])
	require.NotContains(t, stamped[1].(map[string]any), "kind")
	require.NotContains(t, stamped[2].(map[string]any), "kind")
	require.Equal(t, "test", record["findings"].([]any)[0].(map[string]any)["kind"], "the record sent is left as it was")
}

func TestLogReferenceListsEveryCategoryTheBinaryHolds(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "..", "plugin", "skills", "checkpoint", "references", "LOG.md"))
	require.NoError(t, err)
	_, bullet, found := strings.Cut(string(content), "\n- `category`:")
	require.True(t, found, "LOG.md has a category bullet")
	bullet, _, _ = strings.Cut(bullet, "\n- `")
	_, bullet, found = strings.Cut(bullet, "The list:")
	require.True(t, found, "the category bullet names its list")
	var named []string
	for _, match := range regexp.MustCompile("`([a-z]+(?:-[a-z]+)*)`").FindAllStringSubmatch(bullet, -1) {
		named = append(named, match[1])
	}
	require.Equal(t, categoryNames(false), named)
}

func TestMapCategoryNamesEveryOldCategoryOnTheList(t *testing.T) {
	for old, mapped := range map[string]string{
		"absent-value":          "absent-value",
		"dead-link":             "stale-claim",
		"edge-case":             "logic",
		"flaky-timeout":         "flaky-test",
		"logic-error":           "logic",
		"made-up":               otherCategory,
		"nil-pointer":           "absent-value",
		"overstated-claim":      "overclaim",
		"overstated-tick":       "tick-line",
		"pointer-comment":       "document-pointer",
		"redundant-guard":       "dead-code",
		"secret-leak":           "security",
		"stale-comment":         "stale-claim",
		"stale-plan-line":       "progress-line",
		"test-coverage":         "untested",
		"tick-format":           "tick-line",
		"undefined-term":        "wording",
		"unobservable-thing":    "overclaim",
		"unreachable-done-when": "plan-item",
		"wording":               "wording",
		"wrong-output":          "logic",
	} {
		require.Equal(t, mapped, MapCategory(old), old)
	}
	for old, mapped := range categoryAliases {
		require.True(t, listed(mapped), "alias %s names %s, off the list", old, mapped)
		require.False(t, listed(old), "alias %s is on the list", old)
	}
	for _, rule := range categoryWords {
		require.True(t, listed(rule.category), rule.category)
	}
}

func TestProblemsHoldsARecordOfThisVersionToTheList(t *testing.T) {
	for _, test := range []struct {
		name    string
		record  string
		problem string
	}{
		{"category off the list", current(t, func(finding map[string]any) { finding["category"] = "stale-comment" }), `findings[0].category "stale-comment" is not on the list`},
		{"check at another stage", current(t, func(finding map[string]any) { finding["check"] = "lint" }), "findings[0].check belongs to a gate finding; leave it out"},
		{"gate finding sourced by its check", currentGate(t, func(finding map[string]any) { finding["source"] = "lint" }), `findings[0].source "lint" is not gate, which a gate-stage finding takes; its check's name goes in check`},
		{"gate finding with a relative repository", currentGate(t, func(finding map[string]any) { finding["repository"] = "other" }), `findings[0].repository "other" is not an absolute path: the root of the repository whose manifest holds the check`},
		{"gate finding with no check", currentGate(t, func(finding map[string]any) { delete(finding, "check") }), "findings[0].check is required at the gate stage: the name of the check that raised it"},
		{"gate source at another stage", current(t, func(finding map[string]any) { finding["source"] = gateSource }), "findings[0].source gate belongs to the gate stage"},
		{"no evidence", current(t, func(finding map[string]any) { delete(finding, "evidence") }), "findings[0].evidence null is not one of read, run, traced"},
		{"plan line on another category", current(t, func(finding map[string]any) { finding["plan_line"] = "claim" }), "findings[0].plan_line belongs to a progress-line or tick-line finding; leave it out"},
		{"plan-line category with no plan line", current(t, func(finding map[string]any) { finding["category"] = "tick-line" }), `findings[0].plan_line null is not one of claim, form`},
		{"repository at another stage", current(t, func(finding map[string]any) { finding["repository"] = "/r" }), "findings[0].repository belongs to a gate finding; leave it out"},
		{"unknown evidence", current(t, func(finding map[string]any) { finding["evidence"] = "guessed" }), `findings[0].evidence "guessed" is not one of read, run, traced`},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, problems, err := Problems(strings.NewReader(test.record))
			require.NoError(t, err)
			require.Contains(t, problems, test.problem)
		})
	}

	_, problems, err := Problems(strings.NewReader(current(t, func(finding map[string]any) { finding["category"] = "stale-comment" })))
	require.NoError(t, err)
	require.Contains(t, problems[len(problems)-1], "the categories:\n    absent-value: ", "the list printed once")
	require.Contains(t, problems[len(problems)-1], "\n    tick-line: a plan item's tick line; takes plan_line")
}

func TestProblemsTakesAnOlderRecordsFreeCategoryAndThisVersionsListedOne(t *testing.T) {
	for name, record := range map[string]string{
		"a gate finding naming its repository": currentGate(t, func(finding map[string]any) { finding["repository"] = "/elsewhere" }),
		"a plan-file gate finding": currentGate(t, func(finding map[string]any) {
			finding["category"], finding["check"] = "plan-warning", "ele plan check .documentation/plans/a.md"
		}),
		"a progress line's claim": current(t, func(finding map[string]any) {
			finding["category"], finding["plan_line"] = "progress-line", "claim"
		}),
		"an older version's free category, gate source and no evidence": with(t, func(record map[string]any) {
			delete(record, "mutations")
			record["regate"], record["rereview_files"] = []any{}, []any{"bugs"}
			record["rework"], record["version"] = false, skipVersion
			finding(record)["category"], finding(record)["stage"], finding(record)["source"] = "stale-comment", "gate", "task lint"
			delete(finding(record), "evidence")
		}),
	} {
		t.Run(name, func(t *testing.T) {
			_, problems, err := Problems(strings.NewReader(record))
			require.NoError(t, err)
			require.Empty(t, problems)
		})
	}
}

func TestWriteStatsPrintsPlanLinesEvidenceOldGateChecksAndOlderRecords(t *testing.T) {
	dated := func(line string, at time.Time) string {
		return strings.Replace(line, statsNow.Format(time.RFC3339), at.Format(time.RFC3339), 1)
	}
	listedFinding := func(category string, planLine string, evidence string) string {
		fields := `"evidence":"` + evidence + `",`
		if planLine != "" {
			fields += `"plan_line":"` + planLine + `",`
		}
		return strings.Replace(statsFinding(fields, "prose", ``, "fixed"), `"category":"x"`, `"category":"`+category+`"`, 1)
	}
	gateFinding := func(check string) string {
		finding := strings.NewReplacer(`"source":"prose"`, `"source":"gate"`, `"stage":"review"`, `"stage":"gate"`).Replace(listedFinding("lint", "", "run"))
		return strings.Replace(finding, `"category":"lint",`, `"category":"lint","check":"`+check+`",`, 1)
	}
	currentRecord := statsRecord(`"version":4.0,`, "["+strings.Join([]string{
		listedFinding("tick-line", "form", "read"),
		listedFinding("progress-line", "claim", "traced"),
		listedFinding("progress-line", "claim", "run"),
		gateFinding("lint"),
		gateFinding("ele plan check"),
		gateFinding("ele plan check .documentation/plans/a.md"),
	}, ",")+"]", "full")
	oldGate := strings.NewReplacer(`"category":"x"`, `"category":"flaky-timeout"`, `"stage":"review"`, `"stage":"gate"`).Replace(statsFinding(``, "task test", ``, "fixed"))
	older := statsRecord(``, "["+oldGate+","+statsFinding(``, "bugs", ``, "refuted")+"]", "small")
	before := statsRecord(``, "[]", "small")
	laterCurrent := statsRecord(`"version":4,`, "[]", "small")

	output := writeStats(t, writeStatsLog(t, laterCurrent, dated(before, statsNow.Add(-2*time.Hour)), dated(currentRecord, statsNow.Add(-time.Hour)), older), 30)

	require.Contains(t, output, "\nCategories, records before log rules 4 mapped through ele's table: other 1 of 8 findings (12%)\n")
	require.Contains(t, output, "\nGate findings by check\n  ele plan check                   2\n  lint                             1\n  task test                        1\n", "a plan check with or without its path is one check")
	require.Contains(t, output, "\nPlan-line findings: form 1, claim 2\n")
	require.Contains(t, output, "\nsource          read  traced  run\ngate               0       0    3\nprose              1       1    1\nSince the first", "an older record's findings carry no evidence and stay out")
	require.Contains(t, output, fmt.Sprintf("\nSince the first record of log rules 4, %s: 1 of 3 records an older skill's\n", statsNow.Add(-time.Hour).UTC().Format(time.DateOnly)), "the earliest version-4 record, though a later one comes first in the log")
	require.Contains(t, output, "\n  gate      flaky-test                       1\n", "an old category is counted under its mapped name")
}

func current(t *testing.T, change func(finding map[string]any)) string {
	t.Helper()
	return with(t, func(record map[string]any) {
		delete(record, "mutations")
		record["regate"], record["rereview_files"] = []any{}, []any{"bugs"}
		record["rework"], record["version"] = false, recordVersion
		change(finding(record))
	})
}

func currentGate(t *testing.T, change func(finding map[string]any)) string {
	t.Helper()
	return current(t, func(finding map[string]any) {
		finding["category"], finding["check"], finding["evidence"] = "lint", "lint", "run"
		finding["source"], finding["stage"] = gateSource, "gate"
		change(finding)
	})
}

func jsonNumber(value int) any {
	return json.Number(fmt.Sprint(value))
}
