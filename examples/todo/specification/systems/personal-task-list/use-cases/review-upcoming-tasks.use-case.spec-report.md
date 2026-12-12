---
generated_by: dotspec
type: use-case-spec-report
source: "../../../../specs/use-cases/review-upcoming.use-case.spec.md#review-upcoming-tasks"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Use cases](<../personal-task-list.system.spec-report.md#use-cases>)

# Review upcoming tasks

## Goal

Work out which commitments need attention first over the next few days.

## Primary actor

[List owner](<../personal-task-list.system.spec-report.md#list-owner>).

## Trigger

The books are due Friday. I also have to call the plumber on Wednesday if I haven’t heard back.

## Main success scenario

<!-- dotspec-doc {"type":"scenario-spec-report","documents":"../../../../specs/use-cases/review-upcoming.use-case.spec.md#main-success-scenario"} -->

1. I record Friday as the deadline for returning the library books.
   - **Illustrates:** [Set or change a task deadline](<../requirements/set-or-change-a-task-deadline.requirement.spec-report.md>).
2. I open Upcoming. The repair appears once, showing Wednesday’s check and Friday’s deadline. The books appear after it.
   - **Illustrates:** [Review dated tasks in order](<../requirements/review-dated-tasks-in-order.requirement.spec-report.md>).
3. I choose the books for Today. I can still see their Friday deadline in Upcoming.
   - **Illustrates:** [Choose and revise today’s tasks](<../requirements/choose-and-revise-today-s-tasks.requirement.spec-report.md>).

## Extensions

[A date has passed](<#a-date-has-passed>) · [Nothing is dated](<#nothing-is-dated>)

### A date has passed

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/review-upcoming.use-case.spec.md#a-date-has-passed"} -->

#### Condition

At step 2 the books are overdue.

#### Handling

1. I [decide what to do about the overdue task](<decide-what-to-do-about-an-overdue-task.use-case.spec-report.md>) before returning to the other dates.

### Nothing is dated

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/review-upcoming.use-case.spec.md#nothing-is-dated"} -->

#### Condition

At step 2 all remaining work has neither a deadline nor an outstanding reply.

#### Handling

1. Upcoming is empty. I can still review the unfinished tasks in my lists.

## Success guarantees

I know which check or deadline comes next and can choose what to take on today.

## Minimal guarantees

Reviewing dates leaves deadlines, check-back days and choices intact until I change them.

## Goal level

User task.

## System boundary

**Subject system:** [Personal task list](<../personal-task-list.system.spec-report.md>).

## Involves

[My deadlines](<../concept-uses/my-deadlines.concept-use.spec-report.md>), [My follow-ups](<../concept-uses/my-follow-ups.concept-use.spec-report.md>), [My day plan](<../concept-uses/my-day-plan.concept-use.spec-report.md>).

## Supports

[Decide what I can get done today](<../jobs/decide-what-i-can-get-done-today.job.spec-report.md>).

## Sequence

I can review the dates before or after making a plan. The earliest active date determines each task’s position in [Upcoming](<../requirements/review-dated-tasks-in-order.requirement.spec-report.md>).

## Verification

- [Review upcoming tasks](<../../../../tests/acceptance.py#L734>)

## Related specifications

**Feature**

- [Deadlines](<../features/deadlines.feature.spec-report.md>)

---

[View source](<../../../../specs/use-cases/review-upcoming.use-case.spec.md#review-upcoming-tasks>)
