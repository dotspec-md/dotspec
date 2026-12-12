# What belongs in a specification?

Include decisions that affect whether the team would accept an implementation. Give each decision a home where a change can be reviewed. Link to examples, research and observations where they help a reader understand or assess it.

## Which subject owns the decision?

Use the [four groups](../guides/choose-a-specification-type.md) to locate a decision. A rule in **Context** can define when a task is overdue. A use case in **Functionality** describes reviewing the list. Under **Requirements**, specify which overdue tasks must appear. A component in **Design** can take responsibility for selecting them.

A use case describes what an actor does and how the system responds. An alternate path can live inside it. If the same result matters to several interactions, give it an independent requirement and link to it from each place it matters.

For example, a person may finish a task or file it in another list. Both changes must survive a restart once the service acknowledges them. [Preserve tasks across restart](../../../examples/todo/specification/systems/personal-task-list/requirements/preserve-tasks-across-restart.requirement.spec-report.md) states the shared condition once.

## How do the pieces form a product specification?

Each independently maintained subject has a Markdown entry point. The system report brings those subjects together. A native contract can define part of the behavior and stay in its original format.

Consider four files about the same concern.

| File | What changes if you edit it? |
| --- | --- |
| [Quality model](../../../examples/todo/specs/quality-models/personal-data.quality-model.md) | A reusable definition of durability |
| [System quality attribute](../../../examples/todo/specs/quality/durability/durability.quality-attribute.spec.md) | Which information matters in this application |
| [Restart requirement](../../../examples/todo/specs/requirements/restart.requirement.spec.md) | The details the service must retain |
| A test log | What a reviewer knows about one run |

If the log records lost tasks, investigate the implementation and the test before revising the requirement. See [Choosing a specification type](../guides/choose-a-specification-type.md).
