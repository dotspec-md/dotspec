---
generated_by: dotspec
type: interface-spec-report
source: "../../specs/personal-task-list.system.spec.md#task-list-forms"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Interfaces](<../personal-task-list.system.spec-report.md#interfaces>)

# Task list forms

The forms the list owner uses to review and update commitments.

Inbox accepts a title. Named lists keep tasks together across days. Today presents appointments, chosen tasks and suggestions. Open offers work the owner can advance. Waiting shows the expected reply and when to chase it. Completed holds settled errands the owner may reopen. After an accepted change the browser returns to the view where the person submitted it.

## Contracts

[Form template](<../../app/list.html>) supplies the actions and fields. The [return destinations](<../../specs/return-views.csv>) give the browser address after an accepted change.

## Adopts

### Redirect after an accepted form submission

<!-- dotspec-doc {"type":"adopted-provision-report","documents":"../../specs/personal-task-list.system.spec.md#redirect-after-an-accepted-form-submission"} -->

[303 See Other](<https://www.rfc-editor.org/rfc/rfc9110.html#section-15.4.4>).

#### Edition

RFC 9110, June 2022.

#### Applicability

After accepting a change through a task form, Task service redirects the browser to the originating list view.

## Related specifications

**Applies here**

- [Capture a task and open Today promptly](<../requirements/capture-a-task-and-open-today-promptly.requirement.spec-report.md>)
- [Choose and revise today’s tasks](<../requirements/choose-and-revise-today-s-tasks.requirement.spec-report.md>)
- [File a task without losing its progress](<../requirements/file-a-task-without-losing-its-progress.requirement.spec-report.md>)
- [Identify and change a task by keyboard](<../requirements/identify-and-change-a-task-by-keyboard.requirement.spec-report.md>)
- [Recognize today’s commitments](<../requirements/recognize-today-s-commitments.requirement.spec-report.md>)
- [Review a task that is waiting for a reply](<../requirements/review-a-task-that-is-waiting-for-a-reply.requirement.spec-report.md>)
- [Review the current task after a stale action](<../requirements/review-the-current-task-after-a-stale-action.requirement.spec-report.md>)
- [See appointments alongside today’s choices](<../requirements/see-appointments-alongside-today-s-choices.requirement.spec-report.md>)

**Provided by**

- [Personal task list](<../personal-task-list.system.spec-report.md>)

---

[View source](<../../specs/personal-task-list.system.spec.md#task-list-forms>)
