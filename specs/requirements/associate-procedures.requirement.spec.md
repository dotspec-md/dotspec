---
type: requirement-spec
quality_attributes: [usability]
verification:
  - name: Compare declared procedures independently
    source: ../../internal/verification/assessment_test.go#TestAssessmentByProcedure
  - name: Catalog a suite and resolve its declarations
    source: ../../internal/integration/testdata/catalog.txtar
  - name: Compare observations across revisions and conditions
    source: ../../internal/cli/product_test.go#TestProductChangesAndVerificationObservations
---

# Associate verification procedures with a promise

## Applies to

**Targets:** [Verification assessment](../../internal/verification/specs/verification-assessment.component.spec.md) and [Report publisher](../../internal/specdoc/specs/report-publisher.component.spec.md).

### Conditions

A subject or one of its named native specifications has declared procedures or recorded observations.

## Statement

Show each procedure by name beside the promise it assesses and group observations under the corresponding procedure.

## Criterion

On a subject with no procedures or observations, omit Verification. Show a subject-level procedure by name. When a native specification has one procedure, show both in one entry. Nest multiple procedures under their declaration. A run of the native suite itself can use the suite as its own procedure.

A declaration remains reachable without any observations. Recording a run must leave product membership unchanged.

## Rationale

The reviewer needs to see whether a procedure checks the original reservation as well as the decline.

## Supports

[Less time establishing what was checked](../jobs/assess-delivery.job.spec.md#less-time-establishing-what-was-checked).

## Related specifications

The [assessment](../concepts/verification-assessment.concept.spec.md) distinguishes the procedure from an observation.
