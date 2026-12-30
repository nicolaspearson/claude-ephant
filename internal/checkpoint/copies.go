package checkpoint

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	copiesSuffix = ".copies"
	movedFile    = "moved"
)

type runCopies struct {
	Fingerprint string `json:"fingerprint"`
	// Present is false for a frozen path the working tree no longer held: a deletion.
	Present map[string]bool `json:"present"`
	// Writes counts the status writes recorded at this freeze; only later ones are no fix.
	Writes int `json:"writes"`
}

type runFixes struct {
	kind  fixKind
	lines int
	moved []string
}

func (c runCopies) paths() []string {
	paths := make([]string, 0, len(c.Present))
	for path := range c.Present {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	return paths
}

// headCopy writes HEAD's entry for path to target as the freeze copies the tree, a symlink as a link; a path HEAD
// holds no file at is reported not held.
func headCopy(ctx context.Context, root string, path string, target string) (bool, error) {
	entry, err := git(ctx, root, "ls-tree", "HEAD", "--", path)
	if err != nil {
		return false, err
	}
	fields := strings.Fields(entry)
	if len(fields) < 3 || fields[1] != "blob" {
		return false, nil
	}
	content, err := git(ctx, root, "cat-file", "blob", fields[2])
	if err != nil {
		return false, err
	}
	if err = os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
		return false, err
	}
	if fields[0] == "120000" {
		return true, os.Symlink(content, target)
	}
	return true, os.WriteFile(target, []byte(content), 0o600)
}

// keepCopies replaces the run's copies whole: a failed write leaves the earlier copies or none, never a mix of two freezes.
func keepCopies(root string, run string, paths []string, fingerprint string) error {
	directory, building := run+copiesSuffix, run+copiesSuffix+".tmp"
	if err := os.RemoveAll(building); err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(building) }()
	kept := runCopies{Fingerprint: fingerprint, Present: map[string]bool{}, Writes: len(writesSince(run, 0))}
	for _, path := range paths {
		current := filepath.Join(root, path)
		kept.Present[path] = fileOrLink(current)
		if !kept.Present[path] {
			continue
		}
		if err := copyFile(current, filepath.Join(building, "tree", path)); err != nil {
			return err
		}
	}
	content, err := json.Marshal(kept)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(building, 0o700); err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(building, "copies.json"), content, 0o600); err != nil {
		return err
	}
	if err = os.RemoveAll(directory); err != nil {
		return err
	}
	return os.Rename(building, directory)
}

// A freeze starting a run replaces the copies directory, and this list and kind with it. The kind is removed first and
// written last, so a failure between leaves moved paths with no kind, never an earlier round's.
func keepMoved(run string, fixes runFixes) error {
	moved, kind := filepath.Join(run+copiesSuffix, movedFile), filepath.Join(run+copiesSuffix, fixKindFile)
	for _, file := range []string{kind, moved} {
		if err := os.Remove(file); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	if len(fixes.moved) == 0 {
		return nil
	}
	if err := os.WriteFile(moved, []byte(strings.Join(fixes.moved, "\n")+"\n"), 0o600); err != nil {
		return err
	}
	return os.WriteFile(kind, []byte(string(fixes.kind)+"\n"), 0o600)
}

func readCopies(run string) (runCopies, bool) {
	content, err := os.ReadFile(filepath.Join(run+copiesSuffix, "copies.json"))
	if err != nil {
		return runCopies{}, false
	}
	var kept runCopies
	if json.Unmarshal(content, &kept) != nil || kept.Present == nil {
		return runCopies{}, false
	}
	return kept, true
}

func readMoved(run string) ([]string, error) {
	content, err := os.ReadFile(filepath.Join(run+copiesSuffix, movedFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return slices.DeleteFunc(strings.Split(string(content), "\n"), func(path string) bool { return path == "" }), err
}

func removeCopies(run string) error {
	if err := os.RemoveAll(run + copiesSuffix); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// writeFixes diffs the reviewed freeze's copies against the working tree over both freezes' paths, so a path a fix
// returned to HEAD or deleted, which no freeze can name, still shows. A path only this freeze names was reviewed as
// HEAD held it.
func writeFixes(ctx context.Context, root string, run string, kept runCopies, paths []string, out string, staging string, writes []StatusWrite) (runFixes, error) {
	union := kept.paths()
	for _, path := range paths {
		if _, ok := kept.Present[path]; !ok {
			union = append(union, path)
		}
	}
	slices.Sort(union)
	if err := os.RemoveAll(staging); err != nil {
		return runFixes{}, err
	}
	defer func() { _ = os.RemoveAll(staging) }()
	if err := os.WriteFile(out, nil, 0o600); err != nil {
		return runFixes{}, err
	}
	var sizes measure
	fixes := runFixes{kind: fixWording}
	for _, path := range union {
		before, after := devNull, devNull
		baseline := filepath.Join(run+copiesSuffix, "tree", path)
		present, frozen := kept.Present[path]
		switch {
		case frozen && present:
			before = "a/" + path
			if err := copyFile(baseline, filepath.Join(staging, before)); err != nil {
				return runFixes{}, err
			}
		case !frozen:
			held, err := headCopy(ctx, root, path, filepath.Join(staging, "a", path))
			if err != nil {
				return runFixes{}, err
			}
			if held {
				before = "a/" + path
			}
		}
		current := filepath.Join(root, path)
		if fileOrLink(current) {
			after = "b/" + path
			if err := copyFile(current, filepath.Join(staging, after)); err != nil {
				return runFixes{}, err
			}
		}
		if before == devNull && after == devNull {
			continue
		}
		if before != devNull && after != devNull && sameBytes(filepath.Join(staging, before), filepath.Join(staging, after)) {
			continue
		}
		fixes.moved = append(fixes.moved, path)
		beforeSide, err := readSide(staging, before)
		if err != nil {
			return runFixes{}, err
		}
		afterSide, err := readSide(staging, after)
		if err != nil {
			return runFixes{}, err
		}
		if pathFixKind(path, beforeSide, afterSide, writes) == fixBehaviour {
			fixes.kind = fixBehaviour
		}
		if err := appendPair(ctx, staging, out, before, after, &sizes); err != nil {
			return runFixes{}, err
		}
	}
	sizes.count()
	fixes.lines = sizes.lines
	return fixes, nil
}
