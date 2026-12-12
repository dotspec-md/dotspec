---
type: requirement-spec
quality_attributes: [diagnosability]
verification:
  - name: Check local quality classifications
    source: ../../internal/integration/testdata/classified-requirements.txtar
  - name: Resolve a cited requirement through its own component and system
    source: ../../internal/model/system_association_test.go#TestReferencedRequirementRespectsComponentBoundary
  - name: Follow published routes and detect regressions
    source: ../../scripts/check-example/check.py
---

# Connect requirements to system qualities

## Applies to

**Targets:** [Source inspection](../../internal/check/specs/source-inspection.component.spec.md) and [Specification model](../../internal/model/specs/specification-model.component.spec.md).

### Conditions

Requirements that identify one or more qualities adopted by their governing system.

## Statement

Resolve each classification against that system’s declarations. Identify missing attributes so a contributor can correct the reference or adopt the intended term.

## Criterion

Classify one requirement under two declared qualities. Both references resolve and both attribute reports lead to the same promise. Change one ID to an undeclared term and check that the advisory identifies the unresolved classification without causing the check to fail.

When a focused inspection cites a requirement owned by a component, use the system reached through the component’s **Part of** links unless the requirement selects a system explicitly. If the inspection lacks the component or its parent, leave that classification uninspected. An enclosing directory may describe an unrelated system.

## Rationale

An accessible diagnostic can also improve diagnosability. A reviewer of either quality needs to find the same requirement.

## Supports

[Fewer missed obligations](../jobs/interpret-requirements.job.spec.md#fewer-missed-obligations).

## Related specifications

[Directory membership](report-directories.requirement.spec.md) governs the links from an attribute to its requirements.
