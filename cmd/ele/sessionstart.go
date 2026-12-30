package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"

	"github.com/nicolaspearson/claude-ephant/internal/config"
	"github.com/nicolaspearson/claude-ephant/internal/datadir"
	"github.com/nicolaspearson/claude-ephant/internal/harness"
	"github.com/nicolaspearson/claude-ephant/internal/highlight"
	"github.com/nicolaspearson/claude-ephant/internal/index"
	"github.com/nicolaspearson/claude-ephant/internal/notes"
	"github.com/nicolaspearson/claude-ephant/internal/ownermap"
	"github.com/nicolaspearson/claude-ephant/internal/redact"
	ledger "github.com/nicolaspearson/claude-ephant/internal/run"
)

const (
	// Bytes of the notes block, about 1.5k tokens; open questions may exceed it.
	contextBudget = 6000
	syncLogCap    = 1 << 20
)

const (
	// UTF-16 units, assumed from the docs' "characters". As of 2026-12-18 (Claude
	// Code 2.1.345) each hook output field, additionalContext and systemMessage
	// alike, past 10,000 reaches its reader as a 2,000-character preview; the
	// margin holds lines written outside writeSessionStart.
	blockBudget      = 9500
	candidateAgeDays = 14
	candidateRoom    = 1200
	hookInputLimit   = 1 << 20
	notesFloor       = 1500
	planBodyBudget   = 2000
	planRoom         = 2500
	reminderRoom     = 1200
	runBodyBudget    = 2000
	runRoom          = 2500
	sectionBreak     = "----\n"
	sessionHint      = "A note's discussion: ele show --note <id>.\n"
	sessionPrefix    = 8
	specRoom         = 400
	staleAfter       = 24 * time.Hour
)

// fitList never cuts the header or the count line, so a room too small for both is overrun by them. Once one entry
// takes its brief form no later one is whole, so a list read top down never skips back to longer entries.
func fitList(header string, whole []string, brief []string, extra int, more func(hidden int, listed bool) string, room int) (text string, cut bool) {
	var out strings.Builder
	out.WriteString(header)
	units, short := utf16Units(header), false
	for index := range whole {
		count := ""
		if hidden := len(whole) - index - 1 + extra; hidden > 0 {
			count = more(hidden, true)
		}
		switch {
		case !short && units+utf16Units(whole[index]+count) <= room:
			out.WriteString(whole[index])
			units += utf16Units(whole[index])
		case brief != nil && units+utf16Units(brief[index]+count) <= room:
			short = true
			out.WriteString(brief[index])
			units += utf16Units(brief[index])
		default:
			out.WriteString(more(len(whole)-index+extra, index > 0))
			return out.String(), true
		}
	}
	if extra > 0 {
		out.WriteString(more(extra, len(whole) > 0))
	}
	return out.String(), short || extra > 0
}

// A lone handoff too long for its room is listed rather than cut, so it stays pending and is never marked shown unread.
func handoffSection(dataDirectory string, pending []notes.Note, now time.Time, asked bool, room int) (section string, listed bool, cut bool) {
	once := fmt.Sprintf("Handoff from ele, %s, shown once:\n%s\n", noteSource(pending[0]), strings.TrimSpace(redact.Redact(pending[0].Body)))
	if asked || utf16Units(once) > room {
		header := "1 handoff from ele, pending until picked or dropped:\n"
		if len(pending) > 1 {
			header = fmt.Sprintf("%d handoffs from ele, newest first, each pending until picked or dropped:\n", len(pending))
		}
		whole, brief := make([]string, len(pending)), make([]string, len(pending))
		for index, handoff := range pending {
			whole[index] = fmt.Sprintf("- %s:\n  %s\n", noteSource(handoff), strings.ReplaceAll(strings.TrimSpace(redact.Redact(handoff.Body)), "\n", "\n  "))
			brief[index] = fmt.Sprintf("- %s; ele handoff list shows it\n", noteSource(handoff))
		}
		section, cut = fitList(header, whole, brief, 0, listCount("ele handoff list", "more handoff", "more handoffs"), room)
		return section, true, cut
	}
	if err := notes.MarkShown(filepath.Join(dataDirectory, "notes"), pending[0], now); err != nil {
		once += fmt.Sprintf("ele: %v; the next startup or /clear shows that note as a handoff\n", err)
	}
	return once, false, false
}

