package plan

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
)

var (
	asOfEntry = regexp.MustCompile(`(?i)^as of \d{4}-\d{2}-\d{2}:`)
	tickEntry = regexp.MustCompile(`^asserted\s+[^:\s][^:]*:\s*\S`)
)

// Change is one line a status write added, replaced or deleted: Before empty for an added line, After for a deleted one.
// A wrapped line is its lines joined by newlines.
type Change struct {
	After  string
	Before string
	Field  string
}

// Write is what a status write changed. ItemBefore and ItemAfter are the item's whole lines, checkbox to last body line,
// so a revert can refuse an item edited since; both are empty for an inbox entry.
type Write struct {
	Changes    []Change
	Item       string
	ItemAfter  string
	ItemBefore string
}

// An entry is a body line at the body's entry column, with the lines indented past it that carry it on.
type entry struct {
	end   int
	start int
	text  string
}

// Block writes or extends the item's blocked: line of names, reason after a semicolon, or with no names a prose line of
// reason alone.
func Block(content []byte, name string, names []string, reason string) ([]byte, Write, error) {
	reason = strings.TrimSpace(reason)
	if strings.ContainsAny(reason+strings.Join(names, ""), "\r\n") {
		return nil, Write{}, errors.New("a blocked: line is one line of names and reason")
	}
	if len(names) == 0 {
		if reason == "" {
			return nil, Write{}, errors.New("give names to block on, or a reason")
		}
		head, _, _ := strings.Cut(reason, ";")
		if edges(reason) != nil || strings.Contains(head, ",") {
			return nil, Write{}, fmt.Errorf("reason %q would read as a list of item names; give them as names", reason)
		}
	}
	for _, blocker := range names {
		if !edgeName.MatchString(blocker) {
			return nil, Write{}, fmt.Errorf("%q is not an item name, <plan>/<item> or <project>/<plan>/<item>", blocker)
		}
	}
	return edit(content, name, func(lines []string, item Item, body []entry) ([]string, []Change, error) {
		if len(names) > 0 {
			for _, found := range body {
				existing, ok := CutFold(found.text, "blocked:")
				if !ok || edges(existing) == nil {
					continue
				}
				head, kept, hasReason := strings.Cut(strings.TrimSpace(existing), ";")
				merged := edgeNames(edges(head))
				for _, blocker := range names {
					if !slices.Contains(merged, blocker) {
						merged = append(merged, blocker)
					}
				}
				kept = strings.TrimSpace(kept)
				switch {
				case reason != "" && hasReason && kept != "":
					kept += "; " + reason
				case reason != "":
					kept = reason
				}
				line := prefixOf(lines[item.Line+found.start]) + blockedLine(merged, kept)
				before := strings.Join(lines[item.Line+found.start:item.Line+found.end], "\n")
				replaced := slices.Replace(slices.Clone(lines), item.Line+found.start, item.Line+found.end, line)
				return replaced, []Change{{After: line, Before: before, Field: "blocked"}}, nil
			}
		}
		line := bulletPrefix(item.Body) + blockedLine(names, reason)
		at := item.Line + len(item.Body)
		for _, found := range body {
			if _, ok := CutFold(found.text, "done when"); ok {
				at = item.Line + found.start
				break
			}
		}
		return slices.Insert(slices.Clone(lines), at, line), []Change{{After: line, Field: "blocked"}}, nil
	})
}

// Inbox is Inboxed with the line it writes: - <date>, <text>.
func Inbox(content []byte, date time.Time, text string) ([]byte, Write, error) {
	text = strings.TrimSpace(text)
	if text == "" || strings.ContainsAny(text, "\r\n") {
		return nil, Write{}, errors.New("an inbox entry is one line of text")
	}
	line := fmt.Sprintf("- %s, %s", date.Format(time.DateOnly), text)
	if _, err := Parse(content); err != nil {
		return nil, Write{}, err
	}
	return Inboxed(content, line), Write{Changes: []Change{{After: line, Field: "inbox"}}}, nil
}

// Progress writes the dated pair, as of <date>: done then next: next, at the end of the item's body, deleting every
// earlier next: line of the item, whose as of lines stay as dated notes.
func Progress(content []byte, name string, date time.Time, done string, next string) ([]byte, Write, error) {
	done, next = strings.TrimSpace(done), strings.TrimSpace(next)
	if done == "" || next == "" || strings.ContainsAny(done+next, "\r\n") {
		return nil, Write{}, errors.New("progress needs one line of what was done and one of what is next")
	}
	return edit(content, name, func(lines []string, item Item, body []entry) ([]string, []Change, error) {
		edited := slices.Clone(lines)
		var changes []Change
		for _, found := range slices.Backward(body) {
			if _, ok := CutFold(found.text, "next:"); !ok {
				continue
			}
			changes = append(changes, Change{Before: strings.Join(lines[item.Line+found.start:item.Line+found.end], "\n"), Field: "next"})
			edited = slices.Delete(edited, item.Line+found.start, item.Line+found.end)
		}
		prefix := bulletPrefix(item.Body)
		dated := fmt.Sprintf("%sas of %s: %s", prefix, date.Format(time.DateOnly), done)
		upcoming := prefix + "next: " + next
		removed := 0
		for _, change := range changes {
			removed += strings.Count(change.Before, "\n") + 1
		}
		at := item.Line + len(item.Body) - removed
		edited = slices.Insert(edited, at, dated, upcoming)
		return edited, append(changes, Change{After: dated, Field: "as of"}, Change{After: upcoming, Field: "next"}), nil
	})
}

