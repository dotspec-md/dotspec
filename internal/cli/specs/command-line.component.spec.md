---
type: component-spec
---
# Command line

## Description

Translates requests from people and scripts into operations and presents findings, output and exit status.

## Part of

[dotspec](../../../specs/dotspec.system.spec.md).

## Responsibilities

Parse commands and options, establish the working directory, and present text or structured output. Distinguish findings from an interrupted operation. Expose the installed handbook, diagnostic guidance and command help.

## Domain responsibilities

Translate [arguments and flags into requests](../../../specs/domains/command-line-interaction.domain.spec.md) and return readable output, structured results and the appropriate exit status.

## Boundary

A caller decides whether a result is sufficient to proceed. [Command invocation](../../integration/specs/concepts/cli-interaction.concept.spec.md) describes what a script can observe.

## Interacts with

Delegate the selected workflow to [Project operations](../../project/specs/project-operations.component.spec.md). Present the draft options and handbook offered by [Authoring](../../guide/specs/authoring.component.spec.md).

Validate a saved snapshot with the [Specification model](../../model/specs/specification-model.component.spec.md) without rediscovering a project.

## Contracts

The [commands and results](../../../specs/dotspec.system.spec.md#commands-and-results) specify what a person or script can request and how to interpret the response.

## Implementation

[Command setup](../cli.go) registers operations. [Working directory and workspace output](../workspace.go), [build output](../build.go) and [check output](../check.go) adapt requests and present results.

[Upgrade the installed CLI](../../../specs/requirements/upgrade.requirement.spec.md) without opening a project. The [upgrade package](../../upgrade/upgrade.go) identifies the running installation and handles release selection, verification and replacement.
