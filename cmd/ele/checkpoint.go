package main

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/nicolaspearson/claude-ephant/internal/checkpoint"
	"github.com/nicolaspearson/claude-ephant/internal/datadir"
	"github.com/nicolaspearson/claude-ephant/internal/dto"
	"github.com/nicolaspearson/claude-ephant/internal/index"
	"github.com/nicolaspearson/claude-ephant/internal/ownermap"
	"github.com/nicolaspearson/claude-ephant/internal/redact"
)

type hookInput struct {
	LastAssistantMessage string          `json:"last_assistant_message"`
	Reason               string          `json:"reason"`
	SessionID            string          `json:"session_id"`
	StopHookActive       json.RawMessage `json:"stop_hook_active"`
	TranscriptPath       string          `json:"transcript_path"`
}

func checkpointCommand(ctx context.Context, args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) int {
	subcommands := map[string]func(ctx context.Context, args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) int{
		"base":        checkpointBase,
		"check":       checkpointCheck,
		"ci":          checkpointCI,
		"cleared":     checkpointCleared,
		"close":       checkpointClose,
		"commits":     checkpointCommits,
		"conventions": checkpointConventions,
		"density":     checkpointDensity,
		"end":         checkpointEnd,
		"freeze":      checkpointFreeze,
		"gate":        checkpointGate,
		"gate-run":    checkpointGateRun,
		"hash":        checkpointHash,
		"log":         checkpointLog,
		"optout":      checkpointOptout,
		"record":      checkpointRecord,
		"regate":      checkpointRegate,
		"scope":       checkpointScope,
		"snapshot":    checkpointSnapshot,
		"stats":       checkpointStats,
	}
	if len(args) == 0 || subcommands[args[0]] == nil {
		return misuse("checkpoint", args, stdout, stderr)
	}
	return subcommands[args[0]](ctx, args[1:], stdin, stdout, stderr)
}

func checkpointBase(ctx context.Context, args []string, _ io.Reader, stdout io.Writer, stderr io.Writer) int {
	return withCheckpointRoot(ctx, "checkpoint base", args, stdout, stderr, func(root string) int {
		base, err := checkpoint.Base(ctx, root)
		if err != nil {
			fmt.Fprintf(stderr, "ele: %v\n", err)
			return 1
		}
		fmt.Fprintln(stdout, base)
		return 0
	})
}

func checkpointCheck(ctx context.Context, args []string, _ io.Reader, stdout io.Writer, stderr io.Writer) int {
	return withCheckpointRoot(ctx, "checkpoint check", args, stdout, stderr, func(root string) int {
		if !checkpointCoverage(ctx, root, stdout) {
			return 1
		}
		return 0
	})
}

func checkpointCI(ctx context.Context, args []string, _ io.Reader, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("checkpoint ci", stderr)
	refresh := flags.Bool("refresh", false, "report the manifest as due to re-derive whatever its hashes say")
	store := flags.String("store", "", "store the check list, and the CI and task files the session read, from this JSON `file`")
	positional, err := parseInterspersed(flags, args)
	if err != nil || len(positional) > 1 {
		return rejectCall(flags, err, stdout, stderr)
	}
	root, ok := checkpointRoot(ctx, positional, stderr)
	if !ok {
		return 2
	}
	if *store != "" {
		input, openErr := os.Open(*store)
		if openErr != nil {
			fmt.Fprintf(stderr, "ele: %v\n", openErr)
			return 2
		}
		defer input.Close()
		manifest, storeErr := checkpoint.StoreManifest(ctx, root, input, time.Now())
		if storeErr != nil {
			fmt.Fprintf(stderr, "ele: %v\n", storeErr)
			return 2
		}
		fmt.Fprintf(stdout, "stored: %s\n", root)
		manifest.Describe(stdout)
		return 0
	}
	manifest, moved, err := checkpoint.LoadManifest(ctx, root)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		fmt.Fprintf(stdout, "re-derive: %s has no CI manifest; read its CI config, then ele checkpoint ci --store <file>\n", root)
		return 1
	case err != nil:
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	case *refresh:
		fmt.Fprintf(stdout, "re-derive: --refresh given for %s; read its CI config, then ele checkpoint ci --store <file>\n", root)
		return 1
	case len(moved) > 0:
		fmt.Fprintf(stdout, "re-derive: %s moved since the manifest was stored; read its CI config, then ele checkpoint ci --store <file>\n", strings.Join(moved, ", "))
		return 1
	case !manifest.HookCurrent() && ownerEditChecks(root):
		fmt.Fprintf(stdout, "re-derive: %s's owner has edit_checks set and the manifest was not derived with the edit hook's forms; read its CI config, then ele checkpoint ci --store <file>\n", root)
		return 1
	}
	manifest.Describe(stdout)
	return 0
}

