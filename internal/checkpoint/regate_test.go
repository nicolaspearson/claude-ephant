package checkpoint

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const examplePlan = ".documentation/plans/p.md"

var regateManifest = Manifest{Checks: []Check{
	{Command: "true", Forced: "true", Kind: "build", Name: "build", Reads: []string{"*.go"}},
	{Command: "true", Forced: "true", Kind: "lint", Name: "docs", Reads: []string{".documentation/", "docs/"}},
	{Command: "true", Forced: "true", Kind: "format", Name: "gofmt", Reads: []string{"*.go"}},
	{Command: "true", Forced: "true", Kind: "lint", Name: "staticcheck", Reads: []string{"*.go"}},
	{Command: "true", Forced: "true", Kind: "test", Name: "test", PerPackage: "true {packages}", WholeTree: true},
}}

type regateGate struct {
	files    map[string]string
	manifest Manifest
	plans    []string
	reads    []string
}

func TestRegateACheckACoverageThresholdRunsWholeOnAGoEdit(t *testing.T) {
	manifest := withCheck(regateManifest, Check{Command: "true", Coverage: true, Forced: "true", Kind: "test", Name: "test", PerPackage: "true {packages}", WholeTree: true})
	root, scratchpad := regateFixture(t, regateGate{manifest: manifest})
	writeFile(t, root, "a/a.go", "package a\n\nfunc A() int { return 2 }\n")

	regate := planRegateWith(t, manifest, root, scratchpad)

	require.Equal(t, RegateCheck{Name: "test", Why: []string{"a/a.go"}}, regate.Checks[3])
}

func TestRegateACheckTheLogsHoldNoResultForIsAdded(t *testing.T) {
	root, scratchpad := regateFixture(t, regateGate{})
	log := readFile(t, filepath.Join(scratchpad, "gate.log"))
	writeFile(t, scratchpad, "gate.log", strings.Replace(log, "== staticcheck exit 0\n", "", 1))

	regate := planRegate(t, root, scratchpad)

	require.Empty(t, regate.Edited)
	require.Equal(t, []RegateCheck{{Name: "staticcheck", Why: []string{"no result in the gate logs"}}}, regate.Checks)
}

func TestRegateACommentOnlyGoEditATestNamesGetsThatTest(t *testing.T) {
	root, scratchpad := regateFixture(t, regateGate{})
	writeFile(t, root, "e/e.go", "package e\n\n// E answers.\nfunc E() int { return 5 }\n")

	regate := planRegate(t, root, scratchpad)

	require.Equal(t, []string{"gofmt", "staticcheck", "test"}, regateNames(regate))
	require.Equal(t, RegateCheck{Name: "test", Packages: []string{"c"}, Why: []string{"e/e.go, comment only"}}, regate.Checks[2])
}

func TestRegateACommentOnlyGoEditGetsTheLintAndFormatChecksAndNoCompilingTest(t *testing.T) {
	root, scratchpad := regateFixture(t, regateGate{})
	writeFile(t, root, "a/a.go", "package a\n\n// A answers.\nfunc A() int { return 1 }\n")

	regate := planRegate(t, root, scratchpad)

	require.Equal(t, []string{"gofmt", "staticcheck"}, regateNames(regate))
	require.Equal(t, []string{"a/a.go, comment only"}, regate.Checks[0].Why)
}

func TestRegateADeletedFileGetsItsReaders(t *testing.T) {
	root, scratchpad := regateFixture(t, regateGate{})
	require.NoError(t, os.Remove(filepath.Join(root, "notes", "read.md")))

	regate := planRegate(t, root, scratchpad)

	require.Equal(t, []string{"notes/read.md"}, regate.Edited)
	require.Equal(t, []RegateCheck{{Name: "test", Packages: []string{"c"}, Why: []string{"notes/read.md"}}}, regate.Checks)
}

func TestRegateADeletedPlanGetsNoPlan(t *testing.T) {
	root, scratchpad := regateFixture(t, regateGate{plans: []string{examplePlan}})
	require.NoError(t, os.Remove(filepath.Join(root, filepath.FromSlash(examplePlan))))

	regate := planRegate(t, root, scratchpad)

	require.Equal(t, []string{"docs"}, regateNames(regate))
	require.Empty(t, regate.Plans)
}

