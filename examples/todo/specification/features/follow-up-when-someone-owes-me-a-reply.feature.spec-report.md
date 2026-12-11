---
generated_by: dotspec
type: feature-spec-report
source: "../../specs/features/follow-up.feature.spec.md#follow-up-when-someone-owes-me-a-reply"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Features](<../personal-task-list.system.spec-report.md#features>)

# Follow up when someone owes me a reply

## Description

Find an errand after a break, see whether a reply needs chasing and take up the work again when an answer arrives.

The [calendar date suite](<follow-up-when-someone-owes-me-a-reply.feature.sources.md#calendar-dates-accepted-for-follow-up>) defines which dates a person can enter.

## Purpose

Someone can finish making calls for the day while still owing several results. When they return, they can see which calls need chasing and what answer they were waiting for. They compare the saved reply and follow-up day with their messages to choose whom to contact first.

## Groups

- [Work through a list and pick up where I stopped](<../use-cases/work-through-a-list-and-pick-up-where-i-stopped.use-case.spec-report.md>) includes the case where the owner returns to a repair, checks for a reply and decides whether to resume, keep waiting or mark it complete.
- [Review a task that is waiting for a reply](<../requirements/review-a-task-that-is-waiting-for-a-reply.requirement.spec-report.md>) specifies the cue for deciding where to act.
- [Resume a partly finished list](<../requirements/resume-a-partly-finished-list.requirement.spec-report.md>) lets the owner find each errand in the view for its recorded state when they come back.
- [Preserve tasks across restart](<../requirements/preserve-tasks-across-restart.requirement.spec-report.md>) covers returning after the service itself has stopped.

## Requirements

### Linked

- [Calendar dates accepted for follow-up](<../../app/follow_up_date_test.go>)

---

[View source](<../../specs/features/follow-up.feature.spec.md#follow-up-when-someone-owes-me-a-reply>)
