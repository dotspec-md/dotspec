# Use cases

A reviewer declines a refund. Did the interaction succeed? If the goal was *Decide a refund request*, it succeeded once the reviewer knew the finance application had recorded the refusal. For a customer trying to *Obtain a refund*, the same refusal is an unsuccessful outcome. Naming the actor and the goal changes which story you need to tell.

A **scenario** follows one path through an interaction. A **use case** gathers the paths by which a particular actor pursues a goal with a particular system, including alternative successes and failures. The agreed account gives the people requesting, building, testing, and operating the system a way to spot different expectations about its behavior. Cockburn puts that agreement first in *The Mini-Book on Use Cases*, v1.1b, §§2.1–2.3. [Jacobson and Cockburn, *Use-Case Foundation*, v1.1, pp. 1–3](https://alistaircockburn.com/Use%20Case%20Foundation.pdf).

## Worked example

In this excerpt from To-do, the owner finds two identical titles at the post office. The successful path ends when the owner can see which task changed. Stopping at the search results would leave that decision open.

```markdown find-task.use-case.spec.md wrap
---
type: use-case-spec
verification:
  - name: Find a task I filed earlier
    source: ../../tests/acceptance.py#verify_search
---
# Find a task I filed earlier

## Goal

Find the right task when I remember some words but have forgotten where I put it.

## Primary actor

[List owner](../personal-task-list.system.spec.md#list-owner).

## Goal level

User task.

## System boundary

**Subject system:** [Personal task list](../personal-task-list.system.spec.md).

## Involves

[My tasks](../personal-task-list.system.spec.md#my-tasks), [My lists](../personal-task-list.system.spec.md#my-lists).

## Supports

[Remember something for later](../jobs/remember-for-later.job.spec.md).

## Trigger

I’m at the post office and want to know which parcel I still have to mail.

## Main success scenario

1. I search for “parcel”. I see two tasks named “Mail parcel”, one completed in Work and one open in Errands.
   - **Illustrates:** [Find tasks across lists](../requirements/search.requirement.spec.md).
2. I identify the Errands task, mail that parcel and mark only that task complete.
3. I see the results for my original search again. Both tasks are now complete.
```

[View complete source](../../../examples/todo/specs/use-cases/find-task.use-case.spec.md) · [View generated report](../../../examples/todo/specification/systems/personal-task-list/use-cases/find-a-task-i-filed-earlier.use-case.spec-report.md)

## Whose goal belongs at this boundary?

A customer might seek to recover the cost of an incorrect charge through a merchant, a bank, or another route. A job can describe that progress across those alternatives. A use case selects a system and asks what someone can accomplish with it. In *Decide a refund request*, the primary actor is the independent reviewer, the system is the finance application, and the task ends when the reviewer can establish which decision was recorded. Settling the payment belongs to the wider refund process. Verifying the reviewer’s identity might be one step within the task. Cockburn uses goal levels to distinguish a wider undertaking, a user task, and a subfunction. [JTBD perspectives](jobs-to-be-done.md#choose-a-useful-perspective) · [Cockburn, *The Mini-Book on Use Cases*, v1.1b, §§1.1 and 2.4](https://alistaircockburn.com/Books).

The boundary determines whose behavior the account describes. An external identity service would be a supporting actor if the application called on it. The customer has a stake in the decision even if they never interact with the finance application.

## Which paths belong together?

Approval and refusal both belong in the reviewer’s use case. In either case, the reviewer needs to know what the application recorded against the request. Losing confirmation after submitting approval exposes a different problem. Finance may already have an approval on record while the reviewer has no way to tell. Recording the decision and letting the reviewer establish what was recorded are two parts of the same success guarantee. Until the reviewer can recover that information, their goal remains open. Whatever happens to the confirmation, a refund subject to independent review must stay unauthorized until approval is recorded. This *minimal guarantee* protects Finance at every ending. [Work through the branches](#explore-what-can-change-the-outcome) · [Review their guarantees](#review-guarantees-and-ordering).

In To-do, making the morning plan ends when the owner has chosen what fits. A dentist moving the appointment at lunchtime starts another use case. The owner can swap two errands, keep the original plan, or leave the afternoon free. Each is a successful review. [Plan my day](../../../examples/todo/specs/use-cases/plan-today.use-case.spec.md) · [Adjust my plan when the day changes](../../../examples/todo/specs/use-cases/adjust-plan.use-case.spec.md)

## Where does each decision live?

The use case owns the interaction and its outcomes. Finance’s rule owns the conditions under which payment needs independent approval. A requirement can carry a distinct software commitment, such as making the recorded decision retrievable after an interruption. In dotspec a branch can cite a rule or a requirement at the point where it matters. A later change to the threshold or the recovery requirement then has one place to be made. [Refund rule and its software implications](rules.md#how-does-the-rule-reach-the-software).

A delivery story might cover recording a refusal in the first release. The use case still gives the team a place to discuss what happens when a reviewer loses confirmation. Cockburn develops this distinction between the behavioral account and increments of delivery in *Unifying User Stories, Use Cases, and Story Maps*, 2nd ed., §3.5, and *Slice the Problem, Grow the Solution*, v0.95b, ch. 8. [Cockburn’s books](https://alistaircockburn.com/Books) · [Use-Case 3.0, May 2024, pp. 20–23](https://www.ivarjacobson.com/files/use-case_3.0_v1.0.pdf).

## Write a use case

From the project directory, run `dotspec new use-case decide-refund`, using a slug that names the actor’s task. Add sections to the draft when the interaction depends on a decision the starter leaves open.

### Name the actor, boundary, and finish

For **Decide a refund request**, name the reviewer as **Primary actor** and the finance application as **System boundary**. State the **Goal** in the reviewer’s terms. The task ends when the reviewer knows which decision was recorded. **Goal level** identifies this as a user task. To associate the use case with a different specification system, link its system file under **Specification system**.

If the starting point matters, distinguish the **Trigger** from **Preconditions**. A request arriving in the review queue can start the task. The reviewer may already need authority to decide it. Under **Supports**, link the wider goal this task serves.

### Describe an ordinary success

Under **Main success scenario**, describe who does what at each step. The reviewer opens the request and records a decision. The application confirms which decision it saved. Give the application an observable response each time the reviewer depends on one.

Name any **Supporting actors** the application relies on, such as an identity service. Use **Stakeholder interests** to consider people outside the interaction. What does the customer need to know about the recorded refusal?

### Explore what can change the outcome

Under **Extensions**, name the condition and handling for each consequential variation. A refusal can reach the reviewer’s goal. A lost confirmation leaves them unsure. Say how they can find the existing decision.

### Review guarantees and ordering

Under **Success guarantees**, say how the reviewer can establish which decision was saved. Add **Minimal guarantees** for protections that hold even on failure. Could a timeout let the payment go ahead without approval?

In **Sequence**, say which steps can move. If approval must precede payment, link the rule that requires it. From the project directory, check the edited source with `dotspec check specs/use-cases/decide-refund.use-case.spec.md`. Ask a reviewer to walk the lost-confirmation path through to its ending.

## Format reference

| Part | Format |
| --- | --- |
| Default file path | `specs/use-cases/<slug>.use-case.spec.md` |
| Required frontmatter | `type: use-case-spec` |
| Optional frontmatter keys | `id`, `specifications`, `verification` |
| Title | One nonempty level-one heading before the sections |
| Level-two headings from `dotspec new use-case` | `Goal`, `System boundary`, `Primary actor`, `Goal level`, `Main success scenario`, `Success guarantees`, `Extensions`, `Sequence` |
| Other recognized level-two headings | `Adopts`, `Authority`, `Derived from`, `Evidence`, `Involves`, `Minimal guarantees`, `Open questions`, `Preconditions`, `Related specifications`, `Relies on`, `Specification system`, `Stakeholder interests`, `Supporting actors`, `Supports`, `Trigger` |

All level-two headings are optional for parsing. Run `dotspec check` for advice about missing content.
