# The dotspec handbook

[Adopt dotspec in an existing project](guides/adoption.md), [build your first specification](guides/build-your-first-specification.md) or [explore a worked example](guides/todo-tour.md). Run `dotspec docs` from any directory to browse these topics offline.

## What am I trying to specify?

[Choose a specification type](guides/choose-a-specification-type.md) to decide where to record a new decision. Each type has one page with an explanation, a worked Markdown example, an authoring guide and the file format.

If you already have a specification, [find a requirement](guides/find-a-requirement.md), [assess a change](guides/identify-affected-requirements.md) or [review the evidence](guides/interpret-results.md).

<!-- Generated topic navigation -->

### Getting started

Build a worked specification, change a requirement, and see how the specifications fit together. Run `dotspec docs quickstart`.

- [Build your first specification](guides/build-your-first-specification.md) (How-to)
- [What is dotspec?](explanations/overview.md) (Explanation)
- [Choosing a specification type](guides/choose-a-specification-type.md) (How-to)

### Adopt dotspec in an existing project

Start with one decision, keep its governing source and help the next contributor find it. Run `dotspec docs adoption`.

- [Adopt dotspec in an existing project](guides/adoption.md) (How-to)

### How dotspec works

Follow a decision from a stakeholder need to its governing source, implementation and evidence. Run `dotspec docs foundations`.

- [Product intent](explanations/product-intent.md) (Explanation)
- [What belongs in a specification?](explanations/what-belongs-in-a-specification.md) (Explanation)
- [How specifications fit together](explanations/how-specifications-fit-together.md) (Explanation)
- [Governing sources](explanations/specification-sources.md) (Explanation)
- [Traceability](explanations/traceability.md) (Explanation)
- [Verification and validation](explanations/verification-and-validation.md) (Explanation)
- [Generated specifications](explanations/generated-specifications.md) (Explanation)

### Define requirements

Turn a stakeholder need into features, scenarios, rules and measurable requirements. Run `dotspec docs define`.

- [Understand stakeholder needs](guides/understand-stakeholder-needs.md) (How-to)
- [Define system scope and context](guides/define-system-scope.md) (How-to)
- [Describe a feature](guides/describe-a-feature.md) (How-to)
- [Specify user interactions](guides/specify-user-interactions.md) (How-to)
- [Write effective requirements](guides/write-effective-requirements.md) (How-to)
- [Specify business rules](guides/specify-business-rules.md) (How-to)
- [Specify measurable quality requirements](guides/specify-quality-requirements.md) (How-to)
- [Review a set of requirements](guides/review-a-set-of-requirements.md) (How-to)

### Design and implement

Find the behavior to build, model responsibilities and resolve open decisions. Run `dotspec docs implementation`.

- [Find a requirement](guides/find-a-requirement.md) (How-to)
- [Identify unresolved decisions](guides/identify-unresolved-decisions.md) (How-to)
- [Model domains and strategic roles](guides/model-domains.md) (How-to)
- [Describe architecture and components](guides/describe-architecture.md) (How-to)
- [Specify interfaces and contracts](guides/specify-interfaces.md) (How-to)
- [Design with concepts](guides/design-with-concepts.md) (How-to)
- [Work with coding agents](guides/work-with-coding-agents.md) (How-to)

### Manage change

Trace dependencies and review changes to an existing specification. Run `dotspec docs change`.

- [Identify affected requirements](guides/identify-affected-requirements.md) (How-to)
- [Trace dependencies](guides/trace-dependencies.md) (How-to)
- [Revise a requirement](guides/revise-a-requirement.md) (How-to)
- [Review a proposed change](guides/review-a-proposed-change.md) (How-to)
- [Maintain specifications](guides/maintain-specifications.md) (How-to)

### Verify requirements

Set acceptance criteria, connect procedures and evaluate recorded observations. Run `dotspec docs verification`.

- [Define acceptance criteria](guides/define-acceptance-criteria.md) (How-to)
- [Associate verification procedures](guides/associate-verification-procedures.md) (How-to)
- [Use executable specifications](guides/use-executable-specifications.md) (How-to)
- [Record verification results](guides/record-verification-results.md) (How-to)
- [Interpret verification results](guides/interpret-results.md) (How-to)
- [Review an implementation](guides/review-an-implementation.md) (How-to)

## Context

### Systems

Define the system boundary, goals, responsibilities and operating conditions. Run `dotspec docs system`.

- [Systems](specifications/systems.md) (Specification)
- [What belongs in a specification?](explanations/what-belongs-in-a-specification.md) (Explanation)

### Domains

Define a shared area of business activity and its vocabulary. Run `dotspec docs domain`.

- [Domains](specifications/domains.md) (Specification)

### Jobs to be done

Map a functional job and its success criteria, investigate switching, and connect user needs to product behavior. Run `dotspec docs job`.

