package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/nicolaspearson/claude-ephant/internal/archive"
	"github.com/nicolaspearson/claude-ephant/internal/atomicfile"
	"github.com/nicolaspearson/claude-ephant/internal/datadir"
	"github.com/nicolaspearson/claude-ephant/internal/hookversion"
	"github.com/nicolaspearson/claude-ephant/internal/index"
	"github.com/nicolaspearson/claude-ephant/internal/notes"
	"github.com/nicolaspearson/claude-ephant/internal/ownermap"
	"github.com/nicolaspearson/claude-ephant/internal/profile"
)

const usage = `usage:
  ele backup <dir>
  ele checkpoint base [<root>]
  ele checkpoint check [<root>]
  ele checkpoint ci [--refresh] [--store <file>] [<root>]
  ele checkpoint cleared [--since <YYYY-MM-DD|Nd>] [--until <YYYY-MM-DD|Nd>] [--project <name>]
  ele checkpoint close [<root>]
  ele checkpoint commits <root> --subject <subject> [--split <glob=subject>...]
  ele checkpoint conventions <root> -- <path>...
  ele checkpoint density [--ref <ref>] [<root>]
  ele checkpoint end < <session-end-hook.json>
  ele checkpoint freeze <root> <dir> [--base <commit>] [--start] -- <path>...
  ele checkpoint gate < <stop-hook.json>
  ele checkpoint gate-run <root> <scratchpad> [--only <check[=packages]>... | --reads <path>...] [--plan <path>]...
  ele checkpoint hash [<root>]
  ele checkpoint log [<root>] < <record.json>
  ele checkpoint optout <root> <glob>...
  ele checkpoint record [<root>]
  ele checkpoint regate <root> <scratchpad>
  ele checkpoint scope <root> [--base <commit>]
  ele checkpoint snapshot < <prompt-hook.json>
  ele checkpoint stats [--since <YYYY-MM-DD|Nd>] [--until <YYYY-MM-DD|Nd>] [--project <name>] [--join session|time] [--no-sync] [--classes]
  ele config get [--owner <name> | --profile <name>] <key>
  ele config list [--owner <name>] [--profile <name>]
  ele config set [--owner <name> | --profile <name>] <key> <value>
  ele config unset [--owner <name> | --profile <name>] <key>
  ele context [--owner <name>] [--project <name>]
  ele context --size
  ele edit-check < <post-tool-batch-hook.json>
  ele edit-check stats [--owner <name>] [--project <name>] [--since <YYYY-MM-DD|Nd>] [--until <YYYY-MM-DD|Nd>]
  ele events [--during <skill>] [--kind <kind>] [--name <name>] [--owner <name>] [--project <name>] [--session <id>] [--since <YYYY-MM-DD|Nd>] [--until <YYYY-MM-DD|Nd>] [--limit <n>] [--no-sync]
  ele flag bad [--owner <name>] [--project <name>] [--session <id> [--at <time>]] <why>
  ele flag good [--owner <name>] [--project <name>] [--session <id> [--at <time>]] <why>
  ele flag list [--owner <name>] [--project <name>]
  ele forget [--owner <name>] [--restore] <id>...
  ele handoff close [--owner <name>] [--project <name>] <id>...
  ele handoff list [--all] [--owner <name>] [--project <name>]
  ele handoff reopen [--owner <name>] [--project <name>] <id>...
  ele mine [--digests <dir>] [--units <file>] [--no-sync] checkpoint-runs|review-cycles
  ele mine --judgments <file> --prompt <file> --digests <dir> [--no-sync] checkpoint-runs|review-cycles
  ele mine --report [--no-sync] [--share]
  ele mutate --batch <file> [--timeout <duration>] [--log <file>] -- <test command>...
  ele mutate --discard
  ele mutate --file <path> --old <text> --new <text> --expect <test> [--test <path>]... [--timeout <duration>] [--log <file>] -- <test command>...
  ele owner add [--move] [--move-to <owner>] [--no-sync] <name>
  ele owner add-path [--move] [--move-to <owner>] [--no-sync] <dir> <owner>
  ele owner add-project [--move] [--move-to <owner>] [--no-sync] <name> <owner>
  ele owner remove-path [--move] [--move-to <owner>] [--no-sync] <dir>
  ele owner remove-project [--move] [--move-to <owner>] [--no-sync] <name>
  ele plan audit-gate
  ele plan block <path> <item> "<names>[; <reason>]"
  ele plan block <path> <item> --reason <text>
  ele plan block <path> <item> --remove [<names>]
  ele plan block <path> <item> --undo
  ele plan check [<path>]
  ele plan done [--owner <name>] [--project <name>] <path|id>...
  ele plan inbox <path> <text>...
  ele plan inbox <path> --undo
  ele plan list [--all] [--owner <name>] [--project <name>]
  ele plan progress <path> <item> --done <text> --next <text>
  ele plan progress <path> <item> --undo
  ele plan show [<path>]
  ele plan start <path>
  ele plan tick <path> <item> --claim <text> [--commit <name>]
  ele plan tick <path> <item> --undo
  ele recall [--all | --owner <name>] [--kind <k,k>] [--project <name>] [--since <YYYY-MM-DD|Nd>] [--limit <n>] [--no-sync] <query>
  ele reindex
  ele remember --kind decision|fact|handoff|question|reminder [--done-file <path>] [--due <YYYY-MM-DD[THH:MM]>] [--every <interval>] [--everywhere | --global] [--owner <name>] [--project <name>] [--session <id>] [--supersedes <id>...] <words>
  ele reminder close [--owner <name>] [--project <name>] <id>...
  ele reminder convert-candidates [--all | --owner <name>] [--apply]
  ele reminder list [--all] [--colour] [--owner <name>] [--project <name>]
  ele reminder reopen [--owner <name>] [--project <name>] <id>...
  ele reminder snooze [--owner <name>] [--project <name>] <id> <date>
  ele run abort [--run <id>]
  ele run action add [--run <id>] <deploy|message|approval> <text>...
  ele run action done [--run <id>] <id>
  ele run align [--run <id>]
  ele run aligned [--run <id>] <project>/<plan> <holds|misaligned|ruled> [<text>...]
  ele run answer [--by <user|auto-pilot>] [--cite <id>] [--run <id>] <question> <answer>...
  ele run close [--run <id>] <tab>
  ele run commit --message <subject> -- <path>...
  ele run confirm [--run <id>] <question>...
  ele run digest [--run <id>]
  ele run done [--run <id>]
  ele run hold [--run <id>] <commit> [<reason>...]
  ele run hook bash < <pre-tool-use-hook.json>
  ele run hook edit < <pre-tool-use-hook.json>
  ele run hook end < <session-end-hook.json>
  ele run hook permission < <notification-hook.json>
  ele run hook permission-request < <permission-request-hook.json>
  ele run hook prompt < <prompt-hook.json>
  ele run hook question < <pre-tool-use-hook.json>
  ele run hook start < <session-start-hook.json>
  ele run hook stop < <stop-hook.json>
  ele run left [--run <id>] <tab> [<path>...]
  ele run mode <run> <auto-pilot|manual>
  ele run next [--run <id>]
  ele run note [--from <sender>] [--run <id>] <text>...
  ele run overturn [--run <id>] <question> <text>...
  ele run passed [--run <id>] <project>/<plan> <group>...
  ele run queue [--push] [--run <id>]
  ele run release [--run <id>] <commit>
  ele run report [--decision <text>]... [--keep <line>]... [--short] <summary>...
  ele run spawn [--run <id>] <project>/<plan>
  ele run start [--launcher <command>] [--plugin-dir <dir>] <spec>
  ele run status [--run <id>] [--tab <tab>]
  ele run tab
  ele run wait [--for <duration>] [--run <id>]
  ele session-start [--no-sync]
  ele show [--around <text> | --at <time>] [--context <n>] <session>
  ele show [--all] [--from <n>] <session>
  ele show --note <id> [--context <n>]
  ele spec check [--run] [<path>]
  ele spec show [<path>]
  ele stats
  ele status
  ele stop-check
  ele stop-check --replay --since <time> [--until <time>]
  ele subagent-model
  ele sync [--background]
  ele ticket claims [--quiet] [<number>...]
  ele ticket corpus --compare <number> --expect <file> [--note] [--cli glab|gh]
  ele ticket corpus --map <number> [--tickets <numbers>] --out <directory> [--clean] [--cli glab|gh]
  ele ticket corpus --plan <file> [--plan <file>...] --out <directory> [--clean]
  ele ticket corpus --tickets <numbers> --out <directory> [--clean] [--cli glab|gh]
  ele ticket ledger record --manifest <file> --records <file> [--ledger <file>]
  ele ticket ledger rulings --manifest <file> [--ledger <file>]
  ele usage [--owner <name>] [--project <name>] [--since <YYYY-MM-DD|Nd>] [--until <YYYY-MM-DD|Nd>] [--no-sync]
  ele version`

