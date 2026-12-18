package checkpoint

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"

	"github.com/nicolaspearson/claude-ephant/internal/atomicfile"
)

const (
	outcomeGreen        = "green"
	outcomeInconclusive = "inconclusive"
	outcomeOther        = "other"
	outcomeRed          = "red"
)

var (
	buildFailure = regexp.MustCompile(`\[(build|setup) failed\]|error TS[0-9]+:|error\[E[0-9]+\]|ERROR collecting|ImportError while importing|● Test suite failed to run`)
	duration     = regexp.MustCompile(`\s+\(?[0-9.]+\s*m?s\)?$`)
	// Each runner names a failed test its own way, so each matches the expected name on its own separator: a bare substring credits a red to a test sharing a prefix.
	failures = []failurePattern{
		{regexp.MustCompile(`^\s*--- FAIL: (\S+)`), func(name, expect string) bool {
			return name == expect || strings.HasPrefix(name, expect+"/")
		}},
		{regexp.MustCompile(`FAIL\s+\S+ > (.+)`), pathMatch(" > ")},
		{regexp.MustCompile(`^\s*[×✗✕]\s+(.+)`), pathMatch(" > ")},
		{regexp.MustCompile(`^\s*● (.+)`), pathMatch(" › ")},
		{regexp.MustCompile(`^FAILED (\S+)`), func(name, expect string) bool {
			test := name
			if at := strings.LastIndex(name, "::"); at >= 0 {
				test = name[at+2:]
			}
			if bracket := strings.Index(test, "["); bracket >= 0 {
				test = test[:bracket]
			}
			return name == expect || test == expect
		}},
		{regexp.MustCompile(`^test (\S+) \.\.\. FAILED`), func(name, expect string) bool {
			return name == expect || strings.HasSuffix(name, "::"+expect)
		}},
	}
)

type MutateOptions struct {
	Command   []string
	Directory string
	Log       string
	Mutations []Mutation
	Output    io.Writer
	Session   string
	Timeout   time.Duration
}

type Mutation struct {
	Expect string   `json:"expect"`
	File   string   `json:"file"`
	Name   string   `json:"name,omitempty"`
	New    string   `json:"new"`
	Old    string   `json:"old"`
	Tests  []string `json:"test,omitempty"`
}

type failurePattern struct {
	line    *regexp.Regexp
	matches func(name string, expect string) bool
}

type journal struct {
	File     string `json:"file"`
	Mutated  string `json:"mutated"`
	Original []byte `json:"original"`
}

type mutationCounts struct {
	Failed       int `json:"failed"`
	Inconclusive int `json:"inconclusive"`
	Run          int `json:"run"`
}

type mutationResult struct {
	detail  string
	outcome string
}

type testRun struct {
	exit     int
	output   string
	timedOut bool
}

func (c *mutationCounts) add(result mutationResult) {
	c.Run++
	switch result.outcome {
	case outcomeRed:
		c.Failed++
	case outcomeInconclusive:
		c.Inconclusive++
	}
}

func (c *mutationCounts) merge(other mutationCounts) {
	c.Failed += other.Failed
	c.Inconclusive += other.Inconclusive
	c.Run += other.Run
}

func (c mutationCounts) record() map[string]any {
	return map[string]any{"failed": c.Failed, "inconclusive": c.Inconclusive, "run": c.Run}
}

// DiscardJournal clears a killed call's journal without restoring, for a file edited since.
func DiscardJournal(ctx context.Context, directory string) (string, error) {
	reviewed, err := ReviewedFile(ctx, directory)
	if err != nil {
		return "", fmt.Errorf("%s is not in a git repository", directory)
	}
	unlock, held, err := atomicfile.TryLock(reviewed + ".mutate-lock")
	if err != nil {
		return "", err
	}
	if !held {
		return "", errors.New("an ele mutate is running in this repository; let it finish")
	}
	defer unlock()
	if err = os.Remove(reviewed + ".journal"); errors.Is(err, os.ErrNotExist) {
		return "", errors.New("no journal to discard")
	} else if err != nil {
		return "", err
	}
	return reviewed + ".journal", nil
}

