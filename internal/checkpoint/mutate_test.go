package checkpoint

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const (
	mutateHelperVariable = "ELE_MUTATE_TEST_HELPER"
	original             = "alpha beta beta gamma\n"
	// Stands in for a runner: what it prints follows the word the mutation wrote into code.txt.
	testScript = `c=$(cat code.txt)
case "$c" in
*BUILDBREAK*) printf '# example/pkg\n./a.go:1:1: syntax error\nFAIL\texample/pkg [build failed]\n'; exit 1;;
*LINGER*) sleep 30 & echo $! > "$MUTATE_SIGNALS/linger.pid"; echo ok; exit 0;;
*SLOW*) sleep 30 & echo $! > "$MUTATE_SIGNALS/slow.pid"; wait; exit 0;;
*WAITRED*) echo $$ > "$MUTATE_SIGNALS/started.tmp" && mv "$MUTATE_SIGNALS/started.tmp" "$MUTATE_SIGNALS/started"; while [ ! -f "$MUTATE_SIGNALS/proceed" ]; do sleep 0.05; done; printf -- '--- FAIL: TestA (0.00s)\n'; exit 1;;
*REDA*) printf -- '--- FAIL: TestA (0.00s)\nFAIL\n'; exit 1;;
*REDB*) printf -- '--- FAIL: TestB (0.00s)\nFAIL\n'; exit 1;;
*NOISE*) echo 'something broke'; exit 2;;
esac
echo ok
`
)

type helperOptions struct {
	Mutations []Mutation
	Root      string
}

func TestClassifyCallsEachRunnersBuildFailureInconclusive(t *testing.T) {
	for _, test := range []struct {
		name   string
		output string
	}{
		{"go", "# example/pkg\n./a.go:1:1: syntax error\nFAIL\texample/pkg [build failed]\n"},
		{"jest suite failing to load", "  ● Test suite failed to run\n\n    SyntaxError: Unexpected token\n"},
		{"typescript", "src/a.ts(1,1): error TS2304: Cannot find name 'x'.\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			result := classify(testRun{exit: 1, output: test.output}, "rejects")

			require.Equal(t, mutationResult{detail: "build failure", outcome: outcomeInconclusive}, result)
		})
	}
}

func TestClassifyReadsEachRunnersFailingLine(t *testing.T) {
	for _, test := range []struct {
		expect  string
		name    string
		outcome string
		output  string
	}{
		{"breaks here", "bun", outcomeRed, "(fail) outer group > breaks here [3.63ms]\n"},
		{"top level fail", "bun outside a describe", outcomeRed, "(fail) top level fail [0.08ms]\n"},
		{"breaks", "bun test sharing a prefix", outcomeOther, "(fail) outer group > breaks here [3.63ms]\n"},
		{"parser::rejects", "cargo", outcomeRed, "test parser::rejects ... FAILED\n"},
		{"rejects", "cargo named without its module", outcomeRed, "test parser::rejects ... FAILED\n"},
		{"rejects", "cargo test sharing a prefix", outcomeOther, "test parser::rejects_empty ... FAILED\n"},
		{"TestA", "go parent of a failing subtest", outcomeRed, "    --- FAIL: TestA/empty (0.00s)\n"},
		{"TestA", "go red beside a build failure", outcomeRed, "--- FAIL: TestA (0.00s)\nFAIL\texample/other [build failed]\n"},
		{"TestA/empty", "go subtest", outcomeRed, "--- FAIL: TestA (0.00s)\n    --- FAIL: TestA/empty (0.00s)\n"},
		{"TestA", "go test sharing a prefix", outcomeOther, "--- FAIL: TestAB (0.00s)\n"},
		{"rejects empty", "jest", outcomeRed, "  ● parser › rejects empty\n"},
		{"rejects", "jest test sharing a prefix", outcomeOther, "  ● parser › rejects empty\n"},
		{"test_parse", "pytest", outcomeRed, "FAILED tests/test_date.py::test_parse[utc] - assert 1 == 2\n"},
		{"test_parse", "pytest test sharing a prefix", outcomeOther, "FAILED tests/test_date.py::test_parse_dates - assert 1 == 2\n"},
		{"TestA", "unreadable", outcomeInconclusive, "something broke\n"},
		{"parses dates", "vitest", outcomeRed, " FAIL  src/date.test.ts > parser > parses dates\n"},
		{"parses dates", "vitest cross with a duration", outcomeRed, "   × parser > parses dates 12ms\n"},
		{"parses date", "vitest test sharing a prefix", outcomeOther, " FAIL  src/date.test.ts > parser > parses dates\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			result := classify(testRun{exit: 1, output: test.output}, test.expect)

			require.Equal(t, test.outcome, result.outcome, result.detail)
		})
	}
}

