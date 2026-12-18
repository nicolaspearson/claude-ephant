package main

import (
	"context"
	"encoding/json"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/nicolaspearson/claude-ephant/internal/checkpoint"
	"github.com/nicolaspearson/claude-ephant/internal/config"
	"github.com/nicolaspearson/claude-ephant/internal/datadir"
	"github.com/nicolaspearson/claude-ephant/internal/editcheck"
	"github.com/nicolaspearson/claude-ephant/internal/index"
	"github.com/nicolaspearson/claude-ephant/internal/notes"
	"github.com/nicolaspearson/claude-ephant/internal/ownermap"
)

// A batch of large Reads carries each file's content.
const editInputLimit = 16 << 20

type editFeedback struct {
	HookSpecificOutput struct {
		AdditionalContext string `json:"additionalContext"`
		HookEventName     string `json:"hookEventName"`
	} `json:"hookSpecificOutput"`
}

// Past its flags, exits 0 with no output on any error of its own: a hook error after every batch costs more than a missed hint.
func editCheck(ctx context.Context, args []string, stdin io.Reader, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("edit-check", stderr)
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	dataDirectory, err := datadir.Path()
	if err != nil {
		return 0
	}
	settings, err := config.Load(configPath(dataDirectory))
	if err != nil || !anyEditChecks(settings) || os.Getenv(runVariable) != "" {
		return 0
	}
	var input editcheck.Input
	if isTerminal(stdin) || json.NewDecoder(io.LimitReader(stdin, editInputLimit)).Decode(&input) != nil || !notes.ValidSession(input.SessionID) {
		return 0
	}
	recordHookVersion(input.SessionID)
	ownerMap, err := ownermap.Load(filepath.Join(dataDirectory, "owner-map.json"))
	if err != nil {
		return 0
	}
	repositories := editRepositories(ctx, input, settings, index.NewProjects(ownerMap))
	deadline := time.Now().Add(editcheck.CallLimit)
	var results []editcheck.Result
	for _, root := range slices.Sorted(maps.Keys(repositories)) {
		repository := repositories[root]
		manifest, moved, loadErr := checkpoint.LoadManifest(ctx, root)
		if loadErr != nil || len(moved) > 0 || !manifest.HookCurrent() {
			continue
		}
		repository.Manifest = manifest
		results = append(results, editcheck.Run(ctx, repository, deadline))
	}
	hint := editcheck.Hint(results)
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
		_, owner := projects.Resolve(root)
		checks := editChecks(settings, owner)
		if owner == "" || checks == nil {
			continue
		}
		repository := repositories[root]
		repository.Checks, repository.Root = checks, root
		repository.Files = append(repository.Files, path)
		repositories[root] = repository
	}
	return repositories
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
