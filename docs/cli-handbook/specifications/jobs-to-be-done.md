# Jobs to be done

A job is what a performer seeks to accomplish or change in particular circumstances, whichever solution they use. In To-do, the owner could look at a wall calendar and the parcel by the door, check how late the library stays open, and decide to return the books today. Choosing what to take on is the job. Arriving at a plan they can act on is how the owner knows they’re finished. [Decide what I can get done today](../../../examples/todo/specs/jobs/plan-my-day.job.spec.md).

## Worked example

This excerpt from To-do describes a decision the list owner could make on paper. If the wording required opening an app, it would already assume a solution.

```markdown plan-my-day.job.spec.md wrap
---
type: job-spec
---
# Decide what I can get done today

## Job

Choose what matters and fits in the time I have today. I’m ready to get on with the day when I know what I’ll take on and what I can leave for later.

## Performer

[List owner](../personal-task-list.system.spec.md#list-owner).

## Situation

I have library books to return, a parcel to mail and a dentist appointment at two. The books are due Friday. Today looks like a good day to return them because the library is near the dentist. The parcel can wait. I could make that choice over breakfast with a paper calendar and a note by the door.

## Supports

[Help me make a realistic plan for today](../personal-task-list.system.spec.md#help-me-make-a-realistic-plan-for-today).
```

[View complete source](../../../examples/todo/specs/jobs/plan-my-day.job.spec.md) · [View generated report](../../../examples/todo/specification/systems/personal-task-list/jobs/decide-what-i-can-get-done-today.job.spec-report.md)

## Choose a useful perspective

**How does the performer judge success across different solutions?** For requirements discovery, the handbook starts with the functional job in Anthony Ulwick's *Outcome-Driven Innovation* (ODI). Mapping its steps gives researchers places to look for desired outcomes. For someone returning to the repair errand, one criterion is the time it takes to identify the next outstanding action. ODI research asks performers how important that criterion is and how satisfied they are with current approaches. Keep those ratings with the dated study so readers know whose judgment they represent. See *Jobs to Be Done: Theory to Practice* (2016, revised 2023), chs. 2 and 4. [Ulwick on customer needs](https://strategyn.com/customer-needs-through-a-jobs-to-be-done-lens/).

