---
type: requirement-spec
verification:
  - name: Reopen a day with a mix of unfinished, withdrawn, waiting and completed tasks
    source: ../../tests/acceptance.py#verify_tomorrow
  - name: Check priority when several reasons coincide
    source: ../../tests/acceptance.py#verify_attention
  - name: Reconsider unfinished work after several days
    source: ../../tests/acceptance.py#verify_plan_after_absence
  - name: Offer a due follow-up independently of an earlier selection
    source: ../../tests/acceptance.py#verify_daily_plan
---
# Resurface unfinished work for a fresh decision

## Statement

Whenever the owner opens Today, the list must offer each eligible task once with the reason determined by [What needs attention today](../rules/attention.rule.spec.md). Only the owner’s choice places it in the current plan.

## Criterion

Choose the books on Monday and return on Thursday with them unfinished. The books are suggested and the plan starts empty. If the owner removed them on Monday, that earlier choice supplies no suggestion. The books remain in their home list in both cases.

A repair waiting for a reply until Friday stays out of Wednesday’s suggestions even if it was chosen Monday or is already overdue. It remains in Upcoming and the owner can still choose it. On Friday its suggestion gives the follow-up as the reason.

A parcel with a due follow-up is still suggested after the owner removes it from Today. Choosing it again leaves the parcel waiting. Completing it removes both the selection and the follow-up.

## Applies to

**Targets:** [My day plan](../personal-task-list.system.spec.md#my-day-plan).

## Derived from

[The owner chooses the day’s plan](../rules/day-plan.rule.spec.md), [What needs attention today](../rules/attention.rule.spec.md) and [Check for a reply from the chosen follow-up day onward](../rules/follow-up.rule.spec.md).

## Supports

[Less time deciding what still fits](../jobs/plan-my-day.job.spec.md#less-time-deciding-what-still-fits).

## Rationale

Missing Monday’s library visit is a reason to reconsider the books when I return. I still need to choose what fits Thursday.
