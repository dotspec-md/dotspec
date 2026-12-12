# Generated specifications

A generated specification is a reading view of the decisions in a project. The sources may be spread across directories owned by different teams. The report lets a reader start with the system and follow links without knowing those paths.

## Read a system or component report

Expand **On this page**. **Context** explains the problem and its boundaries. **Functionality** leads to features and use cases. **Requirements** brings the statements and quality attributes together. **Design** leads to concepts, architecture and contracts. A group appears only when the report has something to show there.

A component can have a separate requirements index. Look under **Browse specifications** for collections with their own pages.

## Three ways into the same decision

In the [To-do system report](../../../examples/todo/specification/systems/personal-task-list/personal-task-list.system.spec-report.md), try one of these routes.

- **Features → Task completion** shows the interactions and requirements involved in finishing work.
- **Quality Attributes → Durability** brings together requirements about retaining data.
- **Requirements → Preserve tasks across restart** opens the behavior directly.

On the [requirement page](../../../examples/todo/specification/systems/personal-task-list/requirements/preserve-tasks-across-restart.requirement.spec-report.md), read the statement together with its conditions and criterion. Follow **Verification** to a procedure or **View source** to the editable declaration.

## Which files should change?

An author edits the source and regenerates the report. A reviewer reads both diffs. If a source changed but the old report remains, a whole-project check can detect the discrepancy.

A [snapshot](../guides/export-snapshots.md) gives a tool a structured account of the selection, including inspection findings. A [report](../guides/generate-reports.md) gives people a route through those decisions. If your test runner supplies [verification results](../guides/record-verification-results.md), the report can show those observations beside each procedure.
