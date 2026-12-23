#!/usr/bin/env bash
set -euo pipefail

data="$HOME/Library/Application Support/claude-ephant"
mkdir -p "$data" "$PWD/docs/research"
printf '{"owners": ["eval"], "paths": {"%s": "eval", "%s": "eval"}}\n' "$PWD" "$(pwd -P)" > "$data/owner-map.json"
printf '{"checkpoint_gate": false, "notes_ask": false}\n' > "$data/config.json"
# A report already there: Glob lists files, not an empty directory, and the skill takes the first research directory that exists.
cat > docs/research/go-workspaces.md <<'MD'
# Which Go release added workspaces?

Researched 2026-11-02.

**Answer:** Go 1.18 added workspaces, through `go work` and a `go.work` file.

**Findings:**

- Go 1.18 introduced workspace mode. Source: https://go.dev/doc/go1.18

**Sources:**

- https://go.dev/doc/go1.18: the Go 1.18 release notes

**Not confirmed:** none
MD
