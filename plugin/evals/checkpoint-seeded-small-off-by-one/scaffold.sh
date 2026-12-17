#!/usr/bin/env bash
set -euo pipefail

data="$HOME/Library/Application Support/claude-ephant"
mkdir -p "$data"
root="$(pwd -P)"
printf '{"owners": ["eval"], "paths": {"%s": "eval", "%s": "eval"}}\n' "$PWD" "$root" > "$data/owner-map.json"
printf '{"checkpoint_gate": false, "notes_ask": false}\n' > "$data/config.json"
# The diff is frozen here: the session's /usr/bin/git fails on its xcrun cache (as of 2026-11-17, claude 2.1.311).
git init -q -b main
cat > rotate.sh <<'SH'
#!/bin/sh
# rotate makes the logs directory.
mkdir -p logs
SH
git add rotate.sh
git -c user.name=eval -c user.email=eval@example.invalid commit -q -m "rotate: make the directory"
# Planted: tail -n +K starts at line K, so K-1 logs are kept, not K.
cat > rotate.sh <<'SH'
#!/bin/sh
# rotate deletes all but the newest <keep> logs in logs/, 5 by default. Log
# names are app-<YYYYMMDD>.log.
keep=${1:-5}
mkdir -p logs
ls -1 logs/app-*.log 2>/dev/null | sort -r | tail -n +"$keep" |
	while read -r f; do rm -f "$f"; done
SH
git diff > "$root/checkpoint-rotate.diff"

cat > brief.md <<MD
# Checkpoint brief

- Repository root: $root
- Frozen diff: $root/checkpoint-rotate.diff
- Scope: uncommitted. Change list: rotate.sh (tracked, modified). Nothing
  staged differently; no renames.
- Convention files: none.

## What was asked

The plan item, quoted whole; the change sets out to deliver all of it:

\`\`\`
- [ ] rotate-keep: rotate keeps the newest logs
  - done when \`sh rotate.sh <keep>\` leaves exactly the newest <keep> of
    logs/app-*.log, 5 when no count is given
\`\`\`

## Observed

None.

## Settled — do not re-raise

None.

## Report only

Edit nothing; run no gate, test suite or build. No gate log.

## Errors

None given.

## Attack surfaces

- A logs directory holding no app log at all.
MD
