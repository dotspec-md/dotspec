---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/resurface.requirement.spec.md#resurface-unfinished-work-for-a-fresh-decision"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Requirements](<../personal-task-list.system.spec-report.md#requirements>)

# Resurface unfinished work for a fresh decision

## Statement

Whenever the owner opens Today, the list must offer each eligible task once with the reason determined by [What needs attention today](<../rules/what-needs-attention-today.rule.spec-report.md>). Only the owner’s choice places it in the current plan.

## Applies to

**Targets:** [My day plan](<../concept-uses/my-day-plan.concept-use.spec-report.md>).

## Criterion

Choose the books on Monday and return on Thursday with them unfinished. The books are suggested and the plan starts empty. If the owner removed them on Monday, that earlier choice supplies no suggestion. The books remain in their home list in both cases.

A repair waiting for a reply until Friday stays out of Wednesday’s suggestions even if it was chosen Monday or is already overdue. It remains in Upcoming and the owner can still choose it. On Friday its suggestion gives the follow-up as the reason.

A parcel with a due follow-up is still suggested after the owner removes it from Today. Choosing it again leaves the parcel waiting. Completing it removes both the selection and the follow-up.

## Derived from

[The owner chooses the day’s plan](<../rules/the-owner-chooses-the-day-s-plan.rule.spec-report.md>), [What needs attention today](<../rules/what-needs-attention-today.rule.spec-report.md>) and [Check for a reply from the chosen follow-up day onward](<../rules/check-for-a-reply-from-the-chosen-follow-up-day-onward.rule.spec-report.md>).

## Supports

[Less time deciding what still fits](<../jobs/decide-what-i-can-get-done-today.job.spec-report.md#less-time-deciding-what-still-fits>).

## Rationale

Missing Monday’s library visit is a reason to reconsider the books when I return. I still need to choose what fits Thursday.

## Verification

- [Reopen a day with a mix of unfinished, withdrawn, waiting and completed tasks](<../../tests/acceptance.py#L562>)
- [Check priority when several reasons coincide](<../../tests/acceptance.py#L816>)
- [Reconsider unfinished work after several days](<../../tests/acceptance.py#L494>)
- [Offer a due follow-up independently of an earlier selection](<../../tests/acceptance.py#L335>)

## Related specifications

**Feature**

- [Keep track of replies](<../features/keep-track-of-replies.feature.spec-report.md>)
- [Stay ahead of deadlines](<../features/stay-ahead-of-deadlines.feature.spec-report.md>)
- [Today’s plan](<../features/today-s-plan.feature.spec-report.md>)

**Refined by**

- [Offer each candidate once](<../components/daily-planner/requirements/offer-each-candidate-once.requirement.spec-report.md>)

---

[View source](<../../specs/requirements/resurface.requirement.spec.md#resurface-unfinished-work-for-a-fresh-decision>)
