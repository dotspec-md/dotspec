---
type: use-case-spec
verification:
  - name: Review upcoming tasks
    source: ../../tests/acceptance.py#verify_deadlines
---
# Review upcoming tasks

## Goal

Work out which commitments need attention first over the next few days.

## Primary actor

[List owner](../personal-task-list.system.spec.md#list-owner).

## Goal level

User task.

## System boundary

**Subject system:** [Personal task list](../personal-task-list.system.spec.md).

## Involves

[My deadlines](../personal-task-list.system.spec.md#my-deadlines), [My follow-ups](../personal-task-list.system.spec.md#my-follow-ups), [My day plan](../personal-task-list.system.spec.md#my-day-plan).

## Supports

[Decide what I can get done today](../jobs/plan-my-day.job.spec.md).

## Trigger

The books are due Friday. I also have to call the plumber on Wednesday if I haven’t heard back.

## Main success scenario

1. I record Friday as the deadline for returning the library books.
   - **Illustrates:** [Set or change a task deadline](../requirements/deadline.requirement.spec.md).
2. I open Upcoming. The repair appears once, showing Wednesday’s check and Friday’s deadline. The books appear after it.
   - **Illustrates:** [Review dated tasks in order](../requirements/upcoming.requirement.spec.md).
3. I choose the books for Today. I can still see their Friday deadline in Upcoming.
   - **Illustrates:** [Choose and revise today’s tasks](../requirements/day-plan.requirement.spec.md).

## Extensions

### A date has passed

#### Condition

At step 2 the books are overdue.

#### Handling

1. I [decide what to do about the overdue task](resolve-overdue.use-case.spec.md) before returning to the other dates.

### Nothing is dated

#### Condition

At step 2 all remaining work has neither a deadline nor an outstanding reply.

#### Handling

1. Upcoming is empty. I can still review the unfinished tasks in my lists.

## Success guarantees

I know which check or deadline comes next and can choose what to take on today.

## Minimal guarantees

Reviewing dates leaves deadlines, check-back days and choices intact until I change them.

## Sequence

I can review the dates before or after making a plan. The earliest active date determines each task’s position in [Upcoming](../requirements/upcoming.requirement.spec.md).
