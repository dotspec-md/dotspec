---
type: use-case-spec
id: document-decision
---

# Document a product decision

## Goal

Give the team one place to maintain an agreed promise and an example that could disprove it.

## System boundary

The contributor’s editing workflow, including local authoring guidance, source inspection and publication.

## Primary actor

[Contributor](../dotspec.system.spec.md#contributor).

## Goal level

User task (sea level).

## Trigger

The clerk explains that a decline must leave the original reservation intact.

## Preconditions

The contributor has selected a [specification project](../concepts/specification-project.concept.spec.md).

## Minimal guarantees

Existing sources survive a refused draft. The contributor can leave a disputed response explicitly open.

## Success guarantees

A reviewer can find the promise, the circumstances in which it applies and a way to recognize a violation.

## Main success scenario

1. The contributor [looks for an existing decision](discover-specification-sources.use-case.spec.md) about a second request for an occupied room.
2. The contributor [starts a requirement](create-specification.use-case.spec.md) and consults the [authoring handbook](../requirements/offline-authoring-guidance.requirement.spec.md).
3. The contributor records the prior confirmation, the required decline and the original reservation that must remain. The example checks the list after the decline.
4. The contributor links the promise from the relevant behavior and [prepares the change for review](prepare-specifications.use-case.spec.md).

## Extensions

### An existing source governs the decision

#### Handling

At step 1, the contributor revises that source or [declares its native definition](../requirements/specification-catalog.requirement.spec.md). Continue at step 4 without duplicating the rule.

### The clerk cannot settle an exception

#### Handling

At step 3, the contributor records the [open question](../requirements/open-questions.requirement.spec.md) about simultaneous requests, then shares it alongside the settled case.

## Sequence

Representative. The clerk may supply the example first. The team can derive the general promise from that case and add the conditions that distinguish it from other requests.

## Supports

[Fewer conflicting interpretations](../jobs/develop-requirements.job.spec.md#fewer-conflicting-interpretations).

## Authority

The [requirement guide](../../docs/cli-handbook/specifications/requirements.md) explains how to capture a promise. The linked tasks define file operations.
