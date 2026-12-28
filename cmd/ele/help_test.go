package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nicolaspearson/claude-ephant/internal/doclint"
)

var (
	commandWord     = regexp.MustCompile(`^[a-z][a-z-]*$`)
	foreignCommands = map[string]string{
		"ele could not":  "the opening of ele's warning lines, which its highlighting matches",
		"ele run review": "a read command a control-path decision rejected, named in its rejected: line",
		"ele run:":       "the opening of the run guard's deny reasons",
		"ele run: sent to the coordinator as <ids>": "the run question hook's deny reason",
	}
	unbuiltCommands = map[string]string{
		"ele plan tick":                      "the tick writer the ele-direction spec's plan-status plan builds",
		"ele plan tick|progress|inbox|block": "the plan status writers the ele-direction spec's plan-status plan builds",
	}
)

func citesUsage(fields []string) bool {
	paths := usagePaths()
	prefixOf := func(words []string) (prefix bool, full bool) {
		for _, path := range paths {
			if len(path) >= len(words) && slices.Equal(path[:len(words)], words) {
				prefix = true
				full = full || len(path) == len(words)
			}
		}
		return prefix, full
	}
	depth := 0
	for depth < len(fields) && commandWord.MatchString(fields[depth]) {
		if prefix, _ := prefixOf(fields[:depth+1]); !prefix {
			break
		}
		depth++
	}
	path, rest := fields[:depth], fields[depth:]
	_, full := prefixOf(path)
	placeholder := func(field string) bool { return strings.HasPrefix(strings.TrimLeft(field, "["), "<") }
	switch {
	case depth == 0 && len(rest) > 0 && rest[0] == "help":
		return true
	case depth == 0 && len(rest) > 0 && !placeholder(rest[0]) && !strings.HasPrefix(rest[0], "-"):
		return false
	}
	flags := usageFlags(path)
	for _, field := range rest {
		if field == "--" {
			return true
		}
		name, _, _ := strings.Cut(strings.TrimRight(strings.TrimLeft(field, "[(\"'"), "]).,;:\"'…"), "=")
		switch {
		case name == "--help" || name == "-h":
		case name == "--version" || name == "-v":
			if depth > 0 {
				return false
			}
		case strings.HasPrefix(name, "-"):
			if !flags[name] {
				return false
			}
		case !full && depth > 0 && !placeholder(field):
			return false
		}
	}
	return true
}

func expandAlternatives(fields []string) [][]string {
	expanded := [][]string{nil}
	for _, field := range fields {
		alternatives := strings.Split(field, "|")
		if len(alternatives) == 1 || !slices.ContainsFunc(alternatives, commandWord.MatchString) || slices.ContainsFunc(alternatives, func(word string) bool { return !commandWord.MatchString(word) }) {
			alternatives = []string{field}
		}
		var next [][]string
		for _, prefix := range expanded {
			for _, alternative := range alternatives {
				next = append(next, append(slices.Clone(prefix), alternative))
			}
		}
		expanded = next
	}
	return expanded
}

func runSplit(t *testing.T, args ...string) (string, string, int) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(context.Background(), args, &stdout, &stderr)
	return stdout.String(), stderr.String(), code
}

// docs/commands.md's unindented fenced ele lines must equal usage lines whole, a stricter hold, so only its spans are
// read here.
func usageCitations(document doclint.Document) []doclint.Citation {
	cite := func(form string, line int, text string) doclint.Citation {
		resolves := !slices.ContainsFunc(expandAlternatives(strings.Fields(text)[1:]), func(fields []string) bool { return !citesUsage(fields) })
		return doclint.Citation{Form: form, Line: line, Resolves: resolves, Text: text}
	}
	var citations []doclint.Citation
	for _, current := range document.Spans {
		if strings.HasPrefix(current.Text, "ele ") && !strings.Contains(current.Text, ": <") {
			citations = append(citations, cite("prose", current.Line, current.Text))
		}
	}
	if document.Path == "docs/commands.md" {
		return citations
	}
	for _, line := range document.Fenced {
		text, _, _ := strings.Cut(strings.TrimSpace(line.Text), " #")
		if strings.HasPrefix(text, "ele ") {
			citations = append(citations, cite("fenced", line.Number, strings.TrimSpace(text)))
		}
	}
	return citations
}

func usageFlags(path []string) map[string]bool {
	flags := map[string]bool{}
	for _, line := range usageLines() {
		fields := strings.Fields(line)[1:]
		if len(fields) < len(path) || !slices.Equal(fields[:len(path)], path) || (len(fields) > len(path) && commandWord.MatchString(fields[len(path)])) {
			continue
		}
		for _, field := range fields[len(path):] {
			if name := strings.TrimRight(strings.TrimLeft(field, "["), "]."); strings.HasPrefix(name, "-") && name != "--" {
				flags[name] = true
			}
		}
	}
	return flags
}

