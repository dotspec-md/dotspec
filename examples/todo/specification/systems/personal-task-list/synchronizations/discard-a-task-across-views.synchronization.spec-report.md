---
generated_by: dotspec
type: synchronization-spec-report
source: "../../../../specs/personal-task-list.system.spec.md#discard-a-task-across-views"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Synchronizations](<../personal-task-list.system.spec-report.md#synchronizations>)

# Discard a task across views

## When

### Discarded action

**Concept use:** [My tasks](<../concept-uses/my-tasks.concept-use.spec-report.md>)
**Action:** [Discard](<../concepts/task.concept.spec-report.md#discard>)

## Then

### Release membership

**Concept use:** [My lists](<../concept-uses/my-lists.concept-use.spec-report.md>)
**Action:** [Remove a discarded task](<../concepts/task-list.concept.spec-report.md#remove-a-discarded-task>)

### Withdraw the choice

**Concept use:** [My day plan](<../concept-uses/my-day-plan.concept-use.spec-report.md>)
**Action:** [Remove](<../concepts/day-plan.concept.spec-report.md#remove>)

### End the wait

**Concept use:** [My follow-ups](<../concept-uses/my-follow-ups.concept-use.spec-report.md>)
**Action:** [Clear](<../concepts/follow-up.concept.spec-report.md#clear>)

### Remove the deadline

**Concept use:** [My deadlines](<../concept-uses/my-deadlines.concept-use.spec-report.md>)
**Action:** [Clear deadline](<../concepts/deadline.concept.spec-report.md#clear-deadline>)

## Semantics

Discarding the task removes its membership and any selection, follow-up and deadline together. Its home list survives even if it becomes empty. A later task with the same title starts with a new identity.

---

[View source](<../../../../specs/personal-task-list.system.spec.md#discard-a-task-across-views>)
