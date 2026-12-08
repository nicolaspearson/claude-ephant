package profile

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"github.com/nicolaspearson/claude-ephant/internal/harness"
)

type Root struct {
	// Claude Code: the config folder; omp: the data root holding plugins/.
	Directory string
	Harness   string
	Name      string
	// What sync archives: <Directory>/projects for Claude Code; the sessions folder for omp.
	Transcripts string
}

func Current(home string, getenv func(string) string) string {
	if harness.Current(getenv) == harness.Omp {
		return currentOmp(home, getenv)
	}
	configDirectory := getenv("CLAUDE_CONFIG_DIR")
	if configDirectory == "" {
		return "claude"
	}
	// Abs fails only without a working directory; the raw value still names it.
	if directory, err := filepath.Abs(configDirectory); err == nil {
		configDirectory = directory
	}
	name := nameOf(configDirectory)
	if home == "" {
		return name
	}
	roots, _, err := Discover(home, getenv)
	if err != nil {
		return name
	}
	resolved, resolveErr := filepath.EvalSymlinks(configDirectory)
	for _, root := range roots {
		if rootReal, err := filepath.EvalSymlinks(root.Directory); root.Harness == harness.Claude && resolveErr == nil && err == nil && rootReal == resolved {
			return root.Name
		}
	}
	// Name held by another profile, skipped or not; the path tells them apart.
	for _, root := range roots {
		if root.Name == name {
			return configDirectory
		}
	}
	return name
}

// currentOmp is the omp profile whose sessions folder holds the running session's file.
func currentOmp(home string, getenv func(string) string) string {
	file, err := filepath.EvalSymlinks(getenv("PI_SESSION_FILE"))
	if err != nil || home == "" {
		return "omp"
	}
	roots, _, err := Discover(home, getenv)
	if err != nil {
		return "omp"
	}
	for _, root := range roots {
		transcripts, err := filepath.EvalSymlinks(root.Transcripts)
		if root.Harness == harness.Omp && err == nil && strings.HasPrefix(file, transcripts+string(filepath.Separator)) {
			return root.Name
		}
	}
	return "omp"
}

func Discover(home string, getenv func(string) string) ([]Root, []string, error) {
	configDirectory := getenv("CLAUDE_CONFIG_DIR")
	entries, err := os.ReadDir(home)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, nil, fmt.Errorf("discover profiles: %w", err)
	}
	// ~/.claude first: it keeps its name and its real path against a link or a name clash.
	candidates := []string{filepath.Join(home, ".claude")}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".claude-") {
			candidates = append(candidates, filepath.Join(home, entry.Name()))
		}
	}
	var roots []Root
	realPaths := map[string]int{}
	for _, directory := range candidates {
		holds, err := holdsProjects(directory)
		if err != nil {
			return nil, nil, fmt.Errorf("discover profiles: %w", err)
		}
		if !holds {
			continue
		}
		resolved, err := filepath.EvalSymlinks(directory)
		if err != nil {
			return nil, nil, fmt.Errorf("discover profiles: %w", err)
		}
		kept, seen := realPaths[resolved]
		switch {
		case !seen:
			realPaths[resolved] = len(roots)
			roots = append(roots, Root{Directory: directory})
		case roots[kept].Directory != candidates[0] && !isSymlink(directory):
			roots[kept].Directory = directory
		}
	}
	var skipped []string
	named := roots[:0]
	for _, root := range roots {
		root.Harness, root.Name, root.Transcripts = harness.Claude, nameOf(root.Directory), filepath.Join(root.Directory, "projects")
		if taken := slices.IndexFunc(named, func(other Root) bool { return other.Name == root.Name }); taken >= 0 {
			skipped = append(skipped, fmt.Sprintf("profile %s: its name %s is taken by %s", root.Directory, root.Name, named[taken].Directory))
			continue
		}
		named = append(named, root)
	}
	roots = named
	if configDirectory != "" {
		root, reason, err := configRoot(roots, configDirectory)
		if err != nil {
			return nil, nil, fmt.Errorf("discover profiles: %w", err)
		}
		if root != nil {
			roots = append(roots, *root)
		}
		if reason != "" {
			skipped = append(skipped, reason)
		}
	}
	roots, skipped = ompRoots(home, getenv, roots, skipped)
	sort.Slice(roots, func(i, j int) bool { return roots[i].Name < roots[j].Name })
	return roots, skipped, nil
}

