---
generated_by: dotspec
type: use-case-spec-report
source: "../../../../specs/use-cases/plan-today.use-case.spec.md#plan-my-day"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Use cases](<../personal-task-list.system.spec-report.md#use-cases>)

# Plan my day

## Goal

Choose a realistic set of things to take on today and leave the rest where I can find them.

## Primary actor

[List owner](<../personal-task-list.system.spec-report.md#list-owner>).

## Trigger

At breakfast on Wednesday I have time for one stop around my dentist appointment. The books are due Friday and the parcel can wait.

## Main success scenario

<!-- dotspec-doc {"type":"scenario-spec-report","documents":"../../../../specs/use-cases/plan-today.use-case.spec.md#main-success-scenario"} -->

1. I open Today. I see the dentist from 14:00 to 15:00 and what I have already chosen for today.
   - **Illustrates:** [See appointments alongside today’s choices](<../requirements/see-appointments-alongside-today-s-choices.requirement.spec-report.md>).
2. I look through the other unfinished tasks I can choose, including the library books in Errands and the return parcel in Inbox. The library is near the dentist, so I choose the books for today.
3. I review my plan. It contains the books. The parcel is still open in Inbox for another day. I’m ready to get on with my morning.
   - **Illustrates:** [Choose and revise today’s tasks](<../requirements/choose-and-revise-today-s-tasks.requirement.spec-report.md>) and [Recognize today’s commitments](<../requirements/recognize-today-s-commitments.requirement.spec-report.md>).

## Extensions

[I come back after missing the library](<#i-come-back-after-missing-the-library>) · [I want to check a reply first](<#i-want-to-check-a-reply-first>) · [My appointments are unavailable](<#my-appointments-are-unavailable>)

### I come back after missing the library

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/plan-today.use-case.spec.md#i-come-back-after-missing-the-library"} -->

#### Condition

At step 1, I am starting a new local day. I had chosen the books on an earlier day and never returned them.

#### Handling

1. Today suggests the books. I can choose them again if there is time, or leave them open in Errands.
   - **Illustrates:** [Resurface unfinished work for a fresh decision](<../requirements/resurface-unfinished-work-for-a-fresh-decision.requirement.spec-report.md>).

### I want to check a reply first

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/plan-today.use-case.spec.md#i-want-to-check-a-reply-first"} -->

#### Condition

At step 1 I notice that Today suggests the repair because it’s time to call the plumber.

#### Handling

1. I [check for the reply](<follow-up-on-an-expected-reply.use-case.spec-report.md>). If I still need to call, I can choose the repair for Today while I’m waiting. I continue at step 2.
   - **Illustrates:** [What needs attention today](<../rules/what-needs-attention-today.rule.spec-report.md>).

### My appointments are unavailable

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/plan-today.use-case.spec.md#my-appointments-are-unavailable"} -->

#### Condition

At step 1 the configured calendar cannot be read.

#### Handling

1. Today tells me the calendar is unavailable. I can check the appointment elsewhere and still choose my errands.
   - **Illustrates:** [See appointments alongside today’s choices](<../requirements/see-appointments-alongside-today-s-choices.requirement.spec-report.md>).

## Success guarantees

I know what I chose and what I left for later. Neither errand has to be finished for my plan to be ready.

## Minimal guarantees

If a choice fails, my previous selections and the tasks in their home lists survive. An unavailable calendar leaves the plan usable.

## Goal level

User task.

## System boundary

**Subject system:** [Personal task list](<../personal-task-list.system.spec-report.md>).

## Involves

[My day plan](<../concept-uses/my-day-plan.concept-use.spec-report.md>), [My lists](<../concept-uses/my-lists.concept-use.spec-report.md>) and [My deadlines](<../concept-uses/my-deadlines.concept-use.spec-report.md>).

## Supports

[Decide what I can get done today](<../jobs/decide-what-i-can-get-done-today.job.spec-report.md>).

## Sequence

I can review appointments, suggestions and other tasks in any order. A suggestion joins my plan only after [I choose it for the current day](<../rules/the-owner-chooses-the-day-s-plan.rule.spec-report.md>).

## Related specifications

If my available time changes later, I can [adjust my plan](<adjust-my-plan-when-the-day-changes.use-case.spec-report.md>).

**Feature**

- [Today’s plan](<../features/today-s-plan.feature.spec-report.md>)

## Verification

- [Choose errands around an appointment](<../../../../tests/acceptance.py#L335>)

---

[View source](<../../../../specs/use-cases/plan-today.use-case.spec.md#plan-my-day>)
