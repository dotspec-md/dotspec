---
type: requirement-spec
quality_attributes: [usability]
verification:
  - name: Capture from Today with a chosen destination or the default Inbox
    source: ../../tests/acceptance.py#verify_capture
  - name: Capture by title and reject a blank submission
    source: ../../tests/acceptance.py#verify_task_across_views
---
# Capture a task with just a title

## Statement

A nonblank title must suffice to save one unfinished task from any task view. Capture defaults to Inbox, or to the named list the owner is viewing. The owner can select a different home, enter a new list name, set a deadline or explicitly choose Today in the same save.

## Criterion

Capture “Book the repair” and return to Inbox. It appears once there and in Open under the same identity. Today has no selection and Waiting has no reply to chase. Submitting only spaces creates no task.

Add a second task from Today, name Errands as its home and choose Today. The same task appears in Errands and in the plan. An attempt to save a choice for yesterday from a stale form creates neither a task nor a selection.

## Applies to

**Targets:** [My tasks](../personal-task-list.system.spec.md#my-tasks) and [My lists](../personal-task-list.system.spec.md#my-lists).

## Supports

[Less interruption](../jobs/remember-for-later.job.spec.md#less-interruption).

## Rationale

At breakfast I may only have time to jot down the errand before I forget it.
