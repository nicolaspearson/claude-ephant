package editcheck

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/nicolaspearson/claude-ephant/internal/atomicfile"
)

func TestLinesLogEachCheckNotReadAndEachFindingByWhetherItWasSent(t *testing.T) {
	sentFinding := Finding{Check: "vet", File: "a.go", Fingerprint: "f1", Text: "a.go:1:1: secret source text"}
	cut := Finding{Check: "vet", File: "a.go", Fingerprint: "f2", Text: "a.go:2:1: cut"}
	held := Finding{Check: "vet", File: "b.go", Fingerprint: "f3", Text: "b.go:1:1: held"}
	left := Finding{Check: "fmt", File: "c.go", Fingerprint: "f4", Reason: away, Text: "the formatter's result was put back"}
	formatted := Finding{Check: "fmt", File: "d.go"}
	settled := Settled{
		Fresh: Result{
			Checks:      []CheckRun{{Name: "fmt", Status: Read}, {Name: "vet", Status: Read}, {Name: "lint", Status: Unread}, {Name: "slow", Status: LeftOut}, {Name: "gone", Status: NotStarted}, {Name: "late", Status: CutShort}, {Name: "long", Status: OverTime}, {Name: "fix", Status: Failed}},
			Findings:    []Finding{sentFinding, cut},
			Formatted:   []Finding{formatted},
			Root:        "/r",
			Unformatted: []Finding{left},
		},
		Repeated: Result{Findings: []Finding{held}, Root: "/r"},
	}
	sent := Result{Findings: []Finding{sentFinding}, Formatted: []Finding{formatted}, Root: "/r", Unformatted: []Finding{left}}
	base := Line{Batch: "b1", Date: "2026-12-18T10:00:00Z", Files: []string{"a.go"}, Owner: "corp", Session: "s1"}

	lines := Lines(base, settled, sent)
	want := []Line{
		{Batch: "b1", Date: "2026-12-18T10:00:00Z", Ended: Hinted, Event: EventBatch, Files: []string{"a.go"}, Owner: "corp", Read: []string{"fmt", "vet"}, Root: "/r", Session: "s1"},
		{Batch: "b1", Check: "lint", Date: "2026-12-18T10:00:00Z", Event: EventCheck, Files: []string{"a.go"}, Owner: "corp", Root: "/r", Session: "s1", Status: Unread},
		{Batch: "b1", Check: "slow", Date: "2026-12-18T10:00:00Z", Event: EventCheck, Files: []string{"a.go"}, Owner: "corp", Root: "/r", Session: "s1", Status: LeftOut},
		{Batch: "b1", Check: "gone", Date: "2026-12-18T10:00:00Z", Event: EventCheck, Files: []string{"a.go"}, Owner: "corp", Root: "/r", Session: "s1", Status: NotStarted},
		{Batch: "b1", Check: "late", Date: "2026-12-18T10:00:00Z", Event: EventCheck, Files: []string{"a.go"}, Owner: "corp", Root: "/r", Session: "s1", Status: CutShort},
		{Batch: "b1", Check: "long", Date: "2026-12-18T10:00:00Z", Event: EventCheck, Files: []string{"a.go"}, Owner: "corp", Root: "/r", Session: "s1", Status: OverTime},
		{Batch: "b1", Check: "fix", Date: "2026-12-18T10:00:00Z", Event: EventCheck, Files: []string{"a.go"}, Owner: "corp", Root: "/r", Session: "s1", Status: Failed},
		{Batch: "b1", Check: "fmt", Date: "2026-12-18T10:00:00Z", Event: EventFormatted, File: "d.go", Files: []string{"a.go"}, Owner: "corp", Root: "/r", Session: "s1", Status: Hinted},
		{Batch: "b1", Check: "fmt", Date: "2026-12-18T10:00:00Z", Event: EventUnformatted, File: "c.go", Files: []string{"a.go"}, Fingerprint: "f4", Owner: "corp", Reason: away, Root: "/r", Session: "s1", Status: Hinted},
		{Batch: "b1", Check: "vet", Date: "2026-12-18T10:00:00Z", Event: EventFinding, File: "a.go", Files: []string{"a.go"}, Fingerprint: "f1", Owner: "corp", Root: "/r", Session: "s1", Status: Hinted},
		{Batch: "b1", Check: "vet", Date: "2026-12-18T10:00:00Z", Event: EventFinding, File: "a.go", Files: []string{"a.go"}, Fingerprint: "f2", Owner: "corp", Root: "/r", Session: "s1", Status: Unsent},
		{Batch: "b1", Check: "vet", Date: "2026-12-18T10:00:00Z", Event: EventFinding, File: "b.go", Files: []string{"a.go"}, Fingerprint: "f3", Owner: "corp", Root: "/r", Session: "s1", Status: Repeated},
	}
	require.Equal(t, want, lines)

	path := filepath.Join(t.TempDir(), "logs", "edit-checks.jsonl")
	require.NoError(t, atomicfile.AppendLines(path, lines))
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, len(want), strings.Count(string(content), "\n"))
	require.NotContains(t, string(content), "secret source text")
}

