---
type: component-spec
---
# Source inspection

## Description

Finds specifications in scope, checks their structure and records where each direct reference leads.

## Part of

[dotspec](../../../specs/dotspec.system.spec.md).

## Responsibilities

Respect [project boundaries](../../../specs/requirements/specification-project-isolation.requirement.spec.md). Distinguish selected sources from context. Distinguish a [governing source](../../../specs/concepts/governing-source.concept.spec.md) from a check or a citation. Record findings with their locations and report whether the [inspection](../../../specs/concepts/specification-inspection.concept.spec.md) finished.

## Boundary

Inspection can establish whether a supported reference resolves. The product team determines whether the addressed policy still expresses its agreement.

## Implementation

[Project checks](../check.go) and [focused checks](../focused.go) use [workspace discovery](../../specfile/workspace.go), [reference checks](../references.go) and [source inventory](../sources.go).
