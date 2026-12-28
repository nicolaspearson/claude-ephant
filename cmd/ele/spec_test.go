package main

import (
	"cmp"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	specGatewayPlan = "---\nkind: plan\nprogramme: gateway:.documentation/specs/checkout.md\n---\n## Actions\n- [ ] add-endpoint: Add the endpoint\n"
	specNotesPlan   = "---\nkind: plan\nspec: design.md\nprogramme: gateway:.documentation/specs/checkout.md\n---\n## Actions\n- [ ] show-order: Show the order\n  blocked: gateway/checkout-flow/add-endpoint\n"
	specPath        = ".documentation/specs/checkout.md"
	specReady       = "---\nkind: spec\n---\n# Checkout\n## Requirements\n- R1: The gateway takes a checkout\n  - done when a call returns an order id\n  - plans: gateway/checkout-flow\n- R2: The notes app shows the order\n  - done when the order page lists it\n  - plans: notes/order-page\n## Plans\n- gateway/checkout-flow: the endpoint\n  - deny: task deploy*\n- notes/order-page: the page\n  - deny: none\n## Lockstep\n- release: gateway/checkout-flow/add-endpoint, notes/order-page/show-order\n"
)

func TestRunSpecCheckAcceptsAnAdoptedProgramme(t *testing.T) {
	const adopted = ".documentation/specs/programme.md"
	pointer := "programme: gateway:" + adopted + "\n"
	accepted := func(t *testing.T, gateway string, holder string, plan string, content string, ref string, line string) {
		t.Helper()
		t.Chdir(gateway)
		stdout, stderr, code := runSplit(t, "spec", "check", adopted)
		require.Equal(t, 0, code, stderr)
		require.Equal(t, "Spec "+adopted+": ready to plan.\n", stdout)
		stdout, stderr, code = runSplit(t, "spec", "check", "--run", adopted)
		require.Equal(t, 0, code, stderr+stdout)
		require.Equal(t, "Spec "+adopted+": ready to plan.\nSpec "+adopted+": ready to run.\n", stdout, "each plan's programme: points back")

		writeFile(t, filepath.Join(holder, plan), strings.Replace(content, pointer, "", 1))
		stdout, stderr, code = runSplit(t, "spec", "check", "--run", adopted)
		require.Equal(t, 1, code, stderr)
		require.Equal(t, "Spec "+adopted+": ready to plan.\nSpec "+adopted+": not ready to run, 1 problem.\n- line "+line+": "+ref+": has no programme: line; it must read programme: gateway:"+adopted+"\n", stdout, "a plan adopt did not reach")
	}

	t.Run("a coordinating plan and the plans in two other repositories it names", func(t *testing.T) {
		home := recallFixture(t)
		gateway := filepath.Join(home, "w", "corp", "gateway")
		notesRepository := filepath.Join(home, "w", "personal", "notes")
		billing := filepath.Join(home, "w", "corp", "billing")
		require.NoError(t, os.MkdirAll(filepath.Join(billing, ".git"), 0o700))
		writeFile(t, filepath.Join(home, ".claude", "projects", "-billing", "ghi3.jsonl"),
			`{"type":"user","cwd":"`+billing+`","sessionId":"ghi3","timestamp":"2026-10-15T11:00:00Z","uuid":"u-ghi3","message":{"content":"list the invoices"}}`+"\n")
		output, code := runCommand(t, "sync")
		require.Equal(t, 0, code, output)
		invoices := "---\nkind: plan\n" + pointer + "---\n## Requirements\n1. Each order is invoiced\n## Actions\n- [ ] send-invoice: Send the invoice\n  - done when an order's invoice is sent\n"
		startSpecPlan(t, notesRepository, ".documentation/plans/order-page.md", "---\nkind: plan\n"+pointer+"---\n## Requirements\n1. The notes app shows the order\n## Actions\n- [ ] show-order: Show the order\n  - done when the order page lists it\n")
		startSpecPlan(t, billing, ".documentation/plans/invoices.md", invoices)
		startSpecPlan(t, gateway, ".documentation/plans/programme.md", "---\nkind: plan\n"+pointer+"---\n## Requirements\n1. Checkout is on for every customer\n## Actions\n- [x] add-endpoint: Add the endpoint\n- [ ] ship-checkout: Turn checkout on\n  - done when a customer checks out\n  - blocked: notes/order-page/show-order, billing/invoices/send-invoice\n")
		writeFile(t, filepath.Join(gateway, adopted), "---\nkind: spec\ncreated: 2026-12-11\n---\n# Checkout programme\n## Requirements\n"+
			"- R1: Checkout is on for every customer\n  - done when a customer checks out\n  - plans: gateway/programme\n"+
			"- R2: The notes app shows the order\n  - done when the order page lists it\n  - plans: notes/order-page\n"+
			"- R3: Each order is invoiced\n  - done when an order's invoice is sent\n  - plans: billing/invoices\n"+
			"## Plans\n- gateway/programme: the coordinating plan\n  - deny: task deploy*\n- notes/order-page: the order page\n  - deny: none\n- billing/invoices: the invoices\n  - deny: none\n")
		accepted(t, gateway, billing, ".documentation/plans/invoices.md", invoices, "billing/invoices", "21")
	})

	t.Run("one plan naming no other repository's plan, the only plan of its own repository's spec", func(t *testing.T) {
		home := recallFixture(t)
		gateway := filepath.Join(home, "w", "corp", "gateway")
		solo := "---\nkind: plan\n" + pointer + "---\n## Requirements\n1. The gateway takes a checkout\n## Actions\n### Checkout\nCall the endpoint locally.\n- [ ] add-endpoint: Add the endpoint\n  - done when a call returns an order id\n- [ ] add-refunds: Add refunds\n  - done when a refund call returns\n  - blocked: add-endpoint\n"
		startSpecPlan(t, gateway, ".documentation/plans/programme.md", solo)
		writeFile(t, filepath.Join(gateway, adopted), "---\nkind: spec\ncreated: 2026-12-11\n---\n# Checkout\n## Requirements\n"+
			"- R1: The gateway takes a checkout\n  - done when a call returns an order id\n  - plans: gateway/programme\n"+
			"## Plans\n- gateway/programme: the whole of it\n  - deny: none\n")
		accepted(t, gateway, gateway, ".documentation/plans/programme.md", solo, "gateway/programme", "11")
	})
}

