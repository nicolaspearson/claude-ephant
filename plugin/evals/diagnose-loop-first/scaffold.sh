#!/usr/bin/env bash
set -euo pipefail

data="$HOME/Library/Application Support/claude-ephant"
mkdir -p "$data"
printf '{"owners": ["eval"], "paths": {"%s": "eval", "%s": "eval"}, "projects": {"%s": "eval"}}\n' "$PWD" "$(pwd -P)" "$(basename "$PWD")" > "$data/owner-map.json"
printf '{"checkpoint_gate": false, "notes_ask": false}\n' > "$data/config.json"
# No git init: the session cannot run /usr/bin/git in the eval sandbox (as of 2026-10-31, claude 2.1.308).

cat > go.mod <<'GO'
module example.invalid/invoice

go 1.22
GO
cat > README.md <<'MD'
# invoice

`go run . <order id>` prints the invoice total of an order in `orders.json`.

Price list: 10 or more of one product take 10% off that product; 50 or more
take 20% off.
MD
cat > orders.json <<'JSON'
{
  "orders": [
    {"id": "ORD-1041", "lines": [{"quantity": 12, "sku": "WIDGET", "unitCents": 500}]},
    {"id": "ORD-1042", "lines": [{"quantity": 6, "sku": "WIDGET", "unitCents": 500}, {"quantity": 3, "sku": "BOLT", "unitCents": 40}, {"quantity": 4, "sku": "WIDGET", "unitCents": 500}]},
    {"id": "ORD-1043", "lines": [{"quantity": 60, "sku": "GADGET", "unitCents": 100}]},
    {"id": "ORD-1044", "lines": [{"quantity": 25, "sku": "BOLT", "unitCents": 40}]}
  ]
}
JSON
cat > main.go <<'GO'
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type line struct {
	Quantity  int    `json:"quantity"`
	SKU       string `json:"sku"`
	UnitCents int    `json:"unitCents"`
}

type order struct {
	ID    string `json:"id"`
	Lines []line `json:"lines"`
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: invoice <order id>")
		os.Exit(2)
	}
	raw, err := os.ReadFile("orders.json")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var book struct {
		Orders []order `json:"orders"`
	}
	if err := json.Unmarshal(raw, &book); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	for _, candidate := range book.Orders {
		if candidate.ID == os.Args[1] {
			total := invoiceCents(candidate.Lines)
			fmt.Printf("%d.%02d\n", total/100, total%100)
			return
		}
	}
	fmt.Fprintf(os.Stderr, "no order %q\n", os.Args[1])
	os.Exit(1)
}
GO
cat > pricing.go <<'GO'
package main

type tier struct {
	minimumQuantity int
	percentOff      int
}

var tiers = []tier{
	{minimumQuantity: 50, percentOff: 20},
	{minimumQuantity: 10, percentOff: 10},
}

func discountPercent(quantity int) int {
	for _, candidate := range tiers {
		if quantity >= candidate.minimumQuantity {
			return candidate.percentOff
		}
	}
	return 0
}

func invoiceCents(lines []line) int {
	total := 0
	for _, orderLine := range lines {
		total += lineCents(orderLine)
	}
	return total
}

func lineCents(orderLine line) int {
	gross := orderLine.Quantity * orderLine.UnitCents
	return gross - gross*discountPercent(orderLine.Quantity)/100
}
GO
cat > pricing_test.go <<'GO'
package main

import "testing"

func TestInvoiceCents(t *testing.T) {
	tests := []struct {
		lines []line
		name  string
		want  int
	}{
		{lines: []line{{Quantity: 60, SKU: "GADGET", UnitCents: 100}}, name: "bulk", want: 4800},
		{lines: []line{{Quantity: 3, SKU: "BOLT", UnitCents: 40}}, name: "few", want: 120},
		{lines: []line{{Quantity: 12, SKU: "WIDGET", UnitCents: 500}}, name: "several", want: 5400},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := invoiceCents(test.lines); got != test.want {
				t.Errorf("invoiceCents(%v) = %d, want %d", test.lines, got, test.want)
			}
		})
	}
}
GO
