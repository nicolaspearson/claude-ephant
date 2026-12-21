package doclint

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

var (
	foreignCode = map[string]string{
		".claude-plugin/plugin.json": "relative to plugin/, in a list of the plugin's files",
		".claude/settings.json":      "the settings an eval case scaffolds in its sandbox",
		".documentation/adr":         "an ADR directory in a user's repository",
		"docs/adr":                   "an ADR directory in a user's repository",
		"docs/decisions":             "an ADR directory in a user's repository",
		"store.Save":                 "an illustrative trace in an example of a checked claim",
	}
	unbuiltCode = map[string]string{}
)

const widget = "package widget\n\nfunc Build() {}\n\nfunc Lock() {}\n\nfunc helper() {}\n\ntype Shape struct{}\n"

func TestCheck(t *testing.T) {
	documents := []Document{{Path: "docs/a.md"}}
	cite := func(Document) []Citation {
		return []Citation{
			{Form: "path", Line: 1, Resolves: true, Text: "built"},
			{Form: "path", Line: 2, Text: "gone"},
			{Form: "path", Line: 3, Text: "theirs"},
			{Form: "path", Line: 4, Text: "planned"},
		}
	}
	tests := []struct {
		foreign  map[string]string
		name     string
		problems []string
		unbuilt  map[string]string
	}{
		{
			name:     "a foreign entry no document holds",
			foreign:  map[string]string{"stale": "reason", "theirs": "reason"},
			unbuilt:  map[string]string{"planned": "reason"},
			problems: []string{"`stale` is on the foreign list but no document cites it, so drop its entry", "docs/a.md:2: path `gone` names nothing in the repository"},
		},
		{
			name:     "an unbuilt entry no document holds",
			foreign:  map[string]string{"theirs": "reason"},
			unbuilt:  map[string]string{"planned": "reason", "stale": "reason"},
			problems: []string{"`stale` is on the unbuilt list but no document cites it, so drop its entry", "docs/a.md:2: path `gone` names nothing in the repository"},
		},
		{
			name:     "an unbuilt entry that resolves",
			foreign:  map[string]string{"theirs": "reason"},
			unbuilt:  map[string]string{"built": "item-name", "planned": "reason"},
			problems: []string{"docs/a.md:1: `built` resolves, so drop its unbuilt entry (item-name)", "docs/a.md:2: path `gone` names nothing in the repository"},
		},
		{
			name:     "unlisted citations that resolve to nothing",
			problems: []string{"docs/a.md:2: path `gone` names nothing in the repository", "docs/a.md:3: path `theirs` names nothing in the repository", "docs/a.md:4: path `planned` names nothing in the repository"},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			report := Check(documents, cite, test.unbuilt, test.foreign)
			require.Equal(t, test.problems, report.Problems)
			require.Equal(t, map[string]int{"path": 4}, report.Read)
		})
	}
}

