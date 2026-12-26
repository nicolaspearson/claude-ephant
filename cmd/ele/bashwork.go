package main

import (
	"regexp"
	"slices"
	"strings"

	"github.com/nicolaspearson/claude-ephant/internal/transcript"
)

var (
	assignment  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*\+?=`)
	branchFlags = refFlags{
		listing: []string{"--contains", "--forked", "--list", "--merged", "--no-contains", "--no-merged", "-l"},
		options: []string{"--abbrev", "--all", "--color", "--column", "--format", "--ignore-case", "--no-abbrev", "--no-color", "--no-column", "--omit-empty", "--points-at", "--remotes", "--show-current", "--sort", "--verbose", "-a", "-i", "-r", "-v", "-vv"},
		valued:  []string{"--forked", "--format", "--points-at", "--sort"},
	}
	// Reads, or ele's own bookkeeping, which changes no repository file. Nil takes any subcommand.
	eleNotWork = map[string][]string{
		"checkpoint": {"base", "check", "ci", "cleared", "commits", "conventions", "density", "hash", "log", "record", "regate", "scope", "stats"},
		"config":     {"get", "list"},
		"context":    nil,
		"edit-check": {"stats"},
		"events":     nil,
		"flag":       nil,
		"handoff":    {"close", "list", "reopen"},
		"plan":       {"check", "list", "show"},
		"recall":     nil,
		"reminder":   {"close", "convert-candidates", "list", "reopen", "snooze"},
		// overturn is left out: it writes a line into a plan's inbox.
		"run":     {"abort", "action", "align", "aligned", "answer", "close", "confirm", "digest", "done", "hold", "left", "mode", "next", "note", "passed", "queue", "release", "spawn", "start", "status", "tab", "wait"},
		"show":    nil,
		"spec":    nil,
		"stats":   nil,
		"status":  nil,
		"usage":   nil,
		"version": nil,
	}
	findWrites = []string{"-delete", "-exec", "-execdir", "-fls", "-fprint", "-fprint0", "-fprintf", "-ok", "-okdir"}
	gitReads   = []string{"blame", "cat-file", "describe", "diff", "for-each-ref", "grep", "log", "ls-files", "merge-base", "name-rev", "rev-list", "rev-parse", "show", "show-ref", "status"}
	// A quoted delimiter keeps the body literal; anything after it on the line is an argument or redirect.
	heredocHead    = regexp.MustCompile(`^cat <<-? *('[^'\n]+'|"[^"\n]+") *$`)
	loopWords      = []string{"!", "do", "done", "elif", "else", "fi", "if", "then", "until", "while", "{", "}"}
	plainExpansion = "!#$-?ABCDEFGHIJKLMNOPQRSTUVWXYZ_abcdefghijklmnopqrstuvwxyz"
	plainName      = regexp.MustCompile(`^('([A-Za-z_][A-Za-z0-9_]*)'|"([A-Za-z_][A-Za-z0-9_]*)"|([A-Za-z_][A-Za-z0-9_]*))([ \t\n;&|<>]|$)`)
	plainReads     = []string{"[", "basename", "cat", "cd", "cmp", "cut", "date", "diff", "dirname", "echo", "find", "grep", "head", "jq", "ls", "nl", "printf", "pwd", "rg", "sed", "sort", "stat", "tail", "test", "uniq", "wc"}
	pwdCommand     = regexp.MustCompile(`^pwd( -[LP])?$`)
	// Prints, deletes from the output, quits or substitutes with / and no w or e flag; sed's w and e write and run.
	sedPrint = regexp.MustCompile(`^(((\d+|\$|/[^/]*/)(,(\d+|\$|/[^/]*/))?)?[dpq=]|s/([^/\\]|\\.)*/([^/\\]|\\.)*/[gpiI0-9]*)$`)
	tagFlags = refFlags{
		listing: []string{"--contains", "--list", "--no-contains", "--points-at", "-l", "-n"},
		options: []string{"--color", "--column", "--format", "--ignore-case", "--merged", "--no-column", "--no-merged", "--omit-empty", "--sort", "-i"},
		valued:  []string{"--format", "--sort"},
	}
	variable = regexp.MustCompile(`^\$\{?([A-Za-z_][A-Za-z0-9_]*)\}?`)
)

