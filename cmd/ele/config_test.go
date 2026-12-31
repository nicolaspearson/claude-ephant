package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nicolaspearson/claude-ephant/internal/atomicfile"
	"github.com/nicolaspearson/claude-ephant/internal/config"
)

func TestConfigGetReadsABrokenFileAsDefaults(t *testing.T) {
	home := recallFixture(t)
	writeFile(t, filepath.Join(home, "data", "config.json"), `{"checkpoint_gate": fals`)

	output, code := runCommand(t, "config", "get", "checkpoint_gate")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, "every option reads as its default")
	require.Contains(t, output, "true\n")
}

func TestConfigGetReadsAutoNoteWritesOffByDefault(t *testing.T) {
	home := recallFixture(t)

	output, code := runCommand(t, "config", "get", "auto_note_writes")
	require.Equal(t, 0, code, output)
	require.Equal(t, "false\n", output)

	writeFile(t, filepath.Join(home, "data", "config.json"), `{"auto_note_writes": true}`)
	output, code = runCommand(t, "config", "get", "auto_note_writes")
	require.Equal(t, 0, code, output)
	require.Equal(t, "true\n", output)
	output, code = runCommand(t, "config", "list")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, "auto_note_writes  true  (global)\n")
}

func TestConfigListFlagsKeysNoOptionTakes(t *testing.T) {
	home := recallFixture(t)
	writeFile(t, filepath.Join(home, "data", "config.json"), `{"later_option": 3, "owners": {"corp": {"other": true}}}`)

	output, code := runCommand(t, "config", "list")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, "Ignored, no such option: later_option, owners.corp.other\n")
}

func TestConfigListNamesAListMemberTheOptionNoLongerTakes(t *testing.T) {
	home := recallFixture(t)
	writeFile(t, filepath.Join(home, "data", "config.json"), `{"edit_checks": "wrap", "owners": {"corp": {"checkpoint_gate": false, "edit_checks": "format,pointers"}}}`)

	output, code := runCommand(t, "config", "list", "--owner", "corp")
	require.Equal(t, 0, code, output)
	require.NotContains(t, output, "every option reads as its default")
	require.Contains(t, output, "checkpoint_gate  false  (owner corp; default true)\n")
	require.Contains(t, output, "edit_checks  format  (owner corp; default \"\")\n")
	require.Contains(t, output, "globally where it is set per owner only: edit_checks\n")
	require.Contains(t, output, "Ignored, a member the option no longer takes: owners.corp.edit_checks: pointers\n")
}

func TestConfigListNamesAnEntryOnTheOtherAxis(t *testing.T) {
	home := recallFixture(t)
	withProfileOption(t, home)
	writeFile(t, filepath.Join(home, "data", "config.json"), `{"owners": {"corp": {"trial_by_profile": "x"}}, "profiles": {"hyve": {"checkpoint_gate": false}}}`)

	output, code := runCommand(t, "config", "list")
	require.Equal(t, 0, code, output)
	require.NotContains(t, output, "every option reads as its default")
	require.Contains(t, output, "Ignored, set for an axis the option does not vary by, or globally where it is set per owner only: owners.corp.trial_by_profile, profiles.hyve.checkpoint_gate\n")
}

func TestConfigModelOptionTakesAnAliasPerProfile(t *testing.T) {
	home := recallFixture(t)
	hyve := filepath.Join(home, ".claude-hyve")
	require.NoError(t, os.MkdirAll(filepath.Join(hyve, "projects"), 0o700))
	t.Setenv("CLAUDECODE", "")

	output, code := runCommand(t, "config", "set", "--profile", "hyve", "model_architect", "fable")
	require.Equal(t, 0, code, output)
	require.Equal(t, "Set model_architect to fable for profile hyve.\n", output)
	for _, value := range []string{"claude-opus-5-5", "gpt"} {
		output, code = runCommand(t, "config", "set", "--profile", "hyve", "model_architect", value)
		require.Equal(t, 1, code, output)
		require.Contains(t, output, "model_architect takes one of fable, haiku, opus, sonnet, not \""+value+"\"")
	}

	t.Setenv("CLAUDE_CONFIG_DIR", hyve)
	output, code = runCommand(t, "config", "get", "model_architect")
	require.Equal(t, 0, code, output)
	require.Equal(t, "fable\n", output)
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	output, code = runCommand(t, "config", "get", "model_architect")
	require.Equal(t, 0, code, output)
	require.Equal(t, "\n", output)

	output, code = runCommand(t, "config", "list")
	require.Equal(t, 0, code, output)
	for _, name := range []string{"model_architect", "model_checkpoint_reviewer", "model_explorer", "model_plan_reviewer", "model_report_reviewer", "model_researcher", "model_review_reader", "model_session_reviewer"} {
		require.Contains(t, output, "\n"+name+"  \"\"  (default)\n")
	}

	writeFile(t, filepath.Join(home, "data", "config.json"), `{"checkpoint_gate": false, "profiles": {"hyve": {"model_architect": "claude-opus-5-5"}}}`)
	output, code = runCommand(t, "config", "get", "checkpoint_gate")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, "want one of fable, haiku, opus, sonnet, got \"claude-opus-5-5\"; every option reads as its default")
	require.True(t, strings.HasSuffix(output, "true\n"), output)
}

