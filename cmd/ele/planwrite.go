package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nicolaspearson/claude-ephant/internal/checkpoint"
	"github.com/nicolaspearson/claude-ephant/internal/harness"
	"github.com/nicolaspearson/claude-ephant/internal/plan"
	"github.com/nicolaspearson/claude-ephant/internal/redact"
)

const (
	statusBlock    = "block"
	statusInbox    = "inbox"
	statusProgress = "progress"
	statusTick     = "tick"
)

type statusPlan struct {
	content  []byte
	file     string
	mode     fs.FileMode
	relative string
	root     string
}

func blockPlan(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("plan block", stderr)
	reason := flags.String("reason", "", "with no names, a prose blocked: line that holds the item until removed")
	remove := flags.Bool("remove", false, "drop the names given from the item's blocked: lines, deleting a line whose last name goes; with no names, delete every blocked: line of the item")
	undo := flags.Bool("undo", false, "revert this session's last recorded write to the item, a block write")
	arguments, err := parseInterspersed(flags, args)
	if err != nil || len(arguments) < 2 {
		return rejectCall(flags, err, stdout, stderr)
	}
	given := strings.Join(arguments[2:], " ")
	head, tail, semicolon := strings.Cut(given, ";")
	var names []string
	for listed := range strings.SplitSeq(head, ",") {
		if listed = strings.TrimSpace(listed); listed != "" {
			names = append(names, listed)
		}
	}
	switch {
	case *undo && (given != "" || *reason != "" || *remove),
		*remove && (*reason != "" || semicolon),
		given != "" && *reason != "",
		!*undo && !*remove && given == "" && *reason == "":
		return rejectCall(flags, nil, stdout, stderr)
	}
	target, ok := openStatusPlan(arguments[0], stderr)
	if !ok {
		return 1
	}
	item := arguments[1]
	if *undo {
		return undoStatus(ctx, target, statusBlock, item, stdout, stderr)
	}
	var edited []byte
	var write plan.Write
	message := fmt.Sprintf("Wrote %s's blocked: line in %s.", item, target.relative)
	switch {
	case *remove && len(names) == 0:
		edited, write, err = plan.Unblock(target.content, item, nil)
		message = fmt.Sprintf("Deleted %s's blocked: lines in %s.", item, target.relative)
	case *remove:
		edited, write, err = plan.Unblock(target.content, item, names)
		message = fmt.Sprintf("Removed %s from %s's blocked: lines in %s.", strings.Join(names, ", "), item, target.relative)
	default:
		edited, write, err = plan.Block(target.content, item, names, strings.TrimSpace(tail+*reason))
	}
	if err != nil {
		return failRun(stderr, err)
	}
	return recordStatusWrite(ctx, target, statusBlock, edited, write, 0, message, stdout, stderr)
}

func inboxPlan(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("plan inbox", stderr)
	undo := flags.Bool("undo", false, "revert this session's last recorded inbox entry in the plan")
	arguments, err := parseInterspersed(flags, args)
	if err != nil || len(arguments) == 0 || (*undo && len(arguments) > 1) || (!*undo && len(arguments) < 2) {
		return rejectCall(flags, err, stdout, stderr)
	}
	target, ok := openStatusPlan(arguments[0], stderr)
	if !ok {
		return 1
	}
	if *undo {
		return undoStatus(ctx, target, statusInbox, "", stdout, stderr)
	}
	edited, write, err := plan.Inbox(target.content, planClock(), strings.Join(arguments[1:], " "))
	if err != nil {
		return failRun(stderr, err)
	}
	return recordStatusWrite(ctx, target, statusInbox, edited, write, 0, fmt.Sprintf("Added an inbox entry to %s.", target.relative), stdout, stderr)
}

func openStatusPlan(argument string, stderr io.Writer) (statusPlan, bool) {
	root, err := checkoutRoot()
	if err != nil {
		failRun(stderr, err)
		return statusPlan{}, false
	}
	relative, err := planPath(root, argument)
	if err != nil {
		failRun(stderr, err)
		return statusPlan{}, false
	}
	file := filepath.Join(root, filepath.FromSlash(relative))
	info, err := os.Stat(file)
	if err != nil {
		failRun(stderr, fmt.Errorf("%s is not in this checkout", relative))
		return statusPlan{}, false
	}
	content, err := readPlan(root, relative)
	if err != nil {
		failRun(stderr, err)
		return statusPlan{}, false
	}
	return statusPlan{content: content, file: file, mode: info.Mode().Perm(), relative: relative, root: root}, true
}

func progressPlan(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("plan progress", stderr)
	done := flags.String("done", "", "what was done, the as of <today>: line")
	next := flags.String("next", "", "what is next, the next: line")
	undo := flags.Bool("undo", false, "revert this session's last recorded write to the item, a progress write")
	arguments, err := parseInterspersed(flags, args)
	if err != nil || len(arguments) != 2 || (*undo && (*done != "" || *next != "")) || (!*undo && (*done == "" || *next == "")) {
		return rejectCall(flags, err, stdout, stderr)
	}
	target, ok := openStatusPlan(arguments[0], stderr)
	if !ok {
		return 1
	}
	item := arguments[1]
	if *undo {
		return undoStatus(ctx, target, statusProgress, item, stdout, stderr)
	}
	edited, write, err := plan.Progress(target.content, item, planClock(), *done, *next)
	if err != nil {
		return failRun(stderr, err)
	}
	return recordStatusWrite(ctx, target, statusProgress, edited, write, 0, fmt.Sprintf("Wrote %s's progress in %s.", item, target.relative), stdout, stderr)
}

