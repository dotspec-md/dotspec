---
generated_by: dotspec
type: component-spec-report
source: "../../../../../app/internal/application/specs/task-application.component.spec.md#task-application"
---
[Personal task list](<../../personal-task-list.system.spec-report.md>) › [Components](<../../personal-task-list.system.spec-report.md#components>)

# Task application

Coordinates task changes and assembles the views served through the task list forms.

<details>
<summary>On this page</summary>

**Context**\
[Responsibilities](<#responsibilities>) · [Scope](<#scope>)

**Design**\
[Architecture](<#architecture>) · [Contracts](<#contracts>)

[Implementation](<#implementation>)

</details>

<details>
<summary>Browse specifications</summary>

- [Requirements](<requirements.md>)

</details>

## Responsibilities

Compare the submitted revision with the saved task before changing it. A previous revision stays stale even if the task has returned to Open. On a mismatch the browser can [review the current task](<../../requirements/review-the-current-task-after-a-stale-action.requirement.spec-report.md>). Completing a task settles its progress, outstanding reply and daily selection in one transaction. [Acknowledge after commit](<requirements/acknowledge-after-commit.requirement.spec-report.md>) governs when the browser can report success. [Preserve tasks across restart](<../../requirements/preserve-tasks-across-restart.requirement.spec-report.md>) defines what the owner can recover after a successful response.

## Scope

### Boundary

The application coordinates each save and assembles views for one local day. The web handler translates form fields into commands and renders validation errors, conflicts or redirects. The day comes from the serving computer unless the owner fixes a demonstration date with `-day YYYY-MM-DD`.

## Architecture

### Part of

[Personal task list](<../../personal-task-list.system.spec-report.md>).

### Component context

```mermaid
flowchart LR
    owner["Task application"]
    owner ---|interacts with| n1["Task lists"]
    owner ---|interacts with| n2["Daily planner"]
    owner ---|interacts with| n3["Appointment reader"]
```

### Interactions

The application reads task progress from [Task lists](<../task-lists/task-lists.component.spec-report.md>), asks the [Daily planner](<../daily-planner/daily-planner.component.spec-report.md>) for choices and suggestions, and reads appointments through the [Appointment reader](<../appointment-reader/appointment-reader.component.spec-report.md>). A calendar error leaves local task operations available.

## Contracts

The browser submits changes through [Task list forms](<../../interfaces/task-list-forms.interface.spec-report.md>). The [form template](<task-application.component.sources.md#task-form-actions-and-fields>) defines its actions and fields.

### Linked

- [Task form actions and fields](<../../../../../app/internal/web/list.html>)

## Implementation

[Task application implementation](<../../../../../app/internal/application/application.go>) coordinates the SQLite transaction. The [HTTP handler](<../../../../../app/internal/web/web.go>) renders the resulting view or redirects after a successful change.

---

[View source](<../../../../../app/internal/application/specs/task-application.component.spec.md#task-application>)
