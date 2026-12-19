package skilllint

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

var (
	declaration     = regexp.MustCompile("§\\s+numbers\\s+below\\s+are\\s+`([^`\\s]+)/SKILL\\.md`'s")
	numberedHeading = regexp.MustCompile(`^## (\d+)\.\s`)
	// A Markdown code span may wrap but never crosses a blank line.
	paragraphSpan = regexp.MustCompile("`(?:[^`\n]|\n[ \t]*[^`\\s])*`")
	sectionLink   = regexp.MustCompile(`^(?:'s)?(?:(\s+to\s+|\s*–\s*)|\s+and\s+(?:any\s+)?|,\s+)$`)
	sectionOf     = regexp.MustCompile("(?i)^(?:[ \t]+|[ \t]*\n[ \t]*)of\\s+the\\s+([a-z0-9-]+)'s\\s+`?SKILL\\.md")
	sectionRef    = regexp.MustCompile(`§(\d+)`)
)

type sectionNumber struct {
	number int
	offset int
}

type sectionRun struct {
	end     int
	numbers []sectionNumber
	start   int
}

// CheckSections returns a problem for each §N in the Markdown under pluginRoot that resolves to no `## N.` heading, for
// each declaration naming no skill, and for each run of §N with no skill attached in a file with neither a declaration
// nor numbered headings. A §N resolves against the skill attached to it, else the file's declared SKILL.md, else the
// file's own headings; with a declaration naming no skill, only attached §N are checked.
func CheckSections(pluginRoot string) ([]string, error) {
	skills, err := skillSections(filepath.Join(pluginRoot, "skills"))
	if err != nil {
		return nil, err
	}
	return walkMarkdown(pluginRoot, func(path string, content string) []string {
		return checkSectionRefs(path, content, skills, false)
	})
}

// CheckSpecSections returns a problem for each §N, range or list in the Markdown under specs that has no skill name
// attached, and for each §N resolving to no `## N.` heading in that skill's SKILL.md under pluginRoot.
func CheckSpecSections(pluginRoot string, specs string) ([]string, error) {
	skills, err := skillSections(filepath.Join(pluginRoot, "skills"))
	if err != nil {
		return nil, err
	}
	return walkMarkdown(specs, func(path string, content string) []string {
		return checkSectionRefs(path, content, skills, true)
	})
}

// Same line or the line before, never across a blank line or from a heading above: "## 4. Review" then "§7" is not review's §7.
func attachedSkill(before string, after string, skills map[string]map[int]bool) string {
	if match := sectionOf.FindStringSubmatch(after); match != nil {
		if _, ok := skills[strings.ToLower(match[1])]; ok {
			return strings.ToLower(match[1])
		}
	}
	trimmed := strings.TrimRight(before, " \t\n")
	gap := before[len(trimmed):]
	if gap == "" || strings.Count(gap, "\n") > 1 {
		return ""
	}
	line := trimmed[strings.LastIndex(trimmed, "\n")+1:]
	if strings.Contains(gap, "\n") && strings.HasPrefix(line, "#") {
		return ""
	}
	word := strings.ToLower(strings.TrimSuffix(strings.TrimLeft(line[strings.LastIndexAny(line, " \t")+1:], "(\"*"), "'s"))
	if _, ok := skills[word]; ok {
		return word
	}
	return ""
}

func checkSectionRefs(path string, content string, skills map[string]map[int]bool, spec bool) []string {
	lines := unfenced(content)
	text := paragraphSpan.ReplaceAllStringFunc(strings.Join(lines, "\n"), func(span string) string {
		if !strings.Contains(span, "§") {
			return span
		}
		return strings.Map(func(character rune) rune {
			if character == '\n' {
				return character
			}
			return ' '
		}, span)
	})
	lineOf := func(offset int) int { return strings.Count(text[:offset], "\n") + 1 }
	var problems []string
	own := numberedHeadings(lines)
	target, targetName := own, filepath.Base(path)
	declared, broken := false, false
	if match := declaration.FindStringSubmatchIndex(text); match != nil && !spec {
		name := text[match[2]:match[3]]
		if headings, ok := skills[name]; ok {
			target, targetName, declared = headings, name+"/SKILL.md", true
		} else {
			problems = append(problems, fmt.Sprintf("%s:%d: declares `%s/SKILL.md`, which is not a skill", path, lineOf(match[0]), name))
			broken = true
		}
	}
	for _, run := range sectionRuns(text) {
		skill := attachedSkill(text[:run.start], text[run.end:], skills)
		headings, name := target, targetName
		switch {
		case skill != "":
			headings, name = skills[skill], skill+"/SKILL.md"
		case spec:
			written := strings.Join(strings.Fields(text[run.start:run.end]), " ")
			problems = append(problems, fmt.Sprintf("%s:%d: %s names no skill; write `<skill>'s %s`", path, lineOf(run.start), written, written))
			continue
		case broken:
			continue
		case !declared && len(own) == 0:
			problems = append(problems, fmt.Sprintf("%s:%d: §%d: the file has no numbered headings and no \"§ numbers below are `<skill>/SKILL.md`'s\" line", path, lineOf(run.start), run.numbers[0].number))
			continue
		}
		for _, number := range run.numbers {
			if !headings[number.number] {
				problems = append(problems, fmt.Sprintf("%s:%d: §%d is not a `## %d.` heading in %s", path, lineOf(number.offset), number.number, number.number, name))
			}
		}
	}
	return problems
}

func numberedHeadings(lines []string) map[int]bool {
	headings := map[int]bool{}
	for _, line := range lines {
		if match := numberedHeading.FindStringSubmatch(line); match != nil {
			number, _ := strconv.Atoi(match[1])
			headings[number] = true
		}
	}
	return headings
}

func sectionRuns(text string) []sectionRun {
	refs := sectionRef.FindAllStringSubmatchIndex(text, -1)
	var runs []sectionRun
	for index := 0; index < len(refs); index++ {
		number, _ := strconv.Atoi(text[refs[index][2]:refs[index][3]])
		run := sectionRun{start: refs[index][0], end: refs[index][1], numbers: []sectionNumber{{number, refs[index][0]}}}
		for index+1 < len(refs) {
			between := text[refs[index][1]:refs[index+1][0]]
			link := sectionLink.FindStringSubmatchIndex(between)
			if link == nil || strings.Count(between, "\n") > 1 {
				break
			}
			index++
			next, _ := strconv.Atoi(text[refs[index][2]:refs[index][3]])
			if link[2] >= 0 {
				for skipped := number + 1; skipped < next; skipped++ {
					run.numbers = append(run.numbers, sectionNumber{skipped, refs[index][0]})
				}
			}
			run.numbers = append(run.numbers, sectionNumber{next, refs[index][0]})
			run.end, number = refs[index][1], next
		}
		runs = append(runs, run)
	}
	return runs
}

func skillSections(root string) (map[string]map[int]bool, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	skills := map[string]map[int]bool{}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(root, entry.Name(), "SKILL.md"))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		skills[entry.Name()] = numberedHeadings(unfenced(strings.ReplaceAll(string(raw), "\r\n", "\n")))
	}
	return skills, nil
}
