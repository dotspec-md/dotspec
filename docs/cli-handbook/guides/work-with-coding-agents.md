# Work with coding agents

Give the agent a question, a place to start and a way to demonstrate the result. A feature name alone leaves the agent to guess which details matter.

## Start with a read-only task

For a project with a generated specification, adapt this request.

> Open the system report and follow Task search to the requirements governing duplicate titles. Find the editable sources and the verification procedures. Explain how a keyboard user can tell two “Mail parcel” tasks apart. Cite the passages that decide the behavior and identify anything they leave open. Wait before editing.

Compare the answer with [the feature](../../../examples/todo/specification/systems/personal-task-list/features/task-search.feature.spec-report.md) and both linked requirements.

## Give the change a boundary

> Fix the duplicate-title regression without changing which tasks match. Add a test that operates on one result and checks the other is unchanged. Run the relevant checks, report their outcomes and list anything you couldn’t exercise.

For an intentional change in behavior, agree on the revised requirement first. Ask for the source diff and the rebuilt report alongside the implementation. Review the actual test output. A successful `dotspec check` only tells you about the specifications.

[Set up project instructions](agent-instructions.md) to give future sessions the same starting point.
