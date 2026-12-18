package editcheck

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/tabwriter"
	"time"
)

const (
	// Every check read and nothing reported; a batch no check took ends Untaken.
	Clean            = "clean"
	EventBatch       = "batch"
	EventCheck       = "check"
	EventFinding     = "finding"
	EventFormatted   = "formatted"
	EventUnformatted = "unformatted"
	// Something reported, nothing sent: each finding repeated or past the hint's budget.
	Held   = "held"
	Hinted = "hinted"
	// Nothing sent and some check not read, so the batch says nothing of the files.
	Incomplete      = "incomplete"
	NoManifest      = "no-manifest"
	NoOwnerMap      = "no-owner-map"
	NoState         = "no-state"
	Repeated        = "repeated"
	RunTab          = "run-tab"
	StaleManifest   = "stale-manifest"
	UnreadableInput = "unreadable-input"
	// Past the hint's budget: neither sent nor held.
	Unsent  = "unsent"
	Untaken = "untaken"
)

// Line holds no source text: a finding is its fingerprint, never its message.
type Line struct {
	Batch       string   `json:"batch"`
	Check       string   `json:"check,omitempty"`
	Date        string   `json:"date"`
	Ended       string   `json:"ended,omitempty"`
	Event       string   `json:"event"`
	File        string   `json:"file,omitempty"`
	Files       []string `json:"files,omitempty"`
	Fingerprint string   `json:"fingerprint,omitempty"`
	Owner       string   `json:"owner,omitempty"`
	Profile     string   `json:"profile,omitempty"`
	Project     string   `json:"project,omitempty"`
	Read        []string `json:"read,omitempty"`
	Reason      string   `json:"reason,omitempty"`
	Root        string   `json:"root,omitempty"`
	Session     string   `json:"session,omitempty"`
	Status      string   `json:"status,omitempty"`
}

type StatsQuery struct {
	Owner   string
	Project string
	Since   time.Time
	Until   time.Time
}

type checkStats struct {
	cutShort    int
	editedAgain int
	failed      int
	formatted   int
	hints       int
	leftAway    int
	leftOut     int
	leftRemoved int
	neverEdited int
	notStarted  int
	overTime    int
	repeated    int
	standing    int
	unread      int
}

type loggedBatch struct {
	files    []string
	found    map[string]bool
	read     []string
	sequence int
}

