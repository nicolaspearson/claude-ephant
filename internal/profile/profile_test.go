package profile

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nicolaspearson/claude-ephant/internal/harness"
)

func TestCurrentNamesAProfileWhoseNameIsTakenByItsPath(t *testing.T) {
	home := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(home, ".claude-hyve", "projects"), 0o700))
	skippedFolder := filepath.Join(t.TempDir(), ".claude-hyve")
	require.NoError(t, os.MkdirAll(filepath.Join(skippedFolder, "projects"), 0o700))
	emptyFolder := filepath.Join(t.TempDir(), ".claude-hyve")
	require.NoError(t, os.MkdirAll(emptyFolder, 0o700))

	_, skipped, err := Discover(home, environment("CLAUDE_CONFIG_DIR", skippedFolder))
	require.NoError(t, err)
	require.Len(t, skipped, 1)
	require.Equal(t, skippedFolder, Current(home, environment("CLAUDE_CONFIG_DIR", skippedFolder)))
	_, skipped, err = Discover(home, environment("CLAUDE_CONFIG_DIR", emptyFolder))
	require.NoError(t, err)
	require.Empty(t, skipped)
	require.Equal(t, emptyFolder, Current(home, environment("CLAUDE_CONFIG_DIR", emptyFolder)))
}

func TestCurrentNamesARelativeProfileAsDiscoverDoes(t *testing.T) {
	scratch := filepath.Join(t.TempDir(), "scratch")
	require.NoError(t, os.MkdirAll(filepath.Join(scratch, "projects"), 0o700))
	t.Chdir(scratch)
	home := t.TempDir()

	roots, _, err := Discover(home, environment("CLAUDE_CONFIG_DIR", "."))
	require.NoError(t, err)
	require.Len(t, roots, 1)
	require.Equal(t, "scratch", roots[0].Name)
	require.Equal(t, "scratch", Current(home, environment("CLAUDE_CONFIG_DIR", ".")))
}

func TestCurrentNamesASymlinkedProfileAsDiscoverDoes(t *testing.T) {
	home := t.TempDir()
	store := filepath.Join(t.TempDir(), "claude-store")
	require.NoError(t, os.MkdirAll(filepath.Join(store, "projects"), 0o700))
	require.NoError(t, os.Symlink(store, filepath.Join(home, ".claude-hyve")))
	link := filepath.Join(t.TempDir(), "link")
	require.NoError(t, os.Symlink(filepath.Join(home, ".claude-hyve"), link))

	for _, configDirectory := range []string{filepath.Join(home, ".claude-hyve"), link, store} {
		roots, skipped, err := Discover(home, environment("CLAUDE_CONFIG_DIR", configDirectory))
		require.NoError(t, err)
		require.Empty(t, skipped, configDirectory)
		require.Equal(t, []Root{claudeRoot(filepath.Join(home, ".claude-hyve"), "hyve")}, roots, configDirectory)
		require.Equal(t, "hyve", Current(home, environment("CLAUDE_CONFIG_DIR", configDirectory)), configDirectory)
	}
}

func TestCurrentNamesTheOmpProfileHoldingTheRunningSession(t *testing.T) {
	home := t.TempDir()
	sessions := filepath.Join(home, ".omp", "profiles", "work", "agent", "sessions")
	require.NoError(t, os.MkdirAll(filepath.Join(sessions, "b"), 0o700))
	require.NoError(t, os.MkdirAll(filepath.Join(home, ".omp", "agent", "sessions"), 0o700))
	file := filepath.Join(sessions, "b", "2026-12-08T12-05-16-796Z_s.jsonl")
	require.NoError(t, os.WriteFile(file, nil, 0o600))

	require.Equal(t, "omp-work", Current(home, environment("PI_SESSION_ID", "s", "PI_SESSION_FILE", file)))
	require.Equal(t, "omp", Current(home, environment("PI_SESSION_ID", "s", "PI_SESSION_FILE", filepath.Join(home, "elsewhere.jsonl"))))
	require.Equal(t, "claude", Current(home, environment("PI_SESSION_ID", "s", "PI_SESSION_FILE", file, "CLAUDE_CODE_SESSION_ID", "c")))
}

