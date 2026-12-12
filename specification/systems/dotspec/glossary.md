---
generated_by: dotspec
---
[dotspec](<dotspec.system.spec-report.md>)

# Glossary

**Browse by topic**

- **Business requirements** · [Rule](<#rule>), [System](<#system>), [System stakeholder role](<#system-stakeholder-role>)
- **Software requirements** · [Component](<#component>), [Concept](<#concept>), [Feature](<#feature>), [Quality attribute](<#quality-attribute>), [Requirement](<#requirement>), [System](<#system>), [Use case](<#use-case>)
- **User requirements** · [Job](<#job>)

## Component

<!-- dotspec-doc {"type":"glossary-term-spec-report","documents":"../../../docs/reference/model/glossary.md#component"} -->

A named part of a system with a described responsibility and boundary. Neither its declaration nor code location establishes structural parentage.

Software requirements · [Model reference](<../../../docs/reference/model/index.md#component>) · [Term source](<../../../docs/reference/model/glossary.md#component>)

## Concept

<!-- dotspec-doc {"type":"glossary-term-spec-report","documents":"../../../docs/reference/model/glossary.md#concept"} -->

A behavior-bearing concept described by purpose, abstract state, actions and an operational principle.

Software requirements · [Model reference](<../../../docs/reference/model/index.md#concept>)

From [Feature](<#feature-relationships>) · Can group a concept.

## Feature

<!-- dotspec-doc {"type":"glossary-term-spec-report","documents":"../../../docs/reference/model/glossary.md#feature"} -->

A product capability or characteristic that stakeholders recognize and value. A feature groups the specifications that describe its behavior independently of component structure. Grouping does not transfer ownership or duplicate the specifications.

Software requirements · [Model reference](<../../../docs/reference/model/index.md#feature>)

### Feature relationships

- Can group a [requirement](<#requirement>).
- Can group a [use case](<#use-case>).
- Can group a [concept](<#concept>).

### Feature example

[Task search](<../../../examples/todo/specs/features/find.feature.spec.md>) groups the [Find a task I filed earlier](<../../../examples/todo/specs/use-cases/find-task.use-case.spec.md>) use case and the [Find tasks across lists](<../../../examples/todo/specs/requirements/search.requirement.spec.md>) requirement.

## Job

<!-- dotspec-doc {"type":"glossary-term-spec-report","documents":"../../../docs/reference/model/glossary.md#job"} -->

What a performer seeks to accomplish or change in particular circumstances, independent of the chosen solution. Functional maps and job-story phrasing are optional complementary perspectives.

User requirements · [Model reference](<../../../docs/reference/model/index.md#job>)

## Quality attribute

<!-- dotspec-doc {"type":"glossary-term-spec-report","documents":"../../../docs/reference/model/glossary.md#quality-attribute"} -->

A named quality definition with acyclic grouping within its declaring model or effective system.

Software requirements · [Model reference](<../../../docs/reference/model/index.md#qualityattribute>)

## Requirement

<!-- dotspec-doc {"type":"glossary-term-spec-report","documents":"../../../docs/reference/model/glossary.md#requirement"} -->

One required property or behavior, declared in its own requirement specification. Functional and quality requirements share this type. Either can reference a system quality attribute.

Software requirements · [Model reference](<../../../docs/reference/model/index.md#requirement>)

From [Feature](<#feature-relationships>) · Can group a requirement.

## Rule

<!-- dotspec-doc {"type":"glossary-term-spec-report","documents":"../../../docs/reference/model/glossary.md#rule"} -->

A decision about what counts, what is allowed, or what must happen, independent of the software or process that enforces it.

Business requirements · [Model reference](<../../../docs/reference/model/index.md#rule>)

## System

<!-- dotspec-doc {"type":"glossary-term-spec-report","documents":"../../../docs/reference/model/glossary.md#system"} -->

The system described by a system document; subordinate systems retain their own boundaries and quality attributes.

Business requirements, Software requirements · [Model reference](<../../../docs/reference/model/index.md#system>)

## System stakeholder role

<!-- dotspec-doc {"type":"glossary-term-spec-report","documents":"../../../docs/reference/model/glossary.md#system-stakeholder-role"} -->

A named capacity in which people or organizations have an interest in a particular system.

Business requirements · [Model reference](<../../../docs/reference/model/index.md#systemstakeholderrole>)

## Use case

<!-- dotspec-doc {"type":"glossary-term-spec-report","documents":"../../../docs/reference/model/glossary.md#use-case"} -->

An actor goal and its interactions at a stated system boundary, with alternative paths and protections.

Software requirements · [Model reference](<../../../docs/reference/model/index.md#usecase>)

From [Feature](<#feature-relationships>) · Can group a use case.
