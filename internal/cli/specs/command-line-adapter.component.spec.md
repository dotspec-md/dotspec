---
type: component-spec
---
# Command line adapter

## Description

Turns a person’s or a script’s request into an operation in the selected project and reports the outcome.

## Part of

[dotspec](../../../specs/dotspec.system.spec.md).

## Responsibilities

Identify the [project](../../../specs/concepts/specification-project.concept.spec.md) and select the working scope. Distinguish a finding from an interrupted operation through output and exit status. For a build, stop before publication if inspection or mapping fails. For a check, compare the expected edition without writing it.

## Boundary

A caller decides whether a result is sufficient to proceed. [Command invocation](../../integration/specs/concepts/cli-interaction.concept.spec.md) describes what a script can observe.

## Interacts with

Dispatch drafting and handbook requests to [Authoring tools](../../guide/specs/authoring-tools.component.spec.md) and request inventories from [Source inspection](../../check/specs/source-inspection.component.spec.md). For a whole-project build, pass the inspected material to the [Specification model](../../model/specs/specification-model.component.spec.md) and the resulting snapshot to the [Report publisher](../../specdoc/specs/report-publisher.component.spec.md).

## Contracts

The [command line](../../../specs/dotspec.system.spec.md#command-line) defines how people and tools request operations.

## Implementation

[Command setup](../cli.go) registers operations. [Project selection](../workspace.go), [build planning](../build.go) and [check output](../check.go) coordinate their execution.
