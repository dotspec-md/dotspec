---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/create-draft.requirement.spec.md#start-an-editable-specification-in-the-chosen-format"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Start an editable specification in the chosen format

## Statement

Provide one Markdown starting point per kind and report its path and installed authoring guide. Prompt the author for the decisions that belong in the draft. Explain optional elaboration in the guide.

## Applies to

**Targets:** [Authoring](<../components/authoring/authoring.component.spec-report.md>).

### Conditions

A contributor selects a supported kind and a fresh target in an appropriate project directory.

## Criterion

Create a feature for task search. The draft identifies its type and title and separates Description, Purpose, Groups and Supports. The guide opens at feature authoring. A use-case draft prompts for the successful interaction, what the actor can count on afterward, alternative paths and the significance of their order. The guide shows how to add preconditions and protections that apply even on failure.

## Rationale

An author needs to know where to record a capability’s purpose and where to link the behavior that delivers it.

## Supports

[Fewer conflicting interpretations](<../jobs/develop-requirements.job.spec-report.md#fewer-conflicting-interpretations>).

## Related specifications

[Existing targets](<reject-existing-target.requirement.spec-report.md>) must survive a repeated request.

**Feature**

- [Specification templates](<../features/specification-templates.feature.spec-report.md>)

**Quality attribute**

- [Usability](<../quality/usability/usability.quality-attribute.spec-report.md>)

## Verification

- [Create and list each registered draft and reject overwrites](<../../../../internal/cli/kinds_test.go#L16>)
- [Create a feature and find its guide](<../../../../internal/integration/testdata/workflow.txtar>)
- [Draft and elaborate a use case](<../../../../internal/integration/testdata/use-cases.txtar>)

---

[View source](<../../../../specs/requirements/create-draft.requirement.spec.md#start-an-editable-specification-in-the-chosen-format>)
