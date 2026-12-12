# Identify affected requirements

Before changing a feature, describe one case where the user would see a different result. Use that difference to decide what to review.

Suppose Today will start suggesting waiting tasks with overdue deadlines, even before the chosen follow-up day.

## Find what changes

1. Read [What needs attention today](../../../examples/todo/specs/rules/attention.rule.spec.md). Today currently respects the decision to wait. Find the row for an earlier selection, an upcoming follow-up and an overdue deadline in the [decision table](../../../examples/todo/specs/rules/attention.csv).
2. Check the [requirement for resurfacing work](../../../examples/todo/specs/requirements/resurface.requirement.spec.md). Which suggestions would the owner see? What reason would appear?
3. Follow the [Follow-ups feature](../../../examples/todo/specification/systems/personal-task-list/features/follow-ups.feature.spec-report.md) to other uses of the same dates. Would the Waiting list now say the reply is due early?
4. Find the planner and the procedure that exercises the table. Both are candidates for a change.

## Draw a line around the proposal

Record what would change, what should stay the same and what needs a decision. If only Today changes, the saved follow-up day and the date rule can stay intact. Add a check that proves it. Look for other consumers in code as well. The report can only show declared links.