func TestDiscardJournalRefusesWhereNoneIsLeft(t *testing.T) {
	root := mutateRepository(t)

	_, err := DiscardJournal(context.Background(), root)

	require.EqualError(t, err, "no journal to discard")
}

func TestMutateBatchPrintsEachResultInTurnAndRestoresEveryByte(t *testing.T) {
	root := mutateRepository(t)
	signals := t.TempDir()
	t.Setenv("MUTATE_SIGNALS", signals)
	code := filepath.Join(root, "code.txt")
	mutations := []Mutation{
		{Expect: "TestA", File: code, Name: "twice", New: "REDA", Old: "beta"},
		{Expect: "TestA", File: code, Name: "uncompiled", New: "BUILDBREAK", Old: "alpha"},
		{Expect: "TestA", File: code, Name: "slow", New: "SLOW", Old: "gamma"},
		{Expect: "TestA", File: code, Name: "caught", New: "REDA", Old: "alpha"},
		{Expect: "TestA", File: code, Name: "missed", New: "alphX", Old: "alpha"},
		{Expect: "TestA", File: code, Name: "elsewhere", New: "REDB", Old: "alpha"},
	}
	var output bytes.Buffer

	err := Mutate(context.Background(), mutateOptions(root, mutations, &output))

	require.NoError(t, err)
	lines := strings.Split(strings.TrimSpace(output.String()), "\n")
	require.Equal(t, []string{
		"twice: inconclusive: the anchor occurs 2 times, so the mutation was not written",
		"uncompiled: inconclusive: build failure",
		"slow: inconclusive: time-out",
		"caught: red: --- FAIL: TestA (0.00s)",
		"missed: green",
		"elsewhere: other: only TestB failed",
		"not counted: no open checkpoint run of this session in " + root,
	}, lines[1:])
	require.Equal(t, original, readFile(t, code))
	reviewed, err := ReviewedFile(context.Background(), root)
	require.NoError(t, err)
	require.NoFileExists(t, reviewed+".journal")
	requireProcessGone(t, filepath.Join(signals, "slow.pid"), "the time-out kills the sleep the shell started, not the shell alone")
}

func TestMutateClearsAJournalOverAFileHoldingItsOriginalBytes(t *testing.T) {
	root := mutateRepository(t)
	code := filepath.Join(root, "code.txt")
	reviewed, err := ReviewedFile(context.Background(), root)
	require.NoError(t, err)
	entry, err := json.Marshal(journal{File: code, Mutated: sha1Hex("REDA beta beta gamma\n"), Original: []byte(original)})
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(reviewed+".journal", entry, 0o600))
	var output bytes.Buffer

	err = Mutate(context.Background(), mutateOptions(root, []Mutation{{Expect: "TestA", File: code, New: "REDA", Old: "alpha"}}, &output))

	require.NoError(t, err)
	require.True(t, strings.HasPrefix(output.String(), "cleared the journal of a killed ele mutate; "+code+" already held its original bytes\n"), output.String())
	require.NoFileExists(t, reviewed+".journal")
}

