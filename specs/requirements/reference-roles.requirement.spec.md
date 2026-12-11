---
type: requirement-spec
verification:
  - name: Catalog a suite and resolve its declarations
    source: ../../internal/integration/testdata/catalog.txtar
  - name: Inspect the roles of incoming references
    source: ../../internal/integration/testdata/sources.txtar
---

# Distinguish governing sources from contextual references

## Applies to

**Targets:** [Source inspection](../../internal/check/specs/source-inspection.component.spec.md) and [Specification model](../../internal/model/specs/specification-model.component.spec.md).

### Conditions

Inspection of authored links, native declarations and verification entries, including a file that plays more than one role.

## Statement

The inventory must preserve who declared a source, what it defines, which procedures assess it and where it was cited for context. A contextual citation alone must confer no authority.

## Criterion

Use the same file as a named suite and an illustration. Each incoming occurrence retains its own role and location. The [snapshot](model-source-fidelity.requirement.spec.md) preserves each declaration’s owner, source, procedures and contextual links. The [report](specification-catalog.requirement.spec.md) keeps contextual references beside the passages they explain.

A whole-project check identifies candidate artifacts in recognized formats and project-selected patterns. Discovering an unlisted candidate leaves it unclaimed until an author declares it.

## Rationale

The sample message shown to a guest might change without changing the required outcome.

## Supports

[Fewer accidental constraints](../jobs/interpret-requirements.job.spec.md#fewer-accidental-constraints) and [Fewer assumptions mistaken for decisions](../jobs/develop-requirements.job.spec.md#fewer-assumptions-mistaken-for-decisions).