func usageLines() []string {
	var lines []string
	for _, line := range strings.Split(usage, "\n")[1:] {
		lines = append(lines, strings.TrimSpace(line))
	}
	return lines
}

func usagePaths() [][]string {
	var paths [][]string
	for _, line := range usageLines() {
		var path []string
		for _, field := range strings.Fields(line)[1:] {
			if !commandWord.MatchString(field) {
				break
			}
			path = append(path, field)
		}
		if !slices.ContainsFunc(paths, func(seen []string) bool { return slices.Equal(seen, path) }) {
			paths = append(paths, path)
		}
	}
	return paths
}

func TestCommandsDocHoldsEveryUsageLine(t *testing.T) {
	content, err := os.ReadFile(filepath.Join("..", "..", "docs", "commands.md"))
	require.NoError(t, err)
	lines := strings.Split(strings.ReplaceAll(string(content), "\r\n", "\n"), "\n")
	synopses := usageLines()
	for _, synopsis := range synopses {
		require.True(t, slices.Contains(lines, synopsis), "%q is in usage but not a line of docs/commands.md", synopsis)
	}
	fenced := false
	for _, line := range lines {
		if strings.HasPrefix(line, "```") {
			fenced = !fenced
			continue
		}
		if fenced && strings.HasPrefix(line, "ele ") {
			require.True(t, slices.Contains(synopses, line), "%q is in docs/commands.md's code fences but not in usage", line)
		}
	}
}

func TestDocsCiteOnlyUsage(t *testing.T) {
	documents, err := doclint.Documents(filepath.Join("..", ".."))
	require.NoError(t, err)
	report := doclint.Check(documents, usageCitations, unbuiltCommands, foreignCommands)
	require.Empty(t, report.Problems)
	require.Positive(t, report.Read["fenced"])
	require.Positive(t, report.Read["prose"])
}

func TestRunAnswersHelpForEveryCommand(t *testing.T) {
	paths := usagePaths()
	for name := range commands {
		require.True(t, slices.ContainsFunc(paths, func(path []string) bool { return len(path) > 0 && path[0] == name }), "%s has no usage line", name)
	}
	for _, invocation := range paths {
		full := strings.Join(invocation, " ")
		// A path with no purposes entry, such as ticket ledger record, answers under its nearest parent's name.
		name := full
		for depth := len(invocation); depth > 0; depth-- {
			if prefix := strings.Join(invocation[:depth], " "); purposes[prefix] != "" {
				name = prefix
				break
			}
		}
		stdout, stderr, code := runSplit(t, append(invocation, "--help")...)
		require.Equal(t, 0, code, full)
		require.Empty(t, stderr, full)
		require.Regexp(t, `^(ele `+regexp.QuoteMeta(name)+`( .*)?\n)+[A-Z][^\n]*\.\n(  --\S.*\n)*$`, stdout, full)
		synopsis, _, _ := strings.Cut(stdout, "\n"+purposes[name])
		for _, row := range regexp.MustCompile(`(?m)^  (--\S+ \S+) {2,}`).FindAllStringSubmatch(stdout, -1) {
			require.Regexp(t, regexp.QuoteMeta(row[1])+`(\]|\s|$)`, synopsis, "%s: a flag's placeholder is its synopsis's, whole", full)
			require.Equal(t, strings.Count(row[1], "["), strings.Count(row[1], "]"), "%s: %s cut inside its brackets", full, row[1])
		}
	}
}

func TestRunListsEachRecallFlagInItsHelp(t *testing.T) {
	stdout, _, code := runSplit(t, "recall", "-h")
	require.Equal(t, 0, code)
	for _, line := range []string{
		`--all {21}search every owner`,
		`--kind <k,k> {14}comma-separated kinds: note`,
		`--limit <n> {15}most matches to return`,
		`--no-sync {17}search without syncing first`,
		`--owner <name> {12}search this owner`,
		`--project <name> {10}only this project`,
		`--since <YYYY-MM-DD\|Nd>   only entries from this local day`,
	} {
		require.Regexp(t, `(?m)^  `+line, stdout)
	}
}

func TestRunPrintsACommandsHelpFromItsFlags(t *testing.T) {
	for _, flag := range []string{"--help", "-h"} {
		stdout, stderr, code := runSplit(t, "handoff", "list", flag)
		require.Equal(t, 0, code)
		require.Empty(t, stderr)
		require.Equal(t, `ele handoff list [--all] [--owner <name>] [--project <name>]
Pending handoffs for the project, newest first.
  --all              add closed and superseded handoffs
  --owner <name>     list this owner's handoffs instead of the resolved one's
  --project <name>   list this project's handoffs instead of the working directory's
`, stdout)
	}
}