func TestMutateCountsIntoTheOpenRunAndTheLogTakesEveryRepositorysRun(t *testing.T) {
	first := mutateRepository(t)
	second := mutateRepository(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "this-session")
	for _, root := range []string{first, second} {
		writeFile(t, root, "notes.txt", "a change under review\n")
		_, err := Freeze(context.Background(), FreezeOptions{Against: "HEAD", OutDir: t.TempDir(), Paths: []string{"notes.txt"}, Root: root, Session: "this-session", StartsRun: true})
		require.NoError(t, err)
	}
	var output bytes.Buffer
	firstMutations := []Mutation{
		{Expect: "TestA", File: filepath.Join(first, "code.txt"), New: "REDA", Old: "alpha"},
		{Expect: "TestA", File: filepath.Join(first, "code.txt"), New: "REDA", Old: "beta"},
	}
	require.NoError(t, Mutate(context.Background(), mutateOptions(first, firstMutations, &output)))
	require.Contains(t, output.String(), "this session's run in "+first+" now counts: 2 run, 1 red, 1 inconclusive, 0 credited\n")
	secondMutations := []Mutation{{Expect: "TestA", File: filepath.Join(second, "code.txt"), New: "alphX", Old: "alpha"}}
	require.NoError(t, Mutate(context.Background(), mutateOptions(second, secondMutations, &output)))
	logPath := filepath.Join(t.TempDir(), "checkpoints.jsonl")
	record, problems, err := Problems(strings.NewReader(with(t, func(record map[string]any) {
		delete(record, "mutations")
		record["regate"], record["rereview_files"] = []any{}, []any{"bugs"}
		record["rework"], record["version"] = false, recordVersion
	})))
	require.NoError(t, err)
	require.Empty(t, problems)

	require.NoError(t, Append(context.Background(), first, record, logPath, time.Now()))

	require.Equal(t, map[string]any{"credited": json.Number("0"), "failed": json.Number("1"), "inconclusive": json.Number("1"), "run": json.Number("3")}, logLines(t, logPath)[0]["mutations"])
	counts, files, err := sessionMutations("this-session")
	require.NoError(t, err)
	require.Empty(t, files, "the log clears every run's counts it took")
	require.Equal(t, mutationCounts{}, counts)
}

func TestMutateCreditsARedUntilItsTestFileOrMutatedFileChanges(t *testing.T) {
	root := mutateRepository(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "this-session")
	writeFile(t, root, "code_test.txt", "checks code\n")
	code := filepath.Join(root, "code.txt")
	mutation := []Mutation{{Expect: "TestA", File: code, New: "REDA", Old: "alpha", Tests: []string{filepath.Join(root, "code_test.txt")}}}
	reviewed, err := ReviewedFile(context.Background(), root)
	require.NoError(t, err)
	startRun(t, root)
	require.Contains(t, mutateOutput(t, root, mutation), "1 "+code+": red: ")
	logCheckpoint(t, root)
	startRun(t, root)

	credited := mutateOutput(t, root, mutation)
	unmutatedLog := readFile(t, reviewed+".mutate.log")
	writeFile(t, root, "code_test.txt", "checks code harder\n")
	afterTestEdit := mutateOutput(t, root, mutation)
	writeFile(t, root, "code.txt", "delta "+original)
	afterCodeEdit := mutateOutput(t, root, mutation)
	logged := logCheckpoint(t, root)

	require.Contains(t, credited, "1 "+code+": credited: red earlier in this session, its file and test files unchanged since\n")
	require.Contains(t, credited, "now counts: 0 run, 0 red, 0 inconclusive, 1 credited\n")
	require.NotContains(t, unmutatedLog, "== unmutated", "a call whose every mutation is credited skips the unmutated run")
	require.Contains(t, afterTestEdit, "1 "+code+": red: ")
	require.Contains(t, afterCodeEdit, "1 "+code+": red: ")
	require.Contains(t, afterCodeEdit, "now counts: 2 run, 2 red, 0 inconclusive, 1 credited\n")
	require.Equal(t, map[string]any{"credited": json.Number("1"), "failed": json.Number("2"), "inconclusive": json.Number("0"), "run": json.Number("2")}, logged)
}

