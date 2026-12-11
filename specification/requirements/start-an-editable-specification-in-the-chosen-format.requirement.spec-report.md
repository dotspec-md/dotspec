---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/create-draft.requirement.spec.md#start-an-editable-specification-in-the-chosen-format"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Start an editable specification in the chosen format

## Statement

Create a Markdown draft for that kind and report its path and installed authoring guide. Make the prompts specific enough to distinguish the decisions the author needs to record.

## Applies to

**Targets:** [Authoring tools](<../components/authoring-tools/authoring-tools.component.spec-report.md>).

### Conditions

A contributor selects a supported kind and a fresh target in an appropriate project directory.

## Criterion

Create a feature for task search. The draft identifies its type and title and separates Description, Purpose, Groups and Supports. The guide opens at feature authoring. For a use case, requesting the detailed draft adds context prompts without changing the format accepted by the checker.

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

- [Create and list each registered draft and reject overwrites](<../../internal/cli/kinds_test.go#L16>)
- [Create a feature and find its guide](<../../internal/integration/testdata/workflow.txtar>)
- [Choose a use case template](<../../internal/integration/testdata/use-cases.txtar>)

---

[View source](<../../specs/requirements/create-draft.requirement.spec.md#start-an-editable-specification-in-the-chosen-format>)
