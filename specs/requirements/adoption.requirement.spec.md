---
type: requirement-spec
quality_attributes: [usability, source-preservation]
verification:
  - name: Introduce a specification alongside an existing policy and verification procedure
    source: ../../internal/integration/testdata/adoption.txtar
  - name: Evaluate a fresh contributor’s discovery of the existing decision
    source: ../../docs/maintainers/reader-exercise.md#evaluate-adoption
---

# Adopt dotspec in an existing project

## Applies to

**Targets:** [Authoring](../../internal/guide/specs/authoring.component.spec.md) and [Project operations](../../internal/project/specs/project-operations.component.spec.md).

### Conditions

A contributor or coding agent starts a specification in an established repository.

## Statement

A contributor must be able to publish a useful first specification with the default manifest, preserving the authority of existing requirements, procedures and build tooling. The installed handbook must explain how to start small and leave the next contributor a route to those decisions.

## Criterion

Open the [adoption guide](../../docs/cli-handbook/guides/adoption.md) with `dotspec docs adoption`. Initialize one project, describe the system and catalog an existing decision and its procedure. Build and check without a wrapper or custom configuration. Follow the report to the original decision and procedure. Confirm the original files are unchanged. A fresh contributor can identify the source to edit and recognize a question the specification leaves open.

## Rationale

Introducing a second copy of the team’s policy makes the decision harder to maintain.

## Supports

[Less disruption during adoption](../jobs/adopt-dotspec.job.spec.md#less-disruption-during-adoption) and [Fewer missed decisions](../jobs/adopt-dotspec.job.spec.md#fewer-missed-decisions).
