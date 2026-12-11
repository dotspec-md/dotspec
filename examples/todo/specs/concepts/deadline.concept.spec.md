---
type: concept-spec
---
# Deadline

## Purpose

Remember the day by which a result is due.

## Operational principles

I promise my guest a working sink by Friday. I plan to call the plumber on Wednesday. Moving that call to Thursday leaves the Friday deadline in place. If the sink still leaks on Saturday, I can see that I owe the guest an update.

## State

A task can have one [deadline](../domains/task-lists.domain.spec.md#deadline), expressed as a local calendar day. It survives completion. Only unfinished tasks count as due or overdue under [When a task is due](../rules/deadline.rule.spec.md).

## Actions

### Set deadline

Record a valid day or replace a previous deadline. A past date is valid. An invalid date leaves the prior deadline intact.

### Clear deadline

Remove the date. Clearing an absent deadline has no effect.

### Review

Compare the saved deadline with the local day. Completing a task takes it out of the review. Reopening brings the same date back into consideration.
