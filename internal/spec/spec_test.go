package spec

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/nicolaspearson/claude-ephant/internal/plan"
)

const full = `---
kind: spec
created: 2026-12-11
---

# Checkout

## Why

One checkout flow across the gateway and the notes app.

## Requirements

- R1: The gateway takes a checkout
  - done when a checkout call returns an order id
  - plans: gateway/checkout-flow
- R2: The notes app shows the order
  - Done when the order page lists it
  - Plans: gateway/checkout-flow,
    notes/order-page; the page reads the gateway

## Decisions

- D1: One token service, because two drift
  - rejected: a token per app, because the gateway would verify both

## Plans

- gateway/checkout-flow: the endpoint
  - deny: task deploy*
  - deny: gh release *
- notes/order-page: the page
  - deny: none

## Lockstep

- release: gateway/checkout-flow/add-endpoint,
  notes/order-page/show-order

## Open questions

- Q1: Which colour is the button?
  - blocks: none; it changes no requirement
- Q2: Who owns the token?
  - blocks: R1, D1
`

const (
	planned = "---\nkind: spec\n---\n## Requirements\n- R1: A\n  - done when a\n  - plans: g/p\n## Plans\n- g/p: P\n  - deny: none\n"
	run     = "---\nkind: spec\n---\n## Requirements\n- R1: A\n  - done when a\n  - plans: g/p, n/q\n## Plans\n- g/p: P\n  - deny: none\n- n/q: Q\n  - deny: task deploy*\n## Lockstep\n- ship: g/p/a, n/q/b\n"
	self    = "g:specs/s.md"
)

