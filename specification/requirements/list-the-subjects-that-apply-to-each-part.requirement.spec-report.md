---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/report-directories.requirement.spec.md#list-the-subjects-that-apply-to-each-part"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# List the subjects that apply to each part

## Statement

Include each subject once per applicable directory, preserving distinct subjects with the same title. Respect ownership, explicit applicability and the boundaries of separately specified subsystems.

## Applies to

**Targets:** [Specification model](<../components/specification-model/specification-model.component.spec-report.md>) and [Report publisher](<../components/report-publisher/report-publisher.component.spec-report.md>).

### Conditions

Inline directories, standalone indexes and directories on individual subject reports.

## Criterion

A system includes its own and its components’ subjects up to a separately specified subsystem. A component covers its component hierarchy. Explicit applicability also selects members. List titles alphabetically within type with stable ordering for ties. Link each to its canonical detail. Adding a feature, applicability target or classification creates another route to the same report without moving it. Preview the authored goal, description or statement when available, marking truncation with an ellipsis. A missing preview leaves the title alone.

Give populated Rules, Jobs, Requirements and Use cases their own system sections. A component-owned promise such as To-do’s Acknowledge after commit appears both under its component and in the parent system’s Requirements. Explain ownership, refinement and applicability on the subject pages.

Show one Quality Attributes section with one entry per attribute, including those with multiple parents. Attribute pages link to parents, children and classified requirements. Link the quality model catalog in the footer when present.

List Concepts separately from Synchronizations. Include definitions in scope and external definitions referenced by scoped uses. Nest named uses at the end of each entry under Uses. Preserve external destinations without a local report. Mark a use awaiting a definition by its own title. The definition lists named uses under Used as. Each use links back to Concepts and identifies its resolved definition under Uses.

## Rationale

Someone changing one component needs both its local promises and the shared requirements that apply to it.

## Supports

[Fewer missed obligations](<../jobs/work-out-which-behavior-to-implement.job.spec-report.md#fewer-missed-obligations>) and [Fewer overlooked dependencies](<../jobs/manage-requirements.job.spec-report.md#fewer-overlooked-dependencies>).

## Verification

- [Check ownership, applicability and feature links in live and saved specifications](<../../internal/model/boundaries_test.go#L9>)
- [Inspect component and subsystem boundaries](<../../internal/cli/build_test.go#L75>)
- [Keep definitions and named uses distinct](<../../internal/cli/build_test.go#L800>)
- [Verify scoped links and directory membership](<../../internal/specdoc/files_test.go#L197>)
- [Show previews as collections grow](<../../internal/cli/build_test.go#L938>)
- [Follow a promise from feature and system indexes](<../../scripts/check-example/check.py>)

## Related specifications

**Feature**

- [Specification reports](<../features/specification-reports.feature.spec-report.md>)

**Quality attribute**

- [Usability](<../quality/usability/usability.quality-attribute.spec-report.md>)

---

[View source](<../../specs/requirements/report-directories.requirement.spec.md#list-the-subjects-that-apply-to-each-part>)
