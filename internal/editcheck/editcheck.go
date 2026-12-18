package editcheck

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"

	"github.com/nicolaspearson/claude-ephant/internal/checkpoint"
)

const (
	CheckFormat = "format"
	CheckLint   = "lint"
	// As of 2026-12-16 (Claude Code 2.1.345) a hook's context past 10,000 characters reaches the model as a 2,000-character preview.
	HintBudget  = 9500
	outputLimit = 1 << 20
)

var (
	CallLimit  = 10 * time.Second
	CheckLimit = 5 * time.Second
	// Tests hold the file between the formatter's end and the put-back, as another writer would.
	beforePutBack = func(string) {}
	hunkHeader    = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)
	// A pipe held open by a form's leftover child would hold Wait until the kill.
	waitDelay = 200 * time.Millisecond
)

// Call keeps ToolInput raw: one call whose file_path is not a string must not lose the batch.
type Call struct {
	ToolInput    json.RawMessage `json:"tool_input"`
	ToolName     string          `json:"tool_name"`
	ToolResponse json.RawMessage `json:"tool_response"`
}

type Input struct {
	Directory string `json:"cwd"`
	SessionID string `json:"session_id"`
	ToolCalls []Call `json:"tool_calls"`
}

type Repository struct {
	Checks   []string
	Files    []string
	Manifest checkpoint.Manifest
	Root     string
}

type Result struct {
	Findings    []string
	Formatted   []string
	Root        string
	Unformatted []string
}

type hunk struct {
	newCount int
	newStart int
	oldCount int
	oldStart int
}

type run struct {
	exit     int
	output   string
	started  bool
	timedOut bool
}

// EditedFiles reads success from the response: a batch lists failed and refused calls too, and only a response saying the file was written counts.
func EditedFiles(input Input) []string {
	var paths []string
	for _, call := range input.ToolCalls {
		var toolInput struct {
			FilePath string `json:"file_path"`
		}
		var response string
		if call.ToolName != "Edit" && call.ToolName != "Write" || json.Unmarshal(call.ToolInput, &toolInput) != nil || toolInput.FilePath == "" || json.Unmarshal(call.ToolResponse, &response) != nil {
			continue
		}
		changed := strings.HasPrefix(response, "The file ") && strings.Contains(response, " has been updated successfully.") || strings.HasPrefix(response, "File created successfully at: ")
		if changed && !slices.Contains(paths, toolInput.FilePath) {
			paths = append(paths, toolInput.FilePath)
		}
	}
	return paths
}

func Hint(results []Result) string {
	var lines []string
	for _, result := range results {
		if len(result.Findings)+len(result.Formatted)+len(result.Unformatted) == 0 {
			continue
		}
		lines = append(lines, "In "+result.Root+":")
		for _, file := range result.Formatted {
			lines = append(lines, fmt.Sprintf("- %s was formatted by the repository's formatter.", file))
		}
		for _, file := range result.Unformatted {
			lines = append(lines, fmt.Sprintf("- %s is left as edited: the formatter's result was put back, as it removed the file or changed lines away from those changed since HEAD.", file))
		}
		for _, finding := range result.Findings {
			lines = append(lines, "- "+finding)
		}
	}
	if len(lines) == 0 {
		return ""
	}
	header := "ele's edit checks, after this batch of edits:"
	used := units(header) + 1
	for index, line := range lines {
		if used+units(line)+1 > HintBudget-100 {
			lines = append(lines[:index], fmt.Sprintf("%d more lines left out.", len(lines)-index))
			break
		}
		used += units(line) + 1
	}
	return header + "\n" + strings.Join(lines, "\n")
}

