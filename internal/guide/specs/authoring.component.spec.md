---
type: component-spec
---
# Authoring

## Description

Provides editable starting points, adopted quality definitions and guidance from the installed version.

## Part of

[dotspec](../../../specs/dotspec.system.spec.md).

## Responsibilities

Create a [draft](../../../specs/requirements/create-draft.requirement.spec.md) in the requested location, protect existing work and direct the author to the relevant passage. Plan a [quality adoption](../../../specs/requirements/adopt-quality.requirement.spec.md) before creating missing declarations.

## Domain responsibilities

Offer [starting points for recording a decision](../../../specs/domains/specification-authoring.domain.spec.md), including editable drafts, reusable quality definitions and guidance for the form the author chose.

## Boundary

The author supplies the actual product decision. For example, the [job map](../../../specs/concepts/job-map.concept.spec.md) organizes steps and outcomes the author learned about from a performer. The templates, handbook and worked examples can be used independently of inspection or publication.

## Interacts with

Use link locations from the [Specification model](../../model/specs/specification-model.component.spec.md) to keep citations pointing to the same material when an author copies a quality definition into a system.

## Contracts

The [draft and listing operations](../../speckinds/speckinds.go) pair each form with its reader. A draft returns its new path. [Attribute adoption](../../qualitymodel/apply/apply.go) returns a decision for each requested term and any parents it needs.

## Implementation

The kind registry selects a writer such as the [feature writer](../../system/feature.go) and the [listing policy](../../speckinds/members.go). The same registration identifies the reader used during inspection and the fields shown in the handbook. [Quality adoption](../../qualitymodel/apply/apply.go) plans the declarations. [Handbook lookup](../guide.go) provides installed guidance.
