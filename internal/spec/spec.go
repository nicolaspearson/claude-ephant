// Package spec reads a kind: spec file, the level above a plan: what a programme must deliver across repositories and which plan delivers each part.
package spec

import (
	"bytes"
	"cmp"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/nicolaspearson/claude-ephant/internal/plan"
)

const (
	sectionDecisions    = "Decisions"
	sectionLockstep     = "Lockstep"
	sectionPlans        = "Plans"
	sectionQuestions    = "Open questions"
	sectionRequirements = "Requirements"
)

var (
	ErrInvalid = errors.New("invalid spec")

	groupLine  = regexp.MustCompile(`^- ([a-z0-9]+(?:-[a-z0-9]+)*): (.+)$`)
	identified = regexp.MustCompile(`^- ([RDQ][0-9]+): (.*)$`)
	// The id letter each section's items take.
	letters    = map[string]string{sectionDecisions: "D", sectionQuestions: "Q", sectionRequirements: "R"}
	memberName = regexp.MustCompile(`^([A-Za-z0-9._-]+)/([a-z0-9]+(?:-[a-z0-9]+)*)/([a-z0-9]+(?:-[a-z0-9]+)*)$`)
	planLine   = regexp.MustCompile(`^- ([A-Za-z0-9._-]+)/([a-z0-9]+(?:-[a-z0-9]+)*)(?:: .*)?$`)
	planRef    = regexp.MustCompile(`^[A-Za-z0-9._-]+/[a-z0-9]+(?:-[a-z0-9]+)*$`)
	sections   = []string{sectionDecisions, sectionLockstep, sectionPlans, sectionQuestions, sectionRequirements}
)

type Decision struct {
	ID   string
	Line int
	Text string
}

type Group struct {
	Line    int
	Members []plan.Edge
	Name    string
}

type Plan struct {
	Deny     []string
	DenyNone bool
	Line     int
	Name     string
	Project  string
}

// PlanState is a listed plan as started, or as closed: Delivered, from the stored record, holds its named items and
// programme: in Parsed and leaves Checkout and Path empty. A non-empty Reason says why it is not usable, and the rest is
// then empty.
type PlanState struct {
	Blockers  []string
	Checkout  string
	Delivered bool
	Parsed    plan.Plan
	Path      string
	Reason    string
}

type Problem struct {
	Line int
	Text string
}

// Question has Stated set once a blocks: line names ids or none.
type Question struct {
	Blocks     []string
	BlocksNone bool
	ID         string
	Line       int
	Stated     bool
	Text       string
}

type Requirement struct {
	DoneWhen bool
	ID       string
	Line     int
	Plans    []string
	Text     string
}

type Spec struct {
	Created      string
	Decisions    []Decision
	Lockstep     []Group
	Malformed    []Problem
	Plans        []Plan
	Questions    []Question
	Requirements []Requirement
	Title        string
}

type bodyLine struct {
	fenced bool
	number int
	text   string
}

// A top-level - line under a section, with the indented lines after it.
type entry struct {
	body    []bodyLine
	head    string
	line    int
	section string
}

