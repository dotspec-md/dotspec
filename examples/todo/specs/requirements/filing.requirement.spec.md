---
type: requirement-spec
quality_attributes: [usability]
verification:
  - name: File an errand while planning the day
    source: ../../tests/acceptance.py#verify_daily_plan
---
# File a task without changing its plan

## Statement

A title must suffice to capture an open task in [Inbox](../domains/task-lists.domain.spec.md#inbox). Moving it to a named list must preserve its identity, status and membership in Today.

## Criterion

File the selected library task in Errands. It disappears from Inbox, remains selected in Today, and appears under the same identity in Errands. The unselected parcel stays in Inbox.

## Supports

[Less interruption](../jobs/remember-for-later.job.spec.md#less-interruption).

## Applies to

**Targets:** [Task list forms](../personal-task-list.system.spec.md#task-list-forms).

## Rationale

The owner may have time to jot down an errand before they know where to file it. Tidying the Inbox later should preserve the decision they already made about today.
