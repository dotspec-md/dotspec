# Concepts

In the To-do example, finishing an errand and deleting it both take it off the open list. Why have two actions? A person who finds more to do can reopen the finished errand with its original identity and title. Deleting the entry removes it altogether. From the open list alone, those outcomes look identical. [Checklist actions and effects](../../../examples/todo/specs/concepts/checklist.concept.spec.md#effects-table).

A **concept**, in Daniel Jackson’s sense, is a unit of behavior a person can understand through the purpose it serves. The purpose of Checklist is to let someone decide what they can do next, which replies to chase and which commitments are settled. A checkbox gives someone a way to mark an entry complete. Understanding Checklist also lets them predict where the entry goes and what they can do with it later. [Jackson, “Concept criteria,” “Two sides of a coin” and “The criteria” (2023)](https://essenceofsoftware.com/tutorials/concept-basics/criteria/).

## What must the concept remember?

An **operational principle** tells a characteristic story in which using the concept delivers its benefit. Here a person asks a plumber for a visit time and turns to another errand while waiting. They resume the repair when the plumber asks for a photo, complete it, and reopen it when the sink leaks again. For that story to work, an entry must have an identity that survives completion. The list must distinguish open, waiting and completed entries, and a waiting entry must keep the reply the person needs and the day they chose to chase it. If completion discarded the entry, there would be nothing for Reopen to act on. Adding another entry with the same title would give the person a new entry to track. [Checklist operational principle](../../../examples/todo/specs/concepts/checklist.concept.spec.md#operational-principles).

This is how the actions give the **abstract state** its shape. State captures the distinctions that affect what an action can do or what someone can observe afterward. Checklist can explain reopening without saying which database holds an entry or how the completed list looks. Jackson illustrates state with relations. In dotspec, authors can describe the same distinctions in ordinary Markdown, so a reviewer can reason through the actions before a storage design exists. [Jackson, “Concept state,” “The Role of State” (2023)](https://essenceofsoftware.com/tutorials/concept-basics/state/) · [Checklist state](../../../examples/todo/specs/concepts/checklist.concept.spec.md#state).

## Why name a use of a concept?

The Checklist definition makes sense wherever someone needs to track unfinished work. In the To-do system, **My checklist** names a particular use of that definition for one person’s tasks. A different system might use Checklist twice, once for equipment to pack and once for inspections to finish. Both uses could share the meaning of Complete and Reopen while referring to different entries. dotspec gives each use a name in its system or component so a reader can tell which one participates in an interaction. The concept file alone leaves that choice open. Even a single use gives a promise a subject: the restart requirement and the follow-up rule target My checklist, not every system that adopts Checklist. [My checklist in the To-do system](../../../examples/todo/specs/personal-task-list.system.spec.md#my-checklist).

## Specify a concept

From the project directory, run `dotspec new concept checklist`, using your own slug. Choose a short story in which someone gains the benefit named under **Purpose**.

### Connect the actions to a purpose

Under **Operational principles**, follow an errand from completion to reopening. What must still be true when the person finds more work to do? Under **State**, record the identity and status the checklist must remember. Give each action its own heading under **Actions** and say what changes and what survives. For example, completing an entry preserves its identity and clears its waiting details. [Checklist state and actions](../../../examples/todo/specs/concepts/checklist.concept.spec.md#state)

### Try a different history

Give a reviewer two errands with the same title. Complete the first, rename the second, then reopen the first. Can the reviewer predict which title they’ll see? If a stale action must be rejected, describe its **Guards** and **Rejections**. Run `dotspec check` from the project directory. Where a system adopts the concept, name its use under **Concept uses** and link its **Definition** to the concept file. [My checklist](../../../examples/todo/specs/personal-task-list.system.spec.md#my-checklist)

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
