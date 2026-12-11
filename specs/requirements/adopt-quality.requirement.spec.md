---
type: requirement-spec
quality_attributes: [source-preservation]
verification:
  - name: Resolve a system from a nested working directory before adoption
    source: ../../internal/project/project_test.go#TestAdoptionFromComponentDirectory
  - name: Preview and adopt a term with two parents
    source: ../../internal/integration/testdata/quality-models.txtar
  - name: Reuse an existing parent
    source: ../../internal/integration/testdata/quality-convention.txtar
---

# Reuse a quality definition in a system

## Applies to

**Targets:** [Project operations](../../internal/project/specs/project-operations.component.spec.md) and [Authoring tools](../../internal/guide/specs/authoring-tools.component.spec.md).

### Conditions

A contributor adopts a named term from a bundled or local model in the nearest enclosing system.

## Statement

Create a local declaration that cites the chosen term and includes its definition. Supply missing parents while preserving the system’s existing declarations and grouping.

## Criterion

Preview a term with two parents, one already present. The preview shows the new declarations and writes nothing. Apply it, confirm that the existing parent is unchanged and classify a requirement using the new term. An unknown term or already declared selection leaves the system unchanged.

## Rationale

A team can explain what a quality means locally and still identify the common definition it started from.

## Supports

[Fewer conflicting interpretations](../jobs/develop-requirements.job.spec.md#fewer-conflicting-interpretations).