func hookSource(input io.Reader) (source string, session string) {
	var hook struct {
		SessionID string `json:"session_id"`
		Source    string `json:"source"`
	}
	readHookInput(input, &hook)
	return hook.Source, hook.SessionID
}

func isPlanCandidate(note notes.Note) bool {
	return labelled(note.Body, "plan candidate")
}

func isReviewNudge(note notes.Note) bool {
	return note.Kind == notes.KindReminder && note.Scope == notes.ScopeGlobal && labelled(note.Body, "candidate review")
}

func labelled(body string, label string) bool {
	body = strings.TrimSpace(body)
	if len(body) < len(label) || !strings.EqualFold(body[:len(label)], label) {
		return false
	}
	rest := strings.TrimLeft(body[len(label):], " ")
	return rest != "" && strings.ContainsRune(":(,", rune(rest[0]))
}

func listCount(command string, singular string, several string) func(hidden int, listed bool) string {
	return func(hidden int, listed bool) string {
		if !listed {
			return "None shown for room; " + command + " shows every one.\n"
		}
		return fmt.Sprintf("+%s not shown; %s shows every one.\n", plural(hidden, singular, several), command)
	}
}

func liveNotes(all []notes.Note, project string) (questions []notes.Note, others []notes.Note) {
	superseded := map[string]bool{}
	for _, note := range all {
		for _, target := range note.Supersedes {
			superseded[target] = true
		}
	}
	for _, note := range all {
		switch {
		case superseded[note.ID], note.Scope == notes.ScopeProject && note.Project != project, note.Kind == notes.KindFlag, note.Kind == notes.KindHandoff, note.Kind == notes.KindPlan, note.Kind == notes.KindReminder:
		case note.Kind == notes.KindQuestion:
			questions = append(questions, note)
		default:
			others = append(others, note)
		}
	}
	newestFirst := func(a, b notes.Note) int { return cmp.Or(cmp.Compare(b.Date, a.Date), cmp.Compare(b.ID, a.ID)) }
	slices.SortFunc(questions, newestFirst)
	slices.SortFunc(others, newestFirst)
	return questions, others
}

func noteLine(note notes.Note) string {
	from := ""
	if note.Session != "" {
		from = " (session " + note.Session[:min(len(note.Session), sessionPrefix)] + ")"
	}
	return fmt.Sprintf("- %s %s %s%s: %s\n", note.Date, note.Kind, note.ID, from, redact.Redact(strings.Join(strings.Fields(note.Body), " ")))
}

func noteSource(note notes.Note) string {
	written := note.Date
	if when, err := time.Parse(time.RFC3339, note.Time); err == nil {
		written = when.UTC().Format("2006-01-02 15:04Z")
	}
	if note.Session != "" {
		written += ", session " + note.Session[:min(len(note.Session), sessionPrefix)]
	}
	return "note " + note.ID + " of " + written
}

