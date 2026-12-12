package main

import (
	"bytes"
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nicolaspearson/claude-ephant/internal/archive"
	"github.com/nicolaspearson/claude-ephant/internal/notes"
	ledger "github.com/nicolaspearson/claude-ephant/internal/run"
)

func TestBackupCopiesNotesBeforePlans(t *testing.T) {
	// Notes copy with forgotten, at forgotten's place in the list.
	notesAt, plansAt := slices.Index(backupParts, "forgotten"), slices.Index(backupParts, "plans")
	require.NotEqual(t, -1, notesAt)
	require.NotEqual(t, -1, plansAt)
	require.Less(t, notesAt, plansAt, "ele plan done stores a plan's names before marking its note closed, so a note copied as closed has whatever names were stored in the plans copied after it")
}

func TestRunBackupCarriesARunARestoreReads(t *testing.T) {
	home := recallFixture(t)
	pinRunClock(t)
	seedRun(t, runTestID,
		ledger.Event{Kind: ledger.EventStart, Ref: runRef, Root: filepath.Join(home, "w", "corp", "gateway"), Spec: specPath},
		ledger.Event{Item: "add-endpoint", Kind: ledger.EventSpawn, Peer: "ele-" + runTestID + "-t1", Plan: "gateway/checkout-flow", Tab: "t1"},
		ledger.Event{Kind: ledger.EventBind, Session: "s1", Tab: "t1"},
	)
	target := filepath.Join(home, "backup")
	output, code := runCommand(t, "backup", target)
	require.Equal(t, 0, code, output)
	require.Contains(t, output, ", runs ")

	t.Setenv("ELE_HOME", target)
	stdout, stderr, code := runSplit(t, "run", "status", "--run", runTestID)
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Run "+runTestID+" of "+runRef+": manual, 1 tab live.\nTabs:\n- t1 gateway/checkout-flow add-endpoint: working, peer ele-"+runTestID+"-t1\n", stdout)
}

func TestRunBackupCopiesTheDataDirectoryAndTheIndex(t *testing.T) {
	home := recallFixture(t)
	data := filepath.Join(home, "data")
	writeFile(t, filepath.Join(data, "forgotten", "personal", "20261017-bbbbbb.md"), "a forgotten note\n")
	writeFile(t, filepath.Join(data, "hook-versions", "s1"), "2026-10-17T10:00:00Z\tv1.0.0\n")
	writeFile(t, filepath.Join(data, "notes", "personal", "20261017-aaaaaa.md"), "a note\n")
	writeFile(t, filepath.Join(data, "notes", "personal", "20261017-aaaaaa.md.123.tmp"), "half")
	writeFile(t, filepath.Join(data, "logs", "checkpoints.jsonl"), `{"scope":"diff"}`+"\n")
	writeFile(t, filepath.Join(data, "logs", "ticket-audits.jsonl"), `{"key":"k"}`+"\n")
	writeFile(t, filepath.Join(data, "logs", "ticket-audits.jsonl.lock"), "")
	writeFile(t, filepath.Join(data, "mining", "cache", "checkpoint-runs.jsonl"), "{}\n")
	writeFile(t, filepath.Join(data, "archive", "claude-mem", "observations.jsonl"), "retired\n")
	writeFile(t, filepath.Join(data, "runs", runTestID, "ended"), "")
	writeFile(t, filepath.Join(data, "runs", runTestID, "events.jsonl"), `{"at":"2026-12-11T10:00:00Z","kind":"start","spec":"s.md"}`+"\n"+`{"at":"2026-12-11T11:00:00Z","kind":"done"}`+"\n")
	writeFile(t, filepath.Join(data, "runs", runTestID, "events.jsonl.lock"), "")
	target := filepath.Join(home, "backups", "2026-10-17")

	output, code := runCommand(t, "backup", target)
	require.Equal(t, 0, code, output)

	for _, path := range []string{
		filepath.Join("forgotten", "personal", "20261017-bbbbbb.md"),
		filepath.Join("hook-versions", "s1"),
		filepath.Join("logs", "checkpoints.jsonl"),
		filepath.Join("logs", "ticket-audits.jsonl"),
		filepath.Join("mining", "cache", "checkpoint-runs.jsonl"),
		filepath.Join("notes", "personal", "20261017-aaaaaa.md"),
		"owner-map.json",
		filepath.Join("runs", runTestID, "ended"),
		filepath.Join("runs", runTestID, "events.jsonl"),
	} {
		want, err := os.ReadFile(filepath.Join(data, path))
		require.NoError(t, err)
		got, err := os.ReadFile(filepath.Join(target, path))
		require.NoError(t, err, path)
		require.Equal(t, string(want), string(got), path)
	}
	archived, err := filepath.Glob(filepath.Join(target, "archive", "transcripts", "*", "*", "*"))
	require.NoError(t, err)
	require.NotEmpty(t, archived)
	for _, path := range []string{
		filepath.Join("archive", "claude-mem", "observations.jsonl"),
		filepath.Join("archive", "transcripts", ".lock"),
		"last-sync",
		filepath.Join("logs", "ticket-audits.jsonl.lock"),
		filepath.Join("notes", "personal", "20261017-aaaaaa.md.123.tmp"),
		filepath.Join("runs", runTestID, "events.jsonl.lock"),
		"sync.log",
	} {
		require.NoFileExists(t, filepath.Join(target, path))
	}

	info, err := os.Stat(filepath.Join(target, "ele.db"))
	require.NoError(t, err)
	require.Equal(t, os.FileMode(0o600), info.Mode().Perm(), "the copy holds conversation text")
	db, err := sql.Open("sqlite", "file:"+filepath.Join(target, "ele.db")+"?mode=ro")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	var entries int
	require.NoError(t, db.QueryRow(`SELECT count(*) FROM entries`).Scan(&entries))
	require.Equal(t, 3, entries)
}

