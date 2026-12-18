package config

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestLoadDropsAListMemberTheOptionNoLongerTakesAndKeepsTheRest(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"owners": {"work": {"checkpoint_gate": false, "edit_checks": "lint,pointers,format"}}}`), 0o600))

	config, err := Load(path)
	require.NoError(t, err)
	value, err := config.Value("edit_checks", Scope{Owner: "work"})
	require.NoError(t, err)
	require.Equal(t, Value{Name: "edit_checks", Owner: "work", Source: SourceOwner, Value: "format,lint"}, value)
	value, err = config.Value("checkpoint_gate", Scope{Owner: "work"})
	require.NoError(t, err)
	require.Equal(t, false, value.Value)
	require.Equal(t, []string{"owners.work.edit_checks: pointers"}, config.Dropped())
}

func TestLoadIgnoresAGlobalValueOfAnOwnerOnlyOption(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"edit_checks": "format", "owners": {"work": {"edit_checks": "lint"}}}`), 0o600))

	config, err := Load(path)
	require.NoError(t, err)
	require.Equal(t, []string{"edit_checks"}, config.Misplaced())
	value, err := config.Value("edit_checks", Scope{Owner: "home"})
	require.NoError(t, err)
	require.Equal(t, Value{Name: "edit_checks", Source: SourceDefault, Value: ""}, value)
	value, err = config.Value("edit_checks", Scope{Owner: "work"})
	require.NoError(t, err)
	require.Equal(t, "lint", value.Value)
}

func TestLoadIgnoresAnEntryOnTheOtherAxis(t *testing.T) {
	withProfileOption(t)
	path := filepath.Join(t.TempDir(), "config.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"owners": {"work": {"trial_by_profile": "x"}}, "profiles": {"hyve": {"checkpoint_gate": "x"}}}`), 0o600))

	config, err := Load(path)
	require.NoError(t, err)
	require.Equal(t, []string{"owners.work.trial_by_profile", "profiles.hyve.checkpoint_gate"}, config.Misplaced())
	require.Empty(t, config.Unknown())
	value, err := config.Value("checkpoint_gate", Scope{Owner: "work", Profile: "hyve"})
	require.NoError(t, err)
	require.Equal(t, SourceDefault, value.Source)
	value, err = config.Value("trial_by_profile", Scope{Owner: "work", Profile: "hyve"})
	require.NoError(t, err)
	require.Equal(t, SourceDefault, value.Source)
}

func TestLoadNamesABadOwnersKeyBeforeABadProfilesKeyEveryTime(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"owners": 3, "profiles": 3}`), 0o600))

	for range 20 {
		_, err := Load(path)
		require.ErrorContains(t, err, ": owners: ")
	}
}

func TestLoadNamesTheFirstBadOptionInByteOrderEveryTime(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"reminders": "y", "colour": "x", "owners": {"b": {"recipes": 3}, "a": {"checkpoint_gate": "no"}}}`), 0o600))

	for range 20 {
		_, err := Load(path)
		require.ErrorContains(t, err, ": colour: want a boolean")
	}
}

func TestLoadReadsAMissingFileAsDefaults(t *testing.T) {
	config, err := Load(filepath.Join(t.TempDir(), "config.json"))
	require.NoError(t, err)

	value, err := config.Value("checkpoint_gate", Scope{Owner: "work"})
	require.NoError(t, err)
	require.Equal(t, Value{Name: "checkpoint_gate", Source: SourceDefault, Value: true}, value)
}

func TestLoadReadsNullOwnersAsNoOverrides(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"owners": null}`), 0o600))
	config, err := Load(path)
	require.NoError(t, err)

	require.NoError(t, config.Set("checkpoint_gate", Scope{Owner: "work"}, "false"))
	value, err := config.Value("checkpoint_gate", Scope{Owner: "work"})
	require.NoError(t, err)
	require.Equal(t, false, value.Value)
}

func TestLoadRefusesAKnownOptionOfTheWrongKind(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"owners": {"work": {"checkpoint_gate": "no"}}}`), 0o600))

	_, err := Load(path)
	require.ErrorContains(t, err, "owners.work.checkpoint_gate: want a boolean")
}

func TestLoadRefusesAModelOptionHoldingAnythingButAnAlias(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	tests := []struct {
		content string
		name    string
	}{
		{content: `{"model_explorer": ""}`, name: "empty"},
		{content: `{"profiles": {"hyve": {"model_architect": "claude-opus-5-5"}}}`, name: "full model ID"},
		{content: `{"model_review_reader": 3}`, name: "number"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.NoError(t, os.WriteFile(path, []byte(test.content), 0o600))
			_, err := Load(path)
			require.ErrorContains(t, err, "want one of fable, haiku, opus, sonnet, got ")
		})
	}
}