func TestRunPrintsSynopsisAndPurposeForACommandWithoutFlags(t *testing.T) {
	stdout, stderr, code := runSplit(t, "stats", "--help")
	require.Equal(t, 0, code)
	require.Empty(t, stderr)
	require.Equal(t, "ele stats\nIndex counts and disk use.\n", stdout)
}

func TestRunPrintsTheOverviewNamingEveryCommand(t *testing.T) {
	for _, args := range [][]string{{}, {"--help"}, {"-h"}, {"help"}} {
		stdout, stderr, code := runSplit(t, args...)
		require.Equal(t, 0, code, args)
		require.Empty(t, stderr, args)
		for name := range commands {
			require.Regexp(t, `(?m)^  `+name+`( \S+)? {2,}\S`, stdout, args)
		}
		require.Contains(t, stdout, "\n  ele remember --kind decision|fact|handoff|question|reminder [--done-file <path>] [--due <YYYY-MM-DD[THH:MM]>] [--every <interval>] [--everywhere | --global] [--owner <name>] [--project <name>] [--session <id>] [--supersedes <id>...] <words>\n", "every flag shows without a second call")
	}
	for _, row := range regexp.MustCompile(`(?m)^  ([a-z-]+)(?: [a-z-]+)? {2,}\S`).FindAllStringSubmatch(overview, -1) {
		require.Contains(t, commands, row[1], "the overview names only commands that run")
	}
}

func TestRunReadsHelpAndVersionTheConventionalWays(t *testing.T) {
	version, _, versionCode := runSplit(t, "version")
	require.Equal(t, 0, versionCode)
	for _, flag := range []string{"--version", "-v"} {
		stdout, stderr, code := runSplit(t, flag)
		require.Equal(t, 0, code, stderr)
		require.Equal(t, version, stdout, flag)
	}
	for _, command := range [][]string{{"recall"}, {"checkpoint", "stats"}} {
		want, _, _ := runSplit(t, append(slices.Clone(command), "--help")...)
		stdout, stderr, code := runSplit(t, append([]string{"help"}, command...)...)
		require.Equal(t, 0, code, stderr)
		require.Equal(t, want, stdout, command)
	}
	overview, _, _ := runSplit(t, "help")
	for _, asked := range []string{"--help", "-h", "-v", "help"} {
		stdout, stderr, code := runSplit(t, "help", asked)
		require.Equal(t, 0, code, stderr)
		require.Equal(t, overview, stdout, asked)
	}
	_, stderr, unknownCode := runSplit(t, "help", "bogus")
	require.Equal(t, 2, unknownCode)
	require.Equal(t, "ele: unknown command \"bogus\"\n"+usage+"\n", stderr)
}

func TestRunRejectsAMisusedCommandWithOnlyItsHelp(t *testing.T) {
	stdout, stderr, code := runSplit(t, "backup")
	require.Equal(t, 2, code)
	require.Empty(t, stdout)
	require.Equal(t, "ele backup <dir>\n"+purposes["backup"]+"\n", stderr)
}

func TestRunRejectsAMisusedGroupWithItsSynopses(t *testing.T) {
	stdout, stderr, code := runSplit(t, "handoff", "bogus")
	require.Equal(t, 2, code)
	require.Empty(t, stdout)
	require.Equal(t, `ele: unknown handoff subcommand "bogus"
ele handoff close [--owner <name>] [--project <name>] <id>...
ele handoff list [--all] [--owner <name>] [--project <name>]
ele handoff reopen [--owner <name>] [--project <name>] <id>...
`, stderr)

	for _, flag := range []string{"--help", "-h"} {
		stdout, stderr, code = runSplit(t, "handoff", flag)
		require.Equal(t, 0, code, flag)
		require.Empty(t, stderr, flag)
		require.True(t, strings.HasPrefix(stdout, "ele handoff close "), stdout)
	}
}

func TestRunRejectsAnUnknownCommandWithTheSynopsisList(t *testing.T) {
	stdout, stderr, code := runSplit(t, "bogus")
	require.Equal(t, 2, code)
	require.Empty(t, stdout)
	require.Equal(t, "ele: unknown command \"bogus\"\n"+usage+"\n", stderr)
}

