---
type: use-case-spec
verification:
  - name: Find a task I filed earlier
    source: ../../tests/acceptance.py#verify_search
---
# Find a task I filed earlier

## Goal

Find the right task when I remember some words but have forgotten where I put it.

## Primary actor

[List owner](../personal-task-list.system.spec.md#list-owner).

## Goal level

User task.

## System boundary

**Subject system:** [Personal task list](../personal-task-list.system.spec.md).

## Involves

[My tasks](../personal-task-list.system.spec.md#my-tasks), [My lists](../personal-task-list.system.spec.md#my-lists).

## Supports

[Remember something for later](../jobs/remember-for-later.job.spec.md).

## Trigger

I’m at the post office and want to know which parcel I still have to mail.

## Main success scenario

1. I search for “parcel”. I see two tasks named “Mail parcel”, one completed in Work and one open in Errands.
   - **Illustrates:** [Find tasks across lists](../requirements/search.requirement.spec.md).
2. I identify the Errands task, mail that parcel and mark only that task complete.
3. I see the results for my original search again. Both tasks are now complete.

## Extensions

### I get no results

#### Condition

At step 1 the words I remember don’t match any title.

#### Handling

1. The list shows that the search found no tasks. I try a shorter part of the title or browse the lists.

### The task has changed

#### Condition

At step 2 another tab has changed the task since I searched.

#### Handling

1. The list rejects the old action and lets me review the current task.
   - **Illustrates:** [Review the current task after a stale action](../requirements/stale-task-state.requirement.spec.md).

## Success guarantees

I know which task I found and can verify the result of any change I made.

## Minimal guarantees

Opening a result leaves the task in its home list. Changing one task leaves every other matching task intact.

## Sequence

I can search before or after filing or completing a task. I can stop once I know its current state.
