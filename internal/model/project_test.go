package model

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/dotspec-md/dotspec/internal/check"
	"github.com/dotspec-md/dotspec/internal/speckinds"
	"github.com/dotspec-md/dotspec/internal/system"
)

func TestProductSourceOwnershipAndOfflineMembership(t *testing.T) {
	root := t.TempDir()
	put := func(path, body string) { t.Helper(); conformanceWrite(t, root, path, body) }
	put("dotspec.yaml", "name: example\n")
	put("specs/shop.system.spec.md", "---\ntype: system-spec\n---\n# Shop\n## Purpose\nPlace orders.\n## Scope\nOrders.\n")
	put("billing/specs/billing.system.spec.md", "---\ntype: system-spec\n---\n# Billing\n## Purpose\nBill.\n## Scope\nInvoices.\n## Part of\n[Shop](../../specs/shop.system.spec.md)\n")
	put("other/dotspec.yaml", "name: other\n")
	put("other/specs/other.system.spec.md", "---\ntype: system-spec\n---\n# Other\n## Purpose\nOther.\n## Scope\nOther.\n")
	put("specs/requirements/receipt.requirement.spec.md", "---\ntype: requirement-spec\n---\n# Receipt\n## Statement\nSend a receipt.\n## Adopts\n### Receipt fields\n[Fields](../../partner/contract.md#fields).\n#### Edition\n2026.\n#### Applicability\nPaid orders.\n")
	put("partner/dotspec.yaml", "name: partner\n")
	put("partner/contract.md", "# Contract\n\n## Fields\nOrder ID.\n")
	const interaction = "---\ntype: use-case-spec\n---\n# Pay\n## Goal\nPlace an order.\n## Related specifications\n[Receipt](../requirements/receipt.requirement.spec.md).\n## Extensions\n### Payment declined\nTry again.\n"
	put("specs/use-cases/pay.use-case.spec.md", interaction)
	put("specs/use-cases/retry.use-case.spec.md", strings.Replace(interaction, "# Pay\n", "# Retry\n", 1))
	put("specs/quality-models/team.quality-model.md", "---\ntype: quality-model\n---\n# Team\n## Quality attributes\n### Timeliness\n**ID:** timeliness\nRespond in time.\n")
	get := func() *Snapshot {
		t.Helper()
		result := conformanceExport(t, root)
		if result.ExitCode != 0 {
			t.Fatal(result.Snapshot.Diagnostics)
		}
		return result.Snapshot
	}
	members := func(s *Snapshot) map[string]string {
		t.Helper()
		g := NewSpecification(s)
		system, conflict := g.RootSystem()
		if conflict != nil || g.subjects[system].Name != "Shop" {
			t.Fatal(system, conflict)
		}
		members := map[string]string{}
		for _, part := range g.subjects {
			if part.Selected && g.Inside(part.System, system) && designKind(part.Kind, "Specification") {
				members[part.Name] = g.subjects[part.System].Name
			}
		}
		return members
	}
	s := get()
	want := map[string]string{"Shop": "Shop", "Billing": "Billing", "Receipt": "Shop", "Pay": "Shop", "Retry": "Shop"}
	for _, snapshot := range []*Snapshot{s, cloneSnapshot(t, s)} {
		if got := members(snapshot); !maps.Equal(got, want) {
			t.Fatal(got)
		}
		if elementKind(t, snapshot, "AdoptedProvision")["observed_source_sha256"] == nil {
			t.Fatal("lost the adopted provision")
		}
	}
	citing := map[string]bool{}
	for _, ref := range s.References {
		if ref["authored_target"] == "../requirements/receipt.requirement.spec.md" {
			citing[String(ref, "source_document")] = true
		}
	}
	if len(citing) != 2 || !slices.ContainsFunc(s.Sources, func(source Record) bool {
		return strings.HasSuffix(String(source, "locator"), "partner/contract.md") && source["selected"] != true
	}) {
		t.Fatal(citing, s.Sources)
	}
	put("specs/use-cases/pay.use-case.spec.md", strings.Replace(interaction, "Try again.", "Ask for another card.", 1))
	put("partner/contract.md", "# Contract\n\n## Fields\nOrder ID and currency.\n")
	put("specs/quality-models/extra.quality-model.md", "---\ntype: quality-model\n---\n# Extra\n## Quality attributes\n### Cost\n**ID:** cost\nPrice per order.\n")
	revised := get()
	if digest := elementKind(t, s, "AdoptedProvision")["observed_source_sha256"]; digest == elementKind(t, revised, "AdoptedProvision")["observed_source_sha256"] {
		t.Fatal("a revised provision must be visible for review")
	}
	if got := members(revised); !maps.Equal(got, want) {
		t.Fatal("an extension edit changed membership", got)
	}
	broken := cloneSnapshot(t, s)
	adoption := elementKind(t, broken, "AdoptedProvision")
	for _, ref := range broken.References {
		if ref["authored_target"] == "../requirements/receipt.requirement.spec.md" {
			adoption["provision"] = ref["id"]
			break
		}
	}
	requireFinding(t, broken, "adoption.provision")
	for _, doc := range broken.Documents {
		if doc["source"] == adoption["source_document"] {
			doc["elements"] = []string{String(adoption, "owner")}
		}
	}
	requireFinding(t, broken, "document.elements")
	put("specs/requirements/broken.requirement.spec.md", "invalid")
	incomplete := conformanceExport(t, root)
	if incomplete.ExitCode != 1 || len(incomplete.Snapshot.Diagnostics) == 0 || !maps.Equal(members(incomplete.Snapshot), want) {
		t.Fatal(incomplete.Snapshot.Diagnostics)
	}
	scoped := conformanceExport(t, filepath.Join(root, "specs", "requirements"))
	partial := NewSpecification(scoped.Snapshot)
	if id, conflict := partial.RootSystem(); partial.WholeProject() || id != "" || conflict != nil {
		t.Fatal("a partial scan claimed a root", id, conflict)
	}
}

