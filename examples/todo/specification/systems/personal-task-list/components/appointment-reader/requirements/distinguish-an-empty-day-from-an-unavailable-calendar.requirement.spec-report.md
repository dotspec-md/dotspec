---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../../../app/internal/calendar/specs/requirements/schedule-outcomes.requirement.spec.md#distinguish-an-empty-day-from-an-unavailable-calendar"
---
[Personal task list](<../../../personal-task-list.system.spec-report.md>) › [Appointment reader](<../appointment-reader.component.spec-report.md>) › [Requirements](<../requirements.md>)

# Distinguish an empty day from an unavailable calendar

## Statement

For a configured calendar the reader must return either the requested day’s appointments in local time order or a read error. A valid schedule with no appointments that day must yield an empty result.

## Applies to

**Targets:** [Appointment reader](<../appointment-reader.component.spec-report.md>).

## Criterion

Read a schedule containing two appointments today and one yesterday. Only today’s two appear, earliest first. A valid header alone yields an empty day. A missing file or invalid row yields a failure even if an earlier row was valid. Try a visit ending at its start time and a visit ending earlier. Both violate the [schedule contract](<../../../../../../specs/calendar.md>).

## Refines

[See appointments alongside today’s choices](<../../../requirements/see-appointments-alongside-today-s-choices.requirement.spec-report.md>).

## Rationale

An empty schedule tells the owner the export contains no appointments for this day. A failed read leaves that decision open until the owner checks their calendar.

## Verification

- [Read a local appointment schedule](<../../../../../../app/internal/calendar/calendar_test.go>)

## Related specifications

**Quality attribute**

- [Fault tolerance](<../../../quality/fault-tolerance/fault-tolerance.quality-attribute.spec-report.md>)

---

[View source](<../../../../../../app/internal/calendar/specs/requirements/schedule-outcomes.requirement.spec.md#distinguish-an-empty-day-from-an-unavailable-calendar>)
