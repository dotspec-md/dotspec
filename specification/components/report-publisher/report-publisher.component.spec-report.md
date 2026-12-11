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

- [Responsibilities](<#responsibilities>)
- [Scope](<#scope>)
- [Architecture](<#architecture>)
- [Contracts](<#contracts>)
- [Implementation](<#implementation>)

</details>

<details>
<summary>Browse specifications</summary>

- [Requirements](<requirements.md>)

</details>

## Responsibilities

Plan the [generated specification](<../../concepts/generated-specification.concept.spec-report.md>), [preserve qualifications](<../../requirements/preserve-the-meaning-of-a-published-requirement.requirement.spec-report.md>) and lead readers back to the source. Place evidence beside its procedure. Compare or write the resulting pages and managed instruction blocks according to the requested operation.

## Scope

### Boundary

The publisher consumes supplied observations. The producer runs the check and the reviewer judges its relevance.

## Architecture

### Part of

[dotspec](<../../dotspec.system.spec-report.md>).

### Component context

```mermaid
flowchart LR
    owner["Report publisher"]
    owner ---|interacts with| n1["Specification model"]
```

### Interactions

Use the [Specification model](<../specification-model/specification-model.component.spec-report.md>) to select subjects, resolve links and compare the context of supplied observations with the selection.

## Contracts

The [verification observations](<../../interfaces/verification-observations.interface.spec-report.md>) supplied by an evidence producer can accompany the publication.

## Implementation

[Planning](<../../../internal/specdoc/plan.go>) determines the pages. [Rendering](<../../../internal/specdoc/render.go>) and [verification entries](<../../../internal/specdoc/verification.go>) present them. [File operations](<../../../internal/specdoc/files.go>) and [inspection](<../../../internal/specdoc/verify.go>) update and check the published edition.

---

[View source](<../../../internal/specdoc/specs/report-publisher.component.spec.md#report-publisher>)