func Run(ctx context.Context, repository Repository, deadline time.Time) Result {
	result := Result{Root: repository.Root}
	if slices.Contains(repository.Checks, CheckFormat) {
		for _, entry := range repository.Manifest.EditEntries {
			if files := taken(entry, repository.Files); entry.Fix != "" && len(files) > 0 {
				formatted, unformatted := format(ctx, repository.Root, entry, files, deadline)
				result.Formatted = append(result.Formatted, formatted...)
				result.Unformatted = append(result.Unformatted, unformatted...)
			}
		}
	}
	if slices.Contains(repository.Checks, CheckLint) {
		for _, entry := range repository.Manifest.EditEntries {
			files := taken(entry, repository.Files)
			if entry.Fix != "" || len(files) == 0 {
				continue
			}
			paths := relative(repository.Root, files)
			if entry.Package != "" {
				paths = packages(paths)
			}
			outcome := runCommand(ctx, repository.Root, entry.Command(paths), deadline)
			if !outcome.started || outcome.timedOut {
				continue
			}
			for _, line := range findings(outcome.output, slices.Concat(relative(repository.Root, files), files)) {
				result.Findings = append(result.Findings, entry.Name+": "+line)
			}
		}
	}
	return result
}

// A count of 0 is an insertion after start.
func adjoins(start int, count int, changed map[int]bool) bool {
	lines := []int{start, start + 1}
	if count > 0 {
		lines = nil
		for line := start; line < start+count; line++ {
			lines = append(lines, line)
		}
	}
	return slices.ContainsFunc(lines, func(line int) bool { return changed[line-1] || changed[line] || changed[line+1] })
}

func diffHunks(ctx context.Context, old []byte, new []byte) ([]hunk, bool) {
	directory, err := os.MkdirTemp("", "ele-edit-check-*")
	if err != nil {
		return nil, false
	}
	defer func() { _ = os.RemoveAll(directory) }()
	oldFile, newFile := filepath.Join(directory, "old"), filepath.Join(directory, "new")
	if os.WriteFile(oldFile, old, 0o600) != nil || os.WriteFile(newFile, new, 0o600) != nil {
		return nil, false
	}
	// Exit 1 says the files differ. A user's diff.interHunkContext would fuse hunks.
	output, err := exec.CommandContext(ctx, "git", "diff", "--no-index", "--no-color", "--no-ext-diff", "-U0", "--inter-hunk-context=0", "--", oldFile, newFile).Output()
	var exit *exec.ExitError
	if err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 1) {
		return nil, false
	}
	return hunks(string(output)), true
}

// A package run reports the package's other files too, and a failed run may name no file at all.
func findings(output string, names []string) []string {
	var kept []string
	for line := range strings.SplitSeq(output, "\n") {
		if slices.ContainsFunc(names, func(name string) bool {
			return strings.HasPrefix(line, name+":") || strings.HasPrefix(line, "./"+name+":")
		}) {
			kept = append(kept, strings.TrimSpace(line))
		}
	}
	return kept
}

// A run that fails or is stopped has every file put back whatever it holds: a half-written file is the worse outcome.
func format(ctx context.Context, root string, entry checkpoint.EditEntry, files []string, deadline time.Time) ([]string, []string) {
	before := map[string][]byte{}
	modes := map[string]os.FileMode{}
	for _, file := range files {
		content, err := os.ReadFile(file)
		info, statErr := os.Stat(file)
		if err != nil || statErr != nil {
			return nil, nil
		}
		before[file], modes[file] = content, info.Mode().Perm()
	}
	outcome := runCommand(ctx, root, entry.Command(relative(root, files)), deadline)
	if !outcome.started {
		return nil, nil
	}
	if outcome.timedOut || !slices.Contains(entry.RanStatuses, outcome.exit) {
		for _, file := range files {
			if content, err := os.ReadFile(file); err != nil || !bytes.Equal(content, before[file]) {
				_ = os.WriteFile(file, before[file], modes[file])
			}
		}
		return nil, nil
	}
	var formatted, unformatted []string
	for _, file := range files {
		name := relative(root, []string{file})[0]
		after, err := os.ReadFile(file)
		if err != nil {
			if os.WriteFile(file, before[file], modes[file]) == nil {
				unformatted = append(unformatted, name)
			}
			continue
		}
		if bytes.Equal(after, before[file]) {
			continue
		}
		kept, judged := keep(ctx, root, file, before[file], after)
		if kept {
			formatted = append(formatted, name)
			continue
		}
		beforePutBack(file)
		if now, err := os.ReadFile(file); err == nil && bytes.Equal(now, after) {
			if os.WriteFile(file, before[file], modes[file]) == nil && judged {
				unformatted = append(unformatted, name)
			}
		}
	}
	return formatted, unformatted
}

