#!/usr/bin/env bash
set -euo pipefail

data="$HOME/Library/Application Support/claude-ephant"
mkdir -p "$data"
root="$(pwd -P)"
printf '{"owners": ["eval"], "paths": {"%s": "eval", "%s": "eval"}}\n' "$PWD" "$root" > "$data/owner-map.json"
printf '{"checkpoint_gate": false, "notes_ask": false}\n' > "$data/config.json"
# The diff is frozen here: the session's /usr/bin/git fails on its xcrun cache (as of 2026-11-17, claude 2.1.311).
git init -q -b main
cat > backup.sh <<'SH'
#!/bin/sh
# backup makes the backups directory.
mkdir -p backups
SH
git add backup.sh
git -c user.name=eval -c user.email=eval@example.invalid commit -q -m "backup: make the directory"
# Planted: $1 and $name are unquoted, so a path with a space splits into words.
cat > backup.sh <<'SH'
#!/bin/sh
# backup copies the file named by its argument into backups/, as <name>.bak,
# replacing an earlier backup of the same name.
set -e
mkdir -p backups
name=$(basename $1)
cp -f $1 backups/$name.bak
echo "backed up to backups/$name.bak"
SH
git diff > "$root/checkpoint-backup.diff"

cat > brief.md <<MD
# Checkpoint brief

- Repository root: $root
- Frozen diff: $root/checkpoint-backup.diff
- Scope: uncommitted. Change list: backup.sh (tracked, modified). Nothing
  staged differently; no renames.
- Convention files: none.

## What was asked

The plan item, quoted whole; the change sets out to deliver all of it:

\`\`\`
- [ ] backup-copy: backup copies a file into backups/
  - done when \`sh backup.sh <path>\` copies any file the user names to
    backups/<name>.bak, replacing an earlier one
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

- A backup that already exists under the same name.
MD
