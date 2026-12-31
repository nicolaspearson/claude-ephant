package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/nicolaspearson/claude-ephant/internal/atomicfile"
)

const (
	KindBoolean = "boolean"
	KindChoice  = "choice"
	KindFolder  = "folder"
	KindInteger = "integer"
	KindList    = "list"
	KindPath    = "path"

	SourceDefault = "default"
	SourceGlobal  = "global"
	SourceOwner   = "owner"
	SourceProfile = "profile"
)

// Claude Code's model aliases; a full model ID would pin a model the aliases move on from.
var modelChoices = []string{"fable", "haiku", "opus", "sonnet"}

// Top-level keys holding the per-owner and per-profile overrides; no option may take either.
const (
	ownersKey   = "owners"
	profilesKey = "profiles"
)

type Option struct {
	ByProfile   bool
	Choices     []string
	Default     any
	Description string
	Kind        string
	Name        string
	OwnerOnly   bool
}

// Config keeps unknown keys, so a file written by a newer ele survives a set from an older one.
type Config struct {
	Global   map[string]json.RawMessage
	Owners   map[string]map[string]json.RawMessage
	Profiles map[string]map[string]json.RawMessage
}

type Scope struct {
	Owner   string
	Profile string
}

type Value struct {
	Name    string
	Owner   string // set when Source is SourceOwner
	Profile string // set when Source is SourceProfile
	Source  string
	Value   any
}

