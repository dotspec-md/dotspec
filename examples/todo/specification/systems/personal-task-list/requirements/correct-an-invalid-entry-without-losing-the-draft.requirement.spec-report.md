---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/correction.requirement.spec.md#correct-an-invalid-entry-without-losing-the-draft"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Requirements](<../personal-task-list.system.spec-report.md#requirements>)

# Correct an invalid entry without losing the draft

## Statement

When a task or list form rejects invalid input, the owner must be able to correct it in the same view. The form must explain what needs attention, preserve the other values the owner entered and leave saved work intact.

## Applies to

**Targets:** [Task list forms](<../interfaces/task-list-forms.interface.spec-report.md>).

## Criterion

Start a capture, choose a list and Today, then submit only spaces for the title. The list asks for a name and keeps the other choices. Correct the title and submit again. One new task appears in the intended home and plan.

When a follow-up lacks a valid day, the owner can supply the date without retyping the expected reply. The previous saved state survives until the corrected form succeeds.

## Supports

[Less interruption](<../jobs/remember-something-for-later.job.spec-report.md#less-interruption>).

## Rationale

Starting over after a small mistake interrupts capture and risks losing the very detail I wanted to remember.

## Verification

- [Recover the draft and submit the corrected values](<../../../../tests/acceptance.py#L724>)
- [Reject a blank title with a selected home and day](<../../../../tests/acceptance.py#L611>)

## Related specifications

**Feature**

- [Inbox and lists](<../features/inbox-and-lists.feature.spec-report.md>)
- [Quick capture](<../features/quick-capture.feature.spec-report.md>)

**Quality attribute**

- [User error protection](<../quality/user-error-protection/user-error-protection.quality-attribute.spec-report.md>)

---

[View source](<../../../../specs/requirements/correction.requirement.spec.md#correct-an-invalid-entry-without-losing-the-draft>)
