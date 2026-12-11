---
type: requirement-spec
id: resume-a-partly-finished-list
verification:
  - name: Review errands after a break and distinguish a failed read
    source: ../../tests/acceptance.py#verify_errands
  - name: Return to a partially checked grocery list
    source: ../../tests/acceptance.py#verify_grocery_trip
---
# Resume a partly finished list

## Statement

When the owner returns to a partly finished list, it must show which items are complete and which still need attention. Correcting one item must preserve progress on the others. Across Open, Waiting and Completed each saved entry must appear once in the view for its recorded state. An intentionally deleted entry must remain absent from every view.

## Supports

[Less reconstruction](../jobs/pick-up-work.job.spec.md#less-reconstruction).

## Criterion

Return to Groceries after a break. Milk and bread are checked and coffee is still open. Reopening one item changes only that task, even when two tasks have the same title.

If the books are completed and the parcel is open, returning to Open shows just the parcel. After completing the parcel too, Open reports that it has no tasks. A failed read must report the failure so the owner can distinguish it from an empty list.

## Applies to

**Targets:** [My tasks](../personal-task-list.system.spec.md#my-tasks).

## Derived from

[Keep completed tasks until the owner removes them](../rules/completion.rule.spec.md).

## Rationale

The owner can return after closing a tab while the service is still running. A waiting errand that also appears in Open would give them two different answers about whose action comes next.

## Evidence

The [form acceptance test](../../tests/acceptance.py) returns to Open, Waiting and Completed while the service is still running, after entries have been completed, reopened and deleted. Each view shows exactly the entries in that state, once each. After a waiting entry is deleted, a new entry with the same title gets a different identity, and the deleted entry’s old Resume form reports that it is no longer on the list. [Preserve tasks across restart](restart.requirement.spec.md#evidence) covers a return after the service stops.
