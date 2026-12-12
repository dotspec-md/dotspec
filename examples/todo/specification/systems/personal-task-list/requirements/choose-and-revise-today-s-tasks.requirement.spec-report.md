---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/day-plan.requirement.spec.md#choose-and-revise-todays-tasks"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Requirements](<../personal-task-list.system.spec-report.md#requirements>)

# Choose and revise today’s tasks

## Statement

On Today, the day’s plan must contain only the unfinished tasks the owner chose for the current local day. Suggestions and appointments appear separately. The owner can choose any remaining unfinished task directly from Today. Removing a task from Today keeps it in its list and preserves its status and deadline. Completing or deleting it removes it from the plan. Reopening a completed task leaves it available to choose again.

## Applies to

**Targets:** [Task list forms](<../interfaces/task-list-forms.interface.spec-report.md>).

## Criterion

Choose the library books and leave the parcel in Inbox. Only the books appear in the [day plan](<../domains/daily-planning.domain.spec-report.md#day-plan>), even after restarting on the same database.

A plan form left open from the previous day asks the owner to refresh before changing today's selections.

Taking the books off Today keeps them in Errands. If the appointment moves, keeping the original choice or leaving Today empty are equally valid. [Resurface unfinished work for a fresh decision](<resurface-unfinished-work-for-a-fresh-decision.requirement.spec-report.md>) governs a later return.

## Derived from

[The owner chooses the day’s plan](<../rules/the-owner-chooses-the-day-s-plan.rule.spec-report.md>).

## Supports

[Less time deciding what still fits](<../jobs/decide-what-i-can-get-done-today.job.spec-report.md#less-time-deciding-what-still-fits>).

## Rationale

Yesterday’s choice tells the owner what they meant to do then. Today they may have different appointments and less time.

## Verification

- [Choose a task directly from Today](<../../../../tests/acceptance.py#L611>)
- [Choose and revisit a day plan](<../../../../tests/acceptance.py#L335>)

## Related specifications

**Feature**

- [Today’s plan](<../features/today-s-plan.feature.spec-report.md>)

---

[View source](<../../../../specs/requirements/day-plan.requirement.spec.md#choose-and-revise-todays-tasks>)