func TestConfigOwnerOverrideAppliesInThatOwnersProjects(t *testing.T) {
	home := recallFixture(t)
	t.Setenv("CLAUDECODE", "")

	output, code := runCommand(t, "config", "set", "--owner", "corp", "checkpoint_gate", "false")
	require.Equal(t, 0, code, output)
	require.Equal(t, "Set checkpoint_gate to false for owner corp.\n", output)

	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))
	output, code = runCommand(t, "config", "get", "checkpoint_gate")
	require.Equal(t, 0, code, output)
	require.Equal(t, "false\n", output)
	output, code = runCommand(t, "config", "list")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, "checkpoint_gate  false  (owner corp; default true)\n")

	t.Chdir(filepath.Join(home, "w", "personal", "notes"))
	output, code = runCommand(t, "config", "get", "checkpoint_gate")
	require.Equal(t, 0, code, output)
	require.Equal(t, "true\n", output)

	output, code = runCommand(t, "config", "unset", "--owner", "corp", "checkpoint_gate")
	require.Equal(t, 0, code, output)
	require.Equal(t, "Unset checkpoint_gate for owner corp.\n", output)
	output, code = runCommand(t, "config", "get", "--owner", "corp", "checkpoint_gate")
	require.Equal(t, 0, code, output)
	require.Equal(t, "true\n", output)
}

func TestConfigProfileOverrideAppliesUnderThatProfile(t *testing.T) {
	home := recallFixture(t)
	hyve := withProfileOption(t, home)
	t.Setenv("CLAUDECODE", "")
	t.Chdir(filepath.Join(home, "w", "corp", "gateway"))

	output, code := runCommand(t, "config", "set", "trial_by_profile", "true")
	require.Equal(t, 0, code, output)
	output, code = runCommand(t, "config", "set", "--profile", "hyve", "trial_by_profile", "false")
	require.Equal(t, 0, code, output)
	require.Equal(t, "Set trial_by_profile to false for profile hyve.\n", output)

	t.Setenv("CLAUDE_CONFIG_DIR", hyve)
	output, code = runCommand(t, "config", "get", "trial_by_profile")
	require.Equal(t, 0, code, output)
	require.Equal(t, "false\n", output)
	output, code = runCommand(t, "config", "list")
	require.Equal(t, 0, code, output)
	require.True(t, strings.HasPrefix(output, "For owner corp, profile hyve:\n"), output)
	require.Contains(t, output, "trial_by_profile  false  (profile hyve; global true)\n")

	t.Setenv("CLAUDE_CONFIG_DIR", "")
	output, code = runCommand(t, "config", "get", "trial_by_profile")
	require.Equal(t, 0, code, output)
	require.Equal(t, "true\n", output)
	output, code = runCommand(t, "config", "get", "--profile", "hyve", "trial_by_profile")
	require.Equal(t, 0, code, output)
	require.Equal(t, "false\n", output)

	output, code = runCommand(t, "config", "unset", "--profile", "hyve", "trial_by_profile")
	require.Equal(t, 0, code, output)
	require.Equal(t, "Unset trial_by_profile for profile hyve.\n", output)
	t.Setenv("CLAUDE_CONFIG_DIR", hyve)
	output, code = runCommand(t, "config", "get", "trial_by_profile")
	require.Equal(t, 0, code, output)
	require.Equal(t, "true\n", output)
}