func TestMutateKillsTheCommandAndRestoresTheFileOnAnInterrupt(t *testing.T) {
	root := mutateRepository(t)
	signals := t.TempDir()
	t.Setenv("MUTATE_SIGNALS", signals)
	code := filepath.Join(root, "code.txt")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		options := mutateOptions(root, []Mutation{{Expect: "TestA", File: code, New: "WAITRED", Old: "alpha"}}, &bytes.Buffer{})
		options.Timeout = time.Minute
		done <- Mutate(ctx, options)
	}()
	waitForFile(t, filepath.Join(signals, "started"))

	cancelled := time.Now()
	cancel()
	err := <-done

	require.ErrorContains(t, err, "interrupted at 1 "+code+", its file restored")
	require.Less(t, time.Since(cancelled), 5*time.Second, "the interrupt kills the test command, not the minute's limit")
	require.Equal(t, original, readFile(t, code))
	reviewed, err := ReviewedFile(context.Background(), root)
	require.NoError(t, err)
	require.NoFileExists(t, reviewed+".journal")
}

func TestMutateNeverCreditsARedWithNoTestFileOrOutsideAnOpenRun(t *testing.T) {
	root := mutateRepository(t)
	t.Setenv("CLAUDE_CODE_SESSION_ID", "this-session")
	writeFile(t, root, "code_test.txt", "checks code\n")
	code := filepath.Join(root, "code.txt")
	// The credited one last, so a batch judged by its last mutation alone would skip the unmutated run.
	mutations := []Mutation{
		{Expect: "TestA", File: code, Name: "bare", New: "REDA", Old: "gamma"},
		{Expect: "TestA", File: code, Name: "missed", New: "alphX", Old: "alpha", Tests: []string{filepath.Join(root, "code_test.txt")}},
		{Expect: "TestA", File: code, Name: "tested", New: "REDA", Old: "alpha", Tests: []string{filepath.Join(root, "code_test.txt")}},
	}
	reviewed, err := ReviewedFile(context.Background(), root)
	require.NoError(t, err)

	outside := mutateOutput(t, root, mutations[2:])
	startRun(t, root)
	first := mutateOutput(t, root, mutations)
	logCheckpoint(t, root)
	startRun(t, root)
	second := mutateOutput(t, root, mutations)
	secondLog := readFile(t, reviewed+".mutate.log")

	require.Contains(t, outside, "tested: red: ")
	require.Contains(t, outside, "not counted: ")
	require.Contains(t, first, "tested: red: ", "a red outside an open run was never counted, so it is not carried")
	require.Contains(t, first, "bare: red: ")
	require.Contains(t, second, "tested: credited: ")
	require.Contains(t, second, "bare: red: ", "a red given no test file reruns")
	require.Contains(t, first, "missed: green\n")
	require.Contains(t, second, "missed: green\n", "only a red is credited")
	require.Contains(t, secondLog, "== unmutated", "a batch with any mutation not credited runs the unmutated run")
}

func TestMutateReadsTheCommandsOwnExitPastAChildHoldingItsOutput(t *testing.T) {
	root := mutateRepository(t)
	signals := t.TempDir()
	t.Setenv("MUTATE_SIGNALS", signals)
	code := filepath.Join(root, "code.txt")
	writeFile(t, root, "code.txt", "LINGER "+original)
	var output bytes.Buffer
	started := time.Now()

	err := Mutate(context.Background(), mutateOptions(root, []Mutation{{Expect: "TestA", File: code, New: "REDA", Old: "LINGER"}}, &output))

	require.NoError(t, err)
	require.Contains(t, output.String(), ": red: --- FAIL: TestA (0.00s)\n")
	require.Less(t, time.Since(started), 3*time.Second)
	requireProcessGone(t, filepath.Join(signals, "linger.pid"), "the command's exit kills the child it left")
}

