package harness

const (
	Claude = "claude"
	Omp    = "omp"
	// Variable is set by ele's own hooks: Claude Code's hooks.json and the omp extension.
	Variable = "ELE_HARNESS"
)

// Current puts Claude Code before omp: one started from an omp shell inherits PI_SESSION_ID.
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

func SessionID(getenv func(string) string) string {
	return getenv(SessionVariable(getenv))
}

func SessionVariable(getenv func(string) string) string {
	if Current(getenv) == Omp {
		return "PI_SESSION_ID"
	}
	return "CLAUDE_CODE_SESSION_ID"
}
