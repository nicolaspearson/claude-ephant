package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nicolaspearson/claude-ephant/internal/datadir"
	"github.com/nicolaspearson/claude-ephant/internal/harness"
	"github.com/nicolaspearson/claude-ephant/internal/notes"
	"github.com/nicolaspearson/claude-ephant/internal/ownermap"
	"github.com/nicolaspearson/claude-ephant/internal/profile"
)

// The live transcript, not the index: a sync can be a session behind.
func contextSize(stdout io.Writer, stderr io.Writer) int {
	path, code := runningTranscript(stderr)
	if code != 0 {
		return code
	}
	tokens, err := lastContextTokens(path)
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	if tokens == 0 {
		fmt.Fprintf(stderr, "ele: session %s has no response with token usage yet\n", harness.SessionID(os.Getenv))
		return 1
	}
	fmt.Fprintln(stdout, tokens)
	return 0
}

// runningTranscript is the running session's transcript: omp names it; Claude Code's is found by the session id.
func runningTranscript(stderr io.Writer) (string, int) {
	if harness.Current(os.Getenv) == harness.Omp {
		path := os.Getenv("PI_SESSION_FILE")
		if path == "" {
			fmt.Fprintln(stderr, "ele: --size needs PI_SESSION_FILE to name the running session's transcript")
			return "", 1
		}
		return path, 0
	}
	session := harness.SessionID(os.Getenv)
	if session == "" || !notes.ValidSession(session) {
		fmt.Fprintf(stderr, "ele: --size needs %s to name the running session; it is %q\n", harness.SessionVariable(os.Getenv), session)
		return "", 1
	}
	home, err := os.UserHomeDir()
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return "", 1
	}
	roots, _, err := profile.Discover(home, os.Getenv)
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return "", 1
	}
	var paths []string
	for _, root := range roots {
		if root.Harness != harness.Claude {
			continue
		}
		matches, globErr := filepath.Glob(filepath.Join(root.Transcripts, "*", session+".jsonl"))
		if globErr != nil {
			fmt.Fprintf(stderr, "ele: %v\n", globErr)
			return "", 1
		}
		paths = append(paths, matches...)
	}
	if len(paths) != 1 {
		fmt.Fprintf(stderr, "ele: found %d transcripts for session %s, not one\n", len(paths), session)
		return "", 1
	}
	return paths[0], 0
}

func projectContext(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("context", stderr)
	owner := flags.String("owner", "", "read this owner's notes instead of the resolved one")
	projectName := flags.String("project", "", "read this project instead of the working directory's")
	size := flags.Bool("size", false, "print the running session's context in tokens instead")
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 || (*size && *owner+*projectName != "") {
		return rejectCall(flags, err, stdout, stderr)
	}
	if *size {
		return contextSize(stdout, stderr)
	}
	dataDirectory, err := datadir.Path()
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	ownerMap, err := ownermap.Load(filepath.Join(dataDirectory, "owner-map.json"))
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	project, resolved, code, err := resolveOwner(ctx, dataDirectory, ownerMap, *projectName, *owner)
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return code
	}
	all, invalid, err := notes.ReadFor(filepath.Join(dataDirectory, "notes"), resolved)
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	questions, others := liveNotes(all, project)
	questions = slices.DeleteFunc(questions, isPlanCandidate)
	candidates := planCandidates(all, inProject(project))
	var out strings.Builder
	if len(questions)+len(others)+len(candidates) == 0 {
		fmt.Fprintf(&out, "ele has no live notes for %s.\n", present(resolved, project))
	} else {
		fmt.Fprintf(&out, "Live notes from ele for %s:\n", present(resolved, project))
	}
	for _, note := range append(questions, others...) {
		out.WriteString(noteLine(note))
	}
	if len(candidates) > 0 {
		out.WriteString("Plan candidates, oldest by chain age first:\n")
		for _, candidate := range candidates {
			out.WriteString(candidateEntry(candidate))
		}
	}
	if pending := pendingHandoffs(all, project); len(pending) > 0 {
		header := "Handoff for the next startup or /clear:\n"
		if len(pending) > 1 {
			header = "Handoffs for the next startup or /clear, newest first:\n"
		}
		out.WriteString(header)
		for _, handoff := range pending {
			out.WriteString(noteLine(handoff))
		}
	}
	if invalid > 0 {
		out.WriteString(plural(invalid, "invalid note", "invalid notes") + " skipped; ele sync names each.\n")
	}
	fmt.Fprint(stdout, out.String())
	return 0
}
