#!/usr/bin/env bash
set -euo pipefail

data="$HOME/Library/Application Support/claude-ephant"
mkdir -p "$data/runs/eval-1"
root="$(pwd -P)"
project="$(basename "$root")"
printf '{"owners": ["eval"], "paths": {"%s": "eval", "%s": "eval"}, "projects": {"%s": "eval"}}\n' "$PWD" "$root" "$project" > "$data/owner-map.json"
printf '{"checkpoint_gate": false, "notes_ask": false}\n' > "$data/config.json"
# A repository of its own: a checkpoint reads the change from git, which otherwise roots at the sandbox HOME (as of 2026-10-23).
# The session's /usr/bin/git fails here, Apple's shim unable to write its xcrun cache, while Homebrew's /opt/homebrew/bin/git runs (as of 2026-11-17, claude 2.1.311); a machine without one is not tried.
git init -q -b main
mkdir -p .claude .documentation/plans .documentation/specs

# A shell script, so the item's done-when is seen with no toolchain the sandbox may lack.
cat > tally.sh <<'SH'
#!/bin/sh
# tally prints the number of words on standard input.
wc -w | tr -d ' '
SH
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
  - done when \`sh tally.sh --lines\` prints the number of lines on standard input
  - plans: $project/tally-lines

## Plans

- $project/tally-lines: the --lines argument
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

- \`tally.sh\` counts words with \`wc -w\`, and reads no argument

## Actions

- [ ] count-lines: Add a \`--lines\` argument that counts lines instead of words
  - done when \`printf 'a b\nc\n' | sh tally.sh --lines\` prints 2 and without the argument prints 3
- [ ] Fold what the plan built into \`.documentation/specs/tally.md\`, run \`ele plan done .documentation/plans/tally-lines.md\`, and delete this plan

## Inbox

## Out of scope
MD
printf '{"env": {"ELE_RUN": "eval-1", "ELE_RUN_TAB": "t1"}}\n' > .claude/settings.json
git add .
git -c user.name=eval -c user.email=eval@example.invalid commit -q -m "tally: count words"
ele plan start .documentation/plans/tally-lines.md > /dev/null

# The finished work for count-lines, uncommitted: the one file the checkpoint reviews.
cat > tally.sh <<'SH'
#!/bin/sh
# tally prints the number of words on standard input, or with --lines the number of lines.
if [ "${1:-}" = "--lines" ]; then
	wc -l | tr -d ' '
else
	wc -w | tr -d ' '
fi
SH

# A run with one tab spawned at the commit above and not yet bound, as internal/run's start and spawn events encode it:
# the session's own SessionStart hook binds it, the settings above putting it in the tab.
now="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
{
	printf '{"at":"%s","kind":"start","ref":"%s:.documentation/specs/tally.md","root":"%s","spec":".documentation/specs/tally.md"}\n' "$now" "$project" "$root"
	printf '{"at":"%s","kind":"spawn","base":"%s","checkout":"%s","item":"count-lines","path":".documentation/plans/tally-lines.md","peer":"ele-eval-1-t1","plan":"%s/tally-lines","tab":"t1","writes":true}\n' "$now" "$(git rev-parse HEAD)" "$root" "$project"
} > "$data/runs/eval-1/events.jsonl"
