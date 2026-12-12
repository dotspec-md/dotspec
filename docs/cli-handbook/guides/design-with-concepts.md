# Design with concepts

When one user action changes several independent things, give each its own account of state and actions. Then describe how those actions work together.

## What does “complete” change?

The [Task concept](../../../examples/todo/specification/systems/personal-task-list/concepts/task.concept.spec-report.md) describes progress. The [Day plan](../../../examples/todo/specification/systems/personal-task-list/concepts/day-plan.concept.spec-report.md) keeps daily choices. A [Follow-up](../../../examples/todo/specification/systems/personal-task-list/concepts/follow-up.concept.spec-report.md) records a reply the owner is waiting for.

Each concept can answer a different question. Is the task finished? Did I choose it for today? Am I waiting for a reply?

## Specify the coordination

The system names the concept uses **My tasks**, **My day plan** and **My follow-ups**. A [synchronization](../../../examples/todo/specs/personal-task-list.system.spec.md#settle-a-task-across-views) connects completing a task to removing its selection and clearing the outstanding reply.

Try two tasks with the same title. Complete the selected one. The other task must keep its own selection and follow-up. Now compare [discarding a task](../../../examples/todo/specs/personal-task-list.system.spec.md#discard-a-task-across-views). It also loses its home and deadline.

Use [Concepts](../specifications/concepts.md) to describe the actions, identity and state each part owns. Put the coordination where the system brings them together.