var Options = []Option{
	{
		Default:     false,
		Description: "Writes the notes ele:remember proposes without asking Write or Skip, then reports each; a plan candidate, and a decision superseding one, is still asked.",
		Kind:        KindBoolean,
		Name:        "auto_note_writes",
	},
	{
		Default:     true,
		Description: "Blocks a turn that changed files and claims done without running ele:checkpoint.",
		Kind:        KindBoolean,
		Name:        "checkpoint_gate",
	},
	{
		Default:     true,
		Description: "Colours the messages ele shows the user, the start block's and the Stop hook's; NO_COLOR turns it off whatever this says.",
		Kind:        KindBoolean,
		Name:        "colour",
	},
	{
		Default:     150000,
		Description: "Context tokens from which the Stop hook suggests /compact or /ele:wrap, again every 100k past it, and a checkpoint's report proposes /clear; 0 turns both off.",
		Kind:        KindInteger,
		Name:        "compact_hint_at",
	},
	{
		Choices:     []string{"format", "lint", "ordering", "wrap"},
		Default:     "",
		Description: "The checks ele runs after each batch of edits in this owner's repositories, comma-separated: format rewrites the edited files with the repository's formatter, lint tells the model what its linters find there, ordering tells it of Go functions, methods or fields left out of the byte order they kept at HEAD, and wrap tells it of prose lines in .md files changed since HEAD that run past the file's width or leave a line ragged; set per owner only.",
		Kind:        KindList,
		Name:        "edit_checks",
		OwnerOnly:   true,
	},
	{
		Default:     false,
		Description: "Keeps a lone handoff pending until picked or dropped, listed as several are, in place of marking it shown once.",
		Kind:        KindBoolean,
		Name:        "lone_handoff_pending",
	},
	{
		ByProfile:   true,
		Choices:     modelChoices,
		Default:     "",
		Description: "The model ele:architect runs on in this profile; empty for its agent file's, opus.",
		Kind:        KindChoice,
		Name:        "model_architect",
	},
	{
		ByProfile:   true,
		Choices:     modelChoices,
		Default:     "",
		Description: "The model ele:checkpoint-reviewer runs on in this profile; empty for its agent file's, sonnet.",
		Kind:        KindChoice,
		Name:        "model_checkpoint_reviewer",
	},
	{
		ByProfile:   true,
		Choices:     modelChoices,
		Default:     "",
		Description: "The model ele:explorer runs on in this profile; empty for its agent file's, sonnet.",
		Kind:        KindChoice,
		Name:        "model_explorer",
	},
	{
		ByProfile:   true,
		Choices:     modelChoices,
		Default:     "",
		Description: "The model ele:plan-reviewer runs on in this profile; empty for its agent file's, opus.",
		Kind:        KindChoice,
		Name:        "model_plan_reviewer",
	},
	{
		ByProfile:   true,
		Choices:     modelChoices,
		Default:     "",
		Description: "The model ele:report-reviewer runs on in this profile; empty for its agent file's, sonnet.",
		Kind:        KindChoice,
		Name:        "model_report_reviewer",
	},
	{
		ByProfile:   true,
		Choices:     modelChoices,
		Default:     "",
		Description: "The model ele:researcher runs on in this profile; empty for its agent file's, sonnet.",
		Kind:        KindChoice,
		Name:        "model_researcher",
	},
	{
		ByProfile:   true,
		Choices:     modelChoices,
		Default:     "",
		Description: "The model /ele:review's Conventions and Spec reviewers run on in this profile; empty for sonnet. Its Bugs reviewer follows the session's model.",
		Kind:        KindChoice,
		Name:        "model_review_reader",
	},
	{
		ByProfile:   true,
		Choices:     modelChoices,
		Default:     "",
		Description: "The model ele:session-reviewer, /ele:checkpoint's Bugs and small-mode reviewer, runs on in this profile; empty for the session's.",
		Kind:        KindChoice,
		Name:        "model_session_reviewer",
	},
	{
		Default:     true,
		Description: "Asks for notes in the Stop hook once per stretch of work, and again an hour after the ask with work since; off, /ele:remember still works.",
		Kind:        KindBoolean,
		Name:        "notes_ask",
	},
	{
		Default:     "",
		Description: "An absolute or ~/ path to the folder ele:recipe writes an approved recipe to once, linking each profile's skills/<name> to it; empty writes into each profile's skills folder.",
		Kind:        KindFolder,
		Name:        "recipe_dir",
	},
	{
		Default:     true,
		Description: "Has /ele:wrap offer a reusable procedure the session ran as a user skill; off, /ele:recipe still works when typed.",
		Kind:        KindBoolean,
		Name:        "recipes",
	},
	{
		Default:     true,
		Description: "Shows each open reminder in the start block from its due date until closed; off, due plan candidates and the candidate review nudge still show.",
		Kind:        KindBoolean,
		Name:        "reminders",
	},
	{
		Default:     "",
		Description: "An absolute or ~/ path to the voice file ele:write-report drafts reports and pull request bodies from, in place of the shipped one; empty for the shipped one.",
		Kind:        KindPath,
		Name:        "report_voice",
	},
	{
		Default:     "",
		Description: "An absolute or ~/ path to the voice file ele:review drafts comments from, in place of the shipped one; empty for the shipped one.",
		Kind:        KindPath,
		Name:        "review_voice",
	},
	{
		Default:     false,
		Description: "Lets a run tab commit through ele run commit, after its checkpoint and on the user's yes in the coordinator or under auto-pilot; off, it refuses.",
		Kind:        KindBoolean,
		Name:        "run_commits",
	},
	{
		ByProfile:   true,
		Choices:     modelChoices,
		Default:     "",
		Description: "The model a run's tabs start on, read in the coordinator's profile and passed as --model to each tab's launcher unless it carries its own; empty for the launcher's.",
		Kind:        KindChoice,
		Name:        "run_tab_model",
	},
}

func CheckScope(name string, scope Scope) error {
	option, known := Lookup(name)
	if !known {
		return unknownOption(name)
	}
	if option.ByProfile && scope.Owner != "" {
		return fmt.Errorf("%s varies by profile, not by owner; use --profile", name)
	}
	if !option.ByProfile && scope.Profile != "" {
		return fmt.Errorf("%s varies by owner, not by profile; use --owner", name)
	}
	return nil
}

