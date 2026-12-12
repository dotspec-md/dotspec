---
generated_by: dotspec
type: use-case-spec-report
source: "../../../../specs/use-cases/resolve-overdue.use-case.spec.md#decide-what-to-do-about-an-overdue-task"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Use cases](<../personal-task-list.system.spec-report.md#use-cases>)

# Decide what to do about an overdue task

## Goal

Deal with a missed deadline without losing sight of what I still owe.

## Primary actor

[List owner](<../personal-task-list.system.spec-report.md#list-owner>).

## Trigger

I return on Saturday. The books were due Friday and I still have them.

## Main success scenario

<!-- dotspec-doc {"type":"scenario-spec-report","documents":"../../../../specs/use-cases/resolve-overdue.use-case.spec.md#main-success-scenario"} -->

1. I see the overdue books in Upcoming. Today suggests them because the deadline has passed.
   - **Illustrates:** [When a task is due](<../rules/when-a-task-is-due.rule.spec-report.md>).
2. I choose them for Today. They stay overdue until I return them.
3. I return the books and mark the task complete. It leaves Today and Upcoming and remains in Errands.
   - **Illustrates:** [Choose and revise today’s tasks](<../requirements/choose-and-revise-today-s-tasks.requirement.spec-report.md>).

## Extensions

[I get an extension](<#i-get-an-extension>) · [I have to leave it for now](<#i-have-to-leave-it-for-now>)

### I get an extension

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/resolve-overdue.use-case.spec.md#i-get-an-extension"} -->

#### Condition

At step 2 the library renews the books.

#### Handling

1. I change the deadline to next Friday. Upcoming shows the revised date and the overdue cue clears.
   - **Illustrates:** [Set or change a task deadline](<../requirements/set-or-change-a-task-deadline.requirement.spec-report.md>).

### I have to leave it for now

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/resolve-overdue.use-case.spec.md#i-have-to-leave-it-for-now"} -->

#### Condition

At step 2 the library is closed.

#### Handling

1. I leave the task open. It remains overdue in Upcoming and available to choose on another day.

## Success guarantees

The list reflects whether the result is outstanding, due later or finished.

## Minimal guarantees

A rejected change preserves my last saved deadline and progress.

## Goal level

User task.

## System boundary

**Subject system:** [Personal task list](<../personal-task-list.system.spec-report.md>).

## Involves

[My deadlines](<../concept-uses/my-deadlines.concept-use.spec-report.md>), [My tasks](<../concept-uses/my-tasks.concept-use.spec-report.md>), [My day plan](<../concept-uses/my-day-plan.concept-use.spec-report.md>).

## Supports

[Decide what I can get done today](<../jobs/decide-what-i-can-get-done-today.job.spec-report.md>).

## Sequence

I can complete or revise an overdue task directly. Choosing it for Today is optional.

## Verification

- [Decide what to do about an overdue task](<../../../../tests/acceptance.py#L734>)

## Related specifications

**Feature**

- [Deadlines](<../features/deadlines.feature.spec-report.md>)

---

[View source](<../../../../specs/use-cases/resolve-overdue.use-case.spec.md#decide-what-to-do-about-an-overdue-task>)
