---
generated_by: dotspec
type: use-case-spec-report
source: "../../../../specs/use-cases/review-reply.use-case.spec.md#follow-up-on-an-expected-reply"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Use cases](<../personal-task-list.system.spec-report.md#use-cases>)

# Follow up on an expected reply

## Goal

Decide who has the next action after I’ve been waiting for a reply.

## Primary actor

[List owner](<../personal-task-list.system.spec-report.md#list-owner>).

## Trigger

On Wednesday I return to the repair I [left in Waiting](<record-a-reply-i-m-waiting-for.use-case.spec-report.md>). Today suggests following up with the plumber.

## Main success scenario

<!-- dotspec-doc {"type":"scenario-spec-report","documents":"../../../../specs/use-cases/review-reply.use-case.spec.md#main-success-scenario"} -->

1. I check which reply I expected and when I said I would follow up. I see “Plumber’s visit time” and Wednesday.
   - **Illustrates:** [Review a task that is waiting for a reply](<../requirements/review-a-task-that-is-waiting-for-a-reply.requirement.spec-report.md>).
2. I check my messages. The plumber needs a photo of the sink.
3. I resume the repair. It appears in Open, ready for me to send the photo. The old wait is gone.
   - **Illustrates:** [Resume](<../concepts/follow-up.concept.spec-report.md#resume>).

## Extensions

[No reply yet](<#no-reply-yet>) · [The repair is finished](<#the-repair-is-finished>) · [I need more time](<#i-need-more-time>)

### No reply yet

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/review-reply.use-case.spec.md#no-reply-yet"} -->

#### Condition

At step 2 there’s no message from the plumber.

#### Handling

1. I call and decide to check again on Thursday. I update the follow-up day. Waiting shows Thursday and the sink is still due Friday.
   - **Illustrates:** [Update follow-up](<../concepts/follow-up.concept.spec-report.md#update-follow-up>).

### The repair is finished

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/review-reply.use-case.spec.md#the-repair-is-finished"} -->

#### Condition

At step 2 the plumber reports that the work is done.

#### Handling

1. I check the sink and complete the task. It stays in Home, leaves Waiting and drops off today’s plan.
   - **Illustrates:** [Complete](<../concepts/task.concept.spec-report.md#complete>).

### I need more time

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/review-reply.use-case.spec.md#i-need-more-time"} -->

#### Condition

At step 2 I can’t verify the answer yet.

#### Handling

1. I keep the repair in Waiting. The saved reply and follow-up day still tell me what to check.

## Success guarantees

I know whether I can act, should keep waiting or have finished the repair. The next visit reflects that decision.

## Minimal guarantees

If the save fails, the earlier reply and check-back date survive together with any selection for Today.

## Goal level

User task.

## System boundary

**Subject system:** [Personal task list](<../personal-task-list.system.spec-report.md>).

## Involves

[My tasks](<../concept-uses/my-tasks.concept-use.spec-report.md>), [My follow-ups](<../concept-uses/my-follow-ups.concept-use.spec-report.md>) and [My day plan](<../concept-uses/my-day-plan.concept-use.spec-report.md>).

## Supports

[Pick up where I left off](<../jobs/pick-up-where-i-left-off.job.spec-report.md>).

## Sequence

I can act on a reply before the follow-up day. [Reaching that day](<../rules/check-for-a-reply-from-the-chosen-follow-up-day-onward.rule.spec-report.md>) prompts a check. I decide what happens next.

## Verification

- [Follow up on an expected reply](<../../../../tests/acceptance.py#L769>)

## Related specifications

**Feature**

- [Follow-ups](<../features/follow-ups.feature.spec-report.md>)

---

[View source](<../../../../specs/use-cases/review-reply.use-case.spec.md#follow-up-on-an-expected-reply>)
