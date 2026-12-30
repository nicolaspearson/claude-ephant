package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/nicolaspearson/claude-ephant/internal/harness"
	"github.com/nicolaspearson/claude-ephant/internal/plan"
	"github.com/nicolaspearson/claude-ephant/internal/profile"
	"github.com/nicolaspearson/claude-ephant/internal/redact"
	ledger "github.com/nicolaspearson/claude-ephant/internal/run"
	"github.com/nicolaspearson/claude-ephant/internal/spec"
	"github.com/nicolaspearson/claude-ephant/internal/transcript"
)

const (
	autoPilotOn = "auto-pilot on"
	// gitRuleWording is shown to the user on a grant: ele reads no Git rule, so the exception is theirs to write.
	gitRuleWording    = `For your own Git rule, if you want run tabs to commit: "Exception: in an ele run tab, where ELE_RUN is set, you may commit with ele run commit and nothing else. It refuses unless the change's checkpoint covers it, the message is a conventional commit, the plan ticks exactly the tab's item, or nothing where the item stops short or is already ticked, or the tab is an align-<n> one editing the plan, and I said yes in the coordinator or auto-pilot is on. Every other git write stays mine."`
	superAgentCommand = "/ele:super-agent"
)

var errNoGrant = errors.New("auto-pilot is switched on only by the user's own prompt in the coordinator, " + superAgentCommand + " <spec> auto or " + autoPilotOn)

func autoPilotMay(state ledger.State, asked ledger.Question, answer string, cite string) error {
	labels := make([]string, len(asked.Options))
	plain := make([]string, len(asked.Options))
	for at, option := range asked.Options {
		labels[at] = option.Label
		plain[at] = unmarked(option.Label)
	}
	slices.Sort(plain)
	switch {
	case strings.HasPrefix(asked.Text, commitQuestion):
		return fmt.Errorf("%s is a commit question; auto-pilot answers none, since only the user's own yes lets the tab commit", asked.ID)
	case slices.Equal(plain, []string{"Hold", "Retry"}):
		return fmt.Errorf("%s asks whether a refused ele run commit is settled; auto-pilot answers none, since only the user knows", asked.ID)
	case asked.MultiSelect:
		return fmt.Errorf("%s lets the user pick several options; auto-pilot answers no such question", asked.ID)
	case cite == "" && asked.Recommended == "":
		return fmt.Errorf("%s has no recommended option; auto-pilot answers it only with --cite naming the requirement or decision that settles it", asked.ID)
	case cite == "" && answer != asked.Recommended:
		return fmt.Errorf("%s is not %s's recommended option, %s; auto-pilot answers with that, or with --cite naming the requirement or decision that settles another", answer, asked.ID, asked.Recommended)
	case cite != "" && answer != asked.Recommended && !slices.Contains(labels, answer):
		return fmt.Errorf("%s is no option of %s; auto-pilot answers with one of: %s", answer, asked.ID, strings.Join(labels, ", "))
	}
	if cite != "" {
		parsed, err := readSpec(state.Root, state.Spec)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(parsed.Requirements, func(requirement spec.Requirement) bool { return requirement.ID == cite }) &&
			!slices.ContainsFunc(parsed.Decisions, func(decision spec.Decision) bool { return decision.ID == cite }) {
			return fmt.Errorf("%s is no requirement or decision of %s", cite, state.Spec)
		}
	}
	if hash := fileHash(state.Root, state.Spec); hash == "" || hash != state.ModeHash {
		return fmt.Errorf("%s changed since auto-pilot was granted; the user grants it again", state.Spec)
	}
	return nil
}

func confirmRun(_ context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("run confirm", stderr)
	id := flags.String("run", "", "the run the answers are in, instead of this checkout's one live run")
	arguments, err := parseInterspersed(flags, args)
	if err != nil || len(arguments) == 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	resolved, err := coordinatorRun("confirm", *id)
	if err != nil {
		return failRun(stderr, err)
	}
	// Held from reading which answers are provisional to the last confirm, so none is settled twice.
	resolved, unlock, err := lockRun(resolved)
	if err != nil {
		return failRun(stderr, err)
	}
	defer unlock()
	var ids []string
	for _, question := range arguments {
		if _, err = provisional(resolved, question); err != nil {
			return failRun(stderr, err)
		}
		if !slices.Contains(ids, question) {
			ids = append(ids, question)
		}
	}
	for _, question := range ids {
		if err = ledger.Append(resolved.directory, ledger.Event{ID: question, Kind: ledger.EventConfirm}); err != nil {
			return failRun(stderr, err)
		}
	}
	fmt.Fprintf(stdout, "Confirmed %s.\n", strings.Join(ids, ", "))
	return 0
}