func checkpointCleared(_ context.Context, args []string, _ io.Reader, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("checkpoint cleared", stderr)
	project := flags.String("project", "", "only lines whose project is `name`, the main repository's folder name, as a session's project is named")
	since := flags.String("since", "", "only lines from this local day (YYYY-MM-DD) or this many days back (7d); by default 30 days back from --until, or from today")
	until := flags.String("until", "", "only lines before this local day (YYYY-MM-DD) or this many days back (7d)")
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	from, to, err := checkpointRange(*since, *until)
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 2
	}
	path, err := datadir.LogPath(datadir.GateClearedLog)
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	query := checkpoint.ClearedQuery{
		Project:     projectResolver(),
		ProjectOnly: *project,
		Since:       from,
		Until:       to,
	}
	if err = checkpoint.WriteCleared(stdout, path, query); err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	return 0
}

func checkpointClose(ctx context.Context, args []string, _ io.Reader, stdout io.Writer, stderr io.Writer) int {
	return withCheckpointRoot(ctx, "checkpoint close", args, stdout, stderr, func(root string) int {
		run, err := checkpoint.RunFile(ctx, root, checkpoint.Session())
		if err != nil {
			fmt.Fprintf(stderr, "ele: %v\n", err)
			return 1
		}
		_, markerErr := os.Stat(run + ".open")
		if err := checkpoint.Close(ctx, root, checkpoint.Session()); err != nil {
			fmt.Fprintf(stderr, "ele: %v\n", err)
			return 1
		}
		if markerErr != nil {
			fmt.Fprintf(stdout, "closed: %s, no run was open\n", root)
			return 0
		}
		fmt.Fprintf(stdout, "closed: %s\n", root)
		return 0
	})
}

func checkpointCommits(ctx context.Context, args []string, _ io.Reader, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("checkpoint commits", stderr)
	var splitFlags repeatedFlag
	flags.Var(&splitFlags, "split", "a `glob=subject` commit of the paths the glob takes, * crossing /; repeatable")
	subject := flags.String("subject", "", "the `subject` of the commit taking every path no --split takes")
	positional, err := parseInterspersed(flags, args)
	if err != nil || len(positional) != 1 || *subject == "" {
		if err == nil {
			fmt.Fprintln(stderr, "ele: checkpoint commits needs a root and --subject")
		}
		return rejectCall(flags, err, stdout, stderr)
	}
	var splits []checkpoint.Split
	for _, value := range splitFlags {
		glob, splitSubject, ok := strings.Cut(value, "=")
		if !ok || glob == "" || splitSubject == "" {
			fmt.Fprintf(stderr, "ele: --split %s is not glob=subject\n", value)
			return rejectCall(flags, nil, stdout, stderr)
		}
		splits = append(splits, checkpoint.Split{Glob: glob, Subject: splitSubject})
	}
	root, ok := checkpointRoot(ctx, positional, stderr)
	if !ok {
		return 2
	}
	// Not ELE_RUN alone: it outlives an ended run or a cleared tab, where ele run commit refuses.
	if _, _, notATab := tabRun("commit"); notATab == nil {
		fmt.Fprintln(stderr, "ele: a run tab commits through ele run commit, so no command is printed")
		return 0
	}
	commits, err := checkpoint.Commits(ctx, root, checkpoint.Session(), *subject, splits)
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	checkpoint.WriteCommits(stdout, root, commits)
	return 0
}