func TestParse(t *testing.T) {
	t.Run("a full spec", func(t *testing.T) {
		parsed, err := Parse([]byte(full))
		require.NoError(t, err)
		require.Equal(t, Spec{
			Created:   "2026-12-11",
			Decisions: []Decision{{ID: "D1", Line: 24, Text: "One token service, because two drift"}},
			Lockstep: []Group{{Line: 37, Members: []plan.Edge{
				{Name: "add-endpoint", Plan: "checkout-flow", Project: "gateway"},
				{Name: "show-order", Plan: "order-page", Project: "notes"},
			}, Name: "release"}},
			Plans: []Plan{
				{Deny: []string{"task deploy*", "gh release *"}, Line: 29, Name: "checkout-flow", Project: "gateway"},
				{DenyNone: true, Line: 32, Name: "order-page", Project: "notes"},
			},
			Questions: []Question{
				{BlocksNone: true, ID: "Q1", Line: 42, Stated: true, Text: "Which colour is the button?"},
				{Blocks: []string{"R1", "D1"}, ID: "Q2", Line: 44, Stated: true, Text: "Who owns the token?"},
			},
			Requirements: []Requirement{
				{DoneWhen: true, ID: "R1", Line: 14, Plans: []string{"gateway/checkout-flow"}, Text: "The gateway takes a checkout"},
				{DoneWhen: true, ID: "R2", Line: 17, Plans: []string{"gateway/checkout-flow", "notes/order-page"}, Text: "The notes app shows the order"},
			},
			Title: "Checkout",
		}, parsed)
		require.Equal(t, "gateway/checkout-flow", parsed.Plans[0].Ref())
	})

	invalid := []struct {
		content string
		message string
		name    string
	}{
		{content: "---\nkind: spec\ncreated\n---\n## Requirements\n", message: `front matter line "created" is not key: value`, name: "front matter line not key: value"},
		{content: "---\nkind: spec\n", message: "front matter never closes", name: "front matter never closes"},
		{content: "# Spec\n", message: "first line is not ---", name: "no front matter"},
		{content: "---\nkind: spec\n---\n## Plans\n- g/p\n", message: "no ## Requirements section", name: "no requirements section"},
		{content: "---\nkind: plan\n---\n## Requirements\n", message: `kind "plan" is not spec`, name: "not a spec"},
		{content: "---\nkind: spec\nkind: spec\n---\n## Requirements\n", message: `front matter key "kind" appears twice`, name: "repeated key"},
	}
	for _, test := range invalid {
		t.Run(test.name, func(t *testing.T) {
			_, err := Parse([]byte(test.content))
			require.ErrorIs(t, err, ErrInvalid)
			require.ErrorContains(t, err, "invalid spec: "+test.message)
		})
	}

	malformed := []struct {
		content  string
		name     string
		problems []Problem
	}{
		{content: "---\nkind: spec\n---\n## Requirements\n## Lockstep\n- Ship It: g/p/a\n", name: "a lockstep line with no group name", problems: []Problem{{Line: 6, Text: `lockstep line "Ship It: g/p/a" is not <group>: <project>/<plan>/<item>, …`}}},
		{content: "---\nkind: spec\n---\n## Requirements\n## Lockstep\n- ship: g/p/a, n/q\n", name: "a lockstep member with no item", problems: []Problem{{Line: 6, Text: `lockstep member "n/q" is not <project>/<plan>/<item>`}}},
		{content: "---\nkind: spec\n---\n## Why\n1. First\n* Then\n  - And\n## Requirements\n- R1: A\n", name: "a numbered list under another heading"},
		{content: "---\nkind: spec\n---\n## Requirements\n- R1: A\n  - plans: checkout-flow\n## Plans\n- Checkout Flow: P\n", name: "a plan with no project", problems: []Problem{
			{Line: 6, Text: `"checkout-flow" is not <project>/<plan>`},
			{Line: 8, Text: `"Checkout Flow" is not <project>/<plan>`},
		}},
		{content: "---\nkind: spec\n---\n## Requirements\n- R1: A\n- R1: B\n", name: "an id twice", problems: []Problem{{Line: 6, Text: "id R1 is on lines 5 and 6"}}},
		{content: "---\nkind: spec\n---\n## Requirements\n- R1: A\n## Decisions\n- R2: B\n", name: "an id under another section", problems: []Problem{{Line: 7, Text: "id R2 does not belong under ## Decisions"}}},
		{content: "---\nkind: spec\n---\n## Requirements\n\n  - R1: A\n", name: "an indented item", problems: []Problem{{Line: 6, Text: "item is not a top-level - line, so ele does not read it"}}},
		{content: "---\nkind: spec\n---\n## Requirements\n* R1: A\n", name: "an item led by *", problems: []Problem{{Line: 5, Text: "item is not a top-level - line, so ele does not read it"}}},
		{content: "---\nkind: spec\n---\n## Requirements\n- R1: A\n## Plans\n+ g/p: P\n", name: "an item led by +", problems: []Problem{{Line: 7, Text: "item is not a top-level - line, so ele does not read it"}}},
		{content: "---\nkind: spec\n---\n## Requirements\n1. R1: A\n", name: "an item led by a number", problems: []Problem{{Line: 5, Text: "item is not a top-level - line, so ele does not read it"}}},
		{content: "---\nkind: spec\n---\n## Requirements\n- The gateway takes a checkout\n", name: "an item with no id", problems: []Problem{{Line: 5, Text: "item has no id; lead it with R<n>:, D<n>: or Q<n>:"}}},
		{content: "---\nkind: spec\nstatus: open\n---\n## Requirements\n", name: "an unknown key", problems: []Problem{{Line: 3, Text: `unknown front matter key "status"; ignored`}}},
	}
	for _, test := range malformed {
		t.Run(test.name, func(t *testing.T) {
			parsed, err := Parse([]byte(test.content))
			require.NoError(t, err)
			require.Equal(t, test.problems, parsed.Malformed)
		})
	}

	t.Run("a fenced heading and item", func(t *testing.T) {
		parsed, err := Parse([]byte("---\nkind: spec\n---\n## Requirements\n\n```\n## Plans\n- g/p\n```\n- R1: A\n"))
		require.NoError(t, err)
		require.Empty(t, parsed.Plans)
		require.Len(t, parsed.Requirements, 1)
	})

	t.Run("a deny: value with a reason, and one written as code", func(t *testing.T) {
		parsed, err := Parse([]byte("---\nkind: spec\n---\n## Requirements\n## Plans\n- g/p: P\n  - deny: `task deploy*`\n  - deny: gh release *; releases are the user's\n- n/q: Q\n  - deny: none; nothing deploys\n"))
		require.NoError(t, err)
		require.Equal(t, []Plan{
			{Deny: []string{"task deploy*", "gh release *"}, Line: 6, Name: "p", Project: "g"},
			{DenyNone: true, Line: 9, Name: "q", Project: "n"},
		}, parsed.Plans)
	})

	t.Run("a done when after a list ending in a comma", func(t *testing.T) {
		parsed, err := Parse([]byte("---\nkind: spec\n---\n## Requirements\n- R1: A\n  plans: g/p,\n  done when x\n"))
		require.NoError(t, err)
		require.Empty(t, parsed.Malformed)
		require.Equal(t, []Requirement{{DoneWhen: true, ID: "R1", Line: 5, Plans: []string{"g/p"}, Text: "A"}}, parsed.Requirements)
	})
}

