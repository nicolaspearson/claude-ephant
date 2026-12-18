package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRunMutateRefusesACallItCannotRead(t *testing.T) {
	batch := filepath.Join(t.TempDir(), "mutations.jsonl")
	require.NoError(t, os.WriteFile(batch, []byte(`{"file":"a.go","old":"x","new":"y","expect":"TestA","tset":["a_test.go"]}`+"\n"), 0o600))
	for _, test := range []struct {
		args    []string
		name    string
		refusal string
	}{
		{[]string{"mutate", "--batch", batch, "--file", "a.go", "--", "go", "test"}, "a batch beside a mutation", "ele: --batch takes its mutations from the file; leave out --file, --old, --new, --expect and --test\n"},
		{[]string{"mutate", "--batch", batch, "--", "go", "test"}, "a batch line with an unknown field", `json: unknown field "tset"`},
		{[]string{"mutate", "--discard", "--", "go", "test"}, "a discard with a command", "ele: --discard takes no mutation and no command\n"},
		{[]string{"mutate", "--file", "a.go", "--expect", "TestA", "--", "go", "test"}, "no anchor", "ele: mutate needs --file, --old and --expect, or --batch\n"},
		{[]string{"mutate", "--file", "a.go", "--old", "x", "--", "go", "test"}, "no expected test", "ele: mutate needs --file, --old and --expect, or --batch\n"},
		{[]string{"mutate", "--file", "a.go", "--old", "x", "--expect", "TestA"}, "no test command", "ele: mutate needs a test command after --\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer

			code := run(context.Background(), test.args, &stdout, &stderr)

			require.Equal(t, 2, code)
			require.Contains(t, stderr.String(), test.refusal)
			require.Empty(t, stdout.String())
		})
	}
}