type pendingHeredoc struct {
	delimiter string
	expands   bool
	strip     bool
}

type refFlags struct {
	// Imply --list: beside one, a bare word is a pattern or commit, not a ref to create.
	listing []string
	options []string
	// git takes the next word as the value even when it starts with -.
	valued []string
}

type shellScan struct {
	assigned map[string]string
	commands [][]string
	nested   []string
	targets  []string
}

// git takes a unique prefix of a long option, --o, --r and --e being archive's shortest, and a short one in a cluster.
func archiveWritesFileOrRemote(arg string) bool {
	if name, _, _ := strings.Cut(arg, "="); strings.HasPrefix(name, "--") {
		return len(name) > 2 && (strings.HasPrefix("--output", name) || strings.HasPrefix("--remote", name) || strings.HasPrefix("--exec", name))
	}
	return strings.HasPrefix(arg, "-") && strings.Contains(arg, "o")
}

// Whether a note's command runs anything beside its ele remember and cd calls, and whether any of it is work.
func besideNotes(command string) (other bool, work bool) {
	work = scanIsWork(command, func(words []string) bool {
		if slices.Equal(words[:min(2, len(words))], []string{"ele", "remember"}) || words[0] == "cd" {
			return false
		}
		other = true
		return simpleCommandIsWork(words)
	})
	if scan, ok := scanShell(command); ok && !other {
		other = slices.ContainsFunc(scan.nested, func(body string) bool { return !heredocCat(body) })
	}
	return other, work
}

// Defaults to work: a command it cannot read whole may write.
func commandIsWork(command string) bool {
	return scanIsWork(command, simpleCommandIsWork)
}

// The index of the last character of the first line from offset on that closes a heredoc of this delimiter.
func delimiterLine(runes []rune, offset int, delimiter string, strip bool) (int, bool) {
	for line := range strings.SplitSeq(string(runes[offset:]), "\n") {
		text := line
		if strip {
			text = strings.TrimLeft(text, "\t")
		}
		length := len([]rune(line))
		if text == delimiter {
			return offset + length - 1, true
		}
		offset += length + 1
	}
	return 0, false
}

func eleIsWork(args []string) bool {
	if len(args) == 0 {
		return true
	}
	if at := slices.IndexFunc(args, func(arg string) bool { return strings.HasPrefix(arg, "-") }); at >= 0 && args[at] == "--help" {
		return false
	}
	subcommands, ok := eleNotWork[args[0]]
	if !ok {
		return true
	}
	return subcommands != nil && (len(args) < 2 || !slices.Contains(subcommands, args[1]))
}

func gitCommand(args []string) ([]string, bool) {
	for len(args) > 0 {
		switch args[0] {
		// -c can set an alias or diff.external that runs a command.
		case "-c":
			return nil, false
		case "-C":
			args = args[min(2, len(args)):]
		case "--no-pager":
			args = args[1:]
		default:
			return args, true
		}
	}
	return nil, true
}

func gitIsWork(args []string) bool {
	args, ok := gitCommand(args)
	if !ok || len(args) == 0 {
		return true
	}
	writesOutput := func(arg string) bool { return strings.HasPrefix(arg, "--output") }
	switch args[0] {
	case "archive":
		return slices.ContainsFunc(args[1:], archiveWritesFileOrRemote)
	case "branch":
		return !branchFlags.lists(args[1:])
	case "grep":
		if slices.ContainsFunc(args[1:], grepOpensPager) {
			return true
		}
	// A bare stash, or options before its subcommand, pushes.
	case "stash":
		return len(args) < 2 || args[1] != "list" && args[1] != "show" || slices.ContainsFunc(args[2:], writesOutput)
	case "tag":
		return !tagFlags.lists(args[1:])
	}
	return !slices.Contains(gitReads, args[0]) || slices.ContainsFunc(args[1:], writesOutput)
}

// git takes any unambiguous abbreviation of --open-files-in-pager.
func grepOpensPager(arg string) bool {
	if strings.HasPrefix(arg, "--") {
		return strings.HasPrefix(arg, "--op")
	}
	return strings.HasPrefix(arg, "-") && strings.Contains(arg, "O")
}

