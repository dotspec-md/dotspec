---
type: component-spec
---
# Authoring tools

## Description

Provides editable starting points, adopted quality definitions and guidance from the installed version.

## Part of

[dotspec](../../../specs/dotspec.system.spec.md).

## Responsibilities

Create a [draft](../../../specs/requirements/create-draft.requirement.spec.md) in the requested location, protect existing work and direct the author to the relevant passage. Plan a [quality adoption](../../../specs/requirements/adopt-quality.requirement.spec.md) before creating missing declarations.

## Boundary

The author supplies the actual product decision. For example, the [job map](../../../specs/concepts/job-map.concept.spec.md) organizes steps and outcomes the author learned about from a performer. The templates, handbook and worked examples can be used independently of inspection or publication.

## Implementation

The [kind registry](../../speckinds/speckinds.go) selects a writer such as the [feature writer](../../system/feature.go) and the [listing policy](../../speckinds/members.go). The same registration identifies the reader used during inspection and the fields shown in the handbook. [Quality adoption](../../qualitymodel/apply/apply.go) plans the declarations. [Handbook lookup](../guide.go) provides installed guidance.
