package index

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/nicolaspearson/claude-ephant/internal/dto"
)

// Usage counts a session only where it has a prompt.
func (x *Index) Usage(ctx context.Context, query dto.UsageQuery) (dto.Usage, error) {
	var conditions []string
	var arguments []any
	if query.Owner != "" {
		conditions = append(conditions, "owner = ?")
		arguments = append(arguments, query.Owner)
	}
	if query.Project != "" {
		conditions = append(conditions, "project = ?")
		arguments = append(arguments, query.Project)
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
	whereKind := func(kind string) string {
		return " WHERE " + strings.Join(append([]string{kind}, conditions...), " AND ")
	}
	where := func(kind string) string {
		return whereKind("kind = '" + kind + "'")
	}

	var usage dto.Usage
	err := x.db.QueryRowContext(ctx, `SELECT count(*), count(DISTINCT session) FROM entries`+whereKind("kind IN "+promptKinds), arguments...).Scan(&usage.Prompts, &usage.Sessions)
	if err != nil {
		return dto.Usage{}, fmt.Errorf("count prompts: %w", err)
	}
	err = x.db.QueryRowContext(ctx, `SELECT count(*), coalesce(sum(json_extract(attributes, '$.characters')), 0) FROM events`+where("reply"), arguments...).Scan(&usage.Replies, &usage.ReplyCharacters)
	if err != nil {
		return dto.Usage{}, fmt.Errorf("count replies: %w", err)
	}
	rows, err := x.db.QueryContext(ctx, `SELECT subagent, sum(json_extract(attributes, '$.input')), sum(json_extract(attributes, '$.cacheWrite')), sum(json_extract(attributes, '$.cacheRead')), sum(json_extract(attributes, '$.output')) FROM events`+where("tokens")+` GROUP BY subagent`, arguments...)
	if err != nil {
		return dto.Usage{}, fmt.Errorf("count tokens: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var subagent bool
		var tokens dto.UsageTokens
		if err = rows.Scan(&subagent, &tokens.Input, &tokens.CacheWrite, &tokens.CacheRead, &tokens.Output); err != nil {
			return dto.Usage{}, fmt.Errorf("count tokens: %w", err)
		}
		if subagent {
			usage.SubagentTokens = tokens
		} else {
			usage.MainTokens = tokens
		}
	}
	if err = rows.Err(); err != nil {
		return dto.Usage{}, fmt.Errorf("count tokens: %w", err)
	}
	if usage.Tools, err = x.usageCounts(ctx, `SELECT substr(text, 1, instr(text, ':') - 1) AS name, sum(subagent = 0) AS main, sum(subagent = 1) AS subagents FROM entries`+where("tool")+` GROUP BY name`, arguments); err != nil {
		return dto.Usage{}, fmt.Errorf("count tool calls: %w", err)
	}
	if usage.Injections, err = x.usageCounts(ctx, `SELECT name, sum(iif(subagent = 0, json_extract(attributes, '$.bytes'), 0)) AS main, sum(iif(subagent = 1, json_extract(attributes, '$.bytes'), 0)) AS subagents FROM events`+where("injection")+` GROUP BY name`, arguments); err != nil {
		return dto.Usage{}, fmt.Errorf("count injections: %w", err)
	}
	if usage.Skills, usage.NoWindow, err = x.usageBySkill(ctx, query, " AND "+strings.Join(append([]string{"subagent = 0"}, conditions...), " AND "), arguments); err != nil {
		return dto.Usage{}, fmt.Errorf("count model calls by skill: %w", err)
	}
	return usage, nil
}

// usageBySkill puts each main-thread model call in the skill or command run holding it, or in none.
func (x *Index) usageBySkill(ctx context.Context, query dto.UsageQuery, conditions string, arguments []any) ([]dto.UsageSkill, dto.UsageSkill, error) {
	runs, err := x.sessionWindows(ctx, windowScope{owner: query.Owner, project: query.Project, since: query.Since, until: query.Until})
	if err != nil {
		return nil, dto.UsageSkill{}, err
	}
	rows, err := x.db.QueryContext(ctx, tokensSelect+conditions, arguments...)
	if err != nil {
		return nil, dto.UsageSkill{}, err
	}
	defer rows.Close()
	contexts := map[string][]int{}
	sums := map[string]dto.UsageTokens{}
	for rows.Next() {
		var session, timestamp string
		var subagent bool
		var tokens dto.UsageTokens
		if err = rows.Scan(&session, &timestamp, &subagent, &tokens.Input, &tokens.CacheWrite, &tokens.CacheRead, &tokens.Output); err != nil {
			return nil, dto.UsageSkill{}, err
		}
		skill := ""
		if at, parseErr := time.Parse(time.RFC3339Nano, timestamp); parseErr == nil {
			if i := windowAt(runs[session], at); i >= 0 {
				skill = runs[session][i].Skill
			}
		}
		contexts[skill] = append(contexts[skill], tokens.Input+tokens.CacheWrite+tokens.CacheRead)
		sums[skill] = addTokens(sums[skill], tokens)
	}
	if err = rows.Err(); err != nil {
		return nil, dto.UsageSkill{}, err
	}
	var skills []dto.UsageSkill
	var none dto.UsageSkill
	for name, values := range contexts {
		slices.Sort(values)
		skill := dto.UsageSkill{Calls: len(values), ContextLower: quantile(values, 0.25), ContextMedian: quantile(values, 0.5), ContextUpper: quantile(values, 0.75), Name: name, Tokens: sums[name]}
		if name == "" {
			none = skill
			continue
		}
		skills = append(skills, skill)
	}
	slices.SortFunc(skills, func(left dto.UsageSkill, right dto.UsageSkill) int {
		return cmp.Or(right.Calls-left.Calls, strings.Compare(left.Name, right.Name))
	})
	return skills, none, nil
}

func (x *Index) usageCounts(ctx context.Context, selected string, arguments []any) ([]dto.UsageCount, error) {
	rows, err := x.db.QueryContext(ctx, selected+` ORDER BY main + subagents DESC, name`, arguments...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var counts []dto.UsageCount
	for rows.Next() {
		var count dto.UsageCount
		if err = rows.Scan(&count.Name, &count.Main, &count.Subagent); err != nil {
			return nil, err
		}
		counts = append(counts, count)
	}
	return counts, rows.Err()
}
