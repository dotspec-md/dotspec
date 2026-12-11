---
type: requirement-spec
verification:
  - name: Put a dated repair into Waiting and return another day
    source: ../../tests/acceptance.py#verify_waiting
  - name: Reject an incomplete wait and preserve the existing task
    source: ../../tests/acceptance.py#verify
---
# Record an expected reply and check-back day

## Statement

When the owner records an expected reply and a valid check-back day on an open task, it must move to Waiting with both details. Its home, deadline and any choice for Today must survive.

## Applies to

**Targets:** [My follow-ups](../personal-task-list.system.spec.md#my-follow-ups).

## Criterion

Record “Plumber’s visit time” and Wednesday for a repair due Friday. The repair leaves Open. Waiting shows the saved reply and check-back day. A past day makes follow-up due immediately. A blank reply or invalid day leaves the task open and creates no partial wait.

## Derived from

[Check for a reply from the chosen follow-up day onward](../rules/follow-up.rule.spec.md).

## Supports

[Notice a stalled errand](../jobs/pick-up-work.job.spec.md#notice-a-stalled-errand).

## Rationale

Once I’ve made the call, I should be able to put the repair aside and still know what answer to look for.
