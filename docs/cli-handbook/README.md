# The dotspec handbook

New to dotspec? [Build your first specification](guides/build-your-first-specification.md) or read the [dotspec overview](explanations/overview.md).

## What am I trying to specify?

Choose the subject you want to write about. Each specification page explains the decisions it owns, walks you through writing a draft, and ends with its format reference. Choose a separate guide for tasks such as reviewing a set of requirements.

For the distinction between a specification, one of its parts, and supporting material, read [What belongs in a specification?](explanations/what-belongs-in-a-specification.md).

Run `dotspec docs` from any directory to browse the topics offline.

<!-- Generated topic navigation -->

### Getting started

Build a worked specification, change a requirement, and see how the specifications fit together. Run `dotspec docs quickstart`.

- [Build your first specification](guides/build-your-first-specification.md) (How-to)
- [dotspec overview](explanations/overview.md) (Explanation)
- [Write a booking requirement from scratch](guides/write-a-booking-requirement.md) (How-to)

### Systems

Establish which promises the system makes and which conditions it relies on. Run `dotspec docs system`.

- [Systems](specifications/systems.md) (Specification)
- [What belongs in a specification?](explanations/what-belongs-in-a-specification.md) (Explanation)

### Domains

Define a shared area of business activity and its vocabulary. Run `dotspec docs domain`.

- [Domains](specifications/domains.md) (Specification)

### Components

Identify the part responsible for a behavior, its parent and its contracts. Run `dotspec docs component`.

- [Components](specifications/components.md) (Specification)

### Jobs to be done

Map a functional job and its success criteria, investigate switching, and connect user needs to product behavior. Run `dotspec docs job`.

- [Jobs to be done](specifications/jobs-to-be-done.md) (Specification)
- [Decide what I can get done today](../../examples/todo/specs/jobs/plan-my-day.job.spec.md) (Example)
- [Remember something for later](../../examples/todo/specs/jobs/remember-for-later.job.spec.md) (Example)
- [Pick up where I left off](../../examples/todo/specs/jobs/pick-up-work.job.spec.md) (Example)

### Features

Name a capability stakeholders recognize, explain its value and group the behaviors that deliver it. Run `dotspec docs feature`.

- [Features](specifications/features.md) (Specification)
- [Task search](../../examples/todo/specs/features/find.feature.spec.md) (Example)

### Rules

State what governs a decision, identify its authority, and test its scope with concrete cases. Run `dotspec docs rule`.

- [Rules](specifications/rules.md) (Specification)

### Use cases

Describe the paths an actor can take toward a goal and what the system promises at each ending. Run `dotspec docs use-case`.

- [Use cases](specifications/use-cases.md) (Specification)

### Concepts

Explain how a concept’s actions serve its purpose and how a system uses that behavior. Run `dotspec docs concept`.

- [Concepts](specifications/concepts.md) (Specification)

### Requirements

Write a promise a reader can assess and review whether related requirements can serve a stakeholder goal together. Run `dotspec docs requirement`.

- [Requirements](specifications/requirements.md) (Specification)
- [Review a set of requirements](guides/review-a-set-of-requirements.md) (How-to)
- [Generated specification is stale (spec.stale)](guides/repair-a-stale-specification.md) (How-to)
- [What survives a restart?](guides/check-what-survives-a-restart.md) (How-to)

### Quality models

Choose a shared vocabulary for the qualities that matter across systems. Run `dotspec docs quality-model`.

- [Quality models](specifications/quality-models.md) (Specification)

### System quality attributes

Define a quality for one system and connect it to requirements with assessable criteria. Run `dotspec docs quality-attribute`.

- [System quality attributes](specifications/system-quality-attributes.md) (Specification)

### Specification sources

Name the source that governs a set of decisions and associate verification procedures with the promise they assess. Run `dotspec docs catalog`.

- [Catalog a specification](guides/catalog-a-specification.md) (How-to)
- [Where does a product decision live?](explanations/specification-sources.md) (Explanation)
