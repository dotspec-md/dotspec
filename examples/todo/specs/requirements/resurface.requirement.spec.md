---
type: requirement-spec
verification:
  - name: Reconsider unfinished work after several days
    source: ../../tests/acceptance.py#verify_plan_after_absence
  - name: Offer a due follow-up independently of an earlier selection
    source: ../../tests/acceptance.py#verify_daily_plan
---
# Resurface unfinished work for a fresh decision

## Statement

When the owner returns on a new local day, Today must offer unfinished earlier selections and due follow-ups for reconsideration. Each suggestion must identify a reason it needs attention. Only a new choice places it in the current plan.

## Criterion

Choose the books on Monday and return on Thursday with them unfinished. The books are suggested and the plan starts empty. If the owner removed them on Monday, that earlier choice supplies no suggestion. The books remain in their home list in both cases.

A parcel with a due follow-up is still suggested after the owner removes it from Today. Choosing it again leaves the parcel waiting. Completing it removes both the selection and the follow-up.

## Applies to

**Targets:** [My day plan](../personal-task-list.system.spec.md#my-day-plan).

## Derived from

[The owner chooses the day’s plan](../rules/day-plan.rule.spec.md) and [Check for a reply from the chosen follow-up day onward](../rules/follow-up.rule.spec.md).

## Supports

[Less time deciding what still fits](../jobs/plan-my-day.job.spec.md#less-time-deciding-what-still-fits).

## Rationale

Missing Monday’s library visit is a reason to reconsider the books when I return. I still need to choose what fits Thursday.
