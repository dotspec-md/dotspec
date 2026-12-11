---
type: requirement-spec
quality_attributes: [user-error-protection]
verification:
  - name: Reject an old rename and a task that returned to Open
    source: ../../tests/acceptance.py#verify_stale_edit
  - name: Reject a form made stale by a list rename
    source: ../../tests/acceptance.py#verify_lists
  - name: Follow the stale form back to the waiting repair
    source: ../../tests/acceptance.py#verify
---
# Review the current task after a stale action

## Statement

When the owner submits an action on an earlier revision of a task, the list must reject the action and preserve the current decision. It must lead the owner to the current task or report that the task was deleted.

## Applies to

**Targets:** [Task list forms](../personal-task-list.system.spec.md#task-list-forms).

## Criterion

Move the repair to Waiting in one tab. Submit Complete in an older Open tab. Follow the conflict page’s link. It must lead to that same repair in Waiting with its expected reply and date intact. The owner can now decide whether to resume, complete, or leave it waiting.

Move the repair from Open to Waiting and back to Open before submitting the earlier form. Reject that action too. Renaming a task, moving it, renaming its home or changing its daily selection also makes its earlier forms stale. A deleted task stays absent.

## Supports

[Less reconstruction](../jobs/pick-up-work.job.spec.md#less-reconstruction).

## Rationale

The list can be open twice on one computer. Finding the current task lets the owner reconsider with the newer information.
