---
generated_by: dotspec
type: use-case-spec-report
source: "../../../../specs/use-cases/track-reply.use-case.spec.md#record-a-reply-im-waiting-for"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Use cases](<../personal-task-list.system.spec-report.md#use-cases>)

# Record a reply I’m waiting for

## Goal

Put a task aside until I hear back or it is time to follow up.

## Primary actor

[List owner](<../personal-task-list.system.spec-report.md#list-owner>).

## Trigger

On Monday I ask the plumber for a visit time. I’ve promised my guest a working sink by Friday.

## Main success scenario

<!-- dotspec-doc {"type":"scenario-spec-report","documents":"../../../../specs/use-cases/track-reply.use-case.spec.md#main-success-scenario"} -->

1. I find “Fix the guest sink” in Home. Its deadline is Friday.
2. I record that I’m waiting for the plumber’s visit time and want to check back on Wednesday.
3. Waiting shows the repair with the expected reply and Wednesday marked Upcoming. The repair is still due Friday.
   - **Illustrates:** [Record an expected reply and check-back day](<../requirements/record-an-expected-reply-and-check-back-day.requirement.spec-report.md>).

## Extensions

[I forget the check-back day](<#i-forget-the-check-back-day>) · [I meant to check yesterday](<#i-meant-to-check-yesterday>)

### I forget the check-back day

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/track-reply.use-case.spec.md#i-forget-the-check-back-day"} -->

#### Condition

At step 2 I enter the expected reply and leave the date blank.

#### Handling

1. The form asks for the date and keeps the reply I entered. I can supply Wednesday and try again.
   - **Illustrates:** [Correct an invalid entry without losing the draft](<../requirements/correct-an-invalid-entry-without-losing-the-draft.requirement.spec-report.md>).

### I meant to check yesterday

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/track-reply.use-case.spec.md#i-meant-to-check-yesterday"} -->

#### Condition

At step 2 my intended follow-up day has already passed.

#### Handling

1. I enter that day. Waiting shows that I should [check for the reply](<follow-up-on-an-expected-reply.use-case.spec-report.md>) now.

## Success guarantees

I can close the list knowing which reply I’m waiting for and when I want to check back.

## Minimal guarantees

If the list rejects my change, the task keeps its previous state and deadline.

## Goal level

User task.

## System boundary

**Subject system:** [Personal task list](<../personal-task-list.system.spec-report.md>).

## Involves

[My tasks](<../concept-uses/my-tasks.concept-use.spec-report.md>), [My follow-ups](<../concept-uses/my-follow-ups.concept-use.spec-report.md>), [My deadlines](<../concept-uses/my-deadlines.concept-use.spec-report.md>).

## Supports

[Pick up where I left off](<../jobs/pick-up-where-i-left-off.job.spec-report.md>).

## Sequence

I can set a deadline before or after starting the wait. The list needs both an expected reply and a day to [start the follow-up](<../concepts/follow-up.concept.spec-report.md#wait-for-reply>).

## Verification

- [Record a reply I’m waiting for](<../../../../tests/acceptance.py#L769>)

## Related specifications

**Feature**

- [Follow-ups](<../features/follow-ups.feature.spec-report.md>)

---

[View source](<../../../../specs/use-cases/track-reply.use-case.spec.md#record-a-reply-im-waiting-for>)