func TestLoadRefusesAPathOptionHoldingANonStringOrARelativePath(t *testing.T) {
	tests := []struct {
		content string
		name    string
		want    string
	}{
		{content: `{"review_voice": 3}`, name: "non-string", want: "review_voice: want a path, got 3"},
		{content: `{"review_voice": null}`, name: "null", want: `review_voice: want an absolute or ~/ path, got ""`},
		{content: `{"owners": {"work": {"review_voice": "voice.md"}}}`, name: "relative", want: `owners.work.review_voice: want an absolute or ~/ path, got "voice.md"`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			require.NoError(t, os.WriteFile(path, []byte(test.content), 0o600))

			_, err := Load(path)
			require.ErrorContains(t, err, test.want)
		})
	}
}

func TestLoadRefusesAnIntegerOptionHoldingANegativeOrNonWholeNumber(t *testing.T) {
	tests := []struct {
		content string
		name    string
		want    string
	}{
		{content: `{"compact_hint_at": 1.5}`, name: "fraction", want: "compact_hint_at: want a whole number of 0 or more, got 1.5"},
		{content: `{"compact_hint_at": -1}`, name: "negative", want: "compact_hint_at: want a whole number of 0 or more, got -1"},
		{content: `{"compact_hint_at": null}`, name: "null", want: "compact_hint_at: want a whole number of 0 or more, got null"},
		{content: `{"owners": {"work": {"compact_hint_at": "400000"}}}`, name: "string", want: `owners.work.compact_hint_at: want a whole number of 0 or more, got "400000"`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "config.json")
			require.NoError(t, os.WriteFile(path, []byte(test.content), 0o600))

			_, err := Load(path)
			require.ErrorContains(t, err, test.want)
		})
	}
}

func TestSaveKeepsUnknownKeysAndDropsEmptyOwners(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	require.NoError(t, os.WriteFile(path, []byte(`{"later_option": 3, "owners": {"work": {"checkpoint_gate": false}}}`), 0o600))
	config, err := Load(path)
	require.NoError(t, err)
	require.Equal(t, []string{"later_option"}, config.Unknown())

	removed, err := config.Unset("checkpoint_gate", Scope{Owner: "work"})
	require.NoError(t, err)
	require.True(t, removed)
	require.NoError(t, config.Set("checkpoint_gate", Scope{}, "false"))
	require.NoError(t, Save(path, config))

	content, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "{\n  \"checkpoint_gate\": false,\n  \"later_option\": 3\n}\n", string(content))
}

func TestSaveWritesThroughATemporaryFileOfItsOwn(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	// Another writer's temporary file at a fixed name, as two saves at once would share.
	require.NoError(t, os.Mkdir(path+".tmp", 0o700))
	config, err := Load(path)
	require.NoError(t, err)
	require.NoError(t, config.Set("checkpoint_gate", Scope{}, "false"))

	require.NoError(t, Save(path, config))

	content, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "{\n  \"checkpoint_gate\": false\n}\n", string(content))
}

func TestSetOnAZeroConfigStoresTheValue(t *testing.T) {
	var config Config

	require.NoError(t, config.Set("checkpoint_gate", Scope{}, "false"))
	require.NoError(t, config.Set("checkpoint_gate", Scope{Owner: "work"}, "true"))

	value, err := config.Value("checkpoint_gate", Scope{Owner: "work"})
	require.NoError(t, err)
	require.Equal(t, true, value.Value)
	value, err = config.Value("checkpoint_gate", Scope{})
	require.NoError(t, err)
	require.Equal(t, false, value.Value)
}

func TestSetRefusesAFolderOptionNamingNoFolder(t *testing.T) {
	directory := t.TempDir()
	file := filepath.Join(directory, "voice.md")
	require.NoError(t, os.WriteFile(file, []byte("# Voice\n"), 0o600))

	tests := []struct {
		name string
		path string
		want string
	}{
		{name: "empty", path: "", want: `recipe_dir takes an absolute or ~/ path, not ""; ele config unset recipe_dir returns it to its default`},
		{name: "file", path: file, want: "recipe_dir: " + file + " is not a folder"},
		{name: "missing", path: filepath.Join(directory, "skills"), want: "recipe_dir: stat " + filepath.Join(directory, "skills") + ": no such file or directory"},
		{name: "relative", path: "skills", want: `recipe_dir takes an absolute or ~/ path, not "skills"; ele config unset recipe_dir returns it to its default`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			config := Defaults()
			require.EqualError(t, config.Set("recipe_dir", Scope{}, test.path), test.want)
			require.Empty(t, config.Global)
		})
	}

	config := Defaults()
	require.NoError(t, config.Set("recipe_dir", Scope{}, directory))
	value, err := config.Value("recipe_dir", Scope{})
	require.NoError(t, err)
	require.Equal(t, directory, value.Value)
}

