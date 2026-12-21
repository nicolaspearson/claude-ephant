package skilllint

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	goodSections  = "---\nname: good\ndescription: Do a thing. Use when asked.\n---\n\n## 1. Scope\n\n## 2. Gather\n\n## 3. Review\n"
	otherSections = "---\nname: other\ndescription: Do a thing. Use when asked.\n---\n\n## 0. Known\n\n## 10. Report\n"
)

func TestCheckSections(t *testing.T) {
	const declared = "§ numbers below are `good/SKILL.md`'s.\n\n"
	tests := []struct {
		content  string
		name     string
		path     string
		problems []string
	}{
		{name: "SKILL.md span before the number", path: "skills/good/references/guide.md", content: declared + "one `SKILL.md` §2 read.\n"},
		{name: "and pair", path: "skills/good/SKILL.md", content: goodSections + "§1 and §3.\n"},
		{name: "and pair split across lines", path: "skills/good/SKILL.md", content: goodSections + "other's §0 and\n§10.\n"},
		{name: "bare", path: "skills/good/SKILL.md", content: goodSections + "Run §2.\n"},
		{name: "bare past the last heading", path: "skills/good/SKILL.md", content: goodSections + "Run §4.\n", problems: []string{"SKILL.md:11: §4 is not a `## 4.` heading in SKILL.md"}},
		{name: "code span not paired across a blank line", path: "skills/good/SKILL.md", content: goodSections + "a `b\n\nc §9 and `d` e\n", problems: []string{"§9 is not"}},
		{name: "code span not paired across a line of spaces", path: "skills/good/SKILL.md", content: goodSections + "a `b\n  \nc §9 and `d` e\n", problems: []string{"§9 is not"}},
		{name: "code span wrapped across lines", path: "skills/good/SKILL.md", content: goodSections + "a `b\nc` then §9 and `d` e\n", problems: []string{"SKILL.md:12: §9 is not"}},
		{name: "cross-skill capitalised with a list", path: "skills/good/SKILL.md", content: goodSections + "Other's §0 and §10.\n"},
		{name: "cross-skill possessive", path: "skills/good/SKILL.md", content: goodSections + "as ticket other's §10 says.\n"},
		{name: "cross-skill possessive split across lines", path: "skills/good/SKILL.md", content: goodSections + "as other's\n§10 says.\n"},
		{name: "cross-skill split across lines", path: "skills/good/SKILL.md", content: goodSections + "as other\n§10 says.\n"},
		{name: "cross-skill stale", path: "skills/good/SKILL.md", content: goodSections + "other's §2.\n", problems: []string{"§2 is not a `## 2.` heading in other/SKILL.md"}},
		{name: "cross-skill without a possessive", path: "skills/good/SKILL.md", content: goodSections + "as other §10 says.\n"},
		{name: "declaration", path: "skills/good/references/guide.md", content: declared + "Run §3.\n"},
		{name: "declaration in a fence is not read", path: "skills/good/references/guide.md", content: "```\n§ numbers below are `good/SKILL.md`'s.\n```\nRun §3.\n", problems: []string{"guide.md:4: §3: the file has no numbered headings"}},
		{name: "declaration missing", path: "skills/good/references/guide.md", content: "Run §3.\n", problems: []string{"guide.md:1: §3: the file has no numbered headings and no"}},
		{name: "declaration naming another skill", path: "skills/good/references/guide.md", content: "§ numbers below are `other/SKILL.md`'s.\n\nRun §10.\n"},
		{name: "declaration naming no skill", path: "skills/good/references/guide.md", content: "§ numbers below are `gone/SKILL.md`'s.\n\nRun §3.\n", problems: []string{"guide.md:1: declares `gone/SKILL.md`, which is not a skill"}},
		{name: "declaration wrapped after other text", path: "skills/good/references/guide.md", content: "Each item is one run; § numbers\nbelow are `good/SKILL.md`'s. A batch follows.\n\nRun §3.\n"},
		{name: "declared stale number", path: "skills/good/references/guide.md", content: declared + "Run §9.\n", problems: []string{"guide.md:3: §9 is not a `## 9.` heading in good/SKILL.md"}},
		{name: "en-dash range", path: "skills/good/SKILL.md", content: goodSections + "outside §2–§5.\n", problems: []string{"§4 is not", "§5 is not"}},
		{name: "fence and code span not read", path: "skills/good/SKILL.md", content: goodSections + "```\n§9\n```\nthe `§9 is done when` line\n"},
		{name: "fence under a nested list item not read", path: "skills/good/SKILL.md", content: goodSections + "- a\n  - b\n\n    ```\n    §9\n    ```\n"},
		{name: "heading containing a section number", path: "skills/good/references/guide.md", content: declared + "## §2: one question\n"},
		{name: "heading containing a section number is not a numbered heading", path: "skills/good/references/guide.md", content: "## §2: one question\n", problems: []string{"§2: the file has no numbered headings"}},
		{name: "list", path: "skills/good/SKILL.md", content: goodSections + "§1, §2 and Stopping early.\n"},
		{name: "list holding a stale number", path: "skills/good/SKILL.md", content: goodSections + "§1, §7 and §2.\n", problems: []string{"§7 is not"}},
		{name: "list not linked across a blank line", path: "skills/good/SKILL.md", content: goodSections + "other's §0\n\nand §2.\n"},
		{name: "list prefix with a colon", path: "skills/good/SKILL.md", content: goodSections + "- §2: gather\n  - §3: review\n"},
		{name: "list prefix without a colon", path: "skills/good/SKILL.md", content: goodSections + "- §2 runs\n- §1 and §3 always run\n"},
		{name: "named sub-part", path: "skills/good/SKILL.md", content: goodSections + "the scope (§1, The run) holds.\n"},
		{name: "parenthesised", path: "skills/good/SKILL.md", content: goodSections + "the gate (§2) runs.\n"},
		{name: "plugin reference read", path: "reference/shared.md", content: "Run §3.\n", problems: []string{"shared.md:1: §3: the file has no numbered headings"}},
		{name: "plugin reference with a declaration", path: "reference/shared.md", content: declared + "Run §3.\n"},
		{name: "possessive", path: "skills/good/SKILL.md", content: goodSections + "§2's checks.\n"},
		{name: "possessive then and any", path: "skills/good/SKILL.md", content: goodSections + "§2's and any §3 needs.\n"},
		{name: "postfix not attached across a blank line", path: "skills/good/SKILL.md", content: goodSections + "§0\n\nof the other's `SKILL.md`.\n", problems: []string{"§0 is not"}},
		{name: "postfix split across lines", path: "skills/good/SKILL.md", content: goodSections + "§0 and §10\nof the other's `SKILL.md`.\n"},
		{name: "postfix target", path: "skills/good/SKILL.md", content: goodSections + "§0 and §10 of the other's `SKILL.md`.\n"},
		{name: "range", path: "skills/good/SKILL.md", content: goodSections + "§1 to §3 run.\n"},
		{name: "range ending in a possessive", path: "skills/good/SKILL.md", content: goodSections + "§1 to §3's methods.\n"},
		{name: "range past the last heading fails each number", path: "skills/good/SKILL.md", content: goodSections + "§2 to §5 run.\n", problems: []string{"§4 is not", "§5 is not"}},
		{name: "range split across lines", path: "skills/good/SKILL.md", content: goodSections + "§2 to\n§5 run.\n", problems: []string{"§4 is not", "§5 is not"}},
		{name: "skill before a blank line not attached", path: "skills/good/SKILL.md", content: goodSections + "as other\n\n§2 says.\n"},
		{name: "skill name in a heading not attached", path: "skills/good/SKILL.md", content: goodSections + "## Other\n§2 runs.\n"},
		{name: "skill named away from its number", path: "skills/good/SKILL.md", content: goodSections + "the other skill runs, then §2.\n"},
		{name: "skill named away from its number in a declared reference", path: "skills/good/references/guide.md", content: declared + "the other skill runs, then §2.\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := sectionsPlugin(t)
			path := filepath.Join(root, test.path)
			require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
			require.NoError(t, os.WriteFile(path, []byte(test.content), 0o600))
			problems, err := CheckSections(root)
			require.NoError(t, err)
			require.Len(t, problems, len(test.problems), "%v", problems)
			for index, problem := range test.problems {
				require.Contains(t, problems[index], problem)
			}
		})
	}
}

