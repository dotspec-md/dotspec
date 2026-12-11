---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/appointments.requirement.spec.md#read-appointments-alongside-the-plan"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Requirements](<../personal-task-list.system.spec-report.md#requirements>)

# Read appointments alongside the plan

## Statement

When a calendar is configured, Today must show that local day's appointments in time order. The owner changes appointments in the external calendar. Refreshing Today reads the current schedule and preserves task selections.

## Applies to

**Targets:** [Task list forms](<../interfaces/task-list-forms.interface.spec-report.md>).

## Criterion

Moving the dentist appointment from 14:00 to 15:30 in the calendar changes its displayed time on refresh. It has no task actions. An empty day shows no appointments. An unreadable or malformed calendar reports that the calendar is unavailable while the owner can still use the plan.

## Rationale

A changed appointment can free up an afternoon or use it up. The owner needs the latest time to decide whether the library visit still fits.

## Verification

- [Refresh the calendar during planning](<../../tests/acceptance.py#L282>)

## Related specifications

**Feature**

- [Today’s plan](<../features/today-s-plan.feature.spec-report.md>)

---

[View source](<../../specs/requirements/appointments.requirement.spec.md#read-appointments-alongside-the-plan>)
