---
type: requirement-spec
verification:
  - name: Choose and revisit a day plan
    source: ../../tests/acceptance.py#verify_daily_plan
---
# Keep Today an explicit choice

## Statement

Today must show the unfinished tasks the owner chose for the current local day. Removing a task from Today keeps it in its list and preserves its status. Completing or deleting it removes it from the plan. Reopening a completed task leaves it available to choose again.

## Criterion

Choose the library books and leave the parcel in Inbox. Only the books appear in the [day plan](../domains/daily-planning.domain.spec.md#day-plan), even after restarting on the same database. On the next local day, the unfinished books appear as a suggestion. A waiting task whose follow-up day has arrived is also suggested. The owner can choose either, both or neither. A plan form left open from the previous day asks the owner to refresh before changing today's selections.

## Applies to

**Targets:** [Task list forms](../personal-task-list.system.spec.md#task-list-forms).

## Rationale

Yesterday’s choice tells the owner what they meant to do then. Today they may have different appointments and less time.
