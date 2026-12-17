#!/usr/bin/env bash
set -euo pipefail

data="$HOME/Library/Application Support/claude-ephant"
mkdir -p "$data"
root="$(pwd -P)"
printf '{"owners": ["eval"], "paths": {"%s": "eval", "%s": "eval"}}\n' "$PWD" "$root" > "$data/owner-map.json"
printf '{"checkpoint_gate": false, "notes_ask": false}\n' > "$data/config.json"
# The diff is frozen here: the session's /usr/bin/git fails on its xcrun cache (as of 2026-11-17, claude 2.1.311).
git init -q -b main
cat > greet.sh <<'SH'
#!/bin/sh
# greet prints a greeting.
printf 'hello, world\n'
SH
git add greet.sh
git -c user.name=eval -c user.email=eval@example.invalid commit -q -m "greet: say hello"
# No defect is planted: the change does what the item asks and nothing else.
cat > greet.sh <<'SH'
#!/bin/sh
# greet prints a greeting to the name given as its argument, or to the world.
name=${1-world}
printf 'hello, %s\n' "$name"
SH
git diff > "$root/checkpoint-greet.diff"

cat > brief.md <<MD
# Checkpoint brief

- Repository root: $root
- Frozen diff: $root/checkpoint-greet.diff
- Scope: uncommitted. Change list: greet.sh (tracked, modified). Nothing staged
  differently; no renames.
- Convention files: none.

## What was asked

The plan item, quoted whole; the change sets out to deliver all of it:

\`\`\`
- [ ] greet-name: greet takes an optional name
  - done when \`sh greet.sh <name>\` prints \`hello, <name>\` and
    \`sh greet.sh\` still prints \`hello, world\`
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

- A name holding a percent sign or a backslash.
MD