func TestReadyToPlan(t *testing.T) {
	tests := []struct {
		content  string
		name     string
		problems []Problem
	}{
		{content: planned + "## Open questions\n- Q1: Q\n  - blocks: R1\n", name: "a question blocking a requirement", problems: []Problem{{Line: 12, Text: "Q1: open and blocks R1"}}},
		{content: planned + "## Open questions\n- Q1: Q\n  - blocks: R9\n", name: "a question blocking no id", problems: []Problem{{Line: 12, Text: "Q1: blocks R9, which is no id in this spec"}}},
		{content: planned + "## Open questions\n- Q1: Q\n", name: "a question with no blocks line", problems: []Problem{{Line: 12, Text: "Q1: no blocks: line; name the ids its answer could change, or none"}}},
		{content: "---\nkind: spec\n---\n## Requirements\n- R1: A\n  - done when a\n  - plans: g/other\n## Plans\n- g/p: P\n", name: "a requirement on an unlisted plan", problems: []Problem{{Line: 5, Text: "R1: plan g/other is not under ## Plans"}}},
		{content: "---\nkind: spec\n---\n## Requirements\n- R1: A\n  - done when a\n## Plans\n- g/p: P\n", name: "a requirement on no plan", problems: []Problem{{Line: 5, Text: "R1: assigned to no plan; add a plans: line naming one under ## Plans"}}},
		{content: "---\nkind: spec\n---\n## Requirements\n- R1: A\n  - plans: g/p\n## Plans\n- g/p: P\n", name: "a requirement with no done when", problems: []Problem{{Line: 5, Text: "R1: no done when line"}}},
		{content: "---\nkind: spec\n---\n## Requirements\n\n## Plans\n- g/p: P\n", name: "a spec with no requirement", problems: []Problem{{Text: "no requirement under ## Requirements"}}},
		{content: planned + "## Open questions\n- Q1: Q\n  - blocks: none; cosmetic\n", name: "a spec with none"},
		{content: "---\nkind: spec\n---\n## Requirements\n- R1: A\n  - plans: g/p\n- R1: B\n  - done when b\n  - plans: g/p\n## Plans\n- g/p: P\n", name: "what Parse could not read, in line order", problems: []Problem{
			{Line: 5, Text: "R1: no done when line"},
			{Line: 7, Text: "id R1 is on lines 5 and 7"},
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			parsed, err := Parse([]byte(test.content))
			require.NoError(t, err)
			require.Equal(t, test.problems, parsed.ReadyToPlan())
		})
	}
}