func planSection(ctx context.Context, all []notes.Note, project string, noteDirectory string, source string, room int) (section string, instruction string) {
	active := activePlans(all, project)
	root, err := checkoutRoot()
	if err != nil {
		return fmt.Sprintf("ele could not find the checkout for %s: %v\n", plural(len(active), "active plan", "active plans"), err), ""
	}
	plans := loadPlanSet(root, all, project, noteDirectory)
	state := func(relative string, bodyLimit int) (string, bool) {
		view, err := planView(ctx, root, relative, bodyLimit, plans)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return fmt.Sprintf(activePlanMissing, relative), false
		case err != nil:
			// A parse error quotes the file.
			return redact.Redact(err.Error()), false
		}
		return view, true
	}
	ask := "whether to work a plan, and which, before starting anything; ele plan show <path> prints one"
	if len(active) == 1 {
		ask = "whether to work this plan before starting anything; /ele:plan, which the user runs, picks it up"
	}
	instruction = "Ask the user " + ask + ".\n"
	if source == "compact" {
		instruction = "If this session was mid-task when it compacted, carry on, re-reading the plan item from its file if it was one. Otherwise ask the user " + ask + ".\n"
	}
	room -= utf16Units(instruction)
	if len(active) == 1 {
		view, ok := state(active[0].Body, planBodyBudget)
		if !ok {
			return "ele: " + view + "\n", ""
		}
		section = "Active plan from ele:\n" + view
		// The body is cut at a line boundary, so a limit lowered by the overrun alone can render the same view.
		for limit, over := planBodyBudget, utf16Units(section)-room; over > 0 && limit > over; over = utf16Units(section) - room {
			limit -= over
			view, _ = state(active[0].Body, limit)
			section = "Active plan from ele:\n" + view
		}
		if utf16Units(section) > room {
			section = fmt.Sprintf("Active plan from ele: %s; ele plan show %s prints it.\n", active[0].Body, active[0].Body)
		}
		return section, instruction
	}
	summaries := make([]string, len(active))
	for index, note := range active {
		summaries[index] = fmt.Sprintf("- %s\n", planSummary(ctx, root, note.Body, plans))
	}
	section, _ = fitList(fmt.Sprintf("%d active plans from ele, newest first:\n", len(active)), summaries, nil, 0, listCount("ele plan list", "more plan", "more plans"), room)
	return section, instruction
}

// A terminal is never read: run by hand, a hook command would wait on it.
func readHookInput(input io.Reader, hook any) bool {
	if isTerminal(input) {
		return false
	}
	return json.NewDecoder(io.LimitReader(input, hookInputLimit)).Decode(hook) == nil
}

func isTerminal(input io.Reader) bool {
	file, ok := input.(*os.File)
	if !ok {
		return false
	}
	info, err := file.Stat()
	return err != nil || info.Mode()&os.ModeCharDevice != 0
}

func reminderSection(due []notes.Note, nudgeCounts string, room int) string {
	lines := make([]string, len(due))
	for index, reminder := range due {
		counts := ""
		if isReviewNudge(reminder) {
			counts = " " + nudgeCounts
		}
		lines[index] = fmt.Sprintf("- %sdue %s, reminder %s%s: %s%s\n", nudgeMarker(reminder), reminder.Due, reminder.ID, interval(reminder), redact.Redact(strings.Join(strings.Fields(reminder.Body), " ")), counts)
	}
	section, _ := fitList("Reminders from ele, due:\n", lines, nil, 0, listCount("ele reminder list", "more reminder", "more reminders"), room)
	return section
}