// A cat of a heredoc whose delimiter is quoted, so its body is literal text: the usual way to pass a multi-line note.
// The first delimiter line must end the body: lines after it run as commands.
func heredocCat(body string) bool {
	trimmed := strings.TrimSpace(body)
	head, _, _ := strings.Cut(trimmed, "\n")
	if !heredocHead.MatchString(head) {
		return false
	}
	runes := []rune(trimmed)
	end, ok := heredocEnd(runes, len("cat "))
	return ok && end == len(runes)-1
}

// The index of the last character of the closing delimiter line of the heredoc whose << is at start.
func heredocEnd(runes []rune, start int) (int, bool) {
	index := start + 2
	strip := index < len(runes) && runes[index] == '-'
	if strip {
		index++
	}
	for index < len(runes) && runes[index] == ' ' {
		index++
	}
	var delimiter []rune
	if index < len(runes) && (runes[index] == '\'' || runes[index] == '"') {
		closing := slices.Index(runes[index+1:], runes[index])
		if closing < 0 {
			return 0, false
		}
		delimiter = runes[index+1 : index+1+closing]
	} else {
		for index < len(runes) && !strings.ContainsRune(" \t\n;&|()", runes[index]) {
			delimiter = append(delimiter, runes[index])
			index++
		}
	}
	newline := slices.Index(runes[index:], '\n')
	if len(delimiter) == 0 || newline < 0 {
		return 0, false
	}
	return delimiterLine(runes, index+newline+1, string(delimiter), strip)
}

// The command bodies an unquoted heredoc's body runs as it expands. False for an unclosed substitution, a $ opening
// anything but a substitution or a plain expansion, or a \, since a backslash-newline joins lines before the shell
// looks for the delimiter line.
func heredocSubstitutions(body []rune) ([]string, bool) {
	if slices.Contains(body, '\\') {
		return nil, false
	}
	var bodies []string
	for index := 0; index < len(body); index++ {
		switch character := body[index]; {
		case character == '`' || character == '$' && index+1 < len(body) && body[index+1] == '(':
			nested, end, ok := nestedBody(body, index)
			if !ok {
				return nil, false
			}
			bodies, index = append(bodies, nested), end
		case character == '$':
			if !plainDollar(body, index) {
				return nil, false
			}
			index++
		}
	}
	return bodies, true
}

func joinedAt(runes []rune, index int) bool {
	return index+1 < len(runes) && runes[index] == '\\' && runes[index+1] == '\n'
}

func (flags refFlags) lists(args []string) bool {
	lists, named := false, false
	for index := 0; index < len(args); index++ {
		arg := args[index]
		if !strings.HasPrefix(arg, "-") {
			named = true
			continue
		}
		flag, _, attached := strings.Cut(arg, "=")
		flag = strings.TrimRight(flag, "0123456789")
		switch {
		case slices.Contains(flags.listing, flag):
			lists = true
		case !slices.Contains(flags.options, flag):
			return false
		}
		if !attached && slices.Contains(flags.valued, flag) {
			index++
		}
	}
	return lists || !named
}

func logsCheckpoint(command string) bool {
	return transcript.StartsCommand(command, "ele checkpoint log ")
}

// The body of the $(, <(, >( or backtick substitution at start, and the index of its closing character.
func nestedBody(runes []rune, start int) (string, int, bool) {
	if runes[start] == '`' {
		for end := start + 1; end < len(runes); end++ {
			switch runes[end] {
			case '\\':
				end++
			case '`':
				return string(runes[start+1 : end]), end, true
			}
		}
		return "", 0, false
	}
	depth := 0
	for end := start + 1; end < len(runes); end++ {
		switch runes[end] {
		case '\\':
			end++
		case '<':
			if end+1 < len(runes) && runes[end+1] == '<' {
				closing, ok := heredocEnd(runes, end)
				if !ok {
					return "", 0, false
				}
				end = closing
			}
		case '\'':
			closing := slices.Index(runes[end+1:], '\'')
			if closing < 0 {
				return "", 0, false
			}
			end += closing + 1
		case '"':
			closing := end + 1
			for ; closing < len(runes) && runes[closing] != '"'; closing++ {
				switch {
				case runes[closing] == '\\':
					closing++
				case runes[closing] == '`' || runes[closing] == '$' && closing+1 < len(runes) && runes[closing+1] == '(':
					_, inner, ok := nestedBody(runes, closing)
					if !ok {
						return "", 0, false
					}
					closing = inner
				}
			}
			if closing >= len(runes) {
				return "", 0, false
			}
			end = closing
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return string(runes[start+2 : end]), end, true
			}
		}
	}
	return "", 0, false
}

