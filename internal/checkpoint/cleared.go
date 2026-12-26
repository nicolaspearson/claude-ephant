package checkpoint

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/nicolaspearson/claude-ephant/internal/atomicfile"
)

// Cleared is a reply line on which a rule cleared every done phrase; Gate redacts and cuts Line before it returns one.
type Cleared struct {
	Causes  []string `json:"causes"`
	Date    string   `json:"date"`
	Line    string   `json:"line"`
	Root    string   `json:"root"`
	Session string   `json:"session"`
}

type ClearedQuery struct {
	Project     func(root string) string
	ProjectOnly string
	Since       time.Time
	Until       time.Time // the range stops before it
}

func AppendCleared(path string, records []Cleared, now time.Time) error {
	for index := range records {
		records[index].Date = now.UTC().Format(time.RFC3339)
	}
	return atomicfile.AppendLines(path, records)
}

func WriteCleared(w io.Writer, path string, query ClearedQuery) error {
	file, err := os.Open(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	table := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	listed := 0
	if file != nil {
		defer func() { _ = file.Close() }()
		scanner := bufio.NewScanner(file)
		scanner.Buffer(nil, 1<<20)
		for scanner.Scan() {
			var record Cleared
			if json.Unmarshal(scanner.Bytes(), &record) != nil {
				continue
			}
			date, parseErr := time.Parse(time.RFC3339, record.Date)
			project := query.Project(record.Root)
			if parseErr != nil || query.ProjectOnly != "" && project != query.ProjectOnly || !query.Since.IsZero() && date.Before(query.Since) || !query.Until.IsZero() && !date.Before(query.Until) {
				continue
			}
			fmt.Fprintf(table, "%s\t%s\t%s\t%s\t%s\n", date.Local().Format("2006-01-02 15:04"), project, record.Session, strings.Join(record.Causes, ","), record.Line)
			listed++
		}
		if err = scanner.Err(); err != nil {
			return err
		}
	}
	if listed == 0 {
		_, err = fmt.Fprintln(w, "No cleared lines logged in the range.")
		return err
	}
	return table.Flush()
}