func checkpointConventions(ctx context.Context, args []string, _ io.Reader, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("checkpoint conventions", stderr)
	if len(args) > 0 && isHelpFlag(args[0]) {
		return rejectCall(flags, flag.ErrHelp, stdout, stderr)
	}
	if len(args) < 3 || args[1] != "--" {
		fmt.Fprintln(stderr, "ele: checkpoint conventions needs a root, then -- and a path")
		return rejectCall(flags, nil, stdout, stderr)
	}
	return withCheckpointRoot(ctx, "checkpoint conventions", args[:1], stdout, stderr, func(root string) int {
		global, err := globalInstructions()
		if err != nil {
			fmt.Fprintf(stderr, "ele: %v\n", err)
			return 1
		}
		files, err := checkpoint.Conventions(root, global, args[2:])
		if err != nil {
			fmt.Fprintf(stderr, "ele: %v\n", err)
			return 2
		}
		for _, file := range files {
			fmt.Fprintln(stdout, file)
		}
		return 0
	})
}

func checkpointCoverage(ctx context.Context, root string, stdout io.Writer) bool {
	if !checkpoint.Reviewed(ctx, root) {
		if _, capped := checkpoint.DirtyPaths(ctx, root); capped > 0 {
			fmt.Fprintf(stdout, "not covered: %s has changed paths past the fingerprint's cap: %d\n", root, capped)
			return false
		}
		fmt.Fprintf(stdout, "not covered: %s has changed since a checkpoint, or none ran\n", root)
		return false
	}
	fmt.Fprintf(stdout, "covered: every changed path in %s is what a checkpoint reviewed\n", root)
	return true
}

func checkpointDensity(ctx context.Context, args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("checkpoint density", stderr)
	ref := flags.String("ref", "HEAD", "measure the diff against this `ref`")
	positional, err := parseInterspersed(flags, args)
	if err != nil || len(positional) > 1 {
		return rejectCall(flags, err, stdout, stderr)
	}
	root, ok := checkpointRoot(ctx, positional, stderr)
	if !ok {
		return 2
	}
	if err := checkpoint.Density(ctx, stdout, root, *ref); err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	return 0
}

// checkpointEnd is the SessionEnd hook. After /clear or /resume the process carries on under another id, so the ending
// id's files are still a live session's; the sweep takes that list.
func checkpointEnd(_ context.Context, args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("checkpoint end", stderr)
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	if isTerminal(stdin) {
		fmt.Fprintln(stderr, "ele: checkpoint end reads a SessionEnd hook's JSON on stdin")
		return 1
	}
	var input hookInput
	readHookInput(stdin, &input)
	if input.Reason == "clear" || input.Reason == "resume" {
		return 0
	}
	checkpoint.ForgetEdited(input.SessionID)
	return 0
}

// checkpointFreeze parses by hand: --base and --start come after the two positionals and before --, which the flag package cannot express.
func checkpointFreeze(ctx context.Context, args []string, _ io.Reader, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("checkpoint freeze", stderr)
	if len(args) > 0 && isHelpFlag(args[0]) {
		return rejectCall(flags, flag.ErrHelp, stdout, stderr)
	}
	refuse := func(reason string) int {
		fmt.Fprintf(stderr, "ele: %s\n", reason)
		return rejectCall(flags, nil, stdout, stderr)
	}
	if len(args) < 2 {
		return refuse("checkpoint freeze needs a root and an out directory")
	}
	options := checkpoint.FreezeOptions{Against: "HEAD", OutDir: args[1], Session: checkpoint.Session()}
	rest := args[2:]
	for len(rest) > 0 {
		if rest[0] == "--start" {
			options.StartsRun, rest = true, rest[1:]
			continue
		}
		if rest[0] != "--base" {
			break
		}
		if len(rest) < 2 {
			return refuse("--base needs a commit")
		}
		options.Against, rest = rest[1], rest[2:]
	}
	if len(rest) > 0 && rest[0] == "--" {
		rest = rest[1:]
	}
	if info, err := os.Stat(options.OutDir); err != nil || !info.IsDir() {
		return refuse(options.OutDir + " is not a directory")
	}
	if len(rest) == 0 {
		return refuse("checkpoint freeze names no path")
	}
	options.Paths = rest
	return withCheckpointRoot(ctx, "checkpoint freeze", args[:1], stdout, stderr, func(root string) int {
		options.Root = root
		summary, err := checkpoint.Freeze(ctx, options)
		if err != nil {
			fmt.Fprintf(stderr, "ele: %v\n", err)
			return 1
		}
		fmt.Fprintln(stdout, summary)
		return 0
	})
}

