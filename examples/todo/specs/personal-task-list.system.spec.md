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

Help one person choose what they can realistically do today and pick up unfinished work when they return.

## Overview

At breakfast I capture two tasks in Inbox. I see a dentist appointment at 14:00 and choose to return the library books on the way. I file the books in Errands. Today still shows the books, and the parcel can wait. If I miss the library, tomorrow I can choose the books again. [Choose errands for today](use-cases/plan-today.use-case.spec.md).

The [library and parcel scenario](return-to-errands.feature) gives the expected list at each visit, including after a restart. When I reopen the books from Completed, the books move to Open while my browser stays in Completed. The [return destinations](return-views.csv) give the address for each view.

Sometimes the next action belongs to someone else. The [follow-up example](features/follow-up.feature.spec.md) shows how I keep track of a reply. The [follow-up decision table](rules/follow-up.csv) says when that reply is due for a chase.

## Goals

### Choose what to do today

Help the owner make a fresh choice about unfinished tasks in the time available.

### Resume unfinished work

Reduce the effort of working out what still needs attention.

## Domain strategy

### [Daily planning](domains/daily-planning.domain.spec.md)

**Strategic role:** Core

We want people to choose this tool because it helps them make a realistic plan each morning and reconsider unfinished work the next day. [Choose what to do today](#choose-what-to-do-today) · [Resume unfinished work](#resume-unfinished-work).

### [Task lists](domains/task-lists.domain.spec.md)

**Strategic role:** Supporting

The planner needs our distinction between an open errand and one waiting for a particular reply. It also needs a permanent place to find either errand after its day in Today ends.

### [Calendaring](domains/calendaring.domain.spec.md)

**Strategic role:** Generic

The owner already keeps appointments in a calendar. Reading that schedule supplies the time commitments needed for planning.

## Domain responsibilities

Today shows [the tasks the owner chose](domains/daily-planning.domain.spec.md) alongside appointments and offers unfinished work for reconsideration.

## Stakeholders

### List owner

The person who keeps the list relies on it to pick up unfinished errands after an interruption. They decide which entries can be discarded.

## Scope

One person records commitments on one computer, files them in lists and chooses a day plan. Today can display appointments from an external calendar. Open, Waiting and Completed show each task’s current state. They choose what reply to watch for and the day to check back. They receive the reply and judge the result outside the list.

## Out of scope

Sending reminders, editing appointments, reading messages, managing delivery deadlines, sharing lists, synchronizing devices and recovering from loss of the database file.

## Environment

The browser and service run on the same computer. The owner can close either between visits and return on a different local calendar day. The [follow-up requirement](requirements/follow-up.requirement.spec.md#conditions) explains what they should see when they open Waiting again.

## Assumptions

### Same local storage

The person returns to the same writable database file.

#### Basis

The owner names the database file when starting the service, or accepts `todo.sqlite` in its working directory. Starting it again the same way reopens the same list. Another path opens a different list, which the restart requirement does not cover.

#### Applicability

Each return to the list on the owner's computer, including after the service restarts.

## Concept uses

### My checklist

#### Description

I can cross off one errand, leave another open and put a task back if there is more to do. Two errands with the same title can be at different stages.

#### Definition

[Checklist](concepts/checklist.concept.spec.md)

#### Supports

[Take care of an errand I have to leave for later](jobs/errands.job.spec.md) and [See personal commitments through](jobs/personal-commitments.job.spec.md).

## Provided interfaces

### Task list forms

The forms the list owner uses to review and update commitments.

Inbox accepts a title. Named lists keep tasks together across days. Today presents appointments, chosen tasks and suggestions. Open offers work the owner can advance. Waiting shows the expected reply and when to chase it. Completed holds settled errands the owner may reopen. After an accepted change the browser returns to the view where the person submitted it.

#### Contracts

[Form template](../app/list.html) supplies the actions and fields.

#### Adopts

##### Redirect after an accepted form submission

[303 See Other](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4.4).

###### Edition

RFC 9110, June 2022.

###### Applicability

After accepting a change through a task form, Task service redirects the browser to the originating list view.