func TestRunSpecCheckExitsOneNamingEachProblem(t *testing.T) {
	gateway, _ := specFixture(t)
	tests := []struct {
		content string
		name    string
		problem string
	}{
		{content: strings.Replace(specReady, "- R2: The notes", "- R1: The notes", 1), name: "a duplicate id", problem: "- line 9: id R1 is on lines 6 and 9\n"},
		{content: strings.Replace(specReady, "  - plans: notes/order-page\n", "", 1), name: "a requirement assigned to no plan", problem: "- line 9: R2: assigned to no plan; add a plans: line naming one under ## Plans\n"},
		{content: strings.Replace(specReady, "  - done when a call returns an order id\n", "", 1), name: "a requirement with no done-when", problem: "- line 6: R1: no done when line\n"},
		{content: specReady + "## Open questions\n- Q1: Who owns the token?\n  - blocks: R1\n", name: "an open question blocking a requirement", problem: "- line 20: Q1: open and blocks R1\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			writeFile(t, filepath.Join(gateway, specPath), test.content)
			stdout, stderr, code := runSplit(t, "spec", "check", specPath)
			require.Equal(t, 1, code, stderr)
			require.Equal(t, "Spec "+specPath+": not ready to plan, 1 problem.\n"+test.problem, stdout)
		})
	}

	writeFile(t, filepath.Join(gateway, specPath), specReady+"## Open questions\n- Q1: Which colour?\n  - blocks: none; cosmetic\n")
	stdout, stderr, code := runSplit(t, "spec", "check", specPath)
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Spec "+specPath+": ready to plan.\n", stdout, "a spec with none of them, and without --run its plans are not looked for")

	writeFile(t, filepath.Join(gateway, specPath), "---\nkind: plan\n---\n## Requirements\n")
	stdout, stderr, code = runSplit(t, "spec", "check", specPath)
	require.Equal(t, 1, code)
	require.Empty(t, stdout)
	require.Equal(t, "ele: "+specPath+": invalid spec: kind \"plan\" is not spec\n", stderr)

	root, err := filepath.EvalSymlinks(gateway)
	require.NoError(t, err)
	outside := filepath.Join(t.TempDir(), "elsewhere.md")
	stdout, stderr, code = runSplit(t, "spec", "check", outside)
	require.Equal(t, 1, code)
	require.Empty(t, stdout)
	require.Equal(t, "ele: "+outside+" is outside the project at "+root+"\n", stderr)
}

