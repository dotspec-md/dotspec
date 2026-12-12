---
generated_by: dotspec
type: synchronization-spec-report
source: "../../../../specs/personal-task-list.system.spec.md#file-a-new-task"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Synchronizations](<../personal-task-list.system.spec-report.md#synchronizations>)

# File a new task

## When

### Captured action

**Concept use:** [My tasks](<../concept-uses/my-tasks.concept-use.spec-report.md>)
**Action:** [Capture](<../concepts/task.concept.spec-report.md#capture>)

## Then

### Assign the home

**Concept use:** [My lists](<../concept-uses/my-lists.concept-use.spec-report.md>)
**Action:** [File](<../concepts/task-list.concept.spec-report.md#file>)

## Semantics

File the new task in the chosen list, creating a new named home if requested. Default to the current named list when capturing there and to Inbox elsewhere. If the owner also chose Today, include that choice in the same save. A failed save leaves neither a task nor a selection behind.

---

[View source](<../../../../specs/personal-task-list.system.spec.md#file-a-new-task>)
