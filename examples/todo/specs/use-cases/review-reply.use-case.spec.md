---
type: use-case-spec
verification:
  - name: Follow up on an expected reply
    source: ../../tests/acceptance.py#verify_waiting
---
# Follow up on an expected reply

## Goal

Decide who has the next action after I’ve been waiting for a reply.

## Primary actor

[List owner](../personal-task-list.system.spec.md#list-owner).

## Goal level

User task.

## System boundary

**Subject system:** [Personal task list](../personal-task-list.system.spec.md).

## Involves

[My tasks](../personal-task-list.system.spec.md#my-tasks), [My follow-ups](../personal-task-list.system.spec.md#my-follow-ups) and [My day plan](../personal-task-list.system.spec.md#my-day-plan).

## Supports

[Pick up where I left off](../jobs/pick-up-work.job.spec.md).

## Trigger

On Wednesday I return to the repair I [left in Waiting](track-reply.use-case.spec.md). Today suggests following up with the plumber.

## Main success scenario

1. I check which reply I expected and when I said I would follow up. I see “Plumber’s visit time” and Wednesday.
   - **Illustrates:** [Review a task that is waiting for a reply](../requirements/follow-up.requirement.spec.md).
2. I check my messages. The plumber needs a photo of the sink.
3. I resume the repair. It appears in Open, ready for me to send the photo. The old wait is gone.
   - **Illustrates:** [Resume](../concepts/follow-up.concept.spec.md#resume).

## Extensions

### No reply yet

#### Condition

At step 2 there’s no message from the plumber.

#### Handling

1. I call and decide to check again on Thursday. I update the follow-up day. Waiting shows Thursday and the sink is still due Friday.
   - **Illustrates:** [Update follow-up](../concepts/follow-up.concept.spec.md#update-follow-up).

### The repair is finished

#### Condition

At step 2 the plumber reports that the work is done.

#### Handling

1. I check the sink and complete the task. It stays in Home, leaves Waiting and drops off today’s plan.
   - **Illustrates:** [Complete](../concepts/task.concept.spec.md#complete).

### I need more time

#### Condition

At step 2 I can’t verify the answer yet.

#### Handling

1. I keep the repair in Waiting. The saved reply and follow-up day still tell me what to check.

## Success guarantees

I know whether I can act, should keep waiting or have finished the repair. The next visit reflects that decision.

## Minimal guarantees

If the save fails, the earlier reply and check-back date survive together with any selection for Today.

## Sequence

I can act on a reply before the follow-up day. [Reaching that day](../rules/follow-up.rule.spec.md) prompts a check. I decide what happens next.
