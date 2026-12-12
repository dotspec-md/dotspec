# Traceability

Traceability lets someone follow a decision in either direction. Starting with a requirement, you can ask why it exists. Starting with a proposed change, you can ask which other decisions you need to revisit.

## What a link establishes

The [Task completion feature](../../../examples/todo/specification/systems/personal-task-list/features/task-completion.feature.spec-report.md) groups the [restart requirement](../../../examples/todo/specification/systems/personal-task-list/requirements/preserve-tasks-across-restart.requirement.spec-report.md). The [Follow-ups feature](../../../examples/todo/specification/systems/personal-task-list/features/follow-ups.feature.spec-report.md) groups it too. If someone proposes retaining only task titles and completion status, both features belong in the review. The follow-up date and expected reply expose what the proposal would lose.

A feature can group a requirement even when another part of the system maintains it. **Applies to** identifies the subjects the requirement covers. **Refines** tells you which broader requirement it makes more precise. **Supports** explains the goal or outcome it serves.

## What still needs judgment

Each connection is a claim made by an author. An absent link might mean the decisions are independent, or someone may have missed a dependency. Inspect related users, data and failure cases before declaring a change isolated.

Use [Trace dependencies](../guides/trace-dependencies.md) for a change review and [Relationships](../../reference/relationships.md) for the exact place to declare each connection.
