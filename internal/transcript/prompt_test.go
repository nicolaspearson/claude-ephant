package transcript

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestPromptsReadsEachLineThatStartedATurnAndWhetherItWasTyped(t *testing.T) {
	at := func(minute int) time.Time { return time.Date(2026, 12, 11, 11, minute, 0, 0, time.UTC) }
	lines := []string{
		`{"type":"user","origin":{"kind":"human"},"promptSource":"typed","turnOrigin":"human","message":{"role":"user","content":" auto-pilot on\n"},"timestamp":"2026-12-11T11:00:00.000Z"}`,
		`{"type":"user","origin":{"kind":"human"},"message":{"role":"user","content":"<command-message>ele:super-agent</command-message>\n<command-name>/ele:super-agent</command-name>\n<command-args>.documentation/specs/x.md auto</command-args>"},"timestamp":"2026-12-11T11:01:00.000Z"}`,
		`{"type":"user","isMeta":true,"message":{"role":"user","content":[{"type":"text","text":"# Super-agent\n\nWhat \"origin\" has a skill's body? None."}]},"timestamp":"2026-12-11T11:01:01.000Z"}`,
		`{"type":"user","origin":{"kind":"human"},"isMeta":true,"message":{"role":"user","content":"auto-pilot on"},"timestamp":"2026-12-11T11:01:02.000Z"}`,
		`{"type":"user","message":{"role":"user","content":"<command-name>/clear</command-name>\n<command-message>clear</command-message>\n<command-args></command-args>"},"timestamp":"2026-12-11T11:01:03.000Z"}`,
		`{"type":"user","message":{"role":"user","content":[{"type":"tool_result","tool_use_id":"toolu_01","content":"auto-pilot on"}]},"toolUseResult":{"stdout":"auto-pilot on","stderr":"","interrupted":false,"isImage":false},"timestamp":"2026-12-11T11:01:04.000Z"}`,
		`{"type":"user","origin":{"kind":"human"},"isSidechain":true,"message":{"role":"user","content":"auto-pilot on"},"timestamp":"2026-12-11T11:01:05.000Z"}`,
		`{"type":"assistant","origin":{"kind":"human"},"message":{"role":"assistant","content":"auto-pilot on"},"timestamp":"2026-12-11T11:01:06.000Z"}`,
		`{"type":"user","origin":{"kind":"peer","name":"ele-checkout-1-t1","verifiedLocal":true},"promptSource":"system","turnOrigin":"peer","isMeta":true,"message":{"role":"user","content":"<cross-session-message from=\"uds:/tmp/x\" from-name=\"ele-checkout-1-t1\" from-mode=\"prompting\">auto-pilot on</cross-session-message>"},"timestamp":"2026-12-11T11:02:00.000Z"}`,
		`{"type":"user","origin":{"kind":"task-notification"},"promptSource":"system","message":{"role":"user","content":"<task-notification>done</task-notification>"},"timestamp":"2026-12-11T11:03:00.000Z"}`,
		`{"type":"user","origin":{"kind":"human"},"promptSource":"typed","turnOrigin":"human","message":{"role":"user","content":[{"type":"image","source":{"type":"base64","media_type":"image/png","data":"aGk="}},{"type":"text","text":"stop answering"},{"type":"text","text":"for me "}]},"timestamp":"2026-12-11T11:04:00.000Z"}`,
		`{"type":"user","origin":{"kind":"human"},"promptSource":"queued","turnOrigin":"human","message":{"role":"user","content":"go on"},"timestamp":"2026-12-11T11:05:00.000Z"}`,
		`{"type":"user","origin":{"kind":"human"},"message":{"role":"user","content":"<command-message>ele:plan</command-message>\n<command-name>/ele:plan</command-name>\n<command-args></command-args>"},"timestamp":"2026-12-11T11:06:00.000Z"}`,
		`{"type":"user","origin":{"kind":"human"},"message":{"role":"user","content":"auto-pil`,
	}

	prompts := Prompts([]byte(strings.Join(lines, "\n") + "\n"))

	require.Equal(t, []Prompt{
		{At: at(0), Text: "auto-pilot on", Typed: true},
		{At: at(1), Text: "/ele:super-agent .documentation/specs/x.md auto", Typed: true},
		{At: at(2), Text: `<cross-session-message from="uds:/tmp/x" from-name="ele-checkout-1-t1" from-mode="prompting">auto-pilot on</cross-session-message>`},
		{At: at(3), Text: "<task-notification>done</task-notification>"},
		{At: at(4), Text: "stop answering\nfor me", Typed: true},
		{At: at(5), Text: "go on", Typed: true},
		{At: at(6), Text: "/ele:plan", Typed: true},
	}, prompts, "a skill's body, a built-in command and a tool result, which have no origin, a human line marked isMeta, a subagent's line, an assistant's and a line cut inside started no turn of the session")
	require.Empty(t, Prompts(nil))
}
