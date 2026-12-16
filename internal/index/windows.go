package index

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/nicolaspearson/claude-ephant/internal/dto"
	"github.com/nicolaspearson/claude-ephant/internal/transcript"
)

// A run lasts at most this long after its opening.
const runSpan = 2 * time.Hour

// A checkpoint's freeze: a later checkpoint in a session runs on the skill already loaded, with no call of its own, so
// its first freeze opens its run.
const startFreeze = "ele checkpoint freeze"

const (
	itemOpener = iota
	itemPrompt
	itemCall
)

type timelineItem struct {
	at      time.Time
	freeze  bool // an opener that is checkpoint's freeze, not a skill call or typed command
	kind    int
	project string
	skill   string // an opener's, its plugin prefix dropped
	start   bool   // a freeze whose stored text shows --start
	text    string // a call's
}

type windowScope struct {
	owner   string
	project string
	session string
	since   time.Time
	until   time.Time
}

// Windows returns a skill's runs, read two hours past each end of the range so a run crossing either end is whole, each
// with the main thread's tool calls and the tokens of the model calls inside it.
func (x *Index) Windows(ctx context.Context, query dto.WindowQuery) ([]dto.Window, error) {
	scope := windowScope{since: query.Since, until: query.Until}
	bySession, err := x.sessionWindows(ctx, scope)
	if err != nil {
		return nil, err
	}
	skill := skillName(query.Skill)
	for session, windows := range bySession {
		bySession[session] = slices.DeleteFunc(windows, func(window dto.Window) bool { return window.Skill != skill })
	}
	conditions, arguments := scope.conditions()
	err = x.eachInWindow(ctx, `SELECT session, timestamp, 0, 0, 0, 0, 0 FROM entries WHERE subagent = 0 AND kind = '`+transcript.KindTool+`'`+conditions, arguments, bySession,
		func(window *dto.Window, _ bool, _ dto.UsageTokens) { window.ToolCalls++ })
	if err != nil {
		return nil, fmt.Errorf("count a run's tool calls: %w", err)
	}
	err = x.eachInWindow(ctx, tokensSelect+conditions, arguments, bySession, func(window *dto.Window, subagent bool, tokens dto.UsageTokens) {
		if subagent {
			window.SubagentTokens = addTokens(window.SubagentTokens, tokens)
		} else {
			window.MainTokens = addTokens(window.MainTokens, tokens)
		}
	})
	if err != nil {
		return nil, fmt.Errorf("count a run's tokens: %w", err)
	}
	var windows []dto.Window
	for _, session := range bySession {
		windows = append(windows, session...)
	}
	slices.SortFunc(windows, func(left dto.Window, right dto.Window) int {
		return cmp.Or(left.Start.Compare(right.Start), strings.Compare(left.Session, right.Session))
	})
	return windows, nil
}

const tokensSelect = `SELECT session, timestamp, subagent, coalesce(json_extract(attributes, '$.input'), 0), coalesce(json_extract(attributes, '$.cacheWrite'), 0),
	coalesce(json_extract(attributes, '$.cacheRead'), 0), coalesce(json_extract(attributes, '$.output'), 0) FROM events WHERE kind = '` + transcript.EventTokens + `'`

func addTokens(total dto.UsageTokens, tokens dto.UsageTokens) dto.UsageTokens {
	return dto.UsageTokens{CacheRead: total.CacheRead + tokens.CacheRead, CacheWrite: total.CacheWrite + tokens.CacheWrite, Input: total.Input + tokens.Input, Output: total.Output + tokens.Output}
}

// conditions bound rows by owner, project, session and range, the range widened by a run's span each way, for a run
// open at the range's start and the calls that end one open at its end.
func (s windowScope) conditions() (string, []any) {
	var conditions []string
	var arguments []any
	for _, filter := range []struct{ column, value string }{{"owner", s.owner}, {"project", s.project}, {"session", s.session}} {
		if filter.value != "" {
			conditions = append(conditions, filter.column+" = ?")
			arguments = append(arguments, filter.value)
		}
	}
	if !s.since.IsZero() {
		condition, sinceArguments := sinceCondition("timestamp", s.since.Add(-runSpan))
		conditions = append(conditions, condition)
		arguments = append(arguments, sinceArguments...)
	}
	if !s.until.IsZero() {
		condition, untilArguments := untilCondition("timestamp", s.until.Add(runSpan))
		conditions = append(conditions, condition)
		arguments = append(arguments, untilArguments...)
	}
	if len(conditions) == 0 {
		return "", nil
	}
	return " AND " + strings.Join(conditions, " AND "), arguments
}

