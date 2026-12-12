# Export a specification snapshot

Use a snapshot when another tool needs the source text, locations, relationships and findings from a project. A [report](generate-reports.md) is easier to read when you just want to follow a requirement.

In the project root, choose a fresh output path and run the export. Note its exit status before validating the saved file.

```sh
dotspec snapshot export > snapshot.json
dotspec snapshot validate snapshot.json
```

An export can return 1 and still write a useful snapshot. For example, it can preserve a broken reference and the finding that explains it. The saved JSON can pass validation with that finding intact.

## Before consuming the data

Check `scope.project`, the discovery, read and inspection completion flags and `diagnostics`. An interrupted read can leave relevant files out of the result. Run `dotspec snapshot schema` to inspect the supported shape.

Use a complete project export to identify the local root. A subtree may omit its parent system. In a workspace, use `-C` to export each project to a separate file. A `project.multiple-roots` finding identifies the declarations to [connect or separate](multiple-projects.md#resolve-multiple-roots).

After upgrading from alpha.6, export again from the sources. See [Product membership](../../reference/specification-model.md#product-membership) for the snapshot changes and how to follow declared parents.
