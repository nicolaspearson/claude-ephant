package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/nicolaspearson/claude-ephant/internal/atomicfile"
	"github.com/nicolaspearson/claude-ephant/internal/checkpoint"
	"github.com/nicolaspearson/claude-ephant/internal/config"
	"github.com/nicolaspearson/claude-ephant/internal/datadir"
	"github.com/nicolaspearson/claude-ephant/internal/editcheck"
	"github.com/nicolaspearson/claude-ephant/internal/index"
	"github.com/nicolaspearson/claude-ephant/internal/notes"
	"github.com/nicolaspearson/claude-ephant/internal/ownermap"
)

const (
	// A batch of large Reads carries each file's content.
	editInputLimit     = 16 << 20
	editStateDirectory = "edit-check"
)

type editFeedback struct {
	HookSpecificOutput struct {
		AdditionalContext string `json:"additionalContext"`
		HookEventName     string `json:"hookEventName"`
	} `json:"hookSpecificOutput"`
}

// Past its flags, exits 0 with no output on any error of its own: a hook error after every batch costs more than a missed hint.
func editCheck(ctx context.Context, args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "stats" {
		return editCheckStats(args[1:], stdout, stderr)
	}
	flags := newFlagSet("edit-check", stderr)
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	dataDirectory, err := datadir.Path()
	if err != nil {
		return 0
	}
	settings, err := config.Load(configPath(dataDirectory))
	if err != nil || !anyEditChecks(settings) {
		return 0
	}
	logPath := filepath.Join(dataDirectory, "logs", datadir.EditCheckLog)
	base := editcheck.Line{Batch: batchID(), Date: time.Now().UTC().Format(time.RFC3339), Profile: noteProfile()}
	stopped := func(ended string, owner string) int {
		line := base
		line.Event, line.Ended, line.Owner = editcheck.EventBatch, ended, owner
		_ = atomicfile.AppendLines(logPath, []editcheck.Line{line})
		return 0
	}
	ownerMap, err := ownermap.Load(filepath.Join(dataDirectory, "owner-map.json"))
	if err != nil {
		return stopped(editcheck.NoOwnerMap, "")
	}
	projects := index.NewProjects(ownerMap)
	// As of 2026-10-15 Claude Code runs a hook in the session's working directory, so its owner stands in for the batch's.
	workingOwner := func() string {
		directory, err := os.Getwd()
		if err != nil {
			return ""
		}
		_, owner := projects.Resolve(directory)
		return owner
	}
	if os.Getenv(runVariable) != "" {
		return stopped(editcheck.RunTab, workingOwner())
	}
	var input editcheck.Input
	if isTerminal(stdin) || json.NewDecoder(io.LimitReader(stdin, editInputLimit)).Decode(&input) != nil || !notes.ValidSession(input.SessionID) {
		return stopped(editcheck.UnreadableInput, workingOwner())
	}
	recordHookVersion(input.SessionID)
	base.Session = input.SessionID
	repositories := editRepositories(ctx, input, settings, projects)
	if len(repositories) == 0 {
		return 0
	}
	deadline := time.Now().Add(editcheck.CallLimit)
	hint, ran := "", false
	_ = editcheck.UpdateState(editStatePath(dataDirectory, input.SessionID), func(state *editcheck.State) {
		ran = true
		hint = checkRepositories(ctx, repositories, state, input.AgentID, base, logPath, deadline)
	})
	if !ran {
		var lines []editcheck.Line
		for _, root := range slices.Sorted(maps.Keys(repositories)) {
			line := repositoryLine(base, repositories[root])
			line.Event, line.Ended = editcheck.EventBatch, editcheck.NoState
			lines = append(lines, line)
		}
		_ = atomicfile.AppendLines(logPath, lines)
	}
	if hint == "" {
		return 0
	}
	var feedback editFeedback
	feedback.HookSpecificOutput.AdditionalContext = hint
	feedback.HookSpecificOutput.HookEventName = "PostToolBatch"
	_ = encodeHook(stdout, feedback)
	return 0
}

func anyEditChecks(settings config.Config) bool {
	for owner := range settings.Owners {
		if editChecks(settings, owner) != nil {
			return true
		}
	}
	return false
}

func batchID() string {
	random := make([]byte, 6)
	_, _ = rand.Read(random)
	return hex.EncodeToString(random)
}

