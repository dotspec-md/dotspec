---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/reject-existing-target.requirement.spec.md#reject-initialization-at-an-existing-target"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Reject initialization at an existing target

## Statement

When the target path already exists, initialization must terminate with an
unsuccessful exit status.

## Applies to

**Targets:** [Authoring tools](<../components/authoring-tools/authoring-tools.component.spec-report.md>).

### Conditions

Project initialization with `dotspec init`, and creation with `dotspec new <kind>` for every supported specification kind, including adoption of a named quality attribute that the system already declares.

## Criterion

Attempt creation twice for the same path. The second attempt exits with status 2, identifies the conflict and leaves the original file intact. Confirm the same protection for an existing attribute declaration.

## Rationale

Contributors must not mistake an existing specification for a newly created one.
An existing target requires an explicit editing decision.

## Supports

[Less work based on superseded decisions](<../jobs/manage-requirements.job.spec-report.md#less-work-based-on-superseded-decisions>).

## Verification

- [Preserve an existing project](<../../internal/integration/testdata/init.txtar>)
- [Refuse a repeated draft](<../../internal/integration/testdata/workflow.txtar>)
- [Refuse an existing attribute](<../../internal/integration/testdata/quality-convention.txtar>)

## Related specifications

**Feature**

- [Specification templates](<../features/specification-templates.feature.spec-report.md>)

**Quality attribute**

- [Source preservation](<../quality/reliability/source-preservation/source-preservation.quality-attribute.spec-report.md>)

---

[View source](<../../specs/requirements/reject-existing-target.requirement.spec.md#reject-initialization-at-an-existing-target>)
