package checkpoint

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/nicolaspearson/claude-ephant/internal/transcript"
)

const (
	blockedChanged = 20
	logTargetRunes = 120
	// Enough to hold a turn; the whole transcript is megabytes.
	transcriptTail = 400
)

type clearCause string

const (
	clearedConditional clearCause = "conditional"
	clearedDescription clearCause = "description"
	clearedNegation    clearCause = "negation"
	clearedQuote       clearCause = "quote"
	clearedStatus      clearCause = "status"
)

// -C <dir> and --option[=value] may stand before commit; -C reads -c <name=value> too, as both users compile this with
// (?i). ele shell-quotes a root that needs it.
const gitCommit = `git(\s+(-C\s+('([^']|'\\'')*'|"[^"]*"|\S+)|--[a-z-]+(=\S+)?))*\s+commit`

var (
	// Each matches the start of a done phrase's clause, up to the phrase, where the phrase claims nothing.
	conditionalClaim = regexp.MustCompile(`(?i)\b(once|when|after|until|if|before)\s+(\S+\s+){0,4}$`)
	// A clause opening on the word is a free relative, "What you asked for is complete", a real claim.
	embeddedClaim = regexp.MustCompile(`(?i)\w\s+(how(\s+(far|much|many|long))?|whether|what)\s+(\S+\s+){0,3}$`)
	negatedClaim  = regexp.MustCompile(`(?i)\b(not|isn.t|aren.t|wasn.t|weren.t|never)\s+(yet\s+)?$`)
	// A bare "that's now done" reads as a demonstrative, the shape of a real claim: only a plural verb marks "that" relative.
	relativeClaim = regexp.MustCompile(`(?i)\b(which\s+((is|are|was|were)\s+)?|that\s+(are|were)\s+)$`)
)

var (
	// A conjunction bounds a clause too, so "after the rename and it is complete" keeps its claim.
	clauseBound   = regexp.MustCompile(`(?i)[,;:.!?—]|\b(and|but|so|then)\b`)
	commitCommand = regexp.MustCompile(`(?i)` + gitCommit)
	doneClaim     = regexp.MustCompile(`(?i)` + gitCommit + `|ready (to|for) (commit|merge|review|ship)|(all|work is|that.s|now) done|is complete|(^[\s>*_-]*|[.!?]\s+)[*_]*(done|fixed)\.[*_]*(\s|$)`)
	laterCommit   = regexp.MustCompile(`(?i)\b(once|after|when)\b[^.!?]*\byou can (then )?commit\b`)
	nothingLeft   = regexp.MustCompile(`(?i)\b(nothing|none|no|zero|0)\b[^.;,]*\b(left|remains?|to go)\b`)
	// A pass label, not a fixed sentence: demanding the literal "quality review" and "prose audit" blocked turns that had just run the checkpoint.
	prosePass   = regexp.MustCompile(`(?i)(prose|comments?)[[:space:]]*(audit|pass|review|sweep|—|-|:)`)
	qualityPass = regexp.MustCompile(`(?i)quality[[:space:]]*(review|pass|—|-|:)|bugs[[:space:]]+review`)
	// Read over the line up to the phrase, since a quote spans clause bounds.
	quotedClaim  = regexp.MustCompile("^([^\"]*\"[^\"]*\")*[^\"]*\"[^\"]*$|^([^`]*`[^`]*`)*[^`]*`[^`]*$|“[^”]*$")
	skillInvoked = regexp.MustCompile(`(?i)\x1eTOOL Skill (ele:)?checkpoint|command-name>/?(ele:)?checkpoint|^\x1eTURN */(ele:)?checkpoint`)
	// A count of what is left, "now done; two are left", reports a step; a bare "left" does not, as in "changes left in the working tree".
	stillLeft = regexp.MustCompile(`(?i)\b(are|is) (still )?left\b|\bleft to (do|go)\b|\b(one|two|three|four|five|[0-9]+) (more )?(remains?|to go)\b|\bstill to (do|go|come)\b`)
)

