package index

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/nicolaspearson/claude-ephant/internal/dto"
	"github.com/nicolaspearson/claude-ephant/internal/redact"
	"github.com/nicolaspearson/claude-ephant/internal/transcript"
)

type entryRow struct {
	directory string
	kind      string
	lineKey   string
	owner     string
	profile   string
	project   string
	session   string
	text      string
	timestamp string
	uuid      string
}

type entryWriter struct {
	calls       *sql.Stmt
	directories *sql.Stmt
	entries     *sql.Stmt
	events      *sql.Stmt
	launches    *sql.Stmt
	recorded    map[dto.ProjectDirectory]bool
	search      *sql.Stmt
}

type eventPlace struct {
	directory string
	owner     string
	position  int
	profile   string
	project   string
	source    string
	subagent  bool
}

func newEntryWriter(ctx context.Context, tx *sql.Tx) (*entryWriter, error) {
	entries, err := tx.PrepareContext(ctx, `INSERT INTO entries (kind, line_key, owner, profile, project, session, source, subagent, text, timestamp, uuid) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (line_key) DO NOTHING`)
	if err != nil {
		return nil, err
	}
	// Keyed so a transcript re-archived from its start adds no event twice; lines without an id are not deduplicated.
	// Tokens only, others stay insert-or-ignore: keep a message's largest output count, which is its final line; a
	// fork's copy of its parent's message stays the main thread's.
	events, err := tx.PrepareContext(ctx, `INSERT INTO events (attributes, kind, line_key, name, owner, profile, project, session, source, subagent, timestamp, uuid) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (line_key) DO UPDATE SET
			attributes = iif(json_extract(excluded.attributes, '$.output') > json_extract(events.attributes, '$.output'), excluded.attributes, events.attributes),
			source = iif(excluded.subagent < events.subagent, excluded.source, events.source),
			subagent = min(events.subagent, excluded.subagent)
		WHERE excluded.kind = 'tokens' AND (json_extract(excluded.attributes, '$.output') > json_extract(events.attributes, '$.output') OR excluded.subagent < events.subagent)`)
	if err != nil {
		_ = entries.Close()
		return nil, err
	}
	search, err := tx.PrepareContext(ctx, `INSERT INTO entries_fts (rowid, text) VALUES (?, ?)`)
	if err != nil {
		_ = entries.Close()
		_ = events.Close()
		return nil, err
	}
	directories, err := tx.PrepareContext(ctx, `INSERT INTO directories (directory, project) VALUES (?, ?) ON CONFLICT DO NOTHING`)
	if err != nil {
		_ = entries.Close()
		_ = events.Close()
		_ = search.Close()
		return nil, err
	}
	calls, err := tx.PrepareContext(ctx, callQuery)
	if err != nil {
		_ = directories.Close()
		_ = entries.Close()
		_ = events.Close()
		_ = search.Close()
		return nil, err
	}
	// An omp task call starts several subagents, its agent events telling them apart by taskIndex; a Claude Code
	// launch's event has none, its call starting one.
	launches, err := tx.PrepareContext(ctx, `UPDATE events SET attributes = json_patch(attributes, ?)
		WHERE session = ? AND kind = '`+transcript.EventAgent+`' AND json_extract(attributes, '$.toolUseId') = ? AND coalesce(json_extract(attributes, '$.taskIndex'), -1) = ?`)
	if err != nil {
		_ = calls.Close()
		_ = directories.Close()
		_ = entries.Close()
		_ = events.Close()
		_ = search.Close()
		return nil, err
	}
	return &entryWriter{calls: calls, directories: directories, entries: entries, events: events, launches: launches, recorded: map[dto.ProjectDirectory]bool{}, search: search}, nil
}

func (w *entryWriter) close() {
	_ = w.calls.Close()
	_ = w.directories.Close()
	_ = w.entries.Close()
	_ = w.events.Close()
	_ = w.launches.Close()
	_ = w.search.Close()
}

