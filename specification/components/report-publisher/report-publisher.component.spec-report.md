---
generated_by: dotspec
type: component-spec-report
source: "../../../internal/specdoc/specs/report-publisher.component.spec.md#report-publisher"
---
[dotspec](<../../dotspec.system.spec-report.md>) › [Components](<../../dotspec.system.spec-report.md#components>)

# Report publisher

Builds linked Markdown reports and checks the published pages against the expected edition.

<details>
<summary>On this page</summary>

**Context**\
[Responsibilities](<#responsibilities>) · [Domain responsibilities](<#domain-responsibilities>) · [Scope](<#scope>)

**Design**\
[Architecture](<#architecture>) · [Contracts](<#contracts>)

[Implementation](<#implementation>)

</details>

<details>
<summary>Browse specifications</summary>

- [Requirements](<requirements.md>)

</details>

## Responsibilities

Use the model’s resolved hierarchy to place each report once and link to it through each applicable collection. Plan the [generated specification](<../../concepts/generated-specification.concept.spec-report.md>), [preserve qualifications](<../../requirements/preserve-the-meaning-of-a-published-requirement.requirement.spec-report.md>) and lead readers back to the source. Place evidence beside its procedure. Compare or write the resulting pages according to the requested operation.

## Domain responsibilities

Give each reader [a route from a question to the original decision](<../../domains/specification-communication.domain.spec-report.md>), including the conditions, exceptions and evidence needed to interpret it.

## Scope

### Boundary

The publisher displays the assessment for each procedure. The producer runs the check and the reviewer judges its relevance.

## Architecture

### Part of

[dotspec](<../../dotspec.system.spec-report.md>).

### Component context

```mermaid
flowchart LR
    owner["Report publisher"]
    owner ---|interacts with| n1["Specification model"]
    owner ---|interacts with| n2["Verification assessment"]
```

### Interactions

Use the [Specification model](<../specification-model/specification-model.component.spec-report.md>) to select subjects and resolve links. Present the results of [Verification assessment](<../verification-assessment/verification-assessment.component.spec-report.md>) beside their procedures.

## Contracts

The [publication plan](<../../../internal/specdoc/plan.go>) identifies the entry point, the pages to deliver and the links and passages that must survive rendering. Both comparison and installation use that plan.

## Implementation

[Source checks](<../../../internal/specdoc/contracts.go>) derive the content and links each page must retain. [Rendering](<../../../internal/specdoc/render.go>) and [verification entries](<../../../internal/specdoc/verification.go>) present them. [File operations](<../../../internal/specdoc/files.go>) and [inspection](<../../../internal/specdoc/verify.go>) update and check the published edition.

---

[View source](<../../../internal/specdoc/specs/report-publisher.component.spec.md#report-publisher>)
