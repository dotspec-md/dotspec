# Concepts

In the To-do example, finishing an errand and deleting it both take it off the open list. Why have two actions? A person who finds more to do can reopen the finished errand with its original identity and title. Deleting the entry removes it altogether. From the open list alone, those outcomes look identical. [Task actions and effects](../../../examples/todo/specs/concepts/task.concept.spec.md#effects-table).

A **concept**, in Daniel Jackson’s sense, is a unit of behavior a person can understand through the purpose it serves. Task lets someone record work and establish whether it is finished. Follow-up serves a different purpose. It remembers whose reply is needed and when to check back. A checkbox gives someone a way to mark an entry complete. Understanding Task also lets them predict where the entry goes and what they can do with it later. [Jackson, “Concept criteria,” “Two sides of a coin” and “The criteria” (2023)](https://essenceofsoftware.com/tutorials/concept-basics/criteria/).

## Worked example

This excerpt from To-do shows why a task needs an identity. If a title identified the task, completing one of two errands called “Return the parcel” could complete the wrong one.

```markdown task.concept.spec.md wrap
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
```

[View complete source](../../../examples/todo/specs/concepts/task.concept.spec.md) · [View generated report](../../../examples/todo/specification/systems/personal-task-list/concepts/task.concept.spec-report.md)

## What must the concept remember?

An **operational principle** tells a characteristic story in which using the concept delivers its benefit. Suppose I complete the library errand, then discover another book in my bag. Reopening the errand restores the same task. To support that story, Task must remember identity and completion. A second errand can have exactly the same title and remain untouched. [Task operational principle](../../../examples/todo/specs/concepts/task.concept.spec.md#operational-principles).

This is how the actions give the **abstract state** its shape. State captures the distinctions that affect what an action can do or what someone can observe afterward. Task can explain reopening without saying which database holds an entry or how the completed list looks. Jackson illustrates state with relations. In dotspec, authors can describe the same distinctions in ordinary Markdown, so a reviewer can reason through the actions before a storage design exists. [Jackson, “Concept state,” “The Role of State” (2023)](https://essenceofsoftware.com/tutorials/concept-basics/state/) · [Task state](../../../examples/todo/specs/concepts/task.concept.spec.md#state).

## Why name a use of a concept?

The personal task list calls its use of Task **My tasks**. **My day plan** selects from those same tasks, while **My follow-ups** remembers expected replies. If I complete a waiting repair I chose for today, the system clears the selection and the wait together. The separate definitions tell me what each action means. The system’s synchronization tells me when one action entails the others. [Named uses](../../../examples/todo/specs/personal-task-list.system.spec.md#concept-uses) · [Settle a task across views](../../../examples/todo/specs/personal-task-list.system.spec.md#settle-a-task-across-views).

## Specify a concept

From the project directory, run `dotspec new concept task`, using your own slug. Choose a short story in which someone gains the benefit named under **Purpose**.

### Connect the actions to a purpose

Under **Operational principles**, follow an errand from completion to reopening. What must still be true when the person finds more work to do? Under **State**, record the identity and status the concept must remember. Give each action its own heading under **Actions** and say what changes and what survives. For example, completing an entry preserves its identity and title. [Task state and actions](../../../examples/todo/specs/concepts/task.concept.spec.md#state)

### Try a different history

Give a reviewer two errands with the same title. Complete the first, rename the second, then reopen the first. Can the reviewer predict which title they’ll see? If a stale action must be rejected, describe its **Guards** and **Rejections**. Run `dotspec check` from the project directory. Where a system adopts the concept, name its use under **Concept uses** and link its **Definition** to the concept file. [My tasks](../../../examples/todo/specs/personal-task-list.system.spec.md#my-tasks)

## Format reference

| Part | Format |
| --- | --- |
| Default file path | `specs/concepts/<slug>.concept.spec.md` |
| Required frontmatter | `type: concept-spec` |
| Optional frontmatter keys | `id`, `specifications`, `verification` |
| Title | One nonempty level-one heading before the sections |
| Level-two headings from `dotspec new concept` | `Purpose`, `State`, `Actions`, `Operational principles` |
| Other recognized level-two headings | `Adopts`, `Authority`, `Derived from`, `Effects table`, `Evidence`, `Open questions`, `Related specifications`, `Relies on`, `Specification system`, `Supports` |

All level-two headings are optional for parsing. Run `dotspec check` for advice about missing content.
