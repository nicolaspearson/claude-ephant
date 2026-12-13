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
	guardDeny       = "deny"
	guardEval       = "eval runs text the guard does not read; write the command out, or put it in a script file and run that"
	guardGitEnv     = "a variable set or exported for git, as GIT_EXTERNAL_DIFF or GIT_CONFIG_COUNT is, can make a read run a command or write a file; run git and ele without it"
	guardReadOnly   = "a read-only tab changes nothing in its checkout"
	guardStdin      = "a shell or interpreter reading its commands on stdin runs text the guard does not read; edit files with the Edit tool, or write the program to a script file and run that"
	guardUnparsed   = "the guard cannot parse this command; split it into simpler commands, edit files with the Edit tool, or write a script file and run that"
	guardUnreadable = "unreadable"
)

var (
	findRuns       = []string{"-exec", "-execdir", "-ok", "-okdir"}
	guardExporters = []string{"declare", "export", "local", "readonly", "typeset"}
	// Keyed by the name with any version after it trimmed, as python3.12 is python.
	guardInterpreters = map[string]interpreterOptions{
		"node":   {ends: []string{"--eval", "--print", "--run", "--test", "--v8-options"}, inline: "ep", quits: "hv", valued: "Cr"},
		"perl":   {inline: "eE", quits: "hvV", valued: "IMm"},
		"python": {inline: "cm", quits: "?hV", valued: "WX"},
		"ruby":   {inline: "e", quits: "hv", valued: "CEIr"},
	}
	guardShells = []string{"bash", "dash", "sh", "zsh"}
	// A wrapper runs the words after its options; the letters are its options that take a value. timeout's first
	// word after them is its duration.
	guardWrappers = map[string]string{"builtin": "", "command": "", "env": "CSu", "exec": "a", "nice": "n", "nohup": "", "stdbuf": "eio", "time": "fo", "timeout": "ks", "xargs": "EIJLPRSdns"}
	// Each changes every path it is given, mv its sources too.
	guardWriters = []string{"mkdir", "mv", "rm", "tee", "touch"}
)

type guardRules struct {
	checkout  string
	deny      []string
	directory string
	readOnly  bool
}

// An interpreter's short options are letters: inline hands it its program, quits has it print and exit, as -h and -v
// do, and valued takes the rest of its cluster as its value, else the next word. ends are its long options that hand
// it a program or run something other than stdin, beside --help and --version, which every one has.
type interpreterOptions struct {
	ends   []string
	inline string
	quits  string
	valued string
}

// guardVerdict judges a Bash command a run tab is about to run: deny, or an empty decision. It never allows, so the
// user's own permission rules still judge what passes, and never asks, since nobody may be watching the tab. It reads
// the command line and no further: a script's own commands, an interpreter's inline code, an alias, a wrapper it does
// not list, and a command whose name a variable or a substitution supplies pass unread.
func guardVerdict(command string, rules guardRules) (string, string) {
	decision, reason := rules.read(command, nil)
	if decision == guardUnreadable {
		decision = guardDeny
	}
	return decision, reason
}

// inherited are assignments made before the line, as a wrapper's or a shell's caller made them; every command in it
// runs with them.
func (rules guardRules) read(command string, inherited []string) (decision string, reason string) {
	scan, ok := scanShell(command)
	if !ok {
		return guardUnreadable, guardUnparsed
	}
	take := func(found string, why string) {
		decision, reason = firmer(decision, reason, found, why)
	}
	for _, body := range scan.nested {
		take(rules.read(body, inherited))
	}
	if rules.readOnly && slices.ContainsFunc(scan.targets, rules.holds) {
		take(guardDeny, guardReadOnly)
	}
	for _, words := range scan.commands {
		take(rules.judge(append(slices.Clone(inherited), words...)))
	}
	return decision, reason
}

// git reads its global config under HOME or XDG_CONFIG_HOME.
func configVariable(arg string) bool {
	return gitVariable(arg) || slices.Contains([]string{"HOME", "XDG_CONFIG_HOME"}, variableName(arg))
}

