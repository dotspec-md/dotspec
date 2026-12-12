---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/wait.requirement.spec.md#record-an-expected-reply-and-check-back-day"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Requirements](<../personal-task-list.system.spec-report.md#requirements>)

# Record an expected reply and check-back day

## Statement

When the owner records an expected reply and a valid check-back day on an open task, it must move to Waiting with both details. Its home, deadline and any choice for Today must survive.

## Applies to

**Targets:** [My follow-ups](<../concept-uses/my-follow-ups.concept-use.spec-report.md>).

## Criterion

Record “Plumber’s visit time” and Wednesday for a repair due Friday. The repair leaves Open. Waiting shows the saved reply and check-back day. A past day makes follow-up due immediately. A blank reply or invalid day leaves the task open and creates no partial wait.

## Derived from

[Check for a reply from the chosen follow-up day onward](<../rules/check-for-a-reply-from-the-chosen-follow-up-day-onward.rule.spec-report.md>).

## Supports

[Notice a stalled errand](<../jobs/pick-up-where-i-left-off.job.spec-report.md#notice-a-stalled-errand>).

## Rationale

Once I’ve made the call, I should be able to put the repair aside and still know what answer to look for.

## Verification

- [Put a dated repair into Waiting and return another day](<../../../../tests/acceptance.py#L769>)
- [Reject an incomplete wait and preserve the existing task](<../../../../tests/acceptance.py#L221>)

## Related specifications

**Feature**

- [Follow-ups](<../features/follow-ups.feature.spec-report.md>)

---

[View source](<../../../../specs/requirements/wait.requirement.spec.md#record-an-expected-reply-and-check-back-day>)
