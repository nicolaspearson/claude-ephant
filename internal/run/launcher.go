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
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	gitBlockKey = "url.ele-run-no-push://.pushInsteadOf"
	gitCount    = "GIT_CONFIG_COUNT"
)

var gitVersion = regexp.MustCompile(`git version (\d+)\.(\d+)`)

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
// name, by path and by file:// URL exits 128 under it and a fetch still works. git applies pushInsteadOf only to a
// remote's url, never to its pushurl, so an empty pushurl entry for each named remote comes first: as of 2026-12-12
// (git 2.56.1) one clears the remote's pushurls, its own config's and any a script sets later, and the push falls back
// to the url the block rewrites. Its entries are numbered after the caller's own GIT_CONFIG_COUNT entries, which it
// carries: as of 2026-12-11 (Rex 1.0.1) a tab starts from the login shell's environment, and a count raised past
// entries the tab lacks fails every git command there.
func GitBlock(remotes ...string) []string {
	count, err := strconv.Atoi(os.Getenv(gitCount))
	if err != nil || count < 0 {
		count = 0
	}
	block := []string{fmt.Sprintf("%s=%d", gitCount, count+len(remotes)+1)}
	for entry := range count {
		for _, prefix := range []string{"GIT_CONFIG_KEY_", "GIT_CONFIG_VALUE_"} {
			name := prefix + strconv.Itoa(entry)
			block = append(block, name+"="+os.Getenv(name))
		}
	}
	keys := make([]string, 0, len(remotes)+1)
	for _, remote := range remotes {
		keys = append(keys, "remote."+remote+".pushurl")
	}
	for _, key := range append(keys, gitBlockKey) {
		block = append(block, fmt.Sprintf("GIT_CONFIG_KEY_%d=%s", count, key), fmt.Sprintf("GIT_CONFIG_VALUE_%d=", count))
		count++
	}
	return block
}

// Remotes names the checkout's remotes, for GitBlock to clear each one's pushurl. git clears a list with an empty
// value from 2.46.0, as its remote.<name>.pushurl documentation says; an older git appends the empty value, and a push
// to the remote's pushurl still lands, so a checkout whose remote sets one is refused under it. The git asked is the
// one this process finds, the coordinator's, not the one a tab's login shell finds.
func Remotes(ctx context.Context, checkout string) ([]string, error) {
	listed, err := git(ctx, checkout, "remote")
	if err != nil {
		return nil, err
	}
	pushURLs, err := git(ctx, checkout, "config", "--name-only", "--get-regexp", `^remote\..*\.pushurl$`)
	// config exits 1 where no key matches.
	if exit := (*exec.ExitError)(nil); errors.As(err, &exit) && exit.ExitCode() == 1 {
		return strings.Fields(listed), nil
	}
	if err != nil {
		return nil, err
	}
	version, err := git(ctx, checkout, "version")
	if err != nil {
		return nil, err
	}
	if !clearsPushURL(version) {
		// --name-only prints a key once for each of its values.
		keys := strings.Fields(pushURLs)
		slices.Sort(keys)
		return nil, fmt.Errorf("%s sets %s; %s cannot clear a pushurl for a tab, so a tab's push would land; git 2.46 or later can", checkout, strings.Join(slices.Compact(keys), ", "), strings.TrimSpace(version))
	}
	return strings.Fields(listed), nil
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
		return Launched{}, fmt.Errorf("rex window new printed no window_id: %s; a window named %s may be open", strings.TrimSpace(string(output)), launch.Label)
	}
	launched := Launched{Window: fmt.Sprint(opened.WindowID)}
	if len(opened.BlockIDs) > 0 {
		launched.Block = fmt.Sprint(opened.BlockIDs[0])
	}
	return launched, nil
}

func clearsPushURL(version string) bool {
	match := gitVersion.FindStringSubmatch(version)
	if match == nil {
		return false
	}
	major, _ := strconv.Atoi(match[1])
	minor, _ := strconv.Atoi(match[2])
	return major > 2 || major == 2 && minor >= 46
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