type GateInput struct {
	// IsWork says whether a Bash command may write; nil counts every one as work.
	IsWork    func(command string) bool
	LastReply string
	Root      string
	Session   string
	// Shared is whether another writer works in Root, as a run's writing tab does beside its coordinator: what moved
	// is then the turn's own only where its edits name it, even after Bash work or where the tail cut the turn's start.
	Shared         bool
	StopHookActive bool
	TranscriptPath string
}

// Gate returns the block reason for a turn that changed files and claims done without a checkpoint, or "" to let it end,
// with the lines a rule cleared where it weighed the reply and found no claim.
func Gate(ctx context.Context, input GateInput, stateFile string) (string, []Cleared) {
	tail := renderTail(input.TranscriptPath)
	// Before every return: another session's gate reads this list whether or not this stop weighs anything.
	saveEdited(ctx, input, tail)
	// One interruption per turn: continuing from this hook always proceeds, so a refusal can never loop.
	if input.StopHookActive {
		return "", nil
	}
	// Only this turn's edits count. A missing baseline means this turn's start was never seen, and blocking on dirt that predates the session is the false positive this guard exists to avoid.
	baseline, err := ReadState(stateFile)
	if err != nil {
		return "", nil
	}
	now, err := WriteState(ctx, input.Root)
	if err != nil {
		return "", nil
	}
	moved := MovedPaths(baseline, now)
	if len(moved) == 0 && now.Capped == 0 {
		return "", nil
	}
	turn := withReply(lastTurn(tail), input.LastReply)
	// Past the cap a path has no hash to move: the turn's edits stand in, and a placeholder for a Bash write, which names none.
	if now.Capped > 0 {
		edited, bashWork := turnEdits(turn, input.Root, input.IsWork)
		moved = append(moved, slices.Collect(maps.Keys(edited))...)
		if len(edited) == 0 && bashWork {
			moved = append(moved, fmt.Sprintf("(Bash writes past the %d-path cap)", PathCap))
		}
		slices.Sort(moved)
		moved = slices.Compact(moved)
	}
	moved = ownPaths(moved, turn, input)
	if len(moved) == 0 || Covered(ctx, input.Root, now, moved) || Open(ctx, input.Root, input.Session) || OptedOut(ctx, input.Root, input.Session, moved) {
		return "", nil
	}
	claim, cleared := claimsDone(finalText(turn))
	if claim == "" {
		for index := range cleared {
			cleared[index].Line, cleared[index].Root, cleared[index].Session = transcript.Truncate(cleared[index].Line), input.Root, input.Session
		}
		return "", cleared
	}
	if anyLine(skillInvoked, withoutBash(turn)) {
		return "", nil
	}
	// Spoken text only: a prompt naming the quality and prose passes is not them run.
	said := spokenText(turn)
	if anyLine(qualityPass, said) && anyLine(prosePass, said) {
		return "", nil
	}
	if len(moved) > blockedChanged {
		moved = moved[:blockedChanged]
	}
	return "Files changed this turn, the reply says the work is done, and no checkpoint was reported.\n\nChanged: " + strings.Join(moved, " ") +
		"\n\nClaim: " + transcript.Truncate(claim) +
		"\n\nThe `ele:checkpoint` skill reviews work before it is reported done.\n\nWork not done — mid-task, waiting on the user, or an investigation — is not a checkpoint: the reply says so and what remains, and the turn ends.\n\nWork the user said needs no checkpoint has its paths exempted for this session with `ele checkpoint optout " + shellQuote(input.Root) + " \"<glob>\" ...`", nil
}

// HookLog appends to the machine-wide hook log; its tab-separated fields and their order are shared with the user's other hooks.
func HookLog(decision string, rule string, target string, now time.Time) {
	stamp := now.UTC().Format("2006-01-02T15:04:05Z")
	file := os.Getenv("HOOK_LOG")
	if file == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return
		}
		file = filepath.Join(home, ".claude", "logs", "hooks-"+stamp[:7]+".log")
	}
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return
	}
	target = strings.NewReplacer("\t", " ", "\n", " ").Replace(target)
	if runes := []rune(target); len(runes) > logTargetRunes {
		target = string(runes[:logTargetRunes])
	}
	directory := os.Getenv("PWD")
	if directory == "" {
		directory, _ = os.Getwd()
	}
	class := "unclassified"
	if rule == "checkpoint" {
		class = "quality"
	}
	line := strings.Join([]string{stamp, class, decision, rule, target, directory[strings.LastIndex(directory, "/")+1:]}, "\t") + "\n"
	log, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	_, _ = log.WriteString(line)
	_ = log.Close()
}