// checkpointGate is the Stop hook. However it exits, the turn is over, so the next prompt takes a fresh baseline; clearing it is also what lets the snapshot tell a new turn from a message sent partway through one.
func checkpointGate(ctx context.Context, args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("checkpoint gate", stderr)
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	if isTerminal(stdin) {
		fmt.Fprintln(stderr, "ele: checkpoint gate reads a Stop hook's JSON on stdin")
		return 1
	}
	input, root, stateFile, ok := readCheckpointHook(ctx, stdin)
	if !ok {
		return 0
	}
	defer func() { _ = os.Remove(stateFile) }()
	if checkpointGateOff() {
		return 0
	}
	stopHookActive := hookActive(input.StopHookActive)
	shared := tabWritesIn(input.SessionID, root)
	reason, cleared := checkpoint.Gate(ctx, checkpoint.GateInput{IsWork: commandIsWork, LastReply: input.LastAssistantMessage, Root: root, Session: input.SessionID, Shared: shared, StopHookActive: stopHookActive, TranscriptPath: input.TranscriptPath}, stateFile)
	if len(cleared) > 0 {
		if path, err := datadir.LogPath(datadir.GateClearedLog); err == nil {
			_ = checkpoint.AppendCleared(path, cleared, time.Now())
		}
	}
	if reason == "" {
		return 0
	}
	checkpoint.HookLog("block", "checkpoint", filepath.Base(root), time.Now())
	encoder := json.NewEncoder(stdout)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(stopOutput{HookSpecificOutput: continueWith(reason)}); err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	return 0
}

// checkpointGateOff leaves the gate on where config cannot be read, as a config.json that does not parse.
func checkpointGateOff() bool {
	scope, err := resolveConfigScope("", "", true)
	if err != nil {
		return false
	}
	value, err := loadConfig(scope.dataDirectory, io.Discard).Value("checkpoint_gate", scope.Scope)
	return err == nil && value.Value == false
}

func checkpointGateRun(ctx context.Context, args []string, _ io.Reader, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("checkpoint gate-run", stderr)
	var only, plans, reads repeatedFlag
	flags.Var(&only, "only", "a rerun round of this `check`, per package where comma-separated packages follow an = and the check has a per-package form and no coverage threshold; repeatable")
	flags.Var(&plans, "plan", "add ele plan check over this plan `path`, its warnings captured and not failing the gate; repeatable")
	flags.Var(&reads, "reads", "run only the checks whose stored reads take this `path`, whole-tree checks left out; repeatable")
	positional, err := parseInterspersed(flags, args)
	if err != nil || len(positional) != 2 {
		if err == nil {
			fmt.Fprintln(stderr, "ele: checkpoint gate-run needs a root and a scratchpad")
		}
		return rejectCall(flags, err, stdout, stderr)
	}
	root, ok := checkpointRoot(ctx, positional[:1], stderr)
	if !ok {
		return 2
	}
	if info, statErr := os.Stat(positional[1]); statErr != nil || !info.IsDir() {
		fmt.Fprintf(stderr, "ele: %s is not a directory\n", positional[1])
		return 2
	}
	manifest, code := currentManifest(ctx, root, stderr)
	if code != 0 {
		return code
	}
	options := checkpoint.GateRunOptions{Root: root, Scratchpad: positional[1], Stdout: stdout}
	for _, value := range only {
		options.Only = append(options.Only, checkpoint.ParseOnly(value))
	}
	var planSetForRoot planSet
	if len(plans) > 0 {
		if scope, _, scopeErr := projectNotes(ctx, "", ""); scopeErr == nil {
			planSetForRoot = loadPlanSet(root, scope.all, scope.project, scope.noteDirectory)
		}
	}
	// Root-relative, as stored reads are: an absolute or ./ path would match no check and drop it unseen.
	for _, pair := range []struct {
		named  []string
		target *[]string
	}{{plans, &options.Plans}, {reads, &options.Reads}} {
		for _, named := range pair.named {
			relative, pathErr := planPath(root, named)
			if pathErr != nil {
				fmt.Fprintf(stderr, "ele: %v\n", pathErr)
				return 2
			}
			*pair.target = append(*pair.target, relative)
		}
	}
	options.PlanCheck = func(relative string) (string, error) {
		report, _, checkErr := checkOnePlan(ctx, planSetForRoot, root, relative)
		if checkErr != nil {
			return report, errors.New(redact.Redact(checkErr.Error()))
		}
		return report, nil
	}
	code, err = checkpoint.GateRun(ctx, manifest, options)
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 2
	}
	return code
}

