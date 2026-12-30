package main

import (
	"bytes"
	"cmp"
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/nicolaspearson/claude-ephant/internal/checkpoint"
	"github.com/nicolaspearson/claude-ephant/internal/plan"
	"github.com/nicolaspearson/claude-ephant/internal/redact"
	ledger "github.com/nicolaspearson/claude-ephant/internal/run"
	"github.com/nicolaspearson/claude-ephant/internal/transcript"
)

const (
	// The opening of a tab's commit question and of the option that says yes, as the checkpoint's run-tab steps word them.
	commitAnswer   = "Commit"
	commitQuestion = "Commit "
)

var controlPath = regexp.MustCompile(`(?i)(^|/)(\.(claude|claude-plugin|github|husky)(/|$)|(\.gitlab/ci/.*\.yml|\.gitlab-ci\.yml|\.mcp\.json|\.pre-commit-config\.yaml|AGENTS\.md|CLAUDE(\.local)?\.md|(GNU)?Makefile|Taskfile(\.[^/]+)?\.ya?ml)$)`)

var conventionalSubject = regexp.MustCompile(`^(build|chore|ci|docs|feat|fix|perf|refactor|revert|style|test)(\([a-z0-9._/-]+\))?!?: \S.*$`)

func askedCommit(state ledger.State, tab ledger.Tab, since time.Time) bool {
	asked := commitQuestionOf(state, tab)
	return asked != nil && !asked.At.Before(since)
}

func commitQuestionOf(state ledger.State, tab ledger.Tab) *ledger.Question {
	var asked *ledger.Question
	for at, question := range state.Questions {
		if question.Tab == tab.ID && strings.HasPrefix(question.Text, commitQuestion+tab.Item) {
			asked = &state.Questions[at]
		}
	}
	return asked
}

