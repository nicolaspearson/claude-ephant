// Package harness tells which coding agent runs ele: Claude Code or omp.
package harness

const (
	Claude = "claude"
	Omp    = "omp"
	// Variable is set by ele's own hooks: Claude Code's hooks.json and the omp extension.
	Variable = "ELE_HARNESS"
)

// Current is ELE_HARNESS when it names a harness; else Claude Code when CLAUDE_CODE_SESSION_ID is set; else omp when
// PI_SESSION_ID is set; else Claude Code. Claude Code first: one started from an omp shell inherits PI_SESSION_ID.
func Current(getenv func(string) string) string {
	switch value := getenv(Variable); {
	case value == Claude || value == Omp:
		return value
	case getenv("CLAUDE_CODE_SESSION_ID") != "":
		return Claude
	case getenv("PI_SESSION_ID") != "":
		return Omp
	}
	return Claude
}

// SessionVariable names the variable holding the running session's id.
func SessionVariable(getenv func(string) string) string {
	if Current(getenv) == Omp {
		return "PI_SESSION_ID"
	}
	return "CLAUDE_CODE_SESSION_ID"
}

// SessionID is the running session's id, empty outside a session.
func SessionID(getenv func(string) string) string {
	return getenv(SessionVariable(getenv))
}
