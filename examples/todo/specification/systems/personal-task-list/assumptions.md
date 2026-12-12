---
generated_by: dotspec
---
[Personal task list](<personal-task-list.system.spec-report.md>)

# Assumptions

## The owner returns to the same saved list

<!-- dotspec-doc {"type":"assumption-spec-report","documents":"../../../specs/personal-task-list.system.spec.md#the-owner-returns-to-the-same-saved-list"} -->

[View section source](<../../../specs/personal-task-list.system.spec.md#the-owner-returns-to-the-same-saved-list>)

The person returns to the same writable database file.

**Relied on by**

- [Preserve tasks across restart](<requirements/preserve-tasks-across-restart.requirement.spec-report.md>)

### Basis

The owner names the database file when starting the service, or accepts `todo.sqlite` in its working directory. Reopening that file brings back the saved list. Starting with a new database file opens an empty list.

### Applicability

Each return to the list on the owner's computer, including after the service restarts.