// A spec's deny glob is matched whole against a command's words joined by one space, with * any run of characters
// and nothing else special: a rule the spec's author reads at a glance, where checkpoint.MatchGlob's bracket classes
// and ? would turn a path holding either into a pattern.
func denied(glob string, command string) bool {
	pattern := strings.ReplaceAll(regexp.QuoteMeta(glob), `\*`, ".*")
	matched, err := regexp.MatchString("(?s)^"+pattern+"$", command)
	return err == nil && matched
}

// The commands find's -exec, -execdir, -ok and -okdir actions run, each its words up to the ; or + that ends it.
func findCommands(args []string) [][]string {
	var commands [][]string
	for at := 0; at < len(args); at++ {
		if !slices.Contains(findRuns, args[at]) {
			continue
		}
		end := at + 1
		for end < len(args) && args[end] != ";" && args[end] != "+" {
			end++
		}
		commands = append(commands, args[at+1:end])
		at = end
	}
	return commands
}

// A readable deny outranks an unreadable one: its reason still holds once the unreadable part is rewritten.
func firmer(decision string, reason string, found string, why string) (string, string) {
	if found == guardDeny && decision != guardDeny || found == guardUnreadable && decision == "" {
		return found, why
	}
	return decision, reason
}

// git reads PAGER when GIT_PAGER and core.pager are unset.
func gitVariable(arg string) bool {
	name := variableName(arg)
	return strings.HasPrefix(name, "GIT_") || name == "PAGER"
}

// holds is whether the path is inside the tab's checkout, a relative one taken against the directory the command
// runs in. $PWD, which the scan also writes for a pwd substitution, is that directory. A path opening with any other
// variable, or an fd duplicate the scan marks &n, names nothing the scan can place, and is outside; any other
// substitution is already gone from the path.
func (rules guardRules) holds(path string) bool {
	for _, name := range []string{"$PWD", "${PWD}"} {
		if rest, ok := strings.CutPrefix(path, name); ok {
			path = cmp.Or(rules.directory, rules.checkout) + rest
		}
	}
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
	var assignments []string
	assignedConfig := false
	for len(words) > 0 && (assignment.MatchString(words[0]) || slices.Contains(loopWords, words[0])) {
		if assignment.MatchString(words[0]) {
			assignments = append(assignments, words[0])
			assignedConfig = assignedConfig || configVariable(words[0])
		}
		words = words[1:]
	}
	carried := func(command []string) []string { return append(slices.Clone(assignments), command...) }
	if len(words) == 0 {
		// A bare assignment to an exported name reaches a later git or ele: a run tab's window exports the
		// GIT_CONFIG_ pairs, and HOME is always exported.
		if assignedConfig {
			return guardDeny, guardGitEnv
		}
		return "", ""
	}
	name, args := filepath.Base(words[0]), words[1:]
	ele := name == "ele" && len(args) > 1 && args[0] == "run"
	switch {
	case name == "git" && len(assignments) > 0,
		name == "ele" && assignedConfig, // ele runs git with the environment it gets.
		slices.Contains(guardExporters, name) && slices.ContainsFunc(args, configVariable),
		name == "for" && len(args) > 0 && configVariable(args[0]):
		return guardDeny, guardGitEnv
	case name == "git" && !rules.readOnly && rules.restoresNamedPaths(args):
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
	case name == "cp":
		if target := targetDirectory(args); target != "" {
			written = []string{target}
		} else if len(operands) > 0 {
			written = operands[len(operands)-1:]
		}
	case slices.Contains(guardWriters, name):
		written = operands
		if name == "mv" {
			if target := targetDirectory(args); target != "" {
				written = append(written, target)
			}
		}
	case name == "sed" && sedIsWork(args):
		written = sedFiles(args)
	case name == "tar" || name == "bsdtar" || name == "gtar":
		written = tarWrites(name, args)
	}
	if slices.ContainsFunc(written, rules.holds) {
		return guardDeny, guardReadOnly
	}
	_, wraps := guardWrappers[name]
	interpreter, interprets := guardInterpreters[strings.TrimRight(name, "0123456789.")]
	switch {
	case name == "eval":
		return guardUnreadable, guardEval
	// command -v and -V name a command and run none.
	case name == "command" && len(args) > 0 && (args[0] == "-v" || args[0] == "-V"):
	case wraps:
		command, line := wrapped(name, args)
		if line != "" {
			return rules.read(line, assignments)
		}
		if name == "timeout" && len(command) > 0 {
			command = command[1:]
		}
		judged, why := rules.judge(carried(command))
		// xargs hands what it runs the words it reads as arguments, and no commands on stdin.
		if name == "xargs" && why == guardStdin {
			return "", ""
		}
		return judged, why
	case name == "find":
		for _, command := range findCommands(args) {
			judged, why := rules.judge(carried(command))
			decision, reason = firmer(decision, reason, judged, why)
		}
		return decision, reason
	case slices.Contains(guardShells, name):
		text, handed, stdin := shellString(args)
		switch {
		case handed:
			return rules.read(text, assignments)
		case stdin:
			return guardUnreadable, guardStdin
		}
	case interprets && interpreter.readsStdin(args):
		return guardUnreadable, guardStdin
	}
	return "", ""
}

