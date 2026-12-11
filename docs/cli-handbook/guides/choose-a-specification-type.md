# Choosing a specification type

Start with the decision you need someone else to understand. You can record a single requirement before you know how to describe the entire product.

Use the four groups to find a type. The group follows from the type you choose. You can start in any group.

## Context

Who needs the system, what are they trying to do and what conditions shape their work?

| If you are deciding… | Write a… | To-do example |
| --- | --- | --- |
| What the product covers and why | [System](../specifications/systems.md) | Personal task list |
| What area of work and vocabulary the team shares | [Domain](../specifications/domains.md) | Daily planning |
| What someone wants to accomplish, with or without the product | [Job](../specifications/jobs-to-be-done.md) | Pick up where I left off |
| Which policy governs a decision | [Rule](../specifications/rules.md) | When a task is due |

## Functionality

What can someone do with the system?

| If you are deciding… | Write a… | To-do example |
| --- | --- | --- |
| Which part of the product a user would recognize | [Feature](../specifications/features.md) | Task search |
| How an actor reaches a goal, including what can go wrong | [Use case](../specifications/use-cases.md) | Find a task I filed earlier |

## Requirements

What results must the system deliver and how well must it work?

| If you are deciding… | Write a… | To-do example |
| --- | --- | --- |
| What must hold under stated conditions | [Requirement](../specifications/requirements.md) | Preserve tasks across restart |
| Which quality matters in this system | [System quality attribute](../specifications/system-quality-attributes.md) | Durability |
| Which quality terms to share across products | [Quality model](../specifications/quality-models.md) | Personal data quality |

## Design

How does the solution work and where does each responsibility belong?

| If you are deciding… | Write a… | To-do example |
| --- | --- | --- |
| How state and actions work together for a purpose | [Concept](../specifications/concepts.md) | Day plan |
| Which part takes responsibility for the work | [Component](../specifications/components.md) | Daily planner |

## When two types seem to fit

“Find a task” could name a goal, a feature or an interaction. Write the sentence that follows the title. If it explains why someone needs to recover earlier work, start with the job. If it describes searching across lists, start with the feature. If it specifies how the person recovers from an empty result, start with the use case. If the decision is that completed tasks must appear in a search, write a requirement.

For an existing contract or suite, [catalog its definition](catalog-a-specification.md) so the team can keep editing the original file.