func TestCheckSpecSections(t *testing.T) {
	tests := []struct {
		content  string
		name     string
		problems []string
	}{
		{name: "code span not read", content: "good's `§N is done when` line\n"},
		{name: "declaration not read", content: "§ numbers below are `good/SKILL.md`'s.\n\nRun §2.\n", problems: []string{"§2 names no skill"}},
		{name: "en-dash range", content: "a method outside good's §2–§5.\n", problems: []string{"§4 is not a `## 4.` heading in good/SKILL.md", "§5 is not"}},
		{name: "list after a skill", content: "good's §1, §2's and any §3 run.\n"},
		{name: "no skill", content: "since §2 records decisions\n", problems: []string{"spec.md:1: §2 names no skill; write `<skill>'s §2`"}},
		{name: "possessive", content: "good's §2 gathers.\n"},
		{name: "postfix target", content: "§2 and §3 of the good's `SKILL.md`.\n"},
		{name: "pronoun", content: "plan-audit (its Methods, §1 to §3)\n", problems: []string{"spec.md:1: §1 to §3 names no skill"}},
		{name: "skill named away from its number", content: "Good's SKILL.md keeps a table for a §2 check.\n", problems: []string{"§2 names no skill"}},
		{name: "stale", content: "good's §4.\n", problems: []string{"spec.md:1: §4 is not a `## 4.` heading in good/SKILL.md"}},
		{name: "two skills on one line", content: "good §2 and other §0 run first.\n"},
		{name: "without a possessive", content: "(other §0)\n"},
		{name: "word between skill and number", content: "good's and other's methods, §1 to §3\n", problems: []string{"§1 to §3 names no skill"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root := sectionsPlugin(t)
			specs := filepath.Join(t.TempDir(), "specs")
			require.NoError(t, os.MkdirAll(specs, 0o755))
			require.NoError(t, os.WriteFile(filepath.Join(specs, "spec.md"), []byte(test.content), 0o600))
			problems, err := CheckSpecSections(root, specs)
			require.NoError(t, err)
			require.Len(t, problems, len(test.problems), "%v", problems)
			for index, problem := range test.problems {
				require.Contains(t, problems[index], problem)
			}
		})
	}
}

func TestPluginSections(t *testing.T) {
	problems, err := CheckSections(filepath.Join("..", "..", "plugin"))
	require.NoError(t, err)
	require.Empty(t, problems)
}

func TestSpecSections(t *testing.T) {
	problems, err := CheckSpecSections(filepath.Join("..", "..", "plugin"), filepath.Join("..", "..", ".documentation", "specs"))
	require.NoError(t, err)
	require.Empty(t, problems)
}

func sectionsPlugin(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range map[string]string{"good": goodSections, "other": otherSections} {
		require.NoError(t, os.MkdirAll(filepath.Join(root, "skills", name), 0o755))
		require.NoError(t, os.WriteFile(filepath.Join(root, "skills", name, "SKILL.md"), []byte(content), 0o600))
	}
	return root
}
