---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../../../app/internal/tasklists/specs/requirements/task-home.requirement.spec.md#keep-a-tasks-identity-and-progress-when-filing"
---
[Personal task list](<../../../personal-task-list.system.spec-report.md>) › [Task lists](<../task-lists.component.spec-report.md>) › [Requirements](<../requirements.md>)

# Keep a task’s identity and progress when filing

## Statement

Moving a task must change only its home list and preserve its identity, progress, deadline and outstanding reply.

## Applies to

**Targets:** [Task lists](<../task-lists.component.spec-report.md>).

## Criterion

Move a waiting repair to Home while another task has the same title. Home contains the original waiting repair with its expected reply and follow-up day. The other task stays in Inbox.

## Refines

[File a task without losing its progress](<../../../requirements/file-a-task-without-losing-its-progress.requirement.spec-report.md>).

## Rationale

The owner files the repair to find it at home. Having to record the plumber’s reply details again would turn filing into a change of progress.

## Verification

- [File one of two tasks with the same title](<../../../../../../tests/acceptance.py#L412>)

---

[View source](<../../../../../../app/internal/tasklists/specs/requirements/task-home.requirement.spec.md#keep-a-tasks-identity-and-progress-when-filing>)
