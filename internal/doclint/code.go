package doclint

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	fileExtensions = map[string]bool{"csv": true, "db": true, "go": true, "html": true, "json": true, "jsonl": true, "lock": true, "log": true, "md": true, "sh": true, "sqlite": true, "toml": true, "txt": true, "yaml": true, "yml": true}
	identifier     = regexp.MustCompile(`^([A-Za-z_]\w*)(?:\.\w+)*(?:\(\))?$`)
	packageLink    = regexp.MustCompile(`^(?:'s)?,?\s*$`)
	qualified      = regexp.MustCompile(`^([a-z][a-z0-9]*)\.([A-Za-z_]\w*)(?:\.\w+)*(?:\(\))?$`)
	repositoryPath = regexp.MustCompile(`^\.?[\w-]+(?:/[\w.-]+)+/?$`)
	unquoted       = regexp.MustCompile(`(?:^|[\s(])((?:cmd|internal)/[\w/-]+?)(?:'s)?,?\s*$`)
)

type packages struct {
	byName map[string]map[string]bool
	byPath map[string]map[string]bool
}

// Code returns a reader that resolves a Document's code citations against the tree at root: a path under a top-level
// directory, `pkg.Ident` naming a package under internal/, and a Go package beside an identifier, the package quoted or
// not. An identifier is read only when exported or declared, and a span ending in a file extension is a file name
// unless the package declares the name, as `run.Lock`. A path holding a placeholder or glob is not read, nor one under
// .git, which a linked worktree holds as a file.
func Code(root string) (func(Document) []Citation, error) {
	index, err := indexPackages(root)
	if err != nil {
		return nil, err
	}
	topLevel := map[string]bool{}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			topLevel[entry.Name()] = true
		}
	}
	return func(document Document) []Citation {
		var citations []Citation
		for position, current := range document.Spans {
			if citation, ok := readPath(root, topLevel, current); ok {
				citations = append(citations, citation)
			}
			if citation, ok := readQualified(index, current); ok {
				citations = append(citations, citation)
			}
			if position == 0 {
				continue
			}
			if citation, ok := readBeside(index, document, document.Spans[position-1], current); ok {
				citations = append(citations, citation)
			}
		}
		for _, current := range document.Spans {
			if citation, ok := readUnquoted(index, document, current); ok {
				citations = append(citations, citation)
			}
		}
		return citations
	}, nil
}

func declared(declarations map[string]bool, text string, span string) (citation Citation, read bool) {
	name := identifier.FindStringSubmatch(text)[1]
	resolves := declarations[name]
	if !resolves && (fileName(span) || !ast.IsExported(name)) {
		return Citation{}, false
	}
	return Citation{Resolves: resolves, Text: text}, true
}

func fileName(text string) bool {
	dot := strings.LastIndex(text, ".")
	return dot >= 0 && fileExtensions[strings.ToLower(text[dot+1:])]
}

func indexPackages(root string) (packages, error) {
	index := packages{byName: map[string]map[string]bool{}, byPath: map[string]map[string]bool{}}
	for _, top := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(root, top), func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || filepath.Ext(path) != ".go" {
				return err
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
			if err != nil {
				return err
			}
			relative, err := filepath.Rel(root, filepath.Dir(path))
			if err != nil {
				return err
			}
			relative = filepath.ToSlash(relative)
			if index.byPath[relative] == nil {
				index.byPath[relative] = map[string]bool{}
			}
			names := index.byPath[relative]
			for _, declaration := range file.Decls {
				switch typed := declaration.(type) {
				case *ast.FuncDecl:
					names[typed.Name.Name] = true
				case *ast.GenDecl:
					for _, spec := range typed.Specs {
						switch spec := spec.(type) {
						case *ast.TypeSpec:
							names[spec.Name.Name] = true
						case *ast.ValueSpec:
							for _, name := range spec.Names {
								names[name.Name] = true
							}
						}
					}
				}
			}
			if top == "internal" {
				index.byName[filepath.Base(relative)] = names
			}
			return nil
		})
		if err != nil {
			return packages{}, err
		}
	}
	return index, nil
}

func readBeside(index packages, document Document, before Span, current Span) (Citation, bool) {
	declarations, ok := index.byPath[strings.TrimSuffix(before.Text, "/")]
	if !ok || !identifier.MatchString(current.Text) || !packageLink.MatchString(document.Prose[before.End:current.Start]) || strings.Count(document.Prose[before.End:current.Start], "\n") > 1 {
		return Citation{}, false
	}
	citation, read := declared(declarations, current.Text, current.Text)
	citation.Form, citation.Line, citation.Text = "package identifier", current.Line, before.Text+" "+current.Text
	return citation, read
}

func readPath(root string, topLevel map[string]bool, current Span) (Citation, bool) {
	path, _, _ := strings.Cut(current.Text, "#")
	top, _, _ := strings.Cut(path, "/")
	if !repositoryPath.MatchString(path) || !topLevel[top] || top == ".git" {
		return Citation{}, false
	}
	_, err := os.Stat(filepath.Join(root, filepath.FromSlash(path)))
	return Citation{Form: "path", Line: current.Line, Resolves: err == nil, Text: current.Text}, true
}

func readQualified(index packages, current Span) (Citation, bool) {
	match := qualified.FindStringSubmatch(current.Text)
	if match == nil {
		return Citation{}, false
	}
	declarations, ok := index.byName[match[1]]
	if !ok {
		return Citation{}, false
	}
	citation, read := declared(declarations, current.Text[len(match[1])+1:], current.Text)
	citation.Form, citation.Line, citation.Text = "pkg.Ident", current.Line, current.Text
	return citation, read
}

func readUnquoted(index packages, document Document, current Span) (Citation, bool) {
	lineStart := strings.LastIndex(document.Prose[:current.Start], "\n") + 1
	match := unquoted.FindStringSubmatch(document.Prose[lineStart:current.Start])
	if match == nil || !identifier.MatchString(current.Text) {
		return Citation{}, false
	}
	declarations, ok := index.byPath[match[1]]
	if !ok {
		return Citation{}, false
	}
	citation, read := declared(declarations, current.Text, current.Text)
	citation.Form, citation.Line, citation.Text = "package identifier", current.Line, match[1]+" "+current.Text
	return citation, read
}