func TestRegateADependentPackageAnotherChecksReadsHoldGetsThatCheck(t *testing.T) {
	manifest := Manifest{Checks: []Check{
		{Command: "true", Forced: "true", Kind: "test", Name: "integration", PerPackage: "true {packages}", Reads: []string{"c/", "d/"}},
		{Command: "true", Forced: "true", Kind: "test", Name: "unit", PerPackage: "true {packages}", Reads: []string{"a/", "b/"}},
	}}
	root, scratchpad := regateFixture(t, regateGate{files: map[string]string{
		"d/d.go":      "package d\n\nimport \"example.com/m/a\"\n\nfunc D() int { return a.A() }\n",
		"d/d_test.go": "package d\n\nimport \"testing\"\n\nfunc TestD(t *testing.T) { _ = D() }\n",
	}, manifest: manifest})
	writeFile(t, root, "a/a.go", "package a\n\nfunc A() int { return 2 }\n")

	regate := planRegateWith(t, manifest, root, scratchpad)

	require.Equal(t, []RegateCheck{
		{Name: "integration", Packages: []string{"d"}, Why: []string{"a/a.go"}},
		{Name: "unit", Packages: []string{"a", "b"}, Why: []string{"a/a.go"}},
	}, regate.Checks)
}

func TestRegateADirectiveGoEditGetsItsPackagesTests(t *testing.T) {
	root, scratchpad := regateFixture(t, regateGate{})
	writeFile(t, root, "a/a.go", "//go:build !plan9\n\npackage a\n\nfunc A() int { return 1 }\n")

	regate := planRegate(t, root, scratchpad)

	require.Equal(t, []string{"build", "gofmt", "staticcheck", "test"}, regateNames(regate))
	require.Equal(t, []string{"a", "b"}, regate.Checks[3].Packages)
}

func TestRegateAFileATestReadsThroughAGlobGetsThatTest(t *testing.T) {
	root, scratchpad := regateFixture(t, regateGate{})
	writeFile(t, root, "fixtures/glob/x.md", "# X\n\nEdited.\n")

	regate := planRegate(t, root, scratchpad)

	require.Equal(t, []RegateCheck{{Name: "test", Packages: []string{"c"}, Why: []string{"fixtures/glob/x.md"}}}, regate.Checks)
}

func TestRegateAFileATestReadsThroughAJoinedOrPackageRelativePathGetsThatTest(t *testing.T) {
	root, scratchpad := regateFixture(t, regateGate{files: map[string]string{
		"plugin/commands/c.md": "# C\n",
		"x/testdata/a.golden":  "a\n",
		"x/x.go":               "package x\n",
		"x/x_test.go":          "package x\n\nimport (\n\t\"os\"\n\t\"path/filepath\"\n\t\"testing\"\n)\n\nfunc TestX(t *testing.T) {\n\t_, _ = os.ReadDir(filepath.Join(\"..\", \"plugin\"))\n\t_, _ = filepath.Glob(\"testdata/*.golden\")\n}\n",
	}})
	writeFile(t, root, "plugin/commands/c.md", "# C\n\nEdited.\n")
	writeFile(t, root, "x/testdata/a.golden", "b\n")

	regate := planRegate(t, root, scratchpad)

	require.Equal(t, []RegateCheck{{Name: "test", Packages: []string{"x"}, Why: []string{"plugin/commands/c.md", "x/testdata/a.golden"}}}, regate.Checks)
	require.Empty(t, regate.Full)
}

func TestRegateAGateNarrowedByReadsAddsNoCheckItWasNotToRun(t *testing.T) {
	root, scratchpad := regateFixture(t, regateGate{reads: []string{"docs/lint.md"}})
	writeFile(t, root, "a/a.go", "package a\n\nfunc A() int { return 2 }\n")
	writeFile(t, root, "docs/lint.md", "# Lint\n\nEdited.\n")

	regate := planRegate(t, root, scratchpad)

	require.Equal(t, []string{"docs"}, regateNames(regate))
	require.Equal(t, []string{"build", "gofmt", "staticcheck", "test"}, regate.LeftOut)
}