// A $ at index that starts a plain variable or one of the special parameters ? # $ ! -, none able to run a command or
// carry a line past its newline.
func plainDollar(runes []rune, index int) bool {
	return index+1 < len(runes) && strings.ContainsRune(plainExpansion, runes[index+1])
}

// The delimiter of a << whose delimiter is a plain name, quoted or not, whether its body expands and strips tabs, and
// the index of the delimiter word's last character, its closing quote when quoted. Only where the command up to the end
// of its line is plain, so the shell's body starts at that line's end too.
func plainHeredoc(runes []rune, start int) (heredoc pendingHeredoc, delimiterEnd int, ok bool) {
	index := start + 2
	if index < len(runes) && runes[index] == '-' {
		heredoc.strip = true
		index++
	}
	for index < len(runes) && runes[index] == ' ' {
		index++
	}
	match := plainName.FindStringSubmatch(string(runes[index:]))
	if match == nil {
		return heredoc, 0, false
	}
	heredoc.delimiter = match[2] + match[3] + match[4]
	heredoc.expands = match[4] != ""
	delimiterEnd = index + len([]rune(match[1])) - 1
	lineEnd := len(runes)
	if newline := slices.Index(runes[delimiterEnd:], '\n'); newline >= 0 {
		lineEnd = delimiterEnd + newline
	}
	return heredoc, delimiterEnd, plainLines(runes[:lineEnd])
}

// No \, backtick, bracket, brace or parenthesis, no quote left open on its line and no $ but a plain one: nothing that
// can carry a line past its newline, or hide a << from the scan, in either shell.
func plainLines(runes []rune) bool {
	for index := 0; index < len(runes); index++ {
		switch character := runes[index]; {
		case character == '\'' || character == '"':
			closing := slices.IndexFunc(runes[index+1:], func(next rune) bool { return next == character || next == '\n' })
			if closing < 0 || runes[index+1+closing] != character {
				return false
			}
			if character == '"' && !plainLines(runes[index+1:index+1+closing]) {
				return false
			}
			index += closing + 1
		case character == '$':
			if !plainDollar(runes, index) {
				return false
			}
			index++
		case strings.ContainsRune("\\`()[]{}", character):
			return false
		}
	}
	return true
}

func safeTarget(target string) bool {
	switch {
	case target == "/dev/null" || target == "&1" || target == "&2" || target == "&-":
		return true
	// A variable left after expand can hold ../ or any path.
	case strings.Contains(target, "..") || strings.ContainsAny(target, "$`"):
		return false
	}
	return strings.HasPrefix(target, "/tmp/") || strings.HasPrefix(target, "/private/tmp/")
}

func scanIsWork(command string, isWork func(words []string) bool) bool {
	scan, ok := scanShell(command)
	if !ok || len(scan.commands) == 0 {
		return true
	}
	return slices.ContainsFunc(scan.targets, func(target string) bool { return !safeTarget(target) }) ||
		slices.ContainsFunc(scan.nested, commandIsWork) ||
		slices.ContainsFunc(scan.commands, isWork)
}

