---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/resurface.requirement.spec.md#resurface-unfinished-work-for-a-fresh-decision"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Requirements](<../personal-task-list.system.spec-report.md#requirements>)

# Resurface unfinished work for a fresh decision

## Statement

When the owner returns on a new local day, Today must offer unfinished earlier selections and due follow-ups for reconsideration. Each suggestion must identify a reason it needs attention. Only a new choice places it in the current plan.

## Applies to

**Targets:** [My day plan](<../concept-uses/my-day-plan.concept-use.spec-report.md>).

## Criterion

Choose the books on Monday and return on Thursday with them unfinished. The books are suggested and the plan starts empty. If the owner removed them on Monday, that earlier choice supplies no suggestion. The books remain in their home list in both cases.

A parcel with a due follow-up is still suggested after the owner removes it from Today. Choosing it again leaves the parcel waiting. Completing it removes both the selection and the follow-up.

## Derived from

[The owner chooses the day’s plan](<../rules/the-owner-chooses-the-day-s-plan.rule.spec-report.md>) and [Check for a reply from the chosen follow-up day onward](<../rules/check-for-a-reply-from-the-chosen-follow-up-day-onward.rule.spec-report.md>).

## Supports

[Less time deciding what still fits](<../jobs/decide-what-i-can-get-done-today.job.spec-report.md#less-time-deciding-what-still-fits>).

## Rationale

Missing Monday’s library visit is a reason to reconsider the books when I return. I still need to choose what fits Thursday.

## Verification

- [Reconsider unfinished work after several days](<../../tests/acceptance.py#L454>)
- [Offer a due follow-up independently of an earlier selection](<../../tests/acceptance.py#L295>)

## Related specifications

**Feature**

- [Today’s plan](<../features/today-s-plan.feature.spec-report.md>)

---

[View source](<../../specs/requirements/resurface.requirement.spec.md#resurface-unfinished-work-for-a-fresh-decision>)
