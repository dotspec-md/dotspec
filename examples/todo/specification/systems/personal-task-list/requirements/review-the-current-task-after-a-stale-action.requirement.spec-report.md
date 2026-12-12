---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/stale-task-state.requirement.spec.md#review-the-current-task-after-a-stale-action"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Requirements](<../personal-task-list.system.spec-report.md#requirements>)

# Review the current task after a stale action

## Statement

When the owner submits an action on an earlier revision of a task, the list must reject the action and preserve the current decision. It must lead the owner to the current task or report that the task was deleted.

## Applies to

**Targets:** [Task list forms](<../interfaces/task-list-forms.interface.spec-report.md>).

## Criterion

Move the repair to Waiting in one tab. Submit Complete in an older Open tab. Follow the conflict page’s link. It must lead to that same repair in Waiting with its expected reply and date intact. The owner can now decide whether to resume, complete, or leave it waiting.

Move the repair from Open to Waiting and back to Open before submitting the earlier form. Reject that action too. Renaming a task, moving it, renaming its home or changing its daily selection also makes its earlier forms stale. A deleted task stays absent.

## Supports

[Less reconstruction](<../jobs/pick-up-where-i-left-off.job.spec-report.md#less-reconstruction>).

## Rationale

The list can be open twice on one computer. Finding the current task lets the owner reconsider with the newer information.

## Verification

- [Reject an old rename and a task that returned to Open](<../../../../tests/acceptance.py#L687>)
- [Reject a form made stale by a list rename](<../../../../tests/acceptance.py#L635>)
- [Follow the stale form back to the waiting repair](<../../../../tests/acceptance.py#L221>)

## Related specifications

**Feature**

- [Task completion](<../features/task-completion.feature.spec-report.md>)

**Quality attribute**

- [User error protection](<../quality/user-error-protection/user-error-protection.quality-attribute.spec-report.md>)

---

[View source](<../../../../specs/requirements/stale-task-state.requirement.spec.md#review-the-current-task-after-a-stale-action>)