func TestCurrentNamesTheProfileFromItsDirectory(t *testing.T) {
	home := t.TempDir()
	require.Equal(t, "claude", Current(home, environment("CLAUDE_CONFIG_DIR", "")))
	require.Equal(t, "claude", Current(home, environment("CLAUDE_CONFIG_DIR", "/Users/me/.claude")))
	require.Equal(t, "corp", Current(home, environment("CLAUDE_CONFIG_DIR", "/Users/me/.claude-corp/")))
}

func TestDiscoverAddsTheConfigDirectoryOutsideHome(t *testing.T) {
	home := t.TempDir()
	outside := filepath.Join(t.TempDir(), "scratch")
	for _, directory := range []string{filepath.Join(home, ".claude", "projects"), filepath.Join(outside, "projects")} {
		require.NoError(t, os.MkdirAll(directory, 0o700))
	}

	roots, skipped, err := Discover(home, environment("CLAUDE_CONFIG_DIR", outside+"/"))
	require.NoError(t, err)
	require.Empty(t, skipped)
	require.Equal(t, []Root{
		claudeRoot(filepath.Join(home, ".claude"), "claude"),
		claudeRoot(outside, "scratch"),
	}, roots)
}

func TestDiscoverDropsAnOmpSessionsFolderAnotherAlreadyReaches(t *testing.T) {
	home := t.TempDir()
	sessions := filepath.Join(home, ".omp", "agent", "sessions")
	require.NoError(t, os.MkdirAll(sessions, 0o700))
	require.NoError(t, os.MkdirAll(filepath.Join(home, ".local", "share", "omp"), 0o700))
	require.NoError(t, os.Symlink(sessions, filepath.Join(home, ".local", "share", "omp", "sessions")))

	roots, skipped, err := Discover(home, environment())
	require.NoError(t, err)
	require.Empty(t, skipped)
	require.Equal(t, []Root{ompRoot(filepath.Join(home, ".omp"), "omp", sessions)}, roots)
}

func TestDiscoverIgnoresAConfigDirectoryWithoutProjects(t *testing.T) {
	home := t.TempDir()
	empty := t.TempDir()

	for _, configDirectory := range []string{empty, filepath.Join(empty, "missing")} {
		roots, skipped, err := Discover(home, environment("CLAUDE_CONFIG_DIR", configDirectory))
		require.NoError(t, err)
		require.Empty(t, skipped)
		require.Empty(t, roots)
	}
}

func TestDiscoverJoinsAnAbsoluteOmpConfigDirectoryUnderHome(t *testing.T) {
	home := t.TempDir()
	base := filepath.Join(home, "alt")
	require.NoError(t, os.MkdirAll(filepath.Join(base, "agent", "sessions"), 0o700))

	roots, _, err := Discover(home, environment("PI_CONFIG_DIR", "/alt"))
	require.NoError(t, err)
	require.Equal(t, []Root{ompRoot(base, "omp", filepath.Join(base, "agent", "sessions"))}, roots)
}

func TestDiscoverKeepsAClaudeProfileNamedOmp(t *testing.T) {
	home := t.TempDir()
	for _, directory := range []string{".claude-omp/projects", ".omp/agent/sessions"} {
		require.NoError(t, os.MkdirAll(filepath.Join(home, directory), 0o700))
	}

	roots, skipped, err := Discover(home, environment())
	require.NoError(t, err)
	require.Equal(t, []Root{claudeRoot(filepath.Join(home, ".claude-omp"), "omp")}, roots)
	require.Equal(t, []string{"profile " + filepath.Join(home, ".omp", "agent", "sessions") + ": its name omp is taken by " + filepath.Join(home, ".claude-omp")}, skipped)
}

