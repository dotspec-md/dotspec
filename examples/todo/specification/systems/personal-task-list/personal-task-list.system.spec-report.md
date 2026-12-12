---
generated_by: dotspec
type: system-spec-report
source: "../../../specs/personal-task-list.system.spec.md#personal-task-list"
---
# Personal task list

A personal task list for choosing what fits today and keeping track of everything left for later.

<details>
<summary>On this page</summary>

**Context**\
[Purpose](<#purpose>) · [Overview](<#overview>) · [Goals](<#goals>) · [Stakeholders](<#stakeholders>) · [Jobs](<#jobs>)\
[Scope](<#scope>) · [Domains](<#domains>) · [Environment](<#environment>) · [Assumptions](<#assumptions>) · [Rules](<#rules>)

**Functionality**\
[Features](<#features>) · [Use cases](<#use-cases>)

**Requirements**\
[Requirements](<#requirements>) · [Quality Attributes](<#quality-attributes>)

**Design**\
[Concepts](<#concepts>) · [Synchronizations](<#synchronizations>) · [Architecture](<#architecture>) · [Contracts](<#contracts>)

[Verification](<#verification>)

</details>

<details>
<summary>Browse specifications</summary>

- [Domains](<domains.md>)
- [Specifications](<specifications.md>)

</details>

## Purpose

Help one person remember what needs doing, plan a realistic day and pick up unfinished work.

## Overview

At breakfast I remember the library books and the parcel I need to mail. The books are due Friday. I’ll return them on Wednesday after my dentist appointment. At lunch the dentist moves the visit. The library will be closed by the time I get there, so I switch to the parcel. When I open Errands, the books are still due Friday. [Plan my day](<use-cases/plan-my-day.use-case.spec-report.md>).

I’ve also promised my guest a working sink by Friday. I’m waiting for a visit time from the plumber. I chose Wednesday to check back, so Today suggests a call. I can follow up now, change the day to check again or finish the task when the sink works. [Follow up on an expected reply](<use-cases/follow-up-on-an-expected-reply.use-case.spec-report.md>).

## Goals

- [Make tasks easy to capture and find again](<goals.md#make-tasks-easy-to-capture-and-find-again>) — The owner can put a task down while it is fresh, organize it later and find it again even if they forget which list they chose.

- [Help me make a realistic plan for today](<goals.md#help-me-make-a-realistic-plan-for-today>) — The owner can weigh deadlines and replies against time already spoken for, choose what fits and revise those choices when the day changes.

- [Reduce the effort of figuring out what still needs attention](<goals.md#reduce-the-effort-of-figuring-out-what-still-needs-attention>) — After a break the owner can tell what is finished, what is due, which tasks they can act on and which replies they are waiting for.

## Stakeholders

### List owner

<!-- dotspec-doc {"type":"system-stakeholder-role-spec-report","documents":"../../../specs/personal-task-list.system.spec.md#list-owner"} -->

The person fitting tasks around the rest of their day decides what matters today, what can wait, and when something is finished. They rely on the list to remember the tasks they set aside.

## Jobs

- [Decide what I can get done today](<jobs/decide-what-i-can-get-done-today.job.spec-report.md>) — Choose what matters and fits in the time I have today. …
- [Pick up where I left off](<jobs/pick-up-where-i-left-off.job.spec-report.md>) — After a break, work out what I finished, what I can act on, and what I’m waiting for. …
- [Remember something for later](<jobs/remember-something-for-later.job.spec-report.md>) — Put something I need to do somewhere I’ll find it again, so I can go back to what I was doing. …

## Scope

One person uses the list on one computer to capture tasks, choose work for the current day and pick up unfinished work. A title is enough to capture a task in Inbox. Tasks can also go directly into named lists. The owner can search across lists, correct mistakes and return to completed work.

Today shows [chosen tasks](<rules/the-owner-chooses-the-day-s-plan.rule.spec-report.md>), [suggestions](<rules/what-needs-attention-today.rule.spec-report.md>) and appointments from the owner’s calendar. Upcoming brings together unfinished tasks with deadlines and replies to check. The owner decides what fits, interprets replies received elsewhere and marks work finished.

### Out of scope

- Scheduling work into future time slots, repeating tasks and sending reminders.
- Creating or editing appointments and reading messages.
- Sharing lists, syncing devices and recovering a lost database.

## Domains

### [Daily planning](<domains/daily-planning.domain.spec-report.md>) · Core

<!-- dotspec-doc {"type":"domain-assessment-spec-report","documents":"../../../specs/personal-task-list.system.spec.md#daily-planning"} -->

Choosing which unfinished tasks to take on today, given the appointments already on the calendar and the work that might need attention.

The planner earns its place by explaining what needs attention while leaving the owner free to choose what fits today. [Help me make a realistic plan for today](<goals.md#help-me-make-a-realistic-plan-for-today>) · [Reduce the effort of figuring out what still needs attention](<goals.md#reduce-the-effort-of-figuring-out-what-still-needs-attention>).

The owner chooses which suggestions to add to the day’s plan.

### [Task lists](<domains/task-lists.domain.spec-report.md>) · Supporting

<!-- dotspec-doc {"type":"domain-assessment-spec-report","documents":"../../../specs/personal-task-list.system.spec.md#task-lists"} -->

Capturing work, keeping it in a place the owner can find, and remembering its progress, deadlines and outstanding replies.

The planner needs a lasting record of each task, where to find it, what is due and whether the owner can act or is waiting for a reply.

### [Calendaring](<domains/calendaring.domain.spec-report.md>) · Generic

<!-- dotspec-doc {"type":"domain-assessment-spec-report","documents":"../../../specs/personal-task-list.system.spec.md#calendaring"} -->

Keeping a schedule of appointments, including the day and time someone has agreed to be somewhere.

The owner’s existing calendar supplies the appointments that constrain the day. Appointments are scheduled and edited there.

## Environment

The computer serving the list supplies the [local day](<domains/daily-planning.domain.spec-report.md#local-day>). When the owner opens or refreshes Today, the list evaluates the plan for that day and reads the optional [appointment schedule](<interfaces/appointment-schedule.interface.spec-report.md>). The calendar owner or their calendar tool must update the export for a changed visit to appear. If the export cannot be read, the owner can still use the plan and distinguish the failure from a day with no appointments. [See appointments alongside today’s choices](<requirements/see-appointments-alongside-today-s-choices.requirement.spec-report.md>).

The owner learns about commitments and replies outside the app. The library sets the return date. A reply can arrive while the list is closed. The owner records the [deadline](<domains/task-lists.domain.spec-report.md#deadline>) for the result and, when waiting, a [follow-up day](<domains/task-lists.domain.spec-report.md#follow-up-day>) for checking back.

## Assumptions

- [The owner returns to the same saved list](<assumptions.md#the-owner-returns-to-the-same-saved-list>) — The person returns to the same writable database file.

## Rules

- [Check for a reply from the chosen follow-up day onward](<rules/check-for-a-reply-from-the-chosen-follow-up-day-onward.rule.spec-report.md>) — An expected reply is due for follow-up on the chosen day and each day afterward while the owner is still waiting.
- [Keep completed tasks until the owner removes them](<rules/keep-completed-tasks-until-the-owner-removes-them.rule.spec-report.md>) — A completed task must stay on the person's list until they delete it.
- [The owner chooses the day’s plan](<rules/the-owner-chooses-the-day-s-plan.rule.spec-report.md>) — A task belongs to a day’s plan only while it is unfinished and the owner has chosen it for that local day. …
- [What needs attention today](<rules/what-needs-attention-today.rule.spec-report.md>) — An unfinished task the owner chose for today belongs in the plan. …
- [When a task is due](<rules/when-a-task-is-due.rule.spec-report.md>) — An unfinished task is due on the local day of its current deadline and overdue whenever that deadline is in the past.

### Linked

- [Follow-up decision table](<rules/check-for-a-reply-from-the-chosen-follow-up-day-onward.rule.sources.md#follow-up-decision-table>)
- [Today decision table](<rules/what-needs-attention-today.rule.sources.md#today-decision-table>)

## Features

- [Deadlines](<features/deadlines.feature.spec-report.md>) — Set due dates and review upcoming and overdue work alongside replies to check.
- [Follow-ups](<features/follow-ups.feature.spec-report.md>) — Record the reply I expect, choose when to check back and see which replies need attention.
- [Inbox and lists](<features/inbox-and-lists.feature.spec-report.md>) — Review tasks in Inbox, create and rename lists, and move tasks between them without losing progress.
- [Quick capture](<features/quick-capture.feature.spec-report.md>) — Save a task with just a title from any task view.
- [Task completion](<features/task-completion.feature.spec-report.md>) — Check off tasks, review completed work and reopen a task checked off by mistake.
- [Task search](<features/task-search.feature.spec-report.md>) — Find open, waiting and completed tasks across lists by part of their title.
- [Today’s plan](<features/today-s-plan.feature.spec-report.md>) — Consider appointments, deadlines and replies, then choose what fits the day.

## Use cases

- [Adjust my plan when the day changes](<use-cases/adjust-my-plan-when-the-day-changes.use-case.spec-report.md>) — Decide what still fits today after my available time changes.
- [Capture a task before I forget](<use-cases/capture-a-task-before-i-forget.use-case.spec-report.md>) — Put an errand down so I can get back to what I was doing.
- [Decide what to do about an overdue task](<use-cases/decide-what-to-do-about-an-overdue-task.use-case.spec-report.md>) — Deal with a missed deadline without losing sight of what I still owe.
- [Find a task I filed earlier](<use-cases/find-a-task-i-filed-earlier.use-case.spec-report.md>) — Find the right task when I remember some words but have forgotten where I put it.
- [Follow up on an expected reply](<use-cases/follow-up-on-an-expected-reply.use-case.spec-report.md>) — Decide who has the next action after I’ve been waiting for a reply.
- [Organize a list](<use-cases/organize-a-list.use-case.spec-report.md>) — Give errands I expect to do together a place I can return to.
- [Plan my day](<use-cases/plan-my-day.use-case.spec-report.md>) — Choose a realistic set of things to take on today and leave the rest where I can find them.
- [Record a reply I’m waiting for](<use-cases/record-a-reply-i-m-waiting-for.use-case.spec-report.md>) — Put a task aside until I hear back or it is time to follow up.
- [Review upcoming tasks](<use-cases/review-upcoming-tasks.use-case.spec-report.md>) — Work out which commitments need attention first over the next few days.
- [Sort out the tasks I’ve collected](<use-cases/sort-out-the-tasks-i-ve-collected.use-case.spec-report.md>) — Make sense of the things I jotted down so I can find the ones worth doing.
- [Work through a list and pick up where I stopped](<use-cases/work-through-a-list-and-pick-up-where-i-stopped.use-case.spec-report.md>) — See which items I’ve finished and carry on with the ones that remain after an interruption.

### Linked

- [Returning to errands between visits](<../../../specs/return-to-errands.feature>)

## Requirements

- [Acknowledge after commit](<components/task-application/requirements/acknowledge-after-commit.requirement.spec-report.md>) — The task application must record each change in a single commit to the local database and acknowledge it to the browser only after that commit succeeds.
- [Capture a task and open Today promptly](<requirements/capture-a-task-and-open-today-promptly.requirement.spec-report.md>) — On the reference local workload, Inbox must show an acknowledged title and Today must become usable within their respective response-time budgets.
- [Capture a task with just a title](<requirements/capture-a-task-with-just-a-title.requirement.spec-report.md>) — A nonblank title must suffice to save one unfinished task from any task view. …
- [Choose and revise today’s tasks](<requirements/choose-and-revise-today-s-tasks.requirement.spec-report.md>) — On Today, the day’s plan must contain only the unfinished tasks the owner chose for the current local day. …
- [Correct an invalid entry without losing the draft](<requirements/correct-an-invalid-entry-without-losing-the-draft.requirement.spec-report.md>) — When a task or list form rejects invalid input, the owner must be able to correct it in the same view. …
- [Create and rename a list](<requirements/create-and-rename-a-list.requirement.spec-report.md>) — The owner must be able to create an empty named list and rename it without changing its members or their progress. …
- [Distinguish an empty day from an unavailable calendar](<components/appointment-reader/requirements/distinguish-an-empty-day-from-an-unavailable-calendar.requirement.spec-report.md>) — For a configured calendar the reader must return either the requested day’s appointments in local time order or a read error. …
- [File a task without losing its progress](<requirements/file-a-task-without-losing-its-progress.requirement.spec-report.md>) — Each task must have one home list. Filing a task elsewhere must preserve its identity, completion state, deadline, active follow-up and selection for Today.
- [Find tasks across lists](<requirements/find-tasks-across-lists.requirement.spec-report.md>) — The owner must be able to find each task by any nonempty part of its title across all lists and states, ignoring letter case and surrounding spaces in the query. …
- [Identify and change a task by keyboard](<requirements/identify-and-change-a-task-by-keyboard.requirement.spec-report.md>) — The owner must be able to capture a task, choose it for Today, remove it from Today, and locate it again in Inbox using a keyboard. …
- [Keep a task’s identity and progress when filing](<components/task-lists/requirements/keep-a-task-s-identity-and-progress-when-filing.requirement.spec-report.md>) — Moving a task must change only its home list and preserve its identity, progress, deadline and outstanding reply.
- [Offer each candidate once](<components/daily-planner/requirements/offer-each-candidate-once.requirement.spec-report.md>) — An unfinished task chosen for the current day must appear once in the plan. …
- [Preserve tasks across restart](<requirements/preserve-tasks-across-restart.requirement.spec-report.md>) — After the service acknowledges a change, stopping and restarting it on the same database must preserve each surviving entry’s identity, title and state. …
- [Recognize today’s commitments](<requirements/recognize-today-s-commitments.requirement.spec-report.md>) — On Today the owner must be able to identify the tasks they chose, suggestions they have yet to choose, and the start and end of appointments. …
- [Record an expected reply and check-back day](<requirements/record-an-expected-reply-and-check-back-day.requirement.spec-report.md>) — When the owner records an expected reply and a valid check-back day on an open task, it must move to Waiting with both details. …
- [Resume a partly finished list](<requirements/resume-a-partly-finished-list.requirement.spec-report.md>) — When the owner returns to a partly finished list, it must show which items are complete and which still need attention. …
- [Resurface unfinished work for a fresh decision](<requirements/resurface-unfinished-work-for-a-fresh-decision.requirement.spec-report.md>) — Whenever the owner opens Today, the list must offer each eligible task once with the reason determined by What needs attention today. …
- [Review a task that is waiting for a reply](<requirements/review-a-task-that-is-waiting-for-a-reply.requirement.spec-report.md>) — Each time the owner opens or refreshes Waiting, the list must show each waiting entry’s expected reply, recorded follow-up date and whether follow-up is due under the follow-up policy.
- [Review dated tasks in order](<requirements/review-dated-tasks-in-order.requirement.spec-report.md>) — Upcoming must show each unfinished task with a deadline or an outstanding reply once, ordered by its earliest active date. …
- [Review the current task after a stale action](<requirements/review-the-current-task-after-a-stale-action.requirement.spec-report.md>) — When the owner submits an action on an earlier revision of a task, the list must reject the action and preserve the current decision. …
- [See appointments alongside today’s choices](<requirements/see-appointments-alongside-today-s-choices.requirement.spec-report.md>) — When a calendar is configured, Today must show the start, end and title of each appointment on the local day in start-time order. …
- [Set or change a task deadline](<requirements/set-or-change-a-task-deadline.requirement.spec-report.md>) — The owner must be able to record, change or clear a deadline on an unfinished task independently of its home, daily selection and any expected reply.

### Linked

- [Calendar dates accepted for follow-up](<features/follow-ups.feature.sources.md#calendar-dates-accepted-for-follow-up>)
- [Saved follow-up dates across time zones](<quality/durability/durability.quality-attribute.sources.md#saved-follow-up-dates-across-time-zones>)

## Quality Attributes

- [Accessibility](<quality/accessibility/accessibility.quality-attribute.spec-report.md>) — The ability to distinguish tasks even when their titles match, operate its controls, and establish the result when navigating by keyboard or using a screen reader.
- [Durability](<quality/durability/durability.quality-attribute.spec-report.md>) — Preservation of the owner’s acknowledged decisions between local sessions, including named lists, deadlines, daily selections, the reply expected for a waiting errand and the day chosen for follow-up. …
- [Fault tolerance](<quality/fault-tolerance/fault-tolerance.quality-attribute.spec-report.md>) — The ability to continue choosing and revising tasks when the owner’s appointment calendar cannot supply the schedule.
- [Responsiveness](<quality/responsiveness/responsiveness.quality-attribute.spec-report.md>) — How long the owner waits to see a newly captured task in Inbox or to use today’s plan on a populated list.
- [Usability](<quality/usability/usability.quality-attribute.spec-report.md>) — How readily the owner can capture a task and make sense of the day’s plan, including which tasks they chose, why others are suggested, how much time appointments leave and what they can still change.
- [User error protection](<quality/user-error-protection/user-error-protection.quality-attribute.spec-report.md>) — The ability to prevent a mistaken submission from overwriting a newer decision and to let the owner correct an invalid entry while keeping the work they already entered.

## Concepts

- [Day plan](<concepts/day-plan.concept.spec-report.md>) — Choose the unfinished tasks to take on during one local calendar day. *Uses:*
  - [My day plan](<concept-uses/my-day-plan.concept-use.spec-report.md>) — I choose which unfinished tasks fit today and can change those choices when an appointment moves.
- [Deadline](<concepts/deadline.concept.spec-report.md>) — Remember the day by which a result is due. *Uses:*
  - [My deadlines](<concept-uses/my-deadlines.concept-use.spec-report.md>) — I record when I owe a result. …
- [Follow-up](<concepts/follow-up.concept.spec-report.md>) — Remember whose reply I need and when I want to check back. *Uses:*
  - [My follow-ups](<concept-uses/my-follow-ups.concept-use.spec-report.md>) — I record the reply I need and when to check back, then decide what to do when I hear from the other person.
- [Task](<concepts/task.concept.spec-report.md>) — Remember one piece of work and tell whether it still needs doing. *Uses:*
  - [My tasks](<concept-uses/my-tasks.concept-use.spec-report.md>) — I can capture, finish and reopen individual tasks, including two errands with the same title.
- [Task list](<concepts/task-list.concept.spec-report.md>) — Give each task one place where its owner expects to find it again. *Uses:*
  - [My lists](<concept-uses/my-lists.concept-use.spec-report.md>) — I capture tasks in Inbox or directly in a named list. I can rename Errands and still find the same tasks together.

### Linked

- [Renaming an entry by identity](<concepts/task.concept.sources.md#renaming-an-entry-by-identity>)

## Synchronizations

- [Discard a task across views](<synchronizations/discard-a-task-across-views.synchronization.spec-report.md>) — Discarding the task removes its membership and any selection, follow-up and deadline together. …
- [File a new task](<synchronizations/file-a-new-task.synchronization.spec-report.md>) — File the new task in the chosen list, creating a new named home if requested. …
- [Settle a task across views](<synchronizations/settle-a-task-across-views.synchronization.spec-report.md>) — Apply both effects to the same task as its completion. …

## Architecture

```mermaid
flowchart LR
    subgraph owner["Personal task list"]
        n1["Task application"]
        n2["Appointment reader"]
        n3["Daily planner"]
        n4["Task lists"]
        n5(["Task list forms"])
        n6(["Appointment schedule"])
        n1 ---|interacts with| n4
        n1 ---|interacts with| n3
        n1 ---|interacts with| n2
        n1 ---|contract| n5
        n2 ---|contract| n6
    end
```

### Components

- [Appointment reader](<components/appointment-reader/appointment-reader.component.spec-report.md>) — Reads the owner’s appointments for a local day.\
  Domains: [Calendaring](<domains/calendaring.domain.spec-report.md>) · Generic
- [Daily planner](<components/daily-planner/daily-planner.component.spec-report.md>) — Keeps the owner’s daily choices and explains which other tasks need attention.\
  Domains: [Daily planning](<domains/daily-planning.domain.spec-report.md>) · Core
- [Task application](<components/task-application/task-application.component.spec-report.md>) — Coordinates task changes and assembles the views served through the task list forms.
- [Task lists](<components/task-lists/task-lists.component.spec-report.md>) — Keeps named lists and records each task’s home, progress, deadline and outstanding reply.\
  Domains: [Task lists](<domains/task-lists.domain.spec-report.md>) · Supporting

### Interfaces

- [Appointment schedule](<interfaces/appointment-schedule.interface.spec-report.md>) — When the owner configures a calendar, the list needs a readable schedule of local appointment times and titles. …
- [Task list forms](<interfaces/task-list-forms.interface.spec-report.md>) — The forms the list owner uses to capture tasks, plan the day and review progress.

## Contracts

### Linked

- [Calendar export format](<../../../specs/calendar.md>)
- [Return destinations after a task update](<../../../specs/return-views.csv>)
- [Task form actions and fields](<components/task-application/task-application.component.sources.md#task-form-actions-and-fields>)

## Verification

- [Calendar export format](<../../../specs/calendar.md>) — [Read a schedule and distinguish invalid records from an empty day](<../../../app/internal/calendar/calendar_test.go>)
- [Return destinations after a task update](<../../../specs/return-views.csv>) — [Check the redirect and destination for each submitting view](<../../../tests/acceptance.py#L853>)
- [Returning to errands between visits](<../../../specs/return-to-errands.feature>) — [Exercise the library and parcel scenario](<../../../tests/acceptance.py#L192>)

---

[View source](<../../../specs/personal-task-list.system.spec.md#personal-task-list>) · [Quality models](<quality-models.md>)
