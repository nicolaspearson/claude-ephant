package checkpoint

import (
	"bytes"
	"context"
	"fmt"
	"go/scanner"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

type goGraph struct {
	// directories maps a package's root-relative directory to its import path.
	directories map[string]string
	entries     []goListEntry
	imports     map[string]string
}

type goListEntry struct {
	dependencies []string
	importPath   string
}

type goToken struct {
	imported bool
	literal  string
	token    token.Token
}

// dependents is the package and every package whose code or tests depend on it, directly or not, as root-relative directories.
func (g *goGraph) dependents(importPath string) []string {
	found := []string{g.imports[importPath]}
	for _, entry := range g.entries {
		if !slices.ContainsFunc(entry.dependencies, func(dependency string) bool {
			return dependency == importPath || strings.HasPrefix(dependency, importPath+" [")
		}) {
			continue
		}
		base, _, _ := strings.Cut(entry.importPath, " ")
		base = strings.TrimSuffix(strings.TrimSuffix(base, ".test"), "_test")
		if directory, ok := g.imports[base]; ok {
			found = append(found, directory)
		}
	}
	slices.Sort(found)
	return slices.Compact(found)
}

func compilerDirective(comment string) bool {
	for _, prefix := range []string{"//go:", "//line ", "/*line ", "//export ", "// +build"} {
		if strings.HasPrefix(comment, prefix) {
			return true
		}
	}
	return false
}

// goCommentOnly holds where the two versions differ in comments or layout alone and no changed comment is one the compiler or test runner reads. A file that does not scan is a code edit.
func goCommentOnly(previous []byte, current []byte) bool {
	previousTokens, previousComments, previousCgo, ok := scanGo(previous)
	if !ok {
		return false
	}
	currentTokens, currentComments, currentCgo, ok := scanGo(current)
	if !ok || !slices.Equal(previousTokens, currentTokens) {
		return false
	}
	changed := symmetricDifference(previousComments, currentComments)
	if len(changed) == 0 {
		return true
	}
	// An example's expected output runs on, one comment a line, below its `// Output:` line, and a cgo preamble is a comment.
	if previousCgo || currentCgo || slices.ContainsFunc(previousComments, outputLine) || slices.ContainsFunc(currentComments, outputLine) {
		return false
	}
	return !slices.ContainsFunc(changed, compilerDirective)
}

// loadGoGraph lists the module's packages with their test variants, so a package imported only from a test file still counts as a dependent.
func loadGoGraph(ctx context.Context, root string) (*goGraph, error) {
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		return nil, err
	}
	var stdout, stderr bytes.Buffer
	command := exec.CommandContext(ctx, "go", "list", "-e", "-test", "-f", "{{.ImportPath}}\t{{.Dir}}\t{{join .Deps \" \"}}", "./...")
	command.Dir = root
	command.Stdout, command.Stderr = &stdout, &stderr
	if err := command.Run(); err != nil {
		return nil, fmt.Errorf("go list: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	physicalRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, err
	}
	graph := &goGraph{directories: map[string]string{}, imports: map[string]string{}}
	for line := range strings.SplitSeq(strings.TrimRight(stdout.String(), "\n"), "\n") {
		fields := strings.SplitN(line, "\t", 3)
		if len(fields) != 3 {
			continue
		}
		graph.entries = append(graph.entries, goListEntry{dependencies: strings.Fields(fields[2]), importPath: fields[0]})
		if strings.Contains(fields[0], " ") || strings.HasSuffix(fields[0], ".test") || strings.HasSuffix(fields[0], "_test") {
			continue
		}
		directory, err := filepath.EvalSymlinks(fields[1])
		if err != nil {
			continue
		}
		relative, err := filepath.Rel(physicalRoot, directory)
		if err != nil || !filepath.IsLocal(relative) && relative != "." {
			continue
		}
		relative = filepath.ToSlash(relative)
		graph.directories[relative] = fields[0]
		graph.imports[fields[0]] = relative
	}
	return graph, nil
}

func outputLine(comment string) bool {
	text := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(comment, "//"), "/*")))
	return strings.HasPrefix(text, "output:") || strings.HasPrefix(text, "unordered output:")
}

// scanGo returns the tokens but comments, each string marked where it sits in the imports, the comments, whether the file imports "C", and whether it scanned.
func scanGo(source []byte) ([]goToken, []string, bool, bool) {
	files := token.NewFileSet()
	failed := false
	var lexer scanner.Scanner
	lexer.Init(files.AddFile("", files.Base(), len(source)), source, func(token.Position, string) { failed = true }, scanner.ScanComments)
	var tokens []goToken
	var comments []string
	cgo, inImports := false, false
	previous := token.ILLEGAL
	for {
		_, kind, literal := lexer.Scan()
		if kind == token.EOF {
			break
		}
		imported := false
		switch kind {
		case token.COMMENT:
			comments = append(comments, literal)
			continue
		case token.SEMICOLON:
			// An automatic semicolon's literal is "\n", an explicit one's ";": layout, not code.
			literal = ""
		case token.STRING:
			imported = previous == token.IMPORT || inImports
			cgo = cgo || imported && literal == `"C"`
		case token.LPAREN:
			inImports = inImports || previous == token.IMPORT
		case token.RPAREN:
			inImports = false
		}
		tokens = append(tokens, goToken{imported: imported, literal: literal, token: kind})
		previous = kind
	}
	return tokens, comments, cgo, !failed
}

// stringLiterals returns a Go file's string literals outside its imports, unquoted, and each run of them passed side by side joined by `/`: `filepath.Join("..", "..", "plugin")` names `../../plugin` and no one of its parts does.
func stringLiterals(source []byte) []string {
	tokens, _, _, _ := scanGo(source)
	var literals, run []string
	flush := func() {
		if len(run) > 1 {
			literals = append(literals, strings.Join(run, "/"))
		}
		run = nil
	}
	for at, scanned := range tokens {
		if scanned.token != token.STRING || scanned.imported {
			if scanned.token != token.COMMA {
				flush()
			}
			continue
		}
		unquoted, err := strconv.Unquote(scanned.literal)
		if err != nil {
			flush()
			continue
		}
		literals = append(literals, unquoted)
		if at > 0 && tokens[at-1].token != token.COMMA {
			flush()
		}
		run = append(run, unquoted)
	}
	flush()
	return literals
}

func symmetricDifference(left []string, right []string) []string {
	counts := map[string]int{}
	for _, item := range left {
		counts[item]++
	}
	for _, item := range right {
		counts[item]--
	}
	var changed []string
	for item, count := range counts {
		if count != 0 {
			changed = append(changed, item)
		}
	}
	slices.Sort(changed)
	return changed
}
