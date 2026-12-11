---
type: component-spec
---
# Report publisher

## Description

Builds linked Markdown reports and checks the published pages against the expected edition.

## Part of

[dotspec](../../../specs/dotspec.system.spec.md).

## Responsibilities

Plan the [generated specification](../../../specs/concepts/generated-specification.concept.spec.md), [preserve qualifications](../../../specs/requirements/preserve-meaning.requirement.spec.md) and lead readers back to the source. Place evidence beside its procedure. Compare or write the resulting pages and managed instruction blocks according to the requested operation.

## Boundary

The publisher consumes supplied observations. The producer runs the check and the reviewer judges its relevance.

## Interacts with

Use the [Specification model](../../../internal/model/specs/specification-model.component.spec.md) to select subjects, resolve links and compare the context of supplied observations with the selection.

## Contracts

The [verification observations](../../../specs/dotspec.system.spec.md#verification-observations) supplied by an evidence producer can accompany the publication.

## Implementation

[Planning](../plan.go) determines the pages. [Rendering](../render.go) and [verification entries](../verification.go) present them. [File operations](../files.go) and [inspection](../verify.go) update and check the published edition.