func Parse(content []byte) (Spec, error) {
	invalid := func(format string, arguments ...any) (Spec, error) {
		return Spec{}, fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, arguments...))
	}
	lines := strings.Split(strings.TrimSuffix(string(bytes.TrimPrefix(content, []byte("\xef\xbb\xbf"))), "\n"), "\n")
	for at := range lines {
		lines[at] = strings.TrimSuffix(lines[at], "\r")
	}
	if strings.TrimSpace(lines[0]) != "---" {
		return invalid("first line is not ---")
	}
	var spec Spec
	kind := ""
	fields := map[string]*string{"created": &spec.Created, "kind": &kind}
	seen := map[string]bool{}
	closing := 0
	for at := 1; at < len(lines); at++ {
		line := lines[at]
		if strings.TrimSpace(line) == "---" {
			closing = at
			break
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			return invalid("front matter line %q is not key: value", line)
		}
		key = strings.TrimSpace(key)
		field, known := fields[key]
		if !known {
			spec.Malformed = append(spec.Malformed, Problem{Line: at + 1, Text: fmt.Sprintf("unknown front matter key %q; ignored", key)})
			continue
		}
		if seen[key] {
			return invalid("front matter key %q appears twice", key)
		}
		seen[key] = true
		*field = strings.TrimSpace(value)
	}
	switch {
	case closing == 0:
		return invalid("front matter never closes")
	case kind != "spec":
		return invalid("kind %q is not spec", kind)
	}

	body := lines[closing+1:]
	fenced := plan.Fenced(body)
	section, requirements := "", false
	var entries []entry
	var open *entry
	malformed := func(line int, format string, arguments ...any) {
		spec.Malformed = append(spec.Malformed, Problem{Line: line, Text: fmt.Sprintf(format, arguments...)})
	}
	for at, line := range body {
		number := closing + at + 2
		if open != nil && (strings.TrimSpace(line) == "" || fenced[at] || line != strings.TrimLeft(line, " \t")) {
			open.body = append(open.body, bodyLine{fenced: fenced[at], number: number, text: line})
			continue
		}
		open = nil
		if fenced[at] {
			continue
		}
		if level, title, ok := plan.Heading(line); ok {
			switch level {
			case 1:
				section = ""
				spec.Title = cmp.Or(spec.Title, title)
			case 2:
				section = title
				requirements = requirements || section == sectionRequirements
			}
			continue
		}
		// A list item in any other spelling would drop out of the spec unseen, and the gate would pass without it.
		switch indented := strings.TrimLeft(line, " \t"); {
		case strings.HasPrefix(line, "- "):
			entries = append(entries, entry{head: line, line: number, section: section})
			open = &entries[len(entries)-1]
		case !slices.Contains(sections, section):
		case plan.OtherList.MatchString(indented), line != indented && strings.HasPrefix(indented, "- "):
			malformed(number, "item is not a top-level - line, so ele does not read it")
		}
	}
	if !requirements {
		return invalid("no ## %s section", sectionRequirements)
	}

	ids := map[string]int{}
	for _, item := range entries {
		switch item.section {
		case sectionDecisions, sectionQuestions, sectionRequirements:
			match := identified.FindStringSubmatch(item.head)
			if match == nil {
				malformed(item.line, "item has no id; lead it with R<n>:, D<n>: or Q<n>:")
				continue
			}
			id, text := match[1], strings.TrimSpace(match[2])
			if id[:1] != letters[item.section] {
				malformed(item.line, "id %s does not belong under ## %s", id, item.section)
				continue
			}
			if first, ok := ids[id]; ok {
				malformed(item.line, "id %s is on lines %d and %d", id, first, item.line)
			} else {
				ids[id] = item.line
			}
			switch item.section {
			case sectionDecisions:
				spec.Decisions = append(spec.Decisions, Decision{ID: id, Line: item.line, Text: text})
			case sectionQuestions:
				question := Question{ID: id, Line: item.line, Text: text}
				item.keys(func(_ int, key string) {
					value, ok := plan.CutFold(key, "blocks:")
					if !ok {
						return
					}
					if names := list(value); len(names) == 1 && strings.EqualFold(names[0], "none") {
						question.BlocksNone, question.Stated = true, true
					} else if len(names) > 0 {
						question.Blocks, question.Stated = append(question.Blocks, names...), true
					}
				})
				spec.Questions = append(spec.Questions, question)
			case sectionRequirements:
				requirement := Requirement{ID: id, Line: item.line, Text: text}
				item.keys(func(number int, key string) {
					requirement.DoneWhen = requirement.DoneWhen || strings.HasPrefix(strings.ToLower(key), "done when")
					value, ok := plan.CutFold(key, "plans:")
					if !ok {
						return
					}
					for _, name := range list(value) {
						if !planRef.MatchString(name) {
							malformed(number, "%q is not <project>/<plan>", name)
							continue
						}
						requirement.Plans = append(requirement.Plans, name)
					}
				})
				spec.Requirements = append(spec.Requirements, requirement)
			}
		case sectionLockstep:
			head, _ := item.wrapped(-1, item.head)
			match := groupLine.FindStringSubmatch(head)
			if match == nil {
				malformed(item.line, "lockstep line %q is not <group>: <project>/<plan>/<item>, …", strings.TrimPrefix(head, "- "))
				continue
			}
			group := Group{Line: item.line, Name: match[1]}
			for _, name := range list(match[2]) {
				parts := memberName.FindStringSubmatch(name)
				if parts == nil {
					malformed(item.line, "lockstep member %q is not <project>/<plan>/<item>", name)
					continue
				}
				group.Members = append(group.Members, plan.Edge{Name: parts[3], Plan: parts[2], Project: parts[1]})
			}
			spec.Lockstep = append(spec.Lockstep, group)
		case sectionPlans:
			match := planLine.FindStringSubmatch(item.head)
			if match == nil {
				name, _, _ := strings.Cut(strings.TrimPrefix(item.head, "- "), ": ")
				malformed(item.line, "%q is not <project>/<plan>", name)
				continue
			}
			listed := Plan{Line: item.line, Name: match[2], Project: match[1]}
			item.keys(func(_ int, key string) {
				value, ok := plan.CutFold(key, "deny:")
				if !ok {
					return
				}
				// Text after a ; is a reason, and a glob written as code is the glob: kept, neither would ever match a command.
				value, _, _ = strings.Cut(value, ";")
				value = strings.TrimSpace(value)
				if len(value) > 1 && strings.HasPrefix(value, "`") && strings.HasSuffix(value, "`") {
					value = strings.TrimSpace(value[1 : len(value)-1])
				}
				switch {
				case strings.EqualFold(value, "none"):
					listed.DenyNone = true
				case value != "":
					listed.Deny = append(listed.Deny, value)
				}
			})
			spec.Plans = append(spec.Plans, listed)
		}
	}
	return spec, nil
}

