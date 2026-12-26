package index

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/nicolaspearson/claude-ephant/internal/dto"
	"github.com/nicolaspearson/claude-ephant/internal/transcript"
)

// A line key is the line's id, '#' and a place; '$' sorts just after '#', so the range holds that line's keys.
const callQuery = `SELECT id, text FROM entries WHERE line_key >= ? AND line_key < ? AND kind = '` + transcript.KindTool + `' ORDER BY line_key LIMIT 1`

// A skill's last calls, any one closing a run: a prompt before it is the run's own, such as a typed approval of fixes.
// checkpoint-log.sh was checkpoint's before ele checkpoint log.
var closingCalls = map[string][]string{
	"checkpoint":   {"checkpoint-log.sh", "ele checkpoint log"},
	"plan-audit":   {"ele ticket ledger record"},
	"ticket-audit": {"ele ticket ledger record"},
}

const (
	notesAskCondition = `kind = '` + transcript.EventHookBlock + `' AND name = 'Stop' AND instr(json_extract(attributes, '$.reason'), 'ele:remember') > 0`
	promptKinds       = `('` + transcript.KindHeadsUp + `', '` + transcript.KindPrompt + `')`
	proposalSkill     = `(name IN ('handoff', 'remember', 'wrap') OR name LIKE '%:handoff' OR name LIKE '%:remember' OR name LIKE '%:wrap')`
	wroteNote         = `text LIKE 'Bash: %' AND instr(text, 'ele remember ') > 0 AND instr(text, 'ele remember --help') = 0`
)

// Misses a dispute worded otherwise, and matches a reply echoing the block's own "waiting on" or "investigation". Another
// session's files are disputed by the possessive, "another session's" or "not mine", or by that session having made,
// written, edited or changed the edit or file; a bare mention of another session is not, though either form refusing
// nothing, as "the other session's suite passed" or "another session made the file compile", still matches.
var disputingReply = regexp.MustCompile(`(?i)(not|n't) a checkpoint|mid-task|read-only|no files? changed|not done|isn't done|waiting on|investigation|(another|other) session's|(another|other) session( \w+){0,3} (made|wrote|edited|changed) (that|the|this|those|these) (edit|file)s?\b|(\bnot|n't) mine\b`)

// Where another block shares the Stop, a one-sentence reply naming a note answers that block's notes ask.
var (
	notesAnswer = regexp.MustCompile(`(?i)\bnotes?\b`)
	sentenceEnd = regexp.MustCompile(`[.!?](\s|$)`)
)

