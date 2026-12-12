# How dotspec specifies itself

The hotel example raises a question about dotspec itself. If someone checked the second guest’s decline, how does a reviewer know whether anyone checked the original reservation?

## Follow the decision

Open the [dotspec system report (dotspec checkout)](../../../specification/systems/dotspec/dotspec.system.spec-report.md). Under **Features**, choose [Verification results (dotspec checkout)](../../../specification/systems/dotspec/features/verification-results.feature.spec-report.md). The [feature source](../../../specs/features/verification-results.feature.spec.md) explains the risk of recommending a replacement service on incomplete evidence.

Follow [Identify missing results for the selected assessment (dotspec checkout)](../../../specification/systems/dotspec/requirements/identify-missing-results-for-the-selected-assessment.requirement.spec-report.md). The criterion gives the decline and the original reservation separate procedures. Select a revision and supply a pass for the decline alone. The other check must still show that it lacks a result.

## Locate the implementation and tests

In the [requirement source](../../../specs/requirements/missing-results.requirement.spec.md), **Applies to** identifies the components that assess results and publish the report. In the report, under **Verification**, find the procedure that compares checks independently and the review that exercises booking results through the CLI.

Try changing the missing observation to a matching failure. The gap should disappear. The failure should remain visible. [Interpret results](interpret-results.md) explains why those two outcomes both matter.
