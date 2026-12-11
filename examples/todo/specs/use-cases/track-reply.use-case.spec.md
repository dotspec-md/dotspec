---
type: use-case-spec
verification:
  - name: Record a reply I’m waiting for
    source: ../../tests/acceptance.py#verify_waiting
---
# Record a reply I’m waiting for

## Goal

Put a task aside until I hear back or it is time to follow up.

## Primary actor

[List owner](../personal-task-list.system.spec.md#list-owner).

## Goal level

User task.

## System boundary

**Subject system:** [Personal task list](../personal-task-list.system.spec.md).

## Involves

[My tasks](../personal-task-list.system.spec.md#my-tasks), [My follow-ups](../personal-task-list.system.spec.md#my-follow-ups), [My deadlines](../personal-task-list.system.spec.md#my-deadlines).

## Supports

[Pick up where I left off](../jobs/pick-up-work.job.spec.md).

## Trigger

On Monday I ask the plumber for a visit time. I’ve promised my guest a working sink by Friday.

## Main success scenario

1. I find “Fix the guest sink” in Home. Its deadline is Friday.
2. I record that I’m waiting for the plumber’s visit time and want to check back on Wednesday.
3. Waiting shows the repair with the expected reply and Wednesday marked Upcoming. The repair is still due Friday.
   - **Illustrates:** [Record an expected reply and check-back day](../requirements/wait.requirement.spec.md).

## Extensions

### I forget the check-back day

#### Condition

At step 2 I enter the expected reply and leave the date blank.

#### Handling

1. The form asks for the date and keeps the reply I entered. I can supply Wednesday and try again.
   - **Illustrates:** [Correct an invalid entry without losing the draft](../requirements/correction.requirement.spec.md).

### I meant to check yesterday

#### Condition

At step 2 my intended follow-up day has already passed.

#### Handling

1. I enter that day. Waiting shows that I should [check for the reply](review-reply.use-case.spec.md) now.

## Success guarantees

I can close the list knowing which reply I’m waiting for and when I want to check back.

## Minimal guarantees

If the list rejects my change, the task keeps its previous state and deadline.

## Sequence

I can set a deadline before or after starting the wait. The list needs both an expected reply and a day to [start the follow-up](../concepts/follow-up.concept.spec.md#wait-for-reply).
