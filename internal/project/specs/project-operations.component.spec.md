---
type: component-spec
---
# Project operations

## Description

Selects the project, coordinates checks and exports, and publishes an edition from the same inputs a project check would compare.

## Part of

[dotspec](../../../specs/dotspec.system.spec.md).

## Responsibilities

Start a project with a named root system and [one-time guidance for future contributors](../../../specs/requirements/agent-instructions.requirement.spec.md). Use the [project boundary](../../../specs/concepts/specification-project.concept.spec.md) to distinguish a file, a subtree and a whole project. Check [system composition](../../../specs/requirements/project-root.requirement.spec.md) during complete project inspections, including source-only projects. Inspect each project in a workspace independently. Keep a previous publication in place if source errors block a new one. A check compares the edition without installing it.

## Domain responsibilities

Select [the project and scope for each operation](../../../specs/domains/project-management.domain.spec.md), and coordinate inspection, assessment and publication for that selection.

## Boundary

The caller chooses an operation and presents its outcome. The project coordinates the steps, including whether a scan covers the published specification. The team decides what to do with the findings.

## Interacts with

Start a project with [Authoring](../../guide/specs/authoring.component.spec.md). Ask [Source inspection](../../check/specs/source-inspection.component.spec.md) for the inventory. Pass it to the [Specification model](../../model/specs/specification-model.component.spec.md) so publication uses the same source revisions. Supply the declared checks and observations to [Verification assessment](../../verification/specs/verification-assessment.component.spec.md). Ask the [Report publisher](../../specdoc/specs/report-publisher.component.spec.md) to plan one edition, then compare or install it.

## Contracts

The [inspection operations](../inspection.go) report findings for the selected scope. A [publication](../publication.go) returns the entry point and changed files on success. A blocked publication returns the findings that prevented installation.

## Implementation

[Project selection](../scope.go) and [initialization](../start.go) establish the boundary. [Attribute adoption](../adoption.go) locates the system and any source model. [Inspection](../inspection.go) selects the appropriate scan or export. [Lists](../list.go) follow the model’s declared architecture. [Publication](../publication.go) shares planning between build and check.