func TestRegateAGoEditAndAMarkdownFileATestReadsGetTheirChecksTheGoOneByPackage(t *testing.T) {
	manifest := Manifest{Checks: []Check{
		{Command: "true", Forced: "true", Kind: "test", Name: "integration", PerPackage: "true {packages}", Reads: []string{"c/"}},
		{Command: "true", Forced: "true", Kind: "test", Name: "unit", PerPackage: "true {packages}", Reads: []string{"a/", "b/"}},
	}}
	root, scratchpad := regateFixture(t, regateGate{manifest: manifest})
	writeFile(t, root, "a/a.go", "package a\n\nfunc A() int { return 2 }\n")
	writeFile(t, root, "notes/read.md", "# Read\n\nEdited.\n")

	regate := planRegateWith(t, manifest, root, scratchpad)

	require.Equal(t, []RegateCheck{
		{Name: "integration", Packages: []string{"c"}, Why: []string{"notes/read.md"}},
		{Name: "unit", Packages: []string{"a", "b"}, Why: []string{"a/a.go"}},
	}, regate.Checks)
	var output bytes.Buffer
	regate.Write(&output, root, scratchpad)
	require.True(t, strings.HasSuffix(output.String(), "ele checkpoint gate-run "+root+" "+scratchpad+" --only integration=./c --only unit=./a,./b\n"), output.String())
}

func TestRegateAMarkdownFileOnlyALintReadsGetsThatLintAlone(t *testing.T) {
	root, scratchpad := regateFixture(t, regateGate{})
	writeFile(t, root, "docs/lint.md", "# Lint\n\nEdited.\n")

	regate := planRegate(t, root, scratchpad)

	require.Equal(t, []RegateCheck{{Name: "docs", Why: []string{"docs/lint.md"}}}, regate.Checks)
	require.Empty(t, regate.Full)
}

func TestRegateAMarkdownFileOnlyAWholeTreeLintReadsGetsThatLint(t *testing.T) {
	manifest := withCheck(regateManifest, Check{Command: "true", Forced: "true", Kind: "lint", Name: "rumdl", WholeTree: true})
	root, scratchpad := regateFixture(t, regateGate{manifest: manifest})
	writeFile(t, root, "README.md", "# M\n\nEdited.\n")

	regate := planRegateWith(t, manifest, root, scratchpad)

	require.Equal(t, []RegateCheck{{Name: "rumdl", Why: []string{"README.md"}}}, regate.Checks)
	require.Empty(t, regate.Full)
}

func TestRegateAPlanFileEditedSinceTheMarkGetsPlan(t *testing.T) {
	root, scratchpad := regateFixture(t, regateGate{})
	writeFile(t, root, examplePlan, "# P\n\nEdited.\n")

	regate := planRegate(t, root, scratchpad)

	require.Equal(t, []string{"docs"}, regateNames(regate))
	require.Equal(t, []string{examplePlan}, regate.Plans)
	var output bytes.Buffer
	regate.Write(&output, root, scratchpad)
	require.Contains(t, output.String(), " --only docs --plan "+filepath.Join(root, filepath.FromSlash(examplePlan))+"\n")
}

func TestRegateARerunRoundCutShortGetsItsCheckBack(t *testing.T) {
	root, scratchpad := regateFixture(t, regateGate{})
	writeFile(t, root, "a/a.go", "package a\n\nfunc A() int { return 2 }\n")
	_, err := GateRun(context.Background(), regateManifest, GateRunOptions{Only: []OnlyCheck{ParseOnly("test=./a,./b")}, Root: root, Scratchpad: scratchpad, Stdout: &bytes.Buffer{}})
	require.NoError(t, err)
	log := readFile(t, filepath.Join(scratchpad, "regate.log"))
	writeFile(t, scratchpad, "regate.log", log[:strings.Index(log, "== test exit")])

	regate := planRegate(t, root, scratchpad)

	require.Empty(t, regate.Edited)
	require.Equal(t, []RegateCheck{{Name: "test", Why: []string{"no result in the gate logs"}}}, regate.Checks)
}

