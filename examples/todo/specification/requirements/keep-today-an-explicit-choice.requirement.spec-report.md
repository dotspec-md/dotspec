---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/day-plan.requirement.spec.md#keep-today-an-explicit-choice"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Requirements](<../personal-task-list.system.spec-report.md#requirements>)

# Keep Today an explicit choice

## Statement

Today must show the unfinished tasks the owner chose for the current local day. Removing a task from Today keeps it in its list and preserves its status. Completing or deleting it removes it from the plan. Reopening a completed task leaves it available to choose again.

## Applies to

**Targets:** [Task list forms](<../interfaces/task-list-forms.interface.spec-report.md>).

## Criterion

Choose the library books and leave the parcel in Inbox. Only the books appear in the [day plan](<../domains/daily-planning.domain.spec-report.md#day-plan>), even after restarting on the same database. On the next local day, the unfinished books appear as a suggestion. A waiting task whose follow-up day has arrived is also suggested. The owner can choose either, both or neither. A plan form left open from the previous day asks the owner to refresh before changing today's selections.

## Rationale

Yesterday’s choice tells the owner what they meant to do then. Today they may have different appointments and less time.

## Verification

- [Choose and revisit a day plan](<../../tests/acceptance.py#L282>)

## Related specifications

**Feature**

- [Plan my day](<../features/plan-my-day.feature.spec-report.md>)

---

[View source](<../../specs/requirements/day-plan.requirement.spec.md#keep-today-an-explicit-choice>)