func Mutate(ctx context.Context, options MutateOptions) error {
	if len(options.Mutations) == 0 || len(options.Command) == 0 {
		return errors.New("mutate needs a mutation and a test command")
	}
	root, err := mutationRoot(ctx, options.Mutations)
	if err != nil {
		return err
	}
	reviewed, err := ReviewedFile(ctx, root)
	if err != nil {
		return err
	}
	unlock, held, err := atomicfile.TryLock(reviewed + ".mutate-lock")
	if err != nil {
		return err
	}
	if !held {
		return fmt.Errorf("another ele mutate is running in %s; wait for it", root)
	}
	defer unlock()
	if err = restoreJournal(root, reviewed+".journal", options.Output); err != nil {
		return err
	}
	logPath := options.Log
	if logPath == "" {
		logPath = reviewed + ".mutate.log"
	}
	log, err := os.OpenFile(logPath, os.O_CREATE|os.O_RDWR|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = log.Close() }()
	fmt.Fprintf(options.Output, "output: %s\n", logPath)
	baseline := runTests(ctx, options, log, "unmutated")
	switch {
	case ctx.Err() != nil:
		return fmt.Errorf("interrupted before any mutation: %w", ctx.Err())
	case baseline.timedOut:
		return fmt.Errorf("the test command, unmutated, ran past %s; nothing was mutated", options.Timeout)
	case baseline.exit != 0:
		return fmt.Errorf("the test command fails unmutated (exit %d); make it pass first, nothing was mutated", baseline.exit)
	}
	countsFile := ""
	if Open(ctx, root, options.Session) {
		run, runErr := RunFile(ctx, root, options.Session)
		if runErr != nil {
			return runErr
		}
		countsFile = run + ".mutations"
	}
	for index, mutation := range options.Mutations {
		label := mutation.Name
		if label == "" {
			label = fmt.Sprintf("%d %s", index+1, mutation.File)
		}
		result, mutateErr := mutate(ctx, options, mutation, reviewed+".journal", log, label)
		if mutateErr != nil {
			return mutateErr
		}
		// An interrupted run's result is no result; the file is restored by now.
		if ctx.Err() != nil {
			return fmt.Errorf("interrupted at %s, its file restored: %w", label, ctx.Err())
		}
		fmt.Fprintf(options.Output, "%s: %s", label, result.outcome)
		if result.detail != "" {
			fmt.Fprintf(options.Output, ": %s", result.detail)
		}
		fmt.Fprintln(options.Output)
		// Counted as each lands, so a batch stopped partway keeps what it printed.
		if countsFile != "" {
			if err = addCounts(countsFile, result); err != nil {
				return err
			}
		}
	}
	if countsFile == "" {
		fmt.Fprintf(options.Output, "not counted: no open checkpoint run of this session in %s\n", root)
		return nil
	}
	total, err := readCounts(countsFile)
	if err != nil {
		return err
	}
	fmt.Fprintf(options.Output, "this session's run in %s now counts: %d run, %d red, %d inconclusive\n", root, total.Run, total.Failed, total.Inconclusive)
	return nil
}

func addCounts(path string, result mutationResult) error {
	counts, err := readCounts(path)
	if err != nil {
		return err
	}
	counts.add(result)
	encoded, err := json.Marshal(counts)
	if err != nil {
		return err
	}
	return atomicfile.Write(path, append(encoded, '\n'))
}

func classify(run testRun, expect string) mutationResult {
	if run.timedOut {
		return mutationResult{detail: "time-out", outcome: outcomeInconclusive}
	}
	if run.exit == 0 {
		return mutationResult{outcome: outcomeGreen}
	}
	var failed []string
	scanner := bufio.NewScanner(strings.NewReader(run.output))
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		for _, pattern := range failures {
			match := pattern.line.FindStringSubmatch(line)
			if match == nil {
				continue
			}
			name := strings.TrimSpace(match[1])
			if pattern.matches(name, expect) {
				return mutationResult{detail: strings.TrimSpace(line), outcome: outcomeRed}
			}
			failed = append(failed, name)
			break
		}
	}
	// After the scan: a build failure in one package beside the expected test's red in another is still a red.
	if buildFailure.MatchString(run.output) {
		return mutationResult{detail: "build failure", outcome: outcomeInconclusive}
	}
	if len(failed) > 0 {
		return mutationResult{detail: "only " + strings.Join(failed, ", ") + " failed", outcome: outcomeOther}
	}
	return mutationResult{detail: fmt.Sprintf("a failure it cannot read (exit %d)", run.exit), outcome: outcomeInconclusive}
}

