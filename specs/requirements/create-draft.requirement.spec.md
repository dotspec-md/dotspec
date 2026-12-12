---
type: requirement-spec
quality_attributes: [usability]
verification:
  - name: Create and list each registered draft and reject overwrites
    source: ../../internal/cli/kinds_test.go#TestKindTableContracts
  - name: Create a feature and find its guide
    source: ../../internal/integration/testdata/workflow.txtar
  - name: Draft and elaborate a use case
    source: ../../internal/integration/testdata/use-cases.txtar
---

# Start an editable specification in the chosen format

## Applies to

**Targets:** [Authoring](../../internal/guide/specs/authoring.component.spec.md).

### Conditions

A contributor selects a supported kind and a fresh target in an appropriate project directory.

## Statement

Provide one Markdown starting point per kind and report its path and installed authoring guide. Prompt the author for the decisions that belong in the draft. Explain optional elaboration in the guide.

## Criterion

Create a feature for task search. The draft identifies its type and title and separates Description, Purpose, Groups and Supports. The guide opens at feature authoring. A use-case draft prompts for the successful interaction, what the actor can count on afterward, alternative paths and the significance of their order. The guide shows how to add preconditions and protections that apply even on failure.

## Rationale

An author needs to know where to record a capability’s purpose and where to link the behavior that delivers it.

## Supports

[Fewer conflicting interpretations](../jobs/develop-requirements.job.spec.md#fewer-conflicting-interpretations).

## Related specifications

[Existing targets](reject-existing-target.requirement.spec.md) must survive a repeated request.
