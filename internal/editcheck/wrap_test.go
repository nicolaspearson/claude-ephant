package editcheck

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// Ten prose lines of 68 columns: a cut of 68 and a width of 70.
var wrapped = "# Title\n\n" + strings.Repeat(proseOf(68)+"\n", 10)

func TestWrapCarriesACodeSpanOpenFromTheLineAbove(t *testing.T) {
	result := wrapAdded(t, proseOf(41)+" with `an open\nends` and `another span`\n")
	require.Equal(t, []string{`a.md:14: line could take "ends` + "`" + `" from the next line within 68 columns.`}, texts(result.Findings))
}

func TestWrapCountsNoCarriageReturnAsAColumn(t *testing.T) {
	require.Empty(t, wrapAdded(t, proseOf(70)+"\r\n").Findings)
}

func TestWrapGivesNoHintForAFileNewSinceHead(t *testing.T) {
	root := repository(t, map[string]string{})
	writeText(t, root, "a.md", "short\n"+strings.Repeat(proseOf(90)+"\n", 3))

	result := wrapRun(t, root, "a.md")
	require.Empty(t, result.Findings)
	require.Equal(t, []CheckRun{{Files: []string{"a.md"}, Name: CheckWrap, Status: Read}}, result.Checks)
}

func TestWrapGivesNoHintInAFileOfShortLines(t *testing.T) {
	head := "# Tool\n\nA small tool.\n\n- fix a bug\n- add a flag\n"
	root := repository(t, map[string]string{"a.md": head})
	writeText(t, root, "a.md", head+"- "+proseOf(74)+"\n")

	require.Empty(t, wrapRun(t, root, "a.md").Findings)
}

func TestWrapGivesNoHintInAFileWiderThan100(t *testing.T) {
	wide := proseOf(106) + "\n"
	root := repository(t, map[string]string{"a.md": strings.Repeat(wide, 10)})
	writeText(t, root, "a.md", strings.Repeat(wide, 10)+"\n"+proseOf(150)+"\nshort\nalpha beta\n")

	require.Empty(t, wrapRun(t, root, "a.md").Findings)
}

func TestWrapHintsALongAddedLine(t *testing.T) {
	root := repository(t, map[string]string{"a.md": wrapped})
	writeText(t, root, "a.md", wrapped+"\n"+proseOf(76)+"\n")
	writeText(t, root, "b.go", "package b\n")

	result := wrapRun(t, root, "a.md", "b.go")
	require.Equal(t, []string{"a.md:14: line runs to 76 columns, past the file's 70."}, texts(result.Findings))
	require.Equal(t, []CheckRun{{Files: []string{"a.md"}, Name: CheckWrap, Status: Read}}, result.Checks)
	hint, _ := Hint([]Result{result})
	require.Contains(t, hint, "- wrap: a.md:14: line runs to 76 columns, past the file's 70.")
}

func TestWrapHintsARaggedLine(t *testing.T) {
	result := wrapAdded(t, "short line\n`code span` beta\n")
	require.Equal(t, []string{"a.md:14: line could take \"`code span`\" from the next line within 68 columns."}, texts(result.Findings))
}

func TestWrapHintsOnlyARaggedLineAtAnEdit(t *testing.T) {
	head := wrapped + "\nshort tail\nalpha beta\n\nhead line\n"
	root := repository(t, map[string]string{"a.md": head})
	writeText(t, root, "a.md", head+"alpha beta\n")

	result := wrapRun(t, root, "a.md")
	require.Equal(t, []string{`a.md:17: line could take "alpha" from the next line within 68 columns.`}, texts(result.Findings), "line 14 is ragged but untouched; line 17 is untouched but the line after it was added")
}

