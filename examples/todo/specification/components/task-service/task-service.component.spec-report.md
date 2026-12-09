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
- [Contributes to subdomains](<#contributes-to-subdomains>)
- [Architecture](<#architecture>)
- [Contracts](<#contracts>)
- [Implementation](<#implementation>)

</details>

<details>
<summary>Browse specifications</summary>

- [Requirements](<requirements.md>)

</details>

## Responsibilities

A browser tab can still show Open after the owner has moved an errand to Waiting in another tab. When the service receives the old form, it compares the submitting view with the entry’s current state. A mismatch leaves the entry as it was and the browser receives a conflict. [Checklist action effects](<../../concepts/checklist.concept.spec-report.md#effects-table>).

The service records the expected reply and follow-up day used by the Waiting view. [Preserve tasks across restart](<../../requirements/preserve-tasks-across-restart.requirement.spec-report.md>) defines what it must retain between runs.

The service supplies the current local day when it prepares the Waiting view. [Acknowledge after commit](<requirements/acknowledge-after-commit.requirement.spec-report.md>) governs when it may report a successful change.

## Contributes to subdomains

- [Commitment follow-up](<../../personal-task-list.system.spec-report.md#commitment-follow-up>) *(Core for Personal task list)*

For [Commitment follow-up](<../../personal-task-list.system.spec-report.md#commitment-follow-up>), the service retains the expected reply and follow-up day so the owner can resume the errand.

## Architecture

### Part of

[Personal task list](<../../personal-task-list.system.spec-report.md>).

## Contracts

- The browser submits changes through [Task list forms](<../../interfaces/task-list-forms.interface.spec-report.md>), whose [form template](<task-service.component.sources.md#task-form-actions-and-fields>) supplies the actions and fields.

### Linked

- [Task form actions and fields](<../../../app/list.html>)

## Implementation

The [Go server](<../../../app/main.go>) owns form handling and storage.

---

[View source](<../../../app/specs/task-service.component.spec.md#task-service>)
