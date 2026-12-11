---
type: concept-spec
---
# Follow-up

## Purpose

Remember whose reply I need and when I want to check back.

## Operational principles

I ask the plumber for a visit time. On Friday I check my messages. Silence lets me choose a later check-back day. A request for a photo gives me the next action. If the plumber has already finished the work, I can verify the repair and settle the task. [Repair example](repair.md).

## State

An unfinished task can have one outstanding follow-up with an expected reply and a local check-back day. It appears in Waiting while that follow-up is active. Other unfinished tasks appear in Open. Completed tasks have no active follow-up.

## Actions

### Wait for reply

Start a follow-up on an open task. Record the reply the owner expects and a valid calendar day. A day in the past is allowed. A blank reply or invalid date leaves the task open.

### Update follow-up

Change the reply, the day, or both. An invalid edit preserves both saved values. The task stays in Waiting.

### Review

Show the expected reply and whether it is time to check back under the [follow-up rule](../rules/follow-up.rule.spec.md). Passing the chosen day leaves the owner free to keep waiting.

### Resume

End the wait when the owner has the next action. The unfinished task appears in Open.

### Clear

Clear the follow-up when its task is completed or discarded. A task with no follow-up needs no change. Reopening the task later leaves the old wait cleared.

## Evidence

Todoist’s Getting Things Done guide illustrates keeping a waiting item in its project. Here the expected reply and check-back day let the owner decide what to chase. [Waiting for](https://www.todoist.com/productivity-methods/getting-things-done).
