---
type: use-case-spec
verification:
  - name: Capture a task by title in Inbox
    source: ../../tests/acceptance.py#verify_inbox_review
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

[My tasks](../personal-task-list.system.spec.md#my-tasks), [My lists](../personal-task-list.system.spec.md#my-lists).

## Supports

[Remember something for later](../jobs/remember-for-later.job.spec.md).

## Main success scenario

1. At breakfast I add “Mail the parcel” with just its title.
2. I find the new task in Inbox. It is open and I can decide later when to do it.
   - **Illustrates:** [Capture a task with just a title](../requirements/capture.requirement.spec.md).

## Success guarantees

I can return to breakfast. The parcel is saved in Inbox, ready to [sort out later](sort-inbox.use-case.spec.md), with no day chosen.

## Extensions

### I submit an empty title

#### Condition

At step 1 the title contains only spaces.

#### Handling

1. The list asks for a task name and leaves my tasks as they were. I can enter the title and try again.
   - **Illustrates:** [Capture a task with just a title](../requirements/capture.requirement.spec.md).
