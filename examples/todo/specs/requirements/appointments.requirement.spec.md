---
type: requirement-spec
quality_attributes: [fault-tolerance]
verification:
  - name: Refresh the calendar during planning
    source: ../../tests/acceptance.py#verify_daily_plan
---
# See appointments alongside today’s choices

## Statement

When a calendar is configured, Today must show that local day's appointments in time order. The owner changes appointments in the external calendar. Refreshing Today reads the current schedule and preserves task selections.

## Criterion

Moving the dentist appointment from 14:00 to 15:30 in the calendar changes its displayed time on refresh. It has no task actions. An empty day shows no appointments. An unreadable or malformed calendar reports that the calendar is unavailable while the owner can still use the plan. Choose the parcel during the outage. Restore the calendar with a new appointment time and refresh Today. Both the books and the parcel must still be chosen, alongside the restored schedule.

## Applies to

**Targets:** [Task list forms](../personal-task-list.system.spec.md#task-list-forms).

## Rationale

A changed appointment can free up an afternoon or use it up. The owner needs the latest time to decide whether the library visit still fits.
