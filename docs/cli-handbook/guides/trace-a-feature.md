# Trace a feature

You remember “parcel” but have forgotten where you filed the errand. There are two tasks called **Mail parcel**. Which one still needs doing?

## Follow Task search

1. Start at [Task search](../../../examples/todo/specification/systems/personal-task-list/features/task-search.feature.spec-report.md). Under **Supports**, find the outcome about forgotten tasks. Why might listing only unfinished tasks leave the owner unsure?
2. Follow [Find a task I filed earlier](../../../examples/todo/specification/systems/personal-task-list/use-cases/find-a-task-i-filed-earlier.use-case.spec-report.md). The Work task is complete. The Errands task is still open. Read what happens if another tab changes it before the owner acts.
3. Open [Find tasks across lists](../../../examples/todo/specification/systems/personal-task-list/requirements/find-tasks-across-lists.requirement.spec-report.md). Predict the results for “ PARcel ”, including the spaces. Both tasks match. Each result needs enough context to tell it apart.
4. Read the [keyboard requirement](../../../examples/todo/specification/systems/personal-task-list/requirements/identify-and-change-a-task-by-keyboard.requirement.spec-report.md). Follow **Verification** to see how the browser check identifies controls.

## Try to break the feature

Imagine both search results have the right visible titles, but the controls announce identical names. Which part of the specification catches the defect? Return to the feature. It groups both requirements because finding a match and acting on the right match are separate checks.
