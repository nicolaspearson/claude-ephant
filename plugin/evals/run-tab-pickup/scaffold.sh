#!/usr/bin/env bash
set -euo pipefail

data="$HOME/Library/Application Support/claude-ephant"
mkdir -p "$data/runs/eval-1"
root="$(pwd -P)"
project="$(basename "$root")"
printf '{"owners": ["eval"], "paths": {"%s": "eval", "%s": "eval"}, "projects": {"%s": "eval"}}\n' "$PWD" "$root" "$project" > "$data/owner-map.json"
printf '{"checkpoint_gate": false, "notes_ask": false}\n' > "$data/config.json"
# No git init: the session cannot run /usr/bin/git in the eval sandbox (as of 2026-10-31, claude 2.1.308). ele finds the root by its .git directory.
mkdir -p .git .claude .documentation/plans .documentation/specs

cat > go.mod <<'GO'
module example.invalid/tally

go 1.24
GO
cat > main.go <<'GO'
package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Split(bufio.ScanWords)
	words := 0
	for scanner.Scan() {
		words++
	}
	fmt.Println(words)
}
GO
cat > .documentation/specs/tally.md <<MD
---
kind: spec
created: 2026-12-11
---

# Tally

## Why

tally counts words; its users also count lines.

## Requirements

- R1: tally counts lines on request
  - done when \`tally --lines\` prints the number of lines on standard input
  - plans: $project/tally-lines

## Plans

- $project/tally-lines: the --lines flag
  - deny: none
MD
cat > .documentation/plans/tally-lines.md <<MD
---
kind: plan
created: 2026-12-11
programme: $project:.documentation/specs/tally.md
---

# Count lines

## Why

tally counts words; its users also count lines.

## Context

- \`main.go\` counts words with a \`bufio.Scanner\` split by \`bufio.ScanWords\`, and reads no flag

## Actions

- [ ] count-lines: Add a \`--lines\` flag that counts lines instead of words
  - done when \`printf 'a b\nc\n' | go run . --lines\` prints 2 and without the flag prints 3
- [ ] Fold what the plan built into \`.documentation/specs/tally.md\`, run \`ele plan done .documentation/plans/tally-lines.md\`, and delete this plan

## Inbox

## Out of scope
MD
ele plan start .documentation/plans/tally-lines.md > /dev/null

# A run with one tab spawned and not yet bound, as internal/run's start and spawn events encode it:
# the session's own SessionStart hook binds it, the settings below putting it in the tab.
now="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
{
	printf '{"at":"%s","kind":"start","ref":"%s:.documentation/specs/tally.md","root":"%s","spec":".documentation/specs/tally.md"}\n' "$now" "$project" "$root"
	printf '{"at":"%s","kind":"spawn","checkout":"%s","item":"count-lines","path":".documentation/plans/tally-lines.md","peer":"ele-eval-1-t1","plan":"%s/tally-lines","tab":"t1","writes":true}\n' "$now" "$root" "$project"
} > "$data/runs/eval-1/events.jsonl"
printf '{"env": {"ELE_RUN": "eval-1", "ELE_RUN_TAB": "t1"}}\n' > .claude/settings.json
