---
type: rule-spec
specifications:
  - name: Follow-up decision table
    defines: rules
    source: follow-up.csv
    verification:
      - name: Check the cue before, on and after the chosen day
        source: ../../tests/acceptance.py#verify_follow_up_rule
---
# Check for a reply from the chosen follow-up day onward

## Statement

An expected reply is due for follow-up on the chosen day and each day afterward while the owner is still waiting.

## Applies to

**Targets:** [My follow-ups](../personal-task-list.system.spec.md#my-follow-ups).

The person chooses a day to check back for each reply they are waiting for. Reaching that day leaves the commitment waiting. The owner can choose to follow up today while the task stays in Waiting. When a reply arrives, the owner decides whether to resume or complete the task.

## Authority

The [follow-up decision table](#specification.follow-up-decision-table) defines the date comparison for this example. The person keeping the list chooses the date for each outstanding reply.

## Rationale

Suppose my guest arrives on Friday. I choose Wednesday to chase the plumber so I still have time to find someone else. A message on Tuesday asking for a photo gives me work to do straight away. Silence on Saturday still leaves me owing my guest a repair or a new arrangement.

## Related specifications

[Review a task that is waiting for a reply](../requirements/follow-up.requirement.spec.md) sets the observable result when the person opens the list.
