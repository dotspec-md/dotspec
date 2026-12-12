# How specifications fit together

Open [Task search](../../../examples/todo/specification/systems/personal-task-list/features/task-search.feature.spec-report.md). **Supports** leads to the reason for offering search. **Groups** leads to the user interaction and the requirements that make it useful.

```mermaid
flowchart TB
    subgraph C["Context"]
        J["Job<br/>Remember something for later"]
        O["Job outcome<br/>Fewer forgotten tasks"]
    end
    subgraph F["Functionality"]
        S["Feature<br/>Task search"] -->|groups| U["Use case<br/>Find a task I filed earlier"]
    end
    subgraph R["Requirements"]
        Q["Find tasks across lists"]
    end
    subgraph D["Design"]
        T["My tasks"]
        L["My lists"]
    end
    O -->|supported by| S
    J -->|supported by| U
    S -->|groups| Q
    U -->|step illustrates| Q
    Q -->|applies to| T
    Q -->|applies to| L
    Q -->|verification| V["Search, edit one result<br/>and return to the query"]
```

Each arrow follows a link in the report. From the job outcome, **Supported by** takes you back to Task search. From the first step of the use case, **Illustrates** leads to the requirement that the step demonstrates.

## Read across the diagram

The [job](../../../examples/todo/specification/systems/personal-task-list/jobs/remember-something-for-later.job.spec-report.md) explains why finding an errand matters. The [use case](../../../examples/todo/specification/systems/personal-task-list/use-cases/find-a-task-i-filed-earlier.use-case.spec-report.md) describes how the owner finds it. The [requirement](../../../examples/todo/specification/systems/personal-task-list/requirements/find-tasks-across-lists.requirement.spec-report.md) settles whether a completed task should appear. The feature also groups a [second requirement](../../../examples/todo/specification/systems/personal-task-list/requirements/identify-and-change-a-task-by-keyboard.requirement.spec-report.md) for distinguishing tasks with the same title when using a keyboard.

Follow **Applies to** from the requirement to **My tasks** and **My lists**. These are uses of two concepts in this system. Follow **Verification** from the same requirement to a procedure that searches for a task, edits one match and repeats the search.

## Locate the work in the system

A system defines the boundary. A component takes responsibility for part of the work. Domains describe areas of activity, such as daily planning, that can involve several components. A rule governs a decision. A quality attribute helps readers find requirements about the same concern.

[Choose the right type](../guides/choose-a-specification-type.md) to record a new decision or [look up a relationship](../../reference/relationships.md) to connect it to existing work.
