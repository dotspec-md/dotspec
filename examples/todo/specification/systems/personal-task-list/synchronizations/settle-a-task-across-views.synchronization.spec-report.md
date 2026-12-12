---
generated_by: dotspec
type: synchronization-spec-report
source: "../../../../specs/personal-task-list.system.spec.md#settle-a-task-across-views"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Synchronizations](<../personal-task-list.system.spec-report.md#synchronizations>)

# Settle a task across views

## When

### Completed action

**Concept use:** [My tasks](<../concept-uses/my-tasks.concept-use.spec-report.md>)
**Action:** [Complete](<../concepts/task.concept.spec-report.md#complete>)

## Then

### Remove the selection

**Concept use:** [My day plan](<../concept-uses/my-day-plan.concept-use.spec-report.md>)
**Action:** [Remove](<../concepts/day-plan.concept.spec-report.md#remove>)

### Clear the outstanding reply

**Concept use:** [My follow-ups](<../concept-uses/my-follow-ups.concept-use.spec-report.md>)
**Action:** [Clear](<../concepts/follow-up.concept.spec-report.md#clear>)

## Semantics

Apply both effects to the same task as its completion. The owner can see the completed repair in its home list. Its selection and wait are cleared together, including when one was already absent. Reopening the repair keeps its identity, home and any deadline and leaves it open for a fresh decision. If saving fails, all three decisions retain their previous values.

---

[View source](<../../../../specs/personal-task-list.system.spec.md#settle-a-task-across-views>)
