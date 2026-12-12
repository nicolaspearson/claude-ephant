package main

import (
	"cmp"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	guardAsk      = "ask"
	guardDeny     = "deny"
	guardReadOnly = "a read-only tab changes nothing in its checkout"
)

var (
	guardShells = []string{"bash", "dash", "sh", "zsh"}
	// A wrapper runs the words after its options; the letters are its options that take a value.
	guardWrappers = map[string]string{"command": "", "env": "CSu", "exec": "a", "nohup": "", "time": "fo", "xargs": "EIJLPRSdns"}
	// Each changes every path it is given, mv its sources too.
	guardWriters = []string{"mkdir", "mv", "rm", "tee", "touch"}
)

type guardRules struct {
	checkout  string
	deny      []string
	directory string
	readOnly  bool
}

// guardVerdict judges a Bash command a run tab is about to run: deny, ask, or an empty decision for neither. It never
// allows, so the user's own permission rules still judge what passes. It reads the command line and no further: a
// script's own commands, an alias, and a command whose name a variable or a substitution supplies pass unread.
func guardVerdict(command string, rules guardRules) (decision string, reason string) {
	scan, ok := scanShell(command)
	if !ok {
		return guardAsk, "this command does not parse, so the user must allow it"
	}
	take := func(found string, why string) {
		if found == guardDeny && decision != guardDeny || found == guardAsk && decision == "" {
			decision, reason = found, why
		}
	}
	for _, body := range scan.nested {
		take(guardVerdict(body, rules))
	}
	if rules.readOnly && slices.ContainsFunc(scan.targets, rules.holds) {
		take(guardDeny, guardReadOnly)
	}
	for _, words := range scan.commands {
		take(rules.judge(words))
	}
	return decision, reason
}

// A spec's deny glob is matched whole against a command's words joined by one space, with * any run of characters
// and nothing else special: a rule the spec's author reads at a glance, where checkpoint.MatchGlob's bracket classes
// and ? would turn a path holding either into a pattern.
func denied(glob string, command string) bool {
	pattern := strings.ReplaceAll(regexp.QuoteMeta(glob), `\*`, ".*")
	matched, err := regexp.MatchString("(?s)^"+pattern+"$", command)
	return err == nil && matched
}

// holds is whether the path is inside the tab's checkout, a relative one taken against the directory the command
// runs in. A path opening with a variable, or an fd duplicate the scan marks &n, names nothing the scan can place,
// and is outside; a substitution is already gone from the path.
func (rules guardRules) holds(path string) bool {
	if rules.checkout == "" || path == "" || strings.ContainsAny(path[:1], "$&") {
		return false
	}
	if path == "~" || strings.HasPrefix(path, "~/") {
		path = filepath.Join(os.Getenv("HOME"), path[1:])
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(cmp.Or(rules.directory, rules.checkout), path)
	}
	relative, err := filepath.Rel(realPath(rules.checkout), realPath(path))
	return err == nil && filepath.IsLocal(relative)
}

func (rules guardRules) judge(words []string) (decision string, reason string) {
	for len(words) > 0 && (assignment.MatchString(words[0]) || slices.Contains(loopWords, words[0])) {
		words = words[1:]
	}
	if len(words) == 0 {
		return "", ""
	}
	name, args := filepath.Base(words[0]), words[1:]
	ele := name == "ele" && len(args) > 1 && args[0] == "run"
	switch {
	case name == "git" && gitIsWork(args):
		return guardDeny, "git writes go through ele run commit; push and deploy are the user's"
	case name == "rex":
		return guardDeny, "a run tab does not drive Rex"
	case ele && args[1] == "mode":
		return guardDeny, "the user switches a run's mode"
	case ele && args[1] == "commit" && rules.readOnly:
		return guardDeny, "a read-only tab commits nothing"
	}
	for _, glob := range rules.deny {
		if denied(glob, strings.Join(words, " ")) || denied(glob, strings.Join(append([]string{name}, args...), " ")) {
			return guardDeny, fmt.Sprintf("the spec denies %s in this repository", glob)
		}
	}
	operands := slices.DeleteFunc(slices.Clone(args), func(arg string) bool { return strings.HasPrefix(arg, "-") })
	var written []string
	switch {
	case !rules.readOnly:
	case slices.Contains(guardWriters, name):
		written = operands
	case name == "sed" && sedIsWork(args):
		written = sedFiles(args)
	case name == "cp" && len(operands) > 0:
		written = operands[len(operands)-1:]
	}
	if slices.ContainsFunc(written, rules.holds) {
		return guardDeny, guardReadOnly
	}
	_, wraps := guardWrappers[name]
	switch {
	case name == "eval":
		return guardAsk, "eval runs text the guard does not read, so the user must allow it"
	// command -v and -V name a command and run none.
	case name == "command" && len(args) > 0 && (args[0] == "-v" || args[0] == "-V"):
	case wraps:
		command, line := wrapped(name, args)
		if line != "" {
			return guardVerdict(line, rules)
		}
		return rules.judge(command)
	case slices.Contains(guardShells, name):
		if text, handed := shellString(args); handed {
			return guardVerdict(text, rules)
		}
	}
	return "", ""
}

