---
type: component-spec
---
# Specification model

## Description

Represents inspected material as a source-backed snapshot and resolves the relationships needed for review.

## Part of

[dotspec](../../../specs/dotspec.system.spec.md).

## Responsibilities

Represent each [subject](../../../specs/concepts/specification-subject.concept.spec.md) and its [declared relationships](../../../specs/concepts/specification-relationship.concept.spec.md). Retain [source locations and unresolved content](../../../specs/requirements/model-source-fidelity.requirement.spec.md). Resolve the [local root and its decomposition](../../../specs/requirements/project-root.requirement.spec.md) from selected systems and explicit parents. Distinguish the declaring owner, the selected system and the parts a requirement applies to. Resolve domain assessments from the perspective of each system. Define the [reading groups](../../../specs/requirements/offline-authoring-guidance.requirement.spec.md) for all independently authored document types, including reusable quality models. Keep this navigation separate from relationships in a snapshot. Validate saved representations and identify the native sources and procedures declared for each subject.

## Domain responsibilities

Identify [which decision governs each part](../../../specs/domains/requirements-specification.domain.spec.md), keeping the original source, the scope of the decision and the reasons for it distinct.

## Boundary

A snapshot describes the selected material. Retain explicit parent relationships and the directory defaults used to associate ordinary specifications with a system. A system’s location supplies no parent relationship. A reviewer still has to decide whether the promises make sense and the evidence is sufficient.

## Interacts with

Accept an existing inventory from [Source inspection](../../../internal/check/specs/source-inspection.component.spec.md) or request one for a snapshot export.

## Contracts

The [specification snapshot](../../../specs/dotspec.system.spec.md#specification-snapshot) is the interchange format for consumers.

## Implementation

[Export](../export.go) maps inspected sources. [Validation](../validation.go) checks saved snapshots. The [specification](../specification.go) indexes [relationships and assessments](../relationships.go), [boundaries and applicability](../boundaries.go), [the local root](../project.go), [system membership](../system_association.go) and [source declarations](../declarations.go) from the same inspection or saved snapshot.
