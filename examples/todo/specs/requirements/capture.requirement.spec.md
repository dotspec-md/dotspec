---
type: requirement-spec
quality_attributes: [usability]
verification:
  - name: Capture by title and reject a blank submission
    source: ../../tests/acceptance.py#verify_task_across_views
---
# Capture a task with just a title

## Statement

A nonblank title must suffice to save one unfinished task in Inbox. The owner can decide where to file it and when to do it on another visit.

## Criterion

Capture “Book the repair” and return to Inbox. It appears once there and in Open under the same identity. Today has no selection and Waiting has no reply to chase. Submitting only spaces creates no task.

## Applies to

**Targets:** [My tasks](../personal-task-list.system.spec.md#my-tasks) and [My lists](../personal-task-list.system.spec.md#my-lists).

## Supports

[Less interruption](../jobs/remember-for-later.job.spec.md#less-interruption).

## Rationale

At breakfast I may only have time to jot down the errand before I forget it.
