---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/follow-up.requirement.spec.md#review-a-task-that-is-waiting-for-a-reply"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Requirements](<../personal-task-list.system.spec-report.md#requirements>)

# Review a task that is waiting for a reply

## Statement

Each time the owner opens or refreshes Waiting, the list must show each waiting entry’s expected reply, recorded [follow-up date](<../domains/task-lists.domain.spec-report.md#follow-up-day>) and whether follow-up is due under the [follow-up policy](<../rules/check-for-a-reply-from-the-chosen-follow-up-day-onward.rule.spec-report.md>).

The owner can leave the task waiting, change the check-back day, resume the same unfinished task, or complete it after confirming the result.

## Applies to

**Targets:** [Task list forms](<../interfaces/task-list-forms.interface.spec-report.md>).

### Conditions

Use the local calendar day on the computer serving the list when it prepares the page. A page left open overnight is assessed when it is next loaded.

## Criterion

For an entry marked for Friday, Thursday’s view reads **Upcoming**. Friday’s and Saturday’s views read **Follow up now** if the owner is still waiting. In all three cases the owner can see what reply they are chasing. Moving the entry to Open at midnight would violate the promise even if the follow-up date were still visible there.

Silence leaves the repair in Waiting with its saved reply. If the plumber asks for a photo, resuming returns the repair to Open. If the owner verifies the work is finished, completing the repair puts it in Completed and clears the wait.

## Supports

[Notice a stalled errand](<../jobs/pick-up-where-i-left-off.job.spec-report.md#notice-a-stalled-errand>).

## Derived from

[Check for a reply from the chosen follow-up day onward](<../rules/check-for-a-reply-from-the-chosen-follow-up-day-onward.rule.spec-report.md>).

## Rationale

Someone who has already called three shops needs to know which call to make again today and what answer to ask for.

## Evidence

The [form acceptance test](<../../../../tests/acceptance.py>) checks the reply, date and cue for entries dated before, on and after today. The [time-zone cases](<../quality/durability/durability.quality-attribute.sources.md#saved-follow-up-dates-across-time-zones>) cover returning to a saved list on a different local day.

## Verification

- [Check a saved reply across two local days](<../../../../tests/acceptance.py#L769>)
- [Revisit, revise and settle waiting tasks](<../../../../tests/acceptance.py#L221>)

## Related specifications

**Feature**

- [Follow-ups](<../features/follow-ups.feature.spec-report.md>)

---

[View source](<../../../../specs/requirements/follow-up.requirement.spec.md#review-a-task-that-is-waiting-for-a-reply>)
