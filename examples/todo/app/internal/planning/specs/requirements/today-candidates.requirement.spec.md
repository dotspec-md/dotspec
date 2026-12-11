---
type: requirement-spec
verification:
  - name: Check the governing cases through Today
    source: ../../../../../tests/acceptance.py#verify_attention
  - name: Exercise the selection and suggestion cases
    source: ../../planning_test.go
---
# Offer each candidate once

## Statement

An unfinished task chosen for the current day must appear once in the plan. For each other task, the planner must return at most one suggestion reason under [What needs attention today](../../../../../specs/rules/attention.rule.spec.md).

## Applies to

**Targets:** [Daily planner](../daily-planner.component.spec.md).

## Criterion

Choose a waiting repair whose follow-up is due. It appears only in the plan. Leave the repair unfinished until a later day. It appears once as a due follow-up. Move the follow-up into the future. The repair leaves Suggestions even if it is overdue. Resume the repair and its overdue deadline takes precedence over the earlier choice. A completed repair appears in neither group.

## Refines

[Resurface unfinished work for a fresh decision](../../../../../specs/requirements/resurface.requirement.spec.md).

## Rationale

A repair that was in yesterday’s plan and is due for follow-up today still represents one decision. Showing the expected reply gives the owner a reason to act.