func mutate(ctx context.Context, options MutateOptions, mutation Mutation, journalPath string, log *os.File, label string) (mutationResult, error) {
	path, err := filepath.Abs(mutation.File)
	if err != nil {
		return mutationResult{}, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return mutationResult{}, err
	}
	original, err := os.ReadFile(path)
	if err != nil {
		return mutationResult{}, err
	}
	if count := bytes.Count(original, []byte(mutation.Old)); count != 1 {
		return mutationResult{detail: fmt.Sprintf("the anchor occurs %d times, so the mutation was not written", count), outcome: outcomeInconclusive}, nil
	}
	mutated := bytes.Replace(original, []byte(mutation.Old), []byte(mutation.New), 1)
	entry, err := json.Marshal(journal{File: path, Mutated: sha1Hex(string(mutated)), Original: original})
	if err != nil {
		return mutationResult{}, err
	}
	// The journal lands before the mutation, so no kill leaves a mutated file it cannot restore.
	if err = atomicfile.Write(journalPath, entry); err != nil {
		return mutationResult{}, err
	}
	if err = os.WriteFile(path, mutated, info.Mode().Perm()); err != nil {
		return mutationResult{}, errors.Join(err, restore(path, original, info.Mode().Perm(), journalPath))
	}
	run := runTests(ctx, options, log, label)
	if err = restore(path, original, info.Mode().Perm(), journalPath); err != nil {
		return mutationResult{}, err
	}
	return classify(run, mutation.Expect), nil
}

func mutationIdle(reviewed string) error {
	unlock, held, err := atomicfile.TryLock(reviewed + ".mutate-lock")
	if err != nil {
		return err
	}
	if !held {
		return errors.New("an ele mutate is running in this repository; freeze once it has restored the file")
	}
	defer unlock()
	if _, err = os.Stat(reviewed + ".journal"); err == nil {
		return fmt.Errorf("a killed ele mutate left %s; the next ele mutate call with a mutation restores its file, or ele mutate --discard clears it", reviewed+".journal")
	}
	return nil
}

// mutationRoot checks every mutation before the baseline runs, so a bad line never cuts a batch short after minutes of tests.
func mutationRoot(ctx context.Context, mutations []Mutation) (string, error) {
	var root string
	for _, mutation := range mutations {
		if mutation.File == "" || mutation.Expect == "" || mutation.Old == "" {
			return "", errors.New("each mutation needs a file, an anchor and an expected test")
		}
		path, err := filepath.Abs(mutation.File)
		if err != nil {
			return "", err
		}
		if info, statErr := os.Stat(path); statErr != nil || !info.Mode().IsRegular() {
			return "", fmt.Errorf("%s is not a file", mutation.File)
		}
		found, err := Root(ctx, filepath.Dir(path))
		if err != nil {
			return "", fmt.Errorf("%s is not in a git repository", mutation.File)
		}
		if root != "" && found != root {
			return "", fmt.Errorf("%s is outside %s; one call mutates one repository", mutation.File, root)
		}
		root = found
	}
	return root, nil
}

func pathMatch(separator string) func(string, string) bool {
	return func(name string, expect string) bool {
		name = duration.ReplaceAllString(name, "")
		return name == expect || strings.HasSuffix(name, separator+expect)
	}
}

func readCounts(path string) (mutationCounts, error) {
	var counts mutationCounts
	content, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return counts, nil
	}
	if err != nil {
		return counts, err
	}
	if err = json.Unmarshal(content, &counts); err != nil {
		return counts, fmt.Errorf("%s: %w", path, err)
	}
	return counts, nil
}

