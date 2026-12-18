package editcheck

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/nicolaspearson/claude-ephant/internal/plan"
)

const (
	// Prose that short at HEAD was never wrapped, so it holds no width: a stub README, a list of short bullets.
	minimumCut = 60
	// A line a few columns short of the cut is word length, not a reflow left ragged.
	raggedMargin = 10
)

var (
	linkDefinition = regexp.MustCompile(`^\[[^\]]+\]:\s*\S`)
	listItem       = regexp.MustCompile(`^\s*([-*+]|\d+[.)])\s`)
	setextLine     = regexp.MustCompile(`^(=+|-+)$`)
)

func breakable(line string) bool {
	words := strings.Fields(line)
	return len(words) > 0 && firstUnit(line, false) != strings.Join(words, " ")
}

func columns(line string) int {
	return utf8.RuneCountInString(strings.TrimRight(line, " \t\r"))
}

// A code span or link moves whole: one split across lines is itself a wrap fault.
func firstUnit(line string, inSpan bool) string {
	words := strings.Fields(line)
	unit := words[0]
	for _, word := range words[1:] {
		open := (strings.Count(unit, "`")%2 == 1) != inSpan || strings.Count(unit, "[") > strings.Count(unit, "]") || (strings.Contains(unit, "](") && strings.Count(unit, "(") > strings.Count(unit, ")"))
		if !open {
			break
		}
		unit += " " + word
	}
	return unit
}

func hardBreak(line string) bool {
	line = strings.TrimSuffix(line, "\r")
	return strings.HasSuffix(line, "  ") || strings.HasSuffix(line, `\`) || strings.HasSuffix(strings.TrimSpace(line), "<br>")
}

func proseLines(lines []string) []bool {
	prose := make([]bool, len(lines))
	fenced := plan.Fenced(lines)
	inFront := len(lines) > 0 && strings.TrimSpace(lines[0]) == "---"
	inComment := false
	for index, line := range lines {
		trimmed := strings.TrimSpace(line)
		if inFront {
			inFront = index == 0 || trimmed != "---"
			continue
		}
		if inComment || strings.HasPrefix(trimmed, "<!--") {
			inComment = !strings.Contains(trimmed, "-->")
			continue
		}
		_, _, heading := plan.Heading(line)
		if setextLine.MatchString(trimmed) {
			if index > 0 {
				prose[index-1] = false
			}
			continue
		}
		prose[index] = trimmed != "" && !fenced[index] && !heading && !linkDefinition.MatchString(trimmed) && !strings.ContainsAny(trimmed[:1], "|><")
	}
	return prose
}

// A width over 100 keeps no wrap the check can hold a file to.
func unwrapped(name string, head []byte, content []byte, edits []hunk) []Finding {
	cut := wrapCut(strings.Split(string(head), "\n"))
	// A reflow to 80 cuts a few columns short of it: a long line is held to the round width, a ragged one to the cut.
	width := (cut + 9) / 10 * 10
	if cut < minimumCut || width > 100 {
		return nil
	}
	changed := map[int]bool{}
	for _, edit := range edits {
		for number := edit.newStart; number < edit.newStart+edit.newCount; number++ {
			changed[number] = true
		}
	}
	lines := strings.Split(string(content), "\n")
	prose := proseLines(lines)
	var found []Finding
	for index, line := range lines {
		number := index + 1
		if !prose[index] {
			continue
		}
		message := ""
		next := index + 1
		switch {
		case changed[number] && columns(line) > width && breakable(listItem.ReplaceAllString(line, "")):
			message = fmt.Sprintf("line runs to %d columns, past the file's %d.", columns(line), width)
		case next < len(lines) && prose[next] && !listItem.MatchString(lines[next]) && (changed[number] || changed[number+1]) && !hardBreak(line):
			word := firstUnit(lines[next], strings.Count(line, "`")%2 == 1)
			if columns(line) <= cut-raggedMargin && columns(line)+1+utf8.RuneCountInString(word) <= cut {
				message = fmt.Sprintf("line could take %q from the next line within %d columns.", word, cut)
			}
		}
		if message != "" {
			found = append(found, Finding{Check: CheckWrap, File: name, Fingerprint: fingerprint(CheckWrap, message, strings.Join(strings.Fields(line), " ")), Text: fmt.Sprintf("%s:%d: %s", name, number, message)})
		}
	}
	return found
}

func wrap(ctx context.Context, root string, files []string, deadline time.Time) ([]Finding, string) {
	ctx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()
	var found []Finding
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		head, inHead, _ := headVersion(ctx, root, file)
		if ctx.Err() != nil {
			return nil, CutShort
		}
		if !inHead {
			continue
		}
		edits, ok := diffHunks(ctx, head, content)
		if ctx.Err() != nil {
			return nil, CutShort
		}
		if !ok {
			continue
		}
		found = append(found, unwrapped(filepath.ToSlash(Relative(root, []string{file})[0]), head, content, edits)...)
	}
	return found, Read
}

// wrapCut sets the longest tenth of the prose lines aside, as a few long lines do not make a file's wrap.
func wrapCut(lines []string) int {
	prose := proseLines(lines)
	var widths []int
	for index, line := range lines {
		if prose[index] {
			widths = append(widths, columns(line))
		}
	}
	if len(widths) == 0 {
		return 0
	}
	slices.Sort(widths)
	return widths[len(widths)-1-len(widths)/10]
}
