---
type: use-case-spec
verification:
  - name: Organize a list
    source: ../../tests/acceptance.py#verify_lists
---
# Organize a list

## Goal

Give errands I expect to do together a place I can return to.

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

I’m planning a trip into town. I want one place for the library and post office stops.

## Main success scenario

1. I create a list called Errands. I can open it while it is still empty.
   - **Illustrates:** [Create and rename a list](../requirements/lists.requirement.spec.md).
2. I file “Return library books” from Inbox and add “Mail the parcel” directly in Errands. Both appear together.
3. I rename Errands to Town. When I open Town, the same tasks are there with their progress intact.
   - **Illustrates:** [File a task without losing its progress](../requirements/filing.requirement.spec.md).

## Extensions

### I already have a list with that name

#### Condition

At step 3 I already have a list named Town.

#### Handling

1. The list asks me for a different name. Both original lists remain available. I can give Errands a different name or keep it.

### I start with a task

#### Condition

At step 1 I’m already looking at the books in Inbox.

#### Handling

1. I move them to a new list called Errands. I can add the parcel there and continue at step 3.

## Success guarantees

I can open the list by its current name and see exactly the tasks I put there.

## Minimal guarantees

If a name is rejected, existing lists and their tasks keep their names and places.

## Sequence

I can create an empty list in advance or name it while filing the first task. I can rename the list at any time.