// coordinatorTranscripts are the transcripts of every session the run lists as a coordinator, the ones before a
// /clear included: the user's yes to a commit can sit in any of them.
func coordinatorTranscripts(state ledger.State) []string {
	var paths []string
	for _, coordinator := range state.Coordinators {
		paths = append(paths, sessionTranscripts(coordinator.Session)...)
	}
	return paths
}

func digestRun(_ context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("run digest", stderr)
	id := flags.String("run", "", "the run whose answers to list, instead of this checkout's one live run")
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	resolved, err := coordinatorRun("digest", *id)
	if err != nil {
		return failRun(stderr, err)
	}
	awaiting := resolved.state.Provisional()
	if len(awaiting) == 0 {
		fmt.Fprintln(stdout, "No auto-pilot answer awaits the user.")
		return 0
	}
	var out strings.Builder
	fmt.Fprintln(&out, "Auto-pilot answers awaiting the user:")
	for _, question := range awaiting {
		settled := "recommended"
		if question.Cite != "" {
			settled = "cites " + question.Cite
		}
		item := ""
		if tab := resolved.state.Tab(question.Tab); tab != nil {
			item = " " + tab.Item
		}
		fmt.Fprintf(&out, "- %s %s%s: \"%s\" answered %s (%s)\n", question.ID, question.Tab, item, oneLine(question.Text), question.Answer, settled)
	}
	fmt.Fprint(stdout, redact.Redact(out.String()))
	return 0
}

// granted is whether the calling session is a coordinator of the run whose latest prompt, of any origin, is one the
// user typed to switch auto-pilot on. A turn a relay or a background task's wake started grants nothing, whatever
// was typed before it: the grant holds for the turn the user's prompt started. Best-effort: a prompt sent with rex
// send reads as typed.
func granted(state ledger.State) bool {
	session := harness.SessionID(os.Getenv)
	if !state.Coordinates(session) {
		return false
	}
	var content []byte
	var newest fs.FileInfo
	for _, path := range sessionTranscripts(session) {
		info, err := os.Stat(path)
		if err != nil || newest != nil && !info.ModTime().After(newest.ModTime()) {
			continue
		}
		if read, readErr := os.ReadFile(path); readErr == nil {
			content, newest = read, info
		}
	}
	prompts := transcript.Prompts(content)
	if len(prompts) == 0 || !prompts[len(prompts)-1].Typed {
		return false
	}
	typed := prompts[len(prompts)-1].Text
	if typed == autoPilotOn {
		return true
	}
	words := strings.Fields(typed)
	if len(words) != 3 || words[0] != superAgentCommand || words[2] != "auto" {
		return false
	}
	named, err := planPath(state.Root, words[1])
	return err == nil && named == state.Spec
}

func modeRun(_ context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("run mode", stderr)
	if err := flags.Parse(args); err != nil || flags.NArg() != 2 || flags.Arg(1) != ledger.ModeAutoPilot && flags.Arg(1) != ledger.ModeManual {
		return rejectCall(flags, err, stdout, stderr)
	}
	resolved, err := coordinatorRun("mode", flags.Arg(0))
	if err != nil {
		return failRun(stderr, err)
	}
	event := ledger.Event{By: caller(), Kind: ledger.EventMode, Mode: flags.Arg(1)}
	if event.Mode == ledger.ModeAutoPilot {
		if !granted(resolved.state) {
			return failRun(stderr, errNoGrant)
		}
		// The grant is of the spec as it stands: ele run answer --by auto-pilot refuses once the file differs.
		if event.Hash = fileHash(resolved.state.Root, resolved.state.Spec); event.Hash == "" {
			return failRun(stderr, fmt.Errorf("%s cannot be read, and auto-pilot is granted against the spec as it stands", resolved.state.Spec))
		}
	}
	if err = ledger.Append(resolved.directory, event); err != nil {
		return failRun(stderr, err)
	}
	fmt.Fprintf(stdout, "Run %s is on %s.\n", resolved.id, event.Mode)
	if event.Mode == ledger.ModeAutoPilot {
		fmt.Fprintln(stdout, gitRuleWording)
	}
	return 0
}