// AppendLog writes the lines in one write, so a batch beside another session's never interleaves line by line.
func AppendLog(path string, lines []Line) error {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	for _, line := range lines {
		if err := encoder.Encode(line); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = file.Write(buffer.Bytes())
	return errors.Join(err, file.Close())
}

func Lines(base Line, settled Settled, sent Result) []Line {
	fresh := settled.Fresh
	batch := base
	batch.Event, batch.Root = EventBatch, fresh.Root
	for _, check := range fresh.Checks {
		if check.Status == Read {
			batch.Read = append(batch.Read, check.Name)
		}
	}
	reported := len(fresh.Findings) + len(fresh.Formatted) + len(fresh.Unformatted) + len(settled.Repeated.Findings) + len(settled.Repeated.Unformatted)
	switch {
	case len(sent.Findings)+len(sent.Formatted)+len(sent.Unformatted) > 0:
		batch.Ended = Hinted
	case reported > 0:
		batch.Ended = Held
	case len(fresh.Checks) == 0:
		batch.Ended = Untaken
	case len(batch.Read) < len(fresh.Checks):
		batch.Ended = Incomplete
	default:
		batch.Ended = Clean
	}
	lines := []Line{batch}
	event := func(kind string, check string, file string) Line {
		line := base
		line.Event, line.Check, line.File, line.Root = kind, check, file, fresh.Root
		return line
	}
	for _, check := range fresh.Checks {
		if check.Status != Read {
			line := event(EventCheck, check.Name, "")
			line.Status = check.Status
			lines = append(lines, line)
		}
	}
	for _, formatted := range fresh.Formatted {
		line := event(EventFormatted, formatted.Check, formatted.File)
		line.Status = Unsent
		if slices.Contains(sent.Formatted, formatted) {
			line.Status = Hinted
		}
		lines = append(lines, line)
	}
	findingLines := func(kind string, findings []Finding, sentFindings []Finding, repeated bool) {
		for _, finding := range findings {
			line := event(kind, finding.Check, finding.File)
			line.Fingerprint = finding.Fingerprint
			switch {
			case repeated:
				line.Status = Repeated
			case slices.Contains(sentFindings, finding):
				line.Status = Hinted
			default:
				line.Status = Unsent
			}
			line.Reason = finding.Reason
			lines = append(lines, line)
		}
	}
	findingLines(EventUnformatted, fresh.Unformatted, sent.Unformatted, false)
	findingLines(EventFinding, fresh.Findings, sent.Findings, false)
	findingLines(EventUnformatted, settled.Repeated.Unformatted, nil, true)
	findingLines(EventFinding, settled.Repeated.Findings, nil, true)
	return lines
}

// WriteStats reads a hint as standing where the session's last later batch editing its file, with its check run and read, still reports it, or where no such batch came.
func WriteStats(w io.Writer, path string, query StatsQuery) error {
	lines, err := readLog(path, query)
	if err != nil {
		return err
	}
	batches := map[string]*loggedBatch{}
	var order []string
	for _, line := range lines {
		key := line.Session + "\x00" + line.Batch + "\x00" + line.Root
		if line.Event == EventBatch {
			batches[key] = &loggedBatch{files: line.Files, found: map[string]bool{}, read: line.Read, sequence: len(order)}
			order = append(order, key)
			continue
		}
		if batch := batches[key]; batch != nil && line.Fingerprint != "" {
			batch.found[line.File+"\x00"+line.Check+"\x00"+line.Fingerprint] = true
		}
	}
	type statsKey struct{ check, root string }
	stats := map[statsKey]*checkStats{}
	ended := map[string]map[string]int{}
	entry := func(root string, check string) *checkStats {
		key := statsKey{check, root}
		if stats[key] == nil {
			stats[key] = &checkStats{}
		}
		return stats[key]
	}
	for _, line := range lines {
		switch line.Event {
		case EventBatch:
			if ended[line.Root] == nil {
				ended[line.Root] = map[string]int{}
			}
			ended[line.Root][line.Ended]++
		case EventCheck:
			counts := entry(line.Root, line.Check)
			switch line.Status {
			case CutShort:
				counts.cutShort++
			case Failed:
				counts.failed++
			case LeftOut:
				counts.leftOut++
			case NotStarted:
				counts.notStarted++
			case OverTime:
				counts.overTime++
			case Unread:
				counts.unread++
			}
		case EventFormatted:
			entry(line.Root, line.Check).formatted++
		case EventFinding, EventUnformatted:
			counts := entry(line.Root, line.Check)
			if line.Event == EventUnformatted {
				if line.Status != Repeated {
					if line.Reason == away {
						counts.leftAway++
					} else {
						counts.leftRemoved++
					}
				}
			}
			switch line.Status {
			case Repeated:
				counts.repeated++
			case Hinted:
				counts.hints++
				edited, standing := hintOutcome(line, batches, order)
				switch {
				case !edited:
					counts.neverEdited++
				case standing:
					counts.editedAgain++
					counts.standing++
				default:
					counts.editedAgain++
				}
			}
		}
	}
	if len(ended) == 0 {
		_, err = fmt.Fprintln(w, "No edit-check batches logged in the range.")
		return err
	}
	table := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	for _, root := range slices.Sorted(maps.Keys(ended)) {
		name := root
		if name == "" {
			name = "(stopped before any repository)"
		}
		var parts []string
		for _, how := range slices.Sorted(maps.Keys(ended[root])) {
			parts = append(parts, fmt.Sprintf("%d %s", ended[root][how], how))
		}
		fmt.Fprintf(table, "%s: batches %s\n", name, strings.Join(parts, ", "))
		var checks []string
		for key := range stats {
			if key.root == root {
				checks = append(checks, key.check)
			}
		}
		if len(checks) == 0 {
			continue
		}
		slices.Sort(checks)
		fmt.Fprintln(table, "  check\thints\tedited again\tstanding\tshare\tnot edited again\trepeated\tformatted\tunformatted: away\tunformatted: removed\tleft out\tnot started\tcut short\tover time\tunread\tfailed")
		for _, check := range checks {
			counts := stats[statsKey{check, root}]
			share := "-"
			if counts.editedAgain > 0 {
				share = fmt.Sprintf("%d%%", counts.standing*100/counts.editedAgain)
			}
			fmt.Fprintf(table, "  %s\t%d\t%d\t%d\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\n", check, counts.hints, counts.editedAgain, counts.standing, share, counts.neverEdited, counts.repeated, counts.formatted, counts.leftAway, counts.leftRemoved, counts.leftOut, counts.notStarted, counts.cutShort, counts.overTime, counts.unread, counts.failed)
		}
	}
	return table.Flush()
}

func hintOutcome(hint Line, batches map[string]*loggedBatch, order []string) (bool, bool) {
	start := batches[hint.Session+"\x00"+hint.Batch+"\x00"+hint.Root]
	if start == nil {
		return false, false
	}
	edited := false
	var last *loggedBatch
	for _, key := range order[start.sequence+1:] {
		session, rest, _ := strings.Cut(key, "\x00")
		_, root, _ := strings.Cut(rest, "\x00")
		batch := batches[key]
		if session != hint.Session || root != hint.Root || !slices.Contains(batch.files, hint.File) {
			continue
		}
		edited = true
		if slices.Contains(batch.read, hint.Check) {
			last = batch
		}
	}
	return edited, last == nil || last.found[hint.File+"\x00"+hint.Check+"\x00"+hint.Fingerprint]
}

func readLog(path string, query StatsQuery) ([]Line, error) {
	file, err := os.Open(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	var lines []Line
	scanner := bufio.NewScanner(file)
	scanner.Buffer(nil, 4<<20)
	for scanner.Scan() {
		var line Line
		if json.Unmarshal(scanner.Bytes(), &line) != nil {
			continue
		}
		date, err := time.Parse(time.RFC3339, line.Date)
		if err != nil || line.Owner != query.Owner || query.Project != "" && line.Project != query.Project || !query.Since.IsZero() && date.Before(query.Since) || !query.Until.IsZero() && !date.Before(query.Until) {
			continue
		}
		lines = append(lines, line)
	}
	return lines, scanner.Err()
}
