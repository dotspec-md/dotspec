---
type: requirement-spec
quality_attributes: [fault-tolerance]
verification:
  - name: Refresh the calendar during planning
    source: ../../tests/acceptance.py#verify_daily_plan
---
# See appointments alongside today’s choices

## Statement

When a calendar is configured, Today must show the start, end and title of each appointment on the local day in start-time order. Refreshing Today reads the current export and preserves task selections.

## Criterion

Changing the visit from 14:00–15:00 to 15:30–16:30 in the [calendar export](../calendar.md) changes its displayed times on refresh. It has no task actions. An empty day reports that there are no appointments. Without a configured calendar, Today presents the plan alone. An unreadable or malformed calendar reports that the calendar is unavailable while the owner can still use the plan. Choose the parcel during the outage. Restore the calendar with a new appointment time and refresh Today. Both the books and the parcel must still be chosen, alongside the restored schedule.

## Applies to

**Targets:** [Task list forms](../personal-task-list.system.spec.md#task-list-forms) and [Appointment schedule](../personal-task-list.system.spec.md#appointment-schedule).

## Supports

[Less time deciding what still fits](../jobs/plan-my-day.job.spec.md#less-time-deciding-what-still-fits).

## Rationale

A changed appointment can free up an afternoon or use it up. The owner needs the latest time to decide whether the library visit still fits.
