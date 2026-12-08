package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nicolaspearson/claude-ephant/internal/notes"
)

var convertedLine = regexp.MustCompile(`(?m)^- (\S+) became reminder (\S+), due (\S+)$`)

func TestRunReminderConvertCandidatesCountsNoSnoozeAsAConversion(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	t.Setenv("CLAUDE_CODE_SESSION_ID", "")
	directory := filepath.Join(home, "data", "notes")
	for _, note := range []notes.Note{
		{Body: "Plan candidate: snoozed idea.", Date: "2026-10-01", ID: "20261001-s00001", Kind: notes.KindQuestion, Owner: "corp", Project: "gateway", Scope: notes.ScopeProject, Time: "2026-10-01T09:00:00Z"},
		{Body: "Plan candidate: waiting idea.", Date: "2026-10-02", ID: "20261002-w00001", Kind: notes.KindQuestion, Owner: "corp", Project: "gateway", Scope: notes.ScopeProject, Time: "2026-10-02T09:00:00Z"},
	} {
		_, err := notes.Write(directory, note)
		require.NoError(t, err)
	}
	output, code := runCommand(t, "reminder", "snooze", "20261001-s00001", "2099-06-01")
	require.Equal(t, 0, code, output)

	output, code = runCommand(t, "reminder", "convert-candidates")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, "corp · gateway:\n- 20261002-w00001 due "+time.Now().Format(time.DateOnly)+", since 2026-10-02: Plan candidate: waiting idea.\n")
}

func TestRunReminderConvertCandidatesNamesWhatAFailureLeft(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	directory := filepath.Join(home, "data", "notes")
	for _, note := range []notes.Note{
		{Body: "Plan candidate: corp idea.", Date: "2026-10-01", ID: "20261001-c00001", Kind: notes.KindQuestion, Owner: "corp", Project: "gateway", Scope: notes.ScopeProject},
		{Body: "Plan candidate: personal idea.", Date: "2026-10-02", ID: "20261002-p00001", Kind: notes.KindQuestion, Owner: "personal", Project: "notes", Scope: notes.ScopeProject},
		{Body: "Plan candidate: another personal idea.", Date: "2026-10-03", ID: "20261003-p00002", Kind: notes.KindQuestion, Owner: "personal", Project: "notes", Scope: notes.ScopeProject},
	} {
		_, err := notes.Write(directory, note)
		require.NoError(t, err)
	}
	blocked := filepath.Join(directory, "personal")
	require.NoError(t, os.Chmod(blocked, 0o500))
	t.Cleanup(func() { _ = os.Chmod(blocked, 0o700) })

	output, code := runCommand(t, "reminder", "convert-candidates", "--all", "--apply")
	require.Equal(t, 1, code, output)
	require.True(t, strings.HasPrefix(output, "Converted 1 of 3 plan candidates of corp, personal and everywhere to reminders:\ncorp · gateway:\n- 20261001-c00001 became reminder "), output)
	require.Contains(t, output, "permission denied")
	require.True(t, strings.HasSuffix(output, "; 2 plan candidates left as questions: 20261002-p00001, 20261003-p00002; the same command converts them\n"), output)

	require.NoError(t, os.Chmod(blocked, 0o700))
	output, code = runCommand(t, "reminder", "convert-candidates", "--all")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, "Would convert 2 plan candidates of corp, personal and everywhere")
	require.NotContains(t, output, "20261001-c00001")
}

func TestRunReminderConvertCandidatesRefusesBadFlags(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	tests := []struct {
		args   []string
		code   int
		output string
	}{
		{args: []string{"--all", "--owner", "corp"}, code: 2, output: "ele: pass --all or --owner, not both\n"},
		{args: []string{"--owner", "nobody"}, code: 2, output: "ele: unknown owner \"nobody\"; owner-map.json lists corp, personal\n"},
	}
	for _, test := range tests {
		output, code := runCommand(t, append([]string{"reminder", "convert-candidates"}, test.args...)...)
		require.Equal(t, test.code, code, output)
		require.Equal(t, test.output, output)
	}
	output, code := runCommand(t, "reminder", "convert-candidates", "extra")
	require.Equal(t, 2, code, output)
}

