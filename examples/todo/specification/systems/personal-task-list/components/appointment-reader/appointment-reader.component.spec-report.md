---
generated_by: dotspec
type: component-spec-report
source: "../../../../../app/internal/calendar/specs/appointment-reader.component.spec.md#appointment-reader"
---
[Personal task list](<../../personal-task-list.system.spec-report.md>) › [Components](<../../personal-task-list.system.spec-report.md#components>)

# Appointment reader

Reads the owner’s appointments for a local day.

<details>
<summary>On this page</summary>

**Context**\
[Responsibilities](<#responsibilities>) · [Domain responsibilities](<#domain-responsibilities>) · [Scope](<#scope>)

**Design**\
[Architecture](<#architecture>) · [Contracts](<#contracts>)

[Implementation](<#implementation>)

</details>

<details>
<summary>Browse specifications</summary>

- [Requirements](<requirements.md>)

</details>

## Responsibilities

On each request, read the configured schedule and return that day’s appointments in time order. Report a read failure so Today can explain why appointments are unavailable.

## Domain responsibilities

The reader [supplies the day’s appointments](<../../domains/calendaring.domain.spec-report.md>) from a calendar maintained outside the task list.

## Scope

### Boundary

The owner maintains the calendar and supplies the export. The reader reports the scheduled times it receives. The owner decides which errands fit around them.

## Architecture

### Part of

[Personal task list](<../../personal-task-list.system.spec-report.md>).

## Contracts

The system’s [Appointment schedule](<../../interfaces/appointment-schedule.interface.spec-report.md>) supplies the [calendar export](<../../../../../specs/calendar.md>) on each refresh.

## Implementation

[Appointment reader implementation](<../../../../../app/internal/calendar/calendar.go>) reads the configured CSV file and returns appointments for the requested local day.

---

[View source](<../../../../../app/internal/calendar/specs/appointment-reader.component.spec.md#appointment-reader>)
