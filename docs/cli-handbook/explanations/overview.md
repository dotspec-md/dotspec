# dotspec overview

A dotspec project keeps its specifications alongside the code. Each specification records a decision about the product. You can follow a feature to the use cases and requirements that deliver it, then use the generated system report to read those decisions together.

Yesterday you returned the library books. You still have a parcel to mail. When you open your task list this morning, how can you tell where you left off?

## From a feature to its requirements

The feature **Save and review errands** describes the benefit of the list. You can put an errand aside and find it again when you have time. You can capture a task while it’s fresh, sort out what you collected, and return to a list you’ve partly finished. A requirement records a promise you depend on even if the service stops overnight. [Read the feature](../../../examples/todo/specification/features/save-and-review-errands.feature.spec-report.md)

### Save an errand

In **Capture a task before I forget**, you enter the parcel and submit it. The use case follows that interaction through to an outcome you can see. Open it when deciding what should happen if you submit an empty title.

[Read the use case](../../../examples/todo/specification/use-cases/capture-a-task-before-i-forget.use-case.spec-report.md)

### Return to the list

In **Work through a list and pick up where I stopped**, you return to a grocery list after a phone call. Milk and bread are checked off, so you can see what you still need to buy. Open this use case when deciding how a person finds their unfinished work.

[Read the use case](../../../examples/todo/specification/use-cases/work-through-a-list-and-pick-up-where-i-stopped.use-case.spec-report.md)

### Restart the service

**Preserve tasks across restart** says which details must survive after the service acknowledges a change. When it restarts on the same functioning storage, the parcel must keep its identity, title, and open state. The requirement names the acceptance test that checks this promise.

[Read the requirement](../../../examples/todo/specification/requirements/preserve-tasks-across-restart.requirement.spec-report.md)

## One promise can serve several features

Suppose you are waiting for the plumber to confirm a visit. The feature **Follow up when someone owes me a reply** also depends on the list surviving a restart. It links to the same requirement, which covers the expected reply and follow-up date for waiting errands. If the team changes which details must survive, it has one promise to revise. [Read the follow-up feature](../../../examples/todo/specification/features/follow-up-when-someone-owes-me-a-reply.feature.spec-report.md)

Open the generated system report to see how the feature relates to jobs, rules, and quality attributes. Follow a requirement to its criterion to find out how to judge the result. **View source** takes you to the file that defines the promise. [Explore the Personal task list](../../../examples/todo/specification/personal-task-list.system.spec-report.md)

## Make your first change

The quickstart gives you a working Booking desk project. You’ll edit a requirement, rebuild the report with `dotspec build`, and run `dotspec check` to confirm the report matches its sources. [Build your first specification](../guides/build-your-first-specification.md)