// ReadyToPlan lists what stops plans being written from the spec; it reads the spec alone.
func (s Spec) ReadyToPlan() []Problem {
	problems := slices.Clone(s.Malformed)
	add := func(line int, format string, arguments ...any) {
		problems = append(problems, Problem{Line: line, Text: fmt.Sprintf(format, arguments...)})
	}
	ids := map[string]bool{}
	for _, decision := range s.Decisions {
		ids[decision.ID] = true
	}
	for _, question := range s.Questions {
		ids[question.ID] = true
	}
	if len(s.Requirements) == 0 {
		add(0, "no requirement under ## %s", sectionRequirements)
	}
	for _, requirement := range s.Requirements {
		ids[requirement.ID] = true
		if !requirement.DoneWhen {
			add(requirement.Line, "%s: no done when line", requirement.ID)
		}
		if len(requirement.Plans) == 0 {
			add(requirement.Line, "%s: assigned to no plan; add a plans: line naming one under ## Plans", requirement.ID)
		}
		for _, name := range requirement.Plans {
			if !slices.ContainsFunc(s.Plans, func(listed Plan) bool { return listed.Ref() == name }) {
				add(requirement.Line, "%s: plan %s is not under ## Plans", requirement.ID, name)
			}
		}
	}
	for _, question := range s.Questions {
		if !question.Stated {
			add(question.Line, "%s: no blocks: line; name the ids its answer could change, or none", question.ID)
		}
		for _, blocked := range question.Blocks {
			if ids[blocked] {
				add(question.Line, "%s: open and blocks %s", question.ID, blocked)
			} else {
				add(question.Line, "%s: blocks %s, which is no id in this spec", question.ID, blocked)
			}
		}
	}
	slices.SortStableFunc(problems, func(a Problem, b Problem) int { return cmp.Compare(a.Line, b.Line) })
	return problems
}

