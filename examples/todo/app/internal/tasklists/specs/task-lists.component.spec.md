---
type: component-spec
---
# Task lists

## Description

Keeps named lists and records each task’s home, progress, deadline and outstanding reply.

## Part of

[Personal task list](../../../../specs/personal-task-list.system.spec.md).

## Responsibilities

Capture creates one open task in the selected home. A named list can exist before its first task and after its last task leaves. Filing changes membership. Waiting records an expected reply and follow-up day. Resuming or completing a task clears its wait and preserves its deadline.

## Domain responsibilities

The component [files each task and records its status](../../../../specs/domains/task-lists.domain.spec.md) so the owner can find it after a break.

## Boundary

This component tracks progress and compares deadlines and follow-up days with the supplied local day. The Daily planner uses those facts to decide which work to suggest.

## Implementation

[Task operations](../tasklists.go) maintain progress, deadlines and pending replies. [List operations](../lists.go) maintain names and membership.
