---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/filing.requirement.spec.md#file-a-task-without-losing-its-progress"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Requirements](<../personal-task-list.system.spec-report.md#requirements>)

# File a task without losing its progress

## Statement

Each task must have one home list. Filing a task elsewhere must preserve its identity, completion state, active follow-up and selection for Today.

## Applies to

**Targets:** [Task list forms](<../interfaces/task-list-forms.interface.spec-report.md>).

## Criterion

Choose the waiting repair for Today and move it from Inbox to Home. It disappears from Inbox and appears in Home under its original identity. Today still contains it and Waiting still shows the same reply and check-back day.

## Supports

[Less interruption](<../jobs/remember-something-for-later.job.spec-report.md#less-interruption>).

## Rationale

The owner may have time to jot down an errand before they know where to file it. Tidying the Inbox later should preserve the decision they already made about today.

## Verification

- [File an errand while planning the day](<../../tests/acceptance.py#L372>)

## Related specifications

**Feature**

- [Save and review errands](<../features/save-and-review-errands.feature.spec-report.md>)

---

[View source](<../../specs/requirements/filing.requirement.spec.md#file-a-task-without-losing-its-progress>)