// Simple commands split at ; & | ( ) and newlines, with redirect targets and substitution bodies apart, a process
// substitution's and an unquoted heredoc's included, a pwd substitution's place in its word held by $PWD, and a
// plain-name heredoc's body skipped as stdin. False for anything it cannot read whole: any other heredoc or a
// here-string, an unquoted body holding a \ or a $ other than a substitution or a plain one, a $ before a
// backslash-newline, a $$ before a quote, an unclosed quote or substitution, a >& to a file, or a redirect with no
// target.
func scanShell(command string) (shellScan, bool) {
	scan := shellScan{assigned: map[string]string{}}
	runes := []rune(command)
	var current []string
	var heredocs []pendingHeredoc
	var word strings.Builder
	inWord, redirect, output := false, false, false
	endWord := func() {
		if !inWord {
			return
		}
		text := word.String()
		word.Reset()
		inWord = false
		if redirect {
			if output {
				scan.targets = append(scan.targets, scan.expand(text))
			}
			redirect = false
			return
		}
		current = append(current, text)
	}
	endCommand := func() {
		endWord()
		if len(current) == 0 {
			return
		}
		if !slices.ContainsFunc(current, func(word string) bool { return !assignment.MatchString(word) }) {
			for _, pair := range current {
				name, value, _ := strings.Cut(pair, "=")
				scan.assigned[name] = value
			}
		}
		scan.commands = append(scan.commands, current)
		current = nil
	}
	substitute := func(start int) (int, bool) {
		body, end, ok := nestedBody(runes, start)
		if ok {
			scan.nested = append(scan.nested, body)
			if pwdCommand.MatchString(strings.TrimSpace(body)) {
				word.WriteString("$PWD")
			}
			inWord = true
		}
		return end, ok
	}
	next := func(i int) rune {
		if i+1 < len(runes) {
			return runes[i+1]
		}
		return 0
	}
	for i := 0; i < len(runes); i++ {
		character := runes[i]
		switch {
		case character == '\\':
			if i++; i < len(runes) && runes[i] != '\n' {
				word.WriteRune(runes[i])
				inWord = true
			}
		case character == '\'':
			closing := slices.Index(runes[i+1:], '\'')
			if closing < 0 {
				return scan, false
			}
			word.WriteString(string(runes[i+1 : i+1+closing]))
			inWord, i = true, i+1+closing
		case character == '"':
			j := i + 1
			for ; j < len(runes) && runes[j] != '"'; j++ {
				switch {
				case runes[j] == '$' && joinedAt(runes, j+1):
					return scan, false
				case runes[j] == '\\' && j+1 < len(runes):
					j++
					word.WriteRune(runes[j])
				case runes[j] == '`' || runes[j] == '$' && next(j) == '(':
					end, ok := substitute(j)
					if !ok {
						return scan, false
					}
					j = end
				default:
					word.WriteRune(runes[j])
				}
			}
			if j >= len(runes) {
				return scan, false
			}
			inWord, i = true, j
		// The shell joins a backslash-newline first, so what follows the $ is the next line's text.
		case character == '$' && joinedAt(runes, i+1):
			return scan, false
		// bash reads $$' as $$ and a plain quote, zsh as $$ and an ANSI-C quote, so the two end it in different places.
		case character == '$' && next(i) == '$':
			if i+2 < len(runes) && runes[i+2] == '\'' || joinedAt(runes, i+2) {
				return scan, false
			}
			word.WriteString("$$")
			inWord, i = true, i+1
		case character == '$' && next(i) == '\'':
			j := i + 2
			for ; j < len(runes) && runes[j] != '\''; j++ {
				if runes[j] == '\\' {
					j++
				}
			}
			if j >= len(runes) {
				return scan, false
			}
			word.WriteString(string(runes[i+2 : j]))
			inWord, i = true, j
		case character == '`' || character == '$' && next(i) == '(':
			end, ok := substitute(i)
			if !ok {
				return scan, false
			}
			i = end
		case character == '#' && !inWord:
			if newline := slices.Index(runes[i:], '\n'); newline >= 0 {
				i += newline - 1
			} else {
				i = len(runes)
			}
		case character == ' ' || character == '\t':
			endWord()
		case character == '>' || character == '<' || character == '&' && next(i) == '>':
			if character != '&' && next(i) == '(' {
				end, ok := substitute(i)
				if !ok {
					return scan, false
				}
				i = end
				continue
			}
			if character == '<' && next(i) == '<' {
				heredoc, delimiterEnd, ok := plainHeredoc(runes, i)
				if !ok {
					return scan, false
				}
				endWord()
				heredocs = append(heredocs, heredoc)
				i = delimiterEnd
				continue
			}
			if inWord && strings.Trim(word.String(), "0123456789") == "" {
				word.Reset()
				inWord = false
			}
			endWord()
			output = character != '<'
			if character == '&' {
				i++
			}
			switch next(i) {
			case '>':
				output = true
				i++
			case '|':
				i++
			}
			if output && next(i) == '&' {
				end := i + 2
				for end < len(runes) && (runes[end] >= '0' && runes[end] <= '9' || runes[end] == '-') {
					end++
				}
				if end == i+2 || end < len(runes) && !strings.ContainsRune(" \t\n;&|()", runes[end]) {
					return scan, false
				}
				scan.targets = append(scan.targets, "&"+string(runes[i+2:end]))
				i = end - 1
				continue
			}
			redirect = true
		case strings.ContainsRune("\n;&|()", character):
			if redirect && !inWord {
				return scan, false
			}
			endCommand()
			// A body starts after the newline ending its logical line, which a continuation or quote can push past the <<.
			if character == '\n' {
				for _, heredoc := range heredocs {
					last, found := delimiterLine(runes, i+1, heredoc.delimiter, heredoc.strip)
					if !found {
						return scan, false
					}
					if heredoc.expands {
						bodies, ok := heredocSubstitutions(runes[i+1 : last+1])
						if !ok {
							return scan, false
						}
						scan.nested = append(scan.nested, bodies...)
					}
					runes = slices.Concat(runes[:i+1], runes[last+1:])
				}
				heredocs = nil
			}
		default:
			word.WriteRune(character)
			inWord = true
		}
	}
	if redirect && !inWord || len(heredocs) > 0 {
		return scan, false
	}
	endCommand()
	return scan, true
}