// A run tab is told nothing: its run reaches it through its own hooks, and it never coordinates one.
func runSection(dataDirectory string, source string, session string, room int) (section string, instruction string) {
	if os.Getenv(runVariable) != "" {
		return "", ""
	}
	live, err := allLiveRuns(dataDirectory)
	if err != nil {
		return fmt.Sprintf("ele could not read its runs: %s\n", redact.Redact(err.Error())), ""
	}
	if len(live) == 0 {
		return "", ""
	}
	root, err := checkoutRoot()
	if err != nil {
		return fmt.Sprintf("ele could not find the checkout for %s: %v\n", plural(len(live), "live run", "live runs"), err), ""
	}
	// An omp session is neither listed nor told it coordinates: ele run spawn refuses an omp coordinator, and the
	// extension gives ele sync --background no input, so its end would never be recorded and no session could follow it.
	claude := harness.Current(os.Getenv) != harness.Omp
	var told strings.Builder
	var whole, brief []string
	for _, resolved := range live {
		if resolved.state.Root != root {
			continue
		}
		var out strings.Builder
		if claude {
			if resolved, err = succeedCoordinator(resolved, source, session); err != nil {
				fmt.Fprintf(&out, "ele could not list this session as a coordinator of run %s: %v\n", resolved.id, err)
			}
		}
		state := resolved.state
		// The run can end while succeedCoordinator waits.
		if !state.Live() {
			if out.Len() > 0 {
				whole, brief = append(whole, redact.Redact(out.String())), append(brief, redact.Redact(out.String()))
			}
			continue
		}
		if resolved, err = withStopEnds(resolved); err != nil {
			fmt.Fprintf(&out, "ele could not read run %s's ledger for how its tabs' stops ended: %v\n", resolved.id, err)
		}
		state = resolved.state
		open := 0
		for _, question := range state.Questions {
			if question.Open() {
				open++
			}
		}
		fmt.Fprintf(&out, "Live run from ele: %s of %s, %s: %s live, %s open", resolved.id, state.Ref, state.Mode, plural(len(liveTabs(state)), "tab", "tabs"), plural(open, "question", "questions"))
		if awaiting := len(state.Provisional()); awaiting > 0 {
			fmt.Fprintf(&out, ", %s awaiting you", plural(awaiting, "auto-pilot answer", "auto-pilot answers"))
		}
		out.WriteString(".\n")
		brief = append(brief, redact.Redact(out.String())+fmt.Sprintf("[ele run status --run %s prints it whole]\n", resolved.id))
		var body strings.Builder
		owed, sectionsErr := writeRunSections(&body, state)
		if sectionsErr != nil {
			fmt.Fprintf(&body, "ele could not read the run's spec for alignment: %v\n", sectionsErr)
		}
		writeRunOpen(&body, resolved, owed)
		if body.Len() > 0 {
			lines := strings.Split(strings.TrimSuffix(body.String(), "\n"), "\n")
			written := 0
			for at, line := range lines {
				if written += len(line) + 1; written > runBodyBudget {
					fmt.Fprintf(&out, "[%s of the run not shown; ele run status --run %s prints it whole]\n", plural(len(lines)-at, "line", "lines"), resolved.id)
					break
				}
				out.WriteString(line + "\n")
			}
		}
		whole = append(whole, redact.Redact(out.String()))
		if claude && state.Coordinates(session) {
			fmt.Fprintf(&told, "This session coordinates run %s: the user goes on with it by typing /ele:super-agent %s; say so.\n", resolved.id, state.Spec)
		}
	}
	if len(whole) == 0 {
		return "", told.String()
	}
	section, _ = fitList("", whole, brief, 0, listCount("ele run status", "more live run", "more live runs"), room-utf16Units(told.String()))
	return section, told.String()
}

func sessionCount(ctx context.Context, dataDirectory string, owner string, project string) (int, error) {
	searchIndex, err := index.OpenChecked(filepath.Join(dataDirectory, "ele.db"))
	if err != nil {
		return 0, err
	}
	defer searchIndex.Close()
	return searchIndex.SessionCount(ctx, owner, project)
}

func sessionStart(ctx context.Context, args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("session-start", stderr)
	noSync := flags.Bool("no-sync", false, "do not start a background sync")
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	dataDirectory, err := datadir.Path()
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	now := time.Now()
	source, session := hookSource(stdin)
	recordHookVersion(session)
	var block strings.Builder
	if source == "compact" {
		fmt.Fprintf(&block, "This session compacted at %s; what came before that is a summary, not the conversation.\n", now.UTC().Format(time.RFC3339))
		forgetEditHints(dataDirectory, session)
	}
	notice := datadir.TakeNotice(dataDirectory)
	if notice != "" {
		fmt.Fprintln(&block, notice)
	}
	code := 0
	shown, coloured, err := writeSessionStart(ctx, &block, dataDirectory, now, source, session)
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		code = 1
	}
	switch {
	case notice != "" && shown != "":
		shown = highlight.Message(notice, false) + "\n" + highlight.Message(sectionBreak, coloured) + shown
	case notice != "":
		shown = highlight.Message(notice, false)
	}
	if !*noSync {
		if err = startSync(dataDirectory); err != nil {
			fmt.Fprintf(&block, "ele could not start a background sync: %v\n", err)
		}
	}
	if err = writeHookOutput(stdout, block.String(), shown); err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		code = 1
	}
	return code
}