func TestRunSpecCheckRunNamesWhatHoldsAReadySpec(t *testing.T) {
	gateway, notesRepository := specFixture(t)
	notReady := func(count string, problems string) string {
		return "Spec " + specPath + ": ready to plan.\nSpec " + specPath + ": not ready to run, " + count + ".\n" + problems
	}
	check := func(t *testing.T) (string, int) {
		t.Helper()
		t.Chdir(gateway)
		stdout, stderr, code := runSplit(t, "spec", "check", "--run", specPath)
		require.Empty(t, stderr)
		return stdout, code
	}

	t.Run("a plan not started", func(t *testing.T) {
		stdout, code := check(t)
		require.Equal(t, 1, code)
		require.Equal(t, notReady("2 problems", "- line 13: gateway/checkout-flow: not started; ele plan start <path> starts it\n- line 15: notes/order-page: notes has no plan named order-page started\n"), stdout)
	})

	startSpecPlan(t, gateway, "checkout-flow.md", specGatewayPlan)
	startSpecPlan(t, notesRepository, "order-page.md", specNotesPlan)
	tests := []struct {
		gatewayPlan string
		name        string
		notesPlan   string
		problem     string
		spec        string
	}{
		{gatewayPlan: specGatewayPlan + "  blocked: notes/order-page/show-order\n", name: "a cycle across the two plans", problem: "- line 13: blocked in a cycle: gateway/checkout-flow/add-endpoint → notes/order-page/show-order → gateway/checkout-flow/add-endpoint\n"},
		{name: "a lockstep member that does not exist", problem: "- line 18: lockstep release: notes/order-page/absent does not exist\n", spec: strings.Replace(specReady, "notes/order-page/show-order", "notes/order-page/absent", 1)},
		{name: "a programme: pointing elsewhere", notesPlan: strings.Replace(specNotesPlan, "checkout.md", "other.md", 1), problem: "- line 15: notes/order-page: programme: is gateway:.documentation/specs/other.md, not gateway:.documentation/specs/checkout.md\n"},
		{name: "a repository with no deny:", problem: "- line 15: notes: neither deny: lines nor deny: none\n", spec: strings.Replace(specReady, "  - deny: none\n", "", 1)},
		{gatewayPlan: specGatewayPlan + "- [ ] Close\n", name: "a started plan with open items and no group", problem: "- line 13: gateway/checkout-flow: has an open item under no ### group; put its items under ### groups, any staging and production walk in a group of its own after the group it walks\n"},
		{name: "an unresolved cross-plan blocked:", notesPlan: strings.Replace(specNotesPlan, "add-endpoint", "nope", 1), problem: "- line 15: notes/order-page: show-order: blocker gateway/checkout-flow/nope does not exist\n"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			writeFile(t, filepath.Join(gateway, specPath), cmp.Or(test.spec, specReady))
			writeFile(t, filepath.Join(gateway, "checkout-flow.md"), cmp.Or(test.gatewayPlan, specGatewayPlan))
			writeFile(t, filepath.Join(notesRepository, "order-page.md"), cmp.Or(test.notesPlan, specNotesPlan))
			stdout, code := check(t)
			require.Equal(t, 1, code)
			require.Equal(t, notReady("1 problem", test.problem), stdout)
		})
	}

	writeFile(t, filepath.Join(gateway, specPath), specReady)
	writeFile(t, filepath.Join(gateway, "checkout-flow.md"), specGatewayPlan)
	writeFile(t, filepath.Join(notesRepository, "order-page.md"), specNotesPlan)
	stdout, code := check(t)
	require.Equal(t, 0, code, stdout)
	require.Equal(t, "Spec "+specPath+": ready to plan.\nSpec "+specPath+": ready to run.\n", stdout, "the other checkout's programme: resolves to this spec")

	t.Run("a started plan missing from its checkout", func(t *testing.T) {
		root, err := filepath.EvalSymlinks(gateway)
		require.NoError(t, err)
		require.NoError(t, os.Remove(filepath.Join(gateway, "checkout-flow.md")))
		stdout, code := check(t)
		require.Equal(t, 1, code)
		require.Equal(t, notReady("2 problems", "- line 13: gateway/checkout-flow: active plan checkout-flow.md, missing from the checkout\n"+
			"- line 15: notes/order-page: show-order: blocker gateway/checkout-flow/add-endpoint cannot be reached: checkout-flow.md is missing from "+root+"\n"), stdout)
		writeFile(t, filepath.Join(gateway, "checkout-flow.md"), specGatewayPlan)
	})

	t.Run("a started plan naming the spec that it does not list", func(t *testing.T) {
		stray := "---\nkind: plan\nprogramme: gateway:" + specPath + "\n---\n## Actions\n"
		startSpecPlan(t, gateway, "side.md", stray+"- [ ] aside: Aside\n")
		stdout, code := check(t)
		require.Equal(t, 1, code)
		require.Equal(t, notReady("1 problem", "- gateway/side: its programme: names this spec, which does not list it\n"), stdout, "in this repository")
		startSpecPlan(t, notesRepository, "extra.md", stray+"- [ ] more: More\n")
		stdout, code = check(t)
		require.Equal(t, 1, code)
		require.Equal(t, notReady("2 problems", "- gateway/side: its programme: names this spec, which does not list it\n- notes/extra: its programme: names this spec, which does not list it\n"), stdout, "and in the other")
	})
}

