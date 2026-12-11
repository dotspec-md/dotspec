---
type: concept-spec
specifications:
  - name: Renaming an entry by identity
    defines: concepts
    source: rename.als#rename
    verification:
      - name: Check preservation of other titles
        source: rename.als#OtherTitlesSurvive
      - name: Run the bounded rename model
        source: ../../tests/acceptance.py#check_alloy
      - name: Rename one task through the forms
        source: ../../tests/acceptance.py#verify_rename
---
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

### Capture

Create an unfinished task with a new identity and the supplied title. Trim surrounding whitespace. A blank title leaves the collection unchanged.

### Rename

Give the selected task a new title. The [rename model](#specification.renaming-an-entry-by-identity) defines which titles survive.

#### Inputs

The selected task and proposed title.

#### Guards

The trimmed title contains text.

#### Rejections

An empty title leaves the task unchanged.

### Complete

Record that the owner considers the selected unfinished task settled.

### Reopen

Return a completed task to unfinished work under the same identity.

### Discard

Remove the selected task. Capturing the same words later creates a new task.

## Effects table

| Action | Selected task after success | Other tasks |
| --- | --- | --- |
| Capture | New identity, supplied title, unfinished | Unchanged |
| Rename | New title, same completion state | Unchanged |
| Complete | Completed, same title | Unchanged |
| Reopen | Unfinished, same title | Unchanged |
| Discard | Absent | Unchanged |