// Events returns the newest matches up to the limit, oldest first, and how many matched in all. A subagent's events fall
// inside its parent's runs, and its skill calls end none.
func (x *Index) Events(ctx context.Context, query dto.EventQuery) ([]dto.Event, int, error) {
	var conditions []string
	var arguments []any
	for _, filter := range []struct {
		column string
		value  string
	}{
		{"kind", query.Kind},
		{"name", query.Name},
		{"owner", query.Owner},
		{"project", query.Project},
		{"session", query.Session},
	} {
		if filter.value != "" {
			conditions = append(conditions, filter.column+" = ?")
			arguments = append(arguments, filter.value)
		}
	}
	if !query.Since.IsZero() {
		condition, sinceArguments := sinceCondition("timestamp", query.Since)
		conditions = append(conditions, condition)
		arguments = append(arguments, sinceArguments...)
	}
	if !query.Until.IsZero() {
		condition, untilArguments := untilCondition("timestamp", query.Until)
		conditions = append(conditions, condition)
		arguments = append(arguments, untilArguments...)
	}
	var runs map[string][]dto.Window
	if query.During != "" {
		var err error
		if runs, err = x.sessionWindows(ctx, windowScope{owner: query.Owner, project: query.Project, session: query.Session, since: query.Since, until: query.Until}); err != nil {
			return nil, 0, err
		}
		skill := skillName(query.During)
		for session, windows := range runs {
			if runs[session] = slices.DeleteFunc(windows, func(window dto.Window) bool { return window.Skill != skill }); len(runs[session]) == 0 {
				delete(runs, session)
			}
		}
		if len(runs) == 0 {
			return nil, 0, nil
		}
		conditions = append(conditions, "session IN ("+strings.TrimSuffix(strings.Repeat("?, ", len(runs)), ", ")+")")
		for _, session := range slices.Sorted(maps.Keys(runs)) {
			arguments = append(arguments, session)
		}
	}
	where := ""
	if len(conditions) > 0 {
		where = " WHERE " + strings.Join(conditions, " AND ")
	}
	// A run is worked out from rows the database cannot join, so each event is matched to one here, and counted and
	// limited after.
	limit := query.Limit
	var total int
	if runs == nil {
		if err := x.db.QueryRowContext(ctx, `SELECT count(*) FROM events`+where, arguments...).Scan(&total); err != nil {
			return nil, 0, fmt.Errorf("count events: %w", err)
		}
	} else {
		limit = 0
	}
	selected := `SELECT attributes, id, kind, name, owner, profile, project, session, source, subagent, timestamp FROM events` + where
	if limit > 0 {
		selected = `SELECT * FROM (` + selected + ` ORDER BY timestamp DESC, id DESC LIMIT ?)`
		arguments = append(arguments, limit)
	}
	rows, err := x.db.QueryContext(ctx, `SELECT attributes, kind, name, owner, profile, project, session, source, subagent, timestamp FROM (`+selected+`) ORDER BY timestamp, id`, arguments...)
	if err != nil {
		return nil, 0, fmt.Errorf("read events: %w", err)
	}
	defer rows.Close()
	var events []dto.Event
	for rows.Next() {
		var event dto.Event
		var attributes string
		if err = rows.Scan(&attributes, &event.Kind, &event.Name, &event.Owner, &event.Profile, &event.Project, &event.Session, &event.Source, &event.Subagent, &event.Timestamp); err != nil {
			return nil, 0, err
		}
		if runs != nil {
			at, parseErr := time.Parse(time.RFC3339Nano, event.Timestamp)
			if parseErr != nil || windowAt(runs[event.Session], at) < 0 {
				continue
			}
		}
		if err = event.DecodeAttributes(attributes); err != nil {
			return nil, 0, fmt.Errorf("read event attributes: %w", err)
		}
		events = append(events, event)
	}
	if err = rows.Err(); err != nil {
		return nil, 0, err
	}
	if runs != nil {
		total = len(events)
		if query.Limit > 0 && len(events) > query.Limit {
			events = events[len(events)-query.Limit:]
		}
	}
	for i, event := range events {
		if event.Kind == transcript.EventHookBlock && !event.Subagent && event.Attributes["changed"] != nil {
			if err = x.followBlock(ctx, &events[i]); err != nil {
				return nil, 0, err
			}
			continue
		}
		if event.Kind == transcript.EventHookBlock && !event.Subagent && event.Name == "Stop" && strings.Contains(fmt.Sprint(event.Attributes["reason"]), "ele:remember") {
			if err = x.followNotesAsk(ctx, &events[i]); err != nil {
				return nil, 0, err
			}
			continue
		}
		// Only a Bash call's text is its whole input; another tool's is its target, the same across changed calls.
		if event.Kind != transcript.EventToolError || event.Name != "Bash" {
			continue
		}
		callLine, _ := event.Attributes["callLine"].(string)
		retried, known, err := x.retried(ctx, callLine, event.Timestamp)
		if err != nil {
			return nil, 0, err
		}
		if known {
			event.Attributes["retried"] = retried
		}
	}
	return events, total, nil
}

