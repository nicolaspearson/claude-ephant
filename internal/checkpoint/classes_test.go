package checkpoint

import (
	"bytes"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestWriteClassesKeepsOnlyTheProjectAndTheWindow(t *testing.T) {
	loggedAt := func(repository string, date time.Time) string {
		return strings.Replace(statsRecord(`"repository":"`+repository+`",`, "["+classFinding("review", "ordering", "change", "", "")+"]", "full"), statsNow.Format(time.RFC3339), date.Format(time.RFC3339), 1)
	}
	logPath := writeStatsLog(t,
		loggedAt("/w/gateway", statsNow),
		loggedAt("/w/other", statsNow),
		loggedAt("/w/other", statsNow),
		loggedAt("/w/gateway", statsNow.AddDate(0, 0, -10)),
		loggedAt("/w/gateway", statsNow.AddDate(0, 0, 1)),
	)
	var output bytes.Buffer

	require.NoError(t, WriteClasses(&output, logPath, StatsQuery{
		Project:     filepath.Base,
		ProjectOnly: "gateway",
		Since:       statsNow.AddDate(0, 0, -5),
		Until:       statsNow.AddDate(0, 0, 1),
	}))

	require.True(t, strings.HasPrefix(output.String(), "Since 2026-10-15, before 2026-10-21, project gateway: 1 checkpoint logged (full 1, small 0).\n"), output.String())
	require.Contains(t, output.String(), "\nordering: 1 finding\n", output.String())
}

func TestWriteClassesPlacesByCategoryAndAGateFindingByItsKindAlone(t *testing.T) {
	full := []string{
		classFinding("review", "ordering", "change", "", ""),
		classFinding("review", "formatting", "earlier", "", ""),
		classFinding("rereview", "lint", "fix", "", ""),
		classFinding("review", "naming", "change", "", ""),
		classFinding("gate", "other", "change", "lint", "lint"),
		classFinding("gate", "other", "change", "fmt", "format"),
		classFinding("gate", "lint", "change", "go", "test"),
		classFinding("gate", "ordering", "change", "lint", ""),
		classFinding("gate", "lint", "change", "ele plan check .documentation/plans/a.md", ""),
	}
	logPath := writeStatsLog(t,
		statsRecord(``, "["+strings.Join(full, ",")+"]", "full"),
		statsRecord(``, "["+classFinding("review", "ordering", "change", "", "")+"]", "small"),
		statsReview("mr", `{"excluded":0,"minor":0,"raised":0}`, "["+strings.Replace(statsReviewFinding("bugs", "confirmed", "raw"), `"category":"x"`, `"category":"ordering"`, 1)+"]"),
	)
	var output bytes.Buffer

	require.NoError(t, WriteClasses(&output, logPath, StatsQuery{Since: statsNow.AddDate(0, 0, -30)}))

	require.Equal(t, `Since 2026-09-20: 2 checkpoints logged (full 1, small 1).

Classes: a finding is placed by its category, a gate finding with a kind by its check's kind
  format and wrap  category formatting, gate kind format
  lint             category lint, gate kind lint
  ordering         category ordering
  none             every other category; every other gate kind; ele plan check

format and wrap: 2 findings
  stage   gate 1, mutation 0, rereview 0, review 1, user 0
  origin  change 1, earlier 1, fix 0
  mode    full 2, small 0
lint: 2 findings
  stage   gate 1, mutation 0, rereview 1, review 0, user 0
  origin  change 1, earlier 0, fix 1
  mode    full 2, small 0
ordering: 2 findings
  stage   gate 0, mutation 0, rereview 0, review 2, user 0
  origin  change 2, earlier 0, fix 0
  mode    full 1, small 1
none: 3 findings
Unplaced: 1 gate finding with no kind, logged before ele checkpoint log wrote one or by a skill older than log rules 4
`, output.String())
}

func classFinding(stage string, category string, origin string, check string, kind string) string {
	extra := ""
	if check != "" {
		extra = fmt.Sprintf(`"check":%q,`, check)
	}
	if kind != "" {
		extra += fmt.Sprintf(`"kind":%q,`, kind)
	}
	source := "bugs"
	if stage == "gate" {
		source = gateSource
	}
	return fmt.Sprintf(`{"category":%q,%s"origin":%q,"source":%q,"stage":%q,"summary":"s","verdict":"fixed"}`, category, extra, origin, source, stage)
}
