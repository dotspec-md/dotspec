---
generated_by: dotspec
type: component-spec-report
source: "../../../app/specs/task-service.component.spec.md#task-service"
---
[Personal task list](<../../personal-task-list.system.spec-report.md>) › [Components](<../../personal-task-list.system.spec-report.md#components>)

# Task service

Checks whether a submitted action still applies to the selected entry and records accepted changes.

<details>
<summary>On this page</summary>

- [Responsibilities](<#responsibilities>)
- [Domain responsibilities](<#domain-responsibilities>)
- [Architecture](<#architecture>)
- [Contracts](<#contracts>)
- [Implementation](<#implementation>)

</details>

<details>
<summary>Browse specifications</summary>

- [Requirements](<requirements.md>)

</details>

## Responsibilities

A browser tab can still show Open after the owner has moved an errand to Waiting in another tab. When the service receives the old form, it compares the state shown on the form with the entry’s current state. A mismatch leaves the entry as it was and the browser receives a conflict with a link to [review the current task](<../../requirements/review-the-current-task-after-a-stale-action.requirement.spec-report.md>). [Checklist action effects](<../../concepts/checklist.concept.spec-report.md#effects-table>).

[Preserve tasks across restart](<../../requirements/preserve-tasks-across-restart.requirement.spec-report.md>) defines what the service retains between runs.

The service supplies the current local day when it prepares the Waiting view. [Acknowledge after commit](<requirements/acknowledge-after-commit.requirement.spec-report.md>) governs when it may report a successful change.

## Domain responsibilities

The service [remembers the tasks chosen for each day](<../../domains/daily-planning.domain.spec-report.md>) and suggests unfinished selections and replies due for follow-up.

The service [files each task and records its status](<../../domains/task-lists.domain.spec-report.md>), including the expected reply and the day to check back while it is waiting.

The service [reads the current appointment schedule](<../../domains/calendaring.domain.spec-report.md>) when preparing Today.

## Architecture

### Part of

[Personal task list](<../../personal-task-list.system.spec-report.md>).

## Contracts

- The browser submits changes through [Task list forms](<../../interfaces/task-list-forms.interface.spec-report.md>), whose [form template](<task-service.component.sources.md#task-form-actions-and-fields>) supplies the actions and fields.

### Linked

- [Task form actions and fields](<../../../app/list.html>)

## Implementation

The [Go server](<../../../app/main.go>) owns form handling and storage. Its [calendar reader](<../../../app/calendar.go>) reads an optional local CSV with the header `date,time,title`, ISO local dates and 24-hour times (HH:MM).

---

[View source](<../../../app/specs/task-service.component.spec.md#task-service>)
