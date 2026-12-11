---
type: component-spec
---
# Specification model

## Description

Represents inspected material as a source-backed snapshot and resolves the relationships needed for review.

## Part of

[dotspec](../../../specs/dotspec.system.spec.md).

## Responsibilities

Represent each [subject](../../../specs/concepts/specification-subject.concept.spec.md) and its [declared relationships](../../../specs/concepts/specification-relationship.concept.spec.md). Retain [source locations and unresolved content](../../../specs/requirements/model-source-fidelity.requirement.spec.md). Validate saved representations and associate observations with the exact subjects and procedures they concern in a [verification assessment](../../../specs/concepts/verification-assessment.concept.spec.md).

## Boundary

A snapshot describes the selected material. A reviewer still has to decide whether the promises make sense and the evidence is sufficient.

## Interacts with

Accept an existing inventory from [Source inspection](../../../internal/check/specs/source-inspection.component.spec.md) or request one for a snapshot export.

## Contracts

The [specification snapshot](../../../specs/dotspec.system.spec.md#specification-snapshot) is the interchange format for consumers.

## Implementation

[Export](../export.go) maps inspected sources. [Validation](../validation.go) checks saved snapshots. [Product composition](../product.go) and [assessment matching](../verification.go) supply the data used for publication.
