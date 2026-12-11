# Resolve check errors

Start with the first actionable source finding. One invalid declaration can leave several other files without a target.

1. Confirm the selected project and whether the scan completed. Fix an incorrect path or unreadable directory first.
2. Open the reported file at the location shown. Check the frontmatter, title and required sections against the [specification type](choose-a-specification-type.md).
3. Run `dotspec check` with the file’s path from your working directory. Once the file parses, investigate any remaining [reference errors](repair-links.md).
4. From the project root, run `dotspec build` and `dotspec check`. If only the published files were out of date, [review the regenerated report](repair-a-stale-specification.md).

For example, two **Statement** headings in a requirement can indicate that an edit left both versions of the decision in the file. Settle the wording before removing the duplicate.

For advice, ask whether the suggested detail helps a reader make a decision. A check can succeed with advice still present. See [Diagnostics and output](../../reference/inspection.md) for finding fields and scope.