func TestRunReminderConvertCandidatesStaggersEachGroupAndKeepsTheWords(t *testing.T) {
	home := recallFixture(t)
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	directory := filepath.Join(home, "data", "notes")
	write := func(note notes.Note) notes.Note {
		t.Helper()
		_, err := notes.Write(directory, note)
		require.NoError(t, err)
		return note
	}
	question := func(owner string, id string, project string, scope string, body string) notes.Note {
		date := id[0:4] + "-" + id[4:6] + "-" + id[6:8]
		return write(notes.Note{Body: body, Date: date, ID: id, Kind: notes.KindQuestion, Owner: owner, Profile: "work", Project: project, Scope: scope, Session: "s" + id[9:], Time: date + "T09:00:00Z"})
	}
	merged := question("corp", "20260915-o00001", "gateway", notes.ScopeProject, "Plan candidate: an older idea.")
	var gateway []notes.Note
	for day := 1; day <= 7; day++ {
		id := "2026100" + string(rune('0'+day)) + "-g0000" + string(rune('0'+day))
		gateway = append(gateway, question("corp", id, "gateway", notes.ScopeProject, "Plan candidate: gateway   idea "+string(rune('0'+day))+"."))
	}
	gateway[0].Supersedes = []string{merged.ID}
	require.NoError(t, os.Remove(filepath.Join(directory, "corp", gateway[0].ID+".md")))
	write(gateway[0])
	billing := question("corp", "20261003-b00001", "billing", notes.ScopeProject, "Plan candidate: billing idea.")
	global := question("corp", "20261002-x00001", "gateway", notes.ScopeGlobal, "Plan candidate: corp-wide idea.")
	everywhere := question(notes.OwnerEverywhere, "20261004-e00001", "", notes.ScopeEverywhere, "Plan candidate: everywhere idea.")
	personal := question("personal", "20261001-p00001", "notes", notes.ScopeProject, "Plan candidate: personal idea.")
	question("corp", "20261001-n00001", "gateway", notes.ScopeProject, "Should the gateway log less?")
	dated := write(notes.Note{Body: "Plan candidate: already dated.", Date: "2026-10-01", Due: "2026-12-30", ID: "20261001-d00001", Kind: notes.KindReminder, Owner: "corp", Project: "gateway", Scope: notes.ScopeProject})

	now := time.Now()
	day := func(offset int) string { return now.AddDate(0, 0, offset).Format(time.DateOnly) }
	planned := func(note notes.Note, due string) string {
		return "- " + note.ID + " due " + due + ", since " + note.Date + ": " + strings.Join(strings.Fields(note.Body), " ") + "\n"
	}
	countFiles := func() int {
		t.Helper()
		count := 0
		require.NoError(t, filepath.WalkDir(directory, func(_ string, entry os.DirEntry, err error) error {
			if err == nil && !entry.IsDir() {
				count++
			}
			return err
		}))
		return count
	}

	before := countFiles()
	output, code := runCommand(t, "reminder", "convert-candidates")
	require.Equal(t, 0, code, output)
	require.Equal(t, "Would convert 10 plan candidates of corp and everywhere to reminders, oldest first, 5 due a week in each group from today, or a week after its earlier conversions' latest due if later:\n"+
		"corp · billing:\n"+planned(billing, day(0))+
		"corp · gateway:\n"+planned(notes.Note{Body: gateway[0].Body, Date: merged.Date, ID: gateway[0].ID}, day(0))+
		planned(gateway[1], day(0))+planned(gateway[2], day(0))+planned(gateway[3], day(0))+planned(gateway[4], day(0))+
		planned(gateway[5], day(7))+planned(gateway[6], day(7))+
		"corp, project-less:\n"+planned(global, day(0))+
		"everywhere:\n"+planned(everywhere, day(0))+
		"Nothing written; --apply writes them, and ele forget <id> on a written reminder brings its question back.\n", output)
	require.Equal(t, before, countFiles())

	output, code = runCommand(t, "reminder", "convert-candidates", "--apply")
	require.Equal(t, 0, code, output)
	require.True(t, strings.HasPrefix(output, "Converted 10 plan candidates of corp and everywhere to reminders:\ncorp · billing:\n"), output)
	require.True(t, strings.HasSuffix(output, "ele forget <id> on one of these reminders brings its question back.\n"), output)
	sources := map[string]notes.Note{billing.ID: billing, global.ID: global, everywhere.ID: everywhere}
	for _, note := range gateway {
		sources[note.ID] = note
	}
	wantDue := map[string]string{gateway[5].ID: day(7), gateway[6].ID: day(7)}
	written := map[string]string{}
	matches := convertedLine.FindAllStringSubmatch(output, -1)
	require.Len(t, matches, 10, output)
	for _, match := range matches {
		source, ok := sources[match[1]]
		require.True(t, ok, match[0])
		due := day(0)
		if wanted, ok := wantDue[source.ID]; ok {
			due = wanted
		}
		require.Equal(t, due, match[3], match[0])
		path := filepath.Join(directory, source.Owner, match[2]+".md")
		content, err := os.ReadFile(path)
		require.NoError(t, err)
		note, err := notes.Parse(path, content)
		require.NoError(t, err)
		require.Equal(t, notes.Note{Body: source.Body, Date: source.Date, Due: due, ID: match[2], Kind: notes.KindReminder, Owner: source.Owner, Profile: source.Profile, Project: source.Project, Scope: source.Scope, Session: source.Session, Supersedes: []string{source.ID}, Time: source.Time}, note)
		written[source.ID] = match[2]
	}

	output, code = runCommand(t, "context")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, "- due "+day(0)+", reminder "+written[gateway[0].ID]+": since "+merged.Date+", 0 snoozes: Plan candidate: gateway idea 1.\n")
	require.Contains(t, output, "reminder "+dated.ID)

	output, code = runCommand(t, "forget", written[gateway[6].ID])
	require.Equal(t, 0, code, output)
	output, code = runCommand(t, "reminder", "convert-candidates", "--all")
	require.Equal(t, 0, code, output)
	require.Equal(t, "Would convert 2 plan candidates of corp, personal and everywhere to reminders, oldest first, 5 due a week in each group from today, or a week after its earlier conversions' latest due if later:\n"+
		"corp · gateway:\n"+planned(gateway[6], day(14))+
		"personal · notes:\n"+planned(personal, day(0))+
		"Nothing written; --apply writes them, and ele forget <id> on a written reminder brings its question back.\n", output)

	output, code = runCommand(t, "reminder", "convert-candidates", "--owner", "personal", "--apply")
	require.Equal(t, 0, code, output)
	matches = convertedLine.FindAllStringSubmatch(output, -1)
	require.Len(t, matches, 1, output)
	require.Equal(t, []string{personal.ID, day(0)}, []string{matches[0][1], matches[0][3]})
	require.FileExists(t, filepath.Join(directory, "personal", matches[0][2]+".md"))

	output, code = runCommand(t, "reminder", "convert-candidates", "--all", "--apply")
	require.Equal(t, 0, code, output)
	require.True(t, strings.HasPrefix(output, "Converted 1 plan candidate of corp, personal and everywhere to reminders:\ncorp · gateway:\n"), output)
	matches = convertedLine.FindAllStringSubmatch(output, -1)
	require.Len(t, matches, 1, output)
	require.Equal(t, []string{gateway[6].ID, day(14)}, []string{matches[0][1], matches[0][3]})

	output, code = runCommand(t, "reminder", "convert-candidates", "--owner", "personal")
	require.Equal(t, 0, code, output)
	require.Equal(t, "ele has no plan candidates saved as questions for personal and everywhere; nothing to convert.\n", output)
}