func TestMutateRefusesABatchSpanningTwoRepositories(t *testing.T) {
	first := mutateRepository(t)
	second := mutateRepository(t)
	mutations := []Mutation{
		{Expect: "TestA", File: filepath.Join(first, "code.txt"), New: "REDA", Old: "alpha"},
		{Expect: "TestA", File: filepath.Join(second, "code.txt"), New: "REDA", Old: "alpha"},
	}

	err := Mutate(context.Background(), mutateOptions(first, mutations, &bytes.Buffer{}))

	require.ErrorContains(t, err, filepath.Join(second, "code.txt")+" is outside "+first+"; one call mutates one repository")
	require.Equal(t, original, readFile(t, filepath.Join(first, "code.txt")))
}

func TestMutateRefusesABatchWithAMissingFileBeforeRunningAny(t *testing.T) {
	root := mutateRepository(t)
	var output bytes.Buffer
	mutations := []Mutation{
		{Expect: "TestA", File: filepath.Join(root, "code.txt"), New: "REDA", Old: "alpha"},
		{Expect: "TestA", File: filepath.Join(root, "gone.txt"), New: "REDA", Old: "alpha"},
	}

	err := Mutate(context.Background(), mutateOptions(root, mutations, &output))

	require.ErrorContains(t, err, filepath.Join(root, "gone.txt")+" is not a file")
	require.Empty(t, output.String())
}

func TestMutateRefusesACommandPastTheLimitBeforeAnyMutation(t *testing.T) {
	root := mutateRepository(t)
	t.Setenv("MUTATE_SIGNALS", t.TempDir())
	code := filepath.Join(root, "code.txt")
	writeFile(t, root, "code.txt", "SLOW "+original)

	err := Mutate(context.Background(), mutateOptions(root, []Mutation{{Expect: "TestA", File: code, New: "REDA", Old: "alpha"}}, &bytes.Buffer{}))

	require.ErrorContains(t, err, "the test command, unmutated, ran past 1s; nothing was mutated")
	require.Equal(t, "SLOW "+original, readFile(t, code))
}

func TestMutateRefusesACommandRedBeforeAnyMutation(t *testing.T) {
	root := mutateRepository(t)
	code := filepath.Join(root, "code.txt")
	writeFile(t, root, "code.txt", "NOISE "+original)
	var output bytes.Buffer

	err := Mutate(context.Background(), mutateOptions(root, []Mutation{{Expect: "TestA", File: code, New: "REDA", Old: "alpha"}}, &output))

	require.ErrorContains(t, err, "the test command fails unmutated (exit 2)")
	require.Equal(t, "NOISE "+original, readFile(t, code))
	require.NotContains(t, output.String(), "red")
}

func TestMutateRefusesAKilledRunsJournalOverAnEditedFileUntilDiscarded(t *testing.T) {
	root, code, journalPath := killedRun(t)
	writeFile(t, root, "code.txt", "edited since "+original)
	mutation := []Mutation{{Expect: "TestA", File: code, New: "REDA", Old: "alpha"}}

	refused := Mutate(context.Background(), mutateOptions(root, mutation, &bytes.Buffer{}))
	discarded, discardErr := DiscardJournal(context.Background(), root)
	after := Mutate(context.Background(), mutateOptions(root, mutation, &bytes.Buffer{}))

	require.ErrorContains(t, refused, code+" changed since a killed ele mutate wrote its mutation, so it is not restored; "+journalPath+" holds its original bytes, and ele mutate --discard in "+root+" clears it")
	require.NoError(t, discardErr)
	require.Equal(t, journalPath, discarded)
	require.NoError(t, after)
	require.Equal(t, "edited since "+original, readFile(t, code))
}

