package editcheck

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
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
	CheckFormat   = "format"
	CheckLint     = "lint"
	CheckOrdering = "ordering"
	CheckWrap     = "wrap"
	// A run the call's own limit stopped, or never let start: run again at the next batch.
	CutShort = "cut-short"
	Failed   = "failed"
	// As of 2026-12-16 (Claude Code 2.1.345) a hook's context past 10,000 characters reaches the model as a 2,000-character preview.
	HintBudget  = 9500
	LeftOut     = "left-out"
	NotStarted  = "not-started"
	OverTime    = "over-time"
	Read        = "read"
	Unread      = "unread"
	away        = "away"
	outputLimit = 1 << 20
	removed     = "removed"
)

var (
	CallLimit  = 10 * time.Second
	CheckLimit = 5 * time.Second
	// Tests hold the file between the formatter's end and the put-back, as another writer would.
	beforePutBack = func(string) {}
	// A log line such as time=2026-12-18T10:00 names no file: only a path with an extension counts.
	findingShape = regexp.MustCompile(`(?m)^[^\s:=]+\.[A-Za-z0-9]+:\d+`)
	hunkHeader   = regexp.MustCompile(`^@@ -(\d+)(?:,(\d+))? \+(\d+)(?:,(\d+))? @@`)
	position     = regexp.MustCompile(`^(\d+)(?::\d+)?(?::\s*|\s+)`)
	// A pipe held open by a form's leftover child would hold Wait until the kill.
	waitDelay = 200 * time.Millisecond
)

// Call keeps ToolInput raw: one call whose file_path is not a string must not lose the batch.
type Call struct {
	ToolInput    json.RawMessage `json:"tool_input"`
	ToolName     string          `json:"tool_name"`
	ToolResponse json.RawMessage `json:"tool_response"`
}

// CheckRun names the root-relative files the check took.
type CheckRun struct {
	Files  []string
	Name   string
	Status string
}

// Finding is a check's report on a file, or a file it formatted or left unformatted. A finding's Fingerprint hashes the check, the message and the text of the line it names, never the number, so a moved line keeps it; an unformatted file's hashes the check and its reason; a formatted file has none.
type Finding struct {
	Check       string
	File        string
	Fingerprint string
	Reason      string
	Text        string
}

type Input struct {
	// Set on a subagent's batch, which carries its parent's session.
	AgentID   string `json:"agent_id"`
	Directory string `json:"cwd"`
	SessionID string `json:"session_id"`
	ToolCalls []Call `json:"tool_calls"`
}

type Repository struct {
	Checks   []string
	Files    []string
	Manifest checkpoint.Manifest
	Owner    string
	Project  string
	Root     string
	// Slow names the checks that ran over their own limit earlier in the session.
	Slow []string
}

type Result struct {
	Checks      []CheckRun
	Findings    []Finding
	Formatted   []Finding
	Root        string
	Unformatted []Finding
}

type hunk struct {
	newCount int
	newStart int
	oldCount int
	oldStart int
}

