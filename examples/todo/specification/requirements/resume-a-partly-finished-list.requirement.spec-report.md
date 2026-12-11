---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/resume-list.requirement.spec.md#resume-a-partly-finished-list"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Requirements](<../personal-task-list.system.spec-report.md#requirements>)

# Resume a partly finished list

## Statement

When the owner returns to a partly finished list, it must show which items are complete and which still need attention. Correcting one item must preserve progress on the others. Across Open, Waiting and Completed each saved entry must appear once in the view for its recorded state. An intentionally deleted entry must remain absent from every view.

## Applies to

**Targets:** [My tasks](<../concept-uses/my-tasks.concept-use.spec-report.md>).

## Criterion

Return to Groceries after a break. Milk and bread are checked and coffee is still open. Reopening one item changes only that task, even when two tasks have the same title.

If the books are completed and the parcel is open, returning to Open shows just the parcel. After completing the parcel too, Open reports that it has no tasks. A failed read must report the failure so the owner can distinguish it from an empty list.

## Supports

[Less reconstruction](<../jobs/pick-up-where-i-left-off.job.spec-report.md#less-reconstruction>).

## Derived from

[Keep completed tasks until the owner removes them](<../rules/keep-completed-tasks-until-the-owner-removes-them.rule.spec-report.md>).

## Rationale

The owner can return after closing a tab while the service is still running. A waiting errand that also appears in Open would give them two different answers about whose action comes next.

## Evidence

The [form acceptance test](<../../tests/acceptance.py>) returns to Open, Waiting and Completed while the service is still running, after entries have been completed, reopened and deleted. Each view shows exactly the entries in that state, once each. After a waiting entry is deleted, a new entry with the same title gets a different identity, and the deleted entry’s old Resume form reports that it is no longer on the list. [Preserve tasks across restart](<preserve-tasks-across-restart.requirement.spec-report.md#evidence>) covers a return after the service stops.

## Verification

- [Review errands after a break and distinguish a failed read](<../../tests/acceptance.py#L152>)
- [Return to a partially checked grocery list](<../../tests/acceptance.py#L427>)

## Related specifications

**Feature**

- [Follow up when someone owes me a reply](<../features/follow-up-when-someone-owes-me-a-reply.feature.spec-report.md>)
- [Save and review errands](<../features/save-and-review-errands.feature.spec-report.md>)

**Refined by**

- [Preserve tasks across restart](<preserve-tasks-across-restart.requirement.spec-report.md>)

---

[View source](<../../specs/requirements/resume-list.requirement.spec.md#resume-a-partly-finished-list>)