func Defaults() Config {
	return Config{
		Global:   map[string]json.RawMessage{},
		Owners:   map[string]map[string]json.RawMessage{},
		Profiles: map[string]map[string]json.RawMessage{},
	}
}

func Load(path string) (Config, error) {
	config := Defaults()
	content, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return config, nil
	}
	if err != nil {
		return config, fmt.Errorf("read %s: %w", path, err)
	}
	var top map[string]json.RawMessage
	if err = json.Unmarshal(content, &top); err != nil {
		return config, fmt.Errorf("parse %s: %w", path, err)
	}
	// A slice, not a map: the error names the same key every time.
	for _, scoped := range []struct {
		key    string
		target *map[string]map[string]json.RawMessage
	}{{key: ownersKey, target: &config.Owners}, {key: profilesKey, target: &config.Profiles}} {
		key, target := scoped.key, scoped.target
		raw, ok := top[key]
		if !ok {
			continue
		}
		delete(top, key)
		if err = json.Unmarshal(raw, target); err != nil {
			return config, fmt.Errorf("parse %s: %s: %w", path, key, err)
		}
		// A null value unmarshals to a nil map, which Set would write to.
		if *target == nil {
			*target = map[string]map[string]json.RawMessage{}
		}
		for name, values := range *target {
			if values == nil {
				(*target)[name] = map[string]json.RawMessage{}
			}
		}
	}
	if top != nil {
		config.Global = top
	}
	scopes := config.scopes()
	for _, scope := range slices.Sorted(maps.Keys(scopes)) {
		for _, name := range slices.Sorted(maps.Keys(scopes[scope])) {
			option, known := Lookup(name)
			if !known || misplaced(option, scope) {
				continue
			}
			if _, err = decode(option, scopes[scope][name]); err != nil {
				return config, fmt.Errorf("parse %s: %s%s: %w", path, scope, name, err)
			}
		}
	}
	return config, nil
}

func Lookup(name string) (Option, bool) {
	index := slices.IndexFunc(Options, func(option Option) bool { return option.Name == name })
	if index < 0 {
		return Option{}, false
	}
	return Options[index], true
}

