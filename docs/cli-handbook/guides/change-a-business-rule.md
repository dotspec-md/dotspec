# Change a business rule

Suppose unfinished tasks with future deadlines should stay out of Suggestions until their deadlines arrive. **Return library books** would disappear on Tuesday and come back on Friday. The To-do walkthrough lets you try that change in a temporary copy.

## Run the walkthrough

In a trusted dotspec checkout with mise installed, run these commands from the repository root.

```sh
mise trust
mise install
mise run build
mise exec -- python -B examples/todo/tests/demo.py --dotspec dist/dotspec
```

Open the Monday address the terminal prints. Leave the tasks as they are, press Enter and open Tuesday. Confirm that the books appear in Suggestions.

## Compare the two runs

Continue at the terminal prompts. The walkthrough changes a row in the [Today decision table](../../../examples/todo/specs/rules/attention.csv) and its explanation. The current planner still suggests the books. Open the printed report and follow **Verification** to the failed observation.

Continue to change the planner and run the same cases again. Compare the two observations. The revised table is the same. The product revisions differ. Only the later run passes.

Before adopting the policy, read the [resurfacing requirement](../../../examples/todo/specs/requirements/resurface.requirement.spec.md). Would the owner still have time to return the books? Press Enter at the final prompt to discard the copy. [Walkthrough details](../../../examples/todo/README.md#try-a-different-planning-rule).