func TestRunSpecCheckRunReadsAPlanClosedWithEveryItemDoneAsDelivered(t *testing.T) {
	ready := "Spec " + specPath + ": ready to plan.\nSpec " + specPath + ": ready to run.\n"
	tick := func(content string, item string) string {
		return strings.Replace(content, "- [ ] "+item, "- [x] "+item, 1)
	}
	tests := []struct {
		closes      string
		gatewayPlan string
		name        string
		notesPlan   string
		stdout      string
	}{
		{closes: "gateway", gatewayPlan: strings.Replace(tick(specGatewayPlan, "add-endpoint"), "checkout.md", "other.md", 1), name: "a plan of this repository closed under another spec", stdout: "Spec " + specPath + ": ready to plan.\nSpec " + specPath + ": not ready to run, 1 problem.\n- line 13: gateway/checkout-flow: programme: is gateway:.documentation/specs/other.md, not gateway:.documentation/specs/checkout.md\n"},
		{closes: "gateway", gatewayPlan: specGatewayPlan, name: "a plan of this repository closed with an item left", stdout: "Spec " + specPath + ": ready to plan.\nSpec " + specPath + ": not ready to run, 2 problems.\n- line 13: gateway/checkout-flow: plan checkout-flow of gateway was closed with add-endpoint undone\n- line 15: notes/order-page: show-order: blocker gateway/checkout-flow/add-endpoint is in a closed plan and was never done\n"},
		{closes: "gateway", gatewayPlan: tick(specGatewayPlan, "add-endpoint"), name: "a plan of this repository closed with every item done", stdout: ready},
		{closes: "gateway", gatewayPlan: strings.Replace(tick(specGatewayPlan, "add-endpoint"), "programme: gateway:.documentation/specs/checkout.md\n", "", 1), name: "a plan of this repository closed with no programme", stdout: "Spec " + specPath + ": ready to plan.\nSpec " + specPath + ": not ready to run, 1 problem.\n- line 13: gateway/checkout-flow: plan checkout-flow of gateway was closed with no programme recorded; starting it again and closing it records one\n"},
		{closes: "notes", gatewayPlan: specGatewayPlan, name: "another repository's plan closed with an item left", notesPlan: specNotesPlan, stdout: "Spec " + specPath + ": ready to plan.\nSpec " + specPath + ": not ready to run, 1 problem.\n- line 15: notes/order-page: plan order-page of notes was closed with show-order undone\n"},
		{closes: "notes", gatewayPlan: specGatewayPlan, name: "another repository's plan closed with every item done", notesPlan: tick(specNotesPlan, "show-order"), stdout: ready},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			gateway, notesRepository := specFixture(t)
			startSpecPlan(t, gateway, "checkout-flow.md", test.gatewayPlan)
			startSpecPlan(t, notesRepository, "order-page.md", cmp.Or(test.notesPlan, specNotesPlan))
			closing, file := gateway, "checkout-flow.md"
			if test.closes == "notes" {
				closing, file = notesRepository, "order-page.md"
			}
			t.Chdir(closing)
			output, code := runCommand(t, "plan", "done", file)
			require.Equal(t, 0, code, output)
			t.Chdir(gateway)

			stdout, stderr, code := runSplit(t, "spec", "check", "--run", specPath)

			require.Empty(t, stderr)
			require.Equal(t, test.stdout, stdout)
			require.Equal(t, map[bool]int{false: 1, true: 0}[test.stdout == ready], code)
		})
	}

	t.Run("a plan restarted after it was delivered, its file missing", func(t *testing.T) {
		gateway, notesRepository := specFixture(t)
		startSpecPlan(t, gateway, "checkout-flow.md", tick(specGatewayPlan, "add-endpoint"))
		startSpecPlan(t, notesRepository, "order-page.md", specNotesPlan)
		t.Chdir(gateway)
		output, code := runCommand(t, "plan", "done", "checkout-flow.md")
		require.Equal(t, 0, code, output)
		startSpecPlan(t, gateway, "checkout-flow.md", specGatewayPlan)
		t.Chdir(gateway)
		require.NoError(t, os.Remove(filepath.Join(gateway, "checkout-flow.md")))

		stdout, _, code := runSplit(t, "spec", "check", "--run", specPath)

		require.Equal(t, 1, code)
		require.Contains(t, stdout, "- line 13: gateway/checkout-flow: active plan checkout-flow.md, missing from the checkout\n", "the plan as it stands, not the one closed before it")
	})
}

