---
generated_by: dotspec
type: component-spec-report
source: "../../../internal/cli/specs/command-line-adapter.component.spec.md#command-line-adapter"
---
[dotspec](<../../dotspec.system.spec-report.md>) › [Components](<../../dotspec.system.spec-report.md#components>)

# Command line adapter

Translates requests from people and scripts into operations and presents findings, output and exit status.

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

Parse commands and options, establish the working directory, and present text or structured output. Distinguish findings from an interrupted operation. Expose the installed handbook, diagnostic guidance and command help.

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
    owner ---|interacts with| n1["Project operations"]
    owner ---|interacts with| n2["Authoring tools"]
```

### Interactions

Delegate the selected workflow to [Project operations](<../project-operations/project-operations.component.spec-report.md>). Expose the draft options and handbook offered by [Authoring tools](<../authoring-tools/authoring-tools.component.spec-report.md>).

## Contracts

The [command line](<../../interfaces/command-line.interface.spec-report.md>) defines how people and tools request operations.

## Implementation

[Command setup](<../../../internal/cli/cli.go>) registers operations. [Working directory and workspace output](<../../../internal/cli/workspace.go>), [build output](<../../../internal/cli/build.go>) and [check output](<../../../internal/cli/check.go>) adapt requests and present results.

---

[View source](<../../../internal/cli/specs/command-line-adapter.component.spec.md#command-line-adapter>)
