package main

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const (
	guardDeny          = "deny"
	guardEval          = "eval runs text the guard does not read; write the command out, or put it in a script file and run that"
	guardGit           = "git writes go through ele run commit; push and deploy are the user's"
	guardGitEnv        = "a variable set or exported for git, as GIT_EXTERNAL_DIFF or GIT_CONFIG_COUNT is, can make a read run a command or write a file; run git and ele without it"
	guardReadOnly      = "a read-only tab changes nothing in its checkout"
	guardScriptWritten = "the guard reads a script before it runs, and %s is written earlier in this command; write it with the Write tool or a command of its own, then run it"
	guardStdin         = "a shell or interpreter reading its commands on stdin runs text the guard does not read; edit files with the Edit tool, or write the program to a script file and run that"
	guardUnparsed      = "the guard cannot parse this command; split it into simpler commands, edit files with the Edit tool, or write a script file and run that"
	guardUnreadable    = "unreadable"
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
	// reading are the scripts being read, placed, so a script that runs itself is read once.
	reading []string
	// written are the paths the lines being read write, this one's and each enclosing one's, placed: a script among
	// them is denied, since the guard would read it before the write lands.
	written []string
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
// user's own permission rules still judge what passes, and never asks, since nobody may be watching the tab.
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
	written := slices.Clone(scan.targets)
	for _, words := range scan.commands {
		if _, command := leadingWords(words); len(command) > 0 {
			written = append(written, scriptWrites(filepath.Base(command[0]), command[1:])...)
		}
	}
	rules.written = slices.Clone(rules.written)
	for _, path := range written {
		if placed, placeable := rules.place(path); placeable {
			rules.written = append(rules.written, placed)
		}
	}
	for _, body := range scan.nested {
		take(rules.read(body, inherited))
	}
	if rules.readOnly && slices.ContainsFunc(scan.targets, rules.holds) {
		take(guardDeny, guardReadOnly)
	}
	for _, words := range scan.commands {
		// A command of assignments alone is judged on its own: an inherited GIT_DIR=x makes OUT=dist no git variable.
		if _, command := leadingWords(words); len(command) == 0 {
			take(rules.judge(words))
			continue
		}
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

func fileHead(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	head := make([]byte, 512)
	read, err := io.ReadFull(file, head)
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		err = nil
	}
	return head[:read], err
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

func (rules guardRules) holds(path string) bool {
	placed, ok := rules.place(path)
	if rules.checkout == "" || !ok {
		return false
	}
	relative, err := filepath.Rel(realPath(rules.checkout), placed)
	return err == nil && filepath.IsLocal(relative)
}

func (rules guardRules) judge(words []string) (decision string, reason string) {
	assignments, words := leadingWords(words)
	assignedConfig := slices.ContainsFunc(assignments, configVariable)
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
		return guardDeny, guardGit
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
	if rules.readOnly && slices.ContainsFunc(writtenBy(name, args), rules.holds) {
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
		return rules.script(text, assignments, false)
	case interprets && interpreter.readsStdin(args):
		return guardUnreadable, guardStdin
	case (name == "source" || name == ".") && len(args) > 0:
		return rules.script(args[0], assignments, false)
	case strings.Contains(words[0], "/"):
		return rules.script(words[0], assignments, true)
	}
	return "", ""
}

func leadingWords(words []string) (assignments []string, command []string) {
	for len(words) > 0 && (assignment.MatchString(words[0]) || slices.Contains(loopWords, words[0])) {
		if assignment.MatchString(words[0]) {
			assignments = append(assignments, words[0])
		}
		words = words[1:]
	}
	return assignments, words
}

// place takes a relative path against the directory the command runs in, $PWD, which the scan also writes for a pwd
// substitution, being that directory, and resolves its symlinks. A path opening with any other variable, or an fd
// duplicate the scan marks &n, names nothing it can place; any other substitution is already gone from the path.
func (rules guardRules) place(path string) (placed string, ok bool) {
	for _, name := range []string{"$PWD", "${PWD}"} {
		if rest, cut := strings.CutPrefix(path, name); cut {
			path = cmp.Or(rules.directory, rules.checkout) + rest
		}
	}
	if path == "" || strings.ContainsAny(path[:1], "$&") {
		return "", false
	}
	if path == "~" || strings.HasPrefix(path, "~/") {
		path = filepath.Join(os.Getenv("HOME"), path[1:])
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(cmp.Or(rules.directory, rules.checkout), path)
	}
	return realPath(path), true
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

// script reads a shell script, byPath where its #! decides whether a shell runs it. Best effort: what it cannot
// read inside one passes, so gradlew, which runs eval, still runs. Only git's variables are carried in: CGO_ENABLED=0
// before a script that runs git rev-parse is no git behind an assignment.
func (rules guardRules) script(path string, inherited []string, byPath bool) (string, string) {
	placed, ok := rules.place(path)
	if !ok || slices.Contains(rules.reading, placed) {
		return "", ""
	}
	var headErr error
	if byPath {
		var head []byte
		if head, headErr = fileHead(placed); headErr == nil && !shellRuns(head) {
			return "", ""
		}
	}
	// Unreadable, not denied: a project script that writes then runs one passes as the rest it cannot read does.
	if slices.Contains(rules.written, placed) {
		return guardUnreadable, fmt.Sprintf(guardScriptWritten, path)
	}
	if headErr != nil {
		return "", ""
	}
	content, err := os.ReadFile(placed)
	if err != nil {
		return "", ""
	}
	rules.reading = append(slices.Clone(rules.reading), placed)
	decision, reason := rules.read(string(content), slices.DeleteFunc(slices.Clone(inherited), func(word string) bool { return !configVariable(word) }))
	if decision == guardUnreadable {
		return "", ""
	}
	return decision, reason
}

// scriptWrites are the paths a command creates or fills, which a script run in the same line could be: a removed
// or moved-away one runs nothing.
func scriptWrites(name string, args []string) []string {
	switch name {
	case "mkdir", "rm":
		return nil
	case "mv":
		if target := targetDirectory(args); target != "" {
			return []string{target}
		}
		operands := writtenBy(name, args)
		return operands[max(0, len(operands)-1):]
	}
	return writtenBy(name, args)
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

// shellRuns is whether a shell runs the file when it is run by path: its #! names one, directly or through env, or
// it has no #! and no NUL byte, which the kernel refuses and the shell then runs itself.
func shellRuns(content []byte) bool {
	line, found := bytes.CutPrefix(content, []byte("#!"))
	if !found {
		return !bytes.ContainsRune(content, 0)
	}
	line, _, _ = bytes.Cut(line, []byte("\n"))
	fields := strings.Fields(string(line))
	if len(fields) > 0 && filepath.Base(fields[0]) == "env" {
		fields = slices.DeleteFunc(fields[1:], func(field string) bool { return strings.HasPrefix(field, "-") || strings.Contains(field, "=") })
	}
	return len(fields) > 0 && slices.Contains(guardShells, strings.TrimRight(filepath.Base(fields[0]), "0123456789."))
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

func writtenBy(name string, args []string) []string {
	operands := slices.DeleteFunc(slices.Clone(args), func(arg string) bool { return strings.HasPrefix(arg, "-") })
	switch {
	case name == "cp":
		if target := targetDirectory(args); target != "" {
			return []string{target}
		}
		if len(operands) > 0 {
			return operands[len(operands)-1:]
		}
	case slices.Contains(guardWriters, name):
		if target := targetDirectory(args); name == "mv" && target != "" {
			return append(operands, target)
		}
		return operands
	case name == "sed" && sedIsWork(args):
		return sedFiles(args)
	case name == "tar" || name == "bsdtar" || name == "gtar":
		return tarWrites(name, args)
	}
	return nil
}
