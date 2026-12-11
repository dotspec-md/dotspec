---
type: component-spec
---
# Daily planner

## Description

Keeps the owner’s daily choices and explains which other tasks need attention.

## Part of

[Personal task list](../../../../specs/personal-task-list.system.spec.md).

## Responsibilities

Resolve [what needs attention today](../../../../specs/rules/attention.rule.spec.md) for one task at a time. A choice belongs to one local day. Withdrawing the choice leaves the task in its home list. A deadline or due follow-up may still bring it back as a suggestion.

## Domain responsibilities

The planner [remembers the tasks chosen for each day](../../../../specs/domains/daily-planning.domain.spec.md) and gives each suggestion one reason to reconsider it.

## Boundary

The owner chooses the plan. The planner decides which reason to show when an earlier choice, a deadline and a follow-up coincide. Task lists supplies progress and dates.

## Implementation

[Daily planner implementation](../planning.go) owns daily selections and classifies each unfinished task against the day being reviewed.