// eachInWindow calls found for each row inside one of its session's windows; a row's timestamp it cannot read is in none.
func (x *Index) eachInWindow(ctx context.Context, selected string, arguments []any, bySession map[string][]dto.Window, found func(window *dto.Window, subagent bool, tokens dto.UsageTokens)) error {
	rows, err := x.db.QueryContext(ctx, selected, arguments...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var session, timestamp string
		var subagent bool
		var tokens dto.UsageTokens
		if err = rows.Scan(&session, &timestamp, &subagent, &tokens.Input, &tokens.CacheWrite, &tokens.CacheRead, &tokens.Output); err != nil {
			return err
		}
		windows := bySession[session]
		if len(windows) == 0 {
			continue
		}
		at, parseErr := time.Parse(time.RFC3339Nano, timestamp)
		if parseErr != nil {
			continue
		}
		if i := windowAt(windows, at); i >= 0 {
			found(&windows[i], subagent, tokens)
		}
	}
	return rows.Err()
}

// windowAt finds the window holding a time in windows sorted by start. A skill's runs never overlap, and another
// skill's opening ends a run, so only runs opened at the same instant can share a time, and the look back stops at the
// first run opened earlier than those.
func windowAt(windows []dto.Window, at time.Time) int {
	after, _ := slices.BinarySearchFunc(windows, at, func(window dto.Window, at time.Time) int {
		if window.Start.After(at) {
			return 1
		}
		return -1
	})
	for i := after - 1; i >= 0; i-- {
		if windows[i].Contains(at) {
			return i
		}
		if windows[i].Start.Before(windows[after-1].Start) {
			break
		}
	}
	return -1
}

// sessionWindows reads every skill's and command's runs per session, each session's sorted by start.
func (x *Index) sessionWindows(ctx context.Context, scope windowScope) (map[string][]dto.Window, error) {
	conditions, arguments := scope.conditions()
	calls := []string{startFreeze}
	for _, skillCalls := range closingCalls {
		for _, call := range skillCalls {
			if !slices.Contains(calls, call) {
				calls = append(calls, call)
			}
		}
	}
	callArguments := make([]any, len(calls))
	for i, call := range calls {
		callArguments[i] = call
	}
	selected := `SELECT session, timestamp, ` + fmt.Sprint(itemOpener) + `, name, project FROM events WHERE subagent = 0 AND kind IN ('` + transcript.EventCommand + `', '` + transcript.EventSkill + `')` + conditions + `
		UNION ALL SELECT session, timestamp, ` + fmt.Sprint(itemPrompt) + `, '', project FROM entries WHERE subagent = 0 AND kind IN ` + promptKinds + conditions + `
		UNION ALL SELECT session, timestamp, ` + fmt.Sprint(itemCall) + `, text, project FROM entries WHERE subagent = 0 AND kind = '` + transcript.KindTool + `' AND text LIKE 'Bash: %'
			AND (` + strings.Repeat("instr(text, ?) > 0 OR ", len(calls)) + `0)` + conditions + `
		ORDER BY session, timestamp`
	rows, err := x.db.QueryContext(ctx, selected, slices.Concat(arguments, arguments, callArguments, arguments)...)
	if err != nil {
		return nil, fmt.Errorf("read skill runs: %w", err)
	}
	defer rows.Close()
	bySession := map[string][]dto.Window{}
	var session string
	var items []timelineItem
	flush := func() {
		if len(items) > 0 {
			// Stamps of mixed precision sort out of order as text.
			slices.SortStableFunc(items, func(left timelineItem, right timelineItem) int { return left.at.Compare(right.at) })
			bySession[session] = runWindows(session, items)
		}
		items = items[:0]
	}
	for rows.Next() {
		var rowSession, timestamp, text, project string
		var kind int
		if err = rows.Scan(&rowSession, &timestamp, &kind, &text, &project); err != nil {
			return nil, fmt.Errorf("read skill runs: %w", err)
		}
		if rowSession != session {
			flush()
			session = rowSession
		}
		at, parseErr := time.Parse(time.RFC3339Nano, timestamp)
		if parseErr != nil {
			continue
		}
		item := timelineItem{at: at, kind: kind, project: project}
		switch {
		case kind == itemOpener:
			item.skill = skillName(text)
		case kind == itemCall && startsCheckpoint(text):
			item.kind, item.skill, item.freeze, item.start = itemOpener, "checkpoint", true, passesStart(text)
		case kind == itemCall:
			item.text = text
		}
		items = append(items, item)
	}
	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("read skill runs: %w", err)
	}
	flush()
	return bySession, nil
}

func skillName(name string) string {
	return name[strings.LastIndex(name, ":")+1:]
}