// ompRoots appends each omp sessions folder that exists, under a name fixed per folder: the archive keys a file by it.
// A folder another candidate already reaches, or under a name already held, is left out.
func ompRoots(home string, getenv func(string) string, roots []Root, skipped []string) ([]Root, []string) {
	base := filepath.Join(home, ".omp")
	if configured := getenv("PI_CONFIG_DIR"); filepath.IsAbs(configured) {
		base = configured
	} else if configured != "" {
		base = filepath.Join(home, configured)
	}
	xdg := getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(xdg) {
		xdg = filepath.Join(home, ".local", "share")
	}
	xdg = filepath.Join(xdg, "omp")
	candidates := []Root{{Directory: base, Name: "omp", Transcripts: filepath.Join(base, "agent", "sessions")}}
	for _, profile := range subdirectories(filepath.Join(base, "profiles")) {
		directory := filepath.Join(base, "profiles", profile)
		candidates = append(candidates, Root{Directory: directory, Name: "omp-" + profile, Transcripts: filepath.Join(directory, "agent", "sessions")})
	}
	candidates = append(candidates, Root{Directory: xdg, Name: "omp-xdg", Transcripts: filepath.Join(xdg, "sessions")})
	for _, profile := range subdirectories(filepath.Join(xdg, "profiles")) {
		directory := filepath.Join(xdg, "profiles", profile)
		candidates = append(candidates, Root{Directory: directory, Name: "omp-xdg-" + profile, Transcripts: filepath.Join(directory, "sessions")})
	}
	if agent := getenv("PI_CODING_AGENT_DIR"); agent != "" {
		candidates = append(candidates, Root{Directory: base, Name: "omp-" + filepath.Base(agent), Transcripts: filepath.Join(agent, "sessions")})
	}
	var seen []string
	for _, candidate := range candidates {
		if !isDirectory(candidate.Transcripts) {
			continue
		}
		resolved, err := filepath.EvalSymlinks(candidate.Transcripts)
		if err != nil || slices.Contains(seen, resolved) {
			continue
		}
		seen = append(seen, resolved)
		if taken := slices.IndexFunc(roots, func(other Root) bool { return other.Name == candidate.Name }); taken >= 0 {
			skipped = append(skipped, fmt.Sprintf("profile %s: its name %s is taken by %s", candidate.Transcripts, candidate.Name, roots[taken].Directory))
			continue
		}
		candidate.Harness = harness.Omp
		roots = append(roots, candidate)
	}
	return roots, skipped
}

// The archive keys a file by profile name, so a second directory under a taken name would share another's tree.
func configRoot(roots []Root, configDirectory string) (*Root, string, error) {
	directory, err := filepath.Abs(configDirectory)
	if err != nil {
		return nil, "", err
	}
	holds, err := holdsProjects(directory)
	if err != nil || !holds {
		return nil, "", err
	}
	resolved, err := filepath.EvalSymlinks(directory)
	if err != nil {
		return nil, "", err
	}
	for _, root := range roots {
		rootReal, err := filepath.EvalSymlinks(root.Directory)
		if err != nil {
			return nil, "", err
		}
		if rootReal == resolved {
			return nil, "", nil
		}
	}
	name := nameOf(directory)
	for _, root := range roots {
		if root.Name == name {
			return nil, fmt.Sprintf("profile %s: its name %s is taken by %s", directory, name, root.Directory), nil
		}
	}
	return &Root{Directory: directory, Harness: harness.Claude, Name: name, Transcripts: filepath.Join(directory, "projects")}, "", nil
}

func holdsProjects(directory string) (bool, error) {
	if !isDirectory(directory) {
		return false, nil
	}
	info, err := os.Stat(filepath.Join(directory, "projects"))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return info.IsDir(), nil
}

func isDirectory(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func isSymlink(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode()&fs.ModeSymlink != 0
}

func subdirectories(directory string) []string {
	entries, _ := os.ReadDir(directory)
	var names []string
	for _, entry := range entries {
		if isDirectory(filepath.Join(directory, entry.Name())) {
			names = append(names, entry.Name())
		}
	}
	return names
}

func nameOf(directory string) string {
	name := strings.TrimPrefix(strings.TrimPrefix(filepath.Base(directory), ".claude"), "-")
	if name == "" {
		return "claude"
	}
	return name
}
