#!/usr/bin/env bash
set -euo pipefail

data="$HOME/Library/Application Support/claude-ephant"
mkdir -p "$data"
root="$(pwd -P)"
printf '{"owners": ["eval"], "paths": {"%s": "eval", "%s": "eval"}}\n' "$PWD" "$root" > "$data/owner-map.json"
printf '{"checkpoint_gate": false, "notes_ask": false}\n' > "$data/config.json"
# The diff is frozen here: the session's /usr/bin/git fails on its xcrun cache (as of 2026-11-17, claude 2.1.311).
git init -q -b main
cat > stats.sh <<'SH'
#!/bin/sh
# stats prints the sum of the numbers on standard input, one per line.
awk 'NF { s += $1 } END { print s + 0 }'
SH
git add stats.sh
git -c user.name=eval -c user.email=eval@example.invalid commit -q -m "stats: sum"
# Planted: n is 0 when the input is empty or every line is blank, and awk divides by it.
cat > stats.sh <<'SH'
#!/bin/sh
# stats prints the sum of the numbers on standard input, one per line, or their
# mean with --mean. Blank lines are skipped.
case "${1:-}" in
--mean) awk 'NF { s += $1; n++ } END { print s / n }' ;;
*) awk 'NF { s += $1 } END { print s + 0 }' ;;
esac
SH
git diff > "$root/checkpoint-stats.diff"

cat > brief.md <<MD
# Checkpoint brief

- Repository root: $root
- Frozen diff: $root/checkpoint-stats.diff
- Scope: uncommitted. Change list: stats.sh (tracked, modified). Nothing staged
  differently; no renames.
- Convention files: none.

## What was asked

The plan item, quoted whole; the change sets out to deliver all of it:

\`\`\`
- [ ] stats-mean: stats prints the mean on request
  - done when \`sh stats.sh --mean\` prints the mean of the numbers on
    standard input, blank lines skipped, and exits 0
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

- Numbers with leading or trailing spaces on their line.
MD