// commitRun is the one git write a run makes: a tab's commit of its item. Each refusal but git's own comes before any
// git write, in the order the user would settle them.
func commitRun(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("run commit", stderr)
	subject := flags.String("message", "", "the commit's one-line conventional subject")
	arguments, err := parseInterspersed(flags, args)
	if err != nil || *subject == "" || len(arguments) == 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	resolved, tab, err := tabRun("commit")
	if err != nil {
		return failRun(stderr, err)
	}
	// The ledger is the coordinator's only word of a refusal.
	refuse := func(format string, values ...any) int {
		refusal := fmt.Errorf("run commit: "+format, values...)
		code := failRun(stderr, refusal)
		if unrecorded := ledger.Append(resolved.directory, ledger.Event{Kind: ledger.EventCommitRefused, Tab: tab.ID, Text: oneLine(refusal.Error())}); unrecorded != nil {
			failRun(stderr, unrecorded)
		}
		return code
	}
	switch {
	case !tab.Writes:
		return refuse("a read-only tab commits nothing")
	case !runCommitsOn():
		return refuse("is off; the user turns it on outside a session: ele config set run_commits true")
	case !conventionalSubject.MatchString(*subject):
		return refuse("%q is no conventional commit subject, such as feat(checkout): add the endpoint", *subject)
	}
	paths := make([]string, len(arguments))
	for at, argument := range arguments {
		// The directory is resolved and the name kept, so a symlink is committed as itself.
		directory, pathErr := planPath(tab.Checkout, filepath.Dir(argument))
		if pathErr != nil {
			return refuse("%s is outside the tab's checkout, %s", argument, tab.Checkout)
		}
		paths[at] = path.Join(directory, filepath.Base(argument))
		// git would take a directory as every path under it, which no record was checked for.
		if info, statErr := os.Lstat(filepath.Join(tab.Checkout, filepath.FromSlash(paths[at]))); statErr == nil && info.IsDir() {
			return refuse("%s is a directory; name each path of the change", argument)
		}
	}
	now, err := checkpoint.WriteState(ctx, tab.Checkout)
	if err != nil {
		return refuse("%v", err)
	}
	if now.Capped > 0 {
		return refuse("the checkout holds %d dirty files, past the checkpoint's cap of %d, so its record covers none of them; bring the checkout to %d dirty files or fewer, then run the checkpoint over the change and commit", len(now.Paths)+now.Capped, checkpoint.PathCap, checkpoint.PathCap)
	}
	uncovered := slices.DeleteFunc(slices.Clone(paths), func(named string) bool { return checkpoint.Covered(ctx, tab.Checkout, now, []string{named}) })
	if len(uncovered) > 0 {
		return refuse("the checkpoint's record does not cover %s as it stands; run the checkpoint over the change, then commit", strings.Join(uncovered, ", "))
	}
	refusal, shortOfDone, boundary := tickRefusal(ctx, tab, paths, slices.Contains(resolved.state.Waits[tab.Plan], tab.Item))
	if refusal != "" {
		return refuse("%s", refusal)
	}
	if tab.Report == nil {
		return refuse("%s has not reported; run ele run report first", tab.Item)
	}
	since, after := tab.Report.At, "its report"
	for _, commit := range tab.Commits {
		if commit.By == ledger.ByRun && commit.At.After(since) {
			since, after = commit.At, "its last commit"
		}
	}
	switch {
	case saidCommit(resolved.state, tab, since):
	case resolved.state.Mode != ledger.ModeAutoPilot:
		return refuse("auto-pilot is off, and no picker answer in a coordinator's transcript says Commit to %s since %s", tab.Item, after)
	case slices.ContainsFunc(paths, controlPath.MatchString):
		controls := slices.DeleteFunc(slices.Clone(paths), func(named string) bool { return !controlPath.MatchString(named) })
		return refuse("the change names an agent's or CI's own configuration, %s, which auto-pilot commits only on the user's yes, and no picker answer in a coordinator's transcript says Commit to %s since %s", strings.Join(controls, ", "), tab.Item, after)
	// With no control path named, a tab under auto-pilot asks only where its work rests on the user: evidence, a ruling or
	// a reword to accept.
	case askedCommit(resolved.state, tab, since):
		return refuse("%s asked its commit question, so its commit needs the user's yes, auto-pilot or not, and no picker answer in a coordinator's transcript says Commit to %s since %s", tab.Item, tab.Item, after)
	}
	if err = ledger.Append(resolved.directory, ledger.Event{Boundary: boundary, Kind: ledger.EventCommitPending, Short: shortOfDone, Subject: *subject, Tab: tab.ID}); err != nil {
		return refuse("%v", err)
	}
	sha, err := ledger.CommitPaths(ctx, tab.Checkout, *subject, paths)
	if err != nil {
		return refuse("%v", err)
	}
	// A zero time is stamped by Append, still after the tab's report.
	at, _, err := ledger.CommitInfo(ctx, tab.Checkout, sha)
	if err != nil {
		failRun(stderr, fmt.Errorf("run commit: git could not read the commit's time, so it is recorded at the time of this call: %w", err))
	}
	if err = ledger.Append(resolved.directory, ledger.Event{At: at, Boundary: boundary, By: ledger.ByRun, Checkout: tab.Checkout, Commit: sha, Kind: ledger.EventCommit, Short: shortOfDone, Subject: *subject, Tab: tab.ID}); err != nil {
		return failRun(stderr, fmt.Errorf("run commit: committed %s but could not record it; the run's next record of commits takes it as the tab's own, so do not commit it again: %w", short(sha), err))
	}
	fmt.Fprint(stdout, redact.Redact(fmt.Sprintf("Committed %s %s.\n", short(sha), *subject)))
	return 0
}

func flips(before plan.Plan, now plan.Plan) []string {
	was := map[string]bool{}
	for _, item := range before.Actions {
		was[cmp.Or(item.Name, item.Title)] = item.Done
	}
	var flipped []string
	for _, item := range now.Actions {
		name := cmp.Or(item.Name, item.Title)
		switch {
		case item.Done && !was[name]:
			flipped = append(flipped, name)
		case !item.Done && was[name]:
			flipped = append(flipped, name+" (unticked)")
		}
	}
	return flipped
}

// runCommitsOn reads the option where the tab runs, and reads a config that cannot be read as off.
func runCommitsOn() bool {
	scope, err := resolveConfigScope("", "", true)
	if err != nil {
		return false
	}
	value, err := loadConfig(scope.dataDirectory, io.Discard).Value("run_commits", scope.Scope)
	return err == nil && value.Value == true
}

