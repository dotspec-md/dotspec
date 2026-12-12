---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/reference-roles.requirement.spec.md#distinguish-governing-sources-from-contextual-references"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Distinguish governing sources from contextual references

## Statement

The inventory must preserve who declared a source, what it defines, which procedures assess it and where it was cited for context. A contextual citation alone must confer no authority.

## Applies to

**Targets:** [Source inspection](<../components/source-inspection/source-inspection.component.spec-report.md>) and [Specification model](<../components/specification-model/specification-model.component.spec-report.md>).

### Conditions

Inspection of authored links, native declarations and verification entries, including a file that plays more than one role.

## Criterion

Use the same file as a named suite and an illustration. Each incoming occurrence retains its own role and location. The [snapshot](<model-source-fidelity.requirement.spec-report.md>) preserves each declaration’s owner, source, procedures and contextual links. The [report](<identify-the-governing-source-of-a-decision.requirement.spec-report.md>) keeps contextual references beside the passages they explain.

A whole-project check identifies candidate artifacts in recognized formats and project-selected patterns. Discovering an unlisted candidate leaves it unclaimed until an author declares it.

## Rationale

The sample message shown to a guest might change without changing the required outcome.

## Supports

[Fewer accidental constraints](<../jobs/work-out-which-behavior-to-implement.job.spec-report.md#fewer-accidental-constraints>) and [Fewer assumptions mistaken for decisions](<../jobs/develop-requirements.job.spec-report.md#fewer-assumptions-mistaken-for-decisions>).

## Verification

- [Catalog a suite and resolve its declarations](<../../../../internal/integration/testdata/catalog.txtar>)
- [Inspect the roles of incoming references](<../../../../internal/integration/testdata/sources.txtar>)

## Related specifications

**Feature**

- [Model export](<../features/model-export.feature.spec-report.md>)
- [Specification catalog](<../features/specification-catalog.feature.spec-report.md>)

---

[View source](<../../../../specs/requirements/reference-roles.requirement.spec.md#distinguish-governing-sources-from-contextual-references>)
