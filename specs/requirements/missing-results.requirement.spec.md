---
type: requirement-spec
quality_attributes: [usability]
verification:
  - name: Compare declared procedures independently
    source: ../../internal/verification/assessment_test.go#TestAssessmentByProcedure
  - name: Assess repeated checks of a booking
    source: ../../internal/cli/booking_review_test.go#TestBookingReview
  - name: Catalog a suite and resolve its declarations
    source: ../../internal/integration/testdata/catalog.txtar
---

# Identify missing results for the selected assessment

## Applies to

**Targets:** [Verification assessment](../../internal/verification/specs/verification-assessment.component.spec.md) and [Report publisher](../../internal/specdoc/specs/report-publisher.component.spec.md).

### Conditions

Reports with one or more procedures, with and without an explicit revision selection.

## Statement

Identify the selected revision beside each declared procedure that lacks a matching observation. Omit the missing-result message when there is no selection.

## Criterion

Select a new build with no observations, then supply a pass for the decline only. Only the check of the original reservation still lacks a result. An older pass cannot fill the gap. A matching failure or inconclusive run fills it without demonstrating success.

## Rationale

An unexamined promise needs a check. A failure needs investigation.

## Supports

[Less time establishing what was checked](../jobs/assess-delivery.job.spec.md#less-time-establishing-what-was-checked) and [Fewer unsupported conclusions](../jobs/assess-delivery.job.spec.md#fewer-unsupported-conclusions).

## Related specifications

Use the [matching rules](match-observations.requirement.spec.md) for each procedure independently.
