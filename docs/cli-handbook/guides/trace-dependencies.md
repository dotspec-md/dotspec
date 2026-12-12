# Trace dependencies

Read the relationship at each end of a link. A requirement can narrow a broader one, depend on an assumption or apply to several parts of the product. Each has different consequences for a change.

## Follow a save through a restart

Start at [Preserve tasks across restart](../../../examples/todo/specification/systems/personal-task-list/requirements/preserve-tasks-across-restart.requirement.spec-report.md).

| Follow | What to ask |
| --- | --- |
| **Refines** → Resume a partly finished list | Which parts of the broader experience depend on recovery? |
| **Relies on** → The owner returns to the same saved list | What changes if the owner opens a different database? |
| **Applies to** → My lists | Must the name of an empty list survive too? |
| **Verification** → Reopen empty and renamed lists | Where can I observe that case? |

Now follow [Acknowledge after commit](../../../examples/todo/specification/systems/personal-task-list/components/task-application/requirements/acknowledge-after-commit.requirement.spec-report.md) from Task application. If the app starts replying before a commit finishes, a restart after that reply could lose a change.

Trace back to the features that group the requirement. Summarize the dependency in a sentence that predicts a failure. Use the [relationship reference](../../reference/relationships.md) to distinguish what the links mean.
