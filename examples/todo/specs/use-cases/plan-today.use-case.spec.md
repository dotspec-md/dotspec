---
type: use-case-spec
verification:
  - name: Choose errands around an appointment
    source: ../../tests/acceptance.py#verify_daily_plan
---
# Plan my day

## Goal

Choose a realistic set of things to take on today and leave the rest where I can find them.

## Primary actor

[List owner](../personal-task-list.system.spec.md#list-owner).

## Goal level

User task.

## System boundary

**Subject system:** [Personal task list](../personal-task-list.system.spec.md).

## Involves

[My day plan](../personal-task-list.system.spec.md#my-day-plan), [My lists](../personal-task-list.system.spec.md#my-lists) and [My deadlines](../personal-task-list.system.spec.md#my-deadlines).

## Supports

[Decide what I can get done today](../jobs/plan-my-day.job.spec.md).

## Trigger

At breakfast on Wednesday I have time for one stop around my dentist appointment. The books are due Friday and the parcel can wait.

## Main success scenario

1. I open Today. I see the dentist from 14:00 to 15:00 and what I have already chosen for today.
   - **Illustrates:** [See appointments alongside today’s choices](../requirements/appointments.requirement.spec.md).
2. I look through the other unfinished tasks I can choose, including the library books in Errands and the return parcel in Inbox. The library is near the dentist, so I choose the books for today.
3. I review my plan. It contains the books. The parcel is still open in Inbox for another day. I’m ready to get on with my morning.
   - **Illustrates:** [Choose and revise today’s tasks](../requirements/day-plan.requirement.spec.md) and [Recognize today’s commitments](../requirements/recognize-plan.requirement.spec.md).

## Extensions

### I come back after missing the library

#### Condition

At step 1, I am starting a new local day. I had chosen the books on an earlier day and never returned them.

#### Handling

1. Today suggests the books. I can choose them again if there is time, or leave them open in Errands.
   - **Illustrates:** [Resurface unfinished work for a fresh decision](../requirements/resurface.requirement.spec.md).

### I want to check a reply first

#### Condition

At step 1 I notice that Today suggests the repair because it’s time to call the plumber.

#### Handling

1. I [check for the reply](review-reply.use-case.spec.md). If I still need to call, I can choose the repair for Today while I’m waiting. I continue at step 2.
   - **Illustrates:** [What needs attention today](../rules/attention.rule.spec.md).

### My appointments are unavailable

#### Condition

At step 1 the configured calendar cannot be read.

#### Handling

1. Today tells me the calendar is unavailable. I can check the appointment elsewhere and still choose my errands.
   - **Illustrates:** [See appointments alongside today’s choices](../requirements/appointments.requirement.spec.md).

## Success guarantees

I know what I chose and what I left for later. Neither errand has to be finished for my plan to be ready.

## Minimal guarantees

If a choice fails, my previous selections and the tasks in their home lists survive. An unavailable calendar leaves the plan usable.

## Sequence

I can review appointments, suggestions and other tasks in any order. A suggestion joins my plan only after [I choose it for the current day](../rules/day-plan.rule.spec.md).

## Related specifications

If my available time changes later, I can [adjust my plan](adjust-plan.use-case.spec.md).
