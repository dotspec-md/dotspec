---
generated_by: dotspec
type: component-spec-report
source: "../../../../../internal/guide/specs/authoring.component.spec.md#authoring"
---
[dotspec](<../../dotspec.system.spec-report.md>) › [Components](<../../dotspec.system.spec-report.md#components>)

# Authoring

Provides editable starting points, adopted quality definitions and guidance from the installed version.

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

Create a [draft](<../../requirements/start-an-editable-specification-in-the-chosen-format.requirement.spec-report.md>) in the requested location, protect existing work and direct the author to the relevant passage. Plan a [quality adoption](<../../requirements/reuse-a-quality-definition-in-a-system.requirement.spec-report.md>) before creating missing declarations.

## Domain responsibilities

Offer [starting points for recording a decision](<../../domains/specification-authoring.domain.spec-report.md>), including editable drafts, reusable quality definitions and guidance for the form the author chose.

## Scope

### Boundary

The author supplies the actual product decision. For example, the [job map](<../../concepts/job-map.concept.spec-report.md>) organizes steps and outcomes the author learned about from a performer. The templates, handbook and worked examples can be used independently of inspection or publication.

## Architecture

### Part of

[dotspec](<../../dotspec.system.spec-report.md>).

### Component context

```mermaid
flowchart LR
    owner["Authoring"]
    owner ---|interacts with| n1["Specification model"]
```

### Interactions

Use link locations from the [Specification model](<../specification-model/specification-model.component.spec-report.md>) to keep citations pointing to the same material when an author copies a quality definition into a system.

## Contracts

The [draft and listing operations](<../../../../../internal/speckinds/speckinds.go>) pair each form with its reader. A draft returns its new path. [Attribute adoption](<../../../../../internal/qualitymodel/apply/apply.go>) returns a decision for each requested term and any parents it needs.

## Implementation

The kind registry selects a writer such as the [feature writer](<../../../../../internal/system/feature.go>) and the [listing policy](<../../../../../internal/speckinds/members.go>). The same registration identifies the reader used during inspection and the fields shown in the handbook. [Quality adoption](<../../../../../internal/qualitymodel/apply/apply.go>) plans the declarations. [Handbook lookup](<../../../../../internal/guide/guide.go>) provides installed guidance.

---

[View source](<../../../../../internal/guide/specs/authoring.component.spec.md#authoring>)
