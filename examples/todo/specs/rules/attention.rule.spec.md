---
type: rule-spec
specifications:
  - name: Today decision table
    defines: rules
    source: attention.csv
    verification:
      - name: Exercise the attention cases through Today
        source: ../../tests/acceptance.py#verify_attention
---
# What needs attention today

## Statement

An unfinished task the owner chose for today belongs in the plan. For each remaining unfinished task, the first applicable reason below determines whether to suggest it.

1. If I am waiting for a reply, suggest it when [follow-up is due](follow-up.rule.spec.md). Until then I have decided to wait, even if the task has a deadline or was in an earlier plan.
2. If I can act, give an [overdue task or one due today](deadline.rule.spec.md) its deadline as the reason.
3. Otherwise, suggest an open task I chose on an earlier day and left unfinished.

## Applies to

**Targets:** [My day plan](../personal-task-list.system.spec.md#my-day-plan).

Only unfinished tasks qualify. I can still choose any of them myself. I can [review a waiting task’s dates](../requirements/upcoming.requirement.spec.md) even when its next check is in the future.

## Authority

The [Today decision table](#specification.today-decision-table) defines the boundary cases for this planner. Each row gives the task’s state, its outstanding selection, the relative dates, its place in the plan or suggestions and the reason. “Omit” leaves the task out of both groups.

## Rationale

I chose the repair on Monday, then asked the plumber to reply by Wednesday. Seeing it suggested on Tuesday would ask me to revisit a decision I just made. If I still need to call on Wednesday, I want to know why.

## Related specifications

[The owner chooses the day’s plan](day-plan.rule.spec.md) governs how a suggestion becomes a choice.
