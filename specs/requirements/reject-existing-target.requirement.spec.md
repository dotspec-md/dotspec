---
type: requirement-spec
id: reject-existing-target
quality_attributes: [source-preservation]
verification:
  - name: Preserve an existing project
    source: ../../internal/integration/testdata/init.txtar
  - name: Refuse a repeated draft
    source: ../../internal/integration/testdata/workflow.txtar
  - name: Refuse an existing attribute
    source: ../../internal/integration/testdata/quality-convention.txtar
---

# Reject initialization at an existing target

## Applies to

**Targets:** [Authoring tools](../../internal/guide/specs/authoring-tools.component.spec.md).

### Conditions

Project initialization with `dotspec init`, and creation with `dotspec new <kind>` for every supported specification kind, including adoption of a named quality attribute that the system already declares.

## Statement

When the target path already exists, initialization must terminate with an
unsuccessful exit status.

## Criterion

Attempt creation twice for the same path. The second attempt exits with status 2, identifies the conflict and leaves the original file intact. Confirm the same protection for an existing attribute declaration.

## Rationale

Contributors must not mistake an existing specification for a newly created one.
An existing target requires an explicit editing decision.

## Supports

[Less work based on superseded decisions](../jobs/manage-requirements.job.spec.md#less-work-based-on-superseded-decisions).
