---
generated_by: dotspec
type: rule-spec-report
source: "../../../../specs/rules/deadline.rule.spec.md#when-a-task-is-due"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Rules](<../personal-task-list.system.spec-report.md#rules>)

# When a task is due

## Statement

An unfinished task is due on the local day of its current deadline and overdue whenever that deadline is in the past.

## Applies to

**Targets:** [My deadlines](<../concept-uses/my-deadlines.concept-use.spec-report.md>).

Removing the deadline ends that obligation. Reopening a completed task with a deadline makes the date count again. A [follow-up day](<../domains/task-lists.domain.spec-report.md#follow-up-day>) tells me when to check for a reply. I can change it while keeping the deadline.

## Authority

The list owner records the date agreed for the result and revises it if the agreement changes.

## Rationale

I promised a working sink by Friday. Calling the plumber on Wednesday or choosing the repair for Thursday leaves the Friday promise in place.

## Related specifications

**Basis for**

- [Review dated tasks in order](<../requirements/review-dated-tasks-in-order.requirement.spec-report.md>)
- [Set or change a task deadline](<../requirements/set-or-change-a-task-deadline.requirement.spec-report.md>)

---

[View source](<../../../../specs/rules/deadline.rule.spec.md#when-a-task-is-due>)
