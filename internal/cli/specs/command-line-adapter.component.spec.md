---
type: component-spec
---
# Command line adapter

## Description

Translates requests from people and scripts into operations and presents findings, output and exit status.

## Part of

[dotspec](../../../specs/dotspec.system.spec.md).

## Responsibilities

Parse commands and options, establish the working directory, and present text or structured output. Distinguish findings from an interrupted operation. Expose the installed handbook, diagnostic guidance and command help.

## Boundary

A caller decides whether a result is sufficient to proceed. [Command invocation](../../integration/specs/concepts/cli-interaction.concept.spec.md) describes what a script can observe.

## Interacts with

Delegate the selected workflow to [Project operations](../../project/specs/project-operations.component.spec.md). Expose the draft options and handbook offered by [Authoring tools](../../guide/specs/authoring-tools.component.spec.md).

## Contracts

The [command line](../../../specs/dotspec.system.spec.md#command-line) defines how people and tools request operations.

## Implementation

[Command setup](../cli.go) registers operations. [Working directory and workspace output](../workspace.go), [build output](../build.go) and [check output](../check.go) adapt requests and present results.
