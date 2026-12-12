---
generated_by: dotspec
type: component-spec-report
source: "../../../internal/project/specs/project-operations.component.spec.md#project-operations"
---
[dotspec](<../../dotspec.system.spec-report.md>) › [Components](<../../dotspec.system.spec-report.md#components>)

# Project operations

Selects the project, coordinates checks and exports, and publishes an edition from the same inputs a project check would compare.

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

Start a project with a named root system and [one-time guidance for future contributors](<../../requirements/direct-coding-agents-to-the-current-specification.requirement.spec-report.md>). Use the [project boundary](<../../concepts/specification-project.concept.spec-report.md>) to distinguish a file, a subtree and a whole project. Check [system composition](<../../requirements/identify-one-local-root-system.requirement.spec-report.md>) during complete project inspections, including source-only projects. Inspect each project in a workspace independently. Keep a previous publication in place if source errors block a new one. A check compares the edition without installing it.

## Domain responsibilities

Select [the project and scope for each operation](<../../domains/project-management.domain.spec-report.md>), and coordinate inspection, assessment and publication for that selection.

## Scope

### Boundary

The caller chooses an operation and presents its outcome. The project coordinates the steps, including whether a scan covers the published specification. The team decides what to do with the findings.

## Architecture

### Part of

[dotspec](<../../dotspec.system.spec-report.md>).

### Component context

```mermaid
flowchart LR
    owner["Project operations"]
    owner ---|interacts with| n1["Authoring"]
    owner ---|interacts with| n2["Source inspection"]
    owner ---|interacts with| n3["Specification model"]
    owner ---|interacts with| n4["Verification assessment"]
    owner ---|interacts with| n5["Report publisher"]
```

### Interactions

Start a project with [Authoring](<../authoring/authoring.component.spec-report.md>). Ask [Source inspection](<../source-inspection/source-inspection.component.spec-report.md>) for the inventory. Pass it to the [Specification model](<../specification-model/specification-model.component.spec-report.md>) so publication uses the same source revisions. Supply the declared checks and observations to [Verification assessment](<../verification-assessment/verification-assessment.component.spec-report.md>). Ask the [Report publisher](<../report-publisher/report-publisher.component.spec-report.md>) to plan one edition, then compare or install it.

## Contracts

The [inspection operations](<../../../internal/project/inspection.go>) report findings for the selected scope. A [publication](<../../../internal/project/publication.go>) returns the entry point and changed files on success. A blocked publication returns the findings that prevented installation.

## Implementation

[Project selection](<../../../internal/project/scope.go>) and [initialization](<../../../internal/project/start.go>) establish the boundary. [Attribute adoption](<../../../internal/project/adoption.go>) locates the system and any source model. [Inspection](<../../../internal/project/inspection.go>) selects the appropriate scan or export. [Lists](<../../../internal/project/list.go>) follow the model’s declared architecture. [Publication](<../../../internal/project/publication.go>) shares planning between build and check.

---

[View source](<../../../internal/project/specs/project-operations.component.spec.md#project-operations>)
