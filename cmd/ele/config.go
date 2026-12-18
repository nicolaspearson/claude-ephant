package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/nicolaspearson/claude-ephant/internal/atomicfile"
	"github.com/nicolaspearson/claude-ephant/internal/config"
	"github.com/nicolaspearson/claude-ephant/internal/datadir"
	"github.com/nicolaspearson/claude-ephant/internal/index"
	"github.com/nicolaspearson/claude-ephant/internal/ownermap"
	"github.com/nicolaspearson/claude-ephant/internal/profile"
)

// As of 2026-10-22 set by Claude Code in every process it starts, `!` commands included, and as of 2026-12-08 by omp
// 19.4.9 in every shell it runs.
const sessionVariable = "CLAUDECODE"

type configScope struct {
	config.Scope
	dataDirectory string
}

var configCommands = map[string]struct {
	arguments int
	run       func(scope configScope, arguments []string, stdout io.Writer, stderr io.Writer) error
	writes    bool
}{
	"get":   {arguments: 1, run: configGet},
	"list":  {arguments: 0, run: configList},
	"set":   {arguments: 2, run: configSet, writes: true},
	"unset": {arguments: 1, run: configUnset, writes: true},
}

// A profile whose name another holds has no name to key on, so it reads the global value.
func checkProfile(name string) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	roots, _, err := profile.Discover(home, os.Getenv)
	if err != nil {
		return err
	}
	names := make([]string, 0, len(roots))
	for _, root := range roots {
		names = append(names, root.Name)
	}
	if !slices.Contains(names, name) {
		return fmt.Errorf("no profile %q found; profiles: %s", name, strings.Join(names, ", "))
	}
	return nil
}

func colourOn(settings config.Config, owner string) bool {
	value, err := settings.Value("colour", config.Scope{Owner: owner})
	return err != nil || value.Value == true
}

func compactHintAt(settings config.Config, owner string) int {
	value, err := settings.Value("compact_hint_at", config.Scope{Owner: owner})
	if threshold, ok := value.Value.(int); err == nil && ok {
		return threshold
	}
	option, _ := config.Lookup("compact_hint_at")
	return option.Default.(int)
}

func configCommand(_ context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) == 0 {
		return misuse("config", args, stdout, stderr)
	}
	command, ok := configCommands[args[0]]
	if !ok {
		return misuse("config", args, stdout, stderr)
	}
	flags := newFlagSet("config "+args[0], stderr)
	owner := flags.String("owner", "", "a listed owner; get and list default to the owner here, set and unset to the global value")
	profileName := flags.String("profile", "", "a profile ele has found, Claude Code's or omp's; get and list default to the session's profile, set and unset to the global value")
	arguments, err := parseInterspersed(flags, args[1:])
	if err != nil || len(arguments) != command.arguments {
		return rejectCall(flags, err, stdout, stderr)
	}
	// list takes both: each option reads its own axis.
	if command.arguments > 0 {
		if err = config.CheckScope(arguments[0], config.Scope{Owner: *owner, Profile: *profileName}); err != nil {
			fmt.Fprintf(stderr, "ele: %v\n", err)
			return 1
		}
	}
	// A deterrent, not a lock: Claude can still write config.json. A changed option shows in the start block.
	if command.writes && os.Getenv(sessionVariable) != "" {
		fmt.Fprintf(stderr, "ele: config %s changes ele for every session, so it refuses to run inside one; the user runs it outside the session: ele config %s\n", args[0], strings.Join(args, " "))
		return 1
	}
	scope, err := resolveConfigScope(*owner, *profileName, !command.writes)
	if err == nil {
		err = command.run(scope, arguments, stdout, stderr)
	}
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	return 0
}

func configGet(scope configScope, arguments []string, stdout io.Writer, stderr io.Writer) error {
	value, err := loadConfig(scope.dataDirectory, stderr).Value(arguments[0], scope.Scope)
	if err != nil {
		return err
	}
	fmt.Fprintln(stdout, value.Value)
	return nil
}

func configList(scope configScope, _ []string, stdout io.Writer, stderr io.Writer) error {
	settings := loadConfig(scope.dataDirectory, stderr)
	if scope.Owner == "" {
		fmt.Fprintf(stdout, "For profile %s:\n", scope.Profile)
	} else {
		fmt.Fprintf(stdout, "For owner %s, profile %s:\n", scope.Owner, scope.Profile)
	}
	table := tabwriter.NewWriter(stdout, 0, 4, 2, ' ', 0)
	for _, option := range config.Options {
		value, err := settings.Value(option.Name, scope.Scope)
		if err != nil {
			return err
		}
		fmt.Fprintf(table, "%s\t%s\t(%s)\n", option.Name, displayValue(value.Value), describeSource(settings, value))
		fmt.Fprintf(table, "  %s\n", option.Description)
	}
	if err := table.Flush(); err != nil {
		return err
	}
	if unknown := settings.Unknown(); len(unknown) > 0 {
		fmt.Fprintf(stdout, "Ignored, no such option: %s\n", strings.Join(unknown, ", "))
	}
	if misplaced := settings.Misplaced(); len(misplaced) > 0 {
		fmt.Fprintf(stdout, "Ignored, set for an axis the option does not vary by, or globally where it is set per owner only: %s\n", strings.Join(misplaced, ", "))
	}
	if dropped := settings.Dropped(); len(dropped) > 0 {
		fmt.Fprintf(stdout, "Ignored, a member the option no longer takes: %s\n", strings.Join(dropped, "; "))
	}
	return nil
}

