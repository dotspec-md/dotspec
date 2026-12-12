---
type: requirement-spec
id: reject-existing-target
quality_attributes: [source-preservation]
verification:
  - name: Preserve an existing project
    source: ../../internal/integration/testdata/init.txtar
  - name: Detect systems within the proposed project boundary
    source: ../../internal/project/start_test.go#TestStartWithExistingSystems
  - name: Refuse a repeated draft
    source: ../../internal/integration/testdata/workflow.txtar
  - name: Refuse an existing attribute
    source: ../../internal/integration/testdata/quality-convention.txtar
---

# Reject initialization at an existing target

## Applies to

**Targets:** [Authoring](../../internal/guide/specs/authoring.component.spec.md).

### Conditions

Project initialization with `dotspec init`, and creation with `dotspec new <kind>` for every supported specification kind, including adoption of a named quality attribute that the system already declares.

## Statement

If the project manifest, root system source or requested new specification already exists, the command must leave it intact and exit unsuccessfully. An existing [agent instruction file](agent-instructions.requirement.spec.md) may receive guidance after successful project creation.

## Criterion

Attempt creation twice for the same path. The second attempt exits with status 2, identifies the conflict and leaves the original file intact. Before creating a project, detect existing systems anywhere its scan would select. Report a conflict and leave the manifest, system sources and agent instructions untouched. Systems owned by nested projects are outside this check. Confirm the same protection for an existing attribute declaration.

## Rationale

Contributors must not mistake an existing specification for a newly created one.
An existing target requires an explicit editing decision.

## Supports

[Less work based on superseded decisions](../jobs/manage-requirements.job.spec.md#less-work-based-on-superseded-decisions).
