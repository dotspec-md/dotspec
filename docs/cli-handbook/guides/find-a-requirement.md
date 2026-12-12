# Find a requirement

Start with the question you need to answer. “Should completed tasks appear in search?” is easier to investigate than “Which file implements search?”

1. In the [system report](../../../examples/todo/specification/systems/personal-task-list/personal-task-list.system.spec-report.md#features), open **Task search**. If you already know the requirement’s title, go straight to **Requirements** instead.
2. Read the [feature](../../../examples/todo/specification/systems/personal-task-list/features/task-search.feature.spec-report.md) to check that it covers the interaction. Follow **Find tasks across lists** for the matching behavior.
3. Read the [statement and criterion](../../../examples/todo/specification/systems/personal-task-list/requirements/find-tasks-across-lists.requirement.spec-report.md). “Across all lists and states” includes completed tasks. The example query checks that each match appears once.
4. Check adjacent requirements. Someone using a keyboard must also be able to distinguish the actions on two tasks with identical titles.

For implementation, follow **View source** and inspect linked contracts or rules. For review, follow **Verification** to see what the existing procedures check.

You should now be able to point a teammate to the line that settles the question. If the line doesn't exist, [record what still needs a decision](identify-unresolved-decisions.md).
