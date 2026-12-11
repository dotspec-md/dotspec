---
type: use-case-spec
verification:
  - name: Capture into Inbox or a named list from Today
    source: ../../tests/acceptance.py#verify_capture
---
# Capture a task before I forget

## Goal

Put an errand down so I can get back to what I was doing.

## Primary actor

[List owner](../personal-task-list.system.spec.md#list-owner).

## Goal level

User task.

## System boundary

**Subject system:** [Personal task list](../personal-task-list.system.spec.md).

## Involves

[My tasks](../personal-task-list.system.spec.md#my-tasks), [My lists](../personal-task-list.system.spec.md#my-lists) and [My day plan](../personal-task-list.system.spec.md#my-day-plan).

## Supports

[Remember something for later](../jobs/remember-for-later.job.spec.md).

## Trigger

I remember the parcel while I’m making breakfast and want to put it down before I forget.

## Main success scenario

1. At breakfast I add “Mail the parcel” with just its title.
2. I find the new task in Inbox. It is open and I can decide later when to do it.
   - **Illustrates:** [Capture a task with just a title](../requirements/capture.requirement.spec.md).

## Success guarantees

The task is saved once in the home I chose. With just the title, the parcel is in Inbox ready to [sort out later](sort-inbox.use-case.spec.md). It joins today’s plan only if I choose it.

## Extensions

### I already know where the task belongs

#### Condition

At step 1 I’m looking at Errands. I want to return the books today.

#### Handling

1. I add “Return library books” in Errands and choose Today. I find the same task in Errands and in today’s plan.
   - **Illustrates:** [Capture a task with just a title](../requirements/capture.requirement.spec.md).

### I submit an empty title

#### Condition

At step 1 the title contains only spaces.

#### Handling

1. The list asks for a task name and leaves my tasks as they were. I can enter the title and try again.
   - **Illustrates:** [Capture a task with just a title](../requirements/capture.requirement.spec.md).

## Minimal guarantees

A rejected submission leaves existing tasks intact. If I miss the confirmation, I can check the destination list for the task before deciding whether to add it again.

## Sequence

I can capture a task before I know where it belongs or when to do it. I can rely on the new task once the list [acknowledges the save](../../app/internal/application/specs/requirements/acknowledge-after-commit.requirement.spec.md).
