---
type: requirement-spec
verification:
  - name: Choose and revisit a day plan
    source: ../../tests/acceptance.py#verify_daily_plan
  - name: Return several days after choosing or removing a task
    source: ../../tests/acceptance.py#verify_plan_after_absence
---
# Keep Today an explicit choice

## Statement

On Today, the day’s plan must contain only the unfinished tasks the owner chose for the current local day. Suggestions and appointments appear separately. Removing a task from Today keeps it in its list and preserves its status. Completing or deleting it removes it from the plan. Reopening a completed task leaves it available to choose again.

## Criterion

Choose the library books and leave the parcel in Inbox. Only the books appear in the [day plan](../domains/daily-planning.domain.spec.md#day-plan), even after restarting on the same database.

If the owner leaves the books selected on Monday and next opens Today on Thursday, the unfinished books appear as a suggestion. If the owner removed the books from Monday’s plan, that earlier selection alone does not suggest them on Thursday. In both cases the books remain in their list.

Suppose the owner is waiting for a pickup time for the parcel. When its [follow-up day](../domains/task-lists.domain.spec.md#follow-up-day) arrives, it appears as a suggestion even if the owner previously took it off the plan. Choosing to follow up today leaves the parcel in Waiting.

A plan form left open from the previous day asks the owner to refresh before changing today's selections.

## Derived from

[The owner chooses the day’s plan](../rules/day-plan.rule.spec.md).

## Supports

[Less time deciding what still fits](../jobs/plan-my-day.job.spec.md#less-time-deciding-what-still-fits).

## Applies to

**Targets:** [Task list forms](../personal-task-list.system.spec.md#task-list-forms).

## Rationale

Yesterday’s choice tells the owner what they meant to do then. Today they may have different appointments and less time.
