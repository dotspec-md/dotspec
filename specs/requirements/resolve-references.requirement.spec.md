---
type: requirement-spec
quality_attributes: [diagnosability]
verification:
  - name: Catalog a suite and resolve its declarations
    source: ../../internal/integration/testdata/catalog.txtar
  - name: Reference resolution and repository boundaries
    source: ../../internal/check/references_test.go#TestReferenceBoundaries
---

# Resolve references to files and definitions

## Applies to

**Targets:** [Source inspection](../../internal/check/specs/source-inspection.component.spec.md).

### Conditions

Focused and project checks of successfully parsed selected sources and their enclosing system context.

## Statement

Check direct local references against the addressed file and, for supported fragments, the indicated heading, identifier or native definition. Identify a broken reference at the referring occurrence.

## Criterion

Rename a cited scenario and check again. The finding identifies the referring source and the missing definition. Restore the name and the finding clears. A target outside the selected subtree can supply context without starting another traversal. Remote locators remain unfetched and uninspected fragments carry no claim of validation.

Apply the [reference contract](../../docs/reference/inspection.md#references) for supported addresses, repository boundaries, malformed targets and read failures.

## Rationale

An accessible file can still have lost the scenario that governed the change.

## Supports

[Less time finding the governing source](../jobs/interpret-requirements.job.spec.md#less-time-finding-the-governing-source) and [Fewer overlooked dependencies](../jobs/manage-requirements.job.spec.md#fewer-overlooked-dependencies).
