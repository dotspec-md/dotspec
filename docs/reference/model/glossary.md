# Dotspec model glossary

Generated from the [metamodel](../../../model/metamodel.yaml).

## Component

A named part of a system with a described responsibility and boundary. Neither its declaration nor code location establishes structural parentage.

[Model reference](index.md#component)

### Topics

- Software requirements

## Concept

A behavior-bearing concept described by purpose, abstract state, actions and an operational principle.

[Model reference](index.md#concept)

### Topics

- Software requirements

## Feature

A product capability or characteristic that stakeholders recognize and value. A feature groups the specifications that describe its behavior independently of component structure. Grouping does not transfer ownership or duplicate the specifications.

[Model reference](index.md#feature)

### Topics

- Software requirements

### Relationships

- Can group a [requirement](#requirement).
- Can group a [use case](#use-case).
- Can group a [concept](#concept).

### Example

[Task search](../../../examples/todo/specs/features/find.feature.spec.md) groups the [Find a task I filed earlier](../../../examples/todo/specs/use-cases/find-task.use-case.spec.md) use case and the [Find tasks across lists](../../../examples/todo/specs/requirements/search.requirement.spec.md) requirement.

## Job

What a performer seeks to accomplish or change in particular circumstances, independent of the chosen solution. Functional maps and job-story phrasing are optional complementary perspectives.

[Model reference](index.md#job)

### Topics

- User requirements

## Quality attribute

A named quality definition with acyclic grouping within its declaring model or effective system.

[Model reference](index.md#qualityattribute)

### Topics

- Software requirements

## Requirement

One required property or behavior, declared in its own requirement specification. Functional and quality requirements share this type. Either can reference a system quality attribute.

[Model reference](index.md#requirement)

### Topics

- Software requirements

## Rule

A decision about what counts, what is allowed, or what must happen, independent of the software or process that enforces it.

[Model reference](index.md#rule)

### Topics

- Business requirements

## System

The system described by a system document; subordinate systems retain their own boundaries and quality attributes.

[Model reference](index.md#system)

### Topics

- Business requirements
- Software requirements

## System stakeholder role

A named capacity in which people or organizations have an interest in a particular system.

[Model reference](index.md#systemstakeholderrole)

### Topics

- Business requirements

## Use case

An actor goal and its interactions at a stated system boundary, with alternative paths and protections.

[Model reference](index.md#usecase)

### Topics

- Software requirements
