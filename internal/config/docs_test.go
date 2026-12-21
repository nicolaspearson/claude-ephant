package config

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

var (
	designClause  = regexp.MustCompile("^((?:`[a-z_]+`(?:, | and ))*`[a-z_]+`), [^`;]*?\\bdefault (empty|true|false|\\d+)\\b")
	designKey     = regexp.MustCompile("`([a-z_]+)`")
	designKeyList = regexp.MustCompile("^(?:`[a-z_]+`(?:, | and ))*`[a-z_]+`, ")
	privacyHeader = regexp.MustCompile(`^\|\s*Option\s*\|\s*Default\s*\|`)
	privacyRow    = regexp.MustCompile("^\\|\\s*`([a-z_]+)`\\s*\\|\\s*([^|]*?)\\s*\\|")
	readmeBullet  = regexp.MustCompile("^- ((?:\\*\\*`[a-z_]+`\\*\\*,\\s*)+)([^:]+):")
	readmeKey     = regexp.MustCompile("\\*\\*`([a-z_]+)`\\*\\*")
)

func TestCompareOptions(t *testing.T) {
	options := []Option{
		{Default: false, Name: "auto_note_writes"},
		{Default: 150000, Name: "compact_hint_at"},
		{Default: "", Name: "recipe_dir"},
	}
	whole := map[string]string{"auto_note_writes": "false", "compact_hint_at": "150000", "recipe_dir": ""}

	tests := []struct {
		documented map[string]string
		name       string
		want       []string
	}{
		{
			documented: map[string]string{"auto_note_writes": "true", "compact_hint_at": "150000", "recipe_dir": ""},
			name:       "changed default",
			want:       []string{"doc.md: `auto_note_writes` documents default \"true\", config.Options has \"false\""},
		},
		{
			documented: map[string]string{"auto_note_writes": "false", "compact_hint_at": "150000"},
			name:       "dropped key",
			want:       []string{"doc.md: `recipe_dir` is in config.Options but not documented"},
		},
		{
			documented: map[string]string{"auto_note_writes": "false", "compact_hint_at": "150000", "narrow_output": "false", "recipe_dir": ""},
			name:       "key Options lacks",
			want:       []string{"doc.md: `narrow_output` is documented but not in config.Options"},
		},
		{
			documented: whole,
			name:       "whole",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.want, compareOptions("doc.md", test.documented, options))
		})
	}
}

func TestDesignOptions(t *testing.T) {
	text := "# Design\n\n## Configuration\n\n- Config: `auto_note_writes` is not read here, default true\n" +
		"- Options: `auto_note_writes`, boolean, default false, so no user gets notes; `compact_hint_at`, integer, default 150000, the\n" +
		"  context tokens; `edit_checks`, list, set per owner only, default empty, so any of `format`; a list option is stored;\n" +
		"  `model_architect`, `model_explorer` and `model_session_reviewer`, each a choice varying by profile, default empty, meaning;\n" +
		"  `run_tab_model`, a choice of the same aliases varying by profile, default empty, meaning; and named outside `model_`\n" +
		"- Stack: `recipes`, boolean, default true\n"

	documented, err := designOptions("design.md", text)
	require.NoError(t, err)
	require.Equal(t, map[string]string{
		"auto_note_writes":       "false",
		"compact_hint_at":        "150000",
		"edit_checks":            "",
		"model_architect":        "",
		"model_explorer":         "",
		"model_session_reviewer": "",
		"run_tab_model":          "",
	}, documented)

	_, err = designOptions("design.md", "# Design\n\n- Config: none\n")
	require.EqualError(t, err, "design.md: no `- Options:` bullet")
	_, err = designOptions("design.md", "- Options: `colour`, boolean, default true; `colour`, boolean, default false\n")
	require.EqualError(t, err, "design.md: `colour` twice")
	_, err = designOptions("design.md", "- Options: `colour`, boolean, default true; `narrow_output`, boolean, on by default\n")
	require.EqualError(t, err, "design.md: unreadable clause \"`narrow_output`, boolean, on by default\"")
}

