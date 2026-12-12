---
generated_by: dotspec
type: rule-spec-report
source: "../../../../specs/rules/attention.rule.spec.md#what-needs-attention-today"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Rules](<../personal-task-list.system.spec-report.md#rules>)

# What needs attention today

## Statement

An unfinished task the owner chose for today belongs in the plan. For each remaining unfinished task, the first applicable reason below determines whether to suggest it.

1. If I am waiting for a reply, suggest it when [follow-up is due](<check-for-a-reply-from-the-chosen-follow-up-day-onward.rule.spec-report.md>). Until then I have decided to wait, even if the task has a deadline or was in an earlier plan.
2. If I can act, give an [overdue task or one due today](<when-a-task-is-due.rule.spec-report.md>) its deadline as the reason.
3. Otherwise, suggest an open task I chose on an earlier day and left unfinished.

## Applies to

**Targets:** [My day plan](<../concept-uses/my-day-plan.concept-use.spec-report.md>).

Only unfinished tasks qualify. I can still choose any of them myself. I can [review a waiting task’s dates](<../requirements/review-dated-tasks-in-order.requirement.spec-report.md>) even when its next check is in the future.

## Authority

The [Today decision table](<what-needs-attention-today.rule.sources.md#today-decision-table>) defines the boundary cases for this planner. Each row gives the task’s state, its outstanding selection, the relative dates, its place in the plan or suggestions and the reason. “Omit” leaves the task out of both groups.

## Rationale

I chose the repair on Monday, then asked the plumber to reply by Wednesday. Seeing it suggested on Tuesday would ask me to revisit a decision I just made. If I still need to call on Wednesday, I want to know why.

## Related specifications

[The owner chooses the day’s plan](<the-owner-chooses-the-day-s-plan.rule.spec-report.md>) governs how a suggestion becomes a choice.

**Basis for**

- [Resurface unfinished work for a fresh decision](<../requirements/resurface-unfinished-work-for-a-fresh-decision.requirement.spec-report.md>)

## Rules

### Linked

- [Today decision table](<../../../../specs/rules/attention.csv>)

## Verification

- [Today decision table](<../../../../specs/rules/attention.csv>) — [Exercise the attention cases through Today](<../../../../tests/acceptance.py#L816>)

---

[View source](<../../../../specs/rules/attention.rule.spec.md#what-needs-attention-today>)
