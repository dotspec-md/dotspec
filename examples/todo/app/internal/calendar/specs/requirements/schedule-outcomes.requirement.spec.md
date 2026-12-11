---
type: requirement-spec
quality_attributes: [fault-tolerance]
verification:
  - name: Read a local appointment schedule
    source: ../../calendar_test.go
---
# Distinguish an empty day from an unavailable calendar

## Statement

For a configured calendar the reader must return either the requested day’s appointments in local time order or a read error. A valid schedule with no appointments that day must yield an empty result.

## Applies to

**Targets:** [Appointment reader](../appointment-reader.component.spec.md).

## Criterion

Read a schedule containing two appointments today and one yesterday. Only today’s two appear, earliest first. A valid header alone yields an empty day. A missing file or invalid row yields a failure even if an earlier row was valid. Try a visit ending at its start time and a visit ending earlier. Both violate the [schedule contract](../../../../../specs/calendar.md).

## Refines

[See appointments alongside today’s choices](../../../../../specs/requirements/appointments.requirement.spec.md).

## Rationale

An empty schedule tells the owner the export contains no appointments for this day. A failed read leaves that decision open until the owner checks their calendar.
