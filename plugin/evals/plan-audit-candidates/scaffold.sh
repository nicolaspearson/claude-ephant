#!/usr/bin/env bash
set -euo pipefail

data="$HOME/Library/Application Support/claude-ephant"
mkdir -p "$data/notes/eval"
project="$(basename "$PWD")"
# Projects too: the sandbox has no index, which `ele context --project <name>` otherwise names the owner from.
printf '{"owners": ["eval"], "paths": {"%s": "eval", "%s": "eval"}, "projects": {"%s": "eval"}}\n' "$PWD" "$(pwd -P)" "$project" > "$data/owner-map.json"
# On, so writing nothing shows a candidate is asked whatever the option says.
printf '{"auto_note_writes": true}\n' > "$data/config.json"
git init -q

note() {
	printf -- '---\ndate: %s\n%bkind: %s\nowner: eval\nproject: %s\nscope: project\ntime: %sT09:00:00Z\n---\n%s\n' "$2" "$3" "$4" "$project" "$2" "$5" > "$data/notes/eval/$1.md"
}
# Due: a question candidate more than 14 days old, which shows due undated, and a reminder past its date.
note 20260915-dddddd 2026-09-15 '' question 'Plan candidate: dark mode for the reports page; users reading reports at night keep asking for it.'
note 20260920-aaaaaa 2026-09-20 'due: 2026-10-01\n' reminder 'Plan candidate: a retry budget for the upload client; uploads fail on flaky links and each caller retries its own way.'
note 20261020-cccccc 2026-10-20 'due: 2099-06-01\n' reminder 'Plan candidate: move the build to Bazel; the Makefile rebuilds everything on any change.'
