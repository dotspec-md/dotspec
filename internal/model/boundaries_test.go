package model

import (
	"slices"
	"strings"
	"testing"
)

func TestObligationScopesAndTraceability(t *testing.T) {
	root := structureFixture(t)
	conformanceWrite(t, root, "shipping/specs/shipping.system.spec.md", `---
type: system-spec
---
# Shipping
## Purpose
Ship purchases.
## Scope
Delivery.
## Part of
[Online Store](../../specs/online-store.system.spec.md)
`)
	conformanceWrite(t, root, "shipping/specs/requirements/pack.requirement.spec.md", `---
type: requirement-spec
---
# Pack orders
## Statement
Pack each order once.
## Related specifications
[Inventory](../../../components/inventory/specs/inventory.component.spec.md)
`)
	result := conformanceExport(t, root)
	if result.ExitCode != 0 {
		t.Fatal(result.Snapshot.Diagnostics)
	}
	s := result.Snapshot
	id := func(kind, name string) string { return String(designRecord(t, s, kind, name), "id") }
	store, ship := id("System", "Online Store"), id("System", "Shipping")
	stock, reservations := id("Component", "Inventory"), id("Component", "Reservations")
	reserve, pack := id("Requirement", "Reserve purchased stock"), id("Requirement", "Pack orders")
	for _, snapshot := range []*Snapshot{s, cloneSnapshot(t, s)} {
		g := NewSpecification(snapshot)
		if !g.Inside(ship, store) || !slices.Equal(g.ObligationScopes(pack), []string{ship}) {
			t.Fatal("subsystem leaked", g.ObligationScopes(pack))
		}
		scopes := g.ObligationScopes(reserve)
		if len(scopes) != 3 || !slices.Contains(scopes, stock) || !slices.Contains(scopes, reservations) || !slices.Contains(scopes, store) {
			t.Fatal(scopes)
		}
		groups := 0
		for edge := range g.Incoming(reserve) {
			if edge.Projection == "Feature.groups" {
				groups++
				if !slices.Contains(slices.Collect(g.Outgoing(edge.Subject)), edge) {
					t.Fatal("missing forward relationship", edge)
				}
			}
		}
		if groups != 2 {
			t.Fatal(groups)
		}
		subject, ok := g.Subject(reserve)
		if !ok || subject.System != store || subject.Owner != store || !strings.HasSuffix(subject.Source, "reserve-stock.requirement.spec.md") {
			t.Fatal(subject)
		}
	}
}

func TestSystemDomainAndContractQueries(t *testing.T) {
	root := t.TempDir()
	put := func(path, body string) { t.Helper(); conformanceWrite(t, root, path, body) }
	put("dotspec.yaml", "name: example\n")
	put("specs/domains/delivery.domain.spec.md", "---\ntype: domain-spec\n---\n# Delivery\n\nMoving parcels to recipients.\n")
	put("specs/store.system.spec.md", `---
type: system-spec
specifications:
  - name: Delivery schedule
    defines: contracts
    source: schedule.md
    verification:
      - name: Check delivery days
        source: ../check.sh
---
# Store
## Purpose
Accept orders.
## Scope
Retail.
## Domain strategy
### [Delivery](domains/delivery.domain.spec.md)
**Strategic role:** Supporting

Shipping completes an order.
## Provided interfaces
### Order desk
Accept new orders.
#### Contracts
[Delivery schedule](schedule.md).
`)
	put("specs/schedule.md", "# Schedule\n")
	put("check.sh", "exit 0\n")
	put("shipping/specs/shipping.system.spec.md", `---
type: system-spec
---
# Shipping
## Purpose
Arrange deliveries.
## Scope
Parcels.
## Part of
[Store](../../specs/store.system.spec.md)
## Domain strategy
### [Delivery](../../specs/domains/delivery.domain.spec.md)
**Strategic role:** Core

Fast delivery distinguishes the service.
## Domain responsibilities
[Track each parcel](../../specs/domains/delivery.domain.spec.md).
`)
	put("shipping/intake/specs/intake.component.spec.md", `---
type: component-spec
---
# Intake
## Part of
[Shipping](../../specs/shipping.system.spec.md)
## Responsibilities
Record new orders.
## Contracts
Receive orders from the [desk](../../../specs/store.system.spec.md#order-desk).
`)
	result := conformanceExport(t, root)
	s := result.Snapshot
	if result.ExitCode != 0 {
		t.Fatal(s.Diagnostics)
	}
	id := func(kind, name string) string { return String(designRecord(t, s, kind, name), "id") }
	store, ship := id("System", "Store"), id("System", "Shipping")
	intake := id("Component", "Intake")
	delivery, desk := id("Domain", "Delivery"), id("Interface", "Order desk")
	for _, snapshot := range []*Snapshot{s, cloneSnapshot(t, s)} {
		g := NewSpecification(snapshot)
		for system, want := range map[string]string{store: "supporting", ship: "core"} {
			a, found := g.Assessment(system, delivery)
			if !found || a.Role != want {
				t.Fatal(a, want)
			}
		}
		refs := g.Responsibilities(ship)
		if len(g.Responsibilities(store)) != 0 || len(refs) != 1 || refs[0].Target != delivery || !slices.Contains(slices.Collect(g.ReferencedBy(delivery)), refs[0]) {
			t.Fatal(refs)
		}
		if !slices.Equal(g.Boundary(store).Subsystems, []string{ship}) || !slices.Equal(g.ContractInterfaces(intake), []string{desk}) {
			t.Fatal(g.Boundary(store), g.ContractInterfaces(intake))
		}
		defs := g.GoverningSources(store)
		if len(defs) != 1 || defs[0].Target != "schedule.md" {
			t.Fatal(defs)
		}
		subjects, err := g.VerificationSubjects()
		if err != nil || !slices.ContainsFunc(subjects, func(v VerificationSubject) bool {
			return v.ID == defs[0].ID && v.Native == "specs/schedule.md" && len(v.Procedures) == 1 && v.Procedures[0].Target == "check.sh"
		}) {
			t.Fatal(subjects, err)
		}
	}
}