func TestLinesSayHowABatchEndedWhenNothingWasSent(t *testing.T) {
	read := []CheckRun{{Name: "vet", Status: Read}}
	finding := Finding{Check: "vet", File: "a.go", Fingerprint: "f1"}
	for ended, settled := range map[string]Settled{
		Clean:      {Fresh: Result{Checks: read, Root: "/r"}},
		Held:       {Fresh: Result{Checks: read, Root: "/r"}, Repeated: Result{Findings: []Finding{finding}, Root: "/r"}},
		Incomplete: {Fresh: Result{Checks: append(slices.Clone(read), CheckRun{Name: "lint", Status: Unread}), Root: "/r"}},
		Untaken:    {Fresh: Result{Root: "/r"}},
	} {
		require.Equal(t, ended, Lines(Line{}, settled, Result{Root: "/r"})[0].Ended)
	}
	require.Equal(t, Held, Lines(Line{}, Settled{Fresh: Result{Checks: read, Findings: []Finding{finding}, Root: "/r"}}, Result{Root: "/r"})[0].Ended, "every finding past the hint's budget")
}

func TestWriteStatsCountsEachHintByWhetherItsFileWasEditedAgainAndItStood(t *testing.T) {
	batch := func(session string, id string, date string, ended string, files []string, read ...string) Line {
		return Line{Batch: id, Date: date, Ended: ended, Event: EventBatch, Files: files, Owner: "corp", Project: "p", Read: read, Root: "/r", Session: session}
	}
	event := func(session string, id string, kind string, check string, file string, fingerprint string, status string) Line {
		return Line{Batch: id, Check: check, Date: "2026-12-10T10:00:00Z", Event: kind, File: file, Fingerprint: fingerprint, Owner: "corp", Project: "p", Root: "/r", Session: session, Status: status}
	}
	lines := []Line{
		batch("s1", "b1", "2026-12-10T10:00:00Z", Hinted, []string{"a.go", "b.go", "c.go", "d.go", "e.go", "f.txt"}, "fmt", "vet"),
		event("s1", "b1", EventFinding, "vet", "a.go", "fa", Hinted),
		event("s1", "b1", EventFinding, "vet", "b.go", "fb", Hinted),
		event("s1", "b1", EventFinding, "vet", "c.go", "fc", Hinted),
		event("s1", "b1", EventFinding, "vet", "d.go", "fd", Hinted),
		event("s1", "b1", EventFinding, "vet", "e.go", "fe", Hinted),
		event("s1", "b1", EventFormatted, "fmt", "a.go", "", Hinted),
		{Batch: "b1", Check: "fmt", Date: "2026-12-10T10:00:00Z", Event: EventUnformatted, File: "f.txt", Fingerprint: "ff", Owner: "corp", Project: "p", Reason: away, Root: "/r", Session: "s1", Status: Hinted},
		batch("s1", "b2", "2026-12-10T10:01:00Z", "clean", []string{"a.go", "c.go", "e.go"}, "vet"),
		event("s1", "b2", EventFinding, "vet", "c.go", "fc", Repeated),
		event("s1", "b2", EventFinding, "vet", "e.go", "fe", Repeated),
		batch("s1", "b3", "2026-12-10T10:02:00Z", "clean", []string{"c.go", "d.go"}, "fmt"),
		event("s1", "b3", EventCheck, "vet", "", "", Unread),
		batch("s1", "b4", "2026-12-10T10:03:00Z", "clean", []string{"c.go"}, "vet"),
		batch("s2", "b5", "2026-12-10T11:00:00Z", Hinted, []string{"a.go"}, "vet"),
		event("s2", "b5", EventFinding, "vet", "a.go", "fa", Hinted),
		event("s2", "b5", EventCheck, "slow", "", "", OverTime),
		{Batch: "b6", Date: "2026-12-10T12:00:00Z", Ended: "unreadable-input", Event: EventBatch, Owner: "corp"},
		{Batch: "b7", Date: "2026-12-10T12:00:00Z", Ended: Hinted, Event: EventBatch, Owner: "personal", Project: "p", Root: "/r"},
		{Batch: "b8", Date: "2026-11-01T12:00:00Z", Ended: Hinted, Event: EventBatch, Owner: "corp", Project: "p", Root: "/r"},
	}
	path := filepath.Join(t.TempDir(), "edit-checks.jsonl")
	require.NoError(t, atomicfile.AppendLines(path, lines))
	var output bytes.Buffer

	require.NoError(t, WriteStats(&output, path, StatsQuery{Owner: "corp", Since: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)}))
	rows := map[string][]string{}
	for line := range strings.SplitSeq(output.String(), "\n") {
		if fields := strings.Fields(line); len(fields) > 0 {
			rows[fields[0]] = fields[1:]
		}
	}
	// hints, edited again, standing, share, not edited again, repeated, formatted, left away, left removed, left out, not started, cut short, over time, unread, failed
	require.Equal(t, []string{"6", "4", "2", "50%", "2", "2", "0", "0", "0", "0", "0", "0", "0", "1", "0"}, rows["vet"], output.String())
	require.Equal(t, []string{"1", "0", "0", "-", "1", "0", "1", "1", "0", "0", "0", "0", "0", "0", "0"}, rows["fmt"], output.String())
	require.Equal(t, []string{"0", "0", "0", "-", "0", "0", "0", "0", "0", "0", "0", "0", "1", "0", "0"}, rows["slow"], output.String())
	require.Contains(t, output.String(), "/r: batches 3 clean, 2 hinted\n")
	require.Contains(t, output.String(), "(stopped before any repository): batches 1 unreadable-input\n")
	for name, query := range map[string]StatsQuery{
		"another project":    {Owner: "corp", Project: "other"},
		"before the batches": {Owner: "corp", Since: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC), Until: time.Date(2026, 12, 10, 0, 0, 0, 0, time.UTC)},
	} {
		output.Reset()
		require.NoError(t, WriteStats(&output, path, query))
		require.Equal(t, "No edit-check batches logged in the range.\n", output.String(), name)
	}
}