func TestRegateARestoredGoMutationGetsItsPackagesTests(t *testing.T) {
	root, scratchpad := regateFixture(t, regateGate{})
	original := readFile(t, filepath.Join(root, "a", "a.go"))
	writeFile(t, root, "a/a.go", strings.Replace(original, "return 1", "return 0", 1))
	writeFile(t, root, "a/a.go", original)

	regate := planRegate(t, root, scratchpad)

	require.Equal(t, []string{"a/a.go"}, regate.Edited)
	require.Equal(t, []string{"build", "gofmt", "staticcheck", "test"}, regateNames(regate))
	require.Equal(t, []string{"a", "b"}, regate.Checks[3].Packages)
}

func TestRegateASecondRoundListsOnlyWhatWasEditedSinceTheFirst(t *testing.T) {
	root, scratchpad := regateFixture(t, regateGate{})
	writeFile(t, root, "a/a.go", "package a\n\nfunc A() int { return 2 }\n")
	_, err := GateRun(context.Background(), regateManifest, GateRunOptions{Only: []OnlyCheck{ParseOnly("test=./a,./b")}, Root: root, Scratchpad: scratchpad, Stdout: &bytes.Buffer{}})
	require.NoError(t, err)
	writeFile(t, root, "docs/lint.md", "# Lint\n\nEdited.\n")

	regate := planRegate(t, root, scratchpad)

	require.Equal(t, []string{"docs/lint.md"}, regate.Edited)
	require.Equal(t, []string{"docs"}, regateNames(regate))
}

func TestRegateAnExampleOutputLineEditGetsItsPackagesTests(t *testing.T) {
	root, scratchpad := regateFixture(t, regateGate{})
	example := readFile(t, filepath.Join(root, "a", "example_test.go"))
	writeFile(t, root, "a/example_test.go", strings.Replace(example, "\t// 1\n", "\t// 2\n", 1))

	regate := planRegate(t, root, scratchpad)

	require.Equal(t, []string{"build", "gofmt", "staticcheck", "test"}, regateNames(regate))
	require.Equal(t, []string{"a"}, regate.Checks[3].Packages)
}

func TestRegateFallsBackToTheFullGate(t *testing.T) {
	for _, test := range []struct {
		edit   func(t *testing.T, root string, scratchpad string)
		name   string
		reason string
	}{
		{
			edit: func(t *testing.T, root string, _ string) {
				writeFile(t, root, "README.md", "# M\n\nCommitted.\n")
				runGit(t, root, "commit", "-q", "-am", "readme")
			},
			name:   "HEAD moved",
			reason: "HEAD moved since the last round's mark",
		},
		{
			edit: func(t *testing.T, _ string, scratchpad string) {
				log := readFile(t, filepath.Join(scratchpad, "gate.log"))
				writeFile(t, scratchpad, "gate.log", strings.Replace(log, "== ele plan check "+examplePlan+" exit 0", "", 1))
			},
			name:   "a plan check due with no check due",
			reason: "a plan check reruns only beside a check, and no check is due",
		},
		{
			edit:   func(t *testing.T, root string, _ string) { writeFile(t, root, "README.md", "# M\n\nEdited.\n") },
			name:   "a tracked file no reader is found for",
			reason: "README.md has no check or test found reading it",
		},
		{
			edit: func(t *testing.T, root string, _ string) {
				writeFile(t, root, "go.mod", "module example.com/m\n\ngo 1.23\n")
			},
			name:   "go.mod",
			reason: "go.mod decides what the build or the checks do",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			root, scratchpad := regateFixture(t, regateGate{plans: []string{examplePlan}, reads: []string{"docs/lint.md"}})
			test.edit(t, root, scratchpad)

			regate := planRegate(t, root, scratchpad)

			require.Equal(t, []string{test.reason}, regate.Full)
			var output bytes.Buffer
			regate.Write(&output, root, scratchpad)
			require.True(t, strings.HasSuffix(output.String(), "gate-run "+root+" "+scratchpad+" --reads "+filepath.Join(root, "docs", "lint.md")+" --plan "+filepath.Join(root, filepath.FromSlash(examplePlan))+"\n"), output.String())
		})
	}
}

