---
type: requirement-spec
quality_attributes: [durability]
verification:
  - name: Restart acceptance test
    source: ../../tests/acceptance.py#verify
  - name: Reopen a saved plan and filed tasks
    source: ../../tests/acceptance.py#verify_daily_plan
---
# Preserve tasks across restart

## Statement

After the service acknowledges a change, stopping and restarting it on the same
database must preserve each surviving entry’s identity, title and state. Its filed list and most recent selected day must also survive. Today is evaluated against the current local day when the owner returns. For a waiting entry, the expected reply and follow-up date must also survive. Deleted entries must stay absent.

## Refines

[Resume a partly finished list](resume-list.requirement.spec.md).

## Relies on

[The owner returns to the same saved list](../personal-task-list.system.spec.md#the-owner-returns-to-the-same-saved-list).

## Supports

[Less reconstruction](../jobs/pick-up-work.job.spec.md#less-reconstruction).

## Applies to

**Targets:** [My tasks](../personal-task-list.system.spec.md#my-tasks).

### Conditions

A local file on functioning storage, with each form submission acknowledged
before the process stops.

## Criterion

### Measure

Use the acknowledged changes to establish which entries should survive and in which view. Match each identity across all three views after restart. Count a discrepancy for each identity that is missing, appears unexpectedly or more than once, or has a different title, state or saved waiting detail. Compare the home list and selected day separately. A task can appear both in its home list and in Today. The cue for the saved date is assessed on the day of return under [Review a task that is waiting for a reply](follow-up.requirement.spec.md).

### Target

Zero discrepancies across Open, Waiting and Completed, in list membership and in the saved selection day.

## Evidence

The [library and parcel scenario](../return-to-errands.feature) specifies what remains after restarting and reopening a completed errand.

The [restart acceptance test](../../tests/acceptance.py) records entries in Open, Waiting and Completed through the forms, kills the service process without a clean shutdown and starts it again on the same database. It compares each view’s identities and titles with the acknowledged list. A missing, duplicated or unexpected entry fails the run, as would the return of either entry deleted before the stop. For both waiting entries it also compares the expected reply and follow-up date. The test does not stop the service during a change or simulate a power loss.

## Rationale

A list that loses track of earlier decisions forces the person to reconstruct them.