func TestRunBackupKeepsClosedPlansSoARestoreResolvesTheirEdges(t *testing.T) {
	home := recallFixture(t)
	gateway := filepath.Join(home, "w", "corp", "gateway")
	writeFile(t, filepath.Join(gateway, "build.md"), "---\nkind: plan\n---\n## Actions\n- [ ] commands: Commands\n")
	writeFile(t, filepath.Join(gateway, "other.md"), "---\nkind: plan\n---\n## Actions\n- [ ] wire: Wire\n  blocked: build/commands\n")
	t.Chdir(gateway)
	for _, path := range []string{"build.md", "other.md"} {
		output, code := runCommand(t, "plan", "start", path)
		require.Equal(t, 0, code, output)
	}
	output, code := runCommand(t, "plan", "done", "build.md")
	require.Equal(t, 0, code, output)
	require.NoError(t, os.Remove(filepath.Join(gateway, "build.md")))
	target := filepath.Join(home, "backup")
	output, code = runCommand(t, "backup", target)
	require.Equal(t, 0, code, output)

	t.Setenv("ELE_HOME", target)
	output, code = runCommand(t, "plan", "show", "other.md")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, "  blocked: build/commands\n  flag: blocker build/commands is in a closed plan and was never done\n")
}

func TestRunBackupLeavesOutImportOnceItIsGone(t *testing.T) {
	home := recallFixture(t)
	target := filepath.Join(home, "backup")

	output, code := runCommand(t, "backup", target)
	require.Equal(t, 0, code, output)
	require.NoDirExists(t, filepath.Join(target, "import"))
	require.FileExists(t, filepath.Join(target, "ele.db"))
}

func TestRunBackupRefusesANonRegularFile(t *testing.T) {
	home := recallFixture(t)
	link := filepath.Join(home, "data", "notes", "personal", "20261017-aaaaaa.md")
	require.NoError(t, os.MkdirAll(filepath.Dir(link), 0o700))
	require.NoError(t, os.Symlink(filepath.Join(home, "elsewhere.md"), link))
	target := filepath.Join(home, "backup")

	output, code := runCommand(t, "backup", target)
	require.Equal(t, 1, code, output)
	require.Equal(t, "ele: "+link+" is not a regular file; "+target+" is incomplete\n", output)
}

func TestRunBackupRefusesATargetItCannotOwn(t *testing.T) {
	home := recallFixture(t)
	checkout := filepath.Join(home, "w", "personal", "notes")
	occupied := filepath.Join(home, "occupied")
	writeFile(t, filepath.Join(occupied, "kept"), "kept")
	tests := []struct {
		name   string
		target string
	}{
		{name: "inside a git checkout", target: filepath.Join(checkout, "backup")},
		{name: "inside the data directory", target: filepath.Join(home, "data", "backup")},
		{name: "not empty", target: occupied},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			output, code := runCommand(t, "backup", test.target)
			require.Equal(t, 1, code, output)
			require.NoFileExists(t, filepath.Join(test.target, "ele.db"))
		})
	}
	kept, err := os.ReadFile(filepath.Join(occupied, "kept"))
	require.NoError(t, err)
	require.Equal(t, "kept", string(kept))
}

func TestRunBackupWaitsForEachLock(t *testing.T) {
	tests := []struct {
		directory string
		lock      func(string) (func(), error)
		name      string
	}{
		{directory: filepath.Join("archive", "transcripts"), lock: archive.Lock, name: "archive"},
		{directory: "forgotten", lock: notes.Lock, name: "forgotten notes"},
		{directory: filepath.Join("mining", "cache"), lock: archive.Lock, name: "mining cache"},
		{directory: "notes", lock: notes.Lock, name: "notes"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			home := recallFixture(t)
			target := filepath.Join(home, "backup")
			for _, tree := range []string{"forgotten", "notes", test.directory} {
				writeFile(t, filepath.Join(home, "data", tree, "personal", "20261017-aaaaaa.md"), "a note\n")
			}
			unlock, err := test.lock(filepath.Join(home, "data", test.directory))
			require.NoError(t, err)

			done := make(chan int, 1)
			go func() {
				var output bytes.Buffer
				done <- run(context.Background(), []string{"backup", target}, &output, &output)
			}()
			select {
			case <-done:
				t.Fatal("backup finished while another writer held the lock")
			case <-time.After(300 * time.Millisecond):
			}
			require.NoFileExists(t, filepath.Join(target, "ele.db"))
			require.NoDirExists(t, filepath.Join(target, "forgotten"), "both note trees copy under both locks, or a forget between them loses its note")
			unlock()
			require.Equal(t, 0, <-done)
			require.FileExists(t, filepath.Join(target, "ele.db"))
		})
	}
}