func TestConfigRefusesTheFlagOfTheOtherAxis(t *testing.T) {
	home := recallFixture(t)
	withProfileOption(t, home)
	t.Setenv("CLAUDECODE", "")

	tests := []struct {
		args []string
		want string
	}{
		{args: []string{"get", "--owner", "corp", "trial_by_profile"}, want: "trial_by_profile varies by profile, not by owner; use --profile"},
		{args: []string{"set", "--owner", "corp", "trial_by_profile", "true"}, want: "trial_by_profile varies by profile, not by owner; use --profile"},
		{args: []string{"set", "--profile", "hyve", "checkpoint_gate", "false"}, want: "checkpoint_gate varies by owner, not by profile; use --owner"},
		{args: []string{"unset", "--profile", "hyve", "checkpoint_gate"}, want: "checkpoint_gate varies by owner, not by profile; use --owner"},
	}
	for _, test := range tests {
		output, code := runCommand(t, append([]string{"config"}, test.args...)...)
		require.Equal(t, 1, code, output)
		require.Contains(t, output, test.want, test.args)
	}
	output, code := runCommand(t, "config", "list", "--owner", "corp", "--profile", "hyve")
	require.Equal(t, 0, code, output)
	_, err := os.Stat(filepath.Join(home, "data", "config.json"))
	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestConfigReportVoiceRoundTripsPerOwner(t *testing.T) {
	home := recallFixture(t)
	t.Setenv("CLAUDECODE", "")
	writeFile(t, filepath.Join(home, "voice.md"), "# Voice\n")

	output, code := runCommand(t, "config", "list", "--owner", "corp")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, "report_voice  \"\"  (default)\n")

	output, code = runCommand(t, "config", "set", "--owner", "corp", "report_voice", "voice.md")
	require.Equal(t, 1, code, output)
	require.Contains(t, output, `report_voice takes an absolute or ~/ path, not "voice.md"`)
	output, code = runCommand(t, "config", "set", "--owner", "corp", "report_voice", filepath.Join(home, "missing.md"))
	require.Equal(t, 1, code, output)
	require.Contains(t, output, "report_voice: stat "+filepath.Join(home, "missing.md")+": no such file or directory")

	output, code = runCommand(t, "config", "set", "--owner", "corp", "report_voice", "~/voice.md")
	require.Equal(t, 0, code, output)
	output, code = runCommand(t, "config", "get", "--owner", "corp", "report_voice")
	require.Equal(t, 0, code, output)
	require.Equal(t, filepath.Join(home, "voice.md")+"\n", output)

	output, code = runCommand(t, "config", "list", "--owner", "corp")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, "report_voice  "+filepath.Join(home, "voice.md")+"  (owner corp; default \"\")\n")
	require.Contains(t, output, "voice file ele:write-report drafts reports and pull request bodies from")
}

func TestConfigReviewVoiceRoundTripsGloballyAndPerOwner(t *testing.T) {
	home := recallFixture(t)
	t.Setenv("CLAUDECODE", "")
	writeFile(t, filepath.Join(home, "voice.md"), "# Voice\n")
	writeFile(t, filepath.Join(home, "work-voice.md"), "# Voice\n")

	output, code := runCommand(t, "config", "list", "--owner", "corp")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, "review_voice  \"\"  (default)\n")

	output, code = runCommand(t, "config", "set", "--owner", "corp", "review_voice", filepath.Join(home, "work-voice.md"))
	require.Equal(t, 0, code, output)
	output, code = runCommand(t, "config", "list", "--owner", "corp")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, "(owner corp; default \"\")\n")

	output, code = runCommand(t, "config", "set", "review_voice", "~/voice.md")
	require.Equal(t, 0, code, output)
	require.Equal(t, "Set review_voice to "+filepath.Join(home, "voice.md")+" globally.\n", output)

	output, code = runCommand(t, "config", "get", "--owner", "corp", "review_voice")
	require.Equal(t, 0, code, output)
	require.Equal(t, filepath.Join(home, "work-voice.md")+"\n", output)
	output, code = runCommand(t, "config", "get", "--owner", "personal", "review_voice")
	require.Equal(t, 0, code, output)
	require.Equal(t, filepath.Join(home, "voice.md")+"\n", output)

	output, code = runCommand(t, "config", "list", "--owner", "corp")
	require.Equal(t, 0, code, output)
	require.Contains(t, output, "review_voice  "+filepath.Join(home, "work-voice.md")+"  (owner corp; global "+filepath.Join(home, "voice.md")+")\n")
	require.Contains(t, output, "voice file ele:review drafts comments from")
}