// The path with its symlinks resolved as far as it exists, so /tmp and /private/tmp name one place.
func realPath(path string) string {
	path = filepath.Clean(path)
	for missing := ""; ; {
		if resolved, err := filepath.EvalSymlinks(path); err == nil {
			return filepath.Join(resolved, missing)
		}
		parent := filepath.Dir(path)
		if parent == path {
			return filepath.Join(path, missing)
		}
		path, missing = parent, filepath.Join(filepath.Base(path), missing)
	}
}

func sedFiles(args []string) []string {
	var files []string
	scripted := false
	for at := 0; at < len(args); at++ {
		switch arg := args[at]; {
		case arg == "--expression" || len(arg) > 1 && arg[0] == '-' && arg[1] != '-' && strings.HasSuffix(arg, "e"):
			scripted = true
			at++
		case strings.HasPrefix(arg, "--expression="):
			scripted = true
		case strings.HasPrefix(arg, "-") || arg == "":
		default:
			files = append(files, arg)
		}
	}
	// With no -e the first operand is the script.
	if !scripted && len(files) > 0 {
		files = files[1:]
	}
	return files
}

// The string a shell runs, and whether -c handed it one: with -c in any of its options, alone or in a cluster such
// as -lc, the string is the first word that is no option, as bash reads it. Each o or O in a cluster takes the next
// word as its value, as --rcfile and --init-file do; -- is passed over like any long option.
func shellString(args []string) (text string, handed bool) {
	for at := 0; at < len(args); at++ {
		switch arg := args[at]; {
		case arg == "--rcfile" || arg == "--init-file":
			at++
		case strings.HasPrefix(arg, "--"):
		case strings.HasPrefix(arg, "-") || strings.HasPrefix(arg, "+"):
			handed = handed || arg[0] == '-' && strings.Contains(arg, "c")
			at += strings.Count(arg, "o") + strings.Count(arg, "O")
		default:
			return arg, handed
		}
	}
	return "", false
}

// The command a wrapper runs: the words after its options. In a cluster the first of its valued letters takes the
// rest of the cluster as its value, else the next word. An assignment after the options is dropped as any command's
// leading one is. env's -S and --split-string hand it a command line of its own instead, the option's value and the
// words after it.
func wrapped(name string, args []string) (command []string, line string) {
	for len(args) > 0 {
		arg, rest := args[0], args[1:]
		value, attached := strings.CutPrefix(arg, "--split-string=")
		valued := strings.IndexAny(arg, guardWrappers[name])
		switch {
		case name == "env" && attached:
			return nil, strings.Join(append([]string{value}, rest...), " ")
		case name == "env" && arg == "--split-string":
			return nil, strings.Join(rest, " ")
		case !strings.HasPrefix(arg, "-"):
			return args, ""
		case strings.HasPrefix(arg, "--") || valued < 0:
			args = rest
		default:
			if value = arg[valued+1:]; value == "" && len(rest) > 0 {
				value, rest = rest[0], rest[1:]
			}
			if name == "env" && arg[valued] == 'S' {
				return nil, strings.Join(append([]string{value}, rest...), " ")
			}
			args = rest
		}
	}
	return nil, ""
}