- [Jobs to be done](specifications/jobs-to-be-done.md) (Specification)
- [Decide what I can get done today](../../examples/todo/specs/jobs/plan-my-day.job.spec.md) (Example)
- [Remember something for later](../../examples/todo/specs/jobs/remember-for-later.job.spec.md) (Example)
- [Pick up where I left off](../../examples/todo/specs/jobs/pick-up-work.job.spec.md) (Example)

### Rules

State what governs a decision, identify its authority, and test its scope with concrete cases. Run `dotspec docs rule`.

- [Rules](specifications/rules.md) (Specification)

## Functionality

### Features

Name a feature people recognize, explain its value and group the use cases and requirements that deliver it. Run `dotspec docs feature`.

- [Features](specifications/features.md) (Specification)
- [Task search](../../examples/todo/specs/features/find.feature.spec.md) (Example)

### Use cases

Describe how an actor reaches a goal and what must hold at each ending. Run `dotspec docs use-case`.

- [Use cases](specifications/use-cases.md) (Specification)

## Requirements

### Individual requirements

State what must happen, when it applies and how a reviewer can judge the result. Run `dotspec docs requirement`.

- [Requirements](specifications/requirements.md) (Specification)
- [Review a set of requirements](guides/review-a-set-of-requirements.md) (How-to)
- [Generated specification is stale (spec.stale)](guides/repair-a-stale-specification.md) (How-to)
- [What survives a restart?](guides/check-what-survives-a-restart.md) (How-to)

### System quality attributes

Define a quality for one system and connect it to requirements with assessable criteria. Run `dotspec docs quality-attribute`.

- [System quality attributes](specifications/system-quality-attributes.md) (Specification)

### Quality models

Choose a shared vocabulary for the qualities that matter across systems. Run `dotspec docs quality-model`.

- [Quality models](specifications/quality-models.md) (Specification)

## Design

### Concepts

Explain how a concept’s actions serve its purpose and how a system uses that behavior. Run `dotspec docs concept`.

- [Concepts](specifications/concepts.md) (Specification)

### Components

Identify the part responsible for a behavior, its parent and its contracts. Run `dotspec docs component`.

- [Components](specifications/components.md) (Specification)

## More resources

### Specification sources

Identify the sources that define behavior and the procedures that verify it. Run `dotspec docs catalog`.

- [Catalog a specification](guides/catalog-a-specification.md) (How-to)
- [Governing sources](explanations/specification-sources.md) (Explanation)

### Worked examples

Explore Booking desk, To-do and the specification of dotspec itself. Run `dotspec docs examples`.

- [Explore Booking desk](guides/booking-desk-tour.md) (How-to)
- [Explore the To-do app](guides/todo-tour.md) (How-to)
- [Trace a feature](guides/trace-a-feature.md) (How-to)
- [Change a business rule](guides/change-a-business-rule.md) (How-to)
- [What survives a restart?](guides/check-what-survives-a-restart.md) (How-to)
- [How dotspec specifies itself](guides/dotspec-tour.md) (How-to)

### Work with multiple projects

Choose between components, subsystems and independent projects. Run `dotspec docs workspace`.

- [Work with multiple projects](guides/multiple-projects.md) (How-to)

### Using the CLI

Configure projects, inspect sources, generate reports and export snapshots. Run `dotspec docs operations`.

- [Configure a project](guides/project-configuration.md) (How-to)
- [Create and list specifications](guides/create-and-list.md) (How-to)
- [Check specifications](guides/check-specifications.md) (How-to)
- [Generate specification reports](guides/generate-reports.md) (How-to)
- [Find sources and incoming references](guides/discover-sources.md) (How-to)
- [Check specifications in CI](guides/continuous-integration.md) (How-to)
- [Link agent instructions to the report](guides/agent-instructions.md) (How-to)
- [Export a specification snapshot](guides/export-snapshots.md) (How-to)

### Troubleshooting

Locate errors, repair references and refresh stale reports. Run `dotspec docs troubleshooting`.

- [Resolve check errors](guides/resolve-errors.md) (How-to)
- [Repair broken references](guides/repair-links.md) (How-to)
- [Generated specification is stale (spec.stale)](guides/repair-a-stale-specification.md) (How-to)

### Technical reference

Look up file formats, relationships, inspection output and terminology. Run `dotspec docs reference`.

- [Specification layout](../reference/layout.md) (Reference)
- [Relationships](../reference/relationships.md) (Reference)
- [Generate a requirements specification](../reference/generated-specification.md) (Reference)
- [Separate specification projects in one repository](../reference/workspaces.md) (Reference)
- [Checking and discovering specifications](../reference/inspection.md) (Reference)
- [Verification results format](../reference/verification-results.md) (Reference)
- [Specification model](../reference/specification-model.md) (Reference)
- [Glossary](explanations/glossary.md) (Explanation)