func checkpointHash(ctx context.Context, args []string, _ io.Reader, stdout io.Writer, stderr io.Writer) int {
	return withCheckpointRoot(ctx, "checkpoint hash", args, stdout, stderr, func(root string) int {
		state, err := checkpoint.WriteState(ctx, root)
		if err != nil {
			fmt.Fprintf(stderr, "ele: %v\n", err)
			return 1
		}
		fmt.Fprintln(stdout, state.Fingerprint())
		return 0
	})
}

func checkpointLog(ctx context.Context, args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("checkpoint log", stderr)
	if err := flags.Parse(args); err != nil || flags.NArg() > 1 {
		return rejectCall(flags, err, stdout, stderr)
	}
	root, ok := checkpointRoot(ctx, flags.Args(), stderr)
	if !ok {
		return 2
	}
	record, problems, err := checkpoint.Problems(stdin)
	if err != nil {
		fmt.Fprintf(stderr, "ele: the record is not JSON: %v\n", err)
		return 2
	}
	gateProblems, kinds, err := checkpoint.GateProblems(ctx, root, record)
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	problems = append(problems, gateProblems...)
	if len(problems) == 0 {
		if problems, err = checkpoint.RunProblems(ctx, root, record); err != nil {
			fmt.Fprintf(stderr, "ele: %v\n", err)
			return 1
		}
	}
	if len(problems) > 0 {
		fmt.Fprintln(stderr, "ele: record refused:")
		for _, problem := range problems {
			fmt.Fprintf(stderr, "  %s\n", problem)
		}
		return 2
	}
	logPath, err := checkpoint.LogPath()
	if err == nil {
		err = checkpoint.Append(ctx, root, checkpoint.WithKinds(record, kinds), logPath, time.Now())
	}
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "logged: %s\n", root)
	return 0
}

