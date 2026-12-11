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
---
# Personal task list

## Description

A local task list for choosing today’s errands around appointments and keeping the rest for later.

## Purpose

Help one person remember what needs doing, choose what fits today, and come back to what’s left.

## Overview

At breakfast I remember the library books and the parcel I need to mail. I jot both down and get back to breakfast. My dentist appointment is at two. I’ll take the books to the library afterward and leave the parcel for another day. The appointment runs late and I miss the library. Tomorrow I can see that both errands are still open and choose what fits the new day. [Choose errands for today](use-cases/plan-today.use-case.spec.md).

## Goals

### Make tasks easy to capture and find again

The owner can put an errand down while it is fresh and find it later, even before deciding where it belongs or when to do it.

### Help me make a realistic plan for today

The owner can choose what fits around appointments, leave other work for later, and change their mind when the day changes.

### Reduce the effort of figuring out what still needs attention

After a break the owner can tell what is finished, what they can act on, and which reply they are waiting for.

## Domain strategy

### [Daily planning](domains/daily-planning.domain.spec.md)

**Strategic role:** Core

Our reason to build this planner is to help the owner choose what fits today and revise that choice when the day changes. [Help me make a realistic plan for today](#help-me-make-a-realistic-plan-for-today) · [Reduce the effort of figuring out what still needs attention](#reduce-the-effort-of-figuring-out-what-still-needs-attention).

### [Task lists](domains/task-lists.domain.spec.md)

**Strategic role:** Supporting

The planner needs a lasting record of each task, where to find it, and whether the owner can act or is waiting for a reply.

### [Calendaring](domains/calendaring.domain.spec.md)

**Strategic role:** Generic

The owner’s existing calendar supplies the appointments that constrain the day. Appointments are scheduled and edited there.

## Domain responsibilities

The owner chooses which suggestions to add to [the day’s plan](domains/daily-planning.domain.spec.md).

## Stakeholders

### List owner

The person fitting tasks around the rest of their day decides what matters today, what can wait, and when something is finished. They rely on the list to remember the tasks they set aside.

## Scope

One person uses the list on one computer to capture tasks, choose work for the current day and pick up unfinished work. A title is enough to capture a task in Inbox. It can stay there or in a named list for as long as needed. The owner can file it before or after choosing it for today.

Today shows the [tasks chosen for the day](rules/day-plan.rule.spec.md), suggestions and any appointments from the owner’s calendar. The owner decides what fits, interprets replies received elsewhere and marks work finished.

## Out of scope

- Scheduling tasks for future days, tracking task deadlines and sending reminders.
- Creating or editing appointments and reading messages.
- Sharing lists, syncing devices and recovering a lost database.

## Environment

The computer serving the list supplies the local day. When the owner opens or refreshes Today, the list shows that day’s plan and reads the optional appointment schedule. If the dentist moves a visit, the new time appears on refresh. The owner decides whether the library errand still fits. If the calendar cannot be read, the owner can still use the plan and can distinguish the failure from a day with no appointments. [Read appointments alongside the plan](requirements/appointments.requirement.spec.md).

A reply can arrive while the app is closed. The owner can record what happened on return. If they are still waiting, the [follow-up day](domains/task-lists.domain.spec.md#follow-up-day) tells them when to check back.

## Assumptions

### The owner returns to the same saved list

The person returns to the same writable database file.

#### Basis

The owner names the database file when starting the service, or accepts `todo.sqlite` in its working directory. Reopening that file brings back the saved list. Starting with a new database file opens an empty list.

#### Applicability

Each return to the list on the owner's computer, including after the service restarts.

## Concept uses

### My checklist

#### Description

I can cross off one errand, leave another open and put a task back if there is more to do. Two errands with the same title can be at different stages.

#### Definition

[Checklist](concepts/checklist.concept.spec.md)

#### Supports

[Remember something for later](jobs/remember-for-later.job.spec.md) and [Pick up where I left off](jobs/pick-up-work.job.spec.md).

## Provided interfaces

### Task list forms

The forms the list owner uses to review and update commitments.

Inbox accepts a title. Named lists keep tasks together across days. Today presents appointments, chosen tasks and suggestions. Open offers work the owner can advance. Waiting shows the expected reply and when to chase it. Completed holds settled errands the owner may reopen. After an accepted change the browser returns to the view where the person submitted it.

#### Contracts

[Form template](../app/list.html) supplies the actions and fields. The [return destinations](return-views.csv) give the browser address after an accepted change.

#### Adopts

##### Redirect after an accepted form submission

[303 See Other](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4.4).

###### Edition

RFC 9110, June 2022.

###### Applicability

After accepting a change through a task form, Task service redirects the browser to the originating list view.
