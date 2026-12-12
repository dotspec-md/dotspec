---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/incoming-references.requirement.spec.md#find-direct-references-to-a-source"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Find direct references to a source

## Statement

Return the direct incoming references in the file’s enclosing project, using the invoking project for a shared file outside a project. Identify the referring subjects and occurrences.

## Applies to

**Targets:** [Source inspection](<../components/source-inspection/source-inspection.component.spec-report.md>).

### Conditions

An inventory request for an existing file in a project, or a shared file selected from a project.

## Criterion

Select a suite cited in two passages. Each reference identifies where to look and the role it plays. A reference to one of those passages is not a direct reference to the suite. A complete inventory with no references and an incomplete search have distinct outcomes.

The [source inventory](<../../../../docs/reference/inspection.md#discover-specification-sources>) defines scope and selection.

## Rationale

A maintainer changing a shared contract needs a starting point for the next review.

## Supports

[Less time finding affected decisions](<../jobs/manage-requirements.job.spec-report.md#less-time-finding-affected-decisions>) and [Fewer overlooked dependencies](<../jobs/manage-requirements.job.spec-report.md#fewer-overlooked-dependencies>).

## Verification

- [Select a source by path and read its incoming declarations](<../../../../internal/integration/testdata/sources.txtar>)

## Related specifications

**Feature**

- [Requirements traceability](<../features/requirements-traceability.feature.spec-report.md>)

---

[View source](<../../../../specs/requirements/incoming-references.requirement.spec.md#find-direct-references-to-a-source>)
