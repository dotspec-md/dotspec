---
type: requirement-spec
verification:
  - name: Review tasks by date and remove finished work
    source: ../../tests/acceptance.py#verify_deadlines
  - name: Review both the reply date and the deadline
    source: ../../tests/acceptance.py#verify_waiting
---
# Review dated tasks in order

## Statement

Upcoming must show each unfinished task with a deadline or an outstanding reply once, ordered by its earliest active date. Show both dates when both apply. Past dates come first.

## Applies to

**Targets:** [My deadlines](../personal-task-list.system.spec.md#my-deadlines) and [My follow-ups](../personal-task-list.system.spec.md#my-follow-ups).

## Criterion

Give the repair a Wednesday follow-up and a Friday deadline. Give the books a Thursday deadline. The repair appears once before the books, with both dates identified. Moving its check to Saturday leaves Friday as its earliest date, so it now follows the books.

Keep an overdue waiting task visible here even while Today holds its suggestion until the chosen check-back day. Omit undated open tasks and completed tasks.

## Derived from

[When a task is due](../rules/deadline.rule.spec.md) and [Check for a reply from the chosen follow-up day onward](../rules/follow-up.rule.spec.md).

## Supports

[Fewer missed deadlines](../jobs/plan-my-day.job.spec.md#fewer-missed-deadlines) and [Notice a stalled errand](../jobs/pick-up-work.job.spec.md#notice-a-stalled-errand).

## Rationale

I need time to chase the plumber before the date I promised my guest. Seeing both dates tells me which decision is approaching.