func TestSetRefusesAListMemberTheOptionDoesNotTake(t *testing.T) {
	config := Defaults()

	require.ErrorContains(t, config.Set("edit_checks", Scope{Owner: "work"}, "format,pointers"), `edit_checks takes any of format, lint, ordering, wrap separated by commas, not "format,pointers"`)
	require.Empty(t, config.Owners)
}

func TestSetRefusesAModelOptionOtherThanAnAlias(t *testing.T) {
	config := Defaults()
	for _, text := range []string{"", "Opus", "claude-opus-5-5", "gpt"} {
		require.EqualError(t, config.Set("model_architect", Scope{Profile: "hyve"}, text),
			fmt.Sprintf("model_architect takes one of fable, haiku, opus, sonnet, not %q", text))
	}
	require.NoError(t, config.Set("model_architect", Scope{Profile: "hyve"}, "fable"))
	value, err := config.Value("model_architect", Scope{Profile: "hyve"})
	require.NoError(t, err)
	require.Equal(t, Value{Name: "model_architect", Profile: "hyve", Source: SourceProfile, Value: "fable"}, value)
}

func TestSetRefusesAPathNamingNoReadableFile(t *testing.T) {
	directory := t.TempDir()

	tests := []struct {
		name string
		path string
		want string
	}{
		{name: "directory", path: directory, want: "%[1]s: " + directory + " is not a regular file"},
		{name: "empty", path: "", want: `%[1]s takes an absolute or ~/ path, not ""; ele config unset %[1]s returns it to its default`},
		{name: "missing", path: filepath.Join(directory, "voice.md"), want: "%[1]s: stat " + filepath.Join(directory, "voice.md") + ": no such file or directory"},
		{name: "relative", path: "voice.md", want: `%[1]s takes an absolute or ~/ path, not "voice.md"; ele config unset %[1]s returns it to its default`},
	}
	for _, option := range []string{"report_voice", "review_voice"} {
		for _, test := range tests {
			t.Run(option+"/"+test.name, func(t *testing.T) {
				config := Defaults()
				require.EqualError(t, config.Set(option, Scope{}, test.path), fmt.Sprintf(test.want, option))
				require.Empty(t, config.Global)
			})
		}
	}
}

func TestSetRefusesAnOwnerOnlyOptionWithoutAnOwnerAndUnsetClearsItsGlobalValue(t *testing.T) {
	config := Defaults()
	config.Global["edit_checks"] = []byte(`"lint"`)

	require.ErrorContains(t, config.Set("edit_checks", Scope{}, "format"), "edit_checks is set per owner only; use --owner")
	require.Equal(t, `"lint"`, string(config.Global["edit_checks"]))
	removed, err := config.Unset("edit_checks", Scope{})
	require.NoError(t, err)
	require.True(t, removed)
	require.NotContains(t, config.Global, "edit_checks")
}

func TestSetRefusesAnUnknownOptionOrAValueOfTheWrongKind(t *testing.T) {
	config := Defaults()
	require.ErrorContains(t, config.Set("checkpoint_gat", Scope{}, "false"), `no option "checkpoint_gat"; options: auto_note_writes, checkpoint_gate`)
	require.ErrorContains(t, config.Set("checkpoint_gate", Scope{}, "off"), `checkpoint_gate takes true or false, not "off"`)
	require.Empty(t, config.Global)
}

func TestSetStoresAListInTheOptionsOrder(t *testing.T) {
	config := Defaults()

	require.NoError(t, config.Set("edit_checks", Scope{Owner: "work"}, "wrap, lint,wrap"))
	require.Equal(t, `"lint,wrap"`, string(config.Owners["work"]["edit_checks"]))
	value, err := config.Value("edit_checks", Scope{Owner: "work"})
	require.NoError(t, err)
	require.Equal(t, "lint,wrap", value.Value)
}

func TestSetStoresAPathAsTypedAndValueExpandsIt(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	require.NoError(t, os.WriteFile(filepath.Join(home, "voice.md"), []byte("# Voice\n"), 0o600))

	for _, option := range []string{"report_voice", "review_voice"} {
		t.Run(option, func(t *testing.T) {
			config := Defaults()
			require.NoError(t, config.Set(option, Scope{Owner: "work"}, "~/voice.md"))
			require.JSONEq(t, `"~/voice.md"`, string(config.Owners["work"][option]))
			value, err := config.Value(option, Scope{Owner: "work"})
			require.NoError(t, err)
			require.Equal(t, Value{Name: option, Owner: "work", Source: SourceOwner, Value: filepath.Join(home, "voice.md")}, value)

			value, err = config.Value(option, Scope{})
			require.NoError(t, err)
			require.Equal(t, Value{Name: option, Source: SourceDefault, Value: ""}, value)
		})
	}
}

