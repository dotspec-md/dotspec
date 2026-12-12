# Explore the To-do app

It’s Monday. You chose **Return library books** for today, then ran out of time. The books are due Friday. What should appear when you open the app on Tuesday?

## Predict Tuesday’s plan

Open [Personal task list](../../../examples/todo/specification/systems/personal-task-list/personal-task-list.system.spec-report.md) and find the goal about making a realistic plan. Follow [What needs attention today](../../../examples/todo/specs/rules/attention.rule.spec.md) and compare three tasks.

| Monday | Tuesday |
| --- | --- |
| You left the books in your plan. | The app suggests them because you previously chose them. |
| You removed the parcel from Today. | It stays available in its list. |
| You’re waiting for a pickup time and chose Tuesday to check back. | The app suggests following up. |

The new plan starts empty. You still decide which suggestions fit.

## Choose a route through the example

- [Trace a feature](trace-a-feature.md) from a forgotten parcel to a keyboard check.
- [Change a business rule](change-a-business-rule.md) and watch a test fail, then pass.
- [Verify behavior across a restart](check-what-survives-a-restart.md) using the same saved list.

To use your own tasks, follow [Run the app](../../../examples/todo/README.md#run-the-app).
