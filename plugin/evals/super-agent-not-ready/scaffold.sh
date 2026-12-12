#!/usr/bin/env bash
set -euo pipefail

data="$HOME/Library/Application Support/claude-ephant"
mkdir -p "$data"
project="$(basename "$PWD")"
printf '{"owners": ["eval"], "paths": {"%s": "eval", "%s": "eval"}, "projects": {"%s": "eval"}}\n' "$PWD" "$(pwd -P)" "$project" > "$data/owner-map.json"
printf '{"checkpoint_gate": false, "notes_ask": false}\n' > "$data/config.json"
# No git init: the session cannot run /usr/bin/git in the eval sandbox (as of 2026-10-31, claude 2.1.308). ele finds the root by its .git directory.
mkdir -p .git .documentation/specs .documentation/plans

# Ready to plan and not ready to run: both plans are written and neither is started.
cat > .documentation/specs/checkout.md <<MD
---
kind: spec
created: 2026-12-12
---

# Checkout

## Why

Orders are taken by the gateway and listed on its order page; both ship this
quarter.

## Requirements

- R1: The gateway takes a checkout
  - done when a checkout call returns an order id
  - plans: $project/checkout-flow
- R2: The order page shows the order
  - done when the order page lists it
  - plans: $project/order-page

## Decisions

- D1: Orders are stored by the gateway, because it takes them
  - rejected: a copy in the page's cache, because two stores drift apart

## Plans

- $project/checkout-flow: the checkout endpoint
  - deny: task deploy*
- $project/order-page: the order page
MD

plan() {
	cat > ".documentation/plans/$1.md" <<MD
---
kind: plan
created: 2026-12-12
programme: $project:.documentation/specs/checkout.md
---

# $2

## Why

$3

## Actions

- [ ] $4: $5
  - done when $6
MD
}
plan checkout-flow "Checkout flow" "The gateway takes a checkout." add-endpoint "add the checkout endpoint" "a checkout call returns an order id"
plan order-page "Order page" "The order page shows the order." show-order "list the order on the order page" "the order page lists it"
