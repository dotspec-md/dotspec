---
type: requirement-spec
verification:
  - name: Set, clear and recover a deadline after reopening
    source: ../../tests/acceptance.py#verify_deadlines
  - name: Keep a deadline while waiting for a reply
    source: ../../tests/acceptance.py#verify_waiting
---
# Set or change a task deadline

## Statement

The owner must be able to record, change or clear a deadline on an unfinished task independently of its home, daily selection and any expected reply.

## Applies to

**Targets:** [My deadlines](../personal-task-list.system.spec.md#my-deadlines).

## Criterion

Give the books a Friday deadline. Choosing and then removing them from Today leaves the deadline at Friday. On Saturday the books are overdue. Completing and reopening them preserves the date and restores the overdue cue. Clearing the deadline removes the cue. An invalid date preserves the saved deadline.

## Derived from

[When a task is due](../rules/deadline.rule.spec.md).

## Supports

[Fewer missed deadlines](../jobs/plan-my-day.job.spec.md#fewer-missed-deadlines).

## Rationale

The library sets the date the books are due. Changing the day I plan to visit leaves the return date in force.
