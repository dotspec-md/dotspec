---
generated_by: dotspec
type: use-case-spec-report
source: "../../specs/use-cases/capture-task.use-case.spec.md#capture-a-task-before-i-forget"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Use cases](<../personal-task-list.system.spec-report.md#use-cases>)

# Capture a task before I forget

## Goal

Put an errand down so I can get back to what I was doing.

## Primary actor

[List owner](<../personal-task-list.system.spec-report.md#list-owner>).

## Main success scenario

<!-- dotspec-doc {"type":"scenario-spec-report","documents":"../../specs/use-cases/capture-task.use-case.spec.md#main-success-scenario"} -->

1. At breakfast I add “Mail the parcel” with just its title.
2. I find the new task in Inbox. It is open and I can decide later when to do it.
   - **Illustrates:** [Capture a task with just a title](<../requirements/capture-a-task-with-just-a-title.requirement.spec-report.md>).

## Extensions

### I submit an empty title

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../specs/use-cases/capture-task.use-case.spec.md#i-submit-an-empty-title"} -->

#### Condition

At step 1 the title contains only spaces.

#### Handling

1. The list asks for a task name and leaves my tasks as they were. I can enter the title and try again.
   - **Illustrates:** [Capture a task with just a title](<../requirements/capture-a-task-with-just-a-title.requirement.spec-report.md>).

## Success guarantees

I can return to breakfast. The parcel is saved in Inbox, ready to [sort out later](<sort-out-the-tasks-i-ve-collected.use-case.spec-report.md>), with no day chosen.

## Goal level

User task.

## System boundary

**Subject system:** [Personal task list](<../personal-task-list.system.spec-report.md>).

## Involves

[My tasks](<../concept-uses/my-tasks.concept-use.spec-report.md>), [My lists](<../concept-uses/my-lists.concept-use.spec-report.md>).

## Supports

[Remember something for later](<../jobs/remember-something-for-later.job.spec-report.md>).

## Verification

- [Capture a task by title in Inbox](<../../tests/acceptance.py#L413>)

## Related specifications

**Feature**

- [Save and review errands](<../features/save-and-review-errands.feature.spec-report.md>)

---

[View source](<../../specs/use-cases/capture-task.use-case.spec.md#capture-a-task-before-i-forget>)
