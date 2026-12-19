package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
	"syscall"
	"time"

	"github.com/nicolaspearson/claude-ephant/internal/checkpoint"
)

func mutate(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("mutate", stderr)
	batch := flags.String("batch", "", "a `file` of mutations, one JSON object a line with file, old, new, expect and optionally name and test")
	discard := flags.Bool("discard", false, "clear a killed call's journal without restoring its file")
	expect := flags.String("expect", "", "the `test` the mutation must turn red, as the runner prints its name")
	file := flags.String("file", "", "the `path` to mutate")
	logPath := flags.String("log", "", "capture the test command's output to this `file`, by default beside the run's markers")
	newText := flags.String("new", "", "the `text` that replaces the anchor")
	oldText := flags.String("old", "", "the anchor `text`, which must occur exactly once in the file")
	var tests repeatedFlag
	flags.Var(&tests, "test", "a test file `path` the mutation's test lives in; a red counted in an open run is credited to a later call of the session naming the same test files, while they and the mutated file are unchanged; repeatable")
	timeout := flags.Duration("timeout", 10*time.Minute, "kill each test command run past this `duration`")
	before, command := args, []string(nil)
	if at := slices.Index(args, "--"); at >= 0 {
		before, command = args[:at], args[at+1:]
	}
	if err := flags.Parse(before); err != nil || flags.NArg() > 0 {
		return rejectCall(flags, err, stdout, stderr)
	}
	refuse := func(reason string) int {
		fmt.Fprintf(stderr, "ele: %s\n", reason)
		return rejectCall(flags, nil, stdout, stderr)
	}
	directory, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	if *discard {
		if *batch != "" || *file != "" || len(command) > 0 {
			return refuse("--discard takes no mutation and no command")
		}
		cleared, discardErr := checkpoint.DiscardJournal(ctx, directory)
		if discardErr != nil {
			fmt.Fprintf(stderr, "ele: %v\n", discardErr)
			return 1
		}
		fmt.Fprintf(stdout, "discarded %s\n", cleared)
		return 0
	}
	if len(command) == 0 {
		return refuse("mutate needs a test command after --")
	}
	if *timeout <= 0 {
		return refuse("--timeout must be positive")
	}
	var mutations []checkpoint.Mutation
	switch {
	case *batch != "" && (*file != "" || *oldText != "" || *newText != "" || *expect != "" || len(tests) > 0):
		return refuse("--batch takes its mutations from the file; leave out --file, --old, --new, --expect and --test")
	case *batch != "":
		mutations, err = readBatch(*batch)
		if err != nil {
			return refuse(err.Error())
		}
	case *file == "" || *expect == "" || *oldText == "":
		return refuse("mutate needs --file, --old and --expect, or --batch")
	default:
		mutations = []checkpoint.Mutation{{Expect: *expect, File: *file, New: *newText, Old: *oldText, Tests: tests}}
	}
	options := checkpoint.MutateOptions{
		Command:   command,
		Directory: directory,
		Log:       *logPath,
		Mutations: mutations,
		Output:    stdout,
		Session:   checkpoint.Session(),
		Timeout:   *timeout,
	}
	// An interrupt kills the test's process group and restores the file, where a bare exit would leave both.
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := checkpoint.Mutate(ctx, options); err != nil {
		fmt.Fprintf(stderr, "ele: %v\n", err)
		return 1
	}
	return 0
}

func readBatch(path string) ([]checkpoint.Mutation, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var mutations []checkpoint.Mutation
	scanner := bufio.NewScanner(bytes.NewReader(content))
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for number := 1; scanner.Scan(); number++ {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		decoder := json.NewDecoder(bytes.NewReader(line))
		decoder.DisallowUnknownFields()
		var mutation checkpoint.Mutation
		if err := decoder.Decode(&mutation); err != nil {
			return nil, fmt.Errorf("%s line %d: %w", path, number, err)
		}
		mutations = append(mutations, mutation)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if len(mutations) == 0 {
		return nil, errors.New(path + " holds no mutation")
	}
	return mutations, nil
}