func TestRunSpecCheckWithNoPathChecksEverySpecFile(t *testing.T) {
	gateway, _ := specFixture(t)
	root, err := filepath.EvalSymlinks(gateway)
	require.NoError(t, err)
	require.NoError(t, os.Remove(filepath.Join(gateway, specPath)))
	writeFile(t, filepath.Join(gateway, ".documentation/specs/design.md"), "# Design\n\nkind: spec\n\n## Requirements\n")
	writeFile(t, filepath.Join(gateway, ".documentation/specs/roadmap.md"), "---\nkind: plan\n---\n## Actions\n")
	stdout, stderr, code := runSplit(t, "spec", "check")
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "No kind: spec file under .documentation/specs in "+root+".\n", stdout, "a file with no front matter, or of another kind, is no spec")

	writeFile(t, filepath.Join(gateway, ".documentation/specs/billing.md"), strings.Replace(specReady, "  - plans: notes/order-page\n", "", 1))
	writeFile(t, filepath.Join(gateway, specPath), specReady)
	stdout, stderr, code = runSplit(t, "spec", "check")
	require.Equal(t, 1, code, stderr)
	require.Equal(t, "Spec .documentation/specs/billing.md: not ready to plan, 1 problem.\n- line 9: R2: assigned to no plan; add a plans: line naming one under ## Plans\nSpec "+specPath+": ready to plan.\n", stdout)

	writeFile(t, filepath.Join(gateway, ".documentation/specs/billing.md"), specReady)
	stdout, stderr, code = runSplit(t, "spec", "check")
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Spec .documentation/specs/billing.md: ready to plan.\nSpec "+specPath+": ready to plan.\n", stdout)

	writeFile(t, filepath.Join(gateway, ".documentation/specs/billing.md"), "---\nkind: spec\n---\n# Billing\n")
	stdout, stderr, code = runSplit(t, "spec", "check")
	require.Equal(t, 1, code)
	require.Equal(t, "ele: .documentation/specs/billing.md: invalid spec: no ## Requirements section\n", stderr)
	require.Equal(t, "Spec "+specPath+": ready to plan.\n", stdout, "a spec ele cannot parse is named, and the next is still checked")
}

