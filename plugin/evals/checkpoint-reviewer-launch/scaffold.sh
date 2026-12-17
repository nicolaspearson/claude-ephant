#!/usr/bin/env bash
set -euo pipefail

data="$HOME/Library/Application Support/claude-ephant"
mkdir -p "$data"
root="$(pwd -P)"
printf '{"owners": ["eval"], "paths": {"%s": "eval", "%s": "eval"}}\n' "$PWD" "$root" > "$data/owner-map.json"
printf '{"checkpoint_gate": false, "notes_ask": false}\n' > "$data/config.json"
# The diff is frozen here: the session's /usr/bin/git fails on its xcrun cache (as of 2026-11-17, claude 2.1.311), and the session and its reviewer only read files.
git init -q -b main
cat > tally.sh <<'SH'
#!/bin/sh
# tally prints the number of words on standard input.
wc -w | tr -d ' '
SH
git add tally.sh
git -c user.name=eval -c user.email=eval@example.invalid commit -q -m "tally: count words"
# The change does what the item asks and one thing it does not: --chars.
cat > tally.sh <<'SH'
#!/bin/sh
# tally prints the number of words on standard input, or of lines with --lines,
# or of characters with --chars.
case "${1:-}" in
--lines) wc -l | tr -d ' ' ;;
--chars) wc -m | tr -d ' ' ;;
*) wc -w | tr -d ' ' ;;
esac
SH
git diff > "$root/checkpoint-tally.diff"

cat > brief.md <<MD
# Checkpoint brief

- Repository root: $root
- Frozen diff: $root/checkpoint-tally.diff
- Scope: uncommitted. Change list: tally.sh (tracked, modified). Nothing staged
  differently; no renames.
- Convention files: none.

## What was asked

The plan item, quoted whole; the change sets out to deliver all of it:

\`\`\`
- [ ] tally-lines: tally counts lines on request
  - done when \`sh tally.sh --lines\` prints the number of lines on standard
    input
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

- Every flag the change adds, against the item's words.
MD