func overturnRun(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("run overturn", stderr)
	id := flags.String("run", "", "the run the answer is in, instead of this checkout's one live run")
	arguments, err := parseInterspersed(flags, args)
	text := oneLine(strings.Join(arguments[min(1, len(arguments)):], " "))
	if err != nil || text == "" {
		return rejectCall(flags, err, stdout, stderr)
	}
	resolved, err := coordinatorRun("overturn", *id)
	if err != nil {
		return failRun(stderr, err)
	}
	// A commit made since the last status or wait is not in the ledger yet, and the line names what was built on the answer.
	_ = ledger.RecordCommits(ctx, resolved.directory, resolved.state)
	// Held from reading the answer as provisional to its overturn event, so the plan gets one line for it.
	resolved, unlock, err := lockRun(resolved)
	if err != nil {
		return failRun(stderr, err)
	}
	defer unlock()
	question, err := provisional(resolved, arguments[0])
	if err != nil {
		return failRun(stderr, err)
	}
	tab := resolved.state.Tab(question.Tab)
	if tab == nil || tab.Checkout == "" || tab.Path == "" {
		return failRun(stderr, fmt.Errorf("tab %s, which asked %s, names no plan file to write the inbox line in", question.Tab, question.ID))
	}
	// Commit time is whole seconds, and record order is not commit order: a commit found late is recorded after later ones.
	built, earliest := "no commit yet", time.Time{}
	for _, commit := range tab.Commits {
		if !commit.At.Before(question.Answered.Truncate(time.Second)) && (earliest.IsZero() || commit.At.Before(earliest)) {
			built, earliest = short(commit.SHA), commit.At
		}
	}
	entry := fmt.Sprintf("- %s, from run %s's auto-pilot: \"%s\" was answered %s for %s and the user overturned it: %s; built on it: %s",
		ledger.Clock().Format("2006-01-02"), resolved.id, oneLine(question.Text), question.Answer, tab.Item, text, built)
	path := filepath.Join(tab.Checkout, filepath.FromSlash(tab.Path))
	info, err := os.Stat(path)
	if err != nil {
		return failRun(stderr, err)
	}
	content, err := os.ReadFile(path)
	if err != nil {
		return failRun(stderr, err)
	}
	// The line goes in before the event: an event with no line would settle the answer and leave the plan unaware of it.
	if err = os.WriteFile(path, plan.Inboxed(content, entry), info.Mode().Perm()); err != nil {
		return failRun(stderr, err)
	}
	if err = ledger.Append(resolved.directory, ledger.Event{ID: question.ID, Kind: ledger.EventOverturn, Text: text}); err != nil {
		return failRun(stderr, err)
	}
	fmt.Fprint(stdout, redact.Redact(fmt.Sprintf("Overturned %s; %s in %s has the inbox line.\n", question.ID, tab.Path, tab.Checkout)))
	return 0
}

func provisional(resolved resolvedRun, id string) (ledger.Question, error) {
	at := slices.IndexFunc(resolved.state.Questions, func(question ledger.Question) bool { return question.ID == id })
	switch {
	case at < 0:
		return ledger.Question{}, fmt.Errorf("run %s has no question %s", resolved.id, id)
	case !resolved.state.Questions[at].Provisional():
		return ledger.Question{}, fmt.Errorf("%s is no auto-pilot answer awaiting the user", id)
	}
	return resolved.state.Questions[at], nil
}

// sessionTranscripts are the files holding the session's transcript, under every Claude Code profile ele finds. A
// session id that is no file name has none.
func sessionTranscripts(session string) []string {
	home, err := os.UserHomeDir()
	if err != nil || session == "" || session != filepath.Base(session) {
		return nil
	}
	roots, _, err := profile.Discover(home, os.Getenv)
	if err != nil {
		return nil
	}
	var paths []string
	for _, root := range roots {
		if root.Harness != harness.Claude {
			continue
		}
		projects, readErr := os.ReadDir(root.Transcripts)
		if readErr != nil {
			continue
		}
		for _, project := range projects {
			path := filepath.Join(root.Transcripts, project.Name(), session+".jsonl")
			if info, statErr := os.Stat(path); statErr == nil && info.Mode().IsRegular() {
				paths = append(paths, path)
			}
		}
	}
	return paths
}
