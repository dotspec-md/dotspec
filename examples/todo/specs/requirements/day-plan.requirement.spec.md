---
type: requirement-spec
verification:
  - name: Choose a task directly from Today
    source: ../../tests/acceptance.py#verify_capture
  - name: Choose and revisit a day plan
    source: ../../tests/acceptance.py#verify_daily_plan
---
# Choose and revise today’s tasks

## Statement

On Today, the day’s plan must contain only the unfinished tasks the owner chose for the current local day. Suggestions and appointments appear separately. The owner can choose any remaining unfinished task directly from Today. Removing a task from Today keeps it in its list and preserves its status and deadline. Completing or deleting it removes it from the plan. Reopening a completed task leaves it available to choose again.

## Criterion

Choose the library books and leave the parcel in Inbox. Only the books appear in the [day plan](../domains/daily-planning.domain.spec.md#day-plan), even after restarting on the same database.

A plan form left open from the previous day asks the owner to refresh before changing today's selections.

Taking the books off Today keeps them in Errands. If the appointment moves, keeping the original choice or leaving Today empty are equally valid. [Resurface unfinished work for a fresh decision](resurface.requirement.spec.md) governs a later return.

## Derived from

[The owner chooses the day’s plan](../rules/day-plan.rule.spec.md).

## Supports

[Less time deciding what still fits](../jobs/plan-my-day.job.spec.md#less-time-deciding-what-still-fits).

## Applies to

**Targets:** [Task list forms](../personal-task-list.system.spec.md#task-list-forms).

## Rationale

Yesterday’s choice tells the owner what they meant to do then. Today they may have different appointments and less time.
