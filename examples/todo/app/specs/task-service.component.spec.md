---
type: component-spec
specifications:
  - name: Task form actions and fields
    defines: contracts
    source: ../list.html
---
# Task service

## Description

Checks whether a submitted action still applies to the selected entry and records accepted changes.

## Part of

[Personal task list](../../specs/personal-task-list.system.spec.md).

## Responsibilities

A browser tab can still show Open after the owner has moved an errand to Waiting in another tab. When the service receives the old form, it compares the state shown on the form with the entry’s current state. A mismatch leaves the entry as it was and the browser receives a conflict with a link to [review the current task](../../specs/requirements/stale-task-state.requirement.spec.md). [Checklist action effects](../../specs/concepts/checklist.concept.spec.md#effects-table).

[Preserve tasks across restart](../../specs/requirements/restart.requirement.spec.md) defines what the service retains between runs.

The service supplies the current local day when it prepares the Waiting view. [Acknowledge after commit](requirements/acknowledge-after-commit.requirement.spec.md) governs when it may report a successful change.

## Domain responsibilities

The service [remembers the tasks chosen for each day](../../specs/domains/daily-planning.domain.spec.md) and suggests unfinished selections and replies due for follow-up.

The service [files each task and records its status](../../specs/domains/task-lists.domain.spec.md), including the expected reply and the day to check back while it is waiting.

The service [reads the current appointment schedule](../../specs/domains/calendaring.domain.spec.md) when preparing Today.

## Contracts

- The browser submits changes through [Task list forms](../../specs/personal-task-list.system.spec.md#task-list-forms), whose [form template](#specification.task-form-actions-and-fields) supplies the actions and fields.

## Implementation

The [Go server](../main.go) owns form handling and storage. Its [calendar reader](../calendar.go) reads an optional local CSV with the header `date,time,title`, ISO local dates and 24-hour times (HH:MM).