// specSection names the checkout's specs by path alone: their run readiness reads other repositories' plans.
func specSection(room int) string {
	root, err := checkoutRoot()
	if err != nil {
		return ""
	}
	paths, err := specFiles(root)
	switch {
	case err != nil:
		return redact.Redact("ele could not list the specs: "+err.Error()) + "\n"
	case len(paths) == 0:
		return ""
	}
	if len(paths) == 1 {
		return fmt.Sprintf("Spec from ele: %s; /ele:spec, which the user runs, picks it up.\n", paths[0])
	}
	section := fmt.Sprintf("Specs from ele: %s; /ele:spec, which the user runs, picks one up.\n", strings.Join(paths, ", "))
	if utf16Units(section) > room {
		return fmt.Sprintf("Specs from ele: %s in this checkout; /ele:spec, which the user runs, picks one up.\n", plural(len(paths), "spec", "specs"))
	}
	return section
}

func startSync(dataDirectory string) error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	if err = os.MkdirAll(dataDirectory, 0o700); err != nil {
		return err
	}
	logPath := filepath.Join(dataDirectory, "sync.log")
	if err = rotateSyncLog(logPath); err != nil {
		return err
	}
	logFile, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer logFile.Close()
	command := exec.Command(executable, "sync")
	command.Env = append(os.Environ(), backgroundSyncVariable+"=1")
	command.Stdout, command.Stderr = logFile, logFile
	// Own process group: a signal to the hook's group does not reach the sync.
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	if err = command.Start(); err != nil {
		return err
	}
	return command.Process.Release()
}

// A sync still writing the rotated log keeps its descriptor, so its output lands in sync.log.1.
func rotateSyncLog(path string) error {
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && info.Size() < syncLogCap) {
		return nil
	}
	if err != nil {
		return err
	}
	if err = os.Rename(path, path+".1"); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

var beforeSuccessorLock = func() {}

// Both transcript checks, the grant of auto-pilot and a commit's yes, read a listed session's transcript, so a session
// is listed on no weaker ground: a startup's, or one that follows an end for any other reason, is not. Nothing in a
// hook's input ties the session to the one that ended, so the first session /clear or a compaction starts in the
// checkout after that end is the one listed.
func succeedCoordinator(resolved resolvedRun, source string, session string) (resolvedRun, error) {
	if session == "" || source != "clear" && source != "compact" || resolved.state.Coordinates(session) {
		return resolved, nil
	}
	vacated := func(state ledger.State) bool {
		ended := lastCoordinator(state).Ended
		return state.Live() && (ended == "clear" || ended == "compact")
	}
	// As of 2026-12-11 (Claude Code 2.1.332) /clear fires SessionEnd and, 0.15 s later, SessionStart, so the end ele
	// sync --background records can land after this hook has read the ledger.
	for step := 0; source == "clear" && !vacated(resolved.state) && step < successorSteps; step++ {
		time.Sleep(successorStep)
		var err error
		if resolved, err = reread(resolved); err != nil {
			return resolved, err
		}
	}
	if !vacated(resolved.state) {
		return resolved, nil
	}
	beforeSuccessorLock()
	// Read again under the run's lock, so two sessions starting at once do not both take the one place: the first to
	// be listed is then the last coordinator, and has not ended.
	locked, unlock, err := lockRun(resolved)
	if err != nil {
		return resolved, err
	}
	defer unlock()
	if !vacated(locked.state) {
		return locked, nil
	}
	if err = ledger.Append(locked.directory, ledger.Event{Kind: ledger.EventCoordinator, Session: session}); err != nil {
		return locked, err
	}
	return reread(locked)
}