// Revert puts an item back as before, refusing one whose lines are no longer after.
func Revert(content []byte, name string, before string, after string) ([]byte, error) {
	reverted, _, err := edit(content, name, func(lines []string, item Item, _ []entry) ([]string, []Change, error) {
		end := item.Line + len(item.Body)
		if strings.Join(lines[item.Line-1:end], "\n") != after {
			return nil, nil, fmt.Errorf("%s changed since its last recorded write; put it back by hand from:\n%s", name, before)
		}
		return slices.Replace(slices.Clone(lines), item.Line-1, end, strings.Split(before, "\n")...), nil, nil
	})
	return reverted, err
}

// Ticked checks the item's box and writes its tick line, asserted in the <commit> commit: <claim>, at the end of its
// body.
func Ticked(content []byte, name string, commit string, claim string) ([]byte, Write, error) {
	claim = strings.TrimSpace(claim)
	switch {
	case claim == "" || strings.ContainsAny(claim, "\r\n"):
		return nil, Write{}, errors.New("a tick claim is one line of what was asserted, at which boundary")
	case !edgeName.MatchString(commit) || strings.Contains(commit, "/"):
		return nil, Write{}, fmt.Errorf("commit %q is not an item name", commit)
	}
	return edit(content, name, func(lines []string, item Item, _ []entry) ([]string, []Change, error) {
		if item.Done {
			return nil, nil, fmt.Errorf("%s is already ticked", name)
		}
		edited := slices.Clone(lines)
		box := lines[item.Line-1]
		marker, title, _ := strings.Cut(box, "[ ]")
		edited[item.Line-1] = marker + "[x]" + title
		line := fmt.Sprintf("%sasserted in the %s commit: %s", bulletPrefix(item.Body), commit, claim)
		edited = slices.Insert(edited, item.Line+len(item.Body), line)
		return edited, []Change{{After: edited[item.Line-1], Before: box, Field: "checkbox"}, {After: line, Field: "tick"}}, nil
	})
}

// Unblock drops names from the item's blocked: lines, deleting a line whose last name goes; with no names it deletes
// every blocked: line of the item.
func Unblock(content []byte, name string, names []string) ([]byte, Write, error) {
	return edit(content, name, func(lines []string, item Item, body []entry) ([]string, []Change, error) {
		edited := slices.Clone(lines)
		var changes []Change
		found := map[string]bool{}
		for _, each := range slices.Backward(body) {
			reason, ok := CutFold(each.text, "blocked:")
			if !ok {
				continue
			}
			start, end := item.Line+each.start, item.Line+each.end
			before := strings.Join(lines[start:end], "\n")
			if len(names) == 0 {
				edited = slices.Delete(edited, start, end)
				changes = append(changes, Change{Before: before, Field: "blocked"})
				continue
			}
			head, kept, _ := strings.Cut(strings.TrimSpace(reason), ";")
			listed := edgeNames(edges(head))
			left := slices.DeleteFunc(slices.Clone(listed), func(blocker string) bool { return slices.Contains(names, blocker) })
			if len(left) == len(listed) {
				continue
			}
			for _, blocker := range listed {
				found[blocker] = found[blocker] || slices.Contains(names, blocker)
			}
			if len(left) == 0 {
				edited = slices.Delete(edited, start, end)
				changes = append(changes, Change{Before: before, Field: "blocked"})
				continue
			}
			line := prefixOf(lines[start]) + blockedLine(left, strings.TrimSpace(kept))
			edited = slices.Replace(edited, start, end, line)
			changes = append(changes, Change{After: line, Before: before, Field: "blocked"})
		}
		for _, blocker := range names {
			if !found[blocker] {
				return nil, nil, fmt.Errorf("%s is not blocked on %s", name, blocker)
			}
		}
		if len(changes) == 0 {
			return nil, nil, fmt.Errorf("%s has no blocked: line", name)
		}
		slices.Reverse(changes)
		return edited, changes, nil
	})
}

// Uninboxed deletes the last line under ## Inbox reading entry, the one Inboxed appended where a same-worded entry
// precedes it, refusing where the section holds none.
func Uninboxed(content []byte, entry string) ([]byte, error) {
	lines := strings.Split(string(content), "\n")
	fenced := Fenced(lines)
	inside, found := false, -1
	for at, line := range lines {
		level, title, ok := Heading(line)
		if !fenced[at] && ok && level <= 2 {
			inside = level == 2 && title == sectionInbox
			continue
		}
		if inside && line == entry {
			found = at
		}
	}
	if found < 0 {
		return nil, fmt.Errorf("## %s holds no line %q", sectionInbox, entry)
	}
	lines = slices.Delete(lines, found, found+1)
	// Inboxed opened the entry with a blank line where the section was empty.
	if found > 0 && found < len(lines) && strings.TrimSpace(lines[found-1]) == "" && strings.TrimSpace(lines[found]) == "" {
		lines = slices.Delete(lines, found, found+1)
	}
	return []byte(strings.Join(lines, "\n")), nil
}

