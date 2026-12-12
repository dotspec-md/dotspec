---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/appointments.requirement.spec.md#see-appointments-alongside-todays-choices"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Requirements](<../personal-task-list.system.spec-report.md#requirements>)

# See appointments alongside today’s choices

## Statement

When a calendar is configured, Today must show the start, end and title of each appointment on the local day in start-time order. Refreshing Today reads the current export and preserves task selections.

## Applies to

**Targets:** [Task list forms](<../interfaces/task-list-forms.interface.spec-report.md>) and [Appointment schedule](<../interfaces/appointment-schedule.interface.spec-report.md>).

## Criterion

Changing the visit from 14:00–15:00 to 15:30–16:30 in the [calendar export](<../../../../specs/calendar.md>) changes its displayed times on refresh. It has no task actions. An empty day reports that there are no appointments. Without a configured calendar, Today presents the plan alone. An unreadable or malformed calendar reports that the calendar is unavailable while the owner can still use the plan. Choose the parcel during the outage. Restore the calendar with a new appointment time and refresh Today. Both the books and the parcel must still be chosen, alongside the restored schedule.

## Supports

[Less time deciding what still fits](<../jobs/decide-what-i-can-get-done-today.job.spec-report.md#less-time-deciding-what-still-fits>).

## Rationale

A changed appointment can free up an afternoon or use it up. The owner needs the latest time to decide whether the library visit still fits.

## Verification

- [Refresh the calendar during planning](<../../../../tests/acceptance.py#L335>)

## Related specifications

**Feature**

- [Today’s plan](<../features/today-s-plan.feature.spec-report.md>)

**Quality attribute**

- [Fault tolerance](<../quality/fault-tolerance/fault-tolerance.quality-attribute.spec-report.md>)

**Refined by**

- [Distinguish an empty day from an unavailable calendar](<../components/appointment-reader/requirements/distinguish-an-empty-day-from-an-unavailable-calendar.requirement.spec-report.md>)

---

[View source](<../../../../specs/requirements/appointments.requirement.spec.md#see-appointments-alongside-todays-choices>)
