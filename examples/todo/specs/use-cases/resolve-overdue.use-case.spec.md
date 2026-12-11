---
type: use-case-spec
verification:
  - name: Decide what to do about an overdue task
    source: ../../tests/acceptance.py#verify_deadlines
---
# Decide what to do about an overdue task

## Goal

Deal with a missed deadline without losing sight of what I still owe.

## Primary actor

[List owner](../personal-task-list.system.spec.md#list-owner).

## Goal level

User task.

## System boundary

**Subject system:** [Personal task list](../personal-task-list.system.spec.md).

## Involves

[My deadlines](../personal-task-list.system.spec.md#my-deadlines), [My tasks](../personal-task-list.system.spec.md#my-tasks), [My day plan](../personal-task-list.system.spec.md#my-day-plan).

## Supports

[Decide what I can get done today](../jobs/plan-my-day.job.spec.md).

## Trigger

I return on Saturday. The books were due Friday and I still have them.

## Main success scenario

1. I see the overdue books in Upcoming. Today suggests them because the deadline has passed.
   - **Illustrates:** [When a task is due](../rules/deadline.rule.spec.md).
2. I choose them for Today. They stay overdue until I return them.
3. I return the books and mark the task complete. It leaves Today and Upcoming and remains in Errands.
   - **Illustrates:** [Choose and revise today’s tasks](../requirements/day-plan.requirement.spec.md).

## Extensions

### I get an extension

#### Condition

At step 2 the library renews the books.

#### Handling

1. I change the deadline to next Friday. Upcoming shows the revised date and the overdue cue clears.
   - **Illustrates:** [Set or change a task deadline](../requirements/deadline.requirement.spec.md).

### I have to leave it for now

#### Condition

At step 2 the library is closed.

#### Handling

1. I leave the task open. It remains overdue in Upcoming and available to choose on another day.

## Success guarantees

The list reflects whether the result is outstanding, due later or finished.

## Minimal guarantees

A rejected change preserves my last saved deadline and progress.

## Sequence

I can complete or revise an overdue task directly. Choosing it for Today is optional.