func TestDocsHoldEveryOption(t *testing.T) {
	root := filepath.Join("..", "..")
	docs := []struct {
		path string
		read func(string, string) (map[string]string, error)
	}{
		{path: filepath.Join(".documentation", "specs", "design.md"), read: designOptions},
		{path: filepath.Join("docs", "data-and-privacy.md"), read: privacyOptions},
		{path: "README.md", read: readmeOptions},
	}
	for _, doc := range docs {
		t.Run(doc.path, func(t *testing.T) {
			text, err := os.ReadFile(filepath.Join(root, doc.path))
			require.NoError(t, err)
			documented, err := doc.read(doc.path, string(text))
			require.NoError(t, err)
			require.NotEmpty(t, documented)
			require.Empty(t, compareOptions(doc.path, documented, Options))
		})
	}
}

func TestPrivacyOptions(t *testing.T) {
	text := "## Models\n\n| Option | Model |\n| --- | --- |\n| `model_explorer` | sonnet |\n\n" +
		"## Options\n\n| Option             | Default | What it does |\n| ------------------ | ------- | --- |\n" +
		"| `auto_note_writes` | `false` | On, notes |\n| `compact_hint_at`  | `150000` | Tokens |\n| `recipe_dir` | empty | A folder |\n\nAfter.\n"

	documented, err := privacyOptions("privacy.md", text)
	require.NoError(t, err)
	require.Equal(t, map[string]string{"auto_note_writes": "false", "compact_hint_at": "150000", "recipe_dir": ""}, documented)

	_, err = privacyOptions("privacy.md", "## Options\n\n| Option | Default | What |\n| --- | --- | --- |\n| colour | on | x |\n")
	require.EqualError(t, err, "privacy.md: unreadable row \"| colour | on | x |\"")
	_, err = privacyOptions("privacy.md", "## Options\n\nNo table.\n")
	require.EqualError(t, err, "privacy.md: no `| Option | Default |` table under ## Options")
	_, err = privacyOptions("privacy.md", "## Options\n\n| Option | Default |")
	require.NoError(t, err)
	_, err = privacyOptions("privacy.md", "## Settings\n\n| Option | Default |\n| --- | --- |\n")
	require.EqualError(t, err, "privacy.md: no \"## Options\" heading")
}

func TestReadmeOptions(t *testing.T) {
	text := "## Install\n\n- **`colour`**, on: not this section\n\n## Options\n\nIntro.\n\n" +
		"- **`auto_note_writes`**, off: writes the notes\n  without asking\n" +
		"- **`compact_hint_at`**, 150000: context tokens\n" +
		"- **`model_architect`**, **`model_explorer`**,\n  **`model_session_reviewer`**, empty: the model\n" +
		"- **`reminders`**, on: shows due reminders\n\n## Update\n\n- **`notes_ask`**, on: not this section\n"

	documented, err := readmeOptions("README.md", text)
	require.NoError(t, err)
	require.Equal(t, map[string]string{
		"auto_note_writes":       "false",
		"compact_hint_at":        "150000",
		"model_architect":        "",
		"model_explorer":         "",
		"model_session_reviewer": "",
		"reminders":              "true",
	}, documented)

	_, err = readmeOptions("README.md", "## Options\n\n- `colour`, on: highlights\n")
	require.EqualError(t, err, "README.md: unreadable bullet \"- `colour`, on: highlights\"")
	_, err = readmeOptions("README.md", "## Options\n\n- **`colour`**, sometimes: highlights\n")
	require.EqualError(t, err, "README.md: `colour` default \"sometimes\" is not on, off, empty or a number")
	_, err = readmeOptions("README.md", "## Options\n\n- **`colour`**, on: highlights\n- **`colour`**, off: again\n")
	require.EqualError(t, err, "README.md: `colour` twice")
	_, err = readmeOptions("README.md", "## Settings\n\n- **`colour`**, on: highlights\n")
	require.EqualError(t, err, "README.md: no \"## Options\" heading")
}

func addOption(documented map[string]string, doc, name, value string) error {
	if _, ok := documented[name]; ok {
		return fmt.Errorf("%s: `%s` twice", doc, name)
	}
	documented[name] = value
	return nil
}

func bullets(lines []string) []string {
	var result []string
	for _, line := range lines {
		switch {
		case strings.HasPrefix(line, "- "):
			result = append(result, line)
		case strings.HasPrefix(line, "  ") && len(result) > 0:
			result[len(result)-1] += " " + strings.TrimSpace(line)
		}
	}
	return result
}

