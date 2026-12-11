---
generated_by: dotspec
type: concept-spec-report
source: "../../specs/concepts/task-list.concept.spec.md#task-list"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Concepts](<../personal-task-list.system.spec-report.md#concepts>)

# Task list

## Purpose

Give each task one place where its owner expects to find it again.

## Operational principles

I capture “Library books” in Inbox before breakfast. Later I file it in Errands. When I open Errands at the library, I see the same task and can cross it off there. On my next visit I can see which errands I already finished.

## State

Each surviving task has one home list. Inbox is the default home. Named lists group tasks the owner wants to review together.

## Actions

[File](<#file>) · [Review a list](<#review-a-list>) · [Remove a discarded task](<#remove-a-discarded-task>)

### File

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../specs/concepts/task-list.concept.spec.md#file"} -->

Place a task in the chosen list. Filing it in its current home leaves it there. Filing it elsewhere removes it from the former list and preserves the task’s identity.

### Review a list

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../specs/concepts/task-list.concept.spec.md#review-a-list"} -->

Show its members and their progress, including completed work. The owner can stop after any item.

### Remove a discarded task

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../specs/concepts/task-list.concept.spec.md#remove-a-discarded-task"} -->

Release the task’s membership when it is discarded. Completing it keeps its place in the list.

## Evidence

Todoist describes capturing in Inbox and filing tasks in projects on a later pass. This example uses named lists for that second decision. [Todoist Inbox](<https://www.todoist.com/help/todoist/get-started/use-the-inbox-in-todoist-HwHvYErS>).

## Related specifications

**Used as**

- [My lists](<../concept-uses/my-lists.concept-use.spec-report.md>)

---

[View source](<../../specs/concepts/task-list.concept.spec.md#task-list>)
