# Check specifications in CI

Run a whole-project check on a clean checkout with the same dotspec version contributors use. This catches a source change that someone committed without refreshing the report.

For a repository with one or more manifests, run this command from the workspace root.

```sh
dotspec check --all
```

For one project, use `dotspec check` in its directory. Preserve the command’s exit status.

| Exit | What to do |
| --- | --- |
| 0 | Confirm that the expected projects were scanned. Review any advice. |
| 1 | Inspect the reported findings. For a stale report, rebuild locally and commit the reviewed output. |
| 2 | Check the invocation, configuration and access to the files. |

Run the check before any step that rewrites generated files. Rebuilding first can hide a stale report in the proposed commit.

Keep application test failures visible in their own CI step. A valid specification can describe a failed test. If CI produces [verification results](record-verification-results.md), retain the corresponding logs so reviewers can inspect the observations.
