---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../../../app/internal/application/specs/requirements/acknowledge-after-commit.requirement.spec.md#acknowledge-after-commit"
---
[Personal task list](<../../../personal-task-list.system.spec-report.md>) › [Task application](<../task-application.component.spec-report.md>) › [Requirements](<../requirements.md>)

# Acknowledge after commit

## Statement

The task application must record each change in a single commit to the local database and acknowledge it to the browser only after that commit succeeds.

## Applies to

**Targets:** [Task application](<../task-application.component.spec-report.md>).

### Conditions

The browser submits a change through [Task list forms](<../../../interfaces/task-list-forms.interface.spec-report.md>). The application signals success to the web handler, which acknowledges acceptance by redirecting the browser to the destination defined by the forms.

## Criterion

A redirect after a failed write, or while the write can still roll back, violates this requirement. So does an error response after which any part of the change is saved, such as a failed Complete that leaves a waiting errand in Open without its expected reply. An error response that leaves every entry as it was, including a waiting errand’s reply and follow-up day, meets it.

## Derived from

[Preserve tasks across restart](<../../../requirements/preserve-tasks-across-restart.requirement.spec-report.md>). The service’s redirect is the point after which the owner can stop the process and rely on that promise.

## Rationale

A successful response tells the person that it is safe to close the task list.

## Evidence

The [form acceptance test](<../../../../../../tests/acceptance.py>) submits Complete for a waiting errand and makes the database reject the write that would mark it completed. A second case submits Resume and makes the database reject removal of the waiting details. Each submission returns the error “Could not access the task list.” without a redirect. Waiting still shows the same entry, expected reply and follow-up day. The restart scenario in that test checks the saved entries after acknowledged changes. Inspect the [transaction coordinator](<../../../../../../app/internal/application/application.go>) and [HTTP handler](<../../../../../../app/internal/web/web.go>) to verify that every path to the success redirect passes through a successful commit.

## Verification

- [Reject a failed change and recover the waiting task and its selection](<../../../../../../tests/acceptance.py#L539>)
- [Recover acknowledged changes after a process stop](<../../../../../../tests/acceptance.py#L221>)

## Related specifications

**Quality attribute**

- [Durability](<../../../quality/durability/durability.quality-attribute.spec-report.md>)

---

[View source](<../../../../../../app/internal/application/specs/requirements/acknowledge-after-commit.requirement.spec.md#acknowledge-after-commit>)