func TestRunRejectsAnUnknownFlagWithThatCommandsHelp(t *testing.T) {
	stdout, stderr, code := runSplit(t, "recall", "--bogus", "pydantic")
	require.Equal(t, 2, code)
	require.Empty(t, stdout)
	require.True(t, strings.HasPrefix(stderr, "flag provided but not defined: -bogus\nele recall [--all"), stderr)
	require.Contains(t, stderr, "  --limit <n>")
	require.NotContains(t, stderr, "ele backup")
}

func TestUsageCitations(t *testing.T) {
	tests := []struct {
		document string
		foreign  map[string]string
		name     string
		path     string
		problem  string
		read     map[string]int
		unbuilt  map[string]string
	}{
		{name: "a bare -- before prose", document: "Run `ele run hold <commit> -- -rc1 x`.\n", read: map[string]int{"prose": 1}},
		{name: "a flag of another line's path", document: "Run `ele edit-check --since 7d`.\n", problem: "docs/a.md:1: prose `ele edit-check --since 7d` names nothing in the repository", read: map[string]int{"prose": 1}},
		{name: "a foreign entry no document holds", document: "Run `ele plan show`.\n", foreign: map[string]string{"ele gone": "reason"}, problem: "`ele gone` is on the foreign list but no document cites it, so drop its entry", read: map[string]int{"prose": 1}},
		{name: "a group alone", document: "See `ele owner`.\n", read: map[string]int{"prose": 1}},
		{name: "a group followed by a flag", document: "Run `ele owner --move`.\n", problem: "docs/a.md:1: prose `ele owner --move` names nothing in the repository", read: map[string]int{"prose": 1}},
		{name: "a group followed by an unknown word", document: "Run `ele owner project`.\n", problem: "docs/a.md:1: prose `ele owner project` names nothing in the repository", read: map[string]int{"prose": 1}},
		{name: "a placeholder for the command", document: "Run `ele <command> --help` or `ele help plan`.\n", read: map[string]int{"prose": 2}},
		{name: "a quoted message", document: "It prints `ele could not read: <err>`.\n", read: map[string]int{}},
		{name: "a removed alternative", document: "Run `ele flag good|bad|meh`.\n", problem: "docs/a.md:1: prose `ele flag good|bad|meh` names nothing in the repository", read: map[string]int{"prose": 1}},
		{name: "a renamed third word", document: "Run `ele run hook promptx`.\n", problem: "docs/a.md:1: prose `ele run hook promptx` names nothing in the repository", read: map[string]int{"prose": 1}},
		{name: "a resolving unbuilt entry", document: "Run `ele plan show`.\n", problem: "docs/a.md:1: `ele plan show` resolves, so drop its unbuilt entry (item-name)", read: map[string]int{"prose": 1}, unbuilt: map[string]string{"ele plan show": "item-name"}},
		{name: "a stale fenced line in docs/commands.md", path: "docs/commands.md", document: "```sh\nele plan shw\n```\n", read: map[string]int{}},
		{name: "a stale indented fenced line", document: "- Run:\n\n    ```sh\n    ele plan shw\n    ```\n", problem: "docs/a.md:4: fenced `ele plan shw` names nothing in the repository", read: map[string]int{"fenced": 1}},
		{name: "a three-word path and alternatives", document: "Run `ele run hook prompt` and `ele flag good|bad <why>`.\n", read: map[string]int{"prose": 2}},
		{name: "a trailing comment holding a flag", document: "```sh\nele plan show   # not --bogus\n```\n", read: map[string]int{"fenced": 1}},
		{name: "a wrapped citation", document: "Run `ele plan\n  shw` now.\n", problem: "docs/a.md:1: prose `ele plan shw` names nothing in the repository", read: map[string]int{"prose": 1}},
		{name: "an unknown command", document: "Run `ele bogus`.\n", problem: "docs/a.md:1: prose `ele bogus` names nothing in the repository", read: map[string]int{"prose": 1}},
		{name: "an unknown flag on a real command", document: "Run `ele plan show --bogus`.\n", problem: "docs/a.md:1: prose `ele plan show --bogus` names nothing in the repository", read: map[string]int{"prose": 1}},
		{name: "help on a group and version alone", document: "Run `ele run --help`, `ele --version` and `ele recall -h`.\n", read: map[string]int{"prose": 3}},
		{name: "version after a command", document: "Run `ele plan show --version`.\n", problem: "docs/a.md:1: prose `ele plan show --version` names nothing in the repository", read: map[string]int{"prose": 1}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			path := test.path
			if path == "" {
				path = "docs/a.md"
			}
			report := doclint.Check([]doclint.Document{doclint.Parse(path, test.document)}, usageCitations, test.unbuilt, test.foreign)
			var want []string
			if test.problem != "" {
				want = []string{test.problem}
			}
			require.Equal(t, want, report.Problems)
			require.Equal(t, test.read, report.Read)
		})
	}
}