**What progress explains a particular choice?** Clayton Christensen's theory asks why an approach fits someone's circumstances. The same person may use a notebook for private errands and exchange texts with a guest about the repair. The texts might help coordinate access (functional progress), ease worry (emotional progress), or show the guest they can count on the person (social progress). Their account can reveal which of these mattered. [Christensen Institute on Jobs to Be Done](https://www.christenseninstitute.org/theory/jobs-to-be-done/).

The questions can inform each other. If one person switched tools because they lost track of who owed the next action, a researcher has a reason to ask other performers how they monitor a commitment. The switch explains one choice. Its frequency and importance across performers remain open. [Jim Kalbach on functional jobs and aspirations](https://experiencinginformation.com/2020/10/23/drills-and-milkshakes-say-yes-to-the-mess/).

## The universal job map

Bettencourt and Ulwick originally described eight stages common to every job. In the revised *Jobs to Be Done: Theory to Practice* (2023), ch. 4, p. 93, Ulwick allows that a job may involve only some of them. The stages can reveal work hidden on either side of an obvious activity. Consider a broader job as a teaching example. I promised a guest a working sink by Friday. I call the plumber on Monday and decide to follow up on Wednesday. A booked visit still leaves work to do. [Bettencourt and Ulwick, *The Customer-Centered Innovation Map* (2008), “Anatomy of a Customer Job,” p. 3](https://strategyn.com/wp-content/uploads/2019/10/The_Customer_Centered_Innovation_Map___HBR.pdf).

| Stage | What the person does to get the sink fixed |
| --- | --- |
| Define | Agree with the guest that they need a working sink by Friday. |
| Locate | Find the plumber’s number and the message describing the leak. |
| Prepare | Gather the address, a photo and times someone can open the door. |
| Confirm | Check that someone can let the plumber in at the proposed time. |
| Execute | Arrange the visit and give the plumber access. |
| Monitor | Check on Wednesday whether the plumber has replied, while there is still time to make other arrangements. |
| Modify | Send a photo if the plumber needs one. If Friday is no longer possible, agree a new arrangement with the guest. |
| Conclude | Check that the sink works or confirm that someone else has accepted responsibility for the remaining work. |

A map names the accomplishments in the performer's terms, such as “Check what remains.” Strategyn orders them for efficient execution. Kalbach reconstructs the sequence of subgoals from interviews and uses the eight stages to look for omissions. Someone may check readiness several times or finish without changing the plan. In dotspec, the map keeps the order the author gives the steps and makes stage labels optional. A team that has only heard about the call and the overdue reply can record those findings while it investigates the rest. See Jim Kalbach, *The Jobs to Be Done Playbook* (2020), ch. 3, pp. 72–73. [Strategyn on the order of a job map](https://strategyn.com/jobs-to-be-done/jobs-to-be-done-playbook/build-your-job-map/) · [Steps in the narrower job of resuming work](../../../examples/todo/specs/jobs/pick-up-work.job.spec.md#steps).

Ulwick elicits desired outcomes at each step. A criterion can matter at several points. The person may need to recover the next action both when recalling a commitment and when checking its progress. In dotspec the job can declare that outcome once and name both steps where it applies. A change to what the person counts as success then has one place to be made. See Ulwick, *Jobs to Be Done: Theory to Practice*, ch. 4, pp. 93–94. [Record steps and shared outcomes](#record-steps-and-shared-outcomes).

## Understand a switch

Bob Moesta and the Re-Wired Group use a switch interview to investigate **“Why change now?”** A timeline ties a person’s first doubts, alternatives and eventual choice to events they recall. If a buyer chose for someone else, the interview explains the buyer’s decision. See Moesta, *Learning to Build* (2022), ch. 3, “The Forces of Progress” and “The Timeline for Progress.” [Re-Wired Group on switch interviews](https://therewiredgroup.com/learn/complete-guide-jobs-to-be-done/) · [The buyer’s timeline](https://therewiredgroup.com/learn/the-six-stages-of-the-buyers-timeline/).

Suppose someone moved their errands from messages to a notebook. Losing an agreement in a long thread could supply the **push** to change. Seeing all the errands together could be the **pull**. Worry about leaving the notebook at home could create **anxiety**, while replying in the original thread was already a **habit**. Asking about the actual decision can reveal which of these forces mattered. Keep that timeline with the evidence for the choice.

A **job story** expresses a circumstance, motivation and intended progress in one sentence. “When my guest asks for an update after a few days, I want to recover what we agreed, so I can give them an answer they can rely on.” A story can carry an interview finding or a hypothesis into design discussion. Its evidence tells the reader which. [Paul Adams on job stories](https://www.intercom.com/blog/accidentally-invented-job-stories).

## From a job map to a user needs map

A job map describes what the performer seeks to accomplish at each step. Richard Allen’s *User Needs Mapping* starts with a user need and follows the people, procedures and technology the performer relies on. A desired outcome lets the team focus on one difficulty. See *User Needs Mapping* (1st ed., 2025), ch. 4, steps 3–7. [Allen’s worked moviegoer map](https://www.userneedsmapping.com/moviegoer-walkthrough).

In To-do, keeping the entry “Plumber” available tomorrow helps only if the owner can recover the next action from it. A restart test can check that the entry survived. Watching someone resume the errand shows what else they need to consult. [Full desired outcome](../../../examples/todo/specs/jobs/pick-up-work.job.spec.md#less-reconstruction) · [Connect a need to product behavior](#connect-a-need-to-product-behavior).

## Write a job

From the owning system or component directory, run `dotspec new job plan-my-day`, choosing a slug for your job. Start with a particular occasion, such as a dentist appointment that leaves time for just one errand.

### Who owns the result?

Name the person accountable for the outcome under **Performer**. The list owner chooses how to spend the afternoon. Under **Situation**, describe what prompted that decision and what limits the time available.

### Where does the job end?

Under **Job**, state the progress the person seeks. A day plan is ready when the person knows what to take on and what to leave for later. The library visit itself can still be hours away. Ask the performer to recall a day when they had to choose between errands. Mark any inferred step or criterion as a question until you have evidence for it.

### How would the performer recognize success?

Under **Outcomes**, name something the performer can judge, such as the time it takes to revise a plan when an appointment moves. Ask how they chose what to keep and what happened to the tasks they put off. Link the account or observation that supports the criterion under **Evidence**.

### Record steps and shared outcomes

Use one named heading per step. An outcome can apply to several steps. This excerpt shows how to record that once.

```markdown
## Steps

### Choose what fits

### Reconsider when the day changes

## Outcomes

### Less time deciding what still fits

Reduce the time it takes to decide what to keep and what to leave for later when the time available changes.

#### Applies to

[Choose what fits](#choose-what-fits) and [Reconsider when the day changes](#reconsider-when-the-day-changes).
```

### Connect a need to product behavior

State the required product behavior and link its **Supports** section to the outcome it serves. Run `dotspec build` and `dotspec check` from your project root. Follow **Supported by** in the job report to the requirement. [Worked outcome and its supporting specifications](../../../examples/todo/specification/systems/personal-task-list/jobs/decide-what-i-can-get-done-today.job.spec-report.md#less-time-deciding-what-still-fits)

## Format reference

| Part | Format |
| --- | --- |
| Default file path | `specs/jobs/<slug>.job.spec.md` |
| Required frontmatter | `type: job-spec` |
| Optional frontmatter keys | `id`, `specifications`, `verification` |
| Title | One nonempty level-one heading before the sections |
| Level-two headings from `dotspec new job` | `Job`, `Performer`, `Situation`, `Motivation`, `Intended progress` |
| Other recognized level-two headings | `Adopts`, `Authority`, `Derived from`, `Evidence`, `Open questions`, `Outcomes`, `Related specifications`, `Relies on`, `Specification system`, `Steps`, `Supports` |

All level-two headings are optional for parsing. Run `dotspec check` for advice about missing content.