func Save(path string, config Config) error {
	top := maps.Clone(config.Global)
	if top == nil {
		top = map[string]json.RawMessage{}
	}
	for key, scoped := range map[string]map[string]map[string]json.RawMessage{ownersKey: config.Owners, profilesKey: config.Profiles} {
		kept := map[string]map[string]json.RawMessage{}
		for name, values := range scoped {
			if len(values) > 0 {
				kept[name] = values
			}
		}
		if len(kept) == 0 {
			continue
		}
		encoded, err := json.Marshal(kept)
		if err != nil {
			return fmt.Errorf("encode config: %w", err)
		}
		top[key] = encoded
	}
	content, err := json.MarshalIndent(top, "", "  ")
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	if err = atomicfile.Write(path, append(content, '\n')); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

func (c Config) Dropped() []string {
	var dropped []string
	for scope, values := range c.scopes() {
		for name, raw := range values {
			option, known := Lookup(name)
			if !known || option.Kind != KindList || misplaced(option, scope) {
				continue
			}
			var value string
			if json.Unmarshal(raw, &value) != nil {
				continue
			}
			if _, gone := listMembers(option, value); len(gone) > 0 {
				dropped = append(dropped, fmt.Sprintf("%s%s: %s", scope, name, strings.Join(gone, ", ")))
			}
		}
	}
	slices.Sort(dropped)
	return dropped
}

func (c Config) Misplaced() []string {
	var misplacedKeys []string
	for scope, values := range c.scopes() {
		for name := range values {
			if option, known := Lookup(name); known && misplaced(option, scope) {
				misplacedKeys = append(misplacedKeys, scope+name)
			}
		}
	}
	slices.Sort(misplacedKeys)
	return misplacedKeys
}

func (c *Config) Set(name string, scope Scope, text string) error {
	if err := checkWrite(name, scope); err != nil {
		return err
	}
	option, _ := Lookup(name)
	parsed, err := parse(option, text)
	if err != nil {
		return err
	}
	encoded, err := json.Marshal(parsed)
	if err != nil {
		return err
	}
	scoped, key := c.scoped(option, scope)
	if key == "" {
		if c.Global == nil {
			c.Global = map[string]json.RawMessage{}
		}
		c.Global[name] = encoded
		return nil
	}
	if *scoped == nil {
		*scoped = map[string]map[string]json.RawMessage{}
	}
	if (*scoped)[key] == nil {
		(*scoped)[key] = map[string]json.RawMessage{}
	}
	(*scoped)[key][name] = encoded
	return nil
}

func (c Config) Unknown() []string {
	var unknown []string
	for scope, values := range c.scopes() {
		for name := range values {
			if _, known := Lookup(name); !known {
				unknown = append(unknown, scope+name)
			}
		}
	}
	slices.Sort(unknown)
	return unknown
}

// Unset needs no --owner for an owner-only option: nothing reads its global value, so clearing it turns nothing off.
func (c *Config) Unset(name string, scope Scope) (bool, error) {
	if err := CheckScope(name, scope); err != nil {
		return false, err
	}
	option, _ := Lookup(name)
	values := c.Global
	if scoped, key := c.scoped(option, scope); key != "" {
		values = (*scoped)[key]
	}
	if _, stored := values[name]; !stored {
		return false, nil
	}
	delete(values, name)
	return true, nil
}

func (c Config) Value(name string, scope Scope) (Value, error) {
	option, known := Lookup(name)
	if !known {
		return Value{}, unknownOption(name)
	}
	if option.ByProfile {
		if raw, stored := c.Profiles[scope.Profile][name]; scope.Profile != "" && stored {
			value, err := decode(option, raw)
			return Value{Name: name, Profile: scope.Profile, Source: SourceProfile, Value: value}, err
		}
	} else if raw, stored := c.Owners[scope.Owner][name]; scope.Owner != "" && stored {
		value, err := decode(option, raw)
		return Value{Name: name, Owner: scope.Owner, Source: SourceOwner, Value: value}, err
	}
	if raw, stored := c.Global[name]; stored && !option.OwnerOnly {
		value, err := decode(option, raw)
		return Value{Name: name, Source: SourceGlobal, Value: value}, err
	}
	return Value{Name: name, Source: SourceDefault, Value: option.Default}, nil
}

// An empty key means the global value.
func (c *Config) scoped(option Option, scope Scope) (*map[string]map[string]json.RawMessage, string) {
	if option.ByProfile {
		return &c.Profiles, scope.Profile
	}
	return &c.Owners, scope.Owner
}

func (c Config) scopes() map[string]map[string]json.RawMessage {
	scopes := map[string]map[string]json.RawMessage{"": c.Global}
	for owner, values := range c.Owners {
		scopes[ownersKey+"."+owner+"."] = values
	}
	for profile, values := range c.Profiles {
		scopes[profilesKey+"."+profile+"."] = values
	}
	return scopes
}

func checkWrite(name string, scope Scope) error {
	if err := CheckScope(name, scope); err != nil {
		return err
	}
	if option, _ := Lookup(name); option.OwnerOnly && scope.Owner == "" {
		return fmt.Errorf("%s is set per owner only; use --owner", name)
	}
	return nil
}

func misplaced(option Option, scope string) bool {
	if option.OwnerOnly && scope == "" {
		return true
	}
	if option.ByProfile {
		return strings.HasPrefix(scope, ownersKey+".")
	}
	return strings.HasPrefix(scope, profilesKey+".")
}

func decode(option Option, raw json.RawMessage) (any, error) {
	switch option.Kind {
	case KindBoolean:
		var value bool
		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, fmt.Errorf("want a boolean, got %s", raw)
		}
		return value, nil
	case KindChoice:
		var value string
		if err := json.Unmarshal(raw, &value); err != nil || !slices.Contains(option.Choices, value) {
			return nil, fmt.Errorf("want one of %s, got %s", strings.Join(option.Choices, ", "), raw)
		}
		return value, nil
	case KindInteger:
		// null unmarshals into an int as 0, which would turn an option off unasked.
		var value int
		if err := json.Unmarshal(raw, &value); err != nil || value < 0 || string(raw) == "null" {
			return nil, fmt.Errorf("want a whole number of 0 or more, got %s", raw)
		}
		return value, nil
	case KindFolder, KindPath:
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, fmt.Errorf("want a path, got %s", raw)
		}
		return expandPath(value)
	case KindList:
		var value string
		if err := json.Unmarshal(raw, &value); err != nil {
			return nil, fmt.Errorf("want a comma-separated list of %s, got %s", strings.Join(option.Choices, ", "), raw)
		}
		kept, _ := listMembers(option, value)
		return strings.Join(kept, ","), nil
	}
	return nil, fmt.Errorf("option %s has unknown kind %q", option.Name, option.Kind)
}

