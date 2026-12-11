---
generated_by: dotspec
type: rule-spec-report
source: "../../specs/rules/follow-up.rule.spec.md#check-for-a-reply-from-the-chosen-follow-up-day-onward"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Rules](<../personal-task-list.system.spec-report.md#rules>)

# Check for a reply from the chosen follow-up day onward

## Statement

An expected reply is due for follow-up on the chosen day and each day afterward while the owner is still waiting.

## Applies to

**Targets:** [My checklist](<../concept-uses/my-checklist.concept-use.spec-report.md>).

The person chooses a day to check back for each reply they are waiting for. Reaching that day leaves the commitment waiting. The owner can choose to follow up today while the task stays in Waiting. When a reply arrives, the owner decides whether to resume or complete the task.

## Authority

The [follow-up decision table](<check-for-a-reply-from-the-chosen-follow-up-day-onward.rule.sources.md#follow-up-decision-table>) defines the date comparison for this example. The person keeping the list chooses the date for each outstanding reply.

## Rationale

Suppose my guest arrives on Friday. I choose Wednesday to chase the plumber so I still have time to find someone else. A message on Tuesday asking for a photo gives me work to do straight away. Silence on Saturday still leaves me owing my guest a repair or a new arrangement.

## Related specifications

[Show which replies need follow-up](<../requirements/show-which-replies-need-follow-up.requirement.spec-report.md>) sets the observable result when the person opens the list.

**Basis for**

- [Show which replies need follow-up](<../requirements/show-which-replies-need-follow-up.requirement.spec-report.md>)

## Rules

### Linked

- [Follow-up decision table](<../../specs/rules/follow-up.csv>)

---

[View source](<../../specs/rules/follow-up.rule.spec.md#check-for-a-reply-from-the-chosen-follow-up-day-onward>)