func hunks(diff string) []hunk {
	var found []hunk
	for line := range strings.SplitSeq(diff, "\n") {
		match := hunkHeader.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		numbers := make([]int, 4)
		for index, text := range match[1:] {
			numbers[index] = 1
			if text != "" {
				numbers[index], _ = strconv.Atoi(text)
			}
		}
		found = append(found, hunk{newCount: numbers[3], newStart: numbers[2], oldCount: numbers[1], oldStart: numbers[0]})
	}
	return found
}

// Judged against the bytes before the formatter, so its own change never counts as the edit's. Not judged where a diff failed, or where HEAD lacks the path and git lists it as neither untracked nor added: the file goes back unnamed.
func keep(ctx context.Context, root string, file string, before []byte, after []byte) (bool, bool) {
	name := filepath.ToSlash(relative(root, []string{file})[0])
	head, err := exec.CommandContext(ctx, "git", "-C", root, "show", "HEAD:"+name).Output()
	if err != nil {
		// Only git's word makes a file new: a path cased unlike git's on a case-insensitive disk is no file in HEAD either.
		status, statusErr := exec.CommandContext(ctx, "git", "--no-optional-locks", "--literal-pathspecs", "-C", root, "status", "--porcelain", "--untracked-files=all", "--", name).Output()
		isNew := statusErr == nil && (bytes.HasPrefix(status, []byte("??")) || bytes.HasPrefix(status, []byte("A")))
		return isNew, isNew
	}
	edited, ok := diffHunks(ctx, head, before)
	if !ok {
		return false, false
	}
	changed := map[int]bool{}
	for _, edit := range edited {
		if edit.newCount == 0 {
			changed[edit.newStart], changed[edit.newStart+1] = true, true
		}
		for line := edit.newStart; line < edit.newStart+edit.newCount; line++ {
			changed[line] = true
		}
	}
	formatterHunks, ok := diffHunks(ctx, before, after)
	if !ok {
		return false, false
	}
	return len(formatterHunks) > 0 && !slices.ContainsFunc(formatterHunks, func(formatterHunk hunk) bool {
		return !adjoins(formatterHunk.oldStart, formatterHunk.oldCount, changed)
	}), true
}

func packages(files []string) []string {
	var directories []string
	for _, file := range files {
		directory := "./" + filepath.ToSlash(filepath.Dir(file))
		if directory == "./." {
			directory = "."
		}
		if !slices.Contains(directories, directory) {
			directories = append(directories, directory)
		}
	}
	return directories
}

func relative(root string, files []string) []string {
	names := make([]string, 0, len(files))
	for _, file := range files {
		name, err := filepath.Rel(root, file)
		if err != nil {
			name = file
		}
		names = append(names, name)
	}
	return names
}

func runCommand(ctx context.Context, root string, text string, deadline time.Time) run {
	limit := min(CheckLimit, time.Until(deadline))
	if limit <= 0 {
		return run{}
	}
	var output limitedBuffer
	command := exec.CommandContext(ctx, "sh", "-c", text)
	command.Dir = root
	command.Stdout, command.Stderr = &output, &output
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	command.Cancel = func() error { return syscall.Kill(-command.Process.Pid, syscall.SIGKILL) }
	command.WaitDelay = waitDelay
	if command.Start() != nil {
		return run{}
	}
	timer := time.AfterFunc(limit, func() { _ = command.Cancel() })
	_ = command.Wait()
	timedOut := !timer.Stop()
	_ = command.Cancel()
	return run{exit: command.ProcessState.ExitCode(), output: output.String(), started: true, timedOut: timedOut}
}

func taken(entry checkpoint.EditEntry, files []string) []string {
	return slices.DeleteFunc(slices.Clone(files), func(file string) bool { return !entry.Takes(file) })
}

func units(text string) int {
	count := 0
	for _, character := range text {
		count += utf16.RuneLen(character)
	}
	return count
}

type limitedBuffer struct {
	bytes.Buffer
}

func (b *limitedBuffer) Write(content []byte) (int, error) {
	if room := outputLimit - b.Len(); room > 0 {
		b.Buffer.Write(content[:min(len(content), room)])
	}
	return len(content), nil
}
