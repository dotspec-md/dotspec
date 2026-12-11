# Specify measurable quality requirements

Choose a user action that suffers when quality falls short. “The app is fast” gives a tester no way to decide whether the delay they saw was acceptable.

## Define the observation

The To-do [response-time requirement](../../../examples/todo/specs/requirements/response-time.requirement.spec.md) sets separate budgets for capturing a task and opening Today.

| Interaction | Start | Finish | 95th percentile |
| --- | --- | --- | --- |
| Capture | Submit the form | Inbox displays the new title | ≤ 150 ms |
| Open Today | Activate the link | The chosen task can be removed | ≤ 125 ms |

Both observations allow time for the browser to paint. A server timing alone would miss a slow update on the page.

## State where the target holds

Record the reference machine, browser, data volume and load. Here the procedure starts with 200 tasks, discards five warm-up pairs and measures 30 more pairs. Compute each percentile separately. A fast capture can’t compensate for a slow Today view.

Explain where the budgets came from and when to revisit them. Link the requirement to its [quality attribute](../specifications/system-quality-attributes.md). A reviewer should be able to repeat the measurement and recognize when a different workload makes the comparison inconclusive.
