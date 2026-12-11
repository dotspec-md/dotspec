---
type: requirement-spec
verification:
  - name: Identify controls on tasks with the same title
    source: ../../tests/browser_quality.py#keyboard_journey
  - name: Search, edit one result and return to the query
    source: ../../tests/acceptance.py#verify_search
---
# Find tasks across lists

## Statement

The owner must be able to find each task by any nonempty part of its title across all lists and states, ignoring letter case and surrounding spaces in the query. Each match must identify its home and progress.

## Applies to

**Targets:** [My tasks](../personal-task-list.system.spec.md#my-tasks) and [My lists](../personal-task-list.system.spec.md#my-lists).

## Criterion

Search for “ PARcel ”. Open, waiting and completed matches appear once each. Two tasks with the same title remain individually identifiable. Rename one so that its title no longer matches. The same query shows the other matches and preserves their progress.

A blank query returns no tasks. A query that matches nothing gives a clear empty result.

## Supports

[Fewer forgotten tasks](../jobs/remember-for-later.job.spec.md#fewer-forgotten-tasks) and [Less reconstruction](../jobs/pick-up-work.job.spec.md#less-reconstruction).

## Rationale

I may remember the parcel long after I’ve forgotten whether I filed it with my errands or my work tasks.