func TestWrapLeavesALineThatCannotTakeTheNextAlone(t *testing.T) {
	for name, added := range map[string]string{
		"a code span too long to take":   "some text with a few words\n`a code span far too long to fit on this line`\n",
		"a hard break before a CRLF":     "short line  \r\nalpha beta\r\n",
		"a hard break by backslash":      "short line\\\nalpha beta\n",
		"a hard break by br":             "short line<br>\nalpha beta\n",
		"a hard break by two spaces":     "short line  \nalpha beta\n",
		"a line close to the cut":        proseOf(61) + "\nzeta\n",
		"a link too long to take":        "some text with a few words\n[a link text](https://example.com/a/far/longer/path)\n",
		"a new list item":                "- short item\n- alpha beta\n",
		"a new numbered item":            "1. short item\n2. alpha beta\n",
		"a paragraph ended by a blank":   "short line\n\nalpha beta\n",
		"the next word too long to take": "some text with a few words\n" + strings.Repeat("x", 45) + "\n",
	} {
		t.Run(name, func(t *testing.T) {
			require.Empty(t, wrapAdded(t, added).Findings)
		})
	}
}

func TestWrapLeavesALongLineAlreadyAtHeadAlone(t *testing.T) {
	head := wrapped + "\n" + proseOf(86) + "\n"
	root := repository(t, map[string]string{"a.md": head})
	writeText(t, root, "a.md", head+"\nshort added\n")

	require.Empty(t, wrapRun(t, root, "a.md").Findings)
}

func TestWrapLeavesOutLinesThatAreNotProse(t *testing.T) {
	long := proseOf(80)
	for name, added := range map[string]string{
		"a code block":       "```sh\n" + long + "\n```\n",
		"a heading":          "## " + long + "\n",
		"a line of one link": "- [a link text](https://example.com/" + strings.Repeat("a", 70) + ")\n",
		"a link definition":  "[label]: https://example.com/" + strings.Repeat("a", 70) + "\n",
		"a quote":            "> " + long + "\n",
		"a setext heading":   "Title " + proseOf(80) + "\n===\n",
		"a table":            "| a | " + long + " |\n",
		"an HTML comment":    "<!--\n" + long + "\n-->\n",
	} {
		t.Run(name, func(t *testing.T) {
			require.Empty(t, wrapAdded(t, added).Findings)
		})
	}
}

func TestWrapStopsAtTheCallsDeadline(t *testing.T) {
	root := repository(t, map[string]string{"a.md": wrapped})
	writeText(t, root, "a.md", wrapped+"\n"+proseOf(76)+"\n")

	result := Run(context.Background(), withEntries(t, root, []string{CheckWrap}, []string{"a.md"}), time.Now().Add(-time.Second))
	require.Empty(t, result.Findings)
	require.Equal(t, []CheckRun{{Files: []string{"a.md"}, Name: CheckWrap, Status: CutShort}}, result.Checks)
}

func TestWrapWidthSetsTheLongestTenthAside(t *testing.T) {
	head := "---\nkind: " + proseOf(121) + "\ncreated: " + proseOf(121) + "\n---\n\n" + wrapped + "\n" + proseOf(86) + "\n"
	root := repository(t, map[string]string{"a.md": head})
	writeText(t, root, "a.md", head+"\n"+proseOf(71)+"\n")

	require.Equal(t, []string{"a.md:21: line runs to 71 columns, past the file's 70."}, texts(wrapRun(t, root, "a.md").Findings))
}

// A trailing space would not count as a column.
func proseOf(width int) string {
	text := strings.Repeat("abcd ", width/5+1)[:width]
	if strings.HasSuffix(text, " ") {
		text = text[:width-1] + "x"
	}
	return text
}

func wrapAdded(t *testing.T, added string) Result {
	t.Helper()
	root := repository(t, map[string]string{"a.md": wrapped})
	writeText(t, root, "a.md", wrapped+"\n"+added)
	return wrapRun(t, root, "a.md")
}

func wrapRun(t *testing.T, root string, files ...string) Result {
	t.Helper()
	return Run(context.Background(), withEntries(t, root, []string{CheckWrap}, files), time.Now().Add(CallLimit))
}
