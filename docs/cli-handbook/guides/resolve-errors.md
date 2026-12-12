# Resolve check errors

Start with the first source error you can fix. One invalid declaration can leave several other files without a target. After fixing the source, run `dotspec build` and `dotspec check` from the project root.

## The scan stopped or found no files

Confirm the selected project and whether the scan completed. Check the path and fix any unreadable directory. From the directory containing `dotspec.yaml`, run `dotspec check` and [read the summary](check-specifications.md#read-the-summary).

## A specification has an invalid field or heading

Open the reported file at the location shown. Check the frontmatter, title and required sections against the [specification type](choose-a-specification-type.md).

For example, two **Statement** headings in a requirement can indicate that an edit left both versions of the decision in the file. Settle the wording before removing the duplicate.

Run `dotspec check` with the file’s path from your working directory to check the fix.

## A reference has no target

Fix any errors in the target file first. If the reference still fails, [check the file path, heading or named source](repair-links.md) in the editable specification.

## The generated report is stale

If the sources are correct, [rebuild the report](repair-a-stale-specification.md) and review the generated diff. In CI, check the committed report before rebuilding so the check can detect stale output.

## The check passed with advice

Ask whether the suggested detail helps a reader make a decision. A check can succeed with advice still present. See [Diagnostics and output](../../reference/inspection.md) for finding fields and scope.
