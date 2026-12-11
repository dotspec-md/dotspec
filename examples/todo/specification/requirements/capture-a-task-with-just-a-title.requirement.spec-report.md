---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/capture.requirement.spec.md#capture-a-task-with-just-a-title"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Requirements](<../personal-task-list.system.spec-report.md#requirements>)

# Capture a task with just a title

## Statement

A nonblank title must suffice to save one unfinished task from any task view. Capture defaults to Inbox, or to the named list the owner is viewing. The owner can select a different home, enter a new list name, set a deadline or explicitly choose Today in the same save.

## Applies to

**Targets:** [My tasks](<../concept-uses/my-tasks.concept-use.spec-report.md>) and [My lists](<../concept-uses/my-lists.concept-use.spec-report.md>).

## Criterion

Capture “Book the repair” and return to Inbox. It appears once there and in Open under the same identity. Today has no selection and Waiting has no reply to chase. Submitting only spaces creates no task.

Add a second task from Today, name Errands as its home and choose Today. The same task appears in Errands and in the plan. An attempt to save a choice for yesterday from a stale form creates neither a task nor a selection.

## Supports

[Less interruption](<../jobs/remember-something-for-later.job.spec-report.md#less-interruption>).

## Rationale

At breakfast I may only have time to jot down the errand before I forget it.

## Verification

- [Capture from Today with a chosen destination or the default Inbox](<../../tests/acceptance.py#L611>)
- [Capture by title and reject a blank submission](<../../tests/acceptance.py#L412>)

## Related specifications

**Feature**

- [Capture and organize tasks](<../features/capture-and-organize-tasks.feature.spec-report.md>)

**Quality attribute**

- [Usability](<../quality/usability/usability.quality-attribute.spec-report.md>)

---

[View source](<../../specs/requirements/capture.requirement.spec.md#capture-a-task-with-just-a-title>)
