package doclint

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

var (
	fence = regexp.MustCompile("^[ \t]*(`{3,}|~{3,})")
	// A Markdown code span may wrap but never crosses a blank line.
	span    = regexp.MustCompile("`(?:[^`\n]|\n[ \t]*[^`\\s])*`")
	wrapped = regexp.MustCompile(`[ \t]*\n[ \t]*`)
)

type Citation struct {
	Form     string
	Line     int
	Resolves bool
	Text     string
}

// Document is a Markdown file in scope, its fenced lines blanked out of Prose and kept in Fenced.
type Document struct {
	Fenced []Line
	Path   string
	Prose  string
	Spans  []Span
}

type Line struct {
	Number int
	Text   string
}

type Report struct {
	Problems []string
	Read     map[string]int
}

// Span is a code span of a Document's prose, its wrapped lines joined by a space, Start and End its offsets in Prose.
type Span struct {
	End   int
	Line  int
	Start int
	Text  string
}

// Check runs cite over each document and returns a problem for each citation that resolves to nothing and is on
// neither list, for each unbuilt entry a citation resolves, and for each entry of either list that no document holds.
func Check(documents []Document, cite func(Document) []Citation, unbuilt map[string]string, foreign map[string]string) Report {
	report := Report{Read: map[string]int{}}
	held := map[string]bool{}
	for _, document := range documents {
		for _, citation := range cite(document) {
			report.Read[citation.Form]++
			_, isUnbuilt := unbuilt[citation.Text]
			_, isForeign := foreign[citation.Text]
			if isUnbuilt || isForeign {
				held[citation.Text] = true
			}
			switch {
			case isUnbuilt && citation.Resolves:
				report.Problems = append(report.Problems, fmt.Sprintf("%s:%d: `%s` resolves, so drop its unbuilt entry (%s)", document.Path, citation.Line, citation.Text, unbuilt[citation.Text]))
			case !citation.Resolves && !isUnbuilt && !isForeign:
				report.Problems = append(report.Problems, fmt.Sprintf("%s:%d: %s `%s` names nothing in the repository", document.Path, citation.Line, citation.Form, citation.Text))
			}
		}
	}
	for name, list := range map[string]map[string]string{"foreign": foreign, "unbuilt": unbuilt} {
		for text := range list {
			if !held[text] {
				report.Problems = append(report.Problems, fmt.Sprintf("`%s` is on the %s list but no document cites it, so drop its entry", text, name))
			}
		}
	}
	slices.Sort(report.Problems)
	return report
}

// Documents reads the Markdown under docs/ and .documentation/specs of root, each Path relative to root.
func Documents(root string) ([]Document, error) {
	var documents []Document
	for _, directory := range []string{"docs", filepath.Join(".documentation", "specs")} {
		err := filepath.WalkDir(filepath.Join(root, directory), func(path string, entry fs.DirEntry, err error) error {
			if err != nil || entry.IsDir() || filepath.Ext(path) != ".md" {
				return err
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			relative, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			documents = append(documents, Parse(filepath.ToSlash(relative), string(raw)))
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return documents, nil
}

// Parse splits content into prose and fenced lines; a fence opens at any indentation, so one inside a list item counts.
func Parse(path string, content string) Document {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	document := Document{Path: path}
	var open string
	for index, line := range lines {
		if marker := fence.FindStringSubmatch(line); marker != nil {
			switch {
			case open == "":
				open = marker[1]
			case marker[1][0] == open[0] && len(marker[1]) >= len(open) && strings.TrimSpace(line) == marker[1]:
				open = ""
			}
			lines[index] = ""
			continue
		}
		if open != "" {
			document.Fenced = append(document.Fenced, Line{Number: index + 1, Text: line})
			lines[index] = ""
		}
	}
	document.Prose = strings.Join(lines, "\n")
	for _, bounds := range span.FindAllStringIndex(document.Prose, -1) {
		document.Spans = append(document.Spans, Span{
			End:   bounds[1],
			Line:  strings.Count(document.Prose[:bounds[0]], "\n") + 1,
			Start: bounds[0],
			Text:  wrapped.ReplaceAllString(document.Prose[bounds[0]+1:bounds[1]-1], " "),
		})
	}
	return document
}
