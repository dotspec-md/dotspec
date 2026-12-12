---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/adoption.requirement.spec.md#adopt-dotspec-in-an-existing-project"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Adopt dotspec in an existing project

## Statement

A contributor must be able to publish a useful first specification with the default manifest, preserving the authority of existing requirements, procedures and build tooling. The installed handbook must explain how to start small and leave the next contributor a route to those decisions.

## Applies to

**Targets:** [Authoring](<../components/authoring/authoring.component.spec-report.md>) and [Project operations](<../components/project-operations/project-operations.component.spec-report.md>).

### Conditions

A contributor or coding agent starts a specification in an established repository.

## Criterion

Open the [adoption guide](<../../../../docs/cli-handbook/guides/adoption.md>) with `dotspec docs adoption`. Initialize one project, describe the system and catalog an existing decision and its procedure. Build and check without a wrapper or custom configuration. Follow the report to the original decision and procedure. Confirm the original files are unchanged. A fresh contributor can identify the source to edit and recognize a question the specification leaves open.

## Rationale

Introducing a second copy of the team’s policy makes the decision harder to maintain.

## Supports

[Less disruption during adoption](<../jobs/adopt-dotspec.job.spec-report.md#less-disruption-during-adoption>) and [Fewer missed decisions](<../jobs/adopt-dotspec.job.spec-report.md#fewer-missed-decisions>).

## Verification

- [Introduce a specification alongside an existing policy and verification procedure](<../../../../internal/integration/testdata/adoption.txtar>)
- [Evaluate a fresh contributor’s discovery of the existing decision](<../../../../docs/maintainers/reader-exercise.md#evaluate-adoption>)

## Related specifications

**Feature**

- [Authoring handbook](<../features/authoring-handbook.feature.spec-report.md>)

**Quality attribute**

- [Source preservation](<../quality/reliability/source-preservation/source-preservation.quality-attribute.spec-report.md>)
- [Usability](<../quality/usability/usability.quality-attribute.spec-report.md>)

---

[View source](<../../../../specs/requirements/adoption.requirement.spec.md#adopt-dotspec-in-an-existing-project>)
