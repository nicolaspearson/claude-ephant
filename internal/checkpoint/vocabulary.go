package checkpoint

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strings"
)

const (
	gateSource    = "gate"
	otherCategory = "other"
)

type categoryEntry struct {
	description string
	name        string
	planLine    bool
}

// A name never changes: stats compare across owners and time.
var categoryList = []categoryEntry{
	{name: "absent-value", description: "a null, zero, empty or missing value the code does not handle"},
	{name: "agent-prose", description: "a skill, agent file or brief against the rules for prose an agent reads"},
	{name: "build-failure", description: "the build or a type check fails"},
	{name: "comment-density", description: "added comments denser than the file's yardstick or peers"},
	{name: "completeness-claim", description: "\"all\", \"only\", \"none\" or \"every\" asserted without the count or search behind it"},
	{name: "contradiction", description: "two texts of the change, or a text and another, say opposite things"},
	{name: "coupled-test", description: "a test tied to what it does not test: markup nesting, copy, call order"},
	{name: "data-clump", description: "the same few fields or parameters travelling together"},
	{name: "dead-code", description: "code nothing reaches or reads"},
	{name: "design", description: "a design choice open to question, not a defect"},
	{name: "divergent-change", description: "one file taking two responsibilities that change for different reasons"},
	{name: "document-pointer", description: "a comment or doc naming another file, plan, ticket or document as its reason"},
	{name: "documented-minimum", description: "a tap target, contrast ratio, timeout or other value below its documented minimum"},
	{name: "duplicated-constant", description: "a number or string meaning one thing, written in two places"},
	{name: "duplicated-logic", description: "the same shape in two hunks or files"},
	{name: "error-logging", description: "error sentinels, wrapping, log level or message against the conventions"},
	{name: "error-path", description: "an error swallowed, logged and continued past, or wrapped so its cause is lost"},
	{name: "feature-envy", description: "a method working more on another type's fields than its own"},
	{name: "flaky-test", description: "a test or check that passes and fails on the same code"},
	{name: "formatting", description: "formatter output, wrapping or line length"},
	{name: "layering", description: "a type or call placed in the wrong layer"},
	{name: "lint", description: "a linter's finding"},
	{name: "logic", description: "a wrong condition, inverted branch, off-by-one or wrong output"},
	{name: "message-chain", description: "a caller walking a chain of calls or fields"},
	{name: "middle-man", description: "a function or type that only passes calls on"},
	{name: "missing-doc", description: "a behaviour, option or command no doc, help or spec names"},
	{name: "missing-requirement", description: "a requirement not done, or done in part"},
	{name: "misplaced-comment", description: "a comment or enumeration left where it no longer applies"},
	{name: "mock-drift", description: "a mock returning, raising or writing what the real boundary does not"},
	{name: "mysterious-name", description: "a name that does not say what its thing does"},
	{name: "naming", description: "a name against the conventions: an abbreviation, a forbidden form"},
	{name: "not-as-asked", description: "a requirement done, but not as asked: another name, place or behaviour"},
	{name: "not-reused", description: "new code doing what an existing helper, type or config already does"},
	{name: "ordering", description: "fields, methods, keys, entries or tests out of the conventions' order"},
	{name: otherCategory, description: "none of the above"},
	{name: "overclaim", description: "a claim stronger than its evidence: unverified, unobserved or overstated"},
	{name: "performance", description: "work slower or larger than it needs to be"},
	{name: "plan-item", description: "a plan item's text: a done-when nothing can observe, a stale premise, an item that cannot be built"},
	{name: "plan-warning", description: "a warning ele plan check prints"},
	{name: "primitive-obsession", description: "a string or number standing in for a domain concept"},
	{name: "progress-line", description: "a plan item's dated progress or next line", planLine: true},
	{name: "race", description: "state read before the effect that sets it, or two writers unordered"},
	{name: "refused-bequest", description: "a type that embeds or implements another and ignores most of it"},
	{name: "repeated-switch", description: "the same switch or if-cascade on one value in more than one place"},
	{name: "resource-leak", description: "a handle, connection, goroutine or subscription opened and not closed"},
	{name: "restating-comment", description: "a comment saying what the code below it says"},
	{name: "security", description: "untrusted input reaching a query, shell, path or redirect; a secret exposed; a vulnerable dependency"},
	{name: "shotgun-surgery", description: "one piece of knowledge spread so one change touches many files"},
	{name: "speculative-generality", description: "a parameter, option or abstraction nothing uses yet"},
	{name: "stale-claim", description: "a comment, doc, message or plan text true once, the code since moved"},
	{name: "state-combination", description: "a combination of flags or states the change does not handle"},
	{name: "test-changed-to-pass", description: "an expected value rewritten to what the code now does"},
	{name: "test-convention", description: "a test against the conventions: a forbidden matcher, a missing fixture"},
	{name: "test-failure", description: "a test that fails on the change"},
	{name: "tick-line", description: "a plan item's tick line", planLine: true},
	{name: "tooling", description: "a file in a language the repository does not use, or a tool placed where its users cannot reach it"},
	{name: "unasked-change", description: "a change no requirement calls for"},
	{name: "undated-claim", description: "a figure or a fact about other code with no date"},
	{name: "unneeded-comment", description: "a comment its peers lack and that records no constraint, or one a reader learns nothing from"},
	{name: "unread-wire-field", description: "a field a transport carries that nothing reads"},
	{name: "untested", description: "a branch, state or case no test covers; a mutation no test caught"},
	{name: "vacuous-test", description: "a test that stays green when the code it covers breaks"},
	{name: "visual", description: "rendered layout, spacing or appearance"},
	{name: "wording", description: "unclear, ambiguous or ungrammatical text that misleads no one about a fact"},
	{name: "wrong-claim", description: "a comment, doc, message or plan text false about the code now"},
	{name: "wrong-figure", description: "a count, rate or size that does not recompute"},
}

