---
type: system-spec
glossary_sources:
  - ../docs/reference/model/glossary.md
---

# dotspec

## Description

dotspec is a requirements framework and command-line tool for teams that keep their product specification alongside their code. Its generated specification brings together decisions recorded in Markdown, contracts, models and executable examples.

## Purpose

Help teams agree on what their software must do and why, preserve those decisions as the software changes, and judge whether it serves the people who rely on it.

## Overview

A hotel has confirmed Room 12 for a guest. Someone else requests the same room for the same night. “Prevent double bookings” sounds clear. Would it be acceptable to cancel the first reservation and give the room to the second guest?

In the [booking desk example](../docs/cli-handbook/guides/build-your-first-specification.md), the desk must decline the second request **and keep the original reservation**. The hotel can add an offer to check another room for the second guest while keeping its promise to the first.

The decisions a team would keep if it rebuilt the software form the product’s **intent layer**. A team can start with one requirement, the reason for it and a case that would show a violation. As the specification grows, each independently maintained subject has a Markdown entry point. Several features can rely on the same promise. Its [governing source](concepts/governing-source.concept.spec.md) can be the Markdown itself, a contract, a model or an executable example.

People and coding agents can follow the [generated specification](features/specification-reports.feature.spec.md) back to the source of each decision. A reviewer can compare the promise with the procedure for checking it and any results recorded for the revision under review. If the test stops when the second guest sees a decline, the reviewer knows to ask for one more check. Is the first guest still booked?

### Inspiration

[Joel Spolsky](https://www.joelonsoftware.com/2000/10/02/painless-functional-specifications-part-1-why-bother/) makes the case for describing behavior while it is still cheap to question. [Hillel Wayne](https://buttondown.com/hillelwayne/archive/a-sufficiently-comprehensive-spec-is-not/) offers a test for sufficient detail. Could an implementation satisfy the wording and still disappoint the people it serves? [Chad Fowler’s work on regenerative software](https://chadfowler.com/regenerative-software/) asks which decisions should survive the replacement of an implementation.

## Goals

### Catch misunderstandings before building

People who depend on the product and people building it can compare what they expect in the same situation and settle differences while the design is easy to change.

### Make the agreed behavior easy to find

Someone new to a change can find the decision that governs it, understand why it matters and tell which choices the team has left open.

### Preserve commitments through change

A team revising a feature or replacing a component can identify which promises must still hold and make any change to those promises explicit.

### Know what the evidence establishes

A team can tell which expectations were checked, on which revision and under what conditions. It can identify what still needs a test or a conversation with the people affected.

## Stakeholders

### Product stakeholder

Someone who relies on the product needs to recognize their situation in the proposed behavior and explain what would go wrong. A hotel clerk can explain what a guest understands a confirmation to mean.

### Contributor

The person writing or revising a specification needs to bring the right people into a decision, record what they agreed and flag what remains uncertain. When a check finds a problem, the contributor needs to know where to correct it.

### Implementer

The person building a change needs to know which behavior is required and where they can exercise judgment. They need to be able to give a colleague or a coding agent the same account of the work.

### Reviewer

The person assessing a proposed change needs to know whose interests are at stake, which sources were considered and what the available evidence supports. They may need to ask for a clearer decision, a different implementation or another check.

### Tool integrator

Someone connecting dotspec to a review tool or build pipeline needs a faithful account of the selected material, its sources, the findings and any gaps. A pipeline must be able to tell whether inspection finished before publishing a result.

## Scope

dotspec covers the authoring framework, the Markdown declarations teams maintain alongside their code, and the CLI that catalogs their governing sources, checks the declarations and references, and builds the navigable specification. Teams keep native specifications in their own formats and use their own tools to assess them. dotspec records the procedures and observations they supply.

## Out of scope

The team decides what to promise and whether to release a change. External tools run tests and evaluate models. A link to a contract establishes where to look. Reading it and deciding whether the implementation conforms require separate work.

## Domain strategy

### [Requirements specification](domains/requirements-specification.domain.spec.md)

**Strategic role:** Core

A team replacing its booking software needs to know that the first reservation must survive a second request. Keeping that promise connected to the right conditions and sources is how dotspec helps [preserve commitments through change](#preserve-commitments-through-change).

### [Requirements verification](domains/requirements-verification.domain.spec.md)

**Strategic role:** Core

A successful check of the second guest’s reply leaves the first guest’s reservation in doubt. Showing the difference helps reviewers [know what the evidence establishes](#know-what-the-evidence-establishes).

### [Specification communication](domains/specification-communication.domain.spec.md)

**Strategic role:** Core

A clerk reading about a refused booking and an engineer changing room allocation need to find the same rule. Dotspec can [make the agreed behavior easy to find](#make-the-agreed-behavior-easy-to-find) without asking either reader to understand the source tree.

### [Specification authoring](domains/specification-authoring.domain.spec.md)

**Strategic role:** Core

A prompt to describe the state after the second request can expose a missing guarantee while it is still cheap to change. Guidance and examples help teams [catch misunderstandings before building](#catch-misunderstandings-before-building).

### [Source management](domains/source-management.domain.spec.md)

**Strategic role:** Supporting

A trustworthy report depends on knowing which files were inspected and which were consulted for context. Dotspec needs its own rules for direct references, incomplete drafts and missing targets.

### [Project management](domains/project-management.domain.spec.md)

**Strategic role:** Supporting

A team must be able to check one change quickly and publish a complete edition without including a neighboring project. Dotspec coordinates those operations around each project’s declared boundary.

### [Command-line interaction](domains/command-line-interaction.domain.spec.md)

**Strategic role:** Generic

People and build tools already rely on familiar conventions for arguments, help, standard streams and exit status. Established command libraries provide those conventions.

## Environment

Contributors edit Markdown in ordinary text editors. Git repositories provide
version history and discovery rules. The CLI communicates through process
arguments, standard streams, and exit statuses.

People read generated Markdown in their repository or editor. A build pipeline can consume a [specification snapshot](features/model-export.feature.spec.md). Evidence producers supply the results of tests and manual reviews for a selected revision.

## Provided interfaces

### Commands and results

People and scripts select a project and operation, then read the output, diagnostics and exit status. A caller can distinguish findings from an interrupted inspection.

#### Contracts

The [command reference](../docs/reference/cli.md) defines the operations. [Output and automation](../docs/reference/inspection.md#output-and-automation) defines what consumers can rely on.

### Specification snapshot

Tools can read a structured account of the selected sources, their relationships and any gaps in the inspection.

#### Contracts

The [specification model](../docs/reference/specification-model.md) describes the representation and the [snapshot schema](../model/generated/schema.json) defines its shape.

## Required interfaces

### Verification observations

An evidence producer can supply a selection and the outcomes of individual procedures for a build. Each observation identifies the subject and the conditions of the run.

#### Contracts

The [results format](../docs/reference/generated-specification.md#record-verification-results) specifies the project-relative addresses and the fields used for comparison.
