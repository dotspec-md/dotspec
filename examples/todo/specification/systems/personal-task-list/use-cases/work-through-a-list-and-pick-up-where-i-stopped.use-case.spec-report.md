---
generated_by: dotspec
type: use-case-spec-report
source: "../../../../specs/use-cases/work-through-list.use-case.spec.md#work-through-a-list-and-pick-up-where-i-stopped"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Use cases](<../personal-task-list.system.spec-report.md#use-cases>)

# Work through a list and pick up where I stopped

## Goal

See which items I’ve finished and carry on with the ones that remain after an interruption.

## Primary actor

[List owner](<../personal-task-list.system.spec-report.md#list-owner>).

## Trigger

I return to the shop floor after a call. I need to know what is still missing from my basket.

## Main success scenario

<!-- dotspec-doc {"type":"scenario-spec-report","documents":"../../../../specs/use-cases/work-through-list.use-case.spec.md#main-success-scenario"} -->

1. I return to my list after a break and see my saved progress. At the shop, I reopen Groceries after a phone call. Milk and bread are checked off. Apples, soap and coffee are still open.
   - **Illustrates:** [Resume a partly finished list](<../requirements/resume-a-partly-finished-list.requirement.spec-report.md>).
2. I choose an unfinished item. Apples are next on my way through the shop.
3. I put the apples in my basket and check them off. Groceries now shows the apples as complete.
   - **Illustrates:** [Complete](<../concepts/task.concept.spec-report.md#complete>).
4. I repeat from step 2 for the soap. The shop is out of coffee, so I stop. When I return, coffee is the only grocery still open.

## Extensions

[I checked off coffee by mistake](<#i-checked-off-coffee-by-mistake>) · [I made a change in another tab](<#i-made-a-change-in-another-tab>) · [The list cannot record the decision](<#the-list-cannot-record-the-decision>)

### I checked off coffee by mistake

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/work-through-list.use-case.spec.md#i-checked-off-coffee-by-mistake"} -->

#### Condition

At step 1 I see coffee marked complete, but it’s missing from my basket.

#### Handling

1. I reopen coffee. It appears among my unfinished groceries and the other items keep their recorded progress. I continue at step 2.
   - **Illustrates:** [Reopen](<../concepts/task.concept.spec-report.md#reopen>).

### I made a change in another tab

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/work-through-list.use-case.spec.md#i-made-a-change-in-another-tab"} -->

#### Condition

At step 3 the item has changed since I opened Groceries.

#### Handling

1. The list rejects the old action and leads me back to the current item. I review it before deciding what to do.
   - **Illustrates:** [Review the current task after a stale action](<../requirements/review-the-current-task-after-a-stale-action.requirement.spec-report.md>).

### The list cannot record the decision

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/work-through-list.use-case.spec.md#the-list-cannot-record-the-decision"} -->

#### Condition

At step 3 the list cannot save my decision.

#### Handling

1. The list tells me it could not save. When I reopen the list, I see the last saved state and can retry.
   - **Illustrates:** [Acknowledge after commit](<../components/task-application/requirements/acknowledge-after-commit.requirement.spec-report.md>).

## Success guarantees

When I come back, I can tell which groceries I already have and what I still need. Correcting one item preserves the progress on the others.

## Minimal guarantees

If the list cannot be read, it reports that failure. If someone uses an old form for an entry they have already deleted, the entry stays absent. [Resume a partly finished list](<../requirements/resume-a-partly-finished-list.requirement.spec-report.md>).

## Goal level

User task.

## System boundary

**Subject system:** [Personal task list](<../personal-task-list.system.spec-report.md>).

## Supports

[Pick up where I left off](<../jobs/pick-up-where-i-left-off.job.spec-report.md>).

## Involves

[My lists](<../concept-uses/my-lists.concept-use.spec-report.md>) and [My tasks](<../concept-uses/my-tasks.concept-use.spec-report.md>).

## Sequence

I can stop after any saved change. The next time I open the list, I see that change before choosing what to do next.

## Verification

- [Resume a grocery trip and correct an item](<../../../../tests/acceptance.py#L467>)
- [Recover the last saved state after a failed change](<../../../../tests/acceptance.py#L539>)

## Related specifications

**Feature**

- [Task completion](<../features/task-completion.feature.spec-report.md>)

---

[View source](<../../../../specs/use-cases/work-through-list.use-case.spec.md#work-through-a-list-and-pick-up-where-i-stopped>)