func TestDiscoverListsAConfigDirectoryInHomeOnce(t *testing.T) {
	home := t.TempDir()
	require.NoError(t, os.MkdirAll(filepath.Join(home, ".claude-corp", "projects"), 0o700))
	alias := filepath.Join(t.TempDir(), ".claude-corp")
	require.NoError(t, os.Symlink(filepath.Join(home, ".claude-corp"), alias))

	for _, configDirectory := range []string{filepath.Join(home, ".claude-corp"), alias} {
		roots, skipped, err := Discover(home, environment("CLAUDE_CONFIG_DIR", configDirectory))
		require.NoError(t, err)
		require.Empty(t, skipped)
		require.Equal(t, []Root{claudeRoot(filepath.Join(home, ".claude-corp"), "corp")}, roots)
	}
}

func TestDiscoverListsAConfigDirectoryOnceWhenAnotherProfileSharesItsName(t *testing.T) {
	home := t.TempDir()
	for _, directory := range []string{".claude/projects", ".claude-/projects"} {
		require.NoError(t, os.MkdirAll(filepath.Join(home, directory), 0o700))
	}

	roots, skipped, err := Discover(home, environment("CLAUDE_CONFIG_DIR", filepath.Join(home, ".claude")))
	require.NoError(t, err)
	require.Equal(t, []Root{claudeRoot(filepath.Join(home, ".claude"), "claude")}, roots)
	require.Equal(t, []string{"profile " + filepath.Join(home, ".claude-") + ": its name claude is taken by " + filepath.Join(home, ".claude")}, skipped)
}

func TestDiscoverListsALinkedProfileOnceUnderItsRealPath(t *testing.T) {
	home := t.TempDir()
	for _, directory := range []string{".claude/projects", ".claude-main/projects"} {
		require.NoError(t, os.MkdirAll(filepath.Join(home, directory), 0o700))
	}
	require.NoError(t, os.Symlink(filepath.Join(home, ".claude"), filepath.Join(home, ".claude-work")))
	require.NoError(t, os.Symlink(filepath.Join(home, ".claude-main"), filepath.Join(home, ".claude-alias")))

	roots, skipped, err := Discover(home, environment("CLAUDE_CONFIG_DIR", ""))
	require.NoError(t, err)
	require.Empty(t, skipped, "a link is the same profile, not a skip")
	require.Equal(t, []Root{
		claudeRoot(filepath.Join(home, ".claude"), "claude"),
		claudeRoot(filepath.Join(home, ".claude-main"), "main"),
	}, roots)
	require.Equal(t, "claude", Current(home, environment("CLAUDE_CONFIG_DIR", filepath.Join(home, ".claude-work"))))
	require.Equal(t, "main", Current(home, environment("CLAUDE_CONFIG_DIR", filepath.Join(home, ".claude-alias"))))
}

func TestDiscoverListsEachOmpSessionsFolder(t *testing.T) {
	home := t.TempDir()
	xdg := filepath.Join(t.TempDir(), "data")
	agent := filepath.Join(t.TempDir(), "agentdir")
	base := filepath.Join(home, ".omp-alt")
	for _, directory := range []string{
		filepath.Join(base, "agent", "sessions"),
		filepath.Join(base, "profiles", "work", "agent", "sessions"),
		filepath.Join(base, "profiles", "empty"),
		filepath.Join(xdg, "omp", "sessions"),
		filepath.Join(xdg, "omp", "profiles", "p", "sessions"),
		filepath.Join(agent, "sessions"),
	} {
		require.NoError(t, os.MkdirAll(directory, 0o700))
	}

	roots, skipped, err := Discover(home, environment("PI_CONFIG_DIR", ".omp-alt", "XDG_DATA_HOME", xdg, "PI_CODING_AGENT_DIR", agent))
	require.NoError(t, err)
	require.Empty(t, skipped)
	require.Equal(t, []Root{
		ompRoot(base, "omp", filepath.Join(base, "agent", "sessions")),
		ompRoot(base, "omp-agentdir", filepath.Join(agent, "sessions")),
		ompRoot(filepath.Join(base, "profiles", "work"), "omp-work", filepath.Join(base, "profiles", "work", "agent", "sessions")),
		ompRoot(filepath.Join(xdg, "omp"), "omp-xdg", filepath.Join(xdg, "omp", "sessions")),
		ompRoot(filepath.Join(xdg, "omp", "profiles", "p"), "omp-xdg-p", filepath.Join(xdg, "omp", "profiles", "p", "sessions")),
	}, roots)
}

