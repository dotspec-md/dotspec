# Identify unresolved decisions

Try two plausible implementations of the same sentence. If users would notice the difference, find the decision that tells you which one to build.

## An example from search

A list must show all matching tasks and identify each one. One implementation sorts results by list, another by most recent edit. Both can satisfy [Find tasks across lists](../../../examples/todo/specs/requirements/search.requirement.spec.md).

Check the feature, use case, related requirements and any governing contract. If the ordering affects someone’s work, put the question near the decision it would change.

```markdown
## Open questions

When a search finds two tasks called “Mail parcel”, should the open one
appear first? Ask the list owner how they decide which parcel to mail.
```

## Close the question

Walk through the two results with the owner. If order matters, revise the statement and give a criterion with the tasks in the opposite initial order. If either order works, keep the test focused on identifying each task. Remove the resolved question and record any rationale a future reviewer will need.

Run `dotspec check` in the project to catch structural errors. The choice of ordering still needs human judgment.
