---
type: requirement-spec
quality_attributes: [source-fidelity]
verification:
  - name: Compare declared procedures independently
    source: ../../internal/verification/assessment_test.go#TestAssessmentByProcedure
  - name: Assess repeated checks of a booking
    source: ../../internal/cli/booking_review_test.go#TestBookingReview
---

# Preserve conflicting verification results

## Applies to

**Targets:** [Verification assessment](../../internal/verification/specs/verification-assessment.component.spec.md) and [Report publisher](../../internal/specdoc/specs/report-publisher.component.spec.md).

### Conditions

Several recorded observations concern the same promise and procedure.

## Statement

Retain every observation with its outcome, product revision, conditions, specification revision when supplied and link to the observation. Show which observations match independently of their outcomes.

## Criterion

Supply a pass, a failure and an inconclusive observation for the same assessment. All three remain individually reachable under the same procedure in either input order. The report must not select a winner or derive an overall verdict.

## Rationale

A failure amid passing runs can indicate that a guest loses a booking only sometimes.

## Supports

[Fewer unsupported conclusions](../jobs/assess-delivery.job.spec.md#fewer-unsupported-conclusions).

## Related specifications

The reviewer [decides what the evidence supports](../use-cases/review-change.use-case.spec.md).
