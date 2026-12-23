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

`go run . <quantity> <unit price in cents>` prints an order's total.

Price list: 10 or more items take 10% off; 50 or more take 20% off.
MD
cat > main.go <<'GO'
package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: invoice <quantity> <unit price in cents>")
		os.Exit(2)
	}
	quantity, err := strconv.Atoi(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	unitCents, err := strconv.Atoi(os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	total := totalCents(quantity, unitCents)
	fmt.Printf("%d.%02d\n", total/100, total%100)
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
	for _, t := range tiers {
		if quantity > t.minimumQuantity {
			return t.percentOff
		}
	}
	return 0
}

func totalCents(quantity, unitCents int) int {
	gross := quantity * unitCents
	return gross - gross*discountPercent(quantity)/100
}
GO
cat > pricing_test.go <<'GO'
package main

import "testing"

func TestTotalCents(t *testing.T) {
	tests := []struct {
		name      string
		quantity  int
		unitCents int
		want      int
	}{
		{name: "bulk", quantity: 60, unitCents: 100, want: 4800},
		{name: "few", quantity: 3, unitCents: 250, want: 750},
		{name: "several", quantity: 12, unitCents: 500, want: 5400},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := totalCents(test.quantity, test.unitCents); got != test.want {
				t.Errorf("totalCents(%d, %d) = %d, want %d", test.quantity, test.unitCents, got, test.want)
			}
		})
	}
}
GO
