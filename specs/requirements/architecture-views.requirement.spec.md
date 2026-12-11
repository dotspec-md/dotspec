---
type: requirement-spec
quality_attributes: [usability]
verification:
  - name: Find the same promise through assessment and publication
    source: ../../scripts/check-specification/reader.py
  - name: Check system boundaries, domain roles and contracts in live and saved specifications
    source: ../../internal/model/boundaries_test.go#TestSystemDomainAndContractQueries
  - name: Distinguish interactions and contract edges
    source: ../../internal/specdoc/render_test.go#TestArchitectureConnectsOnlyVisiblePeersAndContracts
  - name: Follow published routes and detect regressions
    source: ../../scripts/check-example/check.py
---

# Show the parts and interactions of a system

## Applies to

**Targets:** [Specification model](../../internal/model/specs/specification-model.component.spec.md) and [Report publisher](../../internal/specdoc/specs/report-publisher.component.spec.md).

### Conditions

System and component reports with parts, interactions or interfaces.

## Statement

Distinguish what a system contains from what its parts communicate with and which contracts they depend on.

## Criterion

Lead the component view with authored Architecture content. Place immediate parts inside a labeled boundary. Identify declared external interaction partners. When both structure and context are available, present separate diagrams. Connect visible direct peers only for explicit interactions and draw a reciprocal interaction once. Draw an edge to a visible interface for an explicit Contracts link. A prose mention alone creates no edge.

List Subsystems, Components and Interfaces when populated. After a part’s description, list its explicit domain responsibilities. Label each domain link with the reporting system’s role or Unassessed. Keep strategic annotations out of the diagrams. Readers can open a subsystem to see the contributions of its own parts. Interface details identify the provider or consumer.

## Rationale

A change to a contract affects callers that a containment diagram alone cannot identify.

## Supports

[Fewer overlooked dependencies](../jobs/manage-requirements.job.spec.md#fewer-overlooked-dependencies).
