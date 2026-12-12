# Interpret verification results

First identify the product revision and conditions under review. Then check each procedure separately. A result for the right test on the wrong revision leaves the current question open.

## Read the observations

Suppose you’re reviewing the [restart requirement](../../../examples/todo/specification/systems/personal-task-list/requirements/preserve-tasks-across-restart.requirement.spec-report.md#verification) for a local database on build 42.

| What you find | What you can conclude |
| --- | --- |
| A pass on build 41 | The previous build passed that run. You still need evidence for 42. |
| A failure on 42 with matching conditions | Open the observation and identify which saved detail changed. |
| A pass and a failure on 42 | Both observations matter. Compare inputs, timing and environment before deciding. |
| An inconclusive run on 42 | There is a record of an attempt. It settles neither outcome. |
| No matching result for reopening empty lists | Coverage of that procedure is still missing, even if other checks passed. |

If the selection includes a specification revision, check that too. An observation can be relevant to the product yet predate a change to its acceptance criterion.

Report the conclusion with its limits. “The saved task retained its identity in this run” is more useful than “durability verified.” [Review the implementation](review-an-implementation.md) for cases the evidence leaves open.
