---
type: system-spec
specifications:
  - name: Returning to errands between visits
    defines: use-cases
    source: return-to-errands.feature
    verification:
      - name: Exercise the library and parcel scenario
        source: ../tests/acceptance.py#verify_errands
  - name: Return destinations after a task update
    defines: contracts
    source: return-views.csv
    verification:
      - name: Check the redirect and destination for each submitting view
        source: ../tests/acceptance.py#verify_return_views
  - name: Calendar export format
    defines: contracts
    source: calendar.md
    verification:
      - name: Read a schedule and distinguish invalid records from an empty day
        source: ../app/internal/calendar/calendar_test.go
---
# Personal task list

## Description

A personal task list for choosing what fits today and keeping track of everything left for later.

## Purpose

Help one person remember what needs doing, plan a realistic day and pick up unfinished work.

## Overview

At breakfast I remember the library books and the parcel I need to mail. The books are due Friday. I’ll return them on Wednesday after my dentist appointment. At lunch the dentist moves the visit. The library will be closed by the time I get there, so I switch to the parcel. When I open Errands, the books are still due Friday. [Plan my day](use-cases/plan-today.use-case.spec.md).

I’ve also promised my guest a working sink by Friday. I’m waiting for a visit time from the plumber. I chose Wednesday to check back, so Today suggests a call. I can follow up now, change the day to check again or finish the task when the sink works. [Follow up on an expected reply](use-cases/review-reply.use-case.spec.md).

## Goals

### Make tasks easy to capture and find again

The owner can put a task down while it is fresh, organize it later and find it again even if they forget which list they chose.

### Help me make a realistic plan for today

The owner can weigh deadlines and replies against time already spoken for, choose what fits and revise those choices when the day changes.

### Reduce the effort of figuring out what still needs attention

After a break the owner can tell what is finished, what is due, which tasks they can act on and which replies they are waiting for.

## Domain strategy

### [Daily planning](domains/daily-planning.domain.spec.md)

**Strategic role:** Core

