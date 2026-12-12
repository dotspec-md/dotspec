---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/restart.requirement.spec.md#preserve-tasks-across-restart"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Requirements](<../personal-task-list.system.spec-report.md#requirements>)

# Preserve tasks across restart

## Statement

After the service acknowledges a change, stopping and restarting it on the same
database must preserve each surviving entry’s identity, title and state. Its home list, deadline and outstanding selection day must also survive. Named lists keep their current names even when empty. Today is evaluated against the current local day when the owner returns. For a waiting entry, the expected reply and follow-up date must also survive. Deleted entries must stay absent.

## Applies to

**Targets:** [My tasks](<../concept-uses/my-tasks.concept-use.spec-report.md>), [My lists](<../concept-uses/my-lists.concept-use.spec-report.md>), [My deadlines](<../concept-uses/my-deadlines.concept-use.spec-report.md>), [My follow-ups](<../concept-uses/my-follow-ups.concept-use.spec-report.md>) and [My day plan](<../concept-uses/my-day-plan.concept-use.spec-report.md>).

### Conditions

A local file on functioning storage, with each form submission acknowledged
before the process stops.

## Criterion

### Measure

Use the acknowledged changes to establish which entries should survive and in which view. Match each identity across all three views after restart. Count a discrepancy for each identity that is missing, appears unexpectedly or more than once, or has a different title, state or saved waiting detail. Compare each home, deadline and outstanding selection day separately, along with the saved list names. A task can appear both in its home list and in Today. The cue for the saved date is assessed on the day of return under [Review a task that is waiting for a reply](<review-a-task-that-is-waiting-for-a-reply.requirement.spec-report.md>).

### Target

Zero discrepancies across Open, Waiting and Completed, in list names and membership, in deadlines and in the saved selection day.

## Refines

[Resume a partly finished list](<resume-a-partly-finished-list.requirement.spec-report.md>).

## Relies on

[The owner returns to the same saved list](<../assumptions.md#the-owner-returns-to-the-same-saved-list>).

## Supports

[Less reconstruction](<../jobs/pick-up-where-i-left-off.job.spec-report.md#less-reconstruction>).

## Evidence

The [library and parcel scenario](<../../../../specs/return-to-errands.feature>) specifies what remains after restarting and reopening a completed errand.

The [restart acceptance test](<../../../../tests/acceptance.py>) records entries in Open, Waiting and Completed through the forms, kills the service process without a clean shutdown and starts it again on the same database. It compares each view’s identities and titles with the acknowledged list. A missing, duplicated or unexpected entry fails the run, as would the return of either entry deleted before the stop. For both waiting entries it also compares the expected reply and follow-up date. The test does not stop the service during a change or simulate a power loss.

## Rationale

A list that loses track of earlier decisions forces the person to reconstruct them.

## Verification

- [Reopen empty and renamed lists](<../../../../tests/acceptance.py#L635>)
- [Reassess saved deadlines on the next day](<../../../../tests/acceptance.py#L734>)
- [Restart acceptance test](<../../../../tests/acceptance.py#L221>)
- [Reopen a saved plan and filed tasks](<../../../../tests/acceptance.py#L335>)

## Related specifications

**Basis for**

- [Acknowledge after commit](<../components/task-application/requirements/acknowledge-after-commit.requirement.spec-report.md>)

**Feature**

- [Follow-ups](<../features/follow-ups.feature.spec-report.md>)
- [Inbox and lists](<../features/inbox-and-lists.feature.spec-report.md>)
- [Quick capture](<../features/quick-capture.feature.spec-report.md>)
- [Task completion](<../features/task-completion.feature.spec-report.md>)

**Quality attribute**

- [Durability](<../quality/durability/durability.quality-attribute.spec-report.md>)

---

[View source](<../../../../specs/requirements/restart.requirement.spec.md#preserve-tasks-across-restart>)
