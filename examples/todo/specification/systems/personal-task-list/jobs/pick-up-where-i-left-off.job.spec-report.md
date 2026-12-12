---
generated_by: dotspec
type: job-spec-report
source: "../../../../specs/jobs/pick-up-work.job.spec.md#pick-up-where-i-left-off"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Jobs](<../personal-task-list.system.spec-report.md#jobs>)

# Pick up where I left off

## Job

After a break, work out what I finished, what I can act on, and what I’m waiting for. I can get going again when I know my next action.

## Performer

[List owner](<../personal-task-list.system.spec-report.md#list-owner>).

## Situation

Yesterday I went to the library and left the parcel by the door. Before I go out again, I want to know which errand is still mine to do. Sometimes I need to check a reply too. If the plumber asks for a photo, it’s my turn. If they confirm the repair and the sink works, I can cross it off.

## Supports

[Reduce the effort of figuring out what still needs attention](<../goals.md#reduce-the-effort-of-figuring-out-what-still-needs-attention>).

## Steps

### Recall outstanding work

<!-- dotspec-doc {"type":"job-step-spec-report","documents":"../../../../specs/jobs/pick-up-work.job.spec.md#recall-outstanding-work"} -->

**Stage:** locate

Find the errands I left open and any replies I was expecting, even if I only remember a few words of a task. My notes, a parcel by the door, or a message from the plumber might jog my memory.

**Applies here**

- [Less reconstruction](<#less-reconstruction>)

### Check what remains

<!-- dotspec-doc {"type":"job-step-spec-report","documents":"../../../../specs/jobs/pick-up-work.job.spec.md#check-what-remains"} -->

**Stage:** monitor

Compare what I last recorded with what actually happened. I returned the books, but the parcel still needs mailing. If I’m waiting for a reply, check whether it’s time to follow up.

**Applies here**

- [Less reconstruction](<#less-reconstruction>)

#### Outcomes

##### Notice a stalled errand

<!-- dotspec-doc {"type":"desired-outcome-spec-report","documents":"../../../../specs/jobs/pick-up-work.job.spec.md#notice-a-stalled-errand"} -->

Reduce the time a task goes unattended after the day I chose to check for a reply.

**Supported by**

- [Follow-ups](<../features/follow-ups.feature.spec-report.md>)
- [Record an expected reply and check-back day](<../requirements/record-an-expected-reply-and-check-back-day.requirement.spec-report.md>)
- [Review a task that is waiting for a reply](<../requirements/review-a-task-that-is-waiting-for-a-reply.requirement.spec-report.md>)
- [Review dated tasks in order](<../requirements/review-dated-tasks-in-order.requirement.spec-report.md>)

### Identify my next action

<!-- dotspec-doc {"type":"job-step-spec-report","documents":"../../../../specs/jobs/pick-up-work.job.spec.md#identify-my-next-action"} -->

**Stage:** confirm

Decide what I can take up now. If the plumber needs a photo, I can send one. If the repair is finished, I can turn to the parcel.

## Outcomes

### Less reconstruction

<!-- dotspec-doc {"type":"desired-outcome-spec-report","documents":"../../../../specs/jobs/pick-up-work.job.spec.md#less-reconstruction"} -->

**ID:** less-reconstruction

Reduce the time it takes after an interruption to identify the next outstanding action.

**Supported by**

- [Find tasks across lists](<../requirements/find-tasks-across-lists.requirement.spec-report.md>)
- [Preserve tasks across restart](<../requirements/preserve-tasks-across-restart.requirement.spec-report.md>)
- [Resume a partly finished list](<../requirements/resume-a-partly-finished-list.requirement.spec-report.md>)
- [Review the current task after a stale action](<../requirements/review-the-current-task-after-a-stale-action.requirement.spec-report.md>)
- [Task completion](<../features/task-completion.feature.spec-report.md>)
- [Task search](<../features/task-search.feature.spec-report.md>)

#### Applies to

[Recall outstanding work](<#recall-outstanding-work>) and [Check what remains](<#check-what-remains>).

## Evidence

Ask someone who resumed a task after a break what they consulted and how they knew whose turn it was. The [return scenario](<../use-cases/follow-up-on-an-expected-reply.use-case.spec-report.md>) illustrates how a reply can change their next action.

## Related specifications

**Supported by**

- [Follow up on an expected reply](<../use-cases/follow-up-on-an-expected-reply.use-case.spec-report.md>)
- [My follow-ups](<../concept-uses/my-follow-ups.concept-use.spec-report.md>)
- [My lists](<../concept-uses/my-lists.concept-use.spec-report.md>)
- [Record a reply I’m waiting for](<../use-cases/record-a-reply-i-m-waiting-for.use-case.spec-report.md>)
- [Work through a list and pick up where I stopped](<../use-cases/work-through-a-list-and-pick-up-where-i-stopped.use-case.spec-report.md>)

---

[View source](<../../../../specs/jobs/pick-up-work.job.spec.md#pick-up-where-i-left-off>)
