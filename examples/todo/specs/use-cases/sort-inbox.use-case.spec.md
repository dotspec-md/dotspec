---
type: use-case-spec
verification:
  - name: Review captured tasks through the Inbox forms
    source: ../../tests/acceptance.py#verify_inbox_review
---
# Sort out the tasks I’ve collected

## Goal

Make sense of the things I jotted down so I can find the ones worth doing.

## Primary actor

[List owner](../personal-task-list.system.spec.md#list-owner).

## Goal level

User task.

## System boundary

**Subject system:** [Personal task list](../personal-task-list.system.spec.md).

## Involves

[My lists](../personal-task-list.system.spec.md#my-lists), [My tasks](../personal-task-list.system.spec.md#my-tasks).

## Supports

[Remember something for later](../jobs/remember-for-later.job.spec.md).

## Trigger

I have a few minutes to review my Inbox. It holds “Parcel”, “Library books”, “Ask Sam” and “Weekend”.

## Main success scenario

1. I open Inbox and pick an item to review.
2. I decide what to do with it. “Parcel” is too vague, so I rename it “Mail the return parcel.” Inbox shows the new title on the same task.
   - **Illustrates:** [Rename](../concepts/task.concept.spec.md#rename).
3. I choose another item and repeat the review, or stop here. When I come back, I can see which items are still in Inbox.

## Extensions

### The task belongs on another list

#### Condition

At step 2 I know where I’ll look for the task next. I want “Library books” on my Errands list.

#### Handling

1. I file the task in Errands. I find it there and it disappears from Inbox. I continue at step 3.
   - **Illustrates:** [File a task without losing its progress](../requirements/filing.requirement.spec.md).

### I no longer need the task

#### Condition

At step 2 I realize I’ve already spoken to Sam.

#### Handling

1. I discard “Ask Sam”. It disappears from Inbox. I continue at step 3.
   - **Illustrates:** [Discard](../concepts/task.concept.spec.md#discard).

### I’m still unsure about an item

#### Condition

At step 2 I can’t remember what I meant by “Weekend”.

#### Handling

1. I leave “Weekend” in Inbox for another pass and continue at step 3.

## Success guarantees

The tasks I kept have the names and homes I chose. Anything I left for later is still in Inbox, even if I stopped after a single item. I can finish reviewing without choosing a day for any task.

## Minimal guarantees

If a change fails, the item keeps its last saved name and home. The changes I already made to other items survive.

## Sequence

The review order is illustrative. I can rename a task before or after filing it, skip any item and stop after any saved change.