// Set by startSync for the sync it runs, whose output goes to sync.log.
const backgroundSyncVariable = "ELE_BACKGROUND_SYNC"

var commands = map[string]func(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int{
	"backup": backup,
	"checkpoint": func(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
		return checkpointCommand(ctx, args, os.Stdin, stdout, stderr)
	},
	"config":  configCommand,
	"context": projectContext,
	"edit-check": func(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
		return editCheck(ctx, args, os.Stdin, stdout, stderr)
	},
	"events":  events,
	"flag":    flagCommand,
	"forget":  forget,
	"handoff": handoffCommand,
	"mine":    mine,
	"mutate":  mutate,
	"owner":   ownerCommand,
	"plan": func(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
		return planCommand(ctx, args, os.Stdin, stdout, stderr)
	},
	"recall":   recall,
	"reindex":  reindex,
	"remember": remember,
	"reminder": reminderCommand,
	"run": func(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
		return runsCommand(ctx, args, os.Stdin, stdout, stderr)
	},
	"session-start": func(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
		return sessionStart(ctx, args, os.Stdin, stdout, stderr)
	},
	"show":  show,
	"spec":  specCommand,
	"stats": stats,
	"status": func(_ context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
		return status(args, stdout, stderr)
	},
	"stop-check": func(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
		return stopCheck(ctx, args, os.Stdin, stdout, stderr)
	},
	"subagent-model": func(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
		return subagentModel(ctx, args, os.Stdin, stdout, stderr)
	},
	"sync": func(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
		return syncCommand(ctx, args, os.Stdin, stdout, stderr)
	},
	"ticket":  ticketCommand,
	"usage":   usageReport,
	"version": versionCommand,
}

var errSyncBusy = errors.New("another sync holds the archive lock")

// A hook's input is on stdin when the command starts. Tests shorten it.
var hookInputWithin = time.Second

type repeatedFlag []string

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

func humanBytes(count int64) string {
	const unit = 1024
	if count < unit {
		return fmt.Sprintf("%d B", count)
	}
	value, suffix := float64(count)/unit, "KiB"
	for _, next := range []string{"MiB", "GiB", "TiB"} {
		// Compare after rounding to one decimal, or 1048575 B prints as "1024.0 KiB".
		if value < unit-0.05 {
			break
		}
		value, suffix = value/unit, next
	}
	return fmt.Sprintf("%.1f %s", value, suffix)
}

func reindex(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("reindex", stderr)
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	return sync(ctx, stdout, stderr, true)
}

func run(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) == 0 || (len(args) == 1 && (args[0] == "help" || isHelpFlag(args[0]))) {
		return writeOverview(stdout)
	}
	// ele help help, --help or -v names no command, so it reads as asking for help.
	if args[0] == "help" && (args[1] == "help" || strings.HasPrefix(args[1], "-")) {
		return writeOverview(stdout)
	}
	switch args[0] {
	case "--version", "-v":
		args = append([]string{"version"}, args[1:]...)
	case "help":
		args = append(slices.Clone(args[1:]), "--help")
	}
	if command, ok := commands[args[0]]; ok {
		if notice := datadir.Migrate(); notice != "" {
			fmt.Fprintln(stderr, notice)
		}
		return command(ctx, args[1:], stdout, stderr)
	}
	fmt.Fprintf(stderr, "ele: unknown command %q\n%s\n", args[0], usage)
	return 2
}