func TestCode(t *testing.T) {
	tests := []struct {
		document string
		name     string
		problem  string
		read     map[string]int
	}{
		{name: "a declared name that is also a file extension", document: "Call `widget.Lock` and see `internal/widget` `Lock`.\n", read: map[string]int{"package identifier": 1, "path": 1, "pkg.Ident": 1}},
		{name: "a declared pkg.Ident", document: "Call `widget.Build`.\n", read: map[string]int{"pkg.Ident": 1}},
		{name: "a fenced path", document: "```sh\ncat internal/gone.go\n```\n", read: map[string]int{}},
		{name: "a file name beside a package", document: "See `internal/widget`, `README.md`.\n", read: map[string]int{"path": 1}},
		{name: "a file name shaped like pkg.Ident", document: "Write `widget.json` and `widget.JSON`.\n", read: map[string]int{}},
		{name: "a method of a declared type", document: "Call `widget.Shape.Area`.\n", read: map[string]int{"pkg.Ident": 1}},
		{name: "a package and an identifier a blank line apart", document: "See `internal/widget`\n\n`Built`.\n", read: map[string]int{"path": 1}},
		{name: "a package beside a declared identifier", document: "See `internal/widget` `Build`, `cmd/tool`'s `Run` and `internal/widget`, `helper`.\n", read: map[string]int{"package identifier": 3, "path": 3}},
		{name: "a package beside a renamed identifier", document: "See `internal/widget` `Built`.\n", problem: "docs/a.md:1: package identifier `internal/widget Built` names nothing in the repository", read: map[string]int{"package identifier": 1, "path": 1}},
		{name: "a package beside a renamed identifier on the next line", document: "See `internal/widget`\n`Built`.\n", problem: "docs/a.md:2: package identifier `internal/widget Built` names nothing in the repository", read: map[string]int{"package identifier": 1, "path": 1}},
		{name: "a path holding a placeholder", document: "Read `internal/<name>/x.go`.\n", read: map[string]int{}},
		{name: "a path to a file that exists", document: "Read `internal/widget/widget.go`.\n", read: map[string]int{"path": 1}},
		{name: "a path to a missing file", document: "Read `internal/widget/gone.go`.\n", problem: "docs/a.md:1: path `internal/widget/gone.go` names nothing in the repository", read: map[string]int{"path": 1}},
		{name: "a path under .git", document: "Read `.git/info/attributes`.\n", read: map[string]int{}},
		{name: "a pkg.Ident of another repository", document: "Call `json.Marshal`.\n", read: map[string]int{}},
		{name: "a renamed pkg.Ident", document: "Call `widget.Gone`.\n", problem: "docs/a.md:1: pkg.Ident `widget.Gone` names nothing in the repository", read: map[string]int{"pkg.Ident": 1}},
		{name: "a top-level word that is no directory", document: "Read `skills/plan/SKILL.md`.\n", read: map[string]int{}},
		{name: "an unexported name declared nowhere", document: "Call `widget.gone`.\n", read: map[string]int{}},
		{name: "an unquoted package beside a renamed identifier", document: "As (cmd/tool's `Ran`) does.\n", problem: "docs/a.md:1: package identifier `cmd/tool Ran` names nothing in the repository", read: map[string]int{"package identifier": 1}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			require.NoError(t, os.MkdirAll(filepath.Join(root, ".documentation", "specs"), 0o755))
			require.NoError(t, os.MkdirAll(filepath.Join(root, ".git", "info"), 0o755))
			require.NoError(t, os.WriteFile(filepath.Join(root, ".git", "info", "attributes"), nil, 0o644))
			for path, content := range map[string]string{"cmd/tool/main.go": "package main\n\nfunc Run() {}\n", "docs/a.md": test.document, "internal/widget/widget.go": widget} {
				require.NoError(t, os.MkdirAll(filepath.Join(root, filepath.Dir(path)), 0o755))
				require.NoError(t, os.WriteFile(filepath.Join(root, path), []byte(content), 0o644))
			}
			documents, err := Documents(root)
			require.NoError(t, err)
			cite, err := Code(root)
			require.NoError(t, err)
			report := Check(documents, cite, nil, nil)
			var want []string
			if test.problem != "" {
				want = []string{test.problem}
			}
			require.Equal(t, want, report.Problems)
			require.Equal(t, test.read, report.Read)
		})
	}
}

func TestDocsCiteCodeThatExists(t *testing.T) {
	root := filepath.Join("..", "..")
	documents, err := Documents(root)
	require.NoError(t, err)
	cite, err := Code(root)
	require.NoError(t, err)
	report := Check(documents, cite, unbuiltCode, foreignCode)
	require.Empty(t, report.Problems)
	for _, form := range []string{"package identifier", "path", "pkg.Ident"} {
		require.Positive(t, report.Read[form], form)
	}
}

func TestParse(t *testing.T) {
	document := Parse("docs/a.md", "- Run:\n\n    ```sh\n    ele plan show\n    ```\n\n  `ele plan\n  check` after.\n")
	require.Equal(t, []Line{{Number: 4, Text: "    ele plan show"}}, document.Fenced)
	require.Equal(t, []Span{{End: 32, Line: 7, Start: 14, Text: "ele plan check"}}, document.Spans)
	nested := Parse("docs/c.md", "- a\n  - b\n\n      ```\n      `ele x`\n      ```\n")
	require.Equal(t, []Line{{Number: 5, Text: "      `ele x`"}}, nested.Fenced)
	require.Empty(t, nested.Spans)
	require.Empty(t, Parse("docs/d.md", "    ```\n    ele x\n    ```\n").Fenced)
	require.Empty(t, Parse("docs/e.md", "```go `x`\nele y\n").Fenced)
	unclosed := Parse("docs/b.md", "```\n```sh\nele x\n```\n~~~\nele y")
	require.Equal(t, []Line{{Number: 2, Text: "```sh"}, {Number: 3, Text: "ele x"}, {Number: 6, Text: "ele y"}}, unclosed.Fenced)
	require.Empty(t, unclosed.Spans)
}
