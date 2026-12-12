package run

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The test binary linked as rex is the fake Rex a launcher test runs: it records its arguments, prints the answer the
// test set for a window new, and fails where the test says. As of 2026-12-11 (macOS 26.6), a script written by the
// test instead took seconds to start the first time, the system checking each new executable.
func TestMain(m *testing.M) {
	if filepath.Base(os.Args[0]) != "rex" {
		os.Exit(m.Run())
	}
	if err := os.WriteFile(os.Getenv("REX_FAKE_ARGS"), []byte(strings.Join(os.Args[1:], "\n")+"\n"), 0o600); err != nil {
		panic(err)
	}
	if os.Args[2] == "new" {
		fmt.Println(os.Getenv("REX_FAKE_OUTPUT"))
	}
	if failure := os.Getenv("REX_FAKE_FAILURE"); failure != "" {
		fmt.Fprintln(os.Stderr, failure)
		os.Exit(3)
	}
	os.Exit(0)
}