// startsCheckpoint reads a freeze as starting a run where its stored text, cut at 300 characters, passes --start, or
// was cut before the separator --start comes ahead of, so a long shell prefix hides no run.
func startsCheckpoint(text string) bool {
	at := strings.Index(text, startFreeze)
	return at >= 0 && (passesStart(text) || strings.HasSuffix(text, "…") && !strings.Contains(text[at:], " -- "))
}

func passesStart(text string) bool {
	at := strings.Index(text, startFreeze)
	return at >= 0 && strings.Contains(text[at:], "--start")
}

func closingCall(skill string, item timelineItem) bool {
	return item.kind == itemCall && slices.ContainsFunc(closingCalls[skill], func(call string) bool { return strings.Contains(item.text, call) })
}

// runWindows works out each opening's run, as far as another skill's opening, a prompt that closes it or its span, then
// joins a skill's overlapping runs. A run's own closing call, before the next opening of its skill that starts a run,
// makes the next prompt close it; with none within its span, any prompt does. An opening inside a run that has made its
// closing call starts a run of its own, so two checkpoints in a session are two runs.
func runWindows(session string, items []timelineItem) []dto.Window {
	var opened []dto.Window
	for i, opener := range items {
		if opener.kind != itemOpener {
			continue
		}
		limit := opener.at.Add(runSpan)
		// A freeze joins the run, as its first freeze or another repository's, unless the run has logged, or the freeze
		// passes --start after a prompt that followed the run's last freeze: a checkpoint that never logged.
		var reopened time.Time
		froze, prompted, logged := opener.freeze, false, false
		for _, item := range items[i+1:] {
			if !item.at.After(opener.at) {
				continue
			}
			logged = logged || closingCall(opener.skill, item)
			if item.kind == itemPrompt && froze {
				prompted = true
			}
			if item.kind != itemOpener || item.skill != opener.skill {
				continue
			}
			if !item.freeze || logged || item.start && froze && prompted {
				reopened = item.at
				break
			}
			froze, prompted = true, false
		}
		// A later run's closing call is not this one's.
		var closings []time.Time
		for _, item := range items[i+1:] {
			if item.at.After(opener.at) && (reopened.IsZero() || !item.at.After(reopened)) && closingCall(opener.skill, item) {
				closings = append(closings, item.at)
			}
		}
		closesWithin := slices.ContainsFunc(closings, func(at time.Time) bool { return !at.After(limit) })
		window := dto.Window{End: limit, EndInclusive: true, Project: opener.project, Session: session, Skill: opener.skill, Start: opener.at}
		for _, item := range items[i+1:] {
			if !item.at.After(opener.at) {
				continue
			}
			if item.at.After(limit) {
				break
			}
			closes := item.kind == itemOpener && item.skill != opener.skill
			if item.kind == itemPrompt {
				closes = len(closingCalls[opener.skill]) == 0 || !closesWithin || slices.ContainsFunc(closings, item.at.After)
			}
			if closes {
				window.End, window.EndInclusive = item.at, false
				break
			}
		}
		opened = append(opened, window)
	}
	slices.SortStableFunc(opened, func(left dto.Window, right dto.Window) int {
		return cmp.Or(strings.Compare(left.Skill, right.Skill), left.Start.Compare(right.Start))
	})
	var runs []dto.Window
	for _, window := range opened {
		last := len(runs) - 1
		if last < 0 || runs[last].Skill != window.Skill || !runs[last].Contains(window.Start) {
			runs = append(runs, window)
			continue
		}
		if slices.ContainsFunc(items, func(item timelineItem) bool {
			return closingCall(window.Skill, item) && !item.at.Before(runs[last].Start) && item.at.Before(window.Start)
		}) {
			runs[last].End, runs[last].EndInclusive = window.Start, false
			runs = append(runs, window)
			continue
		}
		if window.End.After(runs[last].End) || window.End.Equal(runs[last].End) && window.EndInclusive {
			runs[last].End, runs[last].EndInclusive = window.End, window.EndInclusive
		}
	}
	for i := range runs {
		for _, item := range items {
			if closingCall(runs[i].Skill, item) && runs[i].Contains(item.at) {
				runs[i].Closings = append(runs[i].Closings, item.at)
			}
		}
	}
	slices.SortFunc(runs, func(left dto.Window, right dto.Window) int { return left.Start.Compare(right.Start) })
	return runs
}

// quantile interpolates between the two nearest of sorted values, so the median of an even count is the mean of the
// middle two.
func quantile(sorted []int, fraction float64) int {
	if len(sorted) == 0 {
		return 0
	}
	position := fraction * float64(len(sorted)-1)
	below := int(math.Floor(position))
	above := min(below+1, len(sorted)-1)
	return int(math.Round(float64(sorted[below]) + (position-float64(below))*float64(sorted[above]-sorted[below])))
}
