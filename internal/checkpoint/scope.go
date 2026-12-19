package checkpoint

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/nicolaspearson/claude-ephant/internal/datadir"
)

type Scope struct {
	Against   string
	Ahead     int
	AheadErr  error
	Lines     int
	Paths     []string
	Renamed   [][2]string
	Staged    []string
	Untracked map[string]bool
}

// ReadScope lists what changed in root since against, the empty tree standing in for HEAD before the first commit.
func ReadScope(ctx context.Context, root string, against string) (Scope, error) {
	base := against
	if base == "HEAD" {
		base = diffBase(ctx, root)
	} else if err := verifyCommit(ctx, root, against); err != nil {
		return Scope{}, err
	}
	status, err := git(ctx, root, "--no-optional-locks", "status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return Scope{}, err
	}
	scope := Scope{Against: against, Untracked: map[string]bool{}}
	var unmerged []string
	fields := strings.Split(status, "\x00")
	for at := 0; at < len(fields); at++ {
		entry := fields[at]
		if len(entry) < 4 {
			continue
		}
		index, tree, path := entry[0], entry[1], entry[3:]
		// A rename or copy, staged or of an intent-to-add path, carries its old path as the next field.
		if strings.IndexByte("RC", index) >= 0 || strings.IndexByte("RC", tree) >= 0 {
			at++
		}
		switch {
		case index == 'U' || tree == 'U' || entry[:2] == "AA" || entry[:2] == "DD":
			unmerged = append(unmerged, path)
		case index == '?':
			scope.Untracked[path] = true
		case strings.IndexByte("MARCT", index) >= 0 && strings.IndexByte("MDT", tree) >= 0:
			scope.Staged = append(scope.Staged, path)
		}
	}
	if len(unmerged) > 0 {
		return Scope{}, fmt.Errorf("%s has unmerged paths, a conflict still being resolved: %s; this is not a checkpoint", root, strings.Join(unmerged, ", "))
	}
	changed, err := git(ctx, root, "diff", base, "-M", "--name-status", "-z")
	if err != nil {
		return Scope{}, err
	}
	paths, renamed := nameStatus(changed)
	for at := 0; at+1 < len(renamed); at += 2 {
		scope.Renamed = append(scope.Renamed, [2]string{renamed[at], renamed[at+1]})
	}
	for path := range scope.Untracked {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	scope.Paths = slices.Compact(paths)
	if directory, err := datadir.Path(); err == nil {
		scope.Paths = outside(scope.Paths, root, directory)
		scope.Staged = outside(scope.Staged, root, directory)
	}
	slices.Sort(scope.Staged)
	sizes := measure{}
	numstat, _ := git(ctx, root, "diff", "--no-textconv", base, "-M", "--numstat")
	sizes.numstat = strings.Split(numstat, "\n")
	for _, path := range scope.Paths {
		if scope.Untracked[path] {
			numstat, _ := git(ctx, root, "diff", "--no-textconv", "--no-index", "--numstat", "--", devNull, path)
			sizes.numstat = append(sizes.numstat, numstat)
		}
	}
	sizes.count()
	scope.Lines = sizes.lines
	if len(scope.Paths) == 0 && against == "HEAD" {
		scope.Ahead, scope.AheadErr = ahead(ctx, root)
	}
	return scope, nil
}

func (s Scope) Write(w io.Writer, root string) {
	if len(s.Paths) == 0 {
		switch {
		case s.Against != "HEAD":
			fmt.Fprintf(w, "nothing changed in %s against %s\n", root, s.Against)
		case s.AheadErr != nil:
			fmt.Fprintf(w, "nothing changed in %s; commits ahead unknown: %v\n", root, s.AheadErr)
		default:
			fmt.Fprintf(w, "nothing changed in %s; %d commits ahead of the upstream, else origin/HEAD\n", root, s.Ahead)
		}
		if len(s.Staged) > 0 {
			fmt.Fprintf(w, "staged differently: %s\n", orNone(s.Staged))
		}
		return
	}
	fmt.Fprintf(w, "change list against %s, %d paths, %d lines, untracked marked ?:\n", s.Against, len(s.Paths), s.Lines)
	for _, path := range s.Paths {
		marker := " "
		if s.Untracked[path] {
			marker = "?"
		}
		fmt.Fprintf(w, "%s %s\n", marker, path)
	}
	fmt.Fprintf(w, "staged differently: %s\n", orNone(s.Staged))
	var renamed []string
	for _, pair := range s.Renamed {
		renamed = append(renamed, pair[0]+" -> "+pair[1])
	}
	fmt.Fprintf(w, "renamed: %s\n", orNone(renamed))
}

func ahead(ctx context.Context, root string) (int, error) {
	base, err := Base(ctx, root)
	if err != nil {
		return 0, errors.New("no upstream or origin/HEAD shares history with HEAD")
	}
	count, err := git(ctx, root, "rev-list", "--count", base+"..HEAD")
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(strings.TrimSpace(count))
}

func orNone(items []string) string {
	if len(items) == 0 {
		return "none"
	}
	return strings.Join(items, ", ")
}
