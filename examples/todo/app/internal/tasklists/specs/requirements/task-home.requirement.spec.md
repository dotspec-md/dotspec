---
type: requirement-spec
verification:
  - name: File one of two tasks with the same title
    source: ../../../../../tests/acceptance.py#verify_task_across_views
---
# Keep a task’s identity and progress when filing

## Statement

Moving a task must change only its home list and preserve its identity, progress, deadline and outstanding reply.

## Applies to

**Targets:** [Task lists](../task-lists.component.spec.md).

## Criterion

Move a waiting repair to Home while another task has the same title. Home contains the original waiting repair with its expected reply and follow-up day. The other task stays in Inbox.

## Refines

[File a task without losing its progress](../../../../../specs/requirements/filing.requirement.spec.md).

## Rationale

The owner files the repair to find it at home. Having to record the plumber’s reply details again would turn filing into a change of progress.