The planner earns its place by explaining what needs attention while leaving the owner free to choose what fits today. [Help me make a realistic plan for today](#help-me-make-a-realistic-plan-for-today) · [Reduce the effort of figuring out what still needs attention](#reduce-the-effort-of-figuring-out-what-still-needs-attention).

### [Task lists](domains/task-lists.domain.spec.md)

**Strategic role:** Supporting

The planner needs a lasting record of each task, where to find it, what is due and whether the owner can act or is waiting for a reply.

### [Calendaring](domains/calendaring.domain.spec.md)

**Strategic role:** Generic

The owner’s existing calendar supplies the appointments that constrain the day. Appointments are scheduled and edited there.

## Domain responsibilities

The owner chooses which suggestions to add to [the day’s plan](domains/daily-planning.domain.spec.md).

## Stakeholders

### List owner

The person fitting tasks around the rest of their day decides what matters today, what can wait, and when something is finished. They rely on the list to remember the tasks they set aside.

## Scope

One person uses the list on one computer to capture tasks, choose work for the current day and pick up unfinished work. A title is enough to capture a task in Inbox. Tasks can also go directly into named lists. The owner can search across lists, correct mistakes and return to completed work.

Today shows [chosen tasks](rules/day-plan.rule.spec.md), [suggestions](rules/attention.rule.spec.md) and appointments from the owner’s calendar. Upcoming brings together unfinished tasks with deadlines and replies to check. The owner decides what fits, interprets replies received elsewhere and marks work finished.

## Out of scope

- Scheduling work into future time slots, repeating tasks and sending reminders.
- Creating or editing appointments and reading messages.
- Sharing lists, syncing devices and recovering a lost database.

## Environment

The computer serving the list supplies the [local day](domains/daily-planning.domain.spec.md#local-day). When the owner opens or refreshes Today, the list evaluates the plan for that day and reads the optional [appointment schedule](#appointment-schedule). The calendar owner or their calendar tool must update the export for a changed visit to appear. If the export cannot be read, the owner can still use the plan and distinguish the failure from a day with no appointments. [See appointments alongside today’s choices](requirements/appointments.requirement.spec.md).

The owner learns about commitments and replies outside the app. The library sets the return date. A reply can arrive while the list is closed. The owner records the [deadline](domains/task-lists.domain.spec.md#deadline) for the result and, when waiting, a [follow-up day](domains/task-lists.domain.spec.md#follow-up-day) for checking back.

## Assumptions

### The owner returns to the same saved list

The person returns to the same writable database file.

#### Basis

The owner names the database file when starting the service, or accepts `todo.sqlite` in its working directory. Reopening that file brings back the saved list. Starting with a new database file opens an empty list.

#### Applicability

Each return to the list on the owner's computer, including after the service restarts.

## Concept uses

### My tasks

#### Description

I can capture, finish and reopen individual tasks, including two errands with the same title.

#### Definition

[Task](concepts/task.concept.spec.md)

#### Supports

[Remember something for later](jobs/remember-for-later.job.spec.md).

### My lists

#### Description

I capture tasks in Inbox or directly in a named list. I can rename Errands and still find the same tasks together.

#### Definition

[Task list](concepts/task-list.concept.spec.md)

#### Supports

[Pick up where I left off](jobs/pick-up-work.job.spec.md).

### My day plan

#### Description

I choose which unfinished tasks fit today and can change those choices when an appointment moves.

#### Definition

[Day plan](concepts/day-plan.concept.spec.md)

#### Supports

[Decide what I can get done today](jobs/plan-my-day.job.spec.md).

### My deadlines

#### Description

I record when I owe a result. A Friday deadline stays in view even if I change which day I plan to work on it.

#### Definition

[Deadline](concepts/deadline.concept.spec.md)

#### Supports

[Decide what I can get done today](jobs/plan-my-day.job.spec.md).

### My follow-ups

#### Description

I record the reply I need and when to check back, then decide what to do when I hear from the other person.

#### Definition

[Follow-up](concepts/follow-up.concept.spec.md)

#### Supports

[Pick up where I left off](jobs/pick-up-work.job.spec.md).

## Synchronizations

### File a new task

#### When

##### Captured action

**Concept use:** [My tasks](#my-tasks)
**Action:** [Capture](concepts/task.concept.spec.md#capture)

#### Then

##### Assign the home

**Concept use:** [My lists](#my-lists)
**Action:** [File](concepts/task-list.concept.spec.md#file)

#### Semantics

File the new task in the chosen list, creating a new named home if requested. Default to the current named list when capturing there and to Inbox elsewhere. If the owner also chose Today, include that choice in the same save. A failed save leaves neither a task nor a selection behind.

### Settle a task across views

#### When

##### Completed action

**Concept use:** [My tasks](#my-tasks)
**Action:** [Complete](concepts/task.concept.spec.md#complete)

#### Then

##### Remove the selection

**Concept use:** [My day plan](#my-day-plan)
**Action:** [Remove](concepts/day-plan.concept.spec.md#remove)

##### Clear the outstanding reply

**Concept use:** [My follow-ups](#my-follow-ups)
**Action:** [Clear](concepts/follow-up.concept.spec.md#clear)

#### Semantics

Apply both effects to the same task as its completion. The owner can see the completed repair in its home list. Its selection and wait are cleared together, including when one was already absent. Reopening the repair keeps its identity, home and any deadline and leaves it open for a fresh decision. If saving fails, all three decisions retain their previous values.

### Discard a task across views

#### When

##### Discarded action

**Concept use:** [My tasks](#my-tasks)
**Action:** [Discard](concepts/task.concept.spec.md#discard)

#### Then

##### Release membership

**Concept use:** [My lists](#my-lists)
**Action:** [Remove a discarded task](concepts/task-list.concept.spec.md#remove-a-discarded-task)

##### Withdraw the choice

**Concept use:** [My day plan](#my-day-plan)
**Action:** [Remove](concepts/day-plan.concept.spec.md#remove)

##### End the wait

**Concept use:** [My follow-ups](#my-follow-ups)
**Action:** [Clear](concepts/follow-up.concept.spec.md#clear)

##### Remove the deadline

**Concept use:** [My deadlines](#my-deadlines)
**Action:** [Clear deadline](concepts/deadline.concept.spec.md#clear-deadline)

#### Semantics

Discarding the task removes its membership and any selection, follow-up and deadline together. Its home list survives even if it becomes empty. A later task with the same title starts with a new identity.

## Required interfaces

### Appointment schedule

When the owner configures a calendar, the list needs a readable schedule of local appointment times and titles. Each refresh reads the export available at that moment. With no calendar configured the owner can plan without appointment information.

#### Contracts

The [calendar export format](#specification.calendar-export-format) defines the records supplied to the [Appointment reader](../app/internal/calendar/specs/appointment-reader.component.spec.md).

## Provided interfaces

### Task list forms

The forms the list owner uses to capture tasks, plan the day and review progress.

Inbox and named lists give each task a home. Today presents appointments, chosen tasks, suggestions and other tasks the owner can choose. Upcoming orders dated work. Open, Waiting and Completed show progress across lists. Search finds a task by the words in its title. After an accepted task change the browser returns to the submitting view. Creating or renaming a list opens it under its new name.

#### Contracts

[Form template](../app/internal/web/list.html) supplies the actions and fields. The [return destinations](return-views.csv) give the browser address after an accepted change.

#### Adopts

##### Redirect after an accepted form submission

[303 See Other](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4.4).

###### Edition

RFC 9110, June 2022.

###### Applicability

After accepting a task change, the web handler redirects the browser to the originating view. A list creation or rename leads to the resulting list.
