---
type: requirement-spec
quality_attributes: [user-error-protection]
verification:
  - name: Recover the draft and submit the corrected values
    source: ../../tests/acceptance.py#verify_correction
  - name: Reject a blank title with a selected home and day
    source: ../../tests/acceptance.py#verify_capture
---
# Correct an invalid entry without losing the draft

## Statement

When a task or list form rejects invalid input, the owner must be able to correct it in the same view. The form must explain what needs attention, preserve the other values the owner entered and leave saved work intact.

## Applies to

**Targets:** [Task list forms](../personal-task-list.system.spec.md#task-list-forms).

## Criterion

Start a capture, choose a list and Today, then submit only spaces for the title. The list asks for a name and keeps the other choices. Correct the title and submit again. One new task appears in the intended home and plan.

When a follow-up lacks a valid day, the owner can supply the date without retyping the expected reply. The previous saved state survives until the corrected form succeeds.

## Supports

[Less interruption](../jobs/remember-for-later.job.spec.md#less-interruption).

## Rationale

Starting over after a small mistake interrupts capture and risks losing the very detail I wanted to remember.
