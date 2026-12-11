---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/accessible-task-actions.requirement.spec.md#identify-and-change-a-task-by-keyboard"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Requirements](<../personal-task-list.system.spec-report.md#requirements>)

# Identify and change a task by keyboard

## Statement

The owner must be able to capture a task, choose it for Today, remove it from Today, and locate it again in Inbox using a keyboard. With a screen reader, each task action must identify the task it affects and the owner must be able to determine the result.

## Applies to

**Targets:** [Task list forms](<../interfaces/task-list-forms.interface.spec-report.md>).

## Criterion

Use two tasks with similar titles. In both walkthroughs, change only the intended task. Each interactive step must be reachable and operable with the keyboard, with visible focus. In the screen-reader run, determine the task name, action, and final plan and Inbox contents from announced information. [WCAG 2.2 keyboard](<https://www.w3.org/TR/WCAG22/#keyboard>), [focus visible](<https://www.w3.org/TR/WCAG22/#focus-visible>), and [name, role, value](<https://www.w3.org/TR/WCAG22/#name-role-value>).

## Supports

[Less interruption](<../jobs/remember-something-for-later.job.spec-report.md#less-interruption>).

## Rationale

Several tasks can have a Complete or Add to Today action on the same page. The owner needs to know which parcel they are choosing.

## Evidence

In a keyboard-driven session on Debian 12 with Orca 43.1 and Chromium 156.0.8078.149, Orca’s speech output identified “Add to Today · Mail parcel label” and “Add to Today · Mail parcel” as distinct buttons. On Today it announced “Remove from Today · Mail parcel” in the My plan region. After removal, reading below the My plan heading announced “No tasks chosen for today.” Returning to Inbox exposed both parcels with their Add to Today actions again.

## Verification

- [Keyboard journey and accessible names](<../../tests/browser_quality.py#L33>)
- [Screen-reader walkthrough](<../../tests/quality-walkthrough.md#screen-reader-and-keyboard>)

## Related specifications

**Quality attribute**

- [Accessibility](<../quality/accessibility/accessibility.quality-attribute.spec-report.md>)

---

[View source](<../../specs/requirements/accessible-task-actions.requirement.spec.md#identify-and-change-a-task-by-keyboard>)
