---
generated_by: dotspec
type: use-case-spec-report
source: "../../specs/use-cases/plan-today.use-case.spec.md#choose-errands-for-today"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Use cases](<../personal-task-list.system.spec-report.md#use-cases>)

# Choose errands for today

## Goal

Choose a manageable set of errands around the appointments already on my calendar.

## Primary actor

[List owner](<../personal-task-list.system.spec-report.md#list-owner>).

## Main success scenario

<!-- dotspec-doc {"type":"scenario-spec-report","documents":"../../specs/use-cases/plan-today.use-case.spec.md#main-success-scenario"} -->

1. I capture “Return the library books” and “Mail the parcel” in Inbox.
2. I open Today and see my dentist appointment at 14:00. I have time to go to the library afterward.
   - **Illustrates:** [Read appointments alongside the plan](<../requirements/read-appointments-alongside-the-plan.requirement.spec-report.md>).
3. I add the books to Today and file them in Errands. The parcel stays in Inbox. The books still appear in Today.
   - **Illustrates:** [File a task without changing its plan](<../requirements/file-a-task-without-changing-its-plan.requirement.spec-report.md>).
4. The appointment runs late and I miss the library. The next morning I find the books among the suggestions and choose whether to try again.
   - **Illustrates:** [Keep Today an explicit choice](<../requirements/keep-today-an-explicit-choice.requirement.spec-report.md>).

## Extensions

### The appointment changes

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../specs/use-cases/plan-today.use-case.spec.md#the-appointment-changes"} -->

#### Condition

After step 3 the dentist moves the appointment to 15:30. The owner has to [decide what still fits](<../jobs/decide-what-i-can-get-done-today.job.spec-report.md#less-time-deciding-what-still-fits>).

#### Handling

1. The owner refreshes Today and sees the new appointment time alongside the selected library errand.
2. If the library visit no longer fits, the owner removes the books from Today. They remain open in Errands.
   - **Illustrates:** [Keep Today an explicit choice](<../requirements/keep-today-an-explicit-choice.requirement.spec-report.md>).

## Success guarantees

I can tell which errands I chose today, where each belongs, and what appointments I already have.

## Goal level

User task.

## System boundary

**Subject system:** [Personal task list](<../personal-task-list.system.spec-report.md>).

The owner maintains appointments outside the task list.

## Supports

[Decide what I can get done today](<../jobs/decide-what-i-can-get-done-today.job.spec-report.md>).

## Sequence

The owner can file an errand before or after adding it to Today. They can reopen Today whenever appointments change.

## Related specifications

**Feature**

- [Plan my day](<../features/plan-my-day.feature.spec-report.md>)

---

[View source](<../../specs/use-cases/plan-today.use-case.spec.md#choose-errands-for-today>)