func TestConfigSetAndUnsetWaitForTheConfigLock(t *testing.T) {
	for _, args := range [][]string{{"set", "checkpoint_gate", "false"}, {"unset", "checkpoint_gate"}} {
		t.Run(args[0], func(t *testing.T) {
			home := recallFixture(t)
			t.Setenv("CLAUDECODE", "")
			output, code := runCommand(t, "config", "set", "checkpoint_gate", "true")
			require.Equal(t, 0, code, output)
			path := filepath.Join(home, "data", "config.json")
			before, err := os.ReadFile(path)
			require.NoError(t, err)
			unlock, err := atomicfile.Lock(path + ".lock")
			require.NoError(t, err)
			done := make(chan int, 1)

			go func() {
				var output bytes.Buffer
				done <- run(context.Background(), append([]string{"config"}, args...), &output, &output)
			}()

			select {
			case <-done:
				t.Fatalf("config %s wrote while another writer held the lock", args[0])
			case <-time.After(300 * time.Millisecond):
			}
			during, err := os.ReadFile(path)
			require.NoError(t, err)
			require.Equal(t, string(before), string(during))
			unlock()
			require.Equal(t, 0, <-done)
			after, err := os.ReadFile(path)
			require.NoError(t, err)
			require.NotEqual(t, string(before), string(after))
		})
	}
}

func TestConfigSetRefusesABrokenFile(t *testing.T) {
	home := recallFixture(t)
	t.Setenv("CLAUDECODE", "")
	path := filepath.Join(home, "data", "config.json")
	writeFile(t, path, `{"checkpoint_gate": fals`)

	output, code := runCommand(t, "config", "set", "checkpoint_gate", "false")
	require.Equal(t, 1, code, output)
	require.Contains(t, output, "fix or remove it before setting an option")
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, `{"checkpoint_gate": fals`, string(content))
}

func TestConfigSetRefusesAnOwnerOnlyOptionGlobally(t *testing.T) {
	home := recallFixture(t)
	t.Setenv("CLAUDECODE", "")

	output, code := runCommand(t, "config", "set", "edit_checks", "format")
	require.Equal(t, 1, code, output)
	require.Contains(t, output, "edit_checks is set per owner only; use --owner")
	output, code = runCommand(t, "config", "set", "--owner", "corp", "edit_checks", "format,lint")
	require.Equal(t, 0, code, output)
	require.Equal(t, "Set edit_checks to format,lint for owner corp.\n", output)
	content, err := os.ReadFile(filepath.Join(home, "data", "config.json"))
	require.NoError(t, err)
	require.NotContains(t, strings.Split(string(content), "\"owners\"")[0], "edit_checks")
}

func TestConfigSetRefusesAnUnfoundProfile(t *testing.T) {
	home := recallFixture(t)
	withProfileOption(t, home)
	t.Setenv("CLAUDECODE", "")

	output, code := runCommand(t, "config", "set", "--profile", "acme", "trial_by_profile", "true")
	require.Equal(t, 1, code, output)
	require.Contains(t, output, `no profile "acme" found; profiles: claude, hyve`)
}

func TestConfigSetRefusesAnUnlistedOwner(t *testing.T) {
	recallFixture(t)
	t.Setenv("CLAUDECODE", "")

	output, code := runCommand(t, "config", "set", "--owner", "acme", "checkpoint_gate", "false")
	require.Equal(t, 1, code, output)
	require.Contains(t, output, `owner-map.json does not list owner "acme"`)
}

func TestConfigSetRefusesInsideASession(t *testing.T) {
	home := recallFixture(t)
	t.Setenv("CLAUDECODE", "1")

	for _, args := range [][]string{{"set", "checkpoint_gate", "false"}, {"unset", "checkpoint_gate"}} {
		output, code := runCommand(t, append([]string{"config"}, args...)...)
		require.Equal(t, 1, code, output)
		require.Contains(t, output, "refuses to run inside one; the user runs it outside the session: ele config "+args[0])
	}
	_, err := os.Stat(filepath.Join(home, "data", "config.json"))
	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestConfigUnsetSaysWhenNoValueIsSet(t *testing.T) {
	home := recallFixture(t)
	t.Setenv("CLAUDECODE", "")

	output, code := runCommand(t, "config", "unset", "checkpoint_gate")
	require.Equal(t, 0, code, output)
	require.Equal(t, "checkpoint_gate has no value set globally.\n", output)
	_, err := os.Stat(filepath.Join(home, "data", "config.json"))
	require.ErrorIs(t, err, os.ErrNotExist)
}

// No shipped option varies by profile yet; returns the found hyve profile's directory.
func withProfileOption(t *testing.T, home string) string {
	t.Helper()
	saved := config.Options
	t.Cleanup(func() { config.Options = saved })
	config.Options = append(slices.Clone(saved), config.Option{ByProfile: true, Default: false, Description: "A test option varying by profile.", Kind: config.KindBoolean, Name: "trial_by_profile"})
	hyve := filepath.Join(home, ".claude-hyve")
	require.NoError(t, os.MkdirAll(filepath.Join(hyve, "projects"), 0o700))
	return hyve
}
