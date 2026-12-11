---
type: requirement-spec
quality_attributes: [repeatability]
verification:
  - name: Compare declared procedures independently
    source: ../../internal/verification/assessment_test.go#TestAssessmentByProcedure
  - name: Compare observations across revisions and conditions
    source: ../../internal/cli/product_test.go#TestProductChangesAndVerificationObservations
  - name: Assess repeated checks of a booking
    source: ../../internal/cli/booking_review_test.go#TestBookingReview
  - name: Catalog a suite and resolve its declarations
    source: ../../internal/integration/testdata/catalog.txtar
---

# Distinguish applicable verification results

## Applies to

**Targets:** [Verification assessment](../../internal/verification/specs/verification-assessment.component.spec.md) and [Report publisher](../../internal/specdoc/specs/report-publisher.component.spec.md).

### Conditions

A project build has a [selected assessment](../../docs/reference/generated-specification.md#record-verification-results) and observations for a known subject.

## Statement

Identify an observation as matching only when its procedure belongs to that subject, its product revision and conditions equal the selection and any selected specification revision also matches. Include a native subject acting as its own procedure.

## Criterion

Show the selection. Change the product revision, conditions, selected specification revision or procedure independently. Each mismatch remains visible as another recorded observation. Unknown product revisions or conditions cannot match. With no specification revision selected, an otherwise matching observation qualifies regardless of that field.

Reject malformed evidence or a subject unknown to the complete project without replacing the last valid report.

## Rationale

A run against a previous service or a different workload can answer a different question.

## Supports

[Fewer unsupported conclusions](../jobs/assess-delivery.job.spec.md#fewer-unsupported-conclusions) and [Less time establishing what was checked](../jobs/assess-delivery.job.spec.md#less-time-establishing-what-was-checked).

## Related specifications

The [verification assessment](../concepts/verification-assessment.concept.spec.md) defines the comparison. [Competing results](competing-results.requirement.spec.md) retain their own outcomes.
