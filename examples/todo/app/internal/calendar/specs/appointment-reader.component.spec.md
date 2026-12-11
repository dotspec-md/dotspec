---
type: component-spec
---
# Appointment reader

## Description

Reads the owner’s appointments for a local day.

## Part of

[Personal task list](../../../../specs/personal-task-list.system.spec.md).

## Responsibilities

On each request, read the configured schedule and return that day’s appointments in time order. Report a read failure so Today can explain why appointments are unavailable.

## Domain responsibilities

The reader [supplies the day’s appointments](../../../../specs/domains/calendaring.domain.spec.md) from a calendar maintained outside the task list.

## Boundary

The owner maintains the calendar and supplies the export. The reader reports the scheduled times it receives. The owner decides which errands fit around them.

## Contracts

The system’s [Appointment schedule](../../../../specs/personal-task-list.system.spec.md#appointment-schedule) supplies the [calendar export](../../../../specs/calendar.md) on each refresh.

## Implementation

[Appointment reader implementation](../calendar.go) reads the configured CSV file and returns appointments for the requested local day.