func expandPath(path string) (string, error) {
	if rest, ok := strings.CutPrefix(path, "~/"); ok {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		return filepath.Join(home, rest), nil
	}
	if !filepath.IsAbs(path) {
		return "", fmt.Errorf("want an absolute or ~/ path, got %q", path)
	}
	return path, nil
}

func listMembers(option Option, value string) ([]string, []string) {
	var kept, dropped []string
	for member := range strings.SplitSeq(value, ",") {
		switch member = strings.TrimSpace(member); {
		case member == "":
		case slices.Contains(option.Choices, member):
			kept = append(kept, member)
		default:
			dropped = append(dropped, member)
		}
	}
	kept = slices.DeleteFunc(slices.Clone(option.Choices), func(choice string) bool { return !slices.Contains(kept, choice) })
	return kept, dropped
}

func parse(option Option, text string) (any, error) {
	switch option.Kind {
	case KindBoolean:
		value, err := strconv.ParseBool(text)
		if err != nil {
			return nil, fmt.Errorf("%s takes true or false, not %q", option.Name, text)
		}
		return value, nil
	case KindChoice:
		if !slices.Contains(option.Choices, text) {
			return nil, fmt.Errorf("%s takes one of %s, not %q", option.Name, strings.Join(option.Choices, ", "), text)
		}
		return text, nil
	case KindInteger:
		value, err := strconv.Atoi(text)
		if err != nil || value < 0 {
			return nil, fmt.Errorf("%s takes a whole number of 0 or more, not %q", option.Name, text)
		}
		return value, nil
	case KindFolder, KindPath:
		path, err := expandPath(text)
		if err != nil {
			return nil, fmt.Errorf("%s takes an absolute or ~/ path, not %q; ele config unset %s returns it to its default", option.Name, text, option.Name)
		}
		check := readableFile
		if option.Kind == KindFolder {
			check = folder
		}
		if err = check(path); err != nil {
			return nil, fmt.Errorf("%s: %w", option.Name, err)
		}
		// Stored as typed, so a config.json holding ~/ stays valid on a machine with another home.
		return text, nil
	case KindList:
		kept, dropped := listMembers(option, text)
		if len(dropped) > 0 {
			return nil, fmt.Errorf("%s takes any of %s separated by commas, not %q", option.Name, strings.Join(option.Choices, ", "), text)
		}
		return strings.Join(kept, ","), nil
	}
	return nil, fmt.Errorf("option %s has unknown kind %q", option.Name, option.Kind)
}

func folder(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a folder", path)
	}
	return nil
}

// Stat before Open: opening a FIFO blocks until a writer appears.
func readableFile(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file", path)
	}
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	return file.Close()
}

func unknownOption(name string) error {
	names := make([]string, 0, len(Options))
	for _, option := range Options {
		names = append(names, option.Name)
	}
	return fmt.Errorf("no option %q; options: %s", name, strings.Join(names, ", "))
}