func compareOptions(doc string, documented map[string]string, options []Option) []string {
	var problems []string
	declared := map[string]bool{}
	for _, option := range options {
		declared[option.Name] = true
		value, ok := documented[option.Name]
		if !ok {
			problems = append(problems, fmt.Sprintf("%s: `%s` is in config.Options but not documented", doc, option.Name))
			continue
		}
		if want := defaultText(option.Default); value != want {
			problems = append(problems, fmt.Sprintf("%s: `%s` documents default %q, config.Options has %q", doc, option.Name, value, want))
		}
	}
	for name := range documented {
		if !declared[name] {
			problems = append(problems, fmt.Sprintf("%s: `%s` is documented but not in config.Options", doc, name))
		}
	}
	slices.Sort(problems)
	return problems
}

func defaultText(value any) string {
	switch typed := value.(type) {
	case bool:
		return strconv.FormatBool(typed)
	case int:
		return strconv.Itoa(typed)
	default:
		return fmt.Sprint(typed)
	}
}

func designOptions(doc, text string) (map[string]string, error) {
	const prefix = "- Options: "
	var bullet string
	for _, candidate := range bullets(strings.Split(text, "\n")) {
		if rest, ok := strings.CutPrefix(candidate, prefix); ok {
			bullet = rest
			break
		}
	}
	if bullet == "" {
		return nil, fmt.Errorf("%s: no `- Options:` bullet", doc)
	}
	documented := map[string]string{}
	for clause := range strings.SplitSeq(bullet, "; ") {
		match := designClause.FindStringSubmatch(clause)
		if match == nil {
			if designKeyList.MatchString(clause) {
				return nil, fmt.Errorf("%s: unreadable clause %q", doc, clause)
			}
			continue
		}
		value := match[2]
		if value == "empty" {
			value = ""
		}
		for _, key := range designKey.FindAllStringSubmatch(match[1], -1) {
			if err := addOption(documented, doc, key[1], value); err != nil {
				return nil, err
			}
		}
	}
	return documented, nil
}

func privacyOptions(doc, text string) (map[string]string, error) {
	lines, err := section(doc, text, "## Options")
	if err != nil {
		return nil, err
	}
	start := slices.IndexFunc(lines, privacyHeader.MatchString)
	if start < 0 {
		return nil, fmt.Errorf("%s: no `| Option | Default |` table under ## Options", doc)
	}
	rows := lines[start+1:]
	if len(rows) > 0 {
		rows = rows[1:]
	}
	documented := map[string]string{}
	for _, line := range rows {
		if !strings.HasPrefix(line, "|") {
			break
		}
		match := privacyRow.FindStringSubmatch(line)
		if match == nil {
			return nil, fmt.Errorf("%s: unreadable row %q", doc, line)
		}
		value := strings.Trim(match[2], "`")
		if value == "empty" {
			value = ""
		}
		if err := addOption(documented, doc, match[1], value); err != nil {
			return nil, err
		}
	}
	return documented, nil
}

func readmeOptions(doc, text string) (map[string]string, error) {
	lines, err := section(doc, text, "## Options")
	if err != nil {
		return nil, err
	}
	documented := map[string]string{}
	for _, bullet := range bullets(lines) {
		match := readmeBullet.FindStringSubmatch(bullet)
		if match == nil {
			return nil, fmt.Errorf("%s: unreadable bullet %q", doc, bullet)
		}
		keys := readmeKey.FindAllStringSubmatch(match[1], -1)
		value := strings.TrimSpace(match[2])
		switch value {
		case "empty":
			value = ""
		case "off":
			value = "false"
		case "on":
			value = "true"
		default:
			if _, err := strconv.Atoi(value); err != nil {
				return nil, fmt.Errorf("%s: `%s` default %q is not on, off, empty or a number", doc, keys[0][1], value)
			}
		}
		for _, key := range keys {
			if err := addOption(documented, doc, key[1], value); err != nil {
				return nil, err
			}
		}
	}
	return documented, nil
}

func section(doc, text, heading string) ([]string, error) {
	lines := strings.Split(text, "\n")
	start := slices.Index(lines, heading)
	if start < 0 {
		return nil, fmt.Errorf("%s: no %q heading", doc, heading)
	}
	rest := lines[start+1:]
	if end := slices.IndexFunc(rest, func(line string) bool { return strings.HasPrefix(line, "## ") }); end >= 0 {
		return rest[:end], nil
	}
	return rest, nil
}
