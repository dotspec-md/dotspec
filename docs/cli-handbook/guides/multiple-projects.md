# Work with multiple projects

Give independent products their own manifests. A nested example app should be checkable without becoming part of its parent product’s report.

The dotspec repository contains separate projects for the CLI, Booking desk and To-do. From the root of a dotspec checkout, compare these commands. In your repository, substitute the path of a child project.

```sh
dotspec check
dotspec -C examples/todo check
dotspec check --all
```

The first checks the enclosing project and skips nested projects. The second checks just To-do. The last reports each discovered project separately. Check the names in the summary, especially when you expected more than one.

## Update just one report

After changing a child source, run `dotspec -C examples/todo build` with the child’s directory and repeat the workspace check. Building the parent leaves a child’s report alone.

A [subsystem](../specifications/systems.md) expresses how the product is organized. A [project boundary](../../reference/workspaces.md) controls discovery. You can specify several systems together in one project.
