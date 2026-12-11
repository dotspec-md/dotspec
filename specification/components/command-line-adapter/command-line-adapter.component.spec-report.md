---
generated_by: dotspec
type: component-spec-report
source: "../../../internal/cli/specs/command-line-adapter.component.spec.md#command-line-adapter"
---
[dotspec](<../../dotspec.system.spec-report.md>) › [Components](<../../dotspec.system.spec-report.md#components>)

# Command line adapter

Turns a person’s or a script’s request into an operation in the selected project and reports the outcome.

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

Identify the [project](<../../concepts/specification-project.concept.spec-report.md>) and select the working scope. Distinguish a finding from an interrupted operation through output and exit status. For a build, stop before publication if inspection or mapping fails. For a check, compare the expected edition without writing it.

## Scope

### Boundary

A caller decides whether a result is sufficient to proceed. [Command invocation](<../../concepts/cli-interaction.concept.spec-report.md>) describes what a script can observe.

## Architecture

### Part of

[dotspec](<../../dotspec.system.spec-report.md>).

### Component context

```mermaid
flowchart LR
    owner["Command line adapter"]
    owner ---|interacts with| n1["Authoring tools"]
    owner ---|interacts with| n2["Source inspection"]
    owner ---|interacts with| n3["Specification model"]
    owner ---|interacts with| n4["Report publisher"]
```

### Interactions

Dispatch drafting and handbook requests to [Authoring tools](<../authoring-tools/authoring-tools.component.spec-report.md>) and request inventories from [Source inspection](<../source-inspection/source-inspection.component.spec-report.md>). For a whole-project build, pass the inspected material to the [Specification model](<../specification-model/specification-model.component.spec-report.md>) and the resulting snapshot to the [Report publisher](<../report-publisher/report-publisher.component.spec-report.md>).

## Contracts

The [command line](<../../interfaces/command-line.interface.spec-report.md>) defines how people and tools request operations.

## Implementation

[Command setup](<../../../internal/cli/cli.go>) registers operations. [Project selection](<../../../internal/cli/workspace.go>), [build planning](<../../../internal/cli/build.go>) and [check output](<../../../internal/cli/check.go>) coordinate their execution.

---

[View source](<../../../internal/cli/specs/command-line-adapter.component.spec.md#command-line-adapter>)
