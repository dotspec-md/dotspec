---
generated_by: dotspec
type: component-spec-report
source: "../../../../../internal/cli/specs/command-line.component.spec.md#command-line"
---
[dotspec](<../../dotspec.system.spec-report.md>) › [Components](<../../dotspec.system.spec-report.md#components>)

# Command line

Translates requests from people and scripts into operations and presents findings, output and exit status.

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

Parse commands and options, establish the working directory, and present text or structured output. Distinguish findings from an interrupted operation. Expose the installed handbook, diagnostic guidance and command help.

## Domain responsibilities

Translate [arguments and flags into requests](<../../domains/command-line-interaction.domain.spec-report.md>) and return readable output, structured results and the appropriate exit status.

## Scope

### Boundary

A caller decides whether a result is sufficient to proceed. [Command invocation](<../../concepts/cli-interaction.concept.spec-report.md>) describes what a script can observe.

## Architecture

### Part of

[dotspec](<../../dotspec.system.spec-report.md>).

### Component context

```mermaid
flowchart LR
    owner["Command line"]
    owner ---|interacts with| n1["Project operations"]
    owner ---|interacts with| n2["Authoring"]
    owner ---|interacts with| n3["Specification model"]
```

### Interactions

Delegate the selected workflow to [Project operations](<../project-operations/project-operations.component.spec-report.md>). Present the draft options and handbook offered by [Authoring](<../authoring/authoring.component.spec-report.md>).

Validate a saved snapshot with the [Specification model](<../specification-model/specification-model.component.spec-report.md>) without rediscovering a project.

## Contracts

The [commands and results](<../../interfaces/commands-and-results.interface.spec-report.md>) specify what a person or script can request and how to interpret the response.

## Implementation

[Command setup](<../../../../../internal/cli/cli.go>) registers operations. [Working directory and workspace output](<../../../../../internal/cli/workspace.go>), [build output](<../../../../../internal/cli/build.go>) and [check output](<../../../../../internal/cli/check.go>) adapt requests and present results.

[Upgrade the installed CLI](<../../requirements/upgrade-the-installed-cli.requirement.spec-report.md>) without opening a project. The [upgrade package](<../../../../../internal/upgrade/upgrade.go>) identifies the running installation and handles release selection, verification and replacement.

---

[View source](<../../../../../internal/cli/specs/command-line.component.spec.md#command-line>)