var categoryAliases = map[string]string{
	"absence-claim":          "completeness-claim",
	"accessibility":          "documented-minimum",
	"ambiguous-reference":    "wording",
	"behaviour-change":       "unasked-change",
	"brittle-test":           "coupled-test",
	"bug":                    "logic",
	"claim":                  "overclaim",
	"comment-placement":      "misplaced-comment",
	"completeness":           "completeness-claim",
	"consistency":            "contradiction",
	"correctness":            "logic",
	"coverage":               "untested",
	"coverage-gap":           "untested",
	"data-loss":              "logic",
	"dead-link":              "stale-claim",
	"design-gap":             "design",
	"design-question":        "design",
	"doc-gap":                "missing-doc",
	"done-blocker":           "plan-warning",
	"done-when":              "plan-item",
	"duplicated-claim":       "duplicated-logic",
	"duplicated-fact":        "duplicated-logic",
	"duplicated-invariant":   "duplicated-constant",
	"duplication":            "duplicated-logic",
	"edge-case":              "logic",
	"equivalent-mutant":      otherCategory,
	"error-handling":         "error-path",
	"error-message":          "error-logging",
	"fail-open":              "error-path",
	"format":                 "formatting",
	"incomplete-claim":       "overclaim",
	"incomplete-comment":     "missing-doc",
	"incomplete-doc":         "missing-doc",
	"incomplete-list":        "completeness-claim",
	"inconsistency":          "contradiction",
	"inconsistent-term":      "wording",
	"layout":                 "visual",
	"line-length":            "formatting",
	"line-width":             "formatting",
	"line-wrap":              "formatting",
	"log-level":              "error-logging",
	"logic-error":            "logic",
	"misleading-name":        "mysterious-name",
	"missed-case":            "logic",
	"missing-case":           "untested",
	"missing-comment":        "missing-doc",
	"missing-test":           "untested",
	"order":                  "ordering",
	"plan-blocker":           "plan-warning",
	"plan-check":             "plan-warning",
	"plan-claim":             "plan-item",
	"plan-format":            "plan-item",
	"plan-item-unbuildable":  "plan-item",
	"plan-line":              "progress-line",
	"plan-wording":           "plan-item",
	"pre-existing-lint":      "lint",
	"redundant-check":        "dead-code",
	"redundant-comment":      "restating-comment",
	"redundant-guard":        "dead-code",
	"regression":             "logic",
	"restated-comment":       "restating-comment",
	"restatement":            "restating-comment",
	"scope":                  "unasked-change",
	"spec-deviation":         "not-as-asked",
	"spec-drift":             "not-as-asked",
	"spec-gap":               "missing-requirement",
	"spec-mismatch":          "not-as-asked",
	"spec-partial":           "missing-requirement",
	"stale-blocker":          "plan-warning",
	"stale-plan":             "plan-item",
	"stale-plan-line":        "progress-line",
	"stale-premise":          "plan-item",
	"stale-test":             "test-failure",
	"surviving-mutation":     "untested",
	"test-cannot-fail":       "vacuous-test",
	"test-coverage":          "untested",
	"test-expectation":       "test-failure",
	"test-gap":               "untested",
	"test-name":              "naming",
	"tick-claim":             "tick-line",
	"type-error":             "build-failure",
	"typecheck":              "build-failure",
	"unasked":                "unasked-change",
	"unchecked-absence":      "completeness-claim",
	"undefined-term":         "wording",
	"unmeetable-done-when":   "plan-item",
	"unmet-requirement":      "missing-requirement",
	"unobservable-done-when": "plan-item",
	"unreachable-done-when":  "plan-item",
	"untested-requirement":   "untested",
	"vacuous-assertion":      "vacuous-test",
	"verbose-comment":        "unneeded-comment",
	"vulnerable-dependency":  "security",
	"weak-assertion":         "vacuous-test",
	"weak-test":              "vacuous-test",
	"wordy-comment":          "unneeded-comment",
	"wrap":                   "formatting",
	"wrapping":               "formatting",
	"wrong-count":            "wrong-figure",
	"wrong-output":           "logic",
	"wrong-premise":          "plan-item",
}

