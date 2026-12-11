---
type: requirement-spec
quality_attributes: [user-error-protection]
verification:
  - name: Follow the stale form back to the waiting repair
    source: ../../tests/acceptance.py#verify
---
# Review the current task after a stale action

## Statement

When the owner submits a form for a task that has since changed between Open, Waiting or Completed, the list must reject the action, preserve the current decision, and give the owner a direct route to the task in its current state.

## Applies to

**Targets:** [Task list forms](../personal-task-list.system.spec.md#task-list-forms).

## Criterion

Move the repair to Waiting in one tab. Submit Complete in an older Open tab. Follow the conflict page’s link. It must lead to that same repair in Waiting with its expected reply and date intact. The owner can now decide whether to resume, complete, or leave it waiting.

## Supports

[Less reconstruction](../jobs/pick-up-work.job.spec.md#less-reconstruction).

## Rationale

The list can be open twice on one computer. Finding the current task lets the owner reconsider with the newer information.
