# Specify business rules

Separate the decision from what each part of the product does with it. Follow-up becomes due on the chosen day and stays due while the owner waits. Whether Today suggests it or a list labels it is a separate question.

## Write down the cases

In To-do, compare today with the saved follow-up date while the owner is waiting for a reply.

| Today | Follow-up status |
| --- | --- |
| Before the chosen date | Upcoming |
| On the chosen date | Due |
| After the chosen date | Due |

The [rule](../../../examples/todo/specs/rules/follow-up.rule.spec.md) points to the [decision table](../../../examples/todo/specs/rules/follow-up.csv) that defines these cases. The [display requirement](../../../examples/todo/specs/requirements/follow-up.requirement.spec.md) uses the decision to tell the owner when to act. Being due doesn’t complete the task.

## Check for gaps

Pick Wednesday as the follow-up day. Ask what Tuesday, Wednesday and Thursday each return, then ask what happens if the reply already arrived and the owner completed the task. That last case tests the rule’s scope.

If the table governs the decision, keep the rows there and reference it from the [rule specification](../specifications/rules.md). A second copy in a requirement can drift when the policy changes.