func checkpointOptout(ctx context.Context, args []string, _ io.Reader, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("checkpoint optout", stderr)
	if len(args) > 0 && isHelpFlag(args[0]) {
		return rejectCall(flags, flag.ErrHelp, stdout, stderr)
	}
	if len(args) < 2 {
		return rejectCall(flags, nil, stdout, stderr)
	}
	return withCheckpointRoot(ctx, "checkpoint optout", args[:1], stdout, stderr, func(root string) int {
		if err := checkpoint.Optout(ctx, root, checkpoint.Session(), args[1:]); err != nil {
			fmt.Fprintf(stderr, "ele: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "opted out for this session: %s\n", strings.Join(args[1:], " "))
		return 0
	})
}

// checkpointRange defaults --since to 30 days back from the end of the range, so an --until alone is never an empty range.
func checkpointRange(since string, until string) (time.Time, time.Time, error) {
	from, to, err := parseRange(since, until, time.Now())
	if err != nil || since != "" {
		return from, to, err
	}
	from = cmp.Or(to, time.Now())
	return time.Date(from.Year(), from.Month(), from.Day()-30, 0, 0, 0, 0, from.Location()), to, nil
}

func checkpointRecord(ctx context.Context, args []string, _ io.Reader, stdout io.Writer, stderr io.Writer) int {
	return withCheckpointRoot(ctx, "checkpoint record", args, stdout, stderr, func(root string) int {
		if err := checkpoint.Record(ctx, root, checkpoint.Session()); err != nil {
			fmt.Fprintf(stderr, "ele: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "recorded: %s\n", root)
		return 0
	})
}

func checkpointRegate(ctx context.Context, args []string, _ io.Reader, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("checkpoint regate", stderr)
	positional, err := parseInterspersed(flags, args)
	if err != nil || len(positional) != 2 {
		if err == nil {
			fmt.Fprintln(stderr, "ele: checkpoint regate needs a root and a scratchpad")
		}
		return rejectCall(flags, err, stdout, stderr)
	}
	root, ok := checkpointRoot(ctx, positional[:1], stderr)
	if !ok {
		return 2
	}
	if info, statErr := os.Stat(positional[1]); statErr != nil || !info.IsDir() {
		fmt.Fprintf(stderr, "ele: %s is not a directory\n", positional[1])
		return 2
	}
	manifest, code := currentManifest(ctx, root, stderr)
	if code != 0 {
		return code
	}
	regate, err := checkpoint.PlanRegate(ctx, manifest, root, positional[1])
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 2
	}
	regate.Write(stdout, root, positional[1])
	return 0
}

func checkpointRoot(ctx context.Context, positional []string, stderr io.Writer) (string, bool) {
	directory, named := ".", "the working directory"
	if len(positional) == 1 && positional[0] != "" {
		directory, named = positional[0], positional[0]
	}
	root, err := checkpoint.Root(ctx, directory)
	if err != nil {
		fmt.Fprintf(stderr, "ele: %s is not inside a git repository\n", named)
		return "", false
	}
	return root, true
}

func checkpointScope(ctx context.Context, args []string, _ io.Reader, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("checkpoint scope", stderr)
	base := flags.String("base", "HEAD", "list the change against this `commit`, as a branch freeze takes it")
	positional, err := parseInterspersed(flags, args)
	if err != nil || len(positional) != 1 {
		if err == nil {
			fmt.Fprintln(stderr, "ele: checkpoint scope needs a root")
		}
		return rejectCall(flags, err, stdout, stderr)
	}
	root, ok := checkpointRoot(ctx, positional, stderr)
	if !ok {
		return 2
	}
	scope, err := checkpoint.ReadScope(ctx, root, *base)
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	if *base == "HEAD" && len(scope.Paths) > 0 {
		checkpointCoverage(ctx, root, stdout)
	}
	scope.Write(stdout, root)
	return 0
}

// checkpointSnapshot is the prompt hook. The baseline spans a stop-to-stop cycle, not a prompt: a message sent while the turn runs would otherwise re-baseline over edits already made.
func checkpointSnapshot(ctx context.Context, args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("checkpoint snapshot", stderr)
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	if isTerminal(stdin) {
		fmt.Fprintln(stderr, "ele: checkpoint snapshot reads a UserPromptSubmit hook's JSON on stdin")
		return 1
	}
	_, root, stateFile, ok := readCheckpointHook(ctx, stdin)
	if !ok {
		return 0
	}
	// Off clears the baseline too, so turning the gate back on starts from the next prompt, not a stale one.
	if checkpointGateOff() {
		_ = os.Remove(stateFile)
		return 0
	}
	if _, err := os.Lstat(stateFile); err == nil {
		return 0
	}
	state, err := checkpoint.WriteState(ctx, root)
	if err != nil {
		return 0
	}
	// Renamed into place: a partial baseline reads every missing path as moved.
	if os.WriteFile(stateFile+".tmp", state.Bytes(), 0o600) == nil {
		_ = os.Rename(stateFile+".tmp", stateFile)
	}
	return 0
}

func checkpointStats(ctx context.Context, args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("checkpoint stats", stderr)
	classes := flags.Bool("classes", false, "print instead the checkpoints' findings in each mechanical class, format and wrap, lint and ordering, by stage, origin and mode, with the mapping that places them and a count of the gate findings with no kind, left unplaced; a plan-file check's findings go in none")
	join := flags.String("join", "session", "how a logged checkpoint finds its run in the session index: session, by the line's session where it has one, else by repository and time; or time, every line by repository and time")
	noSync := flags.Bool("no-sync", false, "read the session index without syncing first")
	project := flags.String("project", "", "only lines whose project is `name`, the main repository's folder name, as a session's project is named")
	since := flags.String("since", "", "only checkpoints from this local day (YYYY-MM-DD) or this many days back (7d); by default 30 days back from --until, or from today")
	until := flags.String("until", "", "only checkpoints before this local day (YYYY-MM-DD) or this many days back (7d)")
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	if *join != "session" && *join != "time" {
		fmt.Fprintf(stderr, "ele: --join takes session or time, not %q\n", *join)
		return 2
	}
	from, to, err := checkpointRange(*since, *until)
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 2
	}
	logPath, err := checkpoint.LogPath()
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	query := checkpoint.StatsQuery{
		JoinTime:    *join == "time",
		Project:     projectResolver(),
		ProjectOnly: *project,
		Since:       from,
		Until:       to,
	}
	if *classes {
		if err = checkpoint.WriteClasses(stdout, logPath, query); err != nil {
			fmt.Fprintf(stderr, "ele: %v\n", err)
			return 1
		}
		return 0
	}
	searchIndex, err := syncedIndex(ctx, *noSync, stderr, "the cost per checkpoint")
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	defer searchIndex.Close()
	query.Windows, err = searchIndex.Windows(ctx, dto.WindowQuery{Since: from, Skill: "checkpoint", Until: to})
	if err == nil {
		err = checkpoint.WriteStats(stdout, logPath, query)
	}
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	return 0
}

func currentManifest(ctx context.Context, root string, stderr io.Writer) (checkpoint.Manifest, int) {
	manifest, moved, err := checkpoint.LoadManifest(ctx, root)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		fmt.Fprintf(stderr, "ele: %s has no CI manifest; store one with ele checkpoint ci --store <file>\n", root)
		return manifest, 2
	case err != nil:
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return manifest, 1
	case len(moved) > 0:
		fmt.Fprintf(stderr, "ele: %s moved since the CI manifest was stored; re-derive it with ele checkpoint ci --store <file>\n", strings.Join(moved, ", "))
		return manifest, 2
	}
	return manifest, 0
}

func globalInstructions() (string, error) {
	directory := os.Getenv("CLAUDE_CONFIG_DIR")
	if directory == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		directory = filepath.Join(home, ".claude")
	}
	directory, err := filepath.Abs(directory)
	if err != nil {
		return "", err
	}
	return filepath.Join(directory, "CLAUDE.md"), nil
}

func projectResolver() func(root string) string {
	projects := index.NewProjects(ownermap.OwnerMap{})
	return func(root string) string {
		name, _ := projects.Resolve(root)
		return name
	}
}

func readCheckpointHook(ctx context.Context, stdin io.Reader) (hookInput, string, string, bool) {
	var input hookInput
	readHookInput(stdin, &input)
	recordHookVersion(input.SessionID)
	root, err := checkpoint.Root(ctx, ".")
	if err != nil || root == "" {
		return input, "", "", false
	}
	stateFile, err := checkpoint.StateFile(input.SessionID, root)
	if err != nil {
		return input, "", "", false
	}
	return input, root, stateFile, true
}

func withCheckpointRoot(ctx context.Context, name string, args []string, stdout io.Writer, stderr io.Writer, run func(root string) int) int {
	flags := newFlagSet(name, stderr)
	if err := flags.Parse(args); err != nil || flags.NArg() > 1 {
		return rejectCall(flags, err, stdout, stderr)
	}
	root, ok := checkpointRoot(ctx, flags.Args(), stderr)
	if !ok {
		return 2
	}
	return run(root)
}
