---
generated_by: dotspec
type: component-spec-report
source: "../../../../../app/internal/planning/specs/daily-planner.component.spec.md#daily-planner"
---
[Personal task list](<../../personal-task-list.system.spec-report.md>) › [Components](<../../personal-task-list.system.spec-report.md#components>)

# Daily planner

Keeps the owner’s daily choices and explains which other tasks need attention.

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

Resolve [what needs attention today](<../../rules/what-needs-attention-today.rule.spec-report.md>) for one task at a time. A choice belongs to one local day. Withdrawing the choice leaves the task in its home list. A deadline or due follow-up may still bring it back as a suggestion.

## Domain responsibilities

The planner [remembers the tasks chosen for each day](<../../domains/daily-planning.domain.spec-report.md>) and gives each suggestion one reason to reconsider it.

## Scope

### Boundary

The owner chooses the plan. The planner decides which reason to show when an earlier choice, a deadline and a follow-up coincide. Task lists supplies progress and dates.

## Architecture

### Part of

[Personal task list](<../../personal-task-list.system.spec-report.md>).

## Implementation

[Daily planner implementation](<../../../../../app/internal/planning/planning.go>) owns daily selections and classifies each unfinished task against the day being reviewed.

---

[View source](<../../../../../app/internal/planning/specs/daily-planner.component.spec.md#daily-planner>)