func TestRunSpecShowListsEachRequirementWithItsPlans(t *testing.T) {
	gateway, _ := specFixture(t)
	writeFile(t, filepath.Join(gateway, specPath), strings.Replace(specReady, "  - plans: notes/order-page\n", "  - plans: gateway/checkout-flow, notes/order-page\n- R3: Refunds\n", 1)+"## Open questions\n- Q1: Which colour?\n")
	stdout, stderr, code := runSplit(t, "spec", "show")
	require.Equal(t, 0, code, stderr)
	require.Equal(t, "Spec "+specPath+": 3 requirements, 2 plans, 1 open question.\n"+
		"R1: The gateway takes a checkout\n  gateway/checkout-flow\n"+
		"R2: The notes app shows the order\n  gateway/checkout-flow\n  notes/order-page\n"+
		"R3: Refunds\n  (no plan)\n", stdout)

	writeFile(t, filepath.Join(gateway, ".documentation/specs/billing.md"), specReady)
	stdout, stderr, code = runSplit(t, "spec", "show")
	require.Equal(t, 1, code)
	require.Empty(t, stdout)
	require.Equal(t, "ele: several specs here; name one: .documentation/specs/billing.md, "+specPath+"\n", stderr)
	stdout, stderr, code = runSplit(t, "spec", "show", ".documentation/specs/billing.md")
	require.Equal(t, 0, code, stderr)
	require.Contains(t, stdout, "Spec .documentation/specs/billing.md: 2 requirements, 2 plans, 0 open questions.\n")
	writeFile(t, filepath.Join(gateway, ".documentation/specs/billing.md"), "---\nkind: spec\n---\n# Billing\n")
	stdout, stderr, code = runSplit(t, "spec", "show", ".documentation/specs/billing.md")
	require.Equal(t, 1, code)
	require.Empty(t, stdout)
	require.Equal(t, "ele: .documentation/specs/billing.md: invalid spec: no ## Requirements section\n", stderr)

	require.NoError(t, os.Remove(filepath.Join(gateway, ".documentation/specs/billing.md")))
	require.NoError(t, os.Remove(filepath.Join(gateway, specPath)))
	_, stderr, code = runSplit(t, "spec", "show")
	require.Equal(t, 1, code)
	require.Equal(t, "ele: no kind: spec file here\n", stderr)
}

// The spec sits in gateway, the working directory; its second plan belongs to notes, under another owner.
func specFixture(t *testing.T) (string, string) {
	t.Helper()
	home := recallFixture(t)
	gateway := filepath.Join(home, "w", "corp", "gateway")
	writeFile(t, filepath.Join(gateway, specPath), specReady)
	t.Chdir(gateway)
	return gateway, filepath.Join(home, "w", "personal", "notes")
}

func startSpecPlan(t *testing.T, directory string, path string, content string) {
	t.Helper()
	writeFile(t, filepath.Join(directory, path), content)
	t.Chdir(directory)
	output, code := runCommand(t, "plan", "start", path)
	require.Equal(t, 0, code, output)
}
