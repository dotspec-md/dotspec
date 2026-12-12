---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../../../app/internal/planning/specs/requirements/today-candidates.requirement.spec.md#offer-each-candidate-once"
---
[Personal task list](<../../../personal-task-list.system.spec-report.md>) › [Daily planner](<../daily-planner.component.spec-report.md>) › [Requirements](<../requirements.md>)

# Offer each candidate once

## Statement

An unfinished task chosen for the current day must appear once in the plan. For each other task, the planner must return at most one suggestion reason under [What needs attention today](<../../../rules/what-needs-attention-today.rule.spec-report.md>).

## Applies to

**Targets:** [Daily planner](<../daily-planner.component.spec-report.md>).

## Criterion

Choose a waiting repair whose follow-up is due. It appears only in the plan. Leave the repair unfinished until a later day. It appears once as a due follow-up. Move the follow-up into the future. The repair leaves Suggestions even if it is overdue. Resume the repair and its overdue deadline takes precedence over the earlier choice. A completed repair appears in neither group.

## Refines

[Resurface unfinished work for a fresh decision](<../../../requirements/resurface-unfinished-work-for-a-fresh-decision.requirement.spec-report.md>).

## Rationale

A repair that was in yesterday’s plan and is due for follow-up today still represents one decision. Showing the expected reply gives the owner a reason to act.

## Verification

- [Check the governing cases through Today](<../../../../../../tests/acceptance.py#L816>)
- [Exercise the selection and suggestion cases](<../../../../../../app/internal/planning/planning_test.go>)

---

[View source](<../../../../../../app/internal/planning/specs/requirements/today-candidates.requirement.spec.md#offer-each-candidate-once>)
