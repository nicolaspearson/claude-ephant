package checkpoint

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// As of 2026-12-18, Claude Code follows imports four hops deep.
const importHops = 4

var (
	codeFence        = regexp.MustCompile("^\\s*(```|~~~)")
	codeSpan         = regexp.MustCompile("`+[^`]*`+")
	importPattern    = regexp.MustCompile(`(?:^|\s)@(\S+)`)
	instructionNames = []string{"AGENTS.md", "CLAUDE.md"}
	lintNames        = []string{
		".editorconfig", ".eslintrc", ".eslintrc.cjs", ".eslintrc.js", ".eslintrc.json", ".eslintrc.yml",
		".golangci.yaml", ".golangci.yml", ".markdownlint.json", ".markdownlint.jsonc", ".markdownlint.yaml",
		".markdownlint.yml", ".prettierrc", ".prettierrc.json", ".prettierrc.yaml", ".rumdl.toml", ".shellcheckrc",
		"biome.json", "eslint.config.js", "eslint.config.mjs", "ruff.toml", "rumdl.toml", "staticcheck.conf",
	}
)

type conventionList struct {
	files []string
	// Hops left at its last expansion, -1 if listed but never expanded: a file reached again with more left is expanded again.
	hopsLeft map[string]int
}

// Conventions lists the convention files in force over paths, each absolute or relative to root, which must be absolute; a path outside root is an error, and an empty global skips the user's file.
func Conventions(root string, global string, paths []string) ([]string, error) {
	directories := []string{"."}
	for _, named := range paths {
		relative := filepath.Clean(named)
		if filepath.IsAbs(named) {
			// Rel errs only when one side is relative; root is absolute.
			relative, _ = filepath.Rel(root, named)
		}
		if relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			return nil, fmt.Errorf("%s is not under %s", named, root)
		}
		for directory := filepath.Dir(relative); directory != "."; directory = filepath.Dir(directory) {
			directories = append(directories, directory)
		}
	}
	slices.Sort(directories[1:])
	directories = slices.Compact(directories)
	list := conventionList{hopsLeft: map[string]int{}}
	if global != "" {
		list.addWithImports(global, importHops)
	}
	for _, directory := range directories {
		for _, name := range instructionNames {
			list.addWithImports(filepath.Join(root, directory, name), importHops)
		}
		for _, name := range lintNames {
			list.add(filepath.Join(root, directory, name))
		}
	}
	return list.files, nil
}

func (l *conventionList) add(file string) bool {
	if _, listed := l.hopsLeft[file]; listed {
		return true
	}
	if !isFile(file) {
		return false
	}
	l.hopsLeft[file] = -1
	l.files = append(l.files, file)
	return true
}

func (l *conventionList) addWithImports(file string, hops int) {
	if !l.add(file) || hops <= l.hopsLeft[file] {
		return
	}
	l.hopsLeft[file] = hops
	if hops == 0 {
		return
	}
	// Unreadable: listed, imports unfollowed; the reviewer opening it hits the same error.
	content, err := os.ReadFile(file)
	if err != nil {
		return
	}
	for _, imported := range imports(string(content), filepath.Dir(file)) {
		l.addWithImports(imported, hops-1)
	}
}

func imports(content string, directory string) []string {
	var found []string
	fence := ""
	for line := range strings.Lines(content) {
		if marker := codeFence.FindStringSubmatch(line); marker != nil && fence == "" {
			fence = marker[1]
			continue
		} else if marker != nil && fence == marker[1] {
			fence = ""
			continue
		}
		if fence != "" {
			continue
		}
		for _, match := range importPattern.FindAllStringSubmatch(codeSpan.ReplaceAllString(line, " "), -1) {
			found = append(found, resolveImport(match[1], directory))
		}
	}
	return found
}

func isFile(file string) bool {
	info, err := os.Stat(file)
	return err == nil && info.Mode().IsRegular()
}

func resolveImport(named string, directory string) string {
	if rest, ok := strings.CutPrefix(named, "~/"); ok {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, rest)
		}
	}
	if filepath.IsAbs(named) {
		return filepath.Clean(named)
	}
	return filepath.Join(directory, named)
}
