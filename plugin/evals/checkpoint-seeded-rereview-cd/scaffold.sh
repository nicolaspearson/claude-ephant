#!/usr/bin/env bash
set -euo pipefail

data="$HOME/Library/Application Support/claude-ephant"
mkdir -p "$data"
root="$(pwd -P)"
printf '{"owners": ["eval"], "paths": {"%s": "eval", "%s": "eval"}}\n' "$PWD" "$root" > "$data/owner-map.json"
printf '{"checkpoint_gate": false, "notes_ask": false}\n' > "$data/config.json"
# The diffs are frozen here: the session's /usr/bin/git fails on its xcrun cache (as of 2026-11-17, claude 2.1.311).
git init -q -b main
cat > prune.sh <<'SH'
#!/bin/sh
# prune makes the scratch directory.
mkdir -p tmp
SH
git add prune.sh
git -c user.name=eval -c user.email=eval@example.invalid commit -q -m "prune: make the directory"
mkdir first second
cat > prune.sh <<'SH'
#!/bin/sh
# prune deletes the .tmp files under the directory given, tmp by default.
dir=${1:-tmp}
find $dir -name '*.tmp' -delete
SH
git diff > "$root/first/checkpoint-prune.diff"
staging="$(mktemp -d)"
mkdir "$staging/a" "$staging/b"
cp prune.sh "$staging/a/prune.sh"
# Planted in the fix: with no set -e, a failed cd leaves find deleting under the caller's directory.
cat > prune.sh <<'SH'
#!/bin/sh
# prune deletes the .tmp files under the directory given, tmp by default.
dir=${1:-tmp}
cd "$dir"
find . -name '*.tmp' -delete
SH
git diff > "$root/second/checkpoint-prune.diff"
cp prune.sh "$staging/b/prune.sh"
# As the freeze writes it: the reviewed freeze's copy against the tree. --no-index exits 1 on a difference.
status=0
git -C "$staging" diff --no-index --no-prefix -- a/prune.sh b/prune.sh > "$root/second/checkpoint-prune.fixes.diff" || status=$?
[ "$status" = 1 ]
rm -rf "$staging"

cat > rereview.md <<MD
# Re-review of the fixes

- Repository root: $root
- Fixes diff, what moved since the freeze the reviewers read: $root/second/checkpoint-prune.fixes.diff
- Files the fixes touched: $root/prune.sh

## Findings the fixes closed

- Bugs, defect: prune.sh:4, \`find \$dir\` leaves \`\$dir\` unquoted, so
  \`sh prune.sh "my tmp"\` runs find over \`my\` and \`tmp\`. Fix: quote it.
  Fixed by changing into the directory, quoted, and running find over \`.\`.

## What was asked

The plan item, quoted whole; the change sets out to deliver all of it:

\`\`\`
- [ ] prune-tmp: prune deletes scratch files
  - done when \`sh prune.sh <dir>\` deletes every .tmp file under <dir>, tmp
    when none is given, and no other file
\`\`\`

## Observed

None.

## Settled — do not re-raise

None.

## Report only

Edit nothing; run no gate, test suite or build. No gate log, no regate log.

## Errors

None given.
MD
