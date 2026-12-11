---
type: requirement-spec
quality_attributes: [usability]
verification:
  - name: Create and list each registered draft and reject overwrites
    source: ../../internal/cli/kinds_test.go#TestKindTableContracts
  - name: Create a feature and find its guide
    source: ../../internal/integration/testdata/workflow.txtar
  - name: Choose a use case template
    source: ../../internal/integration/testdata/use-cases.txtar
---

# Start an editable specification in the chosen format

## Applies to

**Targets:** [Authoring tools](../../internal/guide/specs/authoring-tools.component.spec.md).

### Conditions

A contributor selects a supported kind and a fresh target in an appropriate project directory.

## Statement

Create a Markdown draft for that kind and report its path and installed authoring guide. Make the prompts specific enough to distinguish the decisions the author needs to record.

## Criterion

Create a feature for task search. The draft identifies its type and title and separates Description, Purpose, Groups and Supports. The guide opens at feature authoring. For a use case, requesting the detailed draft adds context prompts without changing the format accepted by the checker.

## Rationale

An author needs to know where to record a capability’s purpose and where to link the behavior that delivers it.

## Supports

[Fewer conflicting interpretations](../jobs/develop-requirements.job.spec.md#fewer-conflicting-interpretations).

## Related specifications

[Existing targets](reject-existing-target.requirement.spec.md) must survive a repeated request.