// readsStdin is whether the interpreter reads its program from stdin: no option hands it one inline, has it quit or
// run something else, and no word names its file; or the word naming it is -. Any other long option is passed over
// with no value.
func (options interpreterOptions) readsStdin(args []string) bool {
	for at := 0; at < len(args); at++ {
		arg := args[at]
		long, _, _ := strings.Cut(arg, "=")
		switch {
		case arg == "-":
			return true
		case arg == "--":
			return at+1 == len(args) || args[at+1] == "-"
		case long == "--version" || strings.HasPrefix(long, "--help") || slices.Contains(options.ends, long):
			return false
		case strings.HasPrefix(arg, "--"):
		case strings.HasPrefix(arg, "-"):
			for index, letter := range arg[1:] {
				if strings.ContainsRune(options.inline+options.quits, letter) {
					return false
				}
				if strings.ContainsRune(options.valued, letter) {
					if index == len(arg)-2 {
						at++
					}
					break
				}
			}
		default:
			return false
		}
	}
	return true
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

func (rules guardRules) restoresNamedPaths(args []string) bool {
	args, ok := gitCommand(args)
	if !ok || len(args) < 2 {
		return false
	}
	var paths []string
	switch {
	// Without -- first, checkout may take a path for a branch.
	case args[0] == "checkout" && args[1] == "--":
		paths = args[2:]
	case args[0] == "restore":
	options:
		for at := 1; at < len(args); at++ {
			switch arg := args[at]; {
			case arg == "--":
				paths = append(paths, args[at+1:]...)
				break options
			case arg == "--source=HEAD" || arg == "-sHEAD":
			case (arg == "--source" || arg == "-s") && at+1 < len(args) && args[at+1] == "HEAD":
				at++
			case strings.HasPrefix(arg, "-"):
				return false
			default:
				paths = append(paths, arg)
			}
		}
	}
	return len(paths) > 0 && !slices.ContainsFunc(paths, rules.widePath)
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

// The string a shell runs, whether -c handed it one, and whether it reads its commands on stdin: with -c in any of its
// options, alone or in a cluster such as -lc, the string is the first word that is no option, as bash reads it; a
// shell given -s and no -c, or given no word that is no option at all, reads stdin. Each o or O in a cluster takes the
// next word as its value, as --rcfile and --init-file do; -- is passed over like any long option.
func shellString(args []string) (text string, handed bool, stdin bool) {
	for at := 0; at < len(args); at++ {
		switch arg := args[at]; {
		case arg == "--rcfile" || arg == "--init-file":
			at++
		case strings.HasPrefix(arg, "--"):
		case strings.HasPrefix(arg, "-") || strings.HasPrefix(arg, "+"):
			handed = handed || arg[0] == '-' && strings.Contains(arg, "c")
			stdin = stdin || arg[0] == '-' && strings.Contains(arg, "s")
			at += strings.Count(arg, "o") + strings.Count(arg, "O")
		default:
			return arg, handed, stdin && !handed
		}
	}
	return "", false, true
}

// Member names, a -T list's paths and abbreviated long options are not read. GNU tar's -s takes no value, and its
// -F, -g, -H, -K, -L, -N and -V do.
func tarWrites(name string, args []string) []string {
	var mode, archive string
	var directories []string
	stdout := false
	valued := "bCfIsTX"
	if name == "gtar" {
		valued = "bCfFgHIKLNTVX"
	}
	take := func(letter byte, value string) {
		switch letter {
		case 'C':
			directories = append(directories, value)
		case 'f':
			archive = value
		}
	}
	flag := func(letter byte) {
		switch {
		case strings.IndexByte("crtux", letter) >= 0:
			mode = string(letter)
		case letter == 'O':
			stdout = true
		}
	}
	at := 0
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		bundle := args[0]
		at = 1
		for index := 0; index < len(bundle); index++ {
			flag(bundle[index])
			if strings.IndexByte(valued, bundle[index]) >= 0 && at < len(args) {
				take(bundle[index], args[at])
				at++
			}
		}
	}
	longs := map[string]string{"--append": "r", "--create": "c", "--extract": "x", "--get": "x", "--list": "t", "--update": "u"}
	for ; at < len(args); at++ {
		arg := args[at]
		long, value, attached := strings.Cut(arg, "=")
		switch {
		case longs[arg] != "":
			mode = longs[arg]
		case arg == "--to-stdout":
			stdout = true
		case long == "--cd" || long == "--directory" || long == "--file":
			if !attached && at+1 < len(args) {
				value = args[at+1]
				at++
			}
			take(map[string]byte{"--cd": 'C', "--directory": 'C', "--file": 'f'}[long], value)
		case strings.HasPrefix(arg, "--"):
		case strings.HasPrefix(arg, "-"):
			for index := 1; index < len(arg); index++ {
				flag(arg[index])
				if strings.IndexByte(valued, arg[index]) < 0 {
					continue
				}
				if index < len(arg)-1 {
					take(arg[index], arg[index+1:])
				} else if at+1 < len(args) {
					take(arg[index], args[at+1])
					at++
				}
				break
			}
		}
	}
	switch {
	case mode == "x" && !stdout && len(directories) == 0:
		return []string{"."}
	case mode == "x" && !stdout:
		return directories
	case strings.Contains("cru", mode) && mode != "" && archive != "" && archive != "-":
		return []string{archive}
	}
	return nil
}

// The directory cp's or mv's -t or --target-directory names, or "" for none. The long form is taken by any prefix
// down to --t, as GNU getopt takes an unambiguous one. In a cluster t takes the rest of it as its value, else the next
// word, unless an S before it took the rest as the backup suffix, which may hold a t.
func targetDirectory(args []string) string {
	for at := 0; at < len(args); at++ {
		arg := args[at]
		long, value, valued := strings.Cut(arg, "=")
		switch {
		case arg == "--":
			return ""
		case len(long) > 2 && strings.HasPrefix("--target-directory", long):
			if valued {
				return value
			}
			if at+1 < len(args) {
				return args[at+1]
			}
		case len(arg) > 1 && arg[0] == '-' && arg[1] != '-':
			index := strings.IndexAny(arg, "St")
			switch {
			case index < 0 || arg[index] == 'S':
			case index < len(arg)-1:
				return arg[index+1:]
			case at+1 < len(args):
				return args[at+1]
			}
		}
	}
	return ""
}

func variableName(arg string) string {
	name, _, _ := strings.Cut(arg, "=")
	return strings.TrimSuffix(name, "+")
}

// A path reaching past the files a restore names: ., .., the checkout itself or $PWD, git's : magic, a glob, or the
// empty word a dropped substitution leaves, as $(git diff --name-only) does.
func (rules guardRules) widePath(path string) bool {
	cleaned := filepath.Clean(path)
	return path == "$PWD" || path == "${PWD}" || cleaned == "." || cleaned == ".." ||
		strings.HasPrefix(cleaned, "../") || strings.HasPrefix(path, ":") || strings.ContainsAny(path, "*?[") ||
		filepath.IsAbs(path) && rules.checkout != "" && realPath(path) == realPath(rules.checkout)
}

// The command a wrapper runs: the words after its options. In a cluster the first of its valued letters takes the
// rest of the cluster as its value, else the next word. An assignment after the options stays in the command. env's
// -S and --split-string hand it a command line of its own instead, the option's value and the words after it.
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