func checkRepositories(ctx context.Context, repositories map[string]editcheck.Repository, state *editcheck.State, agent string, base editcheck.Line, logPath string, deadline time.Time) string {
	type checked struct {
		line    editcheck.Line
		settled editcheck.Settled
	}
	var lines []editcheck.Line
	var ran []checked
	for _, root := range slices.Sorted(maps.Keys(repositories)) {
		repository := repositories[root]
		line := repositoryLine(base, repository)
		manifest, moved, err := checkpoint.LoadManifest(ctx, root)
		if err != nil || len(moved) > 0 || !manifest.HookCurrent() {
			line.Event, line.Ended = editcheck.EventBatch, editcheck.StaleManifest
			if errors.Is(err, fs.ErrNotExist) {
				line.Ended = editcheck.NoManifest
			}
			lines = append(lines, line)
			continue
		}
		repository.Manifest, repository.Slow = manifest, state.Slow[root]
		ran = append(ran, checked{line: line, settled: state.Settle(agent, editcheck.Run(ctx, repository, deadline))})
	}
	fresh := make([]editcheck.Result, 0, len(ran))
	for _, one := range ran {
		fresh = append(fresh, one.settled.Fresh)
	}
	hint, sent := editcheck.Hint(fresh)
	for index, one := range ran {
		state.Hold(agent, sent[index])
		lines = append(lines, editcheck.Lines(one.line, one.settled, sent[index])...)
	}
	_ = atomicfile.AppendLines(logPath, lines)
	return hint
}

func editCheckStats(args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("edit-check stats", stderr)
	owner := flags.String("owner", "", "the owner whose lines to read; by default the working directory's")
	project := flags.String("project", "", "only lines of this project, as a repository's folder name gives it")
	since := flags.String("since", "", "only batches from this local day (YYYY-MM-DD) or this many days back (7d); by default every logged batch")
	until := flags.String("until", "", "only batches before this local day (YYYY-MM-DD) or this many days back (7d)")
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	from, to, err := parseRange(*since, *until, time.Now())
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 2
	}
	dataDirectory, err := datadir.Path()
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	if *owner == "" {
		ownerMap, mapErr := ownermap.Load(filepath.Join(dataDirectory, "owner-map.json"))
		directory, directoryErr := os.Getwd()
		if err = errors.Join(mapErr, directoryErr); err != nil {
			fmt.Fprintf(stderr, "ele: %v\n", err)
			return 1
		}
		if _, *owner = index.NewProjects(ownerMap).Resolve(directory); *owner == "" {
			fmt.Fprintln(stderr, "ele: no owner covers the working directory; pass --owner <name>")
			return 2
		}
	}
	if err = editcheck.WriteStats(stdout, filepath.Join(dataDirectory, "logs", datadir.EditCheckLog), editcheck.StatsQuery{Owner: *owner, Project: *project, Since: from, Until: to}); err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	return 0
}

func editChecks(settings config.Config, owner string) []string {
	value, err := settings.Value("edit_checks", config.Scope{Owner: owner})
	if text, ok := value.Value.(string); err == nil && ok && text != "" {
		return strings.Split(text, ",")
	}
	return nil
}

func editRepositories(ctx context.Context, input editcheck.Input, settings config.Config, projects *index.Projects) map[string]editcheck.Repository {
	repositories := map[string]editcheck.Repository{}
	for _, path := range editcheck.EditedFiles(input) {
		if !filepath.IsAbs(path) {
			path = filepath.Join(input.Directory, path)
		}
		// Git's toplevel has symlinks resolved, so a path under /tmp would not sit under it.
		directory, err := filepath.EvalSymlinks(filepath.Dir(path))
		if err != nil {
			continue
		}
		path = filepath.Join(directory, filepath.Base(path))
		if _, err = os.Stat(filepath.Join(index.GitRoot(directory), ".git")); err != nil {
			continue
		}
		root, err := checkpoint.Root(ctx, directory)
		if err != nil {
			continue
		}
		project, owner := projects.Resolve(root)
		checks := editChecks(settings, owner)
		if owner == "" || checks == nil {
			continue
		}
		repository := repositories[root]
		repository.Checks, repository.Owner, repository.Project, repository.Root = checks, owner, project, root
		repository.Files = append(repository.Files, path)
		repositories[root] = repository
	}
	return repositories
}

func editStatePath(dataDirectory string, session string) string {
	return filepath.Join(dataDirectory, editStateDirectory, session+".json")
}

// The compaction took the hints out of the model's context, so each is sent again.
func forgetEditHints(dataDirectory string, session string) {
	path := editStatePath(dataDirectory, session)
	if !notes.ValidSession(session) {
		return
	}
	if _, err := os.Stat(path); err != nil {
		return
	}
	_ = editcheck.UpdateState(path, func(state *editcheck.State) { state.Compacted() })
}

func ownerEditChecks(root string) bool {
	dataDirectory, err := datadir.Path()
	if err != nil {
		return false
	}
	ownerMap, err := ownermap.Load(filepath.Join(dataDirectory, "owner-map.json"))
	if err != nil {
		return false
	}
	settings, err := config.Load(configPath(dataDirectory))
	if err != nil {
		return false
	}
	_, owner := index.NewProjects(ownerMap).Resolve(root)
	return owner != "" && editChecks(settings, owner) != nil
}

func repositoryLine(base editcheck.Line, repository editcheck.Repository) editcheck.Line {
	line := base
	line.Files, line.Owner, line.Project, line.Root = editcheck.Relative(repository.Root, repository.Files), repository.Owner, repository.Project, repository.Root
	return line
}