func recordStatusWrite(ctx context.Context, target statusPlan, kind string, edited []byte, write plan.Write, undoes int, message string, stdout io.Writer, stderr io.Writer) int {
	if err := os.WriteFile(target.file, edited, target.mode); err != nil {
		return failRun(stderr, err)
	}
	session := checkpoint.Session()
	if session == "" {
		fmt.Fprintf(stdout, "%s %s is unset, so nothing is recorded and --undo cannot revert it.\n", message, harness.SessionVariable(os.Getenv))
		return 0
	}
	record := checkpoint.StatusWrite{At: planClock(), Item: write.Item, ItemAfter: write.ItemAfter, ItemBefore: write.ItemBefore, Kind: kind, Plan: target.relative, Undoes: undoes}
	for _, change := range write.Changes {
		record.Changes = append(record.Changes, checkpoint.FieldChange{After: change.After, Before: change.Before, Field: change.Field})
	}
	// An unrecorded write --undo could not revert, so it is put back.
	if err := checkpoint.RecordWrite(ctx, target.root, session, record); err != nil {
		if restoreErr := os.WriteFile(target.file, target.content, target.mode); restoreErr != nil {
			err = errors.Join(err, restoreErr)
		}
		return failRun(stderr, fmt.Errorf("not recorded, so the plan is left as it was: %w", err))
	}
	if undoes == 0 {
		message += " Recorded for this session; --undo reverts it."
	}
	fmt.Fprintln(stdout, message)
	return 0
}

func tickPlan(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := newFlagSet("plan tick", stderr)
	claim := flags.String("claim", "", "what was asserted, at which boundary, after the tick line's colon")
	commit := flags.String("commit", "", "the item whose commit the tick names, where a commit closing several items names its first; the item's own by default")
	undo := flags.Bool("undo", false, "revert this session's last recorded write to the item, a tick")
	arguments, err := parseInterspersed(flags, args)
	if err != nil || len(arguments) != 2 || (*undo && (*claim != "" || *commit != "")) || (!*undo && *claim == "") {
		return rejectCall(flags, err, stdout, stderr)
	}
	target, ok := openStatusPlan(arguments[0], stderr)
	if !ok {
		return 1
	}
	item := arguments[1]
	if *undo {
		return undoStatus(ctx, target, statusTick, item, stdout, stderr)
	}
	edited, write, err := plan.Ticked(target.content, item, cmp.Or(*commit, item), *claim)
	if err != nil {
		return failRun(stderr, err)
	}
	return recordStatusWrite(ctx, target, statusTick, edited, write, 0, fmt.Sprintf("Ticked %s in %s.", item, target.relative), stdout, stderr)
}

func undoStatus(ctx context.Context, target statusPlan, kind string, item string, stdout io.Writer, stderr io.Writer) int {
	session := checkpoint.Session()
	if session == "" {
		return failRun(stderr, fmt.Errorf("%s is unset, so no write is recorded to revert", harness.SessionVariable(os.Getenv)))
	}
	writes, err := checkpoint.StatusWrites(ctx, target.root, session)
	if err != nil {
		return failRun(stderr, err)
	}
	what := item
	if item == "" {
		what = "the inbox"
	}
	last, ok := checkpoint.LastWrite(writes, target.relative, item)
	switch {
	case !ok:
		return failRun(stderr, fmt.Errorf("this session recorded no write to %s of %s to revert", what, target.relative))
	case last.Kind != kind:
		return failRun(stderr, fmt.Errorf("the last recorded write to %s of %s is a %s write; ele plan %s --undo reverts it", what, target.relative, last.Kind, last.Kind))
	}
	var edited []byte
	if kind == statusInbox {
		edited, err = plan.Uninboxed(target.content, last.Changes[0].After)
	} else {
		edited, err = plan.Revert(target.content, item, last.ItemBefore, last.ItemAfter)
	}
	if err != nil {
		return failRun(stderr, err)
	}
	reverted := plan.Write{Item: item, ItemAfter: last.ItemBefore, ItemBefore: last.ItemAfter}
	for _, change := range slices.Backward(last.Changes) {
		reverted.Changes = append(reverted.Changes, plan.Change{After: change.Before, Before: change.After, Field: change.Field})
	}
	message := fmt.Sprintf("Reverted the %s write to %s of %s.", kind, what, target.relative)
	if item == "" {
		message = redact.Redact(fmt.Sprintf("Deleted the inbox entry %q from %s.", strings.TrimPrefix(last.Changes[0].After, "- "), target.relative))
	}
	return recordStatusWrite(ctx, target, kind, edited, reverted, last.Sequence, message, stdout, stderr)
}
