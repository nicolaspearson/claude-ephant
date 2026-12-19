package checkpoint

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

type Commit struct {
	Add     []string
	Paths   []string
	Subject string
}

type Split struct {
	Glob    string
	Subject string
}

// Commits reads the run's frozen list, which Record and Close delete: call it before the record.
func Commits(ctx context.Context, root string, session string, subject string, splits []Split) ([]Commit, error) {
	run, err := RunFile(ctx, root, session)
	if err != nil {
		return nil, err
	}
	content, err := os.ReadFile(run + ".frozen")
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("this session has no freeze in %s since its last record or close, or in a week; freeze the change list first, or after a record repeat the commands from its report", root)
	}
	if err != nil {
		return nil, err
	}
	frozen := slices.DeleteFunc(strings.Split(string(content), "\n"), func(path string) bool { return path == "" })
	scope, err := ReadScope(ctx, root, "HEAD")
	if err != nil {
		return nil, err
	}
	units, err := commitUnits(frozen, scope)
	if err != nil {
		return nil, err
	}
	if len(units) == 0 {
		return nil, fmt.Errorf("no path the last freeze in %s named is uncommitted", root)
	}
	taken := make([][]string, len(splits))
	var rest [][]string
	for _, unit := range units {
		var takers []int
		for at, split := range splits {
			if slices.ContainsFunc(unit, func(path string) bool { return MatchGlob(split.Glob, path) }) {
				takers = append(takers, at)
			}
		}
		switch len(takers) {
		case 0:
			rest = append(rest, unit)
		case 1:
			taken[takers[0]] = append(taken[takers[0]], unit...)
		default:
			return nil, fmt.Errorf("%s is taken by both --split %s and --split %s; give each path one commit", strings.Join(unit, " -> "), splits[takers[0]].Glob, splits[takers[1]].Glob)
		}
	}
	var commits []Commit
	if len(rest) > 0 {
		commits = append(commits, newCommit(subject, slices.Concat(rest...), scope.Untracked))
	}
	for at, split := range splits {
		if len(taken[at]) == 0 {
			return nil, fmt.Errorf("--split %s takes no uncommitted path of the last freeze", split.Glob)
		}
		commits = append(commits, newCommit(split.Subject, taken[at], scope.Untracked))
	}
	return commits, nil
}

// WriteCommits prints literal pathspecs: else `app/[id]/page.tsx` also takes a dirty `app/i/page.tsx`.
func WriteCommits(w io.Writer, root string, commits []Commit) {
	git := "git -C " + shellWord(root) + " --literal-pathspecs"
	for _, commit := range commits {
		if len(commit.Add) > 0 {
			fmt.Fprintf(w, "%s add -- %s\n", git, commandWords(commit.Add))
		}
		fmt.Fprintf(w, "%s commit -m %s -- %s\n", git, shellQuote(commit.Subject), commandWords(commit.Paths))
	}
}

func commandWords(texts []string) string {
	words := make([]string, len(texts))
	for at, text := range texts {
		words[at] = shellWord(text)
	}
	return strings.Join(words, " ")
}

// commitUnits keeps the frozen paths still uncommitted, each rename as one unit of its old and new path.
func commitUnits(frozen []string, scope Scope) ([][]string, error) {
	uncommitted := map[string]bool{}
	for _, path := range scope.Paths {
		uncommitted[path] = true
	}
	named := map[string]bool{}
	for _, path := range frozen {
		named[path] = uncommitted[path]
	}
	renames := map[string][]string{}
	for _, pair := range scope.Renamed {
		if named[pair[0]] != named[pair[1]] {
			return nil, fmt.Errorf("the last freeze names one side of the rename %s -> %s; freeze both paths", pair[0], pair[1])
		}
		renames[pair[0]], renames[pair[1]] = pair[:], pair[:]
	}
	done := map[string]bool{}
	var units [][]string
	for _, path := range frozen {
		if !named[path] || done[path] {
			continue
		}
		unit := []string{path}
		if pair, ok := renames[path]; ok {
			unit = pair
		}
		for _, member := range unit {
			done[member] = true
		}
		units = append(units, unit)
	}
	return units, nil
}

func newCommit(subject string, paths []string, untracked map[string]bool) Commit {
	commit := Commit{Paths: paths, Subject: subject}
	for _, path := range paths {
		if untracked[path] {
			commit.Add = append(commit.Add, path)
		}
	}
	return commit
}
