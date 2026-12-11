---
type: feature-spec
specifications:
  - name: Calendar dates accepted for follow-up
    defines: requirements
    source: ../../app/internal/tasklists/follow_up_date_test.go
---

# Follow-ups

## Description

Record the reply I expect, choose when to check back and see which replies need attention.

The [calendar date suite](#specification.calendar-dates-accepted-for-follow-up) defines which dates a person can enter.

## Purpose

I called the plumber on Monday. When I return on Wednesday, I can tell which answer I expected and decide whether to call again.

## Groups

- [Record a reply I’m waiting for](../use-cases/track-reply.use-case.spec.md).
- [Follow up on an expected reply](../use-cases/review-reply.use-case.spec.md).
- [Record an expected reply and check-back day](../requirements/wait.requirement.spec.md).
- [Review a task that is waiting for a reply](../requirements/follow-up.requirement.spec.md).
- [Resurface unfinished work for a fresh decision](../requirements/resurface.requirement.spec.md).
- [Preserve tasks across restart](../requirements/restart.requirement.spec.md).

## Supports

[Notice a stalled errand](../jobs/pick-up-work.job.spec.md#notice-a-stalled-errand).