func anyLine(pattern *regexp.Regexp, text string) bool {
	for line := range strings.SplitSeq(text, "\n") {
		if pattern.MatchString(line) {
			return true
		}
	}
	return false
}

func claimsDone(text string) (claim string, cleared []Cleared) {
	commit := ""
	for line := range strings.SplitSeq(text, "\n") {
		switch {
		case !doneClaim.MatchString(line):
		case commitCommand.MatchString(line):
			if commit == "" {
				commit = line
			}
		case stillLeft.MatchString(line) && !nothingLeft.MatchString(line):
		default:
			claims, causes := lineClaims(line)
			if claims {
				return line, cleared
			}
			cleared = append(cleared, Cleared{Causes: causes, Line: line})
		}
	}
	if anyLine(laterCommit, text) {
		return "", cleared
	}
	return commit, cleared
}

func clearedBy(line string, start int) clearCause {
	prefix := line[:start]
	if quotedClaim.MatchString(prefix) {
		return clearedQuote
	}
	clause := prefix
	if bounds := clauseBound.FindAllStringIndex(prefix, -1); len(bounds) > 0 {
		clause = prefix[bounds[len(bounds)-1][1]:]
	}
	for _, marker := range []struct {
		cause   clearCause
		pattern *regexp.Regexp
	}{
		{cause: clearedConditional, pattern: conditionalClaim},
		{cause: clearedDescription, pattern: embeddedClaim},
		{cause: clearedNegation, pattern: negatedClaim},
		{cause: clearedStatus, pattern: relativeClaim},
	} {
		if marker.pattern.MatchString(clause) {
			return marker.cause
		}
	}
	return ""
}

func lineClaims(line string) (claims bool, causes []string) {
	for _, match := range doneClaim.FindAllStringIndex(line, -1) {
		cause := clearedBy(line, match[0])
		if cause == "" {
			return true, nil
		}
		causes = append(causes, string(cause))
	}
	slices.Sort(causes)
	return false, slices.Compact(causes)
}

func finalText(turn string) string {
	var block []string
	on := false
	for line := range strings.SplitSeq(turn, "\n") {
		switch {
		case line == "\x1eTEXT":
			on, block = true, nil
		case strings.HasPrefix(line, "\x1e"):
			on = false
		case on:
			block = append(block, line)
		}
	}
	return strings.Join(block, "\n")
}

func inputString(raw json.RawMessage) string {
	var text string
	_ = json.Unmarshal(raw, &text)
	return text
}

func lastTurn(tail string) string {
	turnStart := 0
	for at, line := range strings.Split(tail, "\n") {
		if strings.HasPrefix(line, "\x1eTURN") {
			turnStart = at
		}
	}
	return strings.TrimRight(strings.Join(strings.Split(tail, "\n")[turnStart:], "\n"), "\n")
}

// ownPaths is the moved paths this turn's repository edits named, since sessions share the tree; with none, every
// moved path if a Bash command may have written, since Bash names no path, else none. In a shared tree only the
// named ones count. Where every moved path is weighed, those another session's edit calls named are left out.
func ownPaths(moved []string, turn string, input GateInput) []string {
	// The tail cut the turn's start, and with it edits this turn made.
	if !strings.HasPrefix(turn, "\x1eTURN") && !input.Shared {
		return withoutForeign(moved, input)
	}
	paths, bashWork := turnEdits(turn, input.Root, input.IsWork)
	if len(paths) == 0 {
		if bashWork && !input.Shared {
			return withoutForeign(moved, input)
		}
		return nil
	}
	var own []string
	for _, path := range moved {
		if paths[path] {
			own = append(own, path)
		}
	}
	return own
}

