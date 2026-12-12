---
type: component-spec
---
# Report publisher

## Description

Builds linked Markdown reports and checks the published pages against the expected edition.

## Part of

[dotspec](../../../specs/dotspec.system.spec.md).

## Responsibilities

Use the model’s resolved hierarchy to place each report once and link to it through each applicable collection. Plan the [generated specification](../../../specs/concepts/generated-specification.concept.spec.md), [preserve qualifications](../../../specs/requirements/preserve-meaning.requirement.spec.md) and lead readers back to the source. Place evidence beside its procedure. Compare or write the resulting pages according to the requested operation.

## Domain responsibilities

Give each reader [a route from a question to the original decision](../../../specs/domains/specification-communication.domain.spec.md), including the conditions, exceptions and evidence needed to interpret it.

## Boundary

The publisher displays the assessment for each procedure. The producer runs the check and the reviewer judges its relevance.

## Interacts with

Use the [Specification model](../../model/specs/specification-model.component.spec.md) to select subjects and resolve links. Present the results of [Verification assessment](../../verification/specs/verification-assessment.component.spec.md) beside their procedures.

## Contracts

The [publication plan](../plan.go) identifies the entry point, the pages to deliver and the links and passages that must survive rendering. Both comparison and installation use that plan.

## Implementation

[Source checks](../contracts.go) derive the content and links each page must retain. [Rendering](../render.go) and [verification entries](../verification.go) present them. [File operations](../files.go) and [inspection](../verify.go) update and check the published edition.
