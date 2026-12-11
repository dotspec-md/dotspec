---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/stale-task-state.requirement.spec.md#review-the-current-task-after-a-stale-action"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Requirements](<../personal-task-list.system.spec-report.md#requirements>)

# Review the current task after a stale action

## Statement

When the owner submits a form for a task that has since changed between Open, Waiting or Completed, the list must reject the action, preserve the current decision, and give the owner a direct route to the task in its current state.

## Applies to

**Targets:** [Task list forms](<../interfaces/task-list-forms.interface.spec-report.md>).

## Criterion

Move the repair to Waiting in one tab. Submit Complete in an older Open tab. Follow the conflict page’s link. It must lead to that same repair in Waiting with its expected reply and date intact. The owner can now decide whether to resume, complete, or leave it waiting.

## Supports

[Less reconstruction](<../jobs/pick-up-where-i-left-off.job.spec-report.md#less-reconstruction>).

## Rationale

The list can be open twice on one computer. Finding the current task lets the owner reconsider with the newer information.

## Verification

- [Follow the stale form back to the waiting repair](<../../tests/acceptance.py#L181>)

## Related specifications

**Quality attribute**

- [User error protection](<../quality/user-error-protection/user-error-protection.quality-attribute.spec-report.md>)

---

[View source](<../../specs/requirements/stale-task-state.requirement.spec.md#review-the-current-task-after-a-stale-action>)
