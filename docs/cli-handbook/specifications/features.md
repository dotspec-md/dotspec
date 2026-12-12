# Features

**Name the capability. Describe what it enables. Explain why it matters.**

A feature is a capability or characteristic of a product that stakeholders recognize and value. In To-do, **Task search** lets the owner find tasks across lists. At the post office, that means being able to tell which of two parcels still needs mailing.

## Worked example

In To-do, **Groups** connects Task search to the behavior it delivers. **Supports** explains why the owner values it. Keep the matching algorithm out of the feature description so readers can find the rule in one place.

```markdown find.feature.spec.md wrap
---
type: feature-spec
---
# Task search

## Description

Find open, waiting and completed tasks across lists by part of their title.

## Purpose

I can check which parcel still needs mailing even when I forget where I filed the task.

## Groups

- [Find a task I filed earlier](../use-cases/find-task.use-case.spec.md).
- [Find tasks across lists](../requirements/search.requirement.spec.md).
- [Identify and change a task by keyboard](../requirements/accessible-task-actions.requirement.spec.md).

## Supports

[Fewer forgotten tasks](../jobs/remember-for-later.job.spec.md#fewer-forgotten-tasks) and [Less reconstruction](../jobs/pick-up-work.job.spec.md#less-reconstruction).
```

[View complete source](../../../examples/todo/specs/features/find.feature.spec.md) · [View generated report](../../../examples/todo/specification/systems/personal-task-list/features/task-search.feature.spec-report.md)

## Define a feature

From the owning system or component directory, run `dotspec new feature task-search`, substituting a slug for your feature. Open the file the command prints. Start with a situation in which someone would miss this capability if it disappeared.

### Choose a feature name

Use the words someone would look for in the product’s feature list. Prefer a short noun phrase in sentence case. A concrete action such as **Export to CSV** also works when that is what people call the capability. This is an authoring preference. The checker accepts either form.

| Candidate | What it tells the reader | Where it fits |
| --- | --- | --- |
| Remember something for later | What I need to accomplish, even with a paper list | [Job](../../../examples/todo/specs/jobs/remember-for-later.job.spec.md) |
| Fewer forgotten tasks | How I judge success | [Desired outcome](../../../examples/todo/specs/jobs/remember-for-later.job.spec.md#fewer-forgotten-tasks) |
| Task search | What the product offers | [Feature](../../../examples/todo/specs/features/find.feature.spec.md) |
| Find a task I filed earlier | What I set out to do with the product on this occasion | [Use case](../../../examples/todo/specs/use-cases/find-task.use-case.spec.md) |
| Find tasks across lists | Which matches the product must return | [Requirement](../../../examples/todo/specs/requirements/search.requirement.spec.md#statement) |

**Task management** could cover almost the entire app. **Search box** names one way to enter a query. **Task search** tells the owner where to look and still fits if the team adds filters or replaces the search box. The title leaves room for the purpose to explain why finding a task matters.

### Write the feature

| Part | What to record | Example for Task search |
| --- | --- | --- |
| Description | What someone can do. Make the first sentence useful beside the name in the system report. | Find open, waiting and completed tasks across lists by part of their title. |
| Purpose | Why someone values that ability in a particular situation. | I can check which parcel still needs mailing even when I forget where I filed the task. |
| Groups | Link the specifications that together deliver the capability. | The search use case, the matching requirement and the requirement for distinguishing tasks by keyboard. |
| Supports | Link the goal, job, step or outcome the feature serves. | [Fewer forgotten tasks](../../../examples/todo/specs/jobs/remember-for-later.job.spec.md#fewer-forgotten-tasks) and [Less reconstruction](../../../examples/todo/specs/jobs/pick-up-work.job.spec.md#less-reconstruction). |

In the [worked example](#worked-example), follow **Groups** to ask what the user should be able to do. Follow **Supports** to ask why the team offers it. Keep the exact matching rules in the requirement so every feature that relies on them can link to the same decision.

### Decide what belongs together

Ask what the user would lose if you removed one behavior. If two results both say “Mail parcel”, a keyboard user needs to tell which task each Complete button affects. That is why Task search includes the keyboard requirement. A count of open tasks on the same screen would answer a separate question about how much work remains.

Consider splitting a feature when each part is valuable on its own. **Quick capture** lets me jot down an errand with just a title. **Inbox and lists** lets me sort my errands later. Both rely on [Preserve tasks across restart](../../../examples/todo/specs/requirements/restart.requirement.spec.md). A feature groups specifications without taking ownership of them.

### Review the feature list

Run `dotspec build` and `dotspec check` from the project root. Open **Features** in the [system report](../../../examples/todo/specification/systems/personal-task-list/personal-task-list.system.spec-report.md#features).

1. Read just the titles. Can a stakeholder pick where to look for each capability?
2. Compare neighboring entries. If two names seem interchangeable, explain which behavior belongs to each. If one covers most of the list, narrow it or reconsider the grouping.
3. Open a feature and follow two grouped links. Try a case that needs both behaviors. Can you tell what the user should experience? [Review a set of requirements](../guides/review-a-set-of-requirements.md)

## Why these conventions?

[IREB’s CPRE glossary, “Feature”](https://cpre.ireb.org/en/downloads-and-resources/glossary?first-letter=F&tag=cpre-glossary) grounds features in stakeholder value. [Paschen and Fuchs, table 2](https://re-magazine.ireb.org/articles/feature-tree) show fleet management evolving from separate searches by category and place to a combined search. A feature can keep its identity across releases. In dotspec, **Groups** records membership independently of release plans and component boundaries.

[ReqView’s example, §2.4.2](https://www.reqview.com/papers/ReqView-Example_User_Stories_Specification_Document.pdf#page=3) names the Traceability Browser separately from the reviewer’s reason for using it. [Wiegers and Hokanson, practice 6, table 3.2](https://www.informit.com/articles/article.aspx?p=3172445) use action verbs for use-case goals. The noun preference helps distinguish adjacent feature and use-case lists in dotspec. [Productboard’s naming guidance](https://support.productboard.com/hc/en-us/articles/360056347054-Naming-and-defining-feature-ideas) explains when an action communicates more clearly than an abstract noun.

## Format reference

| Part | Format |
| --- | --- |
| Default file path | `specs/features/<slug>.feature.spec.md` |
| Required frontmatter | `type: feature-spec` |
| Optional frontmatter keys | `id`, `specifications`, `verification` |
| Title | One nonempty level-one heading before the sections |
| Level-two headings from `dotspec new feature` | `Description`, `Purpose`, `Groups`, `Supports` |
| Other recognized level-two headings | `Adopts`, `Authority`, `Derived from`, `Evidence`, `Open questions`, `Overview`, `Related specifications`, `Relies on`, `Specification system` |

All level-two headings are optional for parsing. Run `dotspec check` for advice about missing content.
