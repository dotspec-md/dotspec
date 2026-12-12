---
generated_by: dotspec
type: rule-spec-report
source: "../../../../specs/rules/day-plan.rule.spec.md#the-owner-chooses-the-days-plan"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Rules](<../personal-task-list.system.spec-report.md#rules>)

# The owner chooses the day’s plan

## Statement

A task belongs to a day’s plan only while it is unfinished and the owner has chosen it for that local day. A suggestion invites a choice. An appointment tells the owner what time is already spoken for.

## Applies to

**Targets:** [Personal task list](<../personal-task-list.system.spec-report.md>).

Filing a task, setting a deadline and choosing it for today are independent decisions. Taking a task off the plan leaves its home, deadline, progress and any expected reply intact. It may still [need attention today](<what-needs-attention-today.rule.spec-report.md>).

## Authority

The owner decides which tasks to take on. Each local day gives them a fresh choice about unfinished work.

## Rationale

The library books can stay in Errands all week. Choosing them on Monday gives the owner a reason to reconsider them when they return on Thursday. Deliberately taking them off Monday’s plan withdraws that choice.

## Related specifications

**Basis for**

- [Choose and revise today’s tasks](<../requirements/choose-and-revise-today-s-tasks.requirement.spec-report.md>)
- [Resurface unfinished work for a fresh decision](<../requirements/resurface-unfinished-work-for-a-fresh-decision.requirement.spec-report.md>)

---

[View source](<../../../../specs/rules/day-plan.rule.spec.md#the-owner-chooses-the-days-plan>)