func sync(ctx context.Context, stdout io.Writer, stderr io.Writer, rebuild bool) int {
	if err := syncAll(ctx, stdout, true, rebuild); err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	return 0
}

// syncAll returns errSyncBusy without waiting when wait is false and another sync holds the lock.
func syncAll(ctx context.Context, stdout io.Writer, wait bool, rebuild bool) error {
	background := os.Getenv(backgroundSyncVariable) != ""
	// Before anything can fail, so every line a background run writes has a time above it.
	if background {
		fmt.Fprintf(stdout, "%s%s\n", syncLogHeader, time.Now().UTC().Format(time.RFC3339Nano))
	}
	dataDirectory, err := datadir.Path()
	if err != nil {
		return err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	roots, profilesSkipped, err := profile.Discover(home, os.Getenv)
	if err != nil {
		return err
	}
	sources := make([]archive.Source, 0, len(roots))
	for _, root := range roots {
		sources = append(sources, archive.Source{Directory: root.Transcripts, Profile: root.Name})
	}
	ownerMap, owners, err := ownermap.Read(filepath.Join(dataDirectory, "owner-map.json"))
	if err != nil {
		return err
	}

	archiveDirectory := filepath.Join(dataDirectory, "archive", "transcripts")
	var unlock func()
	if wait {
		unlock, err = archive.Lock(archiveDirectory)
	} else {
		var held bool
		unlock, held, err = archive.TryLock(archiveDirectory)
		if err == nil && !held {
			return errSyncBusy
		}
	}
	if err != nil {
		return err
	}
	defer unlock()
	// A run that queued behind a success dates from here, after that success's stamp.
	if background {
		fmt.Fprintf(stdout, "%s%s\n", syncLogLocked, time.Now().UTC().Format(time.RFC3339Nano))
	}
	archived, err := archive.Sync(sources, archiveDirectory)
	if err != nil {
		return err
	}
	searchIndex, err := index.Open(filepath.Join(dataDirectory, "ele.db"))
	if err != nil {
		return err
	}
	defer searchIndex.Close()
	// Owners are resolved once, at indexing, so a changed owner map means rebuilding the whole index.
	indexedUnder, err := searchIndex.Setting(ctx, "owner-map")
	if err != nil {
		return err
	}
	ownersChanged := indexedUnder != "" && indexedUnder != owners
	// An absent version counts as older. No owner-map setting: no sync has finished, so the index is treated as new.
	version, err := searchIndex.Setting(ctx, "index-version")
	if err != nil {
		return err
	}
	versionChanged := indexedUnder != "" && version != index.Version
	problems := searchIndex.SchemaProblems()
	schemaChanged := len(problems) > 0
	if rebuild || ownersChanged || versionChanged || schemaChanged {
		if err = searchIndex.Reset(ctx); err != nil {
			return err
		}
	}
	indexed, err := searchIndex.Update(ctx, archiveDirectory, index.NewProjects(ownerMap), hookversion.Open(filepath.Join(dataDirectory, hookversion.Directory)))
	if err != nil {
		return err
	}
	noted, err := searchIndex.UpdateNotes(ctx, filepath.Join(dataDirectory, "notes"))
	if err != nil {
		return err
	}
	if err = searchIndex.SetSetting(ctx, "owner-map", owners); err != nil {
		return err
	}
	if err = searchIndex.SetSetting(ctx, "index-version", index.Version); err != nil {
		return err
	}
	stateErr := errors.Join(removeStaleState(dataDirectory, "stop-check", time.Now()), removeStaleState(dataDirectory, editStateDirectory, time.Now()))
	sweepErr := errors.Join(
		notes.SweepTemporary(filepath.Join(dataDirectory, "notes"), notes.Day, time.Now()),
		notes.SweepTemporary(filepath.Join(dataDirectory, "forgotten"), notes.Day, time.Now()),
	)
	skipped := slices.Concat(profilesSkipped, archived.Skipped, indexed.Skipped, noted.Skipped)
	if err := writeSyncSkipped(dataDirectory, skipped); err != nil {
		return fmt.Errorf("write %s: %w", syncSkippedFile, err)
	}
	stamp := filepath.Join(dataDirectory, "last-sync")
	if err := atomicfile.Write(stamp, []byte(time.Now().UTC().Format(time.RFC3339Nano)+"\n")); err != nil {
		return fmt.Errorf("write %s: %w", stamp, err)
	}

	switch {
	case rebuild:
		fmt.Fprint(stdout, "Rebuilt the index from the archive and notes. ")
	case ownersChanged:
		fmt.Fprint(stdout, "owner-map.json changed, so the index was rebuilt. ")
	case versionChanged:
		fmt.Fprint(stdout, "The index was built by another version of ele, so it was rebuilt. ")
	case schemaChanged:
		fmt.Fprintf(stdout, "The index's tables did not match this version of ele (%s), so it was rebuilt. ", strings.Join(problems, "; "))
	}
	fmt.Fprintf(stdout, "Archived %s from %d transcripts", humanBytes(archived.Bytes), archived.Files)
	if archived.Generations > 0 {
		fmt.Fprintf(stdout, " (%d rewritten in place, kept as new generations)", archived.Generations)
	}
	fmt.Fprintf(stdout, "; indexed %d entries from %d files", indexed.Entries, indexed.Files)
	if indexed.Automated > 0 {
		fmt.Fprintf(stdout, ", left out %d entries from automated SDK sessions", indexed.Automated)
	}
	if indexed.Malformed > 0 {
		fmt.Fprintf(stdout, ", skipped %d malformed lines", indexed.Malformed)
	}
	if noted.Entries > 0 {
		fmt.Fprintf(stdout, "; indexed %s", plural(noted.Entries, "note", "notes"))
	}
	fmt.Fprintln(stdout, ".")
	for _, problem := range noted.Problems {
		fmt.Fprintf(stdout, "Skipped a note: %v\n", problem)
	}
	for _, file := range skipped {
		fmt.Fprintf(stdout, "Skipped: %s\n", file)
	}
	if stateErr != nil {
		fmt.Fprintf(stdout, "Could not remove old hook state: %v\n", stateErr)
	}
	if sweepErr != nil {
		fmt.Fprintf(stdout, "Could not remove an old temporary note file: %v\n", sweepErr)
	}
	return nil
}

func syncCommand(ctx context.Context, args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("sync", stderr)
	background := flags.Bool("background", false, "start the sync detached and return; a SessionEnd hook's JSON on stdin records the end of a session coordinating a run")
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	if !*background {
		return sync(ctx, stdout, stderr, false)
	}
	dataDirectory, err := datadir.Path()
	if err != nil {
		fmt.Fprintf(stderr, "ele: could not start a background sync: %v\n", err)
		return 1
	}
	code := 0
	// SessionEnd runs this command, and no other hook of a session outside a run tab says the session ended. The read
	// is bounded: run from a shell, stdin can be a pipe nobody closes, and the sync must still start.
	type sessionEnd struct {
		Reason    string `json:"reason"`
		SessionID string `json:"session_id"`
	}
	read := make(chan sessionEnd, 1)
	go func() {
		var hook sessionEnd
		readHookInput(stdin, &hook)
		read <- hook
	}()
	select {
	case hook := <-read:
		if err = endCoordinator(dataDirectory, hook.SessionID, hook.Reason); err != nil {
			fmt.Fprintf(stderr, "ele: %v\n", err)
			code = 1
		}
	case <-time.After(hookInputWithin):
	}
	if err = startSync(dataDirectory); err != nil {
		fmt.Fprintf(stderr, "ele: could not start a background sync: %v\n", err)
		return 1
	}
	return code
}

func (values *repeatedFlag) Set(value string) error {
	*values = append(*values, value)
	return nil
}

func (values *repeatedFlag) String() string {
	return strings.Join(*values, ",")
}
