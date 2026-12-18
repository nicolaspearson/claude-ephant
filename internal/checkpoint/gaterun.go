package checkpoint

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	markCopies    = ".d"
	planCheckName = "ele plan check"
)

type GateRunOptions struct {
	Only []OnlyCheck
	// PlanCheck returns a plan's warnings as text; its error is a plan that does not read or parse, the one plan result that fails the gate.
	PlanCheck  func(path string) (string, error)
	Plans      []string
	Reads      []string
	Root       string
	Scratchpad string
	Stdout     io.Writer
}

type OnlyCheck struct {
	Name     string
	Packages []string
}

type plannedCheck struct {
	command string
	name    string
}

type roundMark struct {
	Capped int         `json:"capped,omitempty"`
	Checks []string    `json:"checks"`
	Head   string      `json:"head"`
	Paths  []StatePath `json:"paths"`
	Reads  []string    `json:"reads,omitempty"`
}

// GateRun runs one gate round and returns its exit: 1 where any check, or a plan that does not read or parse, failed. Without Only it is a checkpoint's gate, replacing gate.log and deleting the regate files; with Only a rerun round appended to regate.log.
func GateRun(ctx context.Context, manifest Manifest, options GateRunOptions) (int, error) {
	planned, err := planRound(manifest, options)
	if err != nil {
		return 0, err
	}
	logName, markName := "gate.log", "gate.start"
	flags := os.O_CREATE | os.O_WRONLY | os.O_TRUNC
	if len(options.Only) > 0 {
		logName, markName = "regate.log", "regate.start"
		flags = os.O_CREATE | os.O_WRONLY | os.O_APPEND
	} else {
		for _, name := range []string{"regate.log", "regate.start", "regate.start" + markCopies} {
			if removeErr := os.RemoveAll(filepath.Join(options.Scratchpad, name)); removeErr != nil {
				return 0, removeErr
			}
		}
	}
	names := make([]string, 0, len(planned)+len(options.Plans))
	for _, check := range planned {
		names = append(names, check.name)
	}
	for _, plan := range options.Plans {
		names = append(names, planCheckName+" "+plan)
	}
	// Written before any check runs: its mtime is the mark a later round lists edits against.
	if err = writeMark(ctx, options.Root, filepath.Join(options.Scratchpad, markName), names, options.Reads); err != nil {
		return 0, err
	}
	logFile, err := os.OpenFile(filepath.Join(options.Scratchpad, logName), flags, 0o600)
	if err != nil {
		return 0, err
	}
	defer logFile.Close()
	fmt.Fprintf(logFile, "== round: %s\n", strings.Join(names, ", "))
	var failed []string
	for _, check := range planned {
		fmt.Fprintf(options.Stdout, "run %s: %s\n", check.name, check.command)
		fmt.Fprintf(logFile, "== %s: %s\n", check.name, check.command)
		code := runCheck(ctx, options.Root, check.command, logFile)
		fmt.Fprintf(logFile, "== %s exit %d\n", check.name, code)
		if code != 0 {
			failed = append(failed, check.name)
		}
	}
	for _, plan := range options.Plans {
		name := planCheckName + " " + plan
		fmt.Fprintf(options.Stdout, "run %s\n", name)
		fmt.Fprintf(logFile, "== %s\n", name)
		report, planErr := options.PlanCheck(plan)
		fmt.Fprint(logFile, report)
		if planErr != nil {
			fmt.Fprintf(logFile, "ele: %v\n== %s exit 1\n", planErr, name)
			failed = append(failed, name)
			continue
		}
		fmt.Fprintf(logFile, "== %s exit 0; warnings above never fail the round\n", name)
	}
	last := "gate exit 0"
	if len(failed) > 0 {
		last = "gate exit 1: failed " + strings.Join(failed, ", ")
	}
	fmt.Fprintln(logFile, last)
	fmt.Fprintln(options.Stdout, last)
	if err := logFile.Close(); err != nil {
		return 0, err
	}
	if len(failed) > 0 {
		return 1, nil
	}
	return 0, nil
}

// ParseOnly reads `<check>[=<package>,<package>...]`.
func ParseOnly(value string) OnlyCheck {
	name, packages, _ := strings.Cut(value, "=")
	only := OnlyCheck{Name: name}
	for named := range strings.SplitSeq(packages, ",") {
		if named = strings.TrimSpace(named); named != "" {
			only.Packages = append(only.Packages, named)
		}
	}
	return only
}

// planRound picks each check's forced form in every round: without Only it cannot tell a checkpoint's first gate from a full rerun after a fix.
func planRound(manifest Manifest, options GateRunOptions) ([]plannedCheck, error) {
	if len(options.Only) > 0 && len(options.Reads) > 0 {
		return nil, errors.New("--only names a rerun round's checks; --reads narrows a checkpoint's gate, so give one or the other")
	}
	var planned []plannedCheck
	if len(options.Only) == 0 {
		for _, check := range manifest.Checks {
			if len(options.Reads) == 0 || check.ReadsAny(options.Reads) {
				planned = append(planned, plannedCheck{command: check.Forced, name: check.Name})
			}
		}
		return planned, nil
	}
	for _, only := range options.Only {
		check, ok := manifest.check(only.Name)
		if !ok {
			return nil, fmt.Errorf("the CI manifest holds no check %q", only.Name)
		}
		command := check.Forced
		if len(only.Packages) > 0 && check.splits() {
			command = strings.ReplaceAll(check.PerPackage, packagesPlaceholder, strings.Join(only.Packages, " "))
		}
		planned = append(planned, plannedCheck{command: command, name: check.Name})
	}
	return planned, nil
}

func runCheck(ctx context.Context, root string, command string, output io.Writer) int {
	shell := exec.CommandContext(ctx, "sh", "-c", command)
	shell.Dir = root
	shell.Stdout = output
	shell.Stderr = output
	err := shell.Run()
	var exitErr *exec.ExitError
	switch {
	case err == nil:
		return 0
	case errors.As(err, &exitErr) && exitErr.ExitCode() > 0:
		return exitErr.ExitCode()
	}
	fmt.Fprintf(output, "ele: %v\n", err)
	return 1
}

// writeMark copies each dirty Go file beside the mark: the next round tells a comment-only edit against the bytes this round checked.
func writeMark(ctx context.Context, root string, file string, checks []string, reads []string) error {
	state, err := WriteState(ctx, root)
	if err != nil {
		return err
	}
	if err = os.RemoveAll(file + markCopies); err != nil {
		return err
	}
	for _, path := range state.Paths {
		if path.Hash != deleted && strings.HasSuffix(path.Path, ".go") {
			if err = copyFile(filepath.Join(root, filepath.FromSlash(path.Path)), filepath.Join(file+markCopies, filepath.FromSlash(path.Path))); err != nil {
				return err
			}
		}
	}
	content, err := json.MarshalIndent(roundMark{Capped: state.Capped, Checks: checks, Head: state.Head, Paths: state.Paths, Reads: reads}, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(file, append(content, '\n'), 0o600)
}
