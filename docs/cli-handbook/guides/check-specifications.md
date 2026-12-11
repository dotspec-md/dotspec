# Check specifications

Use a focused check to fix a file. Use a whole-project check to see whether the published specification is current.

In the root of the [Booking desk example](build-your-first-specification.md), compare these commands.

```sh
dotspec check specs/requirements/avoid-double-booking.requirement.spec.md
dotspec check specs/requirements
dotspec check
```

The first selects the requirement and the context it requests. The second selects a subtree. The third covers the project, including the generated report when enabled.

## Read the summary

Check the scope, whether the scan completed and how many files it found. A successful empty scan can mean you’re in the wrong directory. Address errors at their reported locations. Evaluate advice against the purpose of the document.

A source edit can pass the focused check and still leave the report out of date. [Rebuild it](generate-reports.md) and repeat the project check. For an automated consumer, use `dotspec check --json` and inspect both the exit status and the [diagnostics](../../reference/inspection.md).

Product tests run separately. Their [verification results](record-verification-results.md) can appear in a valid report even when a test failed.