// ReadyToRun lists what stops a run of a spec that is ready to plan. self is the spec as a plan's programme: names it,
// states holds each listed plan by its Ref, and strays are the refs of plans naming this spec that it does not list.
func (s Spec) ReadyToRun(self string, states map[string]PlanState, strays []string) []Problem {
	var problems []Problem
	add := func(line int, format string, arguments ...any) {
		problems = append(problems, Problem{Line: line, Text: fmt.Sprintf(format, arguments...)})
	}
	lines := map[string]int{}
	for _, listed := range s.Plans {
		lines[listed.Ref()] = listed.Line
	}
	denied, undenied := map[string]bool{}, map[string]bool{}
	for _, listed := range s.Plans {
		denied[listed.Project] = denied[listed.Project] || listed.DenyNone || len(listed.Deny) > 0
	}
	// An open item, as <project>/<plan>/<item>, against the items it waits on.
	waits := map[string][]string{}
	var order []string
	for _, listed := range s.Plans {
		ref := listed.Ref()
		state := states[ref]
		if state.Reason != "" {
			add(listed.Line, "%s: %s", ref, state.Reason)
		} else {
			switch state.Parsed.Programme {
			case self:
			case "":
				add(listed.Line, "%s: has no programme: line; it must read programme: %s", ref, self)
			default:
				add(listed.Line, "%s: programme: is %s, not %s", ref, state.Parsed.Programme, self)
			}
			if actions := state.Parsed.Actions; len(actions) > 0 && slices.ContainsFunc(actions[:len(actions)-1], func(action plan.Item) bool { return !action.Done && action.Group == "" }) {
				add(listed.Line, "%s: has an open item under no ### group; put its items under ### groups, any staging and production walk in a group of its own after the group it walks", ref)
			}
		}
		if !denied[listed.Project] && !undenied[listed.Project] {
			undenied[listed.Project] = true
			add(listed.Line, "%s: neither deny: lines nor deny: none", listed.Project)
		}
		for _, blocker := range state.Blockers {
			add(listed.Line, "%s: %s", ref, blocker)
		}
		for _, action := range state.Parsed.Actions {
			if action.Done || action.Name == "" {
				continue
			}
			node := ref + "/" + action.Name
			order = append(order, node)
			for _, edge := range action.Edges {
				edge.Plan = cmp.Or(edge.Plan, listed.Name)
				edge.Project = cmp.Or(edge.Project, listed.Project)
				waits[node] = append(waits[node], edge.String())
			}
		}
	}
	for _, group := range s.Lockstep {
		for _, member := range group.Members {
			ref := member.Project + "/" + member.Plan
			state, started := states[ref]
			_, listed := lines[ref]
			switch {
			case !listed:
				add(group.Line, "lockstep %s: %s does not exist", group.Name, member)
			case !started || state.Reason != "":
				// Already named as a plan that cannot be read.
			case !slices.ContainsFunc(state.Parsed.Actions, func(item plan.Item) bool { return item.Name == member.Name }):
				add(group.Line, "lockstep %s: %s does not exist", group.Name, member)
			}
		}
	}
	reported := map[string]bool{}
	for _, node := range order {
		if reported[node] {
			continue
		}
		loop := plan.Cycle(waits, node)
		if loop == nil {
			continue
		}
		for _, name := range loop {
			reported[name] = true
		}
		add(lines[node[:strings.LastIndex(node, "/")]], "blocked in a cycle: %s", strings.Join(loop, " → "))
	}
	for _, stray := range strays {
		add(0, "%s: its programme: names this spec, which does not list it", stray)
	}
	return problems
}

func (p Plan) Ref() string {
	return p.Project + "/" + p.Name
}

// keys gives each body line outside a fence, trimmed and without its list marker, a wrapped list joined into one.
func (e entry) keys(read func(number int, key string)) {
	for at := 0; at < len(e.body); at++ {
		if e.body[at].fenced {
			continue
		}
		number := e.body[at].number
		key := strings.TrimPrefix(strings.TrimSpace(e.body[at].text), "- ")
		key, at = e.wrapped(at, key)
		read(number, key)
	}
}

// The comma-separated names of a value; text after a ; is a reason and dropped.
func list(value string) []string {
	head, _, _ := strings.Cut(value, ";")
	var names []string
	for name := range strings.SplitSeq(head, ",") {
		if name = strings.TrimSpace(name); name != "" {
			names = append(names, name)
		}
	}
	return names
}

// A formatter wraps a long list after a comma: wrapped joins the body lines after at that carry it on, and returns the last one's index.
func (e entry) wrapped(at int, text string) (string, int) {
	for strings.HasSuffix(strings.TrimSpace(text), ",") && !strings.Contains(text, ";") && at+1 < len(e.body) && !e.body[at+1].fenced && plan.Continues(e.body[at+1].text) {
		at++
		text = strings.TrimSpace(text) + " " + strings.TrimSpace(e.body[at].text)
	}
	return text, at
}
