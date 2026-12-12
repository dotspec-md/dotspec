---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/adopt-quality.requirement.spec.md#reuse-a-quality-definition-in-a-system"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Reuse a quality definition in a system

## Statement

Create a local declaration that cites the chosen term and includes its definition. Supply missing parents while preserving the system’s existing declarations and grouping.

## Applies to

**Targets:** [Project operations](<../components/project-operations/project-operations.component.spec-report.md>) and [Authoring](<../components/authoring/authoring.component.spec-report.md>).

### Conditions

A contributor adopts a named term from a bundled or local model in the nearest enclosing system.

## Criterion

Preview a term with two parents, one already present. The preview shows the new declarations and writes nothing. Apply it, confirm that the existing parent is unchanged and classify a requirement using the new term. An unknown term or already declared selection leaves the system unchanged.

## Rationale

A team can explain what a quality means locally and still identify the common definition it started from.

## Supports

[Fewer conflicting interpretations](<../jobs/develop-requirements.job.spec-report.md#fewer-conflicting-interpretations>).

## Verification

- [Resolve a system from a nested working directory before adoption](<../../../../internal/project/project_test.go#L69>)
- [Preview and adopt a term with two parents](<../../../../internal/integration/testdata/quality-models.txtar>)
- [Reuse an existing parent](<../../../../internal/integration/testdata/quality-convention.txtar>)

## Related specifications

**Feature**

- [Quality models](<../features/quality-models.feature.spec-report.md>)

**Quality attribute**

- [Source preservation](<../quality/reliability/source-preservation/source-preservation.quality-attribute.spec-report.md>)

---

[View source](<../../../../specs/requirements/adopt-quality.requirement.spec.md#reuse-a-quality-definition-in-a-system>)
