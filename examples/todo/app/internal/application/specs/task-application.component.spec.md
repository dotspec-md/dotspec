---
type: component-spec
specifications:
  - name: Task form actions and fields
    defines: contracts
    source: ../../web/list.html
---
# Task application

## Description

Coordinates task changes and assembles the views served through the task list forms.

## Part of

[Personal task list](../../../../specs/personal-task-list.system.spec.md).

## Responsibilities

Compare the submitted revision with the saved task before changing it. A previous revision stays stale even if the task has returned to Open. On a mismatch the browser can [review the current task](../../../../specs/requirements/stale-task-state.requirement.spec.md). Completing a task settles its progress, outstanding reply and daily selection in one transaction. [Acknowledge after commit](requirements/acknowledge-after-commit.requirement.spec.md) governs when the browser can report success. [Preserve tasks across restart](../../../../specs/requirements/restart.requirement.spec.md) defines what the owner can recover after a successful response.

## Interacts with

The application reads task progress from [Task lists](../../tasklists/specs/task-lists.component.spec.md), asks the [Daily planner](../../planning/specs/daily-planner.component.spec.md) for choices and suggestions, and reads appointments through the [Appointment reader](../../calendar/specs/appointment-reader.component.spec.md). A calendar error leaves local task operations available.

## Boundary

The application coordinates each save and assembles views for one local day. The web handler translates form fields into commands and renders validation errors, conflicts or redirects. The day comes from the serving computer unless the owner fixes a demonstration date with `-day YYYY-MM-DD`.

## Contracts

The browser submits changes through [Task list forms](../../../../specs/personal-task-list.system.spec.md#task-list-forms). The [form template](#specification.task-form-actions-and-fields) defines its actions and fields.

## Implementation

[Task application implementation](../application.go) coordinates the SQLite transaction. The [HTTP handler](../../web/web.go) renders the resulting view or redirects after a successful change.
