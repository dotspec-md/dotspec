---
type: use-case-spec
verification:
  - name: Review and revise a plan after the dentist moves
    source: ../../tests/acceptance.py#verify_daily_plan
  - name: Choose the parcel and find the books again in desktop and narrow browser views
    source: ../../tests/browser_quality.py#adjust_plan
---
# Adjust my plan when the day changes

## Goal

Decide what still fits today after my available time changes.

## Primary actor

[List owner](../personal-task-list.system.spec.md#list-owner).

## Goal level

User task.

## System boundary

**Subject system:** [Personal task list](../personal-task-list.system.spec.md).

## Involves

[My day plan](../personal-task-list.system.spec.md#my-day-plan).

## Supports

[Decide what I can get done today](../jobs/plan-my-day.job.spec.md).

## Trigger

I have more or less time than I expected and need to [reconsider what fits](../jobs/plan-my-day.job.spec.md#less-time-deciding-what-still-fits).

## Preconditions

I have already made a plan for today.

## Main success scenario

1. At lunchtime the dentist moves my appointment to 15:30–16:30. After the calendar export updates, I reopen Today and see the new time alongside the library books I chose this morning.
   - **Illustrates:** [See appointments alongside today’s choices](../requirements/appointments.requirement.spec.md).
2. The library will be closed afterward. I take the books off today’s plan. They remain open in Errands and are still due Friday.
3. I can reach the post office before the appointment. I choose the parcel from Inbox and check Today again. My plan now shows the parcel alongside the updated time.
   - **Illustrates:** [Choose and revise today’s tasks](../requirements/day-plan.requirement.spec.md).

## Extensions

### My original plan still works

#### Condition

At step 2 I realize I can take the books back before the appointment.

#### Handling

1. I keep my selection. When I return to Today, the books are still on my plan.

### There is no time for another errand

#### Condition

At step 3 neither stop fits.

#### Handling

1. I leave the plan empty. Both errands remain open and available when I next make a plan.

### The page is from yesterday

#### Condition

At step 2 I try to change a plan I left open overnight.

#### Handling

1. The list asks me to refresh. I open Today for the new day and [make a fresh choice](plan-today.use-case.spec.md).
   - **Illustrates:** [Choose and revise today’s tasks](../requirements/day-plan.requirement.spec.md).

## Success guarantees

When I reopen Today, I can see the tasks I decided to keep or add. Any errand I took off today’s plan stays open in its list.

## Minimal guarantees

If one change fails, my earlier saved changes survive. A stale page leaves the new day’s choices intact.

## Sequence

I can add the parcel before or after removing the books. The list saves each choice separately under [the day-plan rule](../rules/day-plan.rule.spec.md).
