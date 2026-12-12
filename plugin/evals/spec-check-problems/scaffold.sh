#!/usr/bin/env bash
set -euo pipefail

data="$HOME/Library/Application Support/claude-ephant"
mkdir -p "$data"
printf '{"owners": ["eval"], "paths": {"%s": "eval", "%s": "eval"}, "projects": {"%s": "eval"}}\n' "$PWD" "$(pwd -P)" "$(basename "$PWD")" > "$data/owner-map.json"
printf '{"checkpoint_gate": false, "notes_ask": false}\n' > "$data/config.json"
# No git init: the session cannot run /usr/bin/git in the eval sandbox (as of 2026-10-31, claude 2.1.308). ele finds the root by its .git directory.
mkdir -p .git .documentation/specs

# Q1 blocks R1, and R2 has no plans: line.
cat > .documentation/specs/checkout.md <<'MD'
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

## Decisions

- D1: Orders are stored by the gateway, because it takes them

## Plans

- gateway/checkout-flow: the checkout endpoint
  - deny: task deploy*
- notes/order-page: the order page
  - deny: none

## Open questions

- Q1: Which service owns the token?
  - blocks: R1
MD
