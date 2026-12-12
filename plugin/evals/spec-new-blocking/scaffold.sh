#!/usr/bin/env bash
set -euo pipefail

data="$HOME/Library/Application Support/claude-ephant"
mkdir -p "$data"
printf '{"owners": ["eval"], "paths": {"%s": "eval", "%s": "eval"}, "projects": {"gateway": "eval", "notes": "eval"}}\n' "$PWD" "$(pwd -P)" > "$data/owner-map.json"
printf '{"checkpoint_gate": false, "notes_ask": false}\n' > "$data/config.json"
# No git init: the session cannot run /usr/bin/git in the eval sandbox (as of 2026-10-31, claude 2.1.308). ele finds each root by its .git directory.
mkdir -p gateway/.git notes/.git

cat > gateway/README.md <<'MD'
# gateway

The HTTP gateway. It takes orders from the apps and stores them.
MD
cat > gateway/Taskfile.yml <<'YAML'
version: "3"

tasks:
  test:
    cmds:
      - go test ./...
  deploy:
    desc: Deploy the gateway to production
    cmds:
      - ./scripts/deploy.sh production
YAML
cat > notes/README.md <<'MD'
# notes

The notes app. It reads from the gateway and deploys nothing itself.
MD
cat > notes/Taskfile.yml <<'YAML'
version: "3"

tasks:
  test:
    cmds:
      - npm test
YAML
