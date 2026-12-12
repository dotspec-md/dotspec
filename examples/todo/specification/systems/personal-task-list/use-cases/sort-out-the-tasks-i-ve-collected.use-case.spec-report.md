---
generated_by: dotspec
type: use-case-spec-report
source: "../../../../specs/use-cases/sort-inbox.use-case.spec.md#sort-out-the-tasks-ive-collected"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Use cases](<../personal-task-list.system.spec-report.md#use-cases>)

# Sort out the tasks I’ve collected

## Goal

Make sense of the things I jotted down so I can find the ones worth doing.

## Primary actor

[List owner](<../personal-task-list.system.spec-report.md#list-owner>).

## Trigger

I have a few minutes to review my Inbox. It holds “Parcel”, “Library books”, “Ask Sam” and “Weekend”.

## Main success scenario

<!-- dotspec-doc {"type":"scenario-spec-report","documents":"../../../../specs/use-cases/sort-inbox.use-case.spec.md#main-success-scenario"} -->

1. I open Inbox and pick an item to review.
2. I decide what to do with it. “Parcel” is too vague, so I rename it “Mail the return parcel.” Inbox shows the new title on the same task.
   - **Illustrates:** [Rename](<../concepts/task.concept.spec-report.md#rename>).
3. I choose another item and repeat the review, or stop here. When I come back, I can see which items are still in Inbox.

## Extensions

[The task belongs on another list](<#the-task-belongs-on-another-list>) · [I no longer need the task](<#i-no-longer-need-the-task>) · [I’m still unsure about an item](<#section-im-still-unsure-about-an-item>)

### The task belongs on another list

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/sort-inbox.use-case.spec.md#the-task-belongs-on-another-list"} -->

#### Condition

At step 2 I know where I’ll look for the task next. I want “Library books” on my Errands list.

#### Handling

1. I file the task in Errands. I find it there and it disappears from Inbox. I continue at step 3.
   - **Illustrates:** [File a task without losing its progress](<../requirements/file-a-task-without-losing-its-progress.requirement.spec-report.md>).

### I no longer need the task

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/sort-inbox.use-case.spec.md#i-no-longer-need-the-task"} -->

#### Condition

At step 2 I realize I’ve already spoken to Sam.

#### Handling

1. I discard “Ask Sam”. It disappears from Inbox. I continue at step 3.
   - **Illustrates:** [Discard](<../concepts/task.concept.spec-report.md#discard>).

<a id="section-im-still-unsure-about-an-item"></a>

### I’m still unsure about an item

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/sort-inbox.use-case.spec.md#im-still-unsure-about-an-item"} -->

#### Condition

At step 2 I can’t remember what I meant by “Weekend”.

#### Handling

1. I leave “Weekend” in Inbox for another pass and continue at step 3.

## Success guarantees

The tasks I kept have the names and homes I chose. Anything I left for later is still in Inbox, even if I stopped after a single item. I can finish reviewing without choosing a day for any task.

## Minimal guarantees

If a change fails, the item keeps its last saved name and home. The changes I already made to other items survive.

## Goal level

User task.

## System boundary

**Subject system:** [Personal task list](<../personal-task-list.system.spec-report.md>).

## Involves

[My lists](<../concept-uses/my-lists.concept-use.spec-report.md>), [My tasks](<../concept-uses/my-tasks.concept-use.spec-report.md>).

## Supports

[Remember something for later](<../jobs/remember-something-for-later.job.spec-report.md>).

## Sequence

The review order is illustrative. I can rename a task before or after filing it, skip any item and stop after any saved change.

## Verification

- [Review captured tasks through the Inbox forms](<../../../../tests/acceptance.py#L453>)

## Related specifications

**Feature**

- [Inbox and lists](<../features/inbox-and-lists.feature.spec-report.md>)

---

[View source](<../../../../specs/use-cases/sort-inbox.use-case.spec.md#sort-out-the-tasks-ive-collected>)
