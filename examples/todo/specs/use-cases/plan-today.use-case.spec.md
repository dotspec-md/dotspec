---
type: use-case-spec
---
# Choose errands for today

## Goal

Choose a manageable set of errands around the appointments already on my calendar.

## Primary actor

[List owner](../personal-task-list.system.spec.md#list-owner).

## Goal level

User task.

## System boundary

**Subject system:** [Personal task list](../personal-task-list.system.spec.md).

The owner maintains appointments outside the task list.

## Supports

[Decide what I can get done today](../jobs/plan-my-day.job.spec.md).

## Main success scenario

1. I capture “Return the library books” and “Mail the parcel” in Inbox.
2. I open Today and see my dentist appointment at 14:00. I have time to go to the library afterward.
   - **Illustrates:** [Read appointments alongside the plan](../requirements/appointments.requirement.spec.md).
3. I add the books to Today and file them in Errands. The parcel stays in Inbox. The books still appear in Today.
   - **Illustrates:** [File a task without changing its plan](../requirements/filing.requirement.spec.md).
4. The appointment runs late and I miss the library. The next morning I find the books among the suggestions and choose whether to try again.
   - **Illustrates:** [Keep Today an explicit choice](../requirements/day-plan.requirement.spec.md).

## Success guarantees

I can tell which errands I chose today, where each belongs, and what appointments I already have.

## Sequence

The owner can file an errand before or after adding it to Today. They can reopen Today whenever appointments change.

## Extensions

### The appointment changes

#### Condition

After step 3 the dentist moves the appointment to 15:30. The owner has to [decide what still fits](../jobs/plan-my-day.job.spec.md#less-time-deciding-what-still-fits).

#### Handling

1. The owner refreshes Today and sees the new appointment time alongside the selected library errand.
2. If the library visit no longer fits, the owner removes the books from Today. They remain open in Errands.
   - **Illustrates:** [Keep Today an explicit choice](../requirements/day-plan.requirement.spec.md).