func turnEdits(turn string, root string, isWork func(string) bool) (map[string]bool, bool) {
	edited := map[string]bool{}
	bashWork := false
	for line := range strings.SplitSeq(turn, "\n") {
		call, ok := strings.CutPrefix(line, "\x1eTOOL ")
		if !ok {
			continue
		}
		name, argument, _ := strings.Cut(call, " ")
		value, err := strconv.Unquote(argument)
		switch name {
		case "Bash":
			bashWork = bashWork || err != nil || isWork == nil || isWork(value)
		case "Edit", "MultiEdit", "NotebookEdit", "Write":
			if path := repositoryPath(root, value); err == nil && value != "" && !filepath.IsAbs(path) && !strings.HasPrefix(path, "..") {
				edited[path] = true
			}
		}
	}
	return edited, bashWork
}

// A typed prompt's content is a string, or, with an image pasted, an array of text and image parts; a tool result's
// is an array of tool_result parts, and Claude Code's interrupt marker a lone text part, neither of which starts a turn.
func promptText(content json.RawMessage) (string, bool) {
	var prompt string
	if json.Unmarshal(content, &prompt) == nil {
		return prompt, true
	}
	var parts []struct {
		Text string `json:"text"`
		Type string `json:"type"`
	}
	if json.Unmarshal(content, &parts) != nil {
		return "", false
	}
	var texts []string
	typed := false
	for _, part := range parts {
		switch part.Type {
		case "tool_result":
			// An answer with an image attached carries one beside its tool result: still the turn's own reply.
			return "", false
		case "image":
			typed = true
		case "text":
			if strings.HasPrefix(part.Text, "[Request interrupted by user") {
				continue
			}
			typed = true
			texts = append(texts, part.Text)
		}
	}
	return strings.Join(texts, "\n"), typed
}

func renderAssistant(content json.RawMessage) string {
	// Raw, not string: another tool's input of another type under one of these keys would fail the whole message.
	var items []struct {
		Input struct {
			Command      json.RawMessage `json:"command"`
			FilePath     json.RawMessage `json:"file_path"`
			NotebookPath json.RawMessage `json:"notebook_path"`
			Skill        json.RawMessage `json:"skill"`
		} `json:"input"`
		Name string `json:"name"`
		Text string `json:"text"`
		Type string `json:"type"`
	}
	if json.Unmarshal(content, &items) != nil {
		return ""
	}
	var parts []string
	for _, item := range items {
		switch item.Type {
		case "text":
			parts = append(parts, "\x1eTEXT\n"+item.Text)
		case "tool_use":
			// Quoted: a command or path spans lines, and the turn is read line by line.
			switch item.Name {
			case "Bash":
				parts = append(parts, "\x1eTOOL Bash "+strconv.Quote(inputString(item.Input.Command)))
			case "Edit", "MultiEdit", "NotebookEdit", "Write":
				path := item.Input.FilePath
				if item.Name == "NotebookEdit" {
					path = item.Input.NotebookPath
				}
				parts = append(parts, "\x1eTOOL "+item.Name+" "+strconv.Quote(inputString(path)))
			default:
				parts = append(parts, "\x1eTOOL "+item.Name+" "+skillText(item.Input.Skill))
			}
		}
	}
	return strings.Join(parts, "\n")
}