func TestMutateRefusesAMissingTestFileBeforeRunningAny(t *testing.T) {
	root := mutateRepository(t)
	var output bytes.Buffer
	mutations := []Mutation{{Expect: "TestA", File: filepath.Join(root, "code.txt"), New: "REDA", Old: "alpha", Tests: []string{filepath.Join(root, "gone_test.txt")}}}

	err := Mutate(context.Background(), mutateOptions(root, mutations, &output))

	require.ErrorContains(t, err, filepath.Join(root, "gone_test.txt")+" is not a file")
	require.Empty(t, output.String())
}

func TestMutateRefusesASecondCallAndAFreezeWhileOneRuns(t *testing.T) {
	root := mutateRepository(t)
	signals := t.TempDir()
	t.Setenv("MUTATE_SIGNALS", signals)
	code := filepath.Join(root, "code.txt")
	var output bytes.Buffer
	done := make(chan error, 1)
	go func() {
		options := mutateOptions(root, []Mutation{{Expect: "TestA", File: code, New: "WAITRED", Old: "alpha"}}, &output)
		options.Timeout = time.Minute
		done <- Mutate(context.Background(), options)
	}()
	waitForFile(t, filepath.Join(signals, "started"))

	second := Mutate(context.Background(), mutateOptions(root, []Mutation{{Expect: "TestA", File: code, New: "REDA", Old: "gamma"}}, &bytes.Buffer{}))
	writeFile(t, root, "notes.txt", "a change under review\n")
	_, freezeErr := Freeze(context.Background(), FreezeOptions{Against: "HEAD", OutDir: t.TempDir(), Paths: []string{"notes.txt"}, Root: root})
	writeFile(t, signals, "proceed", "")

	require.ErrorContains(t, second, "another ele mutate is running in "+root)
	require.ErrorContains(t, freezeErr, "an ele mutate is running in this repository")
	require.NoError(t, <-done)
	require.Contains(t, output.String(), "1 "+code+": red: --- FAIL: TestA (0.00s)\n")
	require.Equal(t, original, readFile(t, code))
}

func TestMutateRestoresAKilledRunsFileFromItsJournal(t *testing.T) {
	root, code, journalPath := killedRun(t)
	writeFile(t, root, "notes.txt", "a change under review\n")
	_, freezeErr := Freeze(context.Background(), FreezeOptions{Against: "HEAD", OutDir: t.TempDir(), Paths: []string{"notes.txt"}, Root: root})
	var output bytes.Buffer

	err := Mutate(context.Background(), mutateOptions(root, []Mutation{{Expect: "TestA", File: code, New: "REDA", Old: "alpha"}}, &output))

	require.ErrorContains(t, freezeErr, "a killed ele mutate left "+journalPath)
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(output.String(), "restored "+code+" from the journal of a killed ele mutate\n"), output.String())
	require.Contains(t, output.String(), ": red: ")
	require.Equal(t, original, readFile(t, code))
	require.NoFileExists(t, journalPath)
}

// killedRun leaves a journal as a SIGKILL mid-test does, from a call in another process.
func killedRun(t *testing.T) (string, string, string) {
	t.Helper()
	root := mutateRepository(t)
	signals := t.TempDir()
	t.Setenv("MUTATE_SIGNALS", signals)
	code := filepath.Join(root, "code.txt")
	encoded, err := json.Marshal(helperOptions{Mutations: []Mutation{{Expect: "TestA", File: code, New: "WAITRED", Old: "alpha"}}, Root: root})
	require.NoError(t, err)
	helper := exec.Command(os.Args[0], "-test.run=^$")
	helper.Env = append(os.Environ(), mutateHelperVariable+"="+string(encoded))
	require.NoError(t, helper.Start())
	waitForFile(t, filepath.Join(signals, "started"))
	require.NoError(t, helper.Process.Signal(syscall.SIGKILL))
	_ = helper.Wait()
	// The test command runs in its own process group, which outlives the killed helper.
	require.NoError(t, syscall.Kill(-readPid(t, filepath.Join(signals, "started")), syscall.SIGKILL))
	reviewed, err := ReviewedFile(context.Background(), root)
	require.NoError(t, err)
	require.FileExists(t, reviewed+".journal")
	require.Contains(t, readFile(t, code), "WAITRED")
	return root, code, reviewed + ".journal"
}

