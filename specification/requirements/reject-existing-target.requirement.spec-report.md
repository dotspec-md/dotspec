---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/reject-existing-target.requirement.spec.md#reject-initialization-at-an-existing-target"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Reject initialization at an existing target

## Statement

If the project manifest, root system source or requested new specification already exists, the command must leave it intact and exit unsuccessfully. An existing [agent instruction file](<direct-coding-agents-to-the-current-specification.requirement.spec-report.md>) may receive guidance after successful project creation.

## Applies to

**Targets:** [Authoring](<../components/authoring/authoring.component.spec-report.md>).

### Conditions

Project initialization with `dotspec init`, and creation with `dotspec new <kind>` for every supported specification kind, including adoption of a named quality attribute that the system already declares.

## Criterion

Attempt creation twice for the same path. The second attempt exits with status 2, identifies the conflict and leaves the original file intact. Before creating a project, detect existing systems anywhere its scan would select. Report a conflict and leave the manifest, system sources and agent instructions untouched. Systems owned by nested projects are outside this check. Confirm the same protection for an existing attribute declaration.

## Rationale

Contributors must not mistake an existing specification for a newly created one.
An existing target requires an explicit editing decision.

## Supports

[Less work based on superseded decisions](<../jobs/manage-requirements.job.spec-report.md#less-work-based-on-superseded-decisions>).

## Verification

- [Preserve an existing project](<../../internal/integration/testdata/init.txtar>)
- [Detect systems within the proposed project boundary](<../../internal/project/start_test.go#L82>)
- [Refuse a repeated draft](<../../internal/integration/testdata/workflow.txtar>)
- [Refuse an existing attribute](<../../internal/integration/testdata/quality-convention.txtar>)

## Related specifications

**Feature**

- [Specification templates](<../features/specification-templates.feature.spec-report.md>)

**Quality attribute**

- [Source preservation](<../quality/reliability/source-preservation/source-preservation.quality-attribute.spec-report.md>)

---

[View source](<../../specs/requirements/reject-existing-target.requirement.spec.md#reject-initialization-at-an-existing-target>)