type run struct {
	exit   int
	output string
	status string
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

// Hint returns the results cut to what it sent, so only a sent line is held as hinted.
func Hint(results []Result) (string, []Result) {
	header := "ele's edit checks, after this batch of edits:"
	used := units(header) + 1
	var lines []string
	sent := make([]Result, len(results))
	left := 0
	room := func(line string) bool { return left == 0 && used+units(line)+1 <= HintBudget-100 }
	add := func(line string) {
		used += units(line) + 1
		lines = append(lines, line)
	}
	for index, result := range results {
		sent[index] = Result{Checks: result.Checks, Root: result.Root}
		type item struct {
			add  func()
			line string
		}
		var items []item
		for _, formatted := range result.Formatted {
			items = append(items, item{func() { sent[index].Formatted = append(sent[index].Formatted, formatted) }, fmt.Sprintf("- %s was formatted by the repository's formatter.", formatted.File)})
		}
		for _, unformatted := range result.Unformatted {
			items = append(items, item{func() { sent[index].Unformatted = append(sent[index].Unformatted, unformatted) }, fmt.Sprintf("- %s is left as edited: %s", unformatted.File, unformatted.Text)})
		}
		for _, finding := range result.Findings {
			items = append(items, item{func() { sent[index].Findings = append(sent[index].Findings, finding) }, "- " + finding.Check + ": " + finding.Text})
		}
		if len(items) == 0 {
			continue
		}
		heading := "In " + result.Root + ":"
		if !room(heading + "\n" + items[0].line) {
			left += len(items)
			continue
		}
		add(heading)
		for _, each := range items {
			if !room(each.line) {
				left++
				continue
			}
			add(each.line)
			each.add()
		}
	}
	if len(lines) == 0 && left == 0 {
		return "", sent
	}
	if left > 0 {
		lines = append(lines, fmt.Sprintf("%d more lines left out.", left))
	}
	return header + "\n" + strings.Join(lines, "\n"), sent
}

func Run(ctx context.Context, repository Repository, deadline time.Time) Result {
	result := Result{Root: repository.Root}
	if slices.Contains(repository.Checks, CheckFormat) {
		for _, entry := range repository.Manifest.EditEntries {
			files := taken(entry, repository.Files)
			if entry.Fix == "" || len(files) == 0 {
				continue
			}
			check := CheckRun{Files: Relative(repository.Root, files), Name: entry.Name, Status: LeftOut}
			if !slices.Contains(repository.Slow, entry.Name) {
				var formatted, unformatted []Finding
				formatted, unformatted, check.Status = format(ctx, repository.Root, entry, files, deadline)
				result.Formatted = append(result.Formatted, formatted...)
				result.Unformatted = append(result.Unformatted, unformatted...)
			}
			result.Checks = append(result.Checks, check)
		}
	}
	if slices.Contains(repository.Checks, CheckLint) {
		for _, entry := range repository.Manifest.EditEntries {
			files := taken(entry, repository.Files)
			if entry.Fix != "" || len(files) == 0 {
				continue
			}
			check := CheckRun{Files: Relative(repository.Root, files), Name: entry.Name, Status: LeftOut}
			if !slices.Contains(repository.Slow, entry.Name) {
				var found []Finding
				found, check.Status = lint(ctx, repository.Root, entry, files, deadline)
				result.Findings = append(result.Findings, found...)
			}
			result.Checks = append(result.Checks, check)
		}
	}
	if slices.Contains(repository.Checks, CheckOrdering) {
		files := slices.DeleteFunc(slices.Clone(repository.Files), func(file string) bool { return filepath.Ext(file) != ".go" })
		if len(files) > 0 {
			check := CheckRun{Files: Relative(repository.Root, files), Name: CheckOrdering}
			var found []Finding
			found, check.Status = ordering(ctx, repository.Root, files, deadline)
			result.Findings = append(result.Findings, found...)
			result.Checks = append(result.Checks, check)
		}
	}
	if slices.Contains(repository.Checks, CheckWrap) {
		files := slices.DeleteFunc(slices.Clone(repository.Files), func(file string) bool { return filepath.Ext(file) != ".md" })
		if len(files) > 0 {
			check := CheckRun{Files: Relative(repository.Root, files), Name: CheckWrap}
			var found []Finding
			found, check.Status = wrap(ctx, repository.Root, files, deadline)
			result.Findings = append(result.Findings, found...)
			result.Checks = append(result.Checks, check)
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
func findings(root string, check string, output string, files []string) []Finding {
	var kept []Finding
	for line := range strings.SplitSeq(output, "\n") {
		for _, file := range files {
			name := Relative(root, []string{file})[0]
			rest, found := "", false
			for _, prefix := range []string{name + ":", "./" + name + ":", file + ":"} {
				if after, ok := strings.CutPrefix(line, prefix); ok {
					rest, found = after, true
					break
				}
			}
			if !found {
				continue
			}
			message, text := strings.TrimSpace(rest), ""
			if match := position.FindStringSubmatch(message); match != nil {
				message = message[len(match[0]):]
				text = lineText(file, match[1])
			}
			kept = append(kept, Finding{Check: check, File: name, Fingerprint: fingerprint(check, message, text), Text: strings.TrimSpace(line)})
			break
		}
	}
	return kept
}

func fingerprint(check string, message string, text string) string {
	sum := sha256.Sum256([]byte(check + "\x00" + message + "\x00" + text))
	return hex.EncodeToString(sum[:8])
}

// A run that fails or is stopped has every file put back whatever it holds: a half-written file is the worse outcome.
func format(ctx context.Context, root string, entry checkpoint.EditEntry, files []string, deadline time.Time) ([]Finding, []Finding, string) {
	before := map[string][]byte{}
	modes := map[string]os.FileMode{}
	for _, file := range files {
		content, err := os.ReadFile(file)
		info, statErr := os.Stat(file)
		if err != nil || statErr != nil {
			return nil, nil, NotStarted
		}
		before[file], modes[file] = content, info.Mode().Perm()
	}
	outcome := runCommand(ctx, root, entry.Command(Relative(root, files)), deadline)
	if outcome.status == NotStarted {
		return nil, nil, NotStarted
	}
	if outcome.status != Read || !slices.Contains(entry.RanStatuses, outcome.exit) {
		for _, file := range files {
			if content, err := os.ReadFile(file); err != nil || !bytes.Equal(content, before[file]) {
				_ = os.WriteFile(file, before[file], modes[file])
			}
		}
		if outcome.status == Read {
			return nil, nil, Failed
		}
		return nil, nil, outcome.status
	}
	var formatted, unformatted []Finding
	leave := func(name string, reason string) {
		text := "the formatter's result was put back, as it removed the file."
		if reason == away {
			text = "the formatter's result was put back, as it changed lines away from those changed since HEAD."
		}
		unformatted = append(unformatted, Finding{Check: entry.Name, File: name, Fingerprint: fingerprint(entry.Name, reason, ""), Reason: reason, Text: text})
	}
	for _, file := range files {
		name := Relative(root, []string{file})[0]
		after, err := os.ReadFile(file)
		if err != nil {
			if os.WriteFile(file, before[file], modes[file]) == nil {
				leave(name, removed)
			}
			continue
		}
		if bytes.Equal(after, before[file]) {
			continue
		}
		kept, judged := keep(ctx, root, file, before[file], after)
		if kept {
			formatted = append(formatted, Finding{Check: entry.Name, File: name})
			continue
		}
		beforePutBack(file)
		if now, err := os.ReadFile(file); err == nil && bytes.Equal(now, after) {
			if os.WriteFile(file, before[file], modes[file]) == nil && judged {
				leave(name, away)
			}
		}
	}
	return formatted, unformatted, Read
}

// headVersion returns the file's HEAD content, whether HEAD holds it, and whether git calls it new.
func headVersion(ctx context.Context, root string, file string) ([]byte, bool, bool) {
	name := filepath.ToSlash(Relative(root, []string{file})[0])
	head, err := exec.CommandContext(ctx, "git", "-C", root, "show", "HEAD:"+name).Output()
	if err == nil {
		return head, true, false
	}
	// Only git's word makes a file new: a path cased unlike git's on a case-insensitive disk is no file in HEAD either.
	status, statusErr := exec.CommandContext(ctx, "git", "--no-optional-locks", "--literal-pathspecs", "-C", root, "status", "--porcelain", "--untracked-files=all", "--", name).Output()
	return nil, false, statusErr == nil && (bytes.HasPrefix(status, []byte("??")) || bytes.HasPrefix(status, []byte("A")))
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
	head, inHead, isNew := headVersion(ctx, root, file)
	if !inHead {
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

func lineText(file string, number string) string {
	wanted, err := strconv.Atoi(number)
	content, readErr := os.ReadFile(file)
	if err != nil || readErr != nil || wanted < 1 {
		return ""
	}
	lines := strings.Split(string(content), "\n")
	if wanted > len(lines) {
		return ""
	}
	// A formatter re-indents and realigns a line without changing it.
	return strings.Join(strings.Fields(lines[wanted-1]), " ")
}

// Unread where it exits non-zero and prints no file.ext:line line: a failure naming no file says nothing of the edited ones.
func lint(ctx context.Context, root string, entry checkpoint.EditEntry, files []string, deadline time.Time) ([]Finding, string) {
	paths := Relative(root, files)
	if entry.Package != "" {
		paths = packages(paths)
	}
	outcome := runCommand(ctx, root, entry.Command(paths), deadline)
	if outcome.status != Read {
		return nil, outcome.status
	}
	found := findings(root, entry.Name, outcome.output, files)
	if outcome.exit != 0 && len(found) == 0 && !findingShape.MatchString(outcome.output) {
		return nil, Unread
	}
	return found, Read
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

func Relative(root string, files []string) []string {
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
		return run{status: CutShort}
	}
	var output limitedBuffer
	command := exec.CommandContext(ctx, "sh", "-c", text)
	command.Dir = root
	command.Stdout, command.Stderr = &output, &output
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	command.Cancel = func() error { return syscall.Kill(-command.Process.Pid, syscall.SIGKILL) }
	command.WaitDelay = waitDelay
	if command.Start() != nil {
		return run{status: NotStarted}
	}
	timer := time.AfterFunc(limit, func() { _ = command.Cancel() })
	_ = command.Wait()
	status := Read
	if !timer.Stop() {
		status = OverTime
		if limit < CheckLimit {
			status = CutShort
		}
	}
	_ = command.Cancel()
	return run{exit: command.ProcessState.ExitCode(), output: output.String(), status: status}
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
