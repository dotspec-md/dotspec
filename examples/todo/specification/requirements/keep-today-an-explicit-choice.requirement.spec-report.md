---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/day-plan.requirement.spec.md#keep-today-an-explicit-choice"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Requirements](<../personal-task-list.system.spec-report.md#requirements>)

# Keep Today an explicit choice

## Statement

On Today, the day’s plan must contain only the unfinished tasks the owner chose for the current local day. Suggestions and appointments appear separately. Removing a task from Today keeps it in its list and preserves its status. Completing or deleting it removes it from the plan. Reopening a completed task leaves it available to choose again.

## Applies to

**Targets:** [Task list forms](<../interfaces/task-list-forms.interface.spec-report.md>).

## Criterion

Choose the library books and leave the parcel in Inbox. Only the books appear in the [day plan](<../domains/daily-planning.domain.spec-report.md#day-plan>), even after restarting on the same database.

If the owner leaves the books selected on Monday and next opens Today on Thursday, the unfinished books appear as a suggestion. If the owner removed the books from Monday’s plan, that earlier selection alone does not suggest them on Thursday. In both cases the books remain in their list.

Suppose the owner is waiting for a pickup time for the parcel. When its [follow-up day](<../domains/task-lists.domain.spec-report.md#follow-up-day>) arrives, it appears as a suggestion even if the owner previously took it off the plan. Choosing to follow up today leaves the parcel in Waiting.

A plan form left open from the previous day asks the owner to refresh before changing today's selections.

## Derived from

[The owner chooses the day’s plan](<../rules/the-owner-chooses-the-day-s-plan.rule.spec-report.md>).

## Supports

[Less time deciding what still fits](<../jobs/decide-what-i-can-get-done-today.job.spec-report.md#less-time-deciding-what-still-fits>).

## Rationale

Yesterday’s choice tells the owner what they meant to do then. Today they may have different appointments and less time.

## Verification

- [Choose and revisit a day plan](<../../tests/acceptance.py#L295>)
- [Return several days after choosing or removing a task](<../../tests/acceptance.py#L413>)

## Related specifications

**Feature**

- [Today’s plan](<../features/today-s-plan.feature.spec-report.md>)

---

[View source](<../../specs/requirements/day-plan.requirement.spec.md#keep-today-an-explicit-choice>)