func blockedLine(names []string, reason string) string {
	line := "blocked: " + strings.Join(names, ", ")
	switch {
	case len(names) == 0:
		return "blocked: " + reason
	case reason != "":
		line += "; " + reason
	}
	return line
}

// Entries start at the body's least indented column; lines indented past it before the first entry carry on the title
// and belong to none.
func bodyEntries(body []string) []entry {
	fenced := bodyFences(body)
	least := -1
	for at, line := range body {
		if !fenced[at] && strings.TrimSpace(line) != "" && (least < 0 || column(line) < least) {
			least = column(line)
		}
	}
	var found []entry
	for at := 0; at < len(body); at++ {
		line := body[at]
		if fenced[at] || strings.TrimSpace(line) == "" || column(line) != least {
			continue
		}
		parts := []string{strings.TrimPrefix(strings.TrimSpace(line), "- ")}
		end := at + 1
		for end < len(body) && !fenced[end] && strings.TrimSpace(body[end]) != "" && column(body[end]) > least {
			parts = append(parts, strings.TrimSpace(body[end]))
			end++
		}
		found = append(found, entry{end: end, start: at, text: strings.Join(parts, " ")})
		at = end - 1
	}
	return found
}

// bodyFences marks an item's fenced body lines as Parse reads them; the checkbox's content column is the outer list.
func bodyFences(body []string) []bool {
	fenced := make([]bool, len(body))
	fence := ""
	lists := containers{len("- ")}
	for at, line := range body {
		inside := fence != ""
		base := lists.top()
		if !inside {
			base = lists.enter(line)
		}
		fence = stepFence(fence, line, base)
		fenced[at] = inside || fence != ""
	}
	return fenced
}

func bulletPrefix(body []string) string {
	for _, line := range body {
		if trimmed := strings.TrimLeft(line, " \t"); strings.HasPrefix(trimmed, "- ") && line != trimmed {
			return prefixOf(line)
		}
	}
	return "  - "
}

func edgeNames(found []Edge) []string {
	var names []string
	for _, each := range found {
		names = append(names, each.String())
	}
	return names
}

// edit runs change over the file's lines; an entry's start and end index the item's body, so item.Line plus start
// indexes the file's lines.
func edit(content []byte, name string, change func(lines []string, item Item, body []entry) ([]string, []Change, error)) ([]byte, Write, error) {
	parsed, err := Parse(content)
	if err != nil {
		return nil, Write{}, err
	}
	at := slices.IndexFunc(parsed.Actions, func(action Item) bool { return action.Name == name && name != "" })
	if at < 0 {
		return nil, Write{}, fmt.Errorf("no item named %s", name)
	}
	item := parsed.Actions[at]
	lines := strings.Split(string(content), "\n")
	before := strings.Join(lines[item.Line-1:item.Line+len(item.Body)], "\n")
	edited, changes, err := change(lines, item, bodyEntries(item.Body))
	if err != nil {
		return nil, Write{}, err
	}
	result := []byte(strings.Join(edited, "\n"))
	reparsed, err := Parse(result)
	if err != nil {
		return nil, Write{}, fmt.Errorf("the write would leave the plan unreadable: %w", err)
	}
	at = slices.IndexFunc(reparsed.Actions, func(action Item) bool { return action.Name == name })
	if at < 0 {
		return nil, Write{}, fmt.Errorf("the write would lose item %s", name)
	}
	written := reparsed.Actions[at]
	after := strings.Join(edited[written.Line-1:written.Line+len(written.Body)], "\n")
	return result, Write{Changes: changes, Item: name, ItemAfter: after, ItemBefore: before}, nil
}

func prefixOf(line string) string {
	trimmed := strings.TrimLeft(line, " \t")
	prefix := line[:len(line)-len(trimmed)]
	if strings.HasPrefix(trimmed, "- ") {
		prefix += "- "
	}
	return prefix
}

func statusWarnings(item Item, label string) []Warning {
	var warnings []Warning
	body := bodyEntries(item.Body)
	for at, found := range body {
		number := item.Line + found.start + 1
		if item.Done && (found.text == "asserted" || strings.HasPrefix(found.text, "asserted ") || strings.HasPrefix(found.text, "asserted:")) && !tickEntry.MatchString(found.text) {
			warnings = append(warnings, Warning{Line: number, Text: label + ": tick line does not read asserted <where>: <claim>; ele plan tick writes one"})
		}
		if _, ok := CutFold(found.text, "next:"); ok && (at == 0 || !asOfEntry.MatchString(body[at-1].text)) {
			warnings = append(warnings, Warning{Line: number, Text: label + ": next: follows no as of <date>: line; ele plan progress writes the pair"})
		}
	}
	return warnings
}