func configPath(dataDirectory string) string {
	return filepath.Join(dataDirectory, "config.json")
}

func configSet(scope configScope, arguments []string, stdout io.Writer, _ io.Writer) error {
	path := configPath(scope.dataDirectory)
	unlock, err := atomicfile.Lock(path + ".lock")
	if err != nil {
		return err
	}
	defer unlock()
	settings, err := config.Load(path)
	if err != nil {
		return fmt.Errorf("%w; fix or remove it before setting an option", err)
	}
	if err = settings.Set(arguments[0], scope.Scope, arguments[1]); err != nil {
		return err
	}
	if err = config.Save(path, settings); err != nil {
		return err
	}
	value, err := settings.Value(arguments[0], scope.Scope)
	if err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Set %s to %v %s.\n", arguments[0], value.Value, scopeName(scope.Scope))
	return nil
}

func configUnset(scope configScope, arguments []string, stdout io.Writer, _ io.Writer) error {
	path := configPath(scope.dataDirectory)
	unlock, err := atomicfile.Lock(path + ".lock")
	if err != nil {
		return err
	}
	defer unlock()
	settings, err := config.Load(path)
	if err != nil {
		return fmt.Errorf("%w; fix or remove it before unsetting an option", err)
	}
	removed, err := settings.Unset(arguments[0], scope.Scope)
	if err != nil {
		return err
	}
	if !removed {
		fmt.Fprintf(stdout, "%s has no value set %s.\n", arguments[0], scopeName(scope.Scope))
		return nil
	}
	if err = config.Save(path, settings); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "Unset %s %s.\n", arguments[0], scopeName(scope.Scope))
	return nil
}

func describeSource(settings config.Config, value config.Value) string {
	var override string
	switch value.Source {
	case config.SourceOwner:
		override = "owner " + value.Owner
	case config.SourceProfile:
		override = "profile " + value.Profile
	default:
		return value.Source
	}
	global, err := settings.Value(value.Name, config.Scope{})
	if err != nil {
		return override
	}
	return fmt.Sprintf("%s; %s %s", override, global.Source, displayValue(global.Value))
}

// Quoted so an empty value does not read as missing.
func displayValue(value any) string {
	if value == "" {
		return `""`
	}
	return fmt.Sprint(value)
}

// A file that does not parse reads as defaults, so a broken edit leaves the checkpoint gate on.
func loadConfig(dataDirectory string, stderr io.Writer) config.Config {
	settings, err := config.Load(configPath(dataDirectory))
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v; every option reads as its default\n", err)
		return config.Defaults()
	}
	return settings
}

func notesAskOn(settings config.Config, owner string) bool {
	value, err := settings.Value("notes_ask", config.Scope{Owner: owner})
	return err != nil || value.Value == true
}

func offDefaults(settings config.Config, scope config.Scope) []string {
	var lines []string
	for _, option := range config.Options {
		value, err := settings.Value(option.Name, scope)
		if err != nil || value.Value == option.Default {
			continue
		}
		lines = append(lines, fmt.Sprintf("%s %v (%s)", option.Name, value.Value, describeSource(settings, value)))
	}
	return lines
}

func profileModel(name string) (string, error) {
	dataDirectory, err := datadir.Path()
	if err != nil {
		return "", err
	}
	value, _ := loadConfig(dataDirectory, io.Discard).Value(name, config.Scope{Profile: noteProfile()})
	alias, _ := value.Value.(string)
	return alias, nil
}

func resolveConfigScope(owner string, profileName string, here bool) (configScope, error) {
	dataDirectory, err := datadir.Path()
	if err != nil {
		return configScope{}, err
	}
	ownerMap, err := ownermap.Load(filepath.Join(dataDirectory, "owner-map.json"))
	if err != nil {
		return configScope{}, err
	}
	if owner != "" && !slices.Contains(ownerMap.Owners, owner) {
		return configScope{}, fmt.Errorf("owner-map.json does not list owner %q; ele owner add %s lists it", owner, owner)
	}
	if profileName != "" {
		if err = checkProfile(profileName); err != nil {
			return configScope{}, err
		}
	}
	scope := configScope{Scope: config.Scope{Owner: owner, Profile: profileName}, dataDirectory: dataDirectory}
	if !here {
		return scope, nil
	}
	if scope.Owner == "" {
		directory, err := os.Getwd()
		if err != nil {
			return configScope{}, err
		}
		_, scope.Owner = index.NewProjects(ownerMap).Resolve(directory)
	}
	if scope.Profile == "" {
		scope.Profile = noteProfile()
	}
	return scope, nil
}

func scopeName(scope config.Scope) string {
	switch {
	case scope.Owner != "":
		return "for owner " + scope.Owner
	case scope.Profile != "":
		return "for profile " + scope.Profile
	}
	return "globally"
}