// Ordered: an earlier rule wins, so "nil-pointer" is an absent value before it is a document pointer.
var categoryWords = []struct {
	category string
	words    []string
}{
	{"tick-line", []string{"tick"}},
	{"flaky-test", []string{"flaky", "flake", "nondeterministic", "timeout"}},
	{"absent-value", []string{"nil", "null", "undefined", "zero-value"}},
	{"race", []string{"race", "racy", "concurrency", "deadlock"}},
	{"security", []string{"security", "injection", "secret", "xss", "traversal", "vulnerable"}},
	{"resource-leak", []string{"leak", "leaked", "unclosed"}},
	{"untested", []string{"untested", "uncovered", "coverage", "mutation", "mutant"}},
	{"vacuous-test", []string{"vacuous", "tautological"}},
	{"undated-claim", []string{"undated"}},
	{"document-pointer", []string{"pointer"}},
	{"completeness-claim", []string{"completeness", "absence", "exhaustive"}},
	{"overclaim", []string{"overclaim", "overclaiming", "overstated", "overstates", "unverified", "unsupported", "unbacked", "unproven", "unsourced", "unchecked", "unobserved", "unverifiable", "overbroad", "unobservable", "evidence"}},
	{"wrong-figure", []string{"figure", "count", "percentage", "rate"}},
	{"stale-claim", []string{"stale", "outdated", "obsolete"}},
	{"wrong-claim", []string{"wrong", "false", "inaccurate", "incorrect", "misleading", "untrue", "misattribution", "misquote"}},
	{"restating-comment", []string{"restating", "restated", "restates", "redundant"}},
	{"contradiction", []string{"contradiction", "contradicts", "contradictory", "inconsistent"}},
	{"ordering", []string{"ordering", "order", "unsorted", "alphabetical", "alphabetise", "alphabetize"}},
	{"formatting", []string{"format", "formatting", "wrap", "wrapping", "whitespace", "indent", "indentation", "gofmt", "prettier"}},
	{"lint", []string{"lint", "vet", "staticcheck", "golangci", "shadow", "markdownlint", "biome"}},
	{"build-failure", []string{"build", "compile", "typecheck", "tsc"}},
	{"duplicated-logic", []string{"duplicated", "duplicate", "duplication", "copy-paste"}},
	{"dead-code", []string{"dead", "unused", "unreachable"}},
	{"error-path", []string{"error", "errors", "swallowed"}},
	{"missing-requirement", []string{"requirement", "requirements"}},
	{"unasked-change", []string{"unasked", "scope", "creep"}},
	{"plan-item", []string{"plan", "blocker", "done-when", "premise"}},
	{"performance", []string{"performance", "slow", "quadratic", "allocation"}},
	{"visual", []string{"visual", "spacing", "alignment", "overflow", "clipping"}},
	{"design", []string{"design"}},
	{"logic", []string{"logic", "bug", "correctness", "off-by-one", "regression", "edge"}},
	{"naming", []string{"naming", "name", "names", "abbreviation"}},
	{"wording", []string{"wording", "unclear", "ambiguous", "ambiguity", "grammar", "typo", "tense", "voice", "terminology", "wordy", "verbose", "readability", "prose", "phrasing", "jargon", "vague"}},
}

