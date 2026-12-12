# Governing sources

The governing source is the file or passage your team would change to revise a decision. It might be a Markdown statement, an API operation, a decision table or a set of executable examples. Name the source precisely enough that someone reviewing a change can open it.

## When does a test define a requirement?

In [Follow-ups](../../../examples/todo/specification/systems/personal-task-list/features/follow-ups.feature.spec-report.md), the team uses a suite of calendar date examples to define which inputs are accepted. Changing an accepted date means changing the suite. The feature names it under `specifications` and explains the behavior in plain language.

For [Preserve tasks across restart](../../../examples/todo/specification/systems/personal-task-list/requirements/preserve-tasks-across-restart.requirement.spec-report.md), the team defines the required state in Markdown. A separate acceptance test stops the service and compares the recovered tasks. Changing how the test starts the service can leave the requirement intact. The requirement names this check under `verification`.

## Give readers a route

Use a Markdown link for a related explanation or example. Use a named declaration for a source that defines behavior. Use an adoption to name an external provision, its edition and the conditions where it applies. A file can serve different roles for different decisions.

If two files disagree, ask which one a reviewer would approve to change the decision. Resolve that question before copying the wording. [Catalog an existing source](../guides/catalog-a-specification.md) or [associate a procedure](../guides/associate-verification-procedures.md).
