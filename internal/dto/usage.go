package dto

import "time"

type Usage struct {
	Agents          []UsageAgent // most calls first
	Injections      []UsageCount
	MainTokens      UsageTokens
	NoWindow        UsageSkill // the main thread's model calls in no skill's or command's window
	Prompts         int
	Replies         int
	ReplyCharacters int
	Sessions        int
	Skills          []UsageSkill // most calls first
	SubagentTokens  UsageTokens
	Tools           []UsageCount
}

// UsageAgent is the subagents' model calls of one agent type at one model and effort, each call's as its own line
// records them, and how many subagents made them. Name is empty for calls whose launch was not found.
type UsageAgent struct {
	Calls     int
	Effort    string
	Model     string
	Name      string
	Subagents int
	Tokens    UsageTokens
}

// UsageCount splits a total between the main thread and subagents: calls for a tool, bytes for an injection.
type UsageCount struct {
	Main     int
	Name     string
	Subagent int
}

// UsageTokens as the API reports them: Input excludes cache reads and writes.
type UsageTokens struct {
	CacheRead  int
	CacheWrite int
	Input      int
	Output     int
}

// UsageQuery matches everything where a field is empty or zero.
type UsageQuery struct {
	Owner   string
	Project string
	Since   time.Time
	Until   time.Time // the range stops before it
}

// UsageSkill is the main thread's model calls inside one skill's or command's windows. A call's context is the tokens
// it read: uncached input, cache write and cache read.
type UsageSkill struct {
	Calls         int
	ContextLower  int // first quartile
	ContextMedian int
	ContextUpper  int // third quartile
	Name          string
	Tokens        UsageTokens
}

// Window is one run of a skill or command in a session's main thread, as ele events --during reads it. Start is inside;
// End is outside unless EndInclusive, a run cut two hours on. MainTokens, SubagentTokens and ToolCalls are filled by
// Index.Windows only.
type Window struct {
	Closings       []time.Time // the skill's closing calls inside it
	End            time.Time
	EndInclusive   bool
	MainTokens     UsageTokens
	Project        string
	Session        string
	Skill          string
	Start          time.Time
	SubagentTokens UsageTokens
	ToolCalls      int // the main thread's
}

func (w Window) Contains(at time.Time) bool {
	return !at.Before(w.Start) && (at.Before(w.End) || w.EndInclusive && at.Equal(w.End))
}

// WindowQuery needs Skill; a zero Since or Until bounds nothing.
type WindowQuery struct {
	Since time.Time
	Skill string    // bare or with its plugin prefix
	Until time.Time // the range stops before it
}
