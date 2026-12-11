---
type: requirement-spec
verification:
  - name: Create an empty list and rename it across sessions
    source: ../../tests/acceptance.py#verify_lists
---
# Create and rename a list

## Statement

The owner must be able to create an empty named list and rename it without changing its members or their progress. Every list must remain available after its last task leaves.

## Applies to

**Targets:** [My lists](../personal-task-list.system.spec.md#my-lists).

## Criterion

Create Home and restart. Open the empty list, add the repair and choose it for Today. Rename the list to Errands. The saved repair now belongs to Errands and stays in the plan. Move it to Inbox. Errands is still available.

Reject a blank name, an attempt to rename Inbox, a name reserved for Inbox or one already taken by another list. Ignore surrounding spaces and letter case when comparing names. If a second tab renames the list, reject a rename or capture from its old page and keep the new list intact.

Opening a saved link to a name that no longer exists must explain that the list is unavailable and offer Inbox and the current lists. It must not offer to add tasks to the old name.

## Supports

[Fewer forgotten tasks](../jobs/remember-for-later.job.spec.md#fewer-forgotten-tasks).

## Rationale

An empty shopping list is ready for the next trip. Giving it a clearer name should keep the items I already added.
