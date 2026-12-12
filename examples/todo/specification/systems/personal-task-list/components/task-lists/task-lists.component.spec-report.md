---
generated_by: dotspec
type: component-spec-report
source: "../../../../../app/internal/tasklists/specs/task-lists.component.spec.md#task-lists"
---
[Personal task list](<../../personal-task-list.system.spec-report.md>) › [Components](<../../personal-task-list.system.spec-report.md#components>)

# Task lists

Keeps named lists and records each task’s home, progress, deadline and outstanding reply.

<details>
<summary>On this page</summary>

**Context**\
[Responsibilities](<#responsibilities>) · [Domain responsibilities](<#domain-responsibilities>) · [Scope](<#scope>)

**Design**\
[Architecture](<#architecture>)

[Implementation](<#implementation>)

</details>

<details>
<summary>Browse specifications</summary>

- [Requirements](<requirements.md>)

</details>

## Responsibilities

Capture creates one open task in the selected home. A named list can exist before its first task and after its last task leaves. Filing changes membership. Waiting records an expected reply and follow-up day. Resuming or completing a task clears its wait and preserves its deadline.

## Domain responsibilities

The component [files each task and records its status](<../../domains/task-lists.domain.spec-report.md>) so the owner can find it after a break.

## Scope

### Boundary

This component tracks progress and compares deadlines and follow-up days with the supplied local day. The Daily planner uses those facts to decide which work to suggest.

## Architecture

### Part of

[Personal task list](<../../personal-task-list.system.spec-report.md>).

## Implementation

[Task operations](<../../../../../app/internal/tasklists/tasklists.go>) maintain progress, deadlines and pending replies. [List operations](<../../../../../app/internal/tasklists/lists.go>) maintain names and membership.

---

[View source](<../../../../../app/internal/tasklists/specs/task-lists.component.spec.md#task-lists>)
