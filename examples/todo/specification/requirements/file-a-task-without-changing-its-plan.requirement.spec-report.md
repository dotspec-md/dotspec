---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/filing.requirement.spec.md#file-a-task-without-changing-its-plan"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Requirements](<../personal-task-list.system.spec-report.md#requirements>)

# File a task without changing its plan

## Statement

A title must suffice to capture an open task in [Inbox](<../domains/task-lists.domain.spec-report.md#inbox>). Moving it to a named list must preserve its identity, status and membership in Today.

## Applies to

**Targets:** [Task list forms](<../interfaces/task-list-forms.interface.spec-report.md>).

## Criterion

File the selected library task in Errands. It disappears from Inbox, remains selected in Today, and appears under the same identity in Errands. The unselected parcel stays in Inbox.

## Supports

[Less interruption](<../jobs/remember-something-for-later.job.spec-report.md#less-interruption>).

## Rationale

The owner may have time to jot down an errand before they know where to file it. Tidying the Inbox later should preserve the decision they already made about today.

## Verification

- [File an errand while planning the day](<../../tests/acceptance.py#L295>)

## Related specifications

**Feature**

- [Today’s plan](<../features/today-s-plan.feature.spec-report.md>)

**Quality attribute**

- [Usability](<../quality/usability/usability.quality-attribute.spec-report.md>)

---

[View source](<../../specs/requirements/filing.requirement.spec.md#file-a-task-without-changing-its-plan>)
