# Jobs to be done

A job is what a performer seeks to accomplish or change in particular circumstances, whichever solution they use. In the fictional To-do example, someone who promised a guest a working sink might call a plumber, arrange a visit by text or ask a housemate to take over. Finishing the call still leaves them responsible. A working sink or an agreed transfer of responsibility settles the commitment. [Worked To-do job](../../../examples/todo/specs/jobs/personal-commitments.job.spec.md#job).

## Choose a useful perspective

**How does the performer judge success across different solutions?** For requirements discovery, the handbook starts with the functional job in Anthony Ulwick's *Outcome-Driven Innovation* (ODI). Mapping its steps gives researchers places to look for desired outcomes. For someone returning to the repair errand, one criterion is the time it takes to identify the next outstanding action. ODI research asks performers how important that criterion is and how satisfied they are with current approaches. Keep those ratings with the dated study so readers know whose judgment they represent. See *Jobs to Be Done: Theory to Practice* (2016, revised 2023), chs. 2 and 4. [Ulwick on customer needs](https://strategyn.com/customer-needs-through-a-jobs-to-be-done-lens/).

**What progress explains a particular choice?** Clayton Christensen's theory asks why an approach fits someone's circumstances. The same person may use a notebook for private errands and exchange texts with a guest about the repair. The texts might help coordinate access (functional progress), ease worry (emotional progress), or show the guest they can count on the person (social progress). Their account can reveal which of these mattered. [Christensen Institute on Jobs to Be Done](https://www.christenseninstitute.org/theory/jobs-to-be-done/).

The questions can inform each other. If one person switched tools because they lost track of who owed the next action, a researcher has a reason to ask other performers how they monitor a commitment. The switch explains one choice. Its frequency and importance across performers remain open. [Jim Kalbach on functional jobs and aspirations](https://experiencinginformation.com/2020/10/23/drills-and-milkshakes-say-yes-to-the-mess/).

## The universal job map

Bettencourt and Ulwick originally described eight stages common to every job. In the revised *Jobs to Be Done: Theory to Practice* (2023), ch. 4, p. 93, Ulwick allows that a job may involve only some of them. The stages can reveal work hidden on either side of an obvious activity. For the person arranging the repair, even a successful call leaves several questions open. [Bettencourt and Ulwick, *The Customer-Centered Innovation Map* (2008), “Anatomy of a Customer Job,” p. 3](https://strategyn.com/wp-content/uploads/2019/10/The_Customer_Centered_Innovation_Map___HBR.pdf).

| Universal step | What it reveals in the repair errand |
| --- | --- |
| Define | What has the person promised the guest, and by when? |
| Locate | Where is the plumber’s reply about what they need? |
| Prepare | Which details need assembling so the plumber can plan a visit? |
| Confirm | Can someone let the plumber in at the proposed time? |
| Execute | What will secure the visit? |
| Monitor | How will the person know the reply is overdue? |
| Modify | What changes when the plumber asks for a photo? |
| Conclude | Is the sink working, or has someone else accepted responsibility? |

A map names the accomplishments in the performer's terms, such as “Check what remains.” Strategyn orders them for efficient execution. Kalbach reconstructs the sequence of subgoals from interviews and uses the eight stages to look for omissions. Someone may check readiness several times or finish without changing the plan. In dotspec, the map keeps the order the author gives the steps and makes stage labels optional. A team that has only heard about the call and the overdue reply can record those findings while it investigates the rest. See Jim Kalbach, *The Jobs to Be Done Playbook* (2020), ch. 3, pp. 72–73. [Strategyn on the order of a job map](https://strategyn.com/jobs-to-be-done/jobs-to-be-done-playbook/build-your-job-map/) · [Steps in the To-do job](../../../examples/todo/specs/jobs/personal-commitments.job.spec.md#steps).

Ulwick elicits desired outcomes at each step. A criterion can matter at several points. The person may need to recover the next action both when recalling a commitment and when checking its progress. In dotspec the job can declare that outcome once and name both steps where it applies. A change to what the person counts as success then has one place to be made. See Ulwick, *Jobs to Be Done: Theory to Practice*, ch. 4, pp. 93–94. [Record steps and shared outcomes](#record-steps-and-shared-outcomes).

## Understand a switch

Bob Moesta and the Re-Wired Group use a switch interview to investigate **“Why change now?”** A timeline ties a person’s first doubts, alternatives and eventual choice to events they recall. If a buyer chose for someone else, the interview explains the buyer’s decision. See Moesta, *Learning to Build* (2022), ch. 3, “The Forces of Progress” and “The Timeline for Progress.” [Re-Wired Group on switch interviews](https://therewiredgroup.com/learn/complete-guide-jobs-to-be-done/) · [The buyer’s timeline](https://therewiredgroup.com/learn/the-six-stages-of-the-buyers-timeline/).

Suppose someone moved their errands from messages to a notebook. Losing an agreement in a long thread could supply the **push** to change. Seeing all the errands together could be the **pull**. Worry about leaving the notebook at home could create **anxiety**, while replying in the original thread was already a **habit**. Asking about the actual decision can reveal which of these forces mattered. Keep that timeline with the evidence for the choice.

A **job story** expresses a circumstance, motivation and intended progress in one sentence. “When my guest asks for an update after a few days, I want to recover what we agreed, so I can give them an answer they can rely on.” A story can carry an interview finding or a hypothesis into design discussion. Its evidence tells the reader which. [Paul Adams on job stories](https://www.intercom.com/blog/accidentally-invented-job-stories).

## From a job map to a user needs map

A job map describes what the performer seeks to accomplish at each step. Richard Allen’s *User Needs Mapping* starts with a user need and follows the people, procedures and technology the performer relies on. A desired outcome lets the team focus on one difficulty. See *User Needs Mapping* (1st ed., 2025), ch. 4, steps 3–7. [Allen’s worked moviegoer map](https://www.userneedsmapping.com/moviegoer-walkthrough).

In To-do, keeping the entry “Plumber” available tomorrow helps only if the owner can recover the next action from it. A restart test can check that the entry survived. Watching someone resume the errand shows what else they need to consult. [Full desired outcome](../../../examples/todo/specs/jobs/personal-commitments.job.spec.md#less-reconstruction) · [Connect a need to product behavior](#connect-a-need-to-product-behavior).

## Write a job

From the owning system or component directory, run `dotspec new job personal-commitments`, choosing a slug for your job. Start with a particular occasion, such as promising a guest that the sink will be repaired before their visit.

### Who owns the result?

Name the person accountable for the outcome under **Performer**. The homeowner owns the commitment even while the plumber is doing the repair. Under **Situation**, describe what prompted the work.

### Where does the job end?

Under **Job**, state the progress the person seeks. Arranging a visit is a step. The commitment ends when the repair is settled or someone else has accepted responsibility. Ask the performer to recall what they actually did when the plumber requested a photo. Mark any inferred step or criterion as a question until you have evidence for it.

### How would the performer recognize success?

Under **Outcomes**, name something the performer can judge, such as the time it takes to recover the next action after an interruption. Ask whether Friday’s return to the list required reconstructing Wednesday’s conversation. Link the account or observation that supports the criterion under **Evidence**.

### Record steps and shared outcomes

Use one named heading per step. An outcome can apply to several steps. This excerpt shows how to record that once.

```markdown
## Steps

### Recall outstanding work

### Check what remains

## Outcomes

### Less reconstruction

Minimize the time to identify the next outstanding action after an interruption.

#### Applies to

[Recall outstanding work](#recall-outstanding-work) and [Check what remains](#check-what-remains).
```

### Connect a need to product behavior

Write the product’s promise in a requirement and link its **Supports** section to the outcome it serves. Run `dotspec check` and `dotspec build` from your project root. Follow **Supported by** in the job report to the promise. [Worked outcome and its supporting specifications](../../../examples/todo/specification/jobs/see-personal-commitments-through.job.spec-report.md#less-reconstruction)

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
