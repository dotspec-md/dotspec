---
generated_by: dotspec
type: use-case-spec-report
source: "../../../../specs/use-cases/document-decision.use-case.spec.md#document-a-product-decision"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Use cases](<../dotspec.system.spec-report.md#use-cases>)

# Document a product decision

## Goal

Give the team one place to maintain an agreed promise and an example that could disprove it.

## Primary actor

[Contributor](<../dotspec.system.spec-report.md#contributor>).

## Trigger

The clerk explains that a decline must leave the original reservation intact.

## Preconditions

The contributor has selected a [specification project](<../concepts/specification-project.concept.spec-report.md>).

## Main success scenario

<!-- dotspec-doc {"type":"scenario-spec-report","documents":"../../../../specs/use-cases/document-decision.use-case.spec.md#main-success-scenario"} -->

1. The contributor [looks for an existing decision](<discover-specification-sources.use-case.spec-report.md>) about a second request for an occupied room.
2. The contributor [starts a requirement](<create-specification.use-case.spec-report.md>) and consults the [authoring handbook](<../requirements/find-authoring-guidance-in-the-installed-cli.requirement.spec-report.md>).
3. The contributor records the prior confirmation, the required decline and the original reservation that must remain. The example checks the list after the decline.
4. The contributor links the promise from the relevant behavior and [prepares the change for review](<prepare-specifications.use-case.spec-report.md>).

## Extensions

[An existing source governs the decision](<#an-existing-source-governs-the-decision>) · [The clerk cannot settle an exception](<#the-clerk-cannot-settle-an-exception>)

### An existing source governs the decision

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/document-decision.use-case.spec.md#an-existing-source-governs-the-decision"} -->

#### Handling

At step 1, the contributor revises that source or [declares its native definition](<../requirements/identify-the-governing-source-of-a-decision.requirement.spec-report.md>). Continue at step 4 without duplicating the rule.

### The clerk cannot settle an exception

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/document-decision.use-case.spec.md#the-clerk-cannot-settle-an-exception"} -->

#### Handling

At step 3, the contributor records the [open question](<../requirements/surface-unresolved-decisions-across-the-project.requirement.spec-report.md>) about simultaneous requests, then shares it alongside the settled case.

## Success guarantees

A reviewer can find the promise, the circumstances in which it applies and a way to recognize a violation.

## Minimal guarantees

Existing sources survive a refused draft. The contributor can leave a disputed response explicitly open.

## System boundary

The contributor’s editing workflow, including local authoring guidance, source inspection and publication.

## Goal level

User task (sea level).

## Sequence

Representative. The clerk may supply the example first. The team can derive the general promise from that case and add the conditions that distinguish it from other requests.

## Supports

[Fewer conflicting interpretations](<../jobs/develop-requirements.job.spec-report.md#fewer-conflicting-interpretations>).

## Authority

The [requirement guide](<../../../../docs/cli-handbook/specifications/requirements.md>) explains how to capture a promise. The linked tasks define file operations.

## Related specifications

**Feature**

- [Authoring handbook](<../features/authoring-handbook.feature.spec-report.md>)
- [Specification templates](<../features/specification-templates.feature.spec-report.md>)

---

[View source](<../../../../specs/use-cases/document-decision.use-case.spec.md#document-a-product-decision>)