func TestProjectRoot(t *testing.T) {
	const first = "---\ntype: system-spec\n---\n# Shop\n## Purpose\nSell.\n## Scope\nOrders.\n"
	const second = "---\ntype: system-spec\n---\n# Billing\n## Purpose\nBill.\n## Scope\nInvoices.\n"
	const parent = "\n## Part of\n"
	const shop = "[Shop](../../sales/specs/shop.system.spec.md)"
	for _, tc := range []struct {
		name, billParent, shopParent, rule string
	}{
		{"one root", parent + shop, "", ""},
		{"two roots", "", "", "project.multiple-roots"},
		{"cycle", parent + shop, parent + "[Billing](../../billing/specs/billing.system.spec.md)", "relationship.part_of"},
		{"self", parent + "[Billing](billing.system.spec.md)", "", "relationship.part_of"},
		{"no link", parent + "Unclear.", "", "relationship.part_of"},
		{"empty", parent, "", "relationship.part_of"},
		{"missing", parent + "[Gone](gone.system.spec.md)", "", "relationship.part_of"},
		{"wrong kind", parent + "[Feature](../../sales/specs/features/buy.feature.spec.md)", "", "relationship.part_of"},
		{"several", parent + shop + " and " + shop, "", "relationship.part_of"},
		{"url", parent + "[Site](https://example.org)", "", "relationship.part_of"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			conformanceWrite(t, root, "dotspec.yaml", "name: business\n")
			conformanceWrite(t, root, "sales/specs/shop.system.spec.md", first+tc.shopParent)
			conformanceWrite(t, root, "sales/specs/features/buy.feature.spec.md", "---\ntype: feature-spec\n---\n# Buy\n## Description\nPlace an order.\n")
			conformanceWrite(t, root, "billing/specs/billing.system.spec.md", second+tc.billParent)
			if tc.rule == "relationship.part_of" {
				// Even when independent roots also exist, repair the hierarchy
				// before drawing conclusions about its roots.
				for _, name := range []string{"desk", "delivery"} {
					conformanceWrite(t, root, name+"/specs/"+name+".system.spec.md", strings.Replace(first, "Shop", name, 1))
				}
			}
			result := conformanceExport(t, root)
			if tc.rule == "" {
				for _, s := range []*Snapshot{result.Snapshot, cloneSnapshot(t, result.Snapshot)} {
					g := NewSpecification(s)
					id, conflict := g.RootSystem()
					if result.ExitCode != 0 || conflict != nil || g.subjects[id].Name != "Shop" {
						t.Fatal(id, conflict, s.Diagnostics)
					}
				}
				return
			}
			found := false
			for _, d := range result.Snapshot.Diagnostics {
				if d["code"] == tc.rule && d["severity"] == "error" {
					found = true
				}
				if d["code"] == "project.multiple-roots" && tc.rule != "project.multiple-roots" {
					t.Fatal("spurious multiple roots", d)
				}
			}
			if !found || result.ExitCode != 1 {
				t.Fatal(result.ExitCode, result.Snapshot.Diagnostics)
			}
		})
	}
}

func TestProjectRootNeedsACompleteDeclaredSelection(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"left", "right"} {
		conformanceWrite(t, root, name+"/specs/"+name+".system.spec.md", "---\ntype: system-spec\n---\n# "+name+"\n## Purpose\nWork.\n## Scope\nHere.\n")
	}
	noRoot := func(result ExportResult) {
		t.Helper()
		if id, conflict := NewSpecification(result.Snapshot).RootSystem(); id != "" || conflict != nil {
			t.Fatal(id, conflict)
		}
		for _, d := range result.Snapshot.Diagnostics {
			if d["code"] == "project.multiple-roots" {
				t.Fatal(d)
			}
		}
	}
	manifestless := conformanceExport(t, root)
	noRoot(manifestless)
	if manifestless.ExitCode != 0 {
		t.Fatal(manifestless.Snapshot.Diagnostics)
	}
	conformanceWrite(t, root, "dotspec.yaml", "name: project\n")
	inventory := check.InspectSources(root, speckinds.All()...)
	inventory.DiscoveryComplete = false
	incomplete := ExportInspection(inventory, speckinds.All())
	noRoot(incomplete)
	if incomplete.ExitCode != 2 {
		t.Fatalf("incomplete inspection exited %d", incomplete.ExitCode)
	}
	limited := ExportInspection(check.InspectSources(root, system.CheckType()), speckinds.All())
	noRoot(limited)
	if limited.ExitCode != 0 {
		t.Fatal(limited.Snapshot.Diagnostics)
	}
	conformanceWrite(t, root, "left/specs/requirements/work.requirement.spec.md", "---\ntype: requirement-spec\n---\n# Work\n## Statement\nProcess orders.\n")
	partial := conformanceExport(t, filepath.Join(root, "left", "specs", "requirements"))
	noRoot(partial)
	g := NewSpecification(partial.Snapshot)
	work, _ := g.Subject(String(designRecord(t, partial.Snapshot, "Requirement", "Work"), "id"))
	if !work.Selected || work.External || work.System == "" {
		t.Fatal(work)
	}
}