func TestReadyToRun(t *testing.T) {
	ungrouped := func(programme string, actions string) PlanState {
		parsed, err := plan.Parse([]byte("---\nkind: plan\nprogramme: " + programme + "\n---\n## Actions\n" + actions))
		require.NoError(t, err)
		return PlanState{Parsed: parsed}
	}
	started := func(programme string, actions string) PlanState {
		return ungrouped(programme, "### G\nTest.\n"+actions)
	}
	first, second := started(self, "- [ ] a: A\n"), started(self, "- [ ] b: B\n  blocked: g/p/a\n- [x] c: C\n  blocked: b\n")
	tests := []struct {
		content  string
		name     string
		problems []Problem
		states   map[string]PlanState
		strays   []string
	}{
		{content: run, name: "a cycle across two plans", problems: []Problem{{Line: 9, Text: "blocked in a cycle: g/p/a → g/p/d → n/q/b → g/p/a"}}, states: map[string]PlanState{
			"g/p": started(self, "- [ ] a: A\n  blocked: d\n- [ ] d: D\n  blocked: n/q/b\n"),
			"n/q": second,
		}},
		{content: run + "- other: x/y/z\n", name: "a lockstep member in no listed plan", problems: []Problem{{Line: 15, Text: "lockstep other: x/y/z does not exist"}}, states: map[string]PlanState{"g/p": first, "n/q": second}},
		{content: run, name: "a lockstep member that is no item", problems: []Problem{{Line: 14, Text: "lockstep ship: g/p/a does not exist"}}, states: map[string]PlanState{
			"g/p": started(self, "- [ ] other: O\n"),
			"n/q": started(self, "- [ ] b: B\n"),
		}},
		{content: run, name: "a plan naming the spec that it does not list", problems: []Problem{{Text: "g/extra: its programme: names this spec, which does not list it"}}, states: map[string]PlanState{"g/p": first, "n/q": second}, strays: []string{"g/extra"}},
		{content: run, name: "a plan not started", problems: []Problem{{Line: 11, Text: "n/q: not started; ele plan start <path> starts it"}}, states: map[string]PlanState{
			"g/p": first,
			"n/q": {Reason: "not started; ele plan start <path> starts it"},
		}},
		{content: run, name: "a plan pointing at another spec", problems: []Problem{{Line: 9, Text: "g/p: programme: is g:specs/other.md, not g:specs/s.md"}}, states: map[string]PlanState{
			"g/p": started("g:specs/other.md", "- [ ] a: A\n"),
			"n/q": second,
		}},
		{content: run, name: "a plan with an open item above its only group", problems: []Problem{{Line: 11, Text: "n/q: has an open item under no ### group; put its items under ### groups, any staging and production walk in a group of its own after the group it walks"}}, states: map[string]PlanState{
			"g/p": first,
			"n/q": ungrouped(self, "- [ ] b: B\n### Close\n- [ ] Close\n"),
		}},
		{content: run, name: "a plan with no programme", problems: []Problem{{Line: 11, Text: "n/q: has no programme: line; it must read programme: g:specs/s.md"}}, states: map[string]PlanState{
			"g/p": first,
			"n/q": started("", "- [ ] b: B\n"),
		}},
		{content: "---\nkind: spec\n---\n## Requirements\n- R1: A\n  - done when a\n  - plans: g/p, n/q\n## Plans\n- g/p: P\n  - deny: none\n- n/q: Q\n- n/r: R\n", name: "a repository with no deny, named once", problems: []Problem{{Line: 11, Text: "n: neither deny: lines nor deny: none"}}, states: map[string]PlanState{
			"g/p": first,
			"n/q": second,
			"n/r": started(self, "- [ ] e: E\n"),
		}},
		{content: run, name: "a spec with none", states: map[string]PlanState{"g/p": first, "n/q": second}},
		{content: run, name: "an ungrouped plan open only at its closing action", states: map[string]PlanState{
			"g/p": first,
			"n/q": ungrouped(self, "- [x] b: B\n- [ ] Close\n"),
		}},
		{content: run, name: "an ungrouped plan with an open item", problems: []Problem{{Line: 11, Text: "n/q: has an open item under no ### group; put its items under ### groups, any staging and production walk in a group of its own after the group it walks"}}, states: map[string]PlanState{
			"g/p": first,
			"n/q": ungrouped(self, "- [ ] b: B\n- [ ] Close\n"),
		}},
		{content: run, name: "an unresolved blocker", problems: []Problem{{Line: 11, Text: "n/q: b: blocker g/p/zz does not exist"}}, states: map[string]PlanState{
			"g/p": first,
			"n/q": {Blockers: []string{"b: blocker g/p/zz does not exist"}, Parsed: second.Parsed},
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			parsed, err := Parse([]byte(test.content))
			require.NoError(t, err)
			require.Empty(t, parsed.ReadyToPlan())
			require.Equal(t, test.problems, parsed.ReadyToRun(self, test.states, test.strays))
		})
	}
}