// foldLaunch writes what a launch's result names into the launch's agent event: the call's line precedes its result's,
// so where it is indexed at all, this sync or an earlier one already has it.
// Ids are matched as writeEvent stored them, redacted.
func (w *entryWriter) foldLaunch(ctx context.Context, event dto.TranscriptEvent) error {
	toolUseID, _ := event.Attributes["toolUseId"].(string)
	agentID, _ := event.Attributes["agentId"].(string)
	taskIndex, ok := event.Attributes["taskIndex"].(int)
	if !ok {
		taskIndex = -1
	}
	toolUseID = redact.Redact(toolUseID)
	patch := map[string]any{"agentId": redact.Redact(agentID)}
	for _, key := range []string{"resolvedEffort", "resolvedModel"} {
		if value, _ := event.Attributes[key].(string); value != "" {
			patch[key] = redact.Redact(value)
		}
	}
	encoded, err := json.Marshal(patch)
	if err != nil {
		return err
	}
	if _, err = w.launches.ExecContext(ctx, string(encoded), event.SessionID, toolUseID, taskIndex); err != nil {
		return fmt.Errorf("record a launch's subagent: %w", err)
	}
	return nil
}

// The call's line precedes its result's, so where it is indexed at all, this sync or an earlier one already has it.
func (w *entryWriter) nameCall(ctx context.Context, event *dto.TranscriptEvent) error {
	callLine, _ := event.Attributes["callLine"].(string)
	if callLine == "" {
		return nil
	}
	var id int64
	var text string
	err := w.calls.QueryRowContext(ctx, callLine+"#", callLine+"$").Scan(&id, &text)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("find the call of a tool error: %w", err)
	}
	event.Attributes["call"] = text
	event.Name, _, _ = strings.Cut(text, ": ")
	return nil
}

func (w *entryWriter) recordDirectory(ctx context.Context, directory string, project string) error {
	key := dto.ProjectDirectory{Directory: directory, Project: project}
	if directory == "" || w.recorded[key] {
		return nil
	}
	if _, err := w.directories.ExecContext(ctx, directory, project); err != nil {
		return err
	}
	w.recorded[key] = true
	return nil
}

func (w *entryWriter) write(ctx context.Context, row entryRow, source string, subagent bool) (bool, error) {
	if err := w.recordDirectory(ctx, row.directory, row.project); err != nil {
		return false, err
	}
	var lineKey any
	if row.lineKey != "" {
		lineKey = row.lineKey
	}
	text := redact.Redact(row.text)
	result, err := w.entries.ExecContext(ctx, row.kind, lineKey, row.owner, row.profile, row.project, row.session, source, subagent, text, row.timestamp, row.uuid)
	if err != nil {
		return false, err
	}
	written, err := result.RowsAffected()
	if err != nil || written == 0 {
		return false, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return false, err
	}
	_, err = w.search.ExecContext(ctx, id, text)
	return err == nil, err
}

func (w *entryWriter) writeEvent(ctx context.Context, event dto.TranscriptEvent, place eventPlace) (bool, error) {
	if err := w.recordDirectory(ctx, place.directory, place.project); err != nil {
		return false, err
	}
	if event.Kind == transcript.EventLaunch {
		return false, w.foldLaunch(ctx, event)
	}
	attributes := map[string]any{}
	if event.Kind == transcript.EventToolError {
		if err := w.nameCall(ctx, &event); err != nil {
			return false, err
		}
	}
	for key, value := range event.Attributes {
		switch typed := value.(type) {
		case string:
			value = redact.Redact(typed)
		case []string:
			redacted := make([]string, len(typed))
			for position, text := range typed {
				redacted[position] = redact.Redact(text)
			}
			value = redacted
		}
		attributes[key] = value
	}
	encoded, err := json.Marshal(attributes)
	if err != nil {
		return false, err
	}
	var lineKey any
	switch {
	case event.Key != "":
		lineKey = event.Key
	case event.UUID != "":
		lineKey = fmt.Sprintf("%s#%d", event.UUID, place.position)
	}
	result, err := w.events.ExecContext(ctx, string(encoded), event.Kind, lineKey, redact.Redact(event.Name), place.owner, place.profile, place.project, event.SessionID, place.source, place.subagent, event.Timestamp, event.UUID)
	if err != nil {
		return false, err
	}
	changed, err := result.RowsAffected()
	return changed > 0, err
}
