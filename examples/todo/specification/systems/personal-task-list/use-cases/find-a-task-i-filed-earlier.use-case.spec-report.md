---
generated_by: dotspec
type: use-case-spec-report
source: "../../../../specs/use-cases/find-task.use-case.spec.md#find-a-task-i-filed-earlier"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Use cases](<../personal-task-list.system.spec-report.md#use-cases>)

# Find a task I filed earlier

## Goal

Find the right task when I remember some words but have forgotten where I put it.

## Primary actor

[List owner](<../personal-task-list.system.spec-report.md#list-owner>).

## Trigger

I’m at the post office and want to know which parcel I still have to mail.

## Main success scenario

<!-- dotspec-doc {"type":"scenario-spec-report","documents":"../../../../specs/use-cases/find-task.use-case.spec.md#main-success-scenario"} -->

1. I search for “parcel”. I see two tasks named “Mail parcel”, one completed in Work and one open in Errands.
   - **Illustrates:** [Find tasks across lists](<../requirements/find-tasks-across-lists.requirement.spec-report.md>).
2. I identify the Errands task, mail that parcel and mark only that task complete.
3. I see the results for my original search again. Both tasks are now complete.

## Extensions

[I get no results](<#i-get-no-results>) · [The task has changed](<#the-task-has-changed>)

### I get no results

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/find-task.use-case.spec.md#i-get-no-results"} -->

#### Condition

At step 1 the words I remember don’t match any title.

#### Handling

1. The list shows that the search found no tasks. I try a shorter part of the title or browse the lists.

### The task has changed

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/find-task.use-case.spec.md#the-task-has-changed"} -->

#### Condition

At step 2 another tab has changed the task since I searched.

#### Handling

1. The list rejects the old action and lets me review the current task.
   - **Illustrates:** [Review the current task after a stale action](<../requirements/review-the-current-task-after-a-stale-action.requirement.spec-report.md>).

## Success guarantees

I know which task I found and can verify the result of any change I made.

## Minimal guarantees

Opening a result leaves the task in its home list. Changing one task leaves every other matching task intact.

## Goal level

User task.

## System boundary

**Subject system:** [Personal task list](<../personal-task-list.system.spec-report.md>).

## Involves

[My tasks](<../concept-uses/my-tasks.concept-use.spec-report.md>), [My lists](<../concept-uses/my-lists.concept-use.spec-report.md>).

## Supports

[Remember something for later](<../jobs/remember-something-for-later.job.spec-report.md>).

## Sequence

I can search before or after filing or completing a task. I can stop once I know its current state.

## Verification

- [Find a task I filed earlier](<../../../../tests/acceptance.py#L700>)

## Related specifications

**Feature**

- [Task search](<../features/task-search.feature.spec-report.md>)

---

[View source](<../../../../specs/use-cases/find-task.use-case.spec.md#find-a-task-i-filed-earlier>)
