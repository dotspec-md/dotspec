# Specify user interactions

Write a use case around a result a person wants from the system. Stop when they can tell they’ve achieved it.

In [Find a task I filed earlier](../../../examples/todo/specs/use-cases/find-task.use-case.spec.md), the list owner is at the post office with two tasks named “Mail parcel.” One is already complete. Finding both is only part of the job.

## Walk through the interaction

1. Name the primary actor, their goal, the system and the trigger.
2. Write the main success scenario as a conversation. The owner searches, the list identifies each match, the owner completes one task and the list shows the updated results.
3. At each step ask what could go differently. If another tab changed the task at step 2, describe the condition and how the owner recovers under **Extensions**.
4. Describe what must hold on success and what must hold even if the owner stops. Opening a result must leave it in its home list.

Read the steps aloud without naming controls. Could someone use a different interface and still recognize the interaction? Link the requirements each step illustrates so readers can find the exact rules. See [Use cases](../specifications/use-cases.md) for how dotspec applies Alistair Cockburn’s approach.