// GateProblems needs the root to read the manifest, so it runs beside Problems. The kinds, by finding index, are those
// of the gate checks the manifest names.
func GateProblems(ctx context.Context, root string, record map[string]any) ([]string, map[int]string, error) {
	if record == nil || recordVersionOf(record) < vocabularyVersion || recordVersionOf(record) > recordVersion {
		return nil, nil, nil
	}
	findings, _ := record["findings"].([]any)
	stored := map[string][]Check{}
	unread := map[string]string{}
	kinds := map[int]string{}
	var problems []string
	for index, entry := range findings {
		finding, _ := entry.(map[string]any)
		check, _ := finding["check"].(string)
		if finding["stage"] != "gate" || check == "" || isPlanCheck(check) {
			continue
		}
		repository := root
		if named, present := finding["repository"]; present {
			// Problems refuses one that is not an absolute path.
			if repository, _ = named.(string); !filepath.IsAbs(repository) {
				continue
			}
		}
		_, seen := stored[repository]
		if _, refused := unread[repository]; !seen && !refused {
			checks, reason, err := storedChecks(ctx, repository)
			if err != nil {
				return nil, nil, err
			}
			stored[repository], unread[repository] = checks, reason
		}
		name := fmt.Sprintf("findings[%d].check %s", index, toJSON(check))
		matchedIndex := slices.IndexFunc(stored[repository], func(manifestCheck Check) bool { return manifestCheck.Name == check })
		switch reason := unread[repository]; {
		case reason != "":
			problems = append(problems, name+": "+reason)
		case matchedIndex < 0:
			names := make([]string, 0, len(stored[repository])+1)
			for _, manifestCheck := range stored[repository] {
				names = append(names, manifestCheck.Name)
			}
			problems = append(problems, fmt.Sprintf("%s is not a check the CI manifest of %s stores, nor %s; name one of %s", name, repository, planCheckName, strings.Join(append(names, planCheckName), ", ")))
		default:
			kinds[index] = stored[repository][matchedIndex].Kind
		}
	}
	return problems, kinds, nil
}

func MapCategory(category string) string {
	if listed(category) {
		return category
	}
	if mapped, ok := categoryAliases[category]; ok {
		return mapped
	}
	bounded := "-" + category + "-"
	for _, rule := range categoryWords {
		if slices.ContainsFunc(rule.words, func(word string) bool { return strings.Contains(bounded, "-"+word+"-") }) {
			return rule.category
		}
	}
	return otherCategory
}

// WithKinds returns the record with each finding's sent kind dropped and the manifest's written in its place, the
// record given left unchanged: a kind the session sends is its own word for the check.
func WithKinds(record map[string]any, kinds map[int]string) map[string]any {
	findings, ok := record["findings"].([]any)
	if !ok {
		return record
	}
	stamped := maps.Clone(record)
	copied := make([]any, len(findings))
	for index, entry := range findings {
		finding, ok := entry.(map[string]any)
		if !ok {
			copied[index] = entry
			continue
		}
		finding = maps.Clone(finding)
		delete(finding, "kind")
		if kind, ok := kinds[index]; ok {
			finding["kind"] = kind
		}
		copied[index] = finding
	}
	stamped["findings"] = copied
	return stamped
}

