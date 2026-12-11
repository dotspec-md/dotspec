---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/upcoming.requirement.spec.md#review-dated-tasks-in-order"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Requirements](<../personal-task-list.system.spec-report.md#requirements>)

# Review dated tasks in order

## Statement

Upcoming must show each unfinished task with a deadline or an outstanding reply once, ordered by its earliest active date. Show both dates when both apply. Past dates come first.

## Applies to

**Targets:** [My deadlines](<../concept-uses/my-deadlines.concept-use.spec-report.md>) and [My follow-ups](<../concept-uses/my-follow-ups.concept-use.spec-report.md>).

## Criterion

Give the repair a Wednesday follow-up and a Friday deadline. Give the books a Thursday deadline. The repair appears once before the books, with both dates identified. Moving its check to Saturday leaves Friday as its earliest date, so it now follows the books.

Keep an overdue waiting task visible here even while Today holds its suggestion until the chosen check-back day. Omit undated open tasks and completed tasks.

## Derived from

[When a task is due](<../rules/when-a-task-is-due.rule.spec-report.md>) and [Check for a reply from the chosen follow-up day onward](<../rules/check-for-a-reply-from-the-chosen-follow-up-day-onward.rule.spec-report.md>).

## Supports

[Fewer missed deadlines](<../jobs/decide-what-i-can-get-done-today.job.spec-report.md#fewer-missed-deadlines>) and [Notice a stalled errand](<../jobs/pick-up-where-i-left-off.job.spec-report.md#notice-a-stalled-errand>).

## Rationale

I need time to chase the plumber before the date I promised my guest. Seeing both dates tells me which decision is approaching.

## Verification

- [Review tasks by date and remove finished work](<../../tests/acceptance.py#L734>)
- [Review both the reply date and the deadline](<../../tests/acceptance.py#L769>)

## Related specifications

**Feature**

- [Stay ahead of deadlines](<../features/stay-ahead-of-deadlines.feature.spec-report.md>)

---

[View source](<../../specs/requirements/upcoming.requirement.spec.md#review-dated-tasks-in-order>)