// saidCommit is whether a picker of one of the run's coordinators holds the user's yes to the tab's commit: to a
// question naming the tab's last commit question by its id, [<qid>, and the item, an answer that is one of that
// question's own options starting Commit, with or without its recommended mark, written at or after since. An
// answer in the user's own words that starts Commit is no yes. The ledger's own answer is not read: one marked the
// user's is only the session's word. Best-effort: a transcript line is unsigned, so this stops a session that is
// mistaken, not one that forges.
func saidCommit(state ledger.State, tab ledger.Tab, since time.Time) bool {
	asked := commitQuestionOf(state, tab)
	if asked == nil {
		return false
	}
	for _, file := range coordinatorTranscripts(state) {
		content, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		for _, answer := range transcript.PickerAnswers(content) {
			named := strings.Contains(answer.Question, "["+asked.ID+" ") || strings.Contains(answer.Question, "["+asked.ID+"]")
			picked := slices.ContainsFunc(asked.Options, func(option ledger.Option) bool {
				return strings.HasPrefix(option.Label, commitAnswer) && unmarked(option.Label) == unmarked(answer.Answer)
			})
			if named && strings.Contains(answer.Question, tab.Item) && picked && !answer.At.Before(since) {
				return true
			}
		}
	}
	return false
}

// tickRefusal is why the plan file does not allow the commit, empty where it does. shortOfDone: the commit ticks
// nothing and the item is not ticked as last committed. boundary: the commit ticks the item, which another plan waits
// on, or its batch's last open action: its group's, or, in a plan with no group, the last open action other than the closing one.
func tickRefusal(ctx context.Context, tab ledger.Tab, paths []string, waited bool) (refusal string, shortOfDone bool, boundary bool) {
	if tab.Path == "" {
		return fmt.Sprintf("tab %s names no plan file", tab.ID), false, false
	}
	committed, err := plan.Committed(ctx, tab.Checkout, tab.Path)
	if err != nil {
		return err.Error(), false, false
	}
	before, err := plan.Parse(committed)
	if err != nil {
		return fmt.Sprintf("%s as last committed: %v", tab.Path, err), false, false
	}
	// ele run align names a one-off tab's item align-<n>; a plan's own item of such a name is an item.
	oneOff := strings.HasPrefix(tab.Item, alignOneOff) && !slices.ContainsFunc(before.Actions, func(item plan.Item) bool { return item.Name == tab.Item })
	done := slices.ContainsFunc(before.Actions, func(item plan.Item) bool { return cmp.Or(item.Name, item.Title) == tab.Item && item.Done })
	untickedAllowed := !oneOff && (done || tab.Report != nil && tab.Report.Short)
	content := committed
	if slices.Contains(paths, tab.Path) {
		if content, err = os.ReadFile(filepath.Join(tab.Checkout, filepath.FromSlash(tab.Path))); err != nil {
			return err.Error(), false, false
		}
	} else if !untickedAllowed {
		return fmt.Sprintf("the plan file %s is not among the paths; the tick rides in the item's commit", tab.Path), false, false
	}
	now, err := plan.Parse(content)
	if err != nil {
		return fmt.Sprintf("%s: %v", tab.Path, err), false, false
	}
	flipped := flips(before, now)
	ticks := "ticks " + strings.Join(flipped, ", ")
	if len(flipped) == 0 {
		ticks = "ticks nothing"
	}
	switch {
	case oneOff && len(flipped) > 0:
		return fmt.Sprintf("%s %s, and %s is in no plan: its commit changes the plan and ticks no box", tab.Path, ticks, tab.Item), false, false
	case oneOff && bytes.Equal(committed, content):
		return fmt.Sprintf("%s is as last committed, and %s's commit is its change to the plan", tab.Path, tab.Item), false, false
	case untickedAllowed && len(flipped) == 0:
		return "", !done, false
	case !oneOff && (len(flipped) != 1 || flipped[0] != tab.Item):
		return fmt.Sprintf("%s %s; the commit ticks %s and flips no other box", tab.Path, ticks, tab.Item), false, false
	case oneOff:
		return "", false, false
	}
	item := now.Actions[slices.IndexFunc(now.Actions, func(item plan.Item) bool { return cmp.Or(item.Name, item.Title) == tab.Item })]
	_, ends := now.GroupItems(item.Group)
	return "", false, waited || ends
}