func TestDiscoverNamesProfilesByDirectory(t *testing.T) {
	home := t.TempDir()
	for _, directory := range []string{".claude/projects", ".claude-corp/projects", ".claude-cache", ".claude-notes/projects-not"} {
		require.NoError(t, os.MkdirAll(filepath.Join(home, directory), 0o700))
	}
	require.NoError(t, os.WriteFile(filepath.Join(home, ".claude-backup.json"), []byte("{}"), 0o600))

	roots, skipped, err := Discover(home, environment("CLAUDE_CONFIG_DIR", ""))
	require.NoError(t, err)
	require.Empty(t, skipped)
	require.Equal(t, []Root{
		claudeRoot(filepath.Join(home, ".claude"), "claude"),
		claudeRoot(filepath.Join(home, ".claude-corp"), "corp"),
	}, roots)
}

func TestDiscoverReadsAHomeHoldingGlobCharacters(t *testing.T) {
	home := filepath.Join(t.TempDir(), "a[b*")
	require.NoError(t, os.MkdirAll(filepath.Join(home, ".claude-corp", "projects"), 0o700))

	roots, _, err := Discover(home, environment("CLAUDE_CONFIG_DIR", ""))
	require.NoError(t, err)
	require.Equal(t, []Root{claudeRoot(filepath.Join(home, ".claude-corp"), "corp")}, roots)

	roots, _, err = Discover(filepath.Join(t.TempDir(), "missing"), environment("CLAUDE_CONFIG_DIR", ""))
	require.NoError(t, err)
	require.Empty(t, roots)
}

func TestDiscoverSkipsAConfigDirectoryWhoseNameIsTaken(t *testing.T) {
	home := t.TempDir()
	elsewhere := filepath.Join(t.TempDir(), ".claude-corp")
	for _, directory := range []string{filepath.Join(home, ".claude-corp", "projects"), filepath.Join(elsewhere, "projects")} {
		require.NoError(t, os.MkdirAll(directory, 0o700))
	}

	roots, skipped, err := Discover(home, environment("CLAUDE_CONFIG_DIR", elsewhere))
	require.NoError(t, err)
	require.Equal(t, []Root{claudeRoot(filepath.Join(home, ".claude-corp"), "corp")}, roots)
	require.Equal(t, []string{"profile " + elsewhere + ": its name corp is taken by " + filepath.Join(home, ".claude-corp")}, skipped)
}

func TestDiscoverSkipsAHomeProfileWhoseNameIsTaken(t *testing.T) {
	home := t.TempDir()
	for _, directory := range []string{".claude/projects", ".claude-/projects", ".claude-claude/projects"} {
		require.NoError(t, os.MkdirAll(filepath.Join(home, directory), 0o700))
	}

	roots, skipped, err := Discover(home, environment("CLAUDE_CONFIG_DIR", ""))
	require.NoError(t, err)
	require.Equal(t, []Root{claudeRoot(filepath.Join(home, ".claude"), "claude")}, roots)
	require.Equal(t, []string{
		"profile " + filepath.Join(home, ".claude-") + ": its name claude is taken by " + filepath.Join(home, ".claude"),
		"profile " + filepath.Join(home, ".claude-claude") + ": its name claude is taken by " + filepath.Join(home, ".claude"),
	}, skipped)
}

func claudeRoot(directory string, name string) Root {
	return Root{Directory: directory, Harness: harness.Claude, Name: name, Transcripts: filepath.Join(directory, "projects")}
}

// environment is a getenv over key, value pairs.
func environment(pairs ...string) func(string) string {
	values := map[string]string{}
	for at := 0; at+1 < len(pairs); at += 2 {
		values[pairs[at]] = pairs[at+1]
	}
	return func(key string) string { return values[key] }
}

func ompRoot(directory string, name string, transcripts string) Root {
	return Root{Directory: directory, Harness: harness.Omp, Name: name, Transcripts: transcripts}
}