func TestSetStoresAnIntegerAndRefusesANegativeOrNonWholeOne(t *testing.T) {
	config := Defaults()
	require.EqualError(t, config.Set("compact_hint_at", Scope{}, "-1"), `compact_hint_at takes a whole number of 0 or more, not "-1"`)
	require.EqualError(t, config.Set("compact_hint_at", Scope{}, "400k"), `compact_hint_at takes a whole number of 0 or more, not "400k"`)
	require.Empty(t, config.Global)

	require.NoError(t, config.Set("compact_hint_at", Scope{Owner: "work"}, "400000"))
	require.JSONEq(t, `400000`, string(config.Owners["work"]["compact_hint_at"]))
	value, err := config.Value("compact_hint_at", Scope{Owner: "work"})
	require.NoError(t, err)
	require.Equal(t, Value{Name: "compact_hint_at", Owner: "work", Source: SourceOwner, Value: 400000}, value)

	value, err = config.Value("compact_hint_at", Scope{})
	require.NoError(t, err)
	require.Equal(t, Value{Name: "compact_hint_at", Source: SourceDefault, Value: 150000}, value)
}

func TestValuePrefersTheOwnerThenGlobalThenDefault(t *testing.T) {
	config := Defaults()
	require.NoError(t, config.Set("checkpoint_gate", Scope{}, "false"))
	require.NoError(t, config.Set("checkpoint_gate", Scope{Owner: "work"}, "true"))

	tests := []struct {
		name  string
		owner string
		want  Value
	}{
		{name: "no owner", owner: "", want: Value{Name: "checkpoint_gate", Source: SourceGlobal, Value: false}},
		{name: "owner override", owner: "work", want: Value{Name: "checkpoint_gate", Owner: "work", Source: SourceOwner, Value: true}},
		{name: "owner without override", owner: "personal", want: Value{Name: "checkpoint_gate", Source: SourceGlobal, Value: false}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			value, err := config.Value("checkpoint_gate", Scope{Owner: test.owner})
			require.NoError(t, err)
			require.Equal(t, test.want, value)
		})
	}
}

func TestValuePrefersTheProfileThenGlobalThenDefault(t *testing.T) {
	withProfileOption(t)
	path := filepath.Join(t.TempDir(), "config.json")
	config := Defaults()
	require.NoError(t, config.Set("trial_by_profile", Scope{}, "true"))
	require.NoError(t, config.Set("trial_by_profile", Scope{Profile: "hyve"}, "false"))
	require.NoError(t, Save(path, config))
	config, loadErr := Load(path)
	require.NoError(t, loadErr)

	tests := []struct {
		name    string
		profile string
		want    Value
	}{
		{name: "no profile", profile: "", want: Value{Name: "trial_by_profile", Source: SourceGlobal, Value: true}},
		{name: "profile override", profile: "hyve", want: Value{Name: "trial_by_profile", Profile: "hyve", Source: SourceProfile, Value: false}},
		{name: "profile without override", profile: "claude", want: Value{Name: "trial_by_profile", Source: SourceGlobal, Value: true}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			value, err := config.Value("trial_by_profile", Scope{Owner: "work", Profile: test.profile})
			require.NoError(t, err)
			require.Equal(t, test.want, value)
		})
	}

	require.EqualError(t, config.Set("trial_by_profile", Scope{Owner: "work"}, "true"), "trial_by_profile varies by profile, not by owner; use --profile")
	require.EqualError(t, config.Set("checkpoint_gate", Scope{Profile: "hyve"}, "true"), "checkpoint_gate varies by owner, not by profile; use --owner")
	removed, err := config.Unset("trial_by_profile", Scope{Profile: "hyve"})
	require.NoError(t, err)
	require.True(t, removed)
	require.NoError(t, Save(path, config))
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	require.NotContains(t, string(content), "profiles", "an emptied profile is dropped")
}

func withProfileOption(t *testing.T) {
	t.Helper()
	saved := Options
	t.Cleanup(func() { Options = saved })
	Options = append(slices.Clone(saved), Option{ByProfile: true, Default: false, Description: "A test option varying by profile.", Kind: KindBoolean, Name: "trial_by_profile"})
}
