---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/search.requirement.spec.md#find-tasks-across-lists"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Requirements](<../personal-task-list.system.spec-report.md#requirements>)

# Find tasks across lists

## Statement

The owner must be able to find each task by any nonempty part of its title across all lists and states, ignoring letter case and surrounding spaces in the query. Each match must identify its home and progress.

## Applies to

**Targets:** [My tasks](<../concept-uses/my-tasks.concept-use.spec-report.md>) and [My lists](<../concept-uses/my-lists.concept-use.spec-report.md>).

## Criterion

Search for “ PARcel ”. Open, waiting and completed matches appear once each. Two tasks with the same title remain individually identifiable. Rename one so that its title no longer matches. The same query shows the other matches and preserves their progress.

A blank query returns no tasks. A query that matches nothing gives a clear empty result.

## Supports

[Fewer forgotten tasks](<../jobs/remember-something-for-later.job.spec-report.md#fewer-forgotten-tasks>) and [Less reconstruction](<../jobs/pick-up-where-i-left-off.job.spec-report.md#less-reconstruction>).

## Rationale

I may remember the parcel long after I’ve forgotten whether I filed it with my errands or my work tasks.

## Verification

- [Identify controls on tasks with the same title](<../../../../tests/browser_quality.py#L34>)
- [Search, edit one result and return to the query](<../../../../tests/acceptance.py#L700>)

## Related specifications

**Feature**

- [Task search](<../features/task-search.feature.spec-report.md>)

---

[View source](<../../../../specs/requirements/search.requirement.spec.md#find-tasks-across-lists>)
