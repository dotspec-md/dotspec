---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/deadline.requirement.spec.md#set-or-change-a-task-deadline"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Requirements](<../personal-task-list.system.spec-report.md#requirements>)

# Set or change a task deadline

## Statement

The owner must be able to record, change or clear a deadline on an unfinished task independently of its home, daily selection and any expected reply.

## Applies to

**Targets:** [My deadlines](<../concept-uses/my-deadlines.concept-use.spec-report.md>).

## Criterion

Give the books a Friday deadline. Choosing and then removing them from Today leaves the deadline at Friday. On Saturday the books are overdue. Completing and reopening them preserves the date and restores the overdue cue. Clearing the deadline removes the cue. An invalid date preserves the saved deadline.

## Derived from

[When a task is due](<../rules/when-a-task-is-due.rule.spec-report.md>).

## Supports

[Fewer missed deadlines](<../jobs/decide-what-i-can-get-done-today.job.spec-report.md#fewer-missed-deadlines>).

## Rationale

The library sets the date the books are due. Changing the day I plan to visit leaves the return date in force.

## Verification

- [Set, clear and recover a deadline after reopening](<../../tests/acceptance.py#L734>)
- [Keep a deadline while waiting for a reply](<../../tests/acceptance.py#L769>)

## Related specifications

**Feature**

- [Stay ahead of deadlines](<../features/stay-ahead-of-deadlines.feature.spec-report.md>)

---

[View source](<../../specs/requirements/deadline.requirement.spec.md#set-or-change-a-task-deadline>)