func TestRegateRefusesWithoutAGateMark(t *testing.T) {
	root, _ := repository(t)

	_, err := PlanRegate(context.Background(), regateManifest, root, t.TempDir())

	require.ErrorContains(t, err, "holds no gate.start")
}

func planRegate(t *testing.T, root string, scratchpad string) Regate {
	t.Helper()
	return planRegateWith(t, regateManifest, root, scratchpad)
}

func planRegateWith(t *testing.T, manifest Manifest, root string, scratchpad string) Regate {
	t.Helper()
	regate, err := PlanRegate(context.Background(), manifest, root, scratchpad)
	require.NoError(t, err)
	return regate
}

// regateFixture commits a module where b imports a, a has an example, and c's test reads notes/read.md, names e/e.go, globs fixtures/glob and holds a bare "a", then runs the gate.
func regateFixture(t *testing.T, gate regateGate) (string, string) {
	t.Helper()
	root, _ := repository(t)
	for file, content := range map[string]string{
		examplePlan:          "# P\n",
		"README.md":          "# M\n",
		"a/a.go":             "package a\n\nfunc A() int { return 1 }\n",
		"a/a_test.go":        "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) { _ = A() }\n",
		"a/example_test.go":  "package a\n\nimport \"fmt\"\n\nfunc ExampleA() {\n\tfmt.Println(A())\n\t// Output:\n\t// 1\n}\n",
		"b/b.go":             "package b\n\nimport \"example.com/m/a\"\n\nfunc B() int { return a.A() }\n",
		"b/b_test.go":        "package b\n\nimport \"testing\"\n\nfunc TestB(t *testing.T) { _ = B() }\n",
		"c/c.go":             "package c\n\nfunc C() int { return 3 }\n",
		"c/c_test.go":        "package c\n\nimport (\n\t\"os\"\n\t\"path/filepath\"\n\t\"testing\"\n)\n\nfunc TestC(t *testing.T) {\n\t_, _ = os.ReadFile(\"../notes/read.md\")\n\t_, _ = os.ReadFile(\"../e/e.go\")\n\t_, _ = filepath.Glob(\"../fixtures/*/*.md\")\n\t_ = \"a\"\n}\n",
		"docs/lint.md":       "# Lint\n",
		"e/e.go":             "package e\n\nfunc E() int { return 5 }\n",
		"fixtures/glob/x.md": "# X\n",
		"go.mod":             "module example.com/m\n\ngo 1.22\n",
		"notes/read.md":      "# Read\n",
	} {
		writeFile(t, root, file, content)
	}
	for file, content := range gate.files {
		writeFile(t, root, file, content)
	}
	runGit(t, root, "add", "-A")
	runGit(t, root, "commit", "-q", "-m", "module")
	scratchpad := t.TempDir()
	if gate.manifest.Checks == nil {
		gate.manifest = regateManifest
	}
	options := GateRunOptions{
		PlanCheck:  func(string) (string, error) { return "", nil },
		Plans:      gate.plans,
		Reads:      gate.reads,
		Root:       root,
		Scratchpad: scratchpad,
		Stdout:     &bytes.Buffer{},
	}
	_, err := GateRun(context.Background(), gate.manifest, options)
	require.NoError(t, err)
	return root, scratchpad
}

func regateNames(regate Regate) []string {
	names := make([]string, 0, len(regate.Checks))
	for _, check := range regate.Checks {
		names = append(names, check.Name)
	}
	return names
}

// withCheck keeps the checks in name order: tests index Checks by position.
func withCheck(manifest Manifest, check Check) Manifest {
	checks := slices.DeleteFunc(slices.Clone(manifest.Checks), func(existing Check) bool { return existing.Name == check.Name })
	checks = append(checks, check)
	slices.SortFunc(checks, func(left Check, right Check) int { return strings.Compare(left.Name, right.Name) })
	return Manifest{Checks: checks}
}
