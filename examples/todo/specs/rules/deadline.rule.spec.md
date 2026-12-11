---
type: rule-spec
---
# When a task is due

## Statement

An unfinished task is due on the local day of its current deadline and overdue whenever that deadline is in the past.

## Applies to

**Targets:** [My deadlines](../personal-task-list.system.spec.md#my-deadlines).

Removing the deadline ends that obligation. Reopening a completed task with a deadline makes the date count again. A [follow-up day](../domains/task-lists.domain.spec.md#follow-up-day) tells me when to check for a reply. I can change it while keeping the deadline.

## Authority

The list owner records the date agreed for the result and revises it if the agreement changes.

## Rationale

I promised a working sink by Friday. Calling the plumber on Wednesday or choosing the repair for Thursday leaves the Friday promise in place.
