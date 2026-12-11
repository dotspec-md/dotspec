---
generated_by: dotspec
agent_instruction_files: ["AGENTS.md"]
type: system-spec-report
source: "../specs/personal-task-list.system.spec.md#personal-task-list"
---
# Personal task list

A local task list for choosing today’s errands around appointments and keeping the rest for later.

<details>
<summary>On this page</summary>

**Intent**\
[Purpose](<#purpose>) · [Overview](<#overview>) · [Goals](<#goals>) · [Stakeholders](<#stakeholders>) · [Jobs](<#jobs>)

**Context**\
[Scope](<#scope>) · [Domains](<#domains>) · [Environment](<#environment>) · [Assumptions](<#assumptions>) · [Rules](<#rules>)

**Behavior**\
[Features](<#features>) · [Use cases](<#use-cases>)

[Quality Attributes](<#quality-attributes>)

[Requirements](<#requirements>)

**Design**\
[Concepts](<#concepts>) · [Synchronizations](<#synchronizations>) · [Architecture](<#architecture>)

[Contracts](<#contracts>)

[Verification](<#verification>)

</details>

<details>
<summary>Browse specifications</summary>

- [Domains](<domains.md>)
- [Specifications](<specifications.md>)

</details>

## Purpose

Help one person remember what needs doing, choose what fits today, and come back to what’s left.

## Overview

At breakfast I remember the library books and the parcel I need to mail. I jot both down and get back to breakfast. My dentist appointment is at two. I’ll take the books to the library afterward and leave the parcel for another day. The appointment runs late and I miss the library. Tomorrow I can see that both errands are still open and choose what fits the new day. [Plan my day](<use-cases/plan-my-day.use-case.spec-report.md>).

## Goals

- [Make tasks easy to capture and find again](<goals.md#make-tasks-easy-to-capture-and-find-again>) — The owner can put an errand down while it is fresh and find it later, even before deciding where it belongs or when to do it.

- [Help me make a realistic plan for today](<goals.md#help-me-make-a-realistic-plan-for-today>) — The owner can choose what fits around appointments, leave other work for later, and change their mind when the day changes.

- [Reduce the effort of figuring out what still needs attention](<goals.md#reduce-the-effort-of-figuring-out-what-still-needs-attention>) — After a break the owner can tell what is finished, what they can act on, and which reply they are waiting for.

## Stakeholders

### List owner

<!-- dotspec-doc {"type":"system-stakeholder-role-spec-report","documents":"../specs/personal-task-list.system.spec.md#list-owner"} -->

The person fitting tasks around the rest of their day decides what matters today, what can wait, and when something is finished. They rely on the list to remember the tasks they set aside.

## Jobs

- [Decide what I can get done today](<jobs/decide-what-i-can-get-done-today.job.spec-report.md>) — Choose what matters and fits in the time I have today. …
- [Pick up where I left off](<jobs/pick-up-where-i-left-off.job.spec-report.md>) — After a break, work out what I finished, what I can act on, and what I’m waiting for. …
- [Remember something for later](<jobs/remember-something-for-later.job.spec-report.md>) — Put something I need to do somewhere I’ll find it again, so I can go back to what I was doing. …

## Scope

One person uses the list on one computer to capture tasks, choose work for the current day and pick up unfinished work. A title is enough to capture a task in Inbox. It can stay there or in a named list for as long as needed. The owner can file it before or after choosing it for today.

Today shows the [tasks chosen for the day](<rules/the-owner-chooses-the-day-s-plan.rule.spec-report.md>), suggestions and any appointments from the owner’s calendar. The owner decides what fits, interprets replies received elsewhere and marks work finished.

### Out of scope

- Scheduling tasks for future days, tracking task deadlines and sending reminders.
- Creating or editing appointments and reading messages.
- Sharing lists, syncing devices and recovering a lost database.

## Domains

### [Daily planning](<domains/daily-planning.domain.spec-report.md>) · Core

<!-- dotspec-doc {"type":"domain-assessment-spec-report","documents":"../specs/personal-task-list.system.spec.md#daily-planning"} -->

Choosing which unfinished tasks to take on today, given the appointments already on the calendar and the work that might need attention.

Our reason to build this planner is to help the owner choose what fits today and revise that choice when the day changes. [Help me make a realistic plan for today](<goals.md#help-me-make-a-realistic-plan-for-today>) · [Reduce the effort of figuring out what still needs attention](<goals.md#reduce-the-effort-of-figuring-out-what-still-needs-attention>).

The owner chooses which suggestions to add to the day’s plan.

### [Task lists](<domains/task-lists.domain.spec-report.md>) · Supporting

<!-- dotspec-doc {"type":"domain-assessment-spec-report","documents":"../specs/personal-task-list.system.spec.md#task-lists"} -->

Capturing tasks, filing them where the owner can find them again, and keeping track of which are open, waiting for a reply or complete.

The planner needs a lasting record of each task, where to find it, and whether the owner can act or is waiting for a reply.

### [Calendaring](<domains/calendaring.domain.spec-report.md>) · Generic

<!-- dotspec-doc {"type":"domain-assessment-spec-report","documents":"../specs/personal-task-list.system.spec.md#calendaring"} -->

Keeping a schedule of appointments, including the day and time someone has agreed to be somewhere.

The owner’s existing calendar supplies the appointments that constrain the day. Appointments are scheduled and edited there.

## Environment

The computer serving the list supplies the local day. When the owner opens or refreshes Today, the list shows that day’s plan and reads the optional appointment schedule. If the dentist moves a visit, the new time appears on refresh. The owner decides whether the library errand still fits. If the calendar cannot be read, the owner can still use the plan and can distinguish the failure from a day with no appointments. [See appointments alongside today’s choices](<requirements/see-appointments-alongside-today-s-choices.requirement.spec-report.md>).

A reply can arrive while the app is closed. The owner can record what happened on return. If they are still waiting, the [follow-up day](<domains/task-lists.domain.spec-report.md#follow-up-day>) tells them when to check back.

## Assumptions

- [The owner returns to the same saved list](<assumptions.md#the-owner-returns-to-the-same-saved-list>) — The person returns to the same writable database file.

## Rules

- [Check for a reply from the chosen follow-up day onward](<rules/check-for-a-reply-from-the-chosen-follow-up-day-onward.rule.spec-report.md>) — An expected reply is due for follow-up on the chosen day and each day afterward while the owner is still waiting.
- [Keep completed tasks until the owner removes them](<rules/keep-completed-tasks-until-the-owner-removes-them.rule.spec-report.md>) — A completed task must stay on the person's list until they delete it.
- [The owner chooses the day’s plan](<rules/the-owner-chooses-the-day-s-plan.rule.spec-report.md>) — A task belongs to a day’s plan only while it is unfinished and the owner has chosen it for that local day. …

### Linked

- [Follow-up decision table](<rules/check-for-a-reply-from-the-chosen-follow-up-day-onward.rule.sources.md#follow-up-decision-table>)

## Features

- [Follow up when someone owes me a reply](<features/follow-up-when-someone-owes-me-a-reply.feature.spec-report.md>) — Find an errand after a break, see whether a reply needs chasing and take up the work again when an answer arrives.
- [Save and review errands](<features/save-and-review-errands.feature.spec-report.md>) — Put an errand on my list while it is fresh in my mind and come back to see which tasks are still open.
- [Today’s plan](<features/today-s-plan.feature.spec-report.md>) — Look at today's appointments and unfinished errands, then choose the tasks to take on.

## Use cases

- [Adjust my plan when the day changes](<use-cases/adjust-my-plan-when-the-day-changes.use-case.spec-report.md>) — Decide what still fits today after my available time changes.
- [Capture a task before I forget](<use-cases/capture-a-task-before-i-forget.use-case.spec-report.md>) — Put an errand down so I can get back to what I was doing.
- [Plan my day](<use-cases/plan-my-day.use-case.spec-report.md>) — Choose a realistic set of things to take on today and leave the rest where I can find them.
- [Sort out the tasks I’ve collected](<use-cases/sort-out-the-tasks-i-ve-collected.use-case.spec-report.md>) — Make sense of the things I jotted down so I can find the ones worth doing.
- [Work through a list and pick up where I stopped](<use-cases/work-through-a-list-and-pick-up-where-i-stopped.use-case.spec-report.md>) — See which items I’ve finished and carry on with the ones that remain after an interruption.

### Linked

- [Returning to errands between visits](<../specs/return-to-errands.feature>)

## Quality Attributes

- [Accessibility](<quality/accessibility/accessibility.quality-attribute.spec-report.md>) — The ability to identify a task, operate its controls, and establish the result when navigating by keyboard or using a screen reader.
- [Durability](<quality/durability/durability.quality-attribute.spec-report.md>) — Preservation of the owner’s acknowledged decisions between local sessions, including the reply they expect for a waiting errand and the day they chose to follow up. …
- [Fault tolerance](<quality/fault-tolerance/fault-tolerance.quality-attribute.spec-report.md>) — The ability to continue choosing and revising tasks when the owner’s appointment calendar cannot supply the schedule.
- [Responsiveness](<quality/responsiveness/responsiveness.quality-attribute.spec-report.md>) — How long the owner waits to see a newly captured task in Inbox or to use today’s plan on a populated list.
- [Usability](<quality/usability/usability.quality-attribute.spec-report.md>) — How readily the owner can capture a task and make sense of the day’s plan, including which tasks they chose, how much time appointments leave, and what they can still change.
- [User error protection](<quality/user-error-protection/user-error-protection.quality-attribute.spec-report.md>) — The ability to recognize that an action was based on an earlier task state, preserve the newer decision, and help the owner find it again.

## Requirements

- [Acknowledge after commit](<components/task-service/requirements/acknowledge-after-commit.requirement.spec-report.md>) — The task service must record each change in a single commit to the local database and acknowledge it to the browser only after that commit succeeds.
- [Capture a task and open Today promptly](<requirements/capture-a-task-and-open-today-promptly.requirement.spec-report.md>) — On the reference local workload, Inbox must show an acknowledged title and Today must become usable within their respective response-time budgets.
- [Capture a task with just a title](<requirements/capture-a-task-with-just-a-title.requirement.spec-report.md>) — A nonblank title must suffice to save one unfinished task in Inbox. …
- [Choose and revise today’s tasks](<requirements/choose-and-revise-today-s-tasks.requirement.spec-report.md>) — On Today, the day’s plan must contain only the unfinished tasks the owner chose for the current local day. …
- [File a task without losing its progress](<requirements/file-a-task-without-losing-its-progress.requirement.spec-report.md>) — Each task must have one home list. Filing a task elsewhere must preserve its identity, completion state, active follow-up and selection for Today.
- [Identify and change a task by keyboard](<requirements/identify-and-change-a-task-by-keyboard.requirement.spec-report.md>) — The owner must be able to capture a task, choose it for Today, remove it from Today, and locate it again in Inbox using a keyboard. …
- [Preserve tasks across restart](<requirements/preserve-tasks-across-restart.requirement.spec-report.md>) — After the service acknowledges a change, stopping and restarting it on the same database must preserve each surviving entry’s identity, title and state. …
- [Recognize today’s commitments](<requirements/recognize-today-s-commitments.requirement.spec-report.md>) — On Today the owner must be able to identify the tasks they chose, suggestions they have yet to choose, and time already taken by appointments. …
- [Resume a partly finished list](<requirements/resume-a-partly-finished-list.requirement.spec-report.md>) — When the owner returns to a partly finished list, it must show which items are complete and which still need attention. …
- [Resurface unfinished work for a fresh decision](<requirements/resurface-unfinished-work-for-a-fresh-decision.requirement.spec-report.md>) — When the owner returns on a new local day, Today must offer unfinished earlier selections and due follow-ups for reconsideration. …
- [Review a task that is waiting for a reply](<requirements/review-a-task-that-is-waiting-for-a-reply.requirement.spec-report.md>) — Each time the owner opens or refreshes Waiting, the list must show each waiting entry’s expected reply, recorded follow-up date and whether follow-up is due under the follow-up policy.
- [Review the current task after a stale action](<requirements/review-the-current-task-after-a-stale-action.requirement.spec-report.md>) — When the owner submits a form for a task that has since changed between Open, Waiting or Completed, the list must reject the action, preserve the current decision, and give the owner a direct route to …
- [See appointments alongside today’s choices](<requirements/see-appointments-alongside-today-s-choices.requirement.spec-report.md>) — When a calendar is configured, Today must show that local day's appointments in time order. …

### Linked

- [Calendar dates accepted for follow-up](<features/follow-up-when-someone-owes-me-a-reply.feature.sources.md#calendar-dates-accepted-for-follow-up>)
- [Saved follow-up dates across time zones](<quality/durability/durability.quality-attribute.sources.md#saved-follow-up-dates-across-time-zones>)

## Concepts

- [Day plan](<concepts/day-plan.concept.spec-report.md>) — Choose the unfinished tasks to take on during one local calendar day. *Uses:*
  - [My day plan](<concept-uses/my-day-plan.concept-use.spec-report.md>) — I choose which unfinished tasks fit today and can change those choices when an appointment moves.
- [Follow-up](<concepts/follow-up.concept.spec-report.md>) — Remember whose reply I need and when I want to check back. *Uses:*
  - [My follow-ups](<concept-uses/my-follow-ups.concept-use.spec-report.md>) — I record the reply I need and when to check back, then decide what to do when I hear from the other person.
- [Task](<concepts/task.concept.spec-report.md>) — Remember one piece of work and tell whether it still needs doing. *Uses:*
  - [My tasks](<concept-uses/my-tasks.concept-use.spec-report.md>) — I can capture, finish and reopen individual tasks, including two errands with the same title.
- [Task list](<concepts/task-list.concept.spec-report.md>) — Give each task one place where its owner expects to find it again. *Uses:*
  - [My lists](<concept-uses/my-lists.concept-use.spec-report.md>) — Inbox catches new tasks. I file the ones I want to find together in a named list such as Errands.

### Linked

- [Renaming an entry by identity](<concepts/task.concept.sources.md#renaming-an-entry-by-identity>)

## Synchronizations

- [Settle a task across views](<synchronizations/settle-a-task-across-views.synchronization.spec-report.md>) — Apply both effects to the same task as its completion. …

## Architecture

```mermaid
flowchart LR
    subgraph owner["Personal task list"]
        n1["Task service"]
        n2(["Task list forms"])
    end
```

### Components

- [Task service](<components/task-service/task-service.component.spec-report.md>) — Checks whether a submitted action still applies to the selected entry and records accepted changes.\
  Domains: [Calendaring](<domains/calendaring.domain.spec-report.md>) · Generic, [Daily planning](<domains/daily-planning.domain.spec-report.md>) · Core, [Task lists](<domains/task-lists.domain.spec-report.md>) · Supporting

### Interfaces

- [Task list forms](<interfaces/task-list-forms.interface.spec-report.md>) — The forms the list owner uses to review and update commitments.

## Contracts

### Linked

- [Return destinations after a task update](<../specs/return-views.csv>)
- [Task form actions and fields](<components/task-service/task-service.component.sources.md#task-form-actions-and-fields>)

## Verification

- [Returning to errands between visits](<../specs/return-to-errands.feature>) — [Exercise the library and parcel scenario](<../tests/acceptance.py#L152>)

---

[View source](<../specs/personal-task-list.system.spec.md#personal-task-list>) · [Quality models](<quality-models.md>)
