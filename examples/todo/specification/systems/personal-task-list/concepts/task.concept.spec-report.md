---
generated_by: dotspec
type: concept-spec-report
source: "../../../../specs/concepts/task.concept.spec.md#task"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Concepts](<../personal-task-list.system.spec-report.md#concepts>)

# Task

## Purpose

Remember one piece of work and tell whether it still needs doing.

## Operational principles

I capture two tasks called “Return the parcel”. When I mail the first, I complete that task. The second is still unfinished. If I checked the wrong one, I reopen the same task and correct my mistake.

## State

Each task has a distinct identity, a title and a completion state. A new collection is empty.

### Invariants

Renaming, completing and reopening a task preserve its identity. Discarding a task ends that identity. No action on one task changes another with the same title.

## Actions

[Capture](<#capture>) · [Rename](<#rename>) · [Complete](<#complete>) · [Reopen](<#reopen>) · [Discard](<#discard>)

### Capture

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/task.concept.spec.md#capture"} -->

Create an unfinished task with a new identity and the supplied title. Trim surrounding whitespace. A blank title leaves the collection unchanged.

### Rename

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/task.concept.spec.md#rename"} -->

Give the selected task a new title. The [rename model](<task.concept.sources.md#renaming-an-entry-by-identity>) defines which titles survive.

#### Inputs

The selected task and proposed title.

#### Guards

The trimmed title contains text.

#### Rejections

An empty title leaves the task unchanged.

### Complete

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/task.concept.spec.md#complete"} -->

Record that the owner considers the selected unfinished task settled.

### Reopen

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/task.concept.spec.md#reopen"} -->

Return a completed task to unfinished work under the same identity.

### Discard

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/task.concept.spec.md#discard"} -->

Remove the selected task. Capturing the same words later creates a new task.

## Effects table

| Action | Selected task after success | Other tasks |
| --- | --- | --- |
| Capture | New identity, supplied title, unfinished | Unchanged |
| Rename | New title, same completion state | Unchanged |
| Complete | Completed, same title | Unchanged |
| Reopen | Unfinished, same title | Unchanged |
| Discard | Absent | Unchanged |

## Concepts

### Linked

- [Renaming an entry by identity](<../../../../specs/concepts/rename.als#L1>)

## Verification

- [Renaming an entry by identity](<../../../../specs/concepts/rename.als#L1>)
  - [Check preservation of other titles](<../../../../specs/concepts/rename.als#L14>)
  - [Run the bounded rename model](<../../../../tests/acceptance.py#L884>)
  - [Rename one task through the forms](<../../../../tests/acceptance.py#L679>)

## Related specifications

**Used as**

- [My tasks](<../concept-uses/my-tasks.concept-use.spec-report.md>)

---

[View source](<../../../../specs/concepts/task.concept.spec.md#task>)
