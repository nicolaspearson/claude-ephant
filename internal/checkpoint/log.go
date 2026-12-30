package checkpoint

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/nicolaspearson/claude-ephant/internal/datadir"
)

var (
	fullSHA = regexp.MustCompile(`^[0-9a-f]{40}$`)
	kebab   = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	seconds = regexp.MustCompile(`^[0-9]+$`)
)

const (
	mutateVersion = 1
	// recordVersion is the newest log rule set this binary holds a record to; each new rule raises it, and a record is held to its own number's rules, one without a version to none.
	recordVersion     = vocabularyVersion
	reworkVersion     = 2
	skipVersion       = 3
	vocabularyVersion = 4
)

var rereviewFiles = []string{"bugs", "conventions-prose", "spec"}

var reviewScopes = []string{"local-branch", "mr"}

func Append(ctx context.Context, root string, record map[string]any, logPath string, now time.Time) error {
	line := maps.Clone(record)
	// An older skill still sends notes.
	delete(line, "notes")
	head, _ := git(ctx, root, "rev-parse", "--verify", "--quiet", "HEAD")
	line["date"] = now.UTC().Format("2006-01-02T15:04:05Z")
	line["head"] = strings.TrimSpace(head)
	line["repository"] = root
	// The session joins the line to its run in the session index; only the harness's is trusted, so one the record
	// carries is dropped.
	delete(line, "session")
	session := Session()
	if session != "" {
		line["session"] = session
	}
	run, runErr := RunFile(ctx, root, session)
	// A review logged mid-checkpoint leaves that run's clock running.
	timed := runErr == nil && !IsReview(record)
	if startedSeconds, ok := startedAt(run); timed && ok {
		line["duration"] = now.Unix() - startedSeconds
	}
	var countFiles []string
	if !IsReview(record) {
		counts, files, err := sessionMutations(session)
		if err != nil {
			return err
		}
		countFiles = files
		// Stats drops a checkpoint line without mutations.run, so one sent without counts carries the runs', zeros included.
		if _, sent := line["mutations"]; !sent {
			line["mutations"] = counts.record()
		}
	}
	var encoded bytes.Buffer
	encoder := json.NewEncoder(&encoded)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(line); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(logPath), 0o700); err != nil {
		return err
	}
	file, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err = file.Write(encoded.Bytes()); err != nil {
		_ = file.Close()
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	for _, countFile := range countFiles {
		if err = os.Remove(countFile); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	if !timed {
		return nil
	}
	for _, suffix := range []string{".started", writesSuffix} {
		if err = os.Remove(run + suffix); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return removeCopies(run)
}

func IsReview(record map[string]any) bool {
	scope, _ := record["scope"].(string)
	return isReviewScope(scope)
}

func LogPath() (string, error) {
	if path := os.Getenv("CHECKPOINT_LOG"); path != "" {
		return path, nil
	}
	return datadir.LogPath(datadir.CheckpointLog)
}

// Problems reads every value on input, so empty input and two records are refused, not logged as none or two runs.
func Problems(input io.Reader) (map[string]any, []string, error) {
	decoder := json.NewDecoder(input)
	decoder.UseNumber()
	var records []any
	for {
		var record any
		err := decoder.Decode(&record)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, nil, err
		}
		records = append(records, record)
	}
	switch {
	case len(records) == 0:
		return nil, []string{"no record on stdin"}, nil
	case len(records) > 1:
		return nil, []string{fmt.Sprintf("%d records on stdin; send one per checkpoint", len(records))}, nil
	}
	record, ok := records[0].(map[string]any)
	if !ok {
		return nil, []string{"the record is not an object"}, nil
	}
	var problems []string
	if _, supplied := record["duration"]; supplied {
		problems = append(problems, "duration is derived from the freeze that opened the run; leave it out")
	}
	version := 0
	if value, present := record["version"]; present {
		parsed, _ := number(value)
		switch {
		case !wholeNumber(value):
			problems = append(problems, fmt.Sprintf("version %s is not a whole number", toJSON(value)))
		case int(parsed) > recordVersion:
			return record, []string{fmt.Sprintf("version %d is newer than this ele's %d; upgrade ele", int(parsed), recordVersion)}, nil
		default:
			version = int(parsed)
		}
	}
	review := IsReview(record)
	if review {
		if _, present := record["hand_mutations"]; present {
			problems = append(problems, "hand_mutations is absent on a review; leave it out")
		}
		problems = append(problems, notOneOf("mode", valueAt(record, "mode"), "full")...)
	} else {
		problems = append(problems, notOneOf("mode", valueAt(record, "mode"), "full", "small")...)
	}
	problems = append(problems, notOneOf("scope", valueAt(record, "scope"), "branch", "delta", "local-branch", "mr", "uncommitted")...)
	counts := [][]string{{"change", "files"}, {"change", "lines"}}
	if review {
		counts = append(counts, []string{"dropped", "excluded"}, []string{"dropped", "minor"}, []string{"dropped", "raised"})
		for _, name := range []string{"mutations", "regate", "rereview", "rereview_files", "rework"} {
			if _, present := record[name]; present {
				problems = append(problems, name+" is absent on a review, since none runs; leave it out")
			}
		}
		if target, _ := record["target"].(string); target == "" {
			problems = append(problems, "a review has no target")
		}
		if reviewed, _ := record["reviewed"].(string); !fullSHA.MatchString(reviewed) {
			problems = append(problems, fmt.Sprintf("reviewed %s is not a full commit SHA", toJSON(record["reviewed"])))
		}
		if _, present := record["forge"]; record["scope"] == "mr" {
			problems = append(problems, notOneOf("forge", record["forge"], "github", "gitlab")...)
		} else if present {
			problems = append(problems, "forge belongs to an mr review; leave it out")
		}
		if replaces, present := record["replaces"]; present && replaces != true {
			problems = append(problems, "replaces is true or absent")
		}
	} else {
		problems = append(problems, notOneOf("rereview", valueAt(record, "rereview"), "ran", "skipped")...)
		for _, name := range []string{"dropped", "forge", "replaces", "reviewed", "target"} {
			if _, present := record[name]; present {
				problems = append(problems, name+" belongs to a review scope; leave it out")
			}
		}
		_, sent := record["mutations"]
		switch {
		case sent && version >= mutateVersion:
			problems = append(problems, "mutations come from ele mutate's counts in this session's runs; leave it out, and send mutations made by hand as hand_mutations")
		case sent:
			problems = append(problems, mutationCountProblems(record, "mutations")...)
		}
		if _, present := record["hand_mutations"]; present {
			problems = append(problems, mutationCountProblems(record, "hand_mutations")...)
		}
		problems = append(problems, reworkProblems(record, version)...)
	}
	for _, path := range counts {
		if !wholeNumber(valueAt(record, path...)) {
			problems = append(problems, strings.Join(path, ".")+" is not a whole number")
		}
	}
	findings, ok := record["findings"].([]any)
	if !ok {
		return record, append(problems, "findings is not a list"), nil
	}
	offList := false
	for index, entry := range findings {
		finding, ok := entry.(map[string]any)
		if !ok {
			problems = append(problems, fmt.Sprintf("findings[%d] is not an object", index))
			continue
		}
		problems = append(problems, findingProblems(index, finding, review)...)
		if version >= vocabularyVersion {
			found, categoryOff := vocabularyProblems(fmt.Sprintf("findings[%d]", index), finding)
			problems = append(problems, found...)
			offList = offList || categoryOff
		} else if category, ok := finding["category"].(string); !ok || !kebab.MatchString(category) {
			problems = append(problems, fmt.Sprintf("findings[%d].category %s is not kebab-case", index, toJSON(finding["category"])))
		}
	}
	if offList {
		problems = append(problems, listProblem())
	}
	return record, problems, nil
}

// RunProblems holds a record Problems passed to this session's run in root. Record refuses bytes moved since the last
// freeze, so with the re-review skipped, a path that freeze found moved since the reviewed one is a fix no reviewer saw.
func RunProblems(ctx context.Context, root string, record map[string]any) ([]string, error) {
	if IsReview(record) || record["rereview"] != "skipped" || recordVersionOf(record) < skipVersion {
		return nil, nil
	}
	run, err := RunFile(ctx, root, Session())
	if err != nil {
		return nil, nil
	}
	moved, err := readMoved(run)
	if err != nil || len(moved) == 0 {
		return nil, err
	}
	return []string{fmt.Sprintf("rereview is skipped, but %s moved since the reviewed freeze; have the fixes re-reviewed, freeze again, record, and log rereview ran", strings.Join(moved, ", "))}, nil
}

// A refused anchor fails the whole call: its finding logs discarded, never drafted.
// Published: a review skill from before drafts, still installed beside a newer binary.
func anchorProblems(name string, finding map[string]any) []string {
	value, present := finding["anchor"]
	outcome, _ := finding["outcome"].(string)
	answers := map[string][]string{"discarded": {"refused"}, "drafted": {"kept", "moved", "unread"}, "published": {"kept", "moved"}}[outcome]
	switch {
	case !present && (outcome == "drafted" || outcome == "published"):
		return []string{name + ".anchor is required on a " + outcome + " finding"}
	case !present:
		return nil
	case answers == nil:
		return []string{name + ".anchor belongs to a finding sent to the forge; leave it out"}
	}
	anchor, ok := value.(map[string]any)
	if !ok {
		return []string{name + ".anchor is not an object"}
	}
	kinds := []string{"line", "none", "range"}
	if outcome == "discarded" {
		kinds = []string{"line", "range"}
	}
	problems := notOneOf(name+".anchor.kind", anchor["kind"], kinds...)
	answer, answered := anchor["answer"]
	if anchor["kind"] == "none" {
		if answered && outcome != "discarded" {
			problems = append(problems, name+".anchor.answer is absent on an unanchored finding; leave it out")
		}
		return problems
	}
	return append(problems, notOneOf(name+".anchor.answer", answer, answers...)...)
}

func findingProblems(index int, finding map[string]any, review bool) []string {
	name := fmt.Sprintf("findings[%d]", index)
	var problems []string
	source, _ := finding["source"].(string)
	if raised, present := finding["also_raised_by"]; present {
		list, ok := raised.([]any)
		sources := make([]string, 0, len(list))
		for _, item := range list {
			if text, _ := item.(string); text != "" {
				sources = append(sources, text)
			}
		}
		switch {
		case !ok || len(sources) != len(list):
			problems = append(problems, name+".also_raised_by is not a list of sources")
		case slices.Contains(sources, source):
			problems = append(problems, fmt.Sprintf("%s.also_raised_by repeats its source %s", name, toJSON(finding["source"])))
		case len(slices.Compact(slices.Sorted(slices.Values(sources)))) != len(sources):
			problems = append(problems, name+".also_raised_by names a source twice")
		}
	}
	problems = append(problems, notOneOf(name+".severity", finding["severity"], "blocker", "defect", "nit", "quality")...)
	if review {
		problems = append(problems, notOneOf(name+".origin", finding["origin"], "change")...)
		problems = append(problems, notOneOf(name+".stage", finding["stage"], "review")...)
		problems = append(problems, notOneOf(name+".verdict", finding["verdict"], "confirmed", "open", "refuted")...)
		outcome, present := finding["outcome"]
		switch verdict, _ := finding["verdict"].(string); {
		case verdict == "refuted" && present:
			problems = append(problems, name+".outcome is absent on a refuted finding, which is never shown; leave it out")
		case verdict == "confirmed" || verdict == "open":
			problems = append(problems, notOneOf(name+".outcome", outcome, "discarded", "drafted", "published", "raw", "skipped", "unanswered")...)
		}
		problems = append(problems, anchorProblems(name, finding)...)
	} else {
		problems = append(problems, notOneOf(name+".origin", finding["origin"], "change", "earlier", "fix")...)
		problems = append(problems, notOneOf(name+".stage", finding["stage"], "gate", "mutation", "rereview", "review", "user")...)
		problems = append(problems, notOneOf(name+".verdict", finding["verdict"], "deliberate", "fixed", "open", "refuted")...)
		if _, present := finding["outcome"]; present {
			problems = append(problems, name+".outcome belongs to a review scope; leave it out")
		}
		if _, present := finding["anchor"]; present {
			problems = append(problems, name+".anchor belongs to a finding sent to the forge; leave it out")
		}
	}
	if source == "" {
		problems = append(problems, name+" has no source")
	}
	if summary, _ := finding["summary"].(string); summary == "" {
		problems = append(problems, name+" has no summary")
	}
	return problems
}

func isReviewScope(scope string) bool {
	return slices.Contains(reviewScopes, scope)
}

func mutationCountProblems(record map[string]any, field string) []string {
	var problems []string
	for _, count := range []string{"failed", "inconclusive", "run"} {
		if !wholeNumber(valueAt(record, field, count)) {
			problems = append(problems, field+"."+count+" is not a whole number")
		}
	}
	failed, failedOK := number(valueAt(record, field, "failed"))
	inconclusive, inconclusiveOK := number(valueAt(record, field, "inconclusive"))
	run, runOK := number(valueAt(record, field, "run"))
	if failedOK && inconclusiveOK && runOK && failed+inconclusive > run {
		problems = append(problems, field+".failed plus "+field+".inconclusive exceeds "+field+".run")
	}
	return problems
}

func notOneOf(name string, value any, allowed ...string) []string {
	if text, ok := value.(string); ok && slices.Contains(allowed, text) {
		return nil
	}
	return []string{fmt.Sprintf("%s %s is not one of %s", name, toJSON(value), strings.Join(allowed, ", "))}
}

func number(value any) (float64, bool) {
	literal, ok := value.(json.Number)
	if !ok {
		return 0, false
	}
	parsed, err := literal.Float64()
	return parsed, err == nil
}

func reworkProblems(record map[string]any, version int) []string {
	var problems []string
	switch rework, present := record["rework"]; {
	case present && rework != true && rework != false:
		problems = append(problems, "rework is true or false")
	case !present && version >= reworkVersion:
		problems = append(problems, "rework is required: true where this checkpoint reviews a change asked for after the last one's report, else false")
	}
	switch rounds, present := record["regate"]; {
	case present:
		list, ok := rounds.([]any)
		if !ok {
			problems = append(problems, "regate is not a list of rounds")
		}
		for index, round := range list {
			checks, ok := round.([]any)
			if !ok || len(checks) == 0 || slices.ContainsFunc(checks, func(check any) bool { name, ok := check.(string); return !ok || name == "" }) {
				problems = append(problems, fmt.Sprintf("regate[%d] is not a list of the check names its round printed", index))
			}
		}
	case version >= reworkVersion:
		problems = append(problems, "regate is required: the check names each re-gate round printed, [] for none")
	}
	files, present := record["rereview_files"]
	ran := record["rereview"] == "ran"
	switch {
	case present && !ran:
		problems = append(problems, "rereview_files belongs to a re-review that ran; leave it out")
	case present:
		list, ok := files.([]any)
		if !ok || len(list) == 0 {
			problems = append(problems, "rereview_files is not a list of the reviewer files the re-review read")
		}
		for index, file := range list {
			problems = append(problems, notOneOf(fmt.Sprintf("rereview_files[%d]", index), file, rereviewFiles...)...)
			if text, ok := file.(string); ok && slices.Contains(list[:index], any(text)) {
				problems = append(problems, fmt.Sprintf("rereview_files[%d] repeats %s", index, toJSON(file)))
			}
		}
	case ran && version >= reworkVersion:
		problems = append(problems, "rereview_files is required on a re-review that ran: each reviewer file it read")
	}
	return problems
}

func startedAt(marker string) (int64, bool) {
	started, err := os.ReadFile(marker + ".started")
	text := strings.TrimRight(string(started), "\n")
	if err != nil || !seconds.MatchString(text) {
		return 0, false
	}
	startedSeconds, err := strconv.ParseInt(text, 10, 64)
	return startedSeconds, err == nil
}

func toJSON(value any) string {
	var encoded bytes.Buffer
	encoder := json.NewEncoder(&encoded)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(value); err != nil {
		return fmt.Sprint(value)
	}
	return strings.TrimSuffix(encoded.String(), "\n")
}

func valueAt(record map[string]any, path ...string) any {
	var value any = record
	for _, key := range path {
		object, ok := value.(map[string]any)
		if !ok {
			return nil
		}
		value = object[key]
	}
	return value
}

func wholeNumber(value any) bool {
	parsed, ok := number(value)
	return ok && parsed >= 0 && math.Floor(parsed) == parsed
}