func sedIsWork(args []string) bool {
	var operands, scripts []string
	for index := 0; index < len(args); index++ {
		arg := args[index]
		short := strings.HasPrefix(arg, "-") && !strings.HasPrefix(arg, "--") && arg != "-"
		switch {
		case arg == "--quiet" || arg == "--regexp-extended" || arg == "--silent":
		case arg == "--expression" || short && strings.HasSuffix(arg, "e") && !strings.ContainsAny(arg, "fi"):
			if index++; index >= len(args) {
				return true
			}
			scripts = append(scripts, args[index])
		case strings.HasPrefix(arg, "--") || short && strings.ContainsAny(arg, "efi"):
			return true
		case short:
		default:
			operands = append(operands, arg)
		}
	}
	if len(scripts) == 0 && len(operands) > 0 {
		scripts = operands[:1]
	}
	return len(scripts) == 0 || slices.ContainsFunc(scripts, func(script string) bool {
		return slices.ContainsFunc(strings.Split(script, ";"), func(command string) bool { return !sedPrint.MatchString(strings.TrimSpace(command)) })
	})
}

func simpleCommandIsWork(words []string) bool {
	for len(words) > 0 && slices.Contains(loopWords, words[0]) {
		words = words[1:]
	}
	// An assignment before a command can change what it runs, as GIT_EXTERNAL_DIFF does.
	if len(words) > 0 && assignment.MatchString(words[0]) {
		return slices.ContainsFunc(words, func(word string) bool { return !assignment.MatchString(word) })
	}
	if len(words) == 0 || words[0] == "for" {
		return false
	}
	args := words[1:]
	switch words[0] {
	case "ele":
		return eleIsWork(args)
	case "find":
		return slices.ContainsFunc(args, func(arg string) bool { return slices.Contains(findWrites, arg) })
	case "git":
		return gitIsWork(args)
	case "rg":
		return slices.ContainsFunc(args, func(arg string) bool {
			return strings.HasPrefix(arg, "--hostname-bin") || strings.HasPrefix(arg, "--pre")
		})
	case "sed":
		return sedIsWork(args)
	case "sort":
		return slices.ContainsFunc(args, func(arg string) bool {
			return strings.HasPrefix(arg, "--compress-program") || strings.HasPrefix(arg, "--output") || strings.HasPrefix(arg, "-") && !strings.HasPrefix(arg, "--") && strings.Contains(arg, "o")
		})
	case "uniq":
		operands := slices.DeleteFunc(slices.Clone(args), func(arg string) bool { return strings.HasPrefix(arg, "-") })
		return len(operands) > 1
	}
	return !slices.Contains(plainReads, words[0])
}

func writesNote(command string) bool {
	return transcript.StartsCommand(command, "ele remember ") && !transcript.StartsCommand(command, "ele remember --help")
}

// A target naming a variable this command assigned reads as its value; any other variable stays unexpanded.
func (scan shellScan) expand(target string) string {
	match := variable.FindStringSubmatch(target)
	if match == nil {
		return target
	}
	value, ok := scan.assigned[match[1]]
	if !ok {
		return target
	}
	return value + target[len(match[0]):]
}