func renderTail(path string) string {
	if path == "" {
		return ""
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	format := transcript.Detect(content)
	raw := strings.Split(strings.TrimSuffix(string(content), "\n"), "\n")
	// The tail counts translated lines: omp writes lines ele does not read between those it does.
	var lines [][]byte
	for at := len(raw) - 1; at >= 0 && len(lines) < transcriptTail; at-- {
		if line := format.Line([]byte(raw[at])); line != nil {
			lines = append(lines, line)
		}
	}
	slices.Reverse(lines)
	var rendered []string
	for _, line := range lines {
		var entry struct {
			IsMeta  bool `json:"isMeta"`
			Message struct {
				Content json.RawMessage `json:"content"`
			} `json:"message"`
			Type string `json:"type"`
		}
		if json.Unmarshal(line, &entry) != nil {
			continue
		}
		switch entry.Type {
		case "user":
			if prompt, typed := promptText(entry.Message.Content); typed && !entry.IsMeta {
				rendered = append(rendered, "\x1eTURN "+prompt)
			}
		case "assistant":
			rendered = append(rendered, renderAssistant(entry.Message.Content))
		}
	}
	return strings.Join(rendered, "\n")
}

// repositoryPath is path relative to root, as git names it; a symlinked /tmp or checkout spells the same file another way.
func repositoryPath(root string, path string) string {
	if !filepath.IsAbs(path) {
		return filepath.ToSlash(filepath.Clean(path))
	}
	if relative, err := filepath.Rel(root, path); err == nil && !strings.HasPrefix(relative, "..") {
		return filepath.ToSlash(relative)
	}
	directory, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		return path
	}
	physicalRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return path
	}
	if relative, err := filepath.Rel(physicalRoot, filepath.Join(directory, filepath.Base(path))); err == nil && !strings.HasPrefix(relative, "..") {
		return filepath.ToSlash(relative)
	}
	return path
}

func saveEdited(ctx context.Context, input GateInput, tail string) {
	file, err := EditedFile(input.Session, input.Root)
	if err != nil {
		return
	}
	edited, _ := turnEdits(tail, input.Root, nil)
	listed, _ := readLines(file)
	for _, path := range listed {
		edited[path] = true
	}
	if len(edited) == 0 {
		return
	}
	dirty := dirtyPaths(ctx, input.Root)
	var kept []string
	for path := range edited {
		// A path holding a newline would split in the list: it stays unlisted, weighed as before.
		if _, found := slices.BinarySearch(dirty, path); found && !strings.Contains(path, "\n") {
			kept = append(kept, path)
		}
	}
	if len(kept) == 0 {
		_ = os.Remove(file)
		return
	}
	slices.Sort(kept)
	// Renamed into place: another session's gate never reads half a list.
	if os.WriteFile(file+".tmp", []byte(strings.Join(kept, "\n")+"\n"), 0o600) == nil {
		_ = os.Rename(file+".tmp", file)
	}
}

func shellQuote(text string) string {
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}

// skillText is "" for an absent, null or false skill, a string as is, and anything else as its JSON.
func skillText(raw json.RawMessage) string {
	var value any
	if json.Unmarshal(raw, &value) != nil || value == nil || value == false {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	return string(bytes.TrimSpace(raw))
}

func spokenText(turn string) string {
	var said []string
	on := false
	for line := range strings.SplitSeq(turn, "\n") {
		switch {
		case line == "\x1eTEXT":
			on = true
		case strings.HasPrefix(line, "\x1e"):
			on = false
		case on:
			said = append(said, line)
		}
	}
	return strings.Join(said, "\n")
}

// As of 2026-12-18 (Claude Code 2.1.345) the Stop hook can run before the final reply reaches the transcript. With no
// turn read, a reply alone names nothing this turn wrote.
func withReply(turn string, reply string) string {
	reply = strings.TrimSpace(reply)
	if reply == "" || turn == "" || strings.TrimSpace(finalText(turn)) == reply {
		return turn
	}
	return strings.TrimRight(turn, "\n") + "\n\x1eTEXT\n" + reply
}

// withoutBash drops Bash lines: a command that greps transcripts for a skill call is not one.
func withoutBash(turn string) string {
	var kept []string
	for line := range strings.SplitSeq(turn, "\n") {
		if !strings.HasPrefix(line, "\x1eTOOL Bash ") {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

// withoutForeign drops the paths another session's edited list names, taken as its files.
func withoutForeign(moved []string, input GateInput) []string {
	foreign := foreignEdited(input.Session, input.Root)
	if len(foreign) == 0 {
		return moved
	}
	return slices.DeleteFunc(moved, func(path string) bool { return foreign[path] })
}
