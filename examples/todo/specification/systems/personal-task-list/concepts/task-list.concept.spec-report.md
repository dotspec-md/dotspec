---
generated_by: dotspec
type: concept-spec-report
source: "../../../../specs/concepts/task-list.concept.spec.md#task-list"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Concepts](<../personal-task-list.system.spec-report.md#concepts>)

# Task list

## Purpose

Give each task one place where its owner expects to find it again.

## Operational principles

I capture “Library books” in Inbox before breakfast. Later I file it in Errands. When I open Errands at the library, I see the same task and can cross it off there. On my next visit I can see which errands I already finished.

## State

Each surviving task has one home list. A new task defaults to the list the owner is viewing, or Inbox when capturing elsewhere. Named lists group tasks the owner wants to review together. A list can be empty.

## Actions

[Create a list](<#create-a-list>) · [Rename a list](<#rename-a-list>) · [File](<#file>) · [Review a list](<#review-a-list>) · [Remove a discarded task](<#remove-a-discarded-task>)

### Create a list

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/task-list.concept.spec.md#create-a-list"} -->

Give a new list a name. Inbox already exists. Names must contain text after trimming and be unique regardless of letter case.

### Rename a list

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/task-list.concept.spec.md#rename-a-list"} -->

Change the name of a named list while keeping its members. Inbox keeps its name. An invalid or conflicting name leaves the list and all its members intact.

### File

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/task-list.concept.spec.md#file"} -->

Place a task in the chosen list. Filing it in its current home leaves it there. Giving a new name when capturing or moving a task creates that list. Filing it elsewhere removes it from the former list and preserves the task’s identity.

### Review a list

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/task-list.concept.spec.md#review-a-list"} -->

Show its members and their progress, including completed work. The owner can stop after any item.

### Remove a discarded task

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/task-list.concept.spec.md#remove-a-discarded-task"} -->

Release the task’s membership when it is discarded. Completing it keeps its place in the list.

## Evidence

Todoist describes capturing in Inbox and filing tasks in projects on a later pass. This example uses named lists for that second decision. [Todoist Inbox](<https://www.todoist.com/help/todoist/get-started/use-the-inbox-in-todoist-HwHvYErS>).

## Related specifications

**Used as**

- [My lists](<../concept-uses/my-lists.concept-use.spec-report.md>)

---

[View source](<../../../../specs/concepts/task-list.concept.spec.md#task-list>)
