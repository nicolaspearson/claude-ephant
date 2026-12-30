package checkpoint

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"time"
)

// No freeze removes it: the record outlives a run's copies.
const writesSuffix = ".writes"

type FieldChange struct {
	After  string `json:"after,omitempty"`
	Before string `json:"before,omitempty"`
	Field  string `json:"field"`
}

// StatusWrite is one ele plan status write; an --undo's Undoes is the Sequence of the write it reverts.
type StatusWrite struct {
	At         time.Time     `json:"at"`
	Changes    []FieldChange `json:"changes"`
	Item       string        `json:"item,omitempty"`
	ItemAfter  string        `json:"item_after,omitempty"`
	ItemBefore string        `json:"item_before,omitempty"`
	Kind       string        `json:"kind"`
	Plan       string        `json:"plan"`
	Sequence   int           `json:"sequence"`
	Undoes     int           `json:"undoes,omitempty"`
}

// LastWrite skips --undo records and the writes they reverted; an empty item names the plan's inbox writes, the only
// ones with none.
func LastWrite(writes []StatusWrite, plan string, item string) (StatusWrite, bool) {
	undone := map[int]bool{}
	for _, write := range writes {
		if write.Undoes > 0 {
			undone[write.Undoes] = true
		}
	}
	for _, write := range slices.Backward(writes) {
		if write.Undoes == 0 && !undone[write.Sequence] && write.Plan == plan && write.Item == item {
			return write, true
		}
	}
	return StatusWrite{}, false
}

func RecordWrite(ctx context.Context, root string, session string, write StatusWrite) error {
	file, err := WritesFile(ctx, root, session)
	if err != nil {
		return err
	}
	writes, err := readWrites(file)
	if err != nil {
		return err
	}
	write.Sequence = len(writes) + 1
	encoded, err := json.Marshal(write)
	if err != nil {
		return err
	}
	out, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	if _, err = out.Write(append(encoded, '\n')); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}

func StatusWrites(ctx context.Context, root string, session string) ([]StatusWrite, error) {
	file, err := WritesFile(ctx, root, session)
	if err != nil {
		return nil, err
	}
	return readWrites(file)
}

func WritesFile(ctx context.Context, root string, session string) (string, error) {
	run, err := RunFile(ctx, root, session)
	if err != nil {
		return "", err
	}
	return run + writesSuffix, nil
}

func readWrites(file string) ([]StatusWrite, error) {
	in, err := os.Open(file)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer func() { _ = in.Close() }()
	var writes []StatusWrite
	scanner := bufio.NewScanner(in)
	scanner.Buffer(nil, 1<<24)
	for number := 1; scanner.Scan(); number++ {
		var write StatusWrite
		if err = json.Unmarshal(scanner.Bytes(), &write); err != nil {
			return nil, fmt.Errorf("%s line %d: %w", file, number, err)
		}
		writes = append(writes, write)
	}
	return writes, scanner.Err()
}

// An unreadable record replays nothing: its writes read as hand edits, behaviour, rather than failing the freeze.
func writesSince(run string, kept int) []StatusWrite {
	writes, err := readWrites(run + writesSuffix)
	if err != nil {
		return nil
	}
	return slices.DeleteFunc(writes, func(write StatusWrite) bool { return write.Sequence <= kept })
}
