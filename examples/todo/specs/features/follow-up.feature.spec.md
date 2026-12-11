---
type: feature-spec
specifications:
  - name: Calendar dates accepted for follow-up
    defines: requirements
    source: ../../app/follow_up_date_test.go
---

# Follow up when someone owes me a reply

## Description

Find an errand after a break, see whether a reply needs chasing and take up the work again when an answer arrives.

The [calendar date suite](#specification.calendar-dates-accepted-for-follow-up) defines which dates a person can enter.

## Purpose

Someone can finish making calls for the day while still owing several results. When they return, they can see which calls need chasing and what answer they were waiting for. They compare the saved reply and follow-up day with their messages to choose whom to contact first.

## Groups

- [Work through a list and pick up where I stopped](../use-cases/work-through-list.use-case.spec.md) includes the case where the owner returns to a repair, checks for a reply and decides whether to resume, keep waiting or mark it complete.
- [Review a task that is waiting for a reply](../requirements/follow-up.requirement.spec.md) specifies the cue for deciding where to act.
- [Resume a partly finished list](../requirements/resume-list.requirement.spec.md) lets the owner find each errand in the view for its recorded state when they come back.
- [Preserve tasks across restart](../requirements/restart.requirement.spec.md) covers returning after the service itself has stopped.
