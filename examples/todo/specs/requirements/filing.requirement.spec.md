---
type: requirement-spec
verification:
  - name: File an errand while planning the day
    source: ../../tests/acceptance.py#verify_task_across_views
---
# File a task without losing its progress

## Statement

Each task must have one home list. Filing a task elsewhere must preserve its identity, completion state, active follow-up and selection for Today.

## Criterion

Choose the waiting repair for Today and move it from Inbox to Home. It disappears from Inbox and appears in Home under its original identity. Today still contains it and Waiting still shows the same reply and check-back day.

## Supports

[Less interruption](../jobs/remember-for-later.job.spec.md#less-interruption).

## Applies to

**Targets:** [Task list forms](../personal-task-list.system.spec.md#task-list-forms).

## Rationale

The owner may have time to jot down an errand before they know where to file it. Tidying the Inbox later should preserve the decision they already made about today.