func logCheckpoint(t *testing.T, root string) any {
	t.Helper()
	require.NoError(t, Record(context.Background(), root, "this-session"))
	record, problems, err := Problems(strings.NewReader(with(t, func(record map[string]any) {
		delete(record, "mutations")
		record["regate"], record["rereview_files"] = []any{}, []any{"bugs"}
		record["rework"], record["version"] = false, recordVersion
	})))
	require.NoError(t, err)
	require.Empty(t, problems)
	logPath := filepath.Join(t.TempDir(), "checkpoints.jsonl")
	require.NoError(t, Append(context.Background(), root, record, logPath, time.Now()))
	return logLines(t, logPath)[0]["mutations"]
}

func mutateOptions(root string, mutations []Mutation, output *bytes.Buffer) MutateOptions {
	return MutateOptions{
		Command:   []string{"sh", "tests.sh"},
		Directory: root,
		Mutations: mutations,
		Output:    output,
		Session:   os.Getenv("CLAUDE_CODE_SESSION_ID"),
		Timeout:   time.Second,
	}
}

func mutateOutput(t *testing.T, root string, mutations []Mutation) string {
	t.Helper()
	var output bytes.Buffer
	require.NoError(t, Mutate(context.Background(), mutateOptions(root, mutations, &output)))
	return output.String()
}

func mutateRepository(t *testing.T) string {
	t.Helper()
	reviewed := os.Getenv("CHECKPOINT_REVIEWED_DIR")
	root, _ := repository(t)
	if reviewed != "" {
		t.Setenv("CHECKPOINT_REVIEWED_DIR", reviewed)
	}
	writeFile(t, root, "code.txt", original)
	writeFile(t, root, "tests.sh", testScript)
	runGit(t, root, "add", "code.txt", "tests.sh")
	runGit(t, root, "commit", "-q", "-m", "code")
	return root
}

func readPid(t *testing.T, path string) int {
	t.Helper()
	pid, err := strconv.Atoi(strings.TrimSpace(readFile(t, path)))
	require.NoError(t, err)
	return pid
}

func requireProcessGone(t *testing.T, pidFile string, message string) {
	t.Helper()
	pid := readPid(t, pidFile)
	require.Eventually(t, func() bool { return errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) }, 5*time.Second, 50*time.Millisecond, message)
}

func runMutateHelper(encoded string) int {
	var options helperOptions
	if err := json.Unmarshal([]byte(encoded), &options); err != nil {
		return 3
	}
	run := mutateOptions(options.Root, options.Mutations, &bytes.Buffer{})
	run.Timeout = time.Minute
	if err := Mutate(context.Background(), run); err != nil {
		return 1
	}
	return 0
}

func startRun(t *testing.T, root string) {
	t.Helper()
	writeFile(t, root, "notes.txt", "a change under review\n")
	_, err := Freeze(context.Background(), FreezeOptions{Against: "HEAD", OutDir: t.TempDir(), Paths: []string{"notes.txt"}, Root: root, Session: "this-session", StartsRun: true})
	require.NoError(t, err)
}

func waitForFile(t *testing.T, path string) {
	t.Helper()
	require.Eventually(t, func() bool {
		_, err := os.Stat(path)
		return err == nil
	}, 10*time.Second, 20*time.Millisecond)
}
