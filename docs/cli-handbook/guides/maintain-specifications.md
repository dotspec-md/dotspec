# Maintain specifications

Keep the source people edit close to the work it describes. Review the specification when someone changes a contract, moves a component or retires a check.

## When something moves

If a team moves a component into a new directory, check links in both directions. Its **Part of** link still needs to name the intended parent. Its relative procedure paths may now resolve somewhere else. Other files may still point to the old location.

In the project root, run `dotspec list component` to confirm the component is present. [Inspect the sources](discover-sources.md) for the component, then build and check the whole project. Follow a link from the system report to the moved part and back to its code.

## When something is retired

Look for features, rules and procedures that still depend on the decision. Decide whether each should change, move to another source or disappear. Preserve any historical rationale in version control.

A working link can still point at an obsolete decision. During review, ask someone to use the [generated specification](../explanations/generated-specifications.md) to predict a current outcome. Investigate the first place their prediction diverges from the product.
