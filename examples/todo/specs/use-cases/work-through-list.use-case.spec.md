---
type: use-case-spec
verification:
  - name: Resume a grocery trip and correct an item
    source: ../../tests/acceptance.py#verify_grocery_trip
  - name: Revisit waiting errands and record the outcome
    source: ../../tests/acceptance.py#verify_errands
  - name: Recover the last saved state after a failed change
    source: ../../tests/acceptance.py#verify_failed_save
---
# Work through a list and pick up where I stopped

## Goal

See which items I’ve finished and carry on with the ones that remain after an interruption.

## Primary actor

[List owner](../personal-task-list.system.spec.md#list-owner).

## Goal level

User task.

## System boundary

**Subject system:** [Personal task list](../personal-task-list.system.spec.md).

## Supports

[Pick up where I left off](../jobs/pick-up-work.job.spec.md).

## Involves

[My lists](../personal-task-list.system.spec.md#my-lists), [My tasks](../personal-task-list.system.spec.md#my-tasks), [My follow-ups](../personal-task-list.system.spec.md#my-follow-ups).

## Main success scenario

1. I return to my list after a break and see my saved progress. At the shop, I reopen Groceries after a phone call. Milk and bread are checked off. Apples, soap and coffee are still open.
   - **Illustrates:** [Resume a partly finished list](../requirements/resume-list.requirement.spec.md).
2. I choose an unfinished item. Apples are next on my way through the shop.
3. I put the apples in my basket and check them off. Groceries now shows the apples as complete.
   - **Illustrates:** [Complete](../concepts/task.concept.spec.md#complete).
4. I repeat from step 2 for the soap. The shop is out of coffee, so I stop. When I return, coffee is the only grocery still open.

## Extensions

### I checked off coffee by mistake

#### Condition

At step 1 I see coffee marked complete, but it’s missing from my basket.

#### Handling

1. I reopen coffee. It appears among my unfinished groceries and the other items keep their recorded progress. I continue at step 2.
   - **Illustrates:** [Reopen](../concepts/task.concept.spec.md#reopen).

### I come back to a task waiting for a reply

#### Condition

At step 2 the item I choose is waiting on someone else. For “Book the repair”, I’m waiting to hear from the plumber.

#### Handling

1. In Waiting I see which reply I expected and when I planned to follow up. I check my messages.
   - **Illustrates:** [Review a task that is waiting for a reply](../requirements/follow-up.requirement.spec.md).
2. I decide what to do with the repair based on what I learn.
   - **No reply yet.** I leave the repair in Waiting. If I choose a later day to check back, Waiting shows the new date.
   - **The plumber needs a photo.** I resume the task. It is back in Open, ready for me to send the photo.
   - **The repair is finished.** I verify the work and mark the task complete. I can find it in Completed.
   - **Illustrates:** [Update follow-up](../concepts/follow-up.concept.spec.md#update-follow-up), [Resume](../concepts/follow-up.concept.spec.md#resume), and [Complete](../concepts/task.concept.spec.md#complete).
3. With the repair accounted for, I can choose another item at step 2 of the main scenario or stop here.

### The list cannot record the decision

#### Condition

When I mark an item complete at step 3, or record a change to a waiting task, the list cannot save my decision.

#### Handling

1. The list tells me it could not save. When I reopen the list, I see the last saved state and can retry.
   - **Illustrates:** [Acknowledge after commit](../../app/specs/requirements/acknowledge-after-commit.requirement.spec.md).

## Success guarantees

When I come back, I can tell which items are complete, which I can act on, and which are waiting for someone else. Correcting one item preserves the progress on the others.

## Minimal guarantees

If the list cannot be read, it reports that failure. If someone uses an old form for an entry they have already deleted, the entry stays absent. [Resume a partly finished list](../requirements/resume-list.requirement.spec.md).

## Sequence

I can stop after any saved change. The next time I open the list, I see that change before choosing what to do next.