func categoryNames(planLineOnly bool) []string {
	var names []string
	for _, entry := range categoryList {
		if entry.planLine || !planLineOnly {
			names = append(names, entry.name)
		}
	}
	return names
}

func isPlanCheck(check string) bool {
	return check == planCheckName || strings.HasPrefix(check, planCheckName+" ")
}

func listed(category string) bool {
	return slices.ContainsFunc(categoryList, func(entry categoryEntry) bool { return entry.name == category })
}

func listProblem() string {
	lines := make([]string, 0, len(categoryList)+1)
	lines = append(lines, "the categories:")
	for _, entry := range categoryList {
		line := "    " + entry.name + ": " + entry.description
		if entry.planLine {
			line += "; takes plan_line"
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func planLineCategory(category string) bool {
	return slices.ContainsFunc(categoryList, func(entry categoryEntry) bool { return entry.name == category && entry.planLine })
}

func recordVersionOf(record map[string]any) int {
	version, _ := number(record["version"])
	return int(version)
}

// The reason, where not empty, is the finding's to fix; the error is ele's.
func storedChecks(ctx context.Context, repository string) ([]Check, string, error) {
	if _, err := Root(ctx, repository); err != nil {
		return nil, repository + " is not inside a git repository", nil
	}
	manifest, err := readManifest(ctx, repository)
	var syntaxError *json.SyntaxError
	var typeError *json.UnmarshalTypeError
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, "no CI manifest is stored for " + repository + "; ele checkpoint ci stores one", nil
	case errors.As(err, &syntaxError) || errors.As(err, &typeError):
		return nil, err.Error() + "; ele checkpoint ci --store replaces it", nil
	case err != nil:
		return nil, "", err
	}
	return manifest.Checks, "", nil
}

func vocabularyProblems(name string, finding map[string]any) ([]string, bool) {
	var problems []string
	offList := false
	category, _ := finding["category"].(string)
	if !listed(category) {
		problems = append(problems, fmt.Sprintf("%s.category %s is not on the list", name, toJSON(finding["category"])))
		offList = true
	}
	source, _ := finding["source"].(string)
	check, hasCheck := finding["check"]
	_, hasRepository := finding["repository"]
	if finding["stage"] == "gate" {
		if source != gateSource {
			problems = append(problems, fmt.Sprintf("%s.source %s is not gate, which a gate-stage finding takes; its check's name goes in check", name, toJSON(finding["source"])))
		}
		if text, _ := check.(string); text == "" {
			problems = append(problems, name+".check is required at the gate stage: the name of the check that raised it")
		}
		if text, ok := finding["repository"].(string); hasRepository && (!ok || !filepath.IsAbs(text)) {
			problems = append(problems, fmt.Sprintf("%s.repository %s is not an absolute path: the root of the repository whose manifest holds the check", name, toJSON(finding["repository"])))
		}
	} else {
		if source == gateSource {
			problems = append(problems, name+".source gate belongs to the gate stage")
		}
		if hasCheck {
			problems = append(problems, name+".check belongs to a gate finding; leave it out")
		}
		if hasRepository {
			problems = append(problems, name+".repository belongs to a gate finding; leave it out")
		}
	}
	planLine, hasPlanLine := finding["plan_line"]
	switch {
	case planLineCategory(category):
		problems = append(problems, notOneOf(name+".plan_line", planLine, "claim", "form")...)
	case hasPlanLine:
		problems = append(problems, name+".plan_line belongs to a "+strings.Join(categoryNames(true), " or ")+" finding; leave it out")
	}
	problems = append(problems, notOneOf(name+".evidence", finding["evidence"], "read", "run", "traced")...)
	return problems, offList
}
