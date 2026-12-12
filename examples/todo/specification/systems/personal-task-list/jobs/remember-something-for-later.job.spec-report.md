---
generated_by: dotspec
type: job-spec-report
source: "../../../../specs/jobs/remember-for-later.job.spec.md#remember-something-for-later"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Jobs](<../personal-task-list.system.spec-report.md#jobs>)

# Remember something for later

## Job

Put something I need to do somewhere I’ll find it again, so I can go back to what I was doing. I can leave the decision about when to do it for later.

## Performer

[List owner](<../personal-task-list.system.spec-report.md#list-owner>).

## Situation

While I’m making breakfast I remember the parcel I need to mail. I could put it by the door or write “Mail the parcel” on my list. Either would let me get on with breakfast.

## Supports

[Make tasks easy to capture and find again](<../goals.md#make-tasks-easy-to-capture-and-find-again>).

## Steps

### Name what I need to remember

<!-- dotspec-doc {"type":"job-step-spec-report","documents":"../../../../specs/jobs/remember-for-later.job.spec.md#name-what-i-need-to-remember"} -->

Leave enough detail that I’ll recognize the task later. “Mail the parcel” tells me more than “Parcel.”

**Applies here**

- [Less interruption](<#less-interruption>)

### Leave myself a cue

<!-- dotspec-doc {"type":"job-step-spec-report","documents":"../../../../specs/jobs/remember-for-later.job.spec.md#leave-myself-a-cue"} -->

Choose somewhere I will look again and put the task there. Once I trust I can find it, I can turn back to breakfast.

**Applies here**

- [Fewer forgotten tasks](<#fewer-forgotten-tasks>)
- [Less interruption](<#less-interruption>)

### Find the task again

<!-- dotspec-doc {"type":"job-step-spec-report","documents":"../../../../specs/jobs/remember-for-later.job.spec.md#find-the-task-again"} -->

When I’m heading out, I need to find the parcel errand and tell whether I already mailed it, even if I’ve forgotten where I put my note.

**Applies here**

- [Fewer forgotten tasks](<#fewer-forgotten-tasks>)

## Outcomes

### Less interruption

<!-- dotspec-doc {"type":"desired-outcome-spec-report","documents":"../../../../specs/jobs/remember-for-later.job.spec.md#less-interruption"} -->

Reduce the time between remembering a task and getting back to what I was doing.

**Supported by**

- [Capture a task and open Today promptly](<../requirements/capture-a-task-and-open-today-promptly.requirement.spec-report.md>)
- [Capture a task with just a title](<../requirements/capture-a-task-with-just-a-title.requirement.spec-report.md>)
- [Correct an invalid entry without losing the draft](<../requirements/correct-an-invalid-entry-without-losing-the-draft.requirement.spec-report.md>)
- [Identify and change a task by keyboard](<../requirements/identify-and-change-a-task-by-keyboard.requirement.spec-report.md>)
- [Quick capture](<../features/quick-capture.feature.spec-report.md>)

#### Applies to

[Name what I need to remember](<#name-what-i-need-to-remember>) and [Leave myself a cue](<#leave-myself-a-cue>).

### Fewer forgotten tasks

<!-- dotspec-doc {"type":"desired-outcome-spec-report","documents":"../../../../specs/jobs/remember-for-later.job.spec.md#fewer-forgotten-tasks"} -->

Reduce the chance that an errand slips my mind before I next have a chance to do it.

**Supported by**

- [Create and rename a list](<../requirements/create-and-rename-a-list.requirement.spec-report.md>)
- [File a task without losing its progress](<../requirements/file-a-task-without-losing-its-progress.requirement.spec-report.md>)
- [Find tasks across lists](<../requirements/find-tasks-across-lists.requirement.spec-report.md>)
- [Inbox and lists](<../features/inbox-and-lists.feature.spec-report.md>)
- [Task search](<../features/task-search.feature.spec-report.md>)

#### Applies to

[Leave myself a cue](<#leave-myself-a-cue>) and [Find the task again](<#find-the-task-again>).

## Evidence

Ask someone about the last task they remembered in the middle of something else. Where did they leave it, and how did they find it again? The [capture scenario](<../use-cases/capture-a-task-before-i-forget.use-case.spec-report.md>) illustrates putting an errand down. The [Inbox review](<../use-cases/sort-out-the-tasks-i-ve-collected.use-case.spec-report.md>) shows what happens when I return later to clarify or file it. The [search scenario](<../use-cases/find-a-task-i-filed-earlier.use-case.spec-report.md>) asks whether a few remembered words are enough to recover the right task.

## Related specifications

**Supported by**

- [Capture a task before I forget](<../use-cases/capture-a-task-before-i-forget.use-case.spec-report.md>)
- [Find a task I filed earlier](<../use-cases/find-a-task-i-filed-earlier.use-case.spec-report.md>)
- [My tasks](<../concept-uses/my-tasks.concept-use.spec-report.md>)
- [Organize a list](<../use-cases/organize-a-list.use-case.spec-report.md>)
- [Sort out the tasks I’ve collected](<../use-cases/sort-out-the-tasks-i-ve-collected.use-case.spec-report.md>)

---

[View source](<../../../../specs/jobs/remember-for-later.job.spec.md#remember-something-for-later>)
