package checkpoint

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"

	"github.com/nicolaspearson/claude-ephant/internal/plan"
	"github.com/nicolaspearson/claude-ephant/internal/spec"
)

type fixKind string

const (
	fixBehaviour fixKind = "behaviour"
	fixKindFile          = "fixes"
	fixWording   fixKind = "wording"
	frontKindKey         = "kind"
	kindPlan             = "plan"
	kindSpec             = "spec"
)

// fixSide is one side of a moved path, empty for the side of an added or deleted file.
type fixSide struct {
	content []byte
	link    bool
}

type itemFields struct {
	After        string
	AfterInvalid string
	Blocked      []string
	Done         bool
	Group        string
	Name         string
}

type planFields struct {
	Groups []string
	Items  []itemFields
	// Malformed holds warning texts without their lines: a line ele reads no field from still differs where it warns.
	Malformed []string
}

type specFields struct {
	Decisions    []string
	Lockstep     []spec.Group
	Malformed    []string
	Plans        []spec.Plan
	Questions    []spec.Question
	Requirements []spec.Requirement
}

func blockedSorted(blocked []string) []string {
	sorted := slices.Clone(blocked)
	slices.Sort(sorted)
	return sorted
}

// frontMatter returns the closed front matter block and its kind where that is plan or spec.
func frontMatter(content []byte) (string, string) {
	lines := strings.Split(string(bytes.TrimPrefix(content, []byte("\xef\xbb\xbf"))), "\n")
	if strings.TrimSpace(lines[0]) != "---" {
		return "", ""
	}
	kind := ""
	for at := 1; at < len(lines); at++ {
		if strings.TrimSpace(lines[at]) == "---" {
			if kind != kindPlan && kind != kindSpec {
				kind = ""
			}
			return strings.Join(lines[:at+1], "\n"), kind
		}
		if key, value, ok := strings.Cut(lines[at], ":"); ok && strings.TrimSpace(key) == frontKindKey {
			kind = strings.TrimSpace(value)
		}
	}
	return "", ""
}

func itemOf(action plan.Item) itemFields {
	fields := itemFields{AfterInvalid: action.AfterInvalid, Blocked: blockedSorted(action.Blocked), Done: action.Done, Group: action.Group, Name: action.Name}
	if !action.After.IsZero() {
		fields.After = action.After.UTC().String()
	}
	return fields
}

// lonePlanItem reads an item's recorded lines as Parse reads them inside a plan.
func lonePlanItem(lines string) (itemFields, bool) {
	parsed, err := plan.Parse([]byte("---\nkind: plan\n---\n\n## Actions\n\n" + lines + "\n"))
	if err != nil || len(parsed.Actions) != 1 {
		return itemFields{}, false
	}
	return itemOf(parsed.Actions[0]), true
}

// writes holds only the status writes recorded since the reviewed freeze; the caller filters them.
func pathFixKind(path string, before fixSide, after fixSide, writes []StatusWrite) fixKind {
	if before.link || after.link || !wordingPath(path) {
		return fixBehaviour
	}
	beforeFront, beforeKind := frontMatter(before.content)
	afterFront, afterKind := frontMatter(after.content)
	switch {
	case beforeKind == "" && afterKind == "":
		return fixWording
	// Raw compare: any front matter edit, and an added, deleted or renamed plan or spec, whose front matter is on one
	// side only.
	case beforeFront != afterFront:
		return fixBehaviour
	case beforeKind == kindSpec:
		return specFixKind(before.content, after.content)
	}
	return planFixKind(path, before.content, after.content, writes)
}

func planFieldsOf(parsed plan.Plan) planFields {
	var fields planFields
	for _, group := range parsed.Groups {
		fields.Groups = append(fields.Groups, group.Name)
	}
	for _, action := range parsed.Actions {
		fields.Items = append(fields.Items, itemOf(action))
	}
	for _, warning := range parsed.Malformed {
		fields.Malformed = append(fields.Malformed, warning.Text)
	}
	slices.Sort(fields.Malformed)
	return fields
}

// planFixKind replays each recorded write onto the before side's fields, so a hand edit beside a recorded one, or one
// to the lines a write then rewrote, still differs.
func planFixKind(path string, before []byte, after []byte, writes []StatusWrite) fixKind {
	beforePlan, beforeErr := plan.Parse(before)
	afterPlan, afterErr := plan.Parse(after)
	if beforeErr != nil || afterErr != nil {
		return fixBehaviour
	}
	expected := planFieldsOf(beforePlan)
	for _, write := range writes {
		if write.Plan != path || write.Item == "" {
			continue
		}
		at := slices.IndexFunc(expected.Items, func(item itemFields) bool { return item.Name == write.Item })
		from, fromOK := lonePlanItem(write.ItemBefore)
		to, toOK := lonePlanItem(write.ItemAfter)
		if at < 0 || !fromOK || !toOK {
			return fixBehaviour
		}
		from.Group, to.Group = expected.Items[at].Group, expected.Items[at].Group
		if !reflect.DeepEqual(expected.Items[at], from) {
			return fixBehaviour
		}
		expected.Items[at] = to
	}
	if !reflect.DeepEqual(expected, planFieldsOf(afterPlan)) {
		return fixBehaviour
	}
	return fixWording
}

func readFixKind(run string) (fixKind, error) {
	content, err := os.ReadFile(filepath.Join(run+copiesSuffix, fixKindFile))
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	return fixKind(strings.TrimSpace(string(content))), err
}

func readSide(staging string, name string) (fixSide, error) {
	if name == devNull {
		return fixSide{}, nil
	}
	file := filepath.Join(staging, name)
	if _, err := os.Readlink(file); err == nil {
		return fixSide{link: true}, nil
	}
	content, err := os.ReadFile(file)
	return fixSide{content: content}, err
}

func specFieldsOf(parsed spec.Spec) specFields {
	var fields specFields
	for _, decision := range parsed.Decisions {
		fields.Decisions = append(fields.Decisions, decision.ID)
	}
	for _, group := range parsed.Lockstep {
		fields.Lockstep = append(fields.Lockstep, spec.Group{Members: group.Members, Name: group.Name})
	}
	for _, problem := range parsed.Malformed {
		fields.Malformed = append(fields.Malformed, problem.Text)
	}
	slices.Sort(fields.Malformed)
	for _, listed := range parsed.Plans {
		fields.Plans = append(fields.Plans, spec.Plan{Deny: listed.Deny, DenyNone: listed.DenyNone, Name: listed.Name, Project: listed.Project})
	}
	for _, question := range parsed.Questions {
		fields.Questions = append(fields.Questions, spec.Question{Blocks: question.Blocks, BlocksNone: question.BlocksNone, ID: question.ID})
	}
	for _, requirement := range parsed.Requirements {
		fields.Requirements = append(fields.Requirements, spec.Requirement{ID: requirement.ID, Plans: requirement.Plans})
	}
	return fields
}

func specFixKind(before []byte, after []byte) fixKind {
	beforeSpec, beforeErr := spec.Parse(before)
	afterSpec, afterErr := spec.Parse(after)
	if beforeErr != nil || afterErr != nil || !reflect.DeepEqual(specFieldsOf(beforeSpec), specFieldsOf(afterSpec)) {
		return fixBehaviour
	}
	return fixWording
}

func wordingPath(path string) bool {
	if path == "README.md" || path == "CONTRIBUTING.md" {
		return true
	}
	return strings.HasSuffix(path, ".md") && (strings.HasPrefix(path, "docs/") || strings.HasPrefix(path, ".documentation/"))
}
