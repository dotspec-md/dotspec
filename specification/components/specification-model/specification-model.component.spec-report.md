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

Represent each [subject](<../../concepts/specification-subject.concept.spec-report.md>) and its [declared relationships](<../../concepts/specification-relationship.concept.spec-report.md>). Retain [source locations and unresolved content](<../../requirements/model-source-fidelity.requirement.spec-report.md>). Resolve the [local root and its decomposition](<../../requirements/identify-one-local-root-system.requirement.spec-report.md>) from selected systems and explicit parents. Distinguish the declaring owner, the selected system and the parts a requirement applies to. Resolve domain assessments from the perspective of each system. Define the [reading groups](<../../requirements/find-authoring-guidance-in-the-installed-cli.requirement.spec-report.md>) for all independently authored document types, including reusable quality models. Keep this navigation separate from relationships in a snapshot. Validate saved representations and identify the native sources and procedures declared for each subject.

## Domain responsibilities

Identify [which decision governs each part](<../../domains/requirements-specification.domain.spec-report.md>), keeping the original source, the scope of the decision and the reasons for it distinct.

## Scope

### Boundary

A snapshot describes the selected material. Retain explicit parent relationships and the directory defaults used to associate ordinary specifications with a system. A system’s location supplies no parent relationship. A reviewer still has to decide whether the promises make sense and the evidence is sufficient.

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

[Export](<../../../internal/model/export.go>) maps inspected sources. [Validation](<../../../internal/model/validation.go>) checks saved snapshots. The [specification](<../../../internal/model/specification.go>) indexes [relationships and assessments](<../../../internal/model/relationships.go>), [boundaries and applicability](<../../../internal/model/boundaries.go>), [the local root](<../../../internal/model/project.go>), [system membership](<../../../internal/model/system_association.go>) and [source declarations](<../../../internal/model/declarations.go>) from the same inspection or saved snapshot.

---

[View source](<../../../internal/model/specs/specification-model.component.spec.md#specification-model>)
