# Specify interfaces and contracts

Describe what crosses a boundary from the perspective of the system you’re specifying. A required interface tells a supplier what the system needs. A provided interface tells a caller what it can use.

## Name the exchange

The task list requires an [Appointment schedule](../../../examples/todo/specification/systems/personal-task-list/interfaces/appointment-schedule.interface.spec-report.md). Its interface says when the app reads the schedule and what happens if there is no calendar configured.

The [calendar export contract](../../../examples/todo/specs/calendar.md) settles details that a supplier and reader must agree on.

```csv
date,start,end,title
2026-12-09,09:30,10:00,"Call Lee, plumber"
```

Here the comma in the title matters. The contract also defines the time format, record order and invalid input.

## Connect the contract

In the [system source](../../../examples/todo/specs/personal-task-list.system.spec.md#appointment-schedule), follow **Contracts** to the named specification. If the contract already exists, [catalog the original](catalog-a-specification.md) and link it from the interface.

Test the distinction between an empty file with a valid header and a missing configured file. Someone implementing either side should be able to explain why the first means no appointments and the second means the schedule is unavailable.
