package main

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/nicolaspearson/claude-ephant/internal/datadir"
	"github.com/nicolaspearson/claude-ephant/internal/dto"
	"github.com/nicolaspearson/claude-ephant/internal/ownermap"
)

const bytesPerToken = 4

func cachedShare(tokens dto.UsageTokens) string {
	input := tokens.Input + tokens.CacheWrite + tokens.CacheRead
	if input == 0 {
		return "no input"
	}
	return fmt.Sprintf("%.1f%%", float64(tokens.CacheRead)*100/float64(input))
}

func grouped(count int) string {
	digits := strconv.Itoa(count)
	for at := len(digits) - 3; at > 0; at -= 3 {
		digits = digits[:at] + "," + digits[at:]
	}
	return digits
}

func usageReport(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("usage", stderr)
	noSync := flags.Bool("no-sync", false, "read without syncing first")
	owner := flags.String("owner", "", "only this owner")
	project := flags.String("project", "", "only this project")
	since := flags.String("since", "", "only from this local day (YYYY-MM-DD) or this many days back (7d)")
	until := flags.String("until", "", "only before this local day (YYYY-MM-DD) or this many days back (7d)")
	if err := flags.Parse(args); err != nil || flags.NArg() > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	from, to, err := parseRange(*since, *until, time.Now())
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 2
	}
	dataDirectory, err := datadir.Path()
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	ownerMap, err := ownermap.Load(filepath.Join(dataDirectory, "owner-map.json"))
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	if *owner != "" && !slices.Contains(ownerMap.Owners, *owner) {
		fmt.Fprintf(stderr, "ele: unknown owner %q; owner-map.json lists %s\n", *owner, strings.Join(ownerMap.Owners, ", "))
		return 2
	}

	searchIndex, err := syncedIndex(ctx, *noSync, stderr, "these figures")
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	defer searchIndex.Close()
	report, err := searchIndex.Usage(ctx, dto.UsageQuery{Owner: *owner, Project: *project, Since: from, Until: to})
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	writeUsage(stdout, report, *owner, *project, from, to)
	return 0
}

func writeUsage(stdout io.Writer, report dto.Usage, owner string, project string, since time.Time, until time.Time) {
	scope := ""
	if owner != "" {
		scope += " for " + owner
	}
	if project != "" {
		scope += " in " + project
	}
	if !since.IsZero() {
		scope += " since " + since.Format(time.DateOnly)
	}
	if !until.IsZero() {
		scope += " before " + until.Format(time.DateOnly)
	}
	fmt.Fprintf(stdout, "%s, %s%s.\n", plural(report.Sessions, "session", "sessions"), plural(report.Prompts, "prompt", "prompts"), scope)
	if report.Sessions == 0 {
		return
	}

	table := tabwriter.NewWriter(stdout, 0, 4, 2, ' ', 0)
	if len(report.Tools) > 0 {
		fmt.Fprintln(table, "\nTool calls\tmain\tsubagents")
	}
	for _, tool := range report.Tools {
		fmt.Fprintf(table, "%s\t%d\t%d\n", tool.Name, tool.Main, tool.Subagent)
	}
	if len(report.Injections) > 0 {
		fmt.Fprintln(table, "\nInjected into context\tmain\tsubagents\t≈ tokens per session, main + subagents")
	}
	for _, injection := range report.Injections {
		tokens := "<1"
		if perSession := (injection.Main + injection.Subagent) / bytesPerToken / report.Sessions; perSession > 0 {
			tokens = strconv.Itoa(perSession)
		}
		fmt.Fprintf(table, "%s\t%s\t%s\t%s\n", injection.Name, humanBytes(int64(injection.Main)), humanBytes(int64(injection.Subagent)), tokens)
	}
	main, subagents := report.MainTokens, report.SubagentTokens
	tokensReported := main != (dto.UsageTokens{}) || subagents != (dto.UsageTokens{})
	if tokensReported {
		fmt.Fprintln(table, "\nTokens\tmain\tsubagents\tper session, main + subagents")
		for _, row := range []struct {
			main     int
			name     string
			subagent int
		}{
			{main.Input, "input, uncached", subagents.Input},
			{main.CacheWrite, "cache write", subagents.CacheWrite},
			{main.CacheRead, "cache read", subagents.CacheRead},
			{main.Output, "output", subagents.Output},
		} {
			fmt.Fprintf(table, "%s\t%s\t%s\t%s\n", row.name, grouped(row.main), grouped(row.subagent), grouped((row.main+row.subagent)/report.Sessions))
		}
	}
	if len(report.Skills) > 0 || report.NoWindow.Calls > 0 {
		fmt.Fprintln(table, "\nMain-thread model calls by skill or command run\tcalls\tcontext p25\tmedian\tp75\tinput, uncached\tcache write\tcache read\toutput")
		for _, skill := range append(slices.Clip(report.Skills), report.NoWindow) {
			if skill.Calls == 0 {
				continue
			}
			name := cmp.Or(skill.Name, "in no run")
			fmt.Fprintf(table, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", name, grouped(skill.Calls), grouped(skill.ContextLower), grouped(skill.ContextMedian), grouped(skill.ContextUpper),
				grouped(skill.Tokens.Input), grouped(skill.Tokens.CacheWrite), grouped(skill.Tokens.CacheRead), grouped(skill.Tokens.Output))
		}
	}
	if len(report.Agents) > 0 {
		fmt.Fprintln(table, "\nSubagent model calls by agent type\tmodel\teffort\tsubagents\tcalls\tinput, uncached\tcache write\tcache read\toutput")
		for _, agent := range report.Agents {
			fmt.Fprintf(table, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", cmp.Or(agent.Name, "launch not found"), cmp.Or(agent.Model, "-"), cmp.Or(agent.Effort, "-"), grouped(agent.Subagents), grouped(agent.Calls),
				grouped(agent.Tokens.Input), grouped(agent.Tokens.CacheWrite), grouped(agent.Tokens.CacheRead), grouped(agent.Tokens.Output))
		}
	}
	table.Flush()
	if len(report.Skills) > 0 || report.NoWindow.Calls > 0 {
		fmt.Fprintln(stdout, "\nA call's context is the tokens it read: uncached input, cache write and cache read.")
	}
	if len(report.Agents) > 0 {
		fmt.Fprintln(stdout, "\nA subagent call's model and effort are its own line's; its launch is the one whose agent id names the call's transcript file.")
	}
	if tokensReported {
		fmt.Fprintf(stdout, "\nInput read from cache: main %s, subagents %s.\n", cachedShare(main), cachedShare(subagents))
	}

	// Sessions are counted from prompts, so Prompts is never 0 here.
	fmt.Fprintf(stdout, "\nReplies: %d characters in %d text blocks, %d per prompt.\n", report.ReplyCharacters, report.Replies, report.ReplyCharacters/report.Prompts)
}
