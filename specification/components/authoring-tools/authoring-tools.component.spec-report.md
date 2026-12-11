---
generated_by: dotspec
type: component-spec-report
source: "../../../internal/guide/specs/authoring-tools.component.spec.md#authoring-tools"
---
[dotspec](<../../dotspec.system.spec-report.md>) › [Components](<../../dotspec.system.spec-report.md#components>)

# Authoring tools

Provides editable starting points, adopted quality definitions and guidance from the installed version.

<details>
<summary>On this page</summary>

- [Responsibilities](<#responsibilities>)
- [Scope](<#scope>)
- [Architecture](<#architecture>)
- [Implementation](<#implementation>)

</details>

<details>
<summary>Browse specifications</summary>

- [Requirements](<requirements.md>)

</details>

## Responsibilities

Create a [draft](<../../requirements/start-an-editable-specification-in-the-chosen-format.requirement.spec-report.md>) in the requested location, protect existing work and direct the author to the relevant passage. Plan a [quality adoption](<../../requirements/reuse-a-quality-definition-in-a-system.requirement.spec-report.md>) before creating missing declarations.

## Scope

### Boundary

The author supplies the actual product decision. For example, the [job map](<../../concepts/job-map.concept.spec-report.md>) organizes steps and outcomes the author learned about from a performer. The templates, handbook and worked examples can be used independently of inspection or publication.

## Architecture

### Part of

[dotspec](<../../dotspec.system.spec-report.md>).

## Implementation

The [kind registry](<../../../internal/speckinds/speckinds.go>) selects a writer such as the [feature writer](<../../../internal/system/feature.go>) and the [listing policy](<../../../internal/speckinds/members.go>). The same registration identifies the reader used during inspection and the fields shown in the handbook. [Quality adoption](<../../../internal/qualitymodel/apply/apply.go>) plans the declarations. [Handbook lookup](<../../../internal/guide/guide.go>) provides installed guidance.

---

[View source](<../../../internal/guide/specs/authoring-tools.component.spec.md#authoring-tools>)
