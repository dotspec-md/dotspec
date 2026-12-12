---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/accessible-task-actions.requirement.spec.md#identify-and-change-a-task-by-keyboard"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Requirements](<../personal-task-list.system.spec-report.md#requirements>)

# Identify and change a task by keyboard

## Statement

The owner must be able to capture a task, choose it for Today, remove it from Today, and locate it again in Inbox using a keyboard. With a screen reader, each task action must identify the task it affects and the owner must be able to determine the result.

## Applies to

**Targets:** [Task list forms](<../interfaces/task-list-forms.interface.spec-report.md>).

## Criterion

Use two tasks with similar titles. Also try identical titles in different homes, then in one home. The owner can distinguish the actions by list and, when those names also match, by a stable task identifier. In both walkthroughs, change only the intended task. Each interactive step must be reachable and operable with the keyboard, with visible focus. In the screen-reader run, determine the task name, action, and final plan and Inbox contents from announced information. [WCAG 2.2 keyboard](<https://www.w3.org/TR/WCAG22/#keyboard>), [focus visible](<https://www.w3.org/TR/WCAG22/#focus-visible>), and [name, role, value](<https://www.w3.org/TR/WCAG22/#name-role-value>).

## Supports

[Less interruption](<../jobs/remember-something-for-later.job.spec-report.md#less-interruption>).

## Rationale

Several tasks can have a Complete or Add to Today action on the same page. The owner needs to know which parcel they are choosing.

## Evidence

On 2026-12-11 the [keyboard check](<../../../../tests/browser_quality.py>) in Chrome 159.0.8154.58 passed for similar titles, duplicate titles in Inbox and matching titles across lists. It checked accessible control names and which task changed.

On the same day an automated keyboard run recorded Orca 43.1 speech output in Chromium 156.0.8078.149 on Debian 12.15. Orca distinguished “Mail parcel label” from “Mail parcel” and announced the empty plan after removal. With two identical titles it announced “Add to Today · Mail parcel · Inbox #2” and “Add to Today · Mail parcel · Inbox #3”. Choosing #3 changed only its action to Remove from Today.

In Search, completing the Work task changed its action to “Reopen · Mail parcel · Work”. Both Inbox actions still offered Complete. Returning to Today, Orca announced one item in My plan and identified Inbox #3. A participant walkthrough is still needed to learn whether someone encountering these controls can interpret them without help.

## Verification

- [Keyboard journey and accessible names](<../../../../tests/browser_quality.py#L34>)
- [Screen-reader walkthrough](<../../../../tests/quality-walkthrough.md#screen-reader-and-keyboard>)

## Related specifications

**Feature**

- [Task search](<../features/task-search.feature.spec-report.md>)

**Quality attribute**

- [Accessibility](<../quality/accessibility/accessibility.quality-attribute.spec-report.md>)

---

[View source](<../../../../specs/requirements/accessible-task-actions.requirement.spec.md#identify-and-change-a-task-by-keyboard>)