// Plain, the message is shorter than the block; colour alone can push it past the budget, into the margin the move notice
// prepended to it needs.
func userMessage(text string, coloured bool) (string, bool) {
	if message := highlight.Message(text, coloured); !coloured || utf16Units(message) <= blockBudget {
		return message, coloured
	}
	return highlight.Message(text, false), false
}

// Plain stdout reaches only the model; a systemMessage reaches the user.
func writeHookOutput(stdout io.Writer, block string, shown string) error {
	if shown == "" {
		_, err := fmt.Fprint(stdout, block)
		return err
	}
	var output struct {
		HookSpecificOutput struct {
			AdditionalContext string `json:"additionalContext"`
			HookEventName     string `json:"hookEventName"`
		} `json:"hookSpecificOutput"`
		SystemMessage string `json:"systemMessage"`
	}
	output.HookSpecificOutput.AdditionalContext = block
	output.HookSpecificOutput.HookEventName = "SessionStart"
	output.SystemMessage = shown
	encoder := json.NewEncoder(stdout)
	encoder.SetEscapeHTML(false)
	return encoder.Encode(output)
}

func writeNotes(stdout io.Writer, owner string, project string, all []notes.Note, invalid int, sessions int, room int, now time.Time) (candidateLine string) {
	live, others := liveNotes(all, project)
	questions := slices.DeleteFunc(live, isPlanCandidate)
	candidates := planCandidates(all, inProject(project))
	header := fmt.Sprintf("Notes from ele for %s:\n", present(owner, project))
	if len(questions)+len(others)+len(candidates) == 0 {
		header = fmt.Sprintf("ele has no notes for %s.\n", present(owner, project))
	}
	if len(candidates) > 0 {
		candidateLine = fmt.Sprintf("%s, %d due, oldest %s; /ele:plan-audit groups them, ele context lists them.\n", plural(len(candidates), "plan candidate", "plan candidates"), len(dueCandidates(candidates, now)), candidates[0].earliest)
		header += candidateLine
	}
	reserve := trailerRoom + len(sessionHint)
	written, units := len(header), utf16Units(header)
	var shown []notes.Note
	for _, note := range questions {
		next := noteLine(note)
		if units+utf16Units(next) > room-reserve {
			break
		}
		written, units = written+len(next), units+utf16Units(next)
		shown = append(shown, note)
	}
	shownQuestions := len(shown)
	for _, note := range others {
		next := noteLine(note)
		if shownQuestions < len(questions) || written+len(next) > contextBudget-reserve || units+utf16Units(next) > room-reserve {
			break
		}
		written, units = written+len(next), units+utf16Units(next)
		shown = append(shown, note)
	}

	render := func(count int) string {
		var out strings.Builder
		out.WriteString(header)
		withSession := false
		for _, note := range shown[:count] {
			out.WriteString(noteLine(note))
			withSession = withSession || note.Session != ""
		}
		var closing []string
		if hidden := len(others) - max(count-shownQuestions, 0); hidden > 0 {
			closing = append(closing, plural(hidden, "older note", "older notes")+" not shown")
		}
		if hidden := len(questions) - min(count, shownQuestions); hidden > 0 {
			closing = append(closing, plural(hidden, "older question", "older questions")+" not shown, ele context lists them")
		}
		if invalid > 0 {
			closing = append(closing, plural(invalid, "invalid note", "invalid notes")+" skipped; ele sync names each")
		}
		if sessions > 0 {
			closing = append(closing, plural(sessions, "past session", "past sessions")+" indexed for "+project)
		}
		closing = append(closing, "search with /ele:recall")
		out.WriteString(strings.Join(closing, "; "))
		out.WriteString(".\n")
		if withSession {
			out.WriteString(sessionHint)
		}
		return out.String()
	}
	// The reserve is an estimate; a long project name can outgrow it.
	count := len(shown)
	text := render(count)
	for count > 0 && utf16Units(text) > room {
		count--
		text = render(count)
	}
	fmt.Fprint(stdout, text)
	return candidateLine
}

