package harness

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCurrentPrefersTheHooksNameThenClaudeCodesSessionThenOmps(t *testing.T) {
	for name, test := range map[string]struct {
		environment map[string]string
		harness     string
		session     string
	}{
		"the hooks' name wins":         {map[string]string{Variable: Omp, "CLAUDE_CODE_SESSION_ID": "c", "PI_SESSION_ID": "p"}, Omp, "p"},
		"claude code inside omp shell": {map[string]string{"CLAUDE_CODE_SESSION_ID": "c", "PI_SESSION_ID": "p"}, Claude, "c"},
		"omp alone":                    {map[string]string{"PI_SESSION_ID": "p"}, Omp, "p"},
		"an unknown name is ignored":   {map[string]string{Variable: "codex", "PI_SESSION_ID": "p"}, Omp, "p"},
		"nothing set":                  {map[string]string{}, Claude, ""},
	} {
		getenv := func(key string) string { return test.environment[key] }
		require.Equal(t, test.harness, Current(getenv), name)
		require.Equal(t, test.session, SessionID(getenv), name)
	}
}
