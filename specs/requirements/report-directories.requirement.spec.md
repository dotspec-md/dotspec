---
type: requirement-spec
quality_attributes: [usability]
verification:
  - name: Check ownership, applicability and feature links in live and saved specifications
    source: ../../internal/model/boundaries_test.go#TestObligationScopesAndTraceability
  - name: Inspect component and subsystem boundaries
    source: ../../internal/cli/build_test.go#TestGeneratedSpecScopedSystemsAndComponents
  - name: Keep definitions and named uses distinct
    source: ../../internal/cli/build_test.go#TestConceptDirectoriesPreserveDistinctDefinitionsAndScopedUses
  - name: Verify scoped links and directory membership
    source: ../../internal/specdoc/files_test.go#TestCheckScopedLinksAndIndexMembership
  - name: Show previews as collections grow
    source: ../../internal/cli/build_test.go#TestReportPreviewsAsCollectionsGrow
  - name: Follow a promise from feature and system indexes
    source: ../../scripts/check-example/check.py
---

# List the subjects that apply to each part

## Applies to

**Targets:** [Specification model](../../internal/model/specs/specification-model.component.spec.md) and [Report publisher](../../internal/specdoc/specs/report-publisher.component.spec.md).

### Conditions

Inline directories, standalone indexes and directories on individual subject reports.

## Statement

Include each subject once per applicable directory, preserving distinct subjects with the same title. Respect ownership, explicit applicability and the boundaries of separately specified subsystems.

## Criterion

A system includes its own and its components’ subjects up to a separately specified subsystem. A component covers its component hierarchy. Explicit applicability also selects members. List titles alphabetically within type with stable ordering for ties. Link each to its canonical detail. Adding a feature, applicability target or classification creates another route to the same report without moving it. Preview the authored goal, description or statement when available, marking truncation with an ellipsis. A missing preview leaves the title alone.

Give populated Rules, Jobs, Requirements and Use cases their own system sections. A component-owned promise such as To-do’s Acknowledge after commit appears both under its component and in the parent system’s Requirements. Explain ownership, refinement and applicability on the subject pages.

Show one Quality Attributes section with one entry per attribute, including those with multiple parents. Attribute pages link to parents, children and classified requirements. Link the quality model catalog in the footer when present.

List Concepts separately from Synchronizations. Include definitions in scope and external definitions referenced by scoped uses. Nest named uses at the end of each entry under Uses. Preserve external destinations without a local report. Mark a use awaiting a definition by its own title. The definition lists named uses under Used as. Each use links back to Concepts and identifies its resolved definition under Uses.

## Rationale

Someone changing one component needs both its local promises and the shared requirements that apply to it.

## Supports

[Fewer missed obligations](../jobs/interpret-requirements.job.spec.md#fewer-missed-obligations) and [Fewer overlooked dependencies](../jobs/manage-requirements.job.spec.md#fewer-overlooked-dependencies).