// Bounded by the next prompt: a later reply answers the user. A checkpoint run is no dispute.
func (x *Index) followBlock(ctx context.Context, event *dto.Event) error {
	var prompt sql.NullString
	err := x.db.QueryRowContext(ctx, `SELECT min(timestamp) FROM entries WHERE session = ? AND subagent = 0 AND kind IN `+promptKinds+` AND timestamp > ?`, event.Session, event.Timestamp).Scan(&prompt)
	if err != nil {
		return fmt.Errorf("find the prompt after a hook block: %w", err)
	}
	bound := "9999"
	if prompt.Valid {
		bound = prompt.String
	}
	var checkpointed bool
	// A typed command shares its prompt's timestamp, so it sits on the bound. A checkpoint run by hand shows as its freeze,
	// by either command, or, where the stored call text is cut before the freeze, its reviewer's launch.
	err = x.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM events WHERE session = ? AND subagent = 0 AND (name = 'checkpoint' OR name LIKE '%:checkpoint') AND timestamp > ?
		AND ((kind = ? AND timestamp < ?) OR (kind = ? AND timestamp <= ?)))
		OR EXISTS (SELECT 1 FROM entries WHERE session = ? AND subagent = 0 AND kind = ? AND timestamp > ? AND timestamp < ?
			AND ((text LIKE 'Bash: %' AND (instr(text, 'ele checkpoint freeze') > 0 OR instr(text, 'checkpoint-reviewed.sh freeze') > 0)) OR text LIKE 'Agent: %checkpoint%' OR text LIKE 'Task: %checkpoint%'))`,
		event.Session, event.Timestamp, transcript.EventSkill, bound, transcript.EventCommand, bound,
		event.Session, transcript.KindTool, event.Timestamp, bound).Scan(&checkpointed)
	if err != nil {
		return fmt.Errorf("find a checkpoint after a hook block: %w", err)
	}
	event.Attributes["checkpointed"] = checkpointed
	// Through reply events: a parent's file can hold subagent prose as conversation entries.
	rows, err := x.db.QueryContext(ctx, `SELECT said.text, said.timestamp FROM events reply JOIN entries said ON said.session = reply.session AND said.kind = ? AND said.timestamp = reply.timestamp AND said.uuid = reply.uuid
		WHERE reply.session = ? AND reply.subagent = 0 AND reply.kind = ? AND reply.timestamp > ? AND reply.timestamp < ? ORDER BY reply.timestamp, reply.id, said.id LIMIT 2`,
		transcript.KindConversation, event.Session, transcript.EventReply, event.Timestamp, bound)
	if err != nil {
		return fmt.Errorf("find the reply to a hook block: %w", err)
	}
	defer rows.Close()
	var replies, repliedAt []string
	for rows.Next() {
		var reply, replyAt string
		if err = rows.Scan(&reply, &replyAt); err != nil {
			return fmt.Errorf("read the reply to a hook block: %w", err)
		}
		replies, repliedAt = append(replies, reply), append(repliedAt, replyAt)
	}
	if err = rows.Err(); err != nil {
		return fmt.Errorf("read the reply to a hook block: %w", err)
	}
	if len(replies) == 0 {
		return nil
	}
	if len(replies) == 2 && notesAnswer.MatchString(replies[0]) && len(sentenceEnd.FindAllString(replies[0], 2)) == 1 {
		var shared bool
		// Hooks blocking at one Stop land milliseconds apart or in the same millisecond, so the block counts itself.
		err = x.db.QueryRowContext(ctx, `SELECT count(*) > 1 FROM events WHERE session = ? AND subagent = 0 AND kind = ?
			AND abs(julianday(timestamp) - julianday(?)) * 86400 <= 1`,
			event.Session, transcript.EventHookBlock, event.Timestamp).Scan(&shared)
		if err != nil {
			return fmt.Errorf("find a hook block at the same stop: %w", err)
		}
		if shared {
			replies, repliedAt = replies[1:], repliedAt[1:]
		}
	}
	reply, replyAt := replies[0], repliedAt[0]
	opening := []rune(reply)
	event.Attributes["disputed"] = !checkpointed && disputingReply.MatchString(string(opening[:min(len(opening), 600)]))
	event.Attributes["reply"] = transcript.Truncate(reply)
	event.Attributes["replyAt"] = replyAt
	return nil
}

// A checkpoint starts no work: the stop-check hook keeps work pending across one.
func (x *Index) followNotesAsk(ctx context.Context, event *dto.Event) error {
	var start string
	err := x.db.QueryRowContext(ctx, `SELECT coalesce(max(timestamp), '') FROM events WHERE session = ? AND subagent = 0 AND timestamp < ? AND (`+notesAskCondition+`
		OR (kind IN ('`+transcript.EventCommand+`', '`+transcript.EventSkill+`') AND `+proposalSkill+`))`,
		event.Session, event.Timestamp).Scan(&start)
	if err != nil {
		return fmt.Errorf("find where a notes ask's work starts: %w", err)
	}
	calls, err := x.db.QueryContext(ctx, `SELECT text, timestamp FROM entries WHERE session = ? AND subagent = 0 AND kind = ? AND timestamp > ? AND timestamp < ?
		AND text LIKE 'Bash: %' AND instr(text, 'ele remember ') > 0 ORDER BY timestamp DESC, id DESC`,
		event.Session, transcript.KindTool, start, event.Timestamp)
	if err != nil {
		return fmt.Errorf("find a note written before a notes ask: %w", err)
	}
	defer calls.Close()
	for calls.Next() {
		var text, timestamp string
		if err = calls.Scan(&text, &timestamp); err != nil {
			return fmt.Errorf("read a note written before a notes ask: %w", err)
		}
		if transcript.StartsCommand(strings.TrimPrefix(text, "Bash: "), "ele remember ") {
			start = timestamp
			break
		}
	}
	if err = calls.Err(); err != nil {
		return fmt.Errorf("read a note written before a notes ask: %w", err)
	}
	if err = calls.Close(); err != nil {
		return fmt.Errorf("read a note written before a notes ask: %w", err)
	}
	rows, err := x.db.QueryContext(ctx, `SELECT text FROM entries WHERE session = ? AND subagent = 0 AND kind = ? AND timestamp > ? AND timestamp < ?`,
		event.Session, transcript.KindTool, start, event.Timestamp)
	if err != nil {
		return fmt.Errorf("find the work before a notes ask: %w", err)
	}
	defer rows.Close()
	tools := map[string]bool{}
	for rows.Next() {
		var text string
		if err = rows.Scan(&text); err != nil {
			return fmt.Errorf("read the work before a notes ask: %w", err)
		}
		name, _, _ := strings.Cut(text, ":")
		tools[name] = true
	}
	if err = rows.Err(); err != nil {
		return fmt.Errorf("read the work before a notes ask: %w", err)
	}
	switch {
	case tools["Edit"] || tools["NotebookEdit"] || tools["Write"]:
		event.Attributes["work"] = "edits"
	case tools["Bash"]:
		event.Attributes["work"] = "bash"
	case tools["AskUserQuestion"]:
		event.Attributes["work"] = "question"
	default:
		event.Attributes["work"] = "none"
	}
	var skill sql.NullString
	// Back to the previous ask, not the start: a handoff's own ele remember starts the work after it.
	err = x.db.QueryRowContext(ctx, `SELECT name FROM events WHERE session = ? AND subagent = 0 AND kind IN (?, ?) AND timestamp < ?
		AND timestamp > coalesce((SELECT max(timestamp) FROM events WHERE session = ? AND subagent = 0 AND timestamp < ? AND `+notesAskCondition+`), '')
		ORDER BY timestamp DESC, id DESC LIMIT 1`,
		event.Session, transcript.EventCommand, transcript.EventSkill, event.Timestamp, event.Session, event.Timestamp).Scan(&skill)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("find the skill before a notes ask: %w", err)
	}
	if skill.Valid {
		event.Attributes["skill"] = skill.String
	}
	prompts, err := x.db.QueryContext(ctx, `SELECT text, timestamp FROM entries WHERE session = ? AND subagent = 0 AND kind IN `+promptKinds+` AND timestamp > ? ORDER BY timestamp, id LIMIT 2`,
		event.Session, event.Timestamp)
	if err != nil {
		return fmt.Errorf("find the prompts after a notes ask: %w", err)
	}
	defer prompts.Close()
	var reply string
	bounds := []string{"9999", "9999"}
	for i := 0; prompts.Next(); i++ {
		var text string
		if err = prompts.Scan(&text, &bounds[i]); err != nil {
			return fmt.Errorf("read the prompts after a notes ask: %w", err)
		}
		if i == 0 {
			reply = text
		}
	}
	if err = prompts.Err(); err != nil {
		return fmt.Errorf("read the prompts after a notes ask: %w", err)
	}
	var subagentEdits, noted, notedOnReply bool
	err = x.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM entries WHERE session = ? AND subagent = 1 AND kind = ? AND timestamp > ? AND timestamp < ?
			AND (text LIKE 'Edit: %' OR text LIKE 'NotebookEdit: %' OR text LIKE 'Write: %')),
		EXISTS (SELECT 1 FROM entries WHERE session = ? AND subagent = 0 AND kind = ? AND timestamp > ? AND timestamp < ? AND `+wroteNote+`),
		EXISTS (SELECT 1 FROM entries WHERE session = ? AND subagent = 0 AND kind = ? AND timestamp > ? AND timestamp < ? AND `+wroteNote+`)`,
		event.Session, transcript.KindTool, start, event.Timestamp,
		event.Session, transcript.KindTool, event.Timestamp, bounds[0],
		event.Session, transcript.KindTool, bounds[0], bounds[1]).Scan(&subagentEdits, &noted, &notedOnReply)
	if err != nil {
		return fmt.Errorf("find what followed a notes ask: %w", err)
	}
	event.Attributes["noted"] = noted
	// A typed command after the ask, such as /ele:handoff, is the user's own start, not an approval.
	event.Attributes["notedOnReply"] = notedOnReply && !strings.Contains(reply, "<command-name>")
	event.Attributes["subagentEdits"] = subagentEdits
	return nil
}

// Unknown, the second result false, until a call follows the failure: a call made before it is a sibling from the same
// response, and a cut call text hides what changed past the cut.
func (x *Index) retried(ctx context.Context, callLine string, failed string) (bool, bool, error) {
	var id int64
	var call string
	err := x.db.QueryRowContext(ctx, callQuery, callLine+"#", callLine+"$").Scan(&id, &call)
	if errors.Is(err, sql.ErrNoRows) {
		return false, false, nil
	}
	if err != nil {
		return false, false, fmt.Errorf("find the call of a tool error: %w", err)
	}
	var next string
	err = x.db.QueryRowContext(ctx, `SELECT text FROM entries WHERE source = (SELECT source FROM entries WHERE id = ?) AND kind = ? AND id > ? AND timestamp >= ? ORDER BY id LIMIT 1`, id, transcript.KindTool, id, failed).Scan(&next)
	if errors.Is(err, sql.ErrNoRows) {
		return false, false, nil
	}
	if err != nil {
		return false, false, fmt.Errorf("find the call after a failed one: %w", err)
	}
	if strings.HasSuffix(call, "…") || strings.HasSuffix(next, "…") {
		return false, false, nil
	}
	return next == call, true, nil
}
