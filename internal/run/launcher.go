package run

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	gitBlockKey = "url.ele-run-no-push://.pushInsteadOf"
	gitCount    = "GIT_CONFIG_COUNT"
)

// Launch is one tab's opening: Arguments run with no shell in Directory, Environment's NAME=VALUE pairs added to the
// environment the tab starts from.
type Launch struct {
	Arguments   []string
	Directory   string
	Environment []string
	Label       string
}

type Launched struct {
	Block  string
	Window string
}

type Launcher interface {
	Close(ctx context.Context, window string) error
	Open(ctx context.Context, launch Launch) (Launched, error)
}

// Rex opens a tab as a Rex window, the one terminal a run's tabs are built for.
type Rex struct{}

// GitBlock is the environment that fails every push from a tab: an empty pushInsteadOf value is a prefix of every push
// URL, which git then rewrites to a scheme no remote helper serves. As of 2026-12-11 (git 2.56.1) a push by remote
// name, by path and by file:// URL exits 128 under it and a fetch still works. Its entry is numbered after the
// caller's own GIT_CONFIG_COUNT entries, which it carries: as of 2026-12-11 (Rex 1.0.1) a tab starts from the login
// shell's environment, and a count raised past entries the tab lacks fails every git command there.
func GitBlock() []string {
	count, err := strconv.Atoi(os.Getenv(gitCount))
	if err != nil || count < 0 {
		count = 0
	}
	block := []string{fmt.Sprintf("%s=%d", gitCount, count+1)}
	for entry := range count {
		for _, prefix := range []string{"GIT_CONFIG_KEY_", "GIT_CONFIG_VALUE_"} {
			name := prefix + strconv.Itoa(entry)
			block = append(block, name+"="+os.Getenv(name))
		}
	}
	return append(block, fmt.Sprintf("GIT_CONFIG_KEY_%d=%s", count, gitBlockKey), fmt.Sprintf("GIT_CONFIG_VALUE_%d=", count))
}

func (Rex) Close(ctx context.Context, window string) error {
	_, err := rex(ctx, "window", "close", window)
	return err
}

func (Rex) Open(ctx context.Context, launch Launch) (Launched, error) {
	args := []string{"window", "new", launch.Label, "-c", launch.Directory, "--focus=false", "--json"}
	for _, pair := range launch.Environment {
		args = append(args, "--env", pair)
	}
	output, err := rex(ctx, append(append(args, "--"), launch.Arguments...)...)
	if err != nil {
		return Launched{}, err
	}
	// An id is kept as Rex prints it, a string or a number.
	var opened struct {
		BlockIDs []any `json:"block_ids"`
		WindowID any   `json:"window_id"`
	}
	decoder := json.NewDecoder(bytes.NewReader(output))
	decoder.UseNumber()
	if err = decoder.Decode(&opened); err != nil || opened.WindowID == nil {
		return Launched{}, fmt.Errorf("rex window new printed no window_id: %s", strings.TrimSpace(string(output)))
	}
	launched := Launched{Window: fmt.Sprint(opened.WindowID)}
	if len(opened.BlockIDs) > 0 {
		launched.Block = fmt.Sprint(opened.BlockIDs[0])
	}
	return launched, nil
}

func rex(ctx context.Context, args ...string) ([]byte, error) {
	binary, err := exec.LookPath("rex")
	if err != nil {
		binary = filepath.Join(os.Getenv("REX_BIN_DIR"), "rex")
		if info, statErr := os.Stat(binary); os.Getenv("REX_BIN_DIR") == "" || statErr != nil || info.IsDir() {
			return nil, errors.New("rex is not on PATH and REX_BIN_DIR names none; a run needs Rex")
		}
	}
	var stdout, stderr bytes.Buffer
	command := exec.CommandContext(ctx, binary, args...)
	command.Stdout, command.Stderr = &stdout, &stderr
	if err = command.Run(); err != nil {
		return nil, fmt.Errorf("rex %s: %w: %s", strings.Join(args[:min(2, len(args))], " "), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.Bytes(), nil
}
