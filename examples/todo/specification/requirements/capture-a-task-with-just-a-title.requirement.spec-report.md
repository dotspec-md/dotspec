---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/capture.requirement.spec.md#capture-a-task-with-just-a-title"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Requirements](<../personal-task-list.system.spec-report.md#requirements>)

# Capture a task with just a title

## Statement

A nonblank title must suffice to save one unfinished task in Inbox. The owner can decide where to file it and when to do it on another visit.

## Applies to

**Targets:** [My tasks](<../concept-uses/my-tasks.concept-use.spec-report.md>) and [My lists](<../concept-uses/my-lists.concept-use.spec-report.md>).

## Criterion

Capture “Book the repair” and return to Inbox. It appears once there and in Open under the same identity. Today has no selection and Waiting has no reply to chase. Submitting only spaces creates no task.

## Supports

[Less interruption](<../jobs/remember-something-for-later.job.spec-report.md#less-interruption>).

## Rationale

At breakfast I may only have time to jot down the errand before I forget it.

## Verification

- [Capture by title and reject a blank submission](<../../tests/acceptance.py#L372>)

## Related specifications

**Feature**

- [Save and review errands](<../features/save-and-review-errands.feature.spec-report.md>)

**Quality attribute**

- [Usability](<../quality/usability/usability.quality-attribute.spec-report.md>)

---

[View source](<../../specs/requirements/capture.requirement.spec.md#capture-a-task-with-just-a-title>)
