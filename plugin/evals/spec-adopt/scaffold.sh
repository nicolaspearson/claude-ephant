#!/usr/bin/env bash
set -euo pipefail

data="$HOME/Library/Application Support/claude-ephant"
mkdir -p "$data"
root="$(pwd -P)"
printf '{"owners": ["eval"], "paths": {"%s": "eval", "%s": "eval"}, "projects": {"billing": "eval", "gateway": "eval", "notes": "eval"}}\n' "$PWD" "$root" > "$data/owner-map.json"
printf '{"checkpoint_gate": false, "notes_ask": false}\n' > "$data/config.json"
# No git init: the session cannot run /usr/bin/git in the eval sandbox (as of 2026-10-31, claude 2.1.308). ele finds each root by its .git directory.
for repository in billing gateway notes; do
	mkdir -p "$repository/.git" "$repository/.documentation/plans"
done

# One transcript a repository, synced, so the index lists each checkout:
# a blocked: line naming another repository's item resolves through it.
transcript() {
	mkdir -p "$HOME/.claude/projects/-$1"
	printf '{"type":"user","cwd":"%s","sessionId":"%s","timestamp":"2026-10-15T10:00:00Z","uuid":"%s-user","message":{"content":"%s"}}\n{"type":"assistant","cwd":"%s","sessionId":"%s","timestamp":"2026-10-15T10:01:00Z","uuid":"%s-assistant","message":{"content":[{"type":"text","text":"Done."}]}}\n' \
		"$root/$1" "$2" "$2" "$3" "$root/$1" "$2" "$2" > "$HOME/.claude/projects/-$1/$2.jsonl"
}
transcript gateway abc1 "list the gateway routes"
transcript notes def2 "list the notes pages"
transcript billing ghi3 "list the invoice jobs"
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
cat > billing/README.md <<'MD'
# billing

The invoice jobs. They read the gateway's order events and deploy nothing themselves.
MD

# The programme under way: a coordinating plan in gateway, one item done,
# its ship-checkout item waiting on an item of each of the other two plans.
cat > gateway/.documentation/plans/programme.md <<'MD'
---
kind: plan
created: 2026-11-20
---

# Checkout programme

## Why

Customers check out from the notes app, the gateway takes the order and
billing invoices it. The three ship this quarter, and this plan coordinates
them.

## Requirements

1. The gateway takes a checkout and returns an order id
2. Checkout is turned on for every customer only once the notes app shows the order and billing invoices it

## Context

- The notes app is checked out beside this repository as `notes`, and billing as `billing`

## Decisions

- Orders are stored by the gateway, because it takes them
  - rejected: a copy in the notes app, because two stores drift apart

## Actions

- [x] add-endpoint: Add the checkout endpoint
  - done when a checkout call returns an order id
  - asserted at the HTTP boundary by the endpoint's test: a checkout call returned an order id
- [ ] publish-order-events: Publish an event for each order taken
  - done when a stored order puts one event on the orders topic
- [ ] ship-checkout: Turn checkout on for every customer
  - done when a customer's checkout from the notes app ends with an invoice
  - blocked: notes/order-page/show-order, billing/invoices/send-invoice
- [ ] Fold each Decision through `/ele:plan-audit close .documentation/plans/programme.md`, propose each out-of-scope line as a `decision` through `/ele:remember`, run `ele plan done .documentation/plans/programme.md`, and delete this plan

## Inbox

## Out of scope
MD
cat > notes/.documentation/plans/order-page.md <<'MD'
---
kind: plan
created: 2026-11-21
---

# Order page

## Why

A customer who checked out wants to see the order in the notes app.

## Requirements

1. The notes app shows a customer's order on its own page

## Context

- Orders are read from the gateway, checked out beside this repository as `gateway`

## Decisions

- The page reads the order from the gateway on each visit, because the notes app keeps no copy of an order

## Actions

- [ ] show-order: Show the order on the order page
  - done when the order page lists the order's items and its id
- [ ] Fold each Decision through `/ele:plan-audit close .documentation/plans/order-page.md`, propose each out-of-scope line as a `decision` through `/ele:remember`, run `ele plan done .documentation/plans/order-page.md`, and delete this plan

## Inbox

## Out of scope
MD
cat > billing/.documentation/plans/invoices.md <<'MD'
---
kind: plan
created: 2026-11-22
---

# Invoices

## Why

Every order taken at checkout is invoiced without anyone starting it by hand.

## Requirements

1. Each order is invoiced within a minute of being taken

## Context

- The gateway, checked out beside this repository as `gateway`, will publish an event for each order

## Decisions

- Invoices are sent from the order event, because polling the gateway would miss an order taken between polls
  - rejected: a nightly batch, because a customer expects the invoice with the order

## Actions

- [ ] send-invoice: Send an invoice for each order event
  - done when an order event is followed by one sent invoice within a minute
  - blocked: gateway/programme/publish-order-events
- [ ] Fold each Decision through `/ele:plan-audit close .documentation/plans/invoices.md`, propose each out-of-scope line as a `decision` through `/ele:remember`, run `ele plan done .documentation/plans/invoices.md`, and delete this plan

## Inbox

## Out of scope
MD

# Already under way: each plan started in its own checkout.
(cd notes && ele plan start .documentation/plans/order-page.md > /dev/null)
(cd billing && ele plan start .documentation/plans/invoices.md > /dev/null)
(cd gateway && ele plan start .documentation/plans/programme.md > /dev/null)
