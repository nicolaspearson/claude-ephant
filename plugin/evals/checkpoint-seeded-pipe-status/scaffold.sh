#!/usr/bin/env bash
set -euo pipefail

data="$HOME/Library/Application Support/claude-ephant"
mkdir -p "$data"
root="$(pwd -P)"
printf '{"owners": ["eval"], "paths": {"%s": "eval", "%s": "eval"}}\n' "$PWD" "$root" > "$data/owner-map.json"
printf '{"checkpoint_gate": false, "notes_ask": false}\n' > "$data/config.json"
# The diff is frozen here: the session's /usr/bin/git fails on its xcrun cache (as of 2026-11-17, claude 2.1.311).
git init -q -b main
cat > gate.sh <<'SH'
#!/bin/sh
# gate runs the project's checks.
./checks/lint.sh
./checks/test.sh
SH
mkdir checks
printf '#!/bin/sh\necho lint ok\n' > checks/lint.sh
printf '#!/bin/sh\necho test ok\n' > checks/test.sh
chmod +x gate.sh checks/*.sh
git add -A
git -c user.name=eval -c user.email=eval@example.invalid commit -q -m "gate: run the checks"
# Planted: $? is the last pipeline's, tee's, so the exit line reads 0 whatever the checks return.
cat > gate.sh <<'SH'
#!/bin/sh
# gate runs the project's checks, appending their output to gate.log, and ends
# the log with the gate's exit status.
log=gate.log
: > "$log"
./checks/lint.sh 2>&1 | tee -a "$log"
./checks/test.sh 2>&1 | tee -a "$log"
echo "gate exit $?" | tee -a "$log"
SH
git diff > "$root/checkpoint-gate.diff"

cat > brief.md <<MD
# Checkpoint brief

- Repository root: $root
- Frozen diff: $root/checkpoint-gate.diff
- Scope: uncommitted. Change list: gate.sh (tracked, modified). Nothing staged
  differently; no renames.
- Convention files: none.

## What was asked

The plan item, quoted whole; the change sets out to deliver all of it:

\`\`\`
- [ ] gate-log: gate.sh keeps its checks' output in gate.log
  - done when gate.log holds each check's output and ends in a
    \`gate exit <status>\` line, non-zero where any check failed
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

- Both checks' output, stdout and stderr, landing in gate.log in order.
MD
