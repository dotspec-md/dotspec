---
generated_by: dotspec
type: use-case-spec-report
source: "../../../../specs/use-cases/organize-list.use-case.spec.md#organize-a-list"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Use cases](<../personal-task-list.system.spec-report.md#use-cases>)

# Organize a list

## Goal

Give errands I expect to do together a place I can return to.

## Primary actor

[List owner](<../personal-task-list.system.spec-report.md#list-owner>).

## Trigger

I’m planning a trip into town. I want one place for the library and post office stops.

## Main success scenario

<!-- dotspec-doc {"type":"scenario-spec-report","documents":"../../../../specs/use-cases/organize-list.use-case.spec.md#main-success-scenario"} -->

1. I create a list called Errands. I can open it while it is still empty.
   - **Illustrates:** [Create and rename a list](<../requirements/create-and-rename-a-list.requirement.spec-report.md>).
2. I file “Return library books” from Inbox and add “Mail the parcel” directly in Errands. Both appear together.
3. I rename Errands to Town. When I open Town, the same tasks are there with their progress intact.
   - **Illustrates:** [File a task without losing its progress](<../requirements/file-a-task-without-losing-its-progress.requirement.spec-report.md>).

## Extensions

[I already have a list with that name](<#i-already-have-a-list-with-that-name>) · [I start with a task](<#i-start-with-a-task>)

### I already have a list with that name

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/organize-list.use-case.spec.md#i-already-have-a-list-with-that-name"} -->

#### Condition

At step 3 I already have a list named Town.

#### Handling

1. The list asks me for a different name. Both original lists remain available. I can give Errands a different name or keep it.

### I start with a task

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/organize-list.use-case.spec.md#i-start-with-a-task"} -->

#### Condition

At step 1 I’m already looking at the books in Inbox.

#### Handling

1. I move them to a new list called Errands. I can add the parcel there and continue at step 3.

## Success guarantees

I can open the list by its current name and see exactly the tasks I put there.

## Minimal guarantees

If a name is rejected, existing lists and their tasks keep their names and places.

## Goal level

User task.

## System boundary

**Subject system:** [Personal task list](<../personal-task-list.system.spec-report.md>).

## Involves

[My lists](<../concept-uses/my-lists.concept-use.spec-report.md>), [My tasks](<../concept-uses/my-tasks.concept-use.spec-report.md>).

## Supports

[Remember something for later](<../jobs/remember-something-for-later.job.spec-report.md>).

## Sequence

I can create an empty list in advance or name it while filing the first task. I can rename the list at any time.

## Verification

- [Organize a list](<../../../../tests/acceptance.py#L635>)

## Related specifications

**Feature**

- [Inbox and lists](<../features/inbox-and-lists.feature.spec-report.md>)

---

[View source](<../../../../specs/use-cases/organize-list.use-case.spec.md#organize-a-list>)
