package checkpoint

import (
	"fmt"
	"io"
	"time"

	"github.com/nicolaspearson/claude-ephant/internal/dto"
)

// WriteCost joins each checkpoint to the run in the session index that logged it, by its session where the line has one
// and JoinTime is off, else by its repository's project and its time, and prints by mode the medians of what each run
// cost. A line carrying a session that no run of it holds stays unjoined.
func WriteCost(w io.Writer, runs []Run, query StatsQuery) {
	bySession := map[string][]dto.Window{}
	byProject := map[string][]dto.Window{}
	for _, window := range query.Windows {
		bySession[window.Session] = append(bySession[window.Session], window)
		byProject[window.Project] = append(byProject[window.Project], window)
	}
	var bySessionJoined, byTimeJoined int
	tools, main, subagents := map[string][]float64{}, map[string][]float64{}, map[string][]float64{}
	for _, run := range runs {
		var window *dto.Window
		switch {
		case run.Session != "" && !query.JoinTime:
			if window = holding(bySession[run.Session], run.When); window != nil {
				bySessionJoined++
			}
		case query.Project != nil:
			if window = holding(byProject[query.Project(run.Repository)], run.When); window != nil {
				byTimeJoined++
			}
		}
		if window == nil {
			continue
		}
		tools[run.Mode] = append(tools[run.Mode], float64(window.ToolCalls))
		main[run.Mode] = append(main[run.Mode], float64(total(window.MainTokens)))
		subagents[run.Mode] = append(subagents[run.Mode], float64(total(window.SubagentTokens)))
	}
	unjoined := len(runs) - bySessionJoined - byTimeJoined
	fmt.Fprintf(w, "\nCost per checkpoint, from the run in the session index that logged it: %d joined by session (%s), %d by repository and time (%s), %d not joined (%s)\n",
		bySessionJoined, percent(float64(bySessionJoined), float64(len(runs))), byTimeJoined, percent(float64(byTimeJoined), float64(len(runs))), unjoined, percent(float64(unjoined), float64(len(runs))))
	if bySessionJoined+byTimeJoined == 0 {
		fmt.Fprintln(w, "  nothing joined")
		return
	}
	fmt.Fprintf(w, "%-6s %7s %23s %19s %16s\n", "mode", "joined", "main-thread tool calls", "main-thread tokens", "subagent tokens")
	for _, mode := range []string{"full", "small"} {
		if len(tools[mode]) == 0 {
			continue
		}
		fmt.Fprintf(w, "%-6s %7d %23.0f %19.0f %16.0f\n", mode, len(tools[mode]), Median(tools[mode]), Median(main[mode]), Median(subagents[mode]))
	}
	fmt.Fprintln(w, "Medians; tokens are uncached input, cache write, cache read and output together.")
}

// holding picks, of the runs holding a time, the one whose closing call came last before it, else the one opened last.
func holding(windows []dto.Window, at time.Time) *dto.Window {
	var best *dto.Window
	var bestClosing time.Time
	for i := range windows {
		window := &windows[i]
		if !window.Contains(at) {
			continue
		}
		// The line's date is cut to the second, so its own closing call, stamped in that second, can read as later.
		var closing time.Time
		for _, call := range window.Closings {
			if !call.Truncate(time.Second).After(at) && call.After(closing) {
				closing = call
			}
		}
		if best == nil || closing.After(bestClosing) || closing.Equal(bestClosing) && window.Start.After(best.Start) {
			best, bestClosing = window, closing
		}
	}
	return best
}

func total(tokens dto.UsageTokens) int {
	return tokens.Input + tokens.CacheWrite + tokens.CacheRead + tokens.Output
}