func restore(path string, original []byte, mode os.FileMode, journalPath string) error {
	if err := os.WriteFile(path, original, mode); err != nil {
		return fmt.Errorf("restore %s failed, its original bytes are in %s: %w", path, journalPath, err)
	}
	return os.Remove(journalPath)
}

// restoreJournal runs under the lock, so a journal there is a killed call's, never a running one's.
func restoreJournal(root string, journalPath string, output io.Writer) error {
	content, err := os.ReadFile(journalPath)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var entry journal
	if err = json.Unmarshal(content, &entry); err != nil {
		return fmt.Errorf("%s cannot be read (%w); ele mutate --discard in %s clears it", journalPath, err, root)
	}
	info, statErr := os.Stat(entry.File)
	current, readErr := os.ReadFile(entry.File)
	switch {
	// Killed before the mutation was written or after the restore: the file already holds its original bytes.
	case statErr == nil && readErr == nil && bytes.Equal(current, entry.Original):
		if err = os.Remove(journalPath); err != nil {
			return err
		}
		fmt.Fprintf(output, "cleared the journal of a killed ele mutate; %s already held its original bytes\n", entry.File)
		return nil
	case statErr != nil || readErr != nil || sha1Hex(string(current)) != entry.Mutated:
		return fmt.Errorf("%s changed since a killed ele mutate wrote its mutation, so it is not restored; %s holds its original bytes, and ele mutate --discard in %s clears it", entry.File, journalPath, root)
	}
	if err = restore(entry.File, entry.Original, info.Mode().Perm(), journalPath); err != nil {
		return err
	}
	fmt.Fprintf(output, "restored %s from the journal of a killed ele mutate\n", entry.File)
	return nil
}

// runTests writes the output straight to the log file, so Wait returns when the command exits whatever child holds it, and kills the command's whole process group at the limit and once it exits: killing only the parent leaves a test binary running against the restored file.
func runTests(ctx context.Context, options MutateOptions, log *os.File, label string) testRun {
	fmt.Fprintf(log, "== %s\n", label)
	start, err := log.Seek(0, io.SeekCurrent)
	if err != nil {
		return testRun{exit: -1, output: err.Error()}
	}
	command := exec.CommandContext(ctx, options.Command[0], options.Command[1:]...)
	command.Dir = options.Directory
	command.Stdout = log
	command.Stderr = log
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	command.Cancel = func() error { return syscall.Kill(-command.Process.Pid, syscall.SIGKILL) }
	if err = command.Start(); err != nil {
		fmt.Fprintf(log, "== %s did not start: %v\n", label, err)
		return testRun{exit: -1, output: err.Error()}
	}
	timer := time.AfterFunc(options.Timeout, func() { _ = command.Cancel() })
	_ = command.Wait()
	timedOut := !timer.Stop()
	_ = command.Cancel()
	end, err := log.Seek(0, io.SeekEnd)
	if err != nil {
		return testRun{exit: -1, output: err.Error()}
	}
	output := make([]byte, end-start)
	if _, err = log.ReadAt(output, start); err != nil {
		return testRun{exit: -1, output: err.Error()}
	}
	exit := command.ProcessState.ExitCode()
	fmt.Fprintf(log, "== %s exit %d\n", label, exit)
	return testRun{exit: exit, output: string(output), timedOut: timedOut}
}

// sessionMutations sums the counts of every run of the session, whichever repository: a checkpoint over two repositories logs once.
func sessionMutations(session string) (mutationCounts, []string, error) {
	var total mutationCounts
	if session == "" {
		return total, nil, nil
	}
	directory, err := reviewedDirectory()
	if err != nil {
		return total, nil, err
	}
	files, err := filepath.Glob(filepath.Join(directory, "*."+sha1Hex(session)+".mutations"))
	if err != nil {
		return total, nil, err
	}
	for _, file := range files {
		counts, readErr := readCounts(file)
		if readErr != nil {
			return total, nil, readErr
		}
		total.merge(counts)
	}
	return total, files, nil
}
