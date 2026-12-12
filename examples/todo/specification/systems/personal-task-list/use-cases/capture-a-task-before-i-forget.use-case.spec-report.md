---
generated_by: dotspec
type: use-case-spec-report
source: "../../../../specs/use-cases/capture-task.use-case.spec.md#capture-a-task-before-i-forget"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Use cases](<../personal-task-list.system.spec-report.md#use-cases>)

# Capture a task before I forget

## Goal

Put an errand down so I can get back to what I was doing.

## Primary actor

[List owner](<../personal-task-list.system.spec-report.md#list-owner>).

## Trigger

I remember the parcel while I’m making breakfast and want to put it down before I forget.

## Main success scenario

<!-- dotspec-doc {"type":"scenario-spec-report","documents":"../../../../specs/use-cases/capture-task.use-case.spec.md#main-success-scenario"} -->

1. At breakfast I add “Mail the parcel” with just its title.
2. I find the new task in Inbox. It is open and I can decide later when to do it.
   - **Illustrates:** [Capture a task with just a title](<../requirements/capture-a-task-with-just-a-title.requirement.spec-report.md>).

## Extensions

[I already know where the task belongs](<#i-already-know-where-the-task-belongs>) · [I submit an empty title](<#i-submit-an-empty-title>)

### I already know where the task belongs

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/capture-task.use-case.spec.md#i-already-know-where-the-task-belongs"} -->

#### Condition

At step 1 I’m looking at Errands. I want to return the books today.

#### Handling

1. I add “Return library books” in Errands and choose Today. I find the same task in Errands and in today’s plan.
   - **Illustrates:** [Capture a task with just a title](<../requirements/capture-a-task-with-just-a-title.requirement.spec-report.md>).

### I submit an empty title

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/capture-task.use-case.spec.md#i-submit-an-empty-title"} -->

#### Condition

At step 1 the title contains only spaces.

#### Handling

1. The list asks for a task name and leaves my tasks as they were. I can enter the title and try again.
   - **Illustrates:** [Capture a task with just a title](<../requirements/capture-a-task-with-just-a-title.requirement.spec-report.md>).

## Success guarantees

The task is saved once in the home I chose. With just the title, the parcel is in Inbox ready to [sort out later](<sort-out-the-tasks-i-ve-collected.use-case.spec-report.md>). It joins today’s plan only if I choose it.

## Minimal guarantees

A rejected submission leaves existing tasks intact. If I miss the confirmation, I can check the destination list for the task before deciding whether to add it again.

## Goal level

User task.

## System boundary

**Subject system:** [Personal task list](<../personal-task-list.system.spec-report.md>).

## Involves

[My tasks](<../concept-uses/my-tasks.concept-use.spec-report.md>), [My lists](<../concept-uses/my-lists.concept-use.spec-report.md>) and [My day plan](<../concept-uses/my-day-plan.concept-use.spec-report.md>).

## Supports

[Remember something for later](<../jobs/remember-something-for-later.job.spec-report.md>).

## Sequence

I can capture a task before I know where it belongs or when to do it. I can rely on the new task once the list [acknowledges the save](<../components/task-application/requirements/acknowledge-after-commit.requirement.spec-report.md>).

## Verification

- [Capture into Inbox or a named list from Today](<../../../../tests/acceptance.py#L611>)

## Related specifications

**Feature**

- [Quick capture](<../features/quick-capture.feature.spec-report.md>)

---

[View source](<../../../../specs/use-cases/capture-task.use-case.spec.md#capture-a-task-before-i-forget>)
