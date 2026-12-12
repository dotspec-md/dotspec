# Review an implementation

Take one requirement through the code and a run of the product. Identify what would prove the implementation wrong before looking at the green checks.

## Can the owner safely close the app?

[Preserve tasks across restart](../../../examples/todo/specs/requirements/restart.requirement.spec.md) applies after the service acknowledges a change. [Acknowledge after commit](../../../examples/todo/specification/systems/personal-task-list/components/task-application/requirements/acknowledge-after-commit.requirement.spec-report.md) puts the ordering decision in Task application.

1. Locate the response that tells the owner the save succeeded. Follow the write through its commit and failure paths. Could the response get ahead of the save?
2. Inspect the procedure. Does it stop the service after acknowledgement, reopen the same database and compare identities? Counting tasks would miss a replacement.
3. [Run the restart check](check-what-survives-a-restart.md) against the proposed revision. Compare what the procedure observed with the requirement’s full criterion.

## State the limit of the review

Record the revision, the observed result and any unchecked conditions. A restart on functioning local storage tells you little about loss of the disk. If stakeholders expect recovery after disk loss, that is a question about scope to raise before approval.

[Verification and validation](../explanations/verification-and-validation.md) explains how those two judgments differ.
