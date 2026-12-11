---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/filing.requirement.spec.md#file-a-task-without-losing-its-progress"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Requirements](<../personal-task-list.system.spec-report.md#requirements>)

# File a task without losing its progress

## Statement

Each task must have one home list. Filing a task elsewhere must preserve its identity, completion state, deadline, active follow-up and selection for Today.

## Applies to

**Targets:** [My lists](<../concept-uses/my-lists.concept-use.spec-report.md>) and [Task list forms](<../interfaces/task-list-forms.interface.spec-report.md>).

## Criterion

Choose the waiting repair for Today and move it from Inbox to Home. It disappears from Inbox and appears in Home under its original identity. Today still contains it and Waiting still shows the same reply and check-back day.

## Supports

[Fewer forgotten tasks](<../jobs/remember-something-for-later.job.spec-report.md#fewer-forgotten-tasks>).

## Rationale

The owner may have time to jot down an errand before they know where to file it. Tidying the Inbox later should preserve the decision they already made about today.

## Verification

- [File an errand while planning the day](<../../tests/acceptance.py#L412>)

## Related specifications

**Feature**

- [Capture and organize tasks](<../features/capture-and-organize-tasks.feature.spec-report.md>)

**Refined by**

- [Keep a task’s identity and progress when filing](<../components/task-lists/requirements/keep-a-task-s-identity-and-progress-when-filing.requirement.spec-report.md>)

---

[View source](<../../specs/requirements/filing.requirement.spec.md#file-a-task-without-losing-its-progress>)
