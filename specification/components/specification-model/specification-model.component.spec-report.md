---
generated_by: dotspec
type: component-spec-report
source: "../../../internal/model/specs/specification-model.component.spec.md#specification-model"
---
[dotspec](<../../dotspec.system.spec-report.md>) › [Components](<../../dotspec.system.spec-report.md#components>)

# Specification model

Represents inspected material as a source-backed snapshot and resolves the relationships needed for review.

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

Represent each [subject](<../../concepts/specification-subject.concept.spec-report.md>) and its [declared relationships](<../../concepts/specification-relationship.concept.spec-report.md>). Retain [source locations and unresolved content](<../../requirements/model-source-fidelity.requirement.spec-report.md>). Validate saved representations and associate observations with the exact subjects and procedures they concern in a [verification assessment](<../../concepts/verification-assessment.concept.spec-report.md>).

## Scope

### Boundary

A snapshot describes the selected material. A reviewer still has to decide whether the promises make sense and the evidence is sufficient.

## Architecture

### Part of

[dotspec](<../../dotspec.system.spec-report.md>).

### Component context

```mermaid
flowchart LR
    owner["Specification model"]
    owner ---|interacts with| n1["Source inspection"]
```

### Interactions

Accept an existing inventory from [Source inspection](<../source-inspection/source-inspection.component.spec-report.md>) or request one for a snapshot export.

## Contracts

The [specification snapshot](<../../interfaces/specification-snapshot.interface.spec-report.md>) is the interchange format for consumers.

## Implementation

[Export](<../../../internal/model/export.go>) maps inspected sources. [Validation](<../../../internal/model/validation.go>) checks saved snapshots. [Product composition](<../../../internal/model/product.go>) and [assessment matching](<../../../internal/model/verification.go>) supply the data used for publication.

---

[View source](<../../../internal/model/specs/specification-model.component.spec.md#specification-model>)
