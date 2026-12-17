package checkpoint

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGateRunEndsNonZeroNamingAFailedCheckBeforeAPassingOne(t *testing.T) {
	root, _ := repository(t)
	scratchpad := t.TempDir()
	manifest := Manifest{Checks: []Check{
		{Command: "echo cached", Forced: "echo first; exit 3", Kind: "lint", Name: "lint", WholeTree: true},
		{Command: "echo cached", Forced: "echo last", Kind: "test", Name: "test", WholeTree: true},
	}}
	var stdout bytes.Buffer

	code, err := GateRun(context.Background(), manifest, GateRunOptions{Root: root, Scratchpad: scratchpad, Stdout: &stdout})

	require.NoError(t, err)
	require.Equal(t, 1, code)
	log := readFile(t, filepath.Join(scratchpad, "gate.log"))
	require.Contains(t, log, "== lint exit 3\n")
	require.Contains(t, log, "last\n== test exit 0\n")
	require.True(t, strings.HasSuffix(log, "gate exit 1: failed lint\n"), log)
	require.Contains(t, stdout.String(), "run lint: echo first; exit 3\nrun test: echo last\n")
	require.NotContains(t, log, "cached")
	require.FileExists(t, filepath.Join(scratchpad, "gate.start"))
}

func TestGateRunOnlyAppendsTheForcedFormPerPackageToTheRegateLog(t *testing.T) {
	root, _ := repository(t)
	scratchpad := t.TempDir()
	writeFile(t, scratchpad, "gate.log", "the earlier gate\ngate exit 0\n")
	writeFile(t, scratchpad, "regate.log", "an earlier round\ngate exit 0\n")
	manifest := Manifest{Checks: []Check{
		{Command: "echo cached", Coverage: true, Forced: "echo covered whole", Kind: "test", Name: "cover", PerPackage: "echo cover {packages}", WholeTree: true},
		{Command: "echo cached", Forced: "echo forced", Kind: "lint", Name: "lint", WholeTree: true},
		{Command: "echo cached", Forced: "echo forced all", Kind: "test", Name: "test", PerPackage: "echo forced {packages}", Reads: []string{"*.go"}},
	}}
	options := GateRunOptions{
		Only:       []OnlyCheck{ParseOnly("test=./a,./b"), ParseOnly("lint"), ParseOnly("cover=./a")},
		Root:       root,
		Scratchpad: scratchpad,
		Stdout:     &bytes.Buffer{},
	}

	code, err := GateRun(context.Background(), manifest, options)

	require.NoError(t, err)
	require.Equal(t, 0, code)
	require.Equal(t, "the earlier gate\ngate exit 0\n", readFile(t, filepath.Join(scratchpad, "gate.log")))
	regate := readFile(t, filepath.Join(scratchpad, "regate.log"))
	require.True(t, strings.HasPrefix(regate, "an earlier round\ngate exit 0\n== round: test, lint, cover\n"), regate)
	require.Contains(t, regate, "== test: echo forced ./a ./b\nforced ./a ./b\n== test exit 0\n")
	require.Contains(t, regate, "== lint: echo forced\nforced\n== lint exit 0\n")
	require.Contains(t, regate, "== cover: echo covered whole\n")
	require.NotContains(t, regate, "cached")
	require.True(t, strings.HasSuffix(regate, "gate exit 0\n"), regate)
	require.FileExists(t, filepath.Join(scratchpad, "regate.start"))

	_, err = GateRun(context.Background(), manifest, GateRunOptions{Only: []OnlyCheck{{Name: "missing"}}, Root: root, Scratchpad: scratchpad, Stdout: &bytes.Buffer{}})
	require.ErrorContains(t, err, `no check "missing"`)
}

func TestGateRunReadsNarrowsTheGateAndAPlanWarningLeavesItGreen(t *testing.T) {
	root, _ := repository(t)
	scratchpad := t.TempDir()
	writeFile(t, scratchpad, "gate.log", "the earlier gate\n")
	writeFile(t, scratchpad, "regate.log", "an earlier round\n")
	writeFile(t, scratchpad, "regate.start", "{}\n")
	manifest := Manifest{Checks: []Check{
		{Command: "echo docs", Forced: "echo docs", Kind: "lint", Name: "docs", Reads: []string{".documentation/", "*.md"}},
		{Command: "echo go", Forced: "echo go", Kind: "test", Name: "go", Reads: []string{"*.go"}},
		{Command: "echo tree", Forced: "echo tree", Kind: "lint", Name: "tree", WholeTree: true},
	}}
	options := GateRunOptions{
		PlanCheck:  func(path string) (string, error) { return "Plan " + path + ": 1 warning.\n- line 3: a warning\n", nil },
		Plans:      []string{".documentation/plans/p.md"},
		Reads:      []string{".documentation/plans/p.md"},
		Root:       root,
		Scratchpad: scratchpad,
		Stdout:     &bytes.Buffer{},
	}

	code, err := GateRun(context.Background(), manifest, options)

	require.NoError(t, err)
	require.Equal(t, 0, code)
	log := readFile(t, filepath.Join(scratchpad, "gate.log"))
	require.True(t, strings.HasPrefix(log, "== round: docs, ele plan check .documentation/plans/p.md\n"), log)
	require.Contains(t, log, "- line 3: a warning\n== ele plan check .documentation/plans/p.md exit 0;")
	require.NotContains(t, log, "echo go")
	require.NotContains(t, log, "echo tree")
	require.True(t, strings.HasSuffix(log, "gate exit 0\n"), log)
	require.NoFileExists(t, filepath.Join(scratchpad, "regate.log"))
	require.NoFileExists(t, filepath.Join(scratchpad, "regate.start"))

	options.PlanCheck = func(path string) (string, error) { return "", os.ErrPermission }
	code, err = GateRun(context.Background(), manifest, options)
	require.NoError(t, err)
	require.Equal(t, 1, code)
	require.True(t, strings.HasSuffix(readFile(t, filepath.Join(scratchpad, "gate.log")), "gate exit 1: failed ele plan check .documentation/plans/p.md\n"))

	options.Only = []OnlyCheck{{Name: "docs"}}
	_, err = GateRun(context.Background(), manifest, options)
	require.ErrorContains(t, err, "give one or the other")
}
