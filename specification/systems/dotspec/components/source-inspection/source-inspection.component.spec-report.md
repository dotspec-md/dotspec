---
generated_by: dotspec
type: component-spec-report
source: "../../../../../internal/check/specs/source-inspection.component.spec.md#source-inspection"
---
[dotspec](<../../dotspec.system.spec-report.md>) › [Components](<../../dotspec.system.spec-report.md#components>)

# Source inspection

Finds specifications in scope, checks their structure and records where each direct reference leads.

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

Respect [project boundaries](<../../requirements/isolate-specification-projects-in-a-workspace.requirement.spec-report.md>). Distinguish selected sources from context. Distinguish a [governing source](<../../concepts/governing-source.concept.spec-report.md>) from a check or a citation. Record findings with their locations and report whether the [inspection](<../../concepts/specification-inspection.concept.spec-report.md>) finished.

## Domain responsibilities

Identify [the files and passages examined](<../../domains/source-management.domain.spec-report.md>), preserve the version read and locate each problem at its source.

## Scope

### Boundary

Inspection can establish whether a supported reference resolves. The product team determines whether the addressed policy still expresses its agreement.

## Architecture

### Part of

[dotspec](<../../dotspec.system.spec-report.md>).

## Contracts

The [inspection report](<../../../../../internal/check/check.go>) records scope, findings and completion. The [source inventory](<../../../../../internal/check/sources.go>) gives consumers the selected documents, their direct context and the material already read.

## Implementation

[Project checks](<../../../../../internal/check/check.go>) and [focused checks](<../../../../../internal/check/focused.go>) use [workspace discovery](<../../../../../internal/specfile/workspace.go>), [reference checks](<../../../../../internal/check/references.go>) and [source inventory](<../../../../../internal/check/sources.go>).

---

[View source](<../../../../../internal/check/specs/source-inspection.component.spec.md#source-inspection>)