func writeSessionStart(ctx context.Context, stdout io.Writer, dataDirectory string, now time.Time, source string, session string) (string, bool, error) {
	written := &unitCounter{writer: stdout}
	stdout = written
	syncLog := filepath.Join(dataDirectory, "sync.log")
	stamp, err := os.ReadFile(filepath.Join(dataDirectory, "last-sync"))
	last, parseErr := time.Parse(time.RFC3339, strings.TrimSpace(string(stamp)))
	switch {
	case err != nil:
		fmt.Fprintf(stdout, "ele has no record of a successful sync; %s holds the background syncs' output, newest last.\n", syncLog)
	case parseErr != nil:
		fmt.Fprintf(stdout, "ele's sync stamp is malformed; %s holds the background syncs' output, newest last.\n", syncLog)
	case now.Sub(last) > staleAfter:
		fmt.Fprintf(stdout, "ele last synced %s; %s holds the background syncs' output, newest last.\n", last.Format(time.RFC3339), syncLog)
	}
	if skipped, skippedErr := readSyncSkipped(dataDirectory); skippedErr != nil {
		fmt.Fprintf(stdout, "ele: %v\n", skippedErr)
	} else if len(skipped) > 0 {
		fmt.Fprintf(stdout, "ele's sync skipped %s; ele status lists them.\n", plural(len(skipped), "entry", "entries"))
	}

	ownerMap, err := ownermap.Load(filepath.Join(dataDirectory, "owner-map.json"))
	if err != nil {
		return "", false, err
	}
	// As of 2026-10-15 Claude Code runs a hook in the session's working directory.
	directory, err := os.Getwd()
	if err != nil {
		return "", false, err
	}
	project, owner := index.NewProjects(ownerMap).Resolve(directory)
	settings, err := config.Load(configPath(dataDirectory))
	coloured, lonePending, remindersOn := true, false, true
	if err != nil {
		fmt.Fprintf(stdout, "ele: %v; every option reads as its default.\n", err)
	} else {
		if changed := offDefaults(settings, config.Scope{Owner: owner, Profile: noteProfile()}); len(changed) > 0 {
			fmt.Fprintf(stdout, "Config from ele, off its defaults: %s.\n", strings.Join(changed, ", "))
		}
		coloured = colourOn(settings, owner)
		if value, valueErr := settings.Value("lone_handoff_pending", config.Scope{Owner: owner}); valueErr == nil {
			lonePending = value.Value == true
		}
		if value, valueErr := settings.Value("reminders", config.Scope{Owner: owner}); valueErr == nil {
			remindersOn = value.Value == true
		}
	}
	all, invalid, err := notes.ReadFor(filepath.Join(dataDirectory, "notes"), owner)
	if err != nil {
		return "", false, err
	}
	switch {
	case owner == "" && len(all)+invalid == 0:
		fmt.Fprintf(stdout, "ele shows no notes here: no owner in owner-map.json covers %s. /ele:setup maps it; /ele:recall needs --owner <name> or --all.\n", directory)
		return "", false, nil
	case owner == "":
		fmt.Fprintf(stdout, "ele shows only everywhere notes here: no owner in owner-map.json covers %s. /ele:setup maps it; /ele:recall needs --owner <name> or --all.\n", directory)
	}
	// Built before the handoffs, which take the room the rest leaves.
	var later strings.Builder
	var laterShown []string
	left := blockBudget - written.units - notesFloor
	// - 1: the blank line after each section; plan and run subtract their own instruction.
	room := func(limit int, instruction string) int { return min(limit, left) - utf16Units(instruction) - 1 }
	add := func(section string, instruction string) {
		laterShown = append(laterShown, section)
		later.WriteString(section + instruction + "\n")
		left -= utf16Units(section + instruction + "\n")
	}
	// A plan is not used up when shown; compaction summarises the item being worked.
	if active := activePlans(all, project); len(active) > 0 && (source == "clear" || source == "compact" || source == "startup") {
		section, instruction := planSection(ctx, all, project, filepath.Join(dataDirectory, "notes"), source, room(planRoom, ""))
		add(section, instruction)
	}
	if source == "clear" || source == "compact" || source == "startup" {
		if section := specSection(room(specRoom, "")); section != "" {
			add(section, "")
		}
		// A run outlives its coordinator's /clear, and the ledger is the one record the next session can read.
		if run, told := runSection(dataDirectory, source, session, room(runRoom, "")); run != "" {
			add(run, told)
		}
	}
	allDue := dueReminders(all, project, now)
	// First, so older reminders cannot push the nudge past the room.
	reminders := slices.DeleteFunc(slices.Clone(allDue), func(note notes.Note) bool { return !isReviewNudge(note) })
	nudgeCounts := ""
	if len(reminders) > 0 {
		nudgeCounts = candidateCounts(dueCandidates(planCandidates(all, everyNote), now))
	}
	if remindersOn {
		reminders = append(reminders, slices.DeleteFunc(allDue, isReviewNudge)...)
	}
	if len(reminders) > 0 {
		instruction := "Tell the user each is due. Once the user says one is done or dropped, run ele reminder close <id>...; until then it shows at every startup, /clear and compaction.\n"
		if slices.ContainsFunc(reminders, func(note notes.Note) bool { return note.Every > 0 }) {
			instruction += "Closing one shown with an interval re-arms it for that interval; ele forget <id> drops it for good.\n"
		}
		add(reminderSection(reminders, nudgeCounts, room(reminderRoom, instruction)), instruction)
	}
	// Ungated by the reminders option: a candidate never seen is the failure.
	if due := dueCandidates(planCandidates(all, inProject(project)), now); len(due) > 0 {
		instruction := "Tell the user each is due. Each stays until promoted to a plan's inbox or a new plan, snoozed with ele reminder snooze <id> <date>, or dropped with a superseding decision giving why; /ele:plan-audit candidates walks them, and ele reminder close refuses one.\n"
		add(candidateSection(due, room(candidateRoom, instruction)), instruction)
	}
	var shown []string
	// A resumed or compacted session keeps its context; the handoff is for a fresh one.
	if pending := pendingHandoffs(all, project); len(pending) > 0 && (source == "clear" || source == "startup") {
		asked := len(pending) > 1 || lonePending
		const read = "Read any handoff not shown in full with ele handoff list before you ask.\n"
		ask := "Ask the user which handoff to pick up and whether to drop any. Run ele handoff close <id>... for each picked or dropped; the rest return at the next startup or /clear.\n"
		handoff, listed, cut := handoffSection(dataDirectory, pending, now, asked, left-utf16Units(read+ask)-1)
		instruction := ""
		switch {
		case cut:
			instruction = read + ask
		case listed:
			instruction = ask
		}
		shown = append(shown, handoff)
		fmt.Fprint(stdout, handoff+instruction+"\n")
	}
	shown = append(shown, laterShown...)
	fmt.Fprint(stdout, later.String())
	// The count is decoration; a busy or broken index must not cost the session its notes.
	var sessions int
	if owner != "" {
		if sessions, err = sessionCount(ctx, dataDirectory, owner, project); err != nil {
			fmt.Fprintf(stdout, "ele could not count past sessions: %v\n", err)
		}
	}
	if candidateLine := writeNotes(stdout, owner, project, all, invalid, sessions, blockBudget-written.units, now); candidateLine != "" {
		shown = append(shown, "Notes from ele:\n"+candidateLine)
	}
	message, coloured := userMessage(strings.TrimSuffix(strings.Join(shown, sectionBreak), "\n"), coloured)
	return message, coloured, nil
}

type unitCounter struct {
	units  int
	writer io.Writer
}

func (counter *unitCounter) Write(p []byte) (int, error) {
	counter.units += utf16Units(string(p))
	return counter.writer.Write(p)
}

func utf16Units(text string) int {
	units := 0
	for _, character := range text {
		units += utf16.RuneLen(character)
	}
	return units
}
