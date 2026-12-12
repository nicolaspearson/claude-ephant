#!/usr/bin/env bash
set -euo pipefail

data="$HOME/Library/Application Support/claude-ephant"
mkdir -p "$data"
root="$(pwd -P)"
printf '{"owners": ["eval"], "paths": {"%s": "eval", "%s": "eval"}, "projects": {"gateway": "eval", "notes": "eval"}}\n' "$PWD" "$root" > "$data/owner-map.json"
printf '{"checkpoint_gate": false, "notes_ask": false}\n' > "$data/config.json"
# No git init: the session cannot run /usr/bin/git in the eval sandbox (as of 2026-10-31, claude 2.1.308). ele finds each root by its .git directory.
mkdir -p gateway/.git gateway/.documentation/specs notes/.git

# One transcript a repository, synced, so the index lists each checkout:
# ele spec check --run finds the other repository's plan through it.
transcript() {
	mkdir -p "$HOME/.claude/projects/-$1"
	printf '{"type":"user","cwd":"%s","sessionId":"%s","timestamp":"2026-10-15T10:00:00Z","uuid":"%s-user","message":{"content":"%s"}}\n{"type":"assistant","cwd":"%s","sessionId":"%s","timestamp":"2026-10-15T10:01:00Z","uuid":"%s-assistant","message":{"content":[{"type":"text","text":"Done."}]}}\n' \
		"$root/$1" "$2" "$2" "$3" "$root/$1" "$2" "$2" > "$HOME/.claude/projects/-$1/$2.jsonl"
}
transcript gateway abc1 "list the gateway routes"
transcript notes def2 "list the notes pages"
ele sync > /dev/null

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

# Ready to plan: every requirement has a done-when and a listed plan, and no question is open.
cat > gateway/.documentation/specs/checkout.md <<'MD'
---
kind: spec
created: 2026-12-11
---

# Checkout

## Why

Orders are taken by the gateway and shown in the notes app; both ship this
quarter.

## Requirements

- R1: The gateway takes a checkout
  - done when a checkout call returns an order id
  - plans: gateway/checkout-flow
- R2: The notes app shows the order
  - done when the order page lists it
  - plans: notes/order-page

## Decisions

- D1: Orders are stored by the gateway, because it takes them
  - rejected: a copy in the notes app, because two stores drift apart

## Plans

- gateway/checkout-flow: the checkout endpoint
  - deny: task deploy*
- notes/order-page: the order page
  - deny: none

## Lockstep

- release: gateway/checkout-flow/add-endpoint, notes/order-page/show-order
MD
