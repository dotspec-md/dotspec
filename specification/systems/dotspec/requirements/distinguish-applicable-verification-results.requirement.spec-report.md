---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/match-observations.requirement.spec.md#distinguish-applicable-verification-results"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Distinguish applicable verification results

## Statement

Identify an observation as matching only when its procedure belongs to that subject, its product revision and conditions equal the selection and any selected specification revision also matches. Include a native subject acting as its own procedure.

## Applies to

**Targets:** [Verification assessment](<../components/verification-assessment/verification-assessment.component.spec-report.md>) and [Report publisher](<../components/report-publisher/report-publisher.component.spec-report.md>).

### Conditions

A project build has a [selected assessment](<../../../../docs/reference/generated-specification.md#record-verification-results>) and observations for a known subject.

## Criterion

Show the selection. Change the product revision, conditions, selected specification revision or procedure independently. Each mismatch remains visible as another recorded observation. Unknown product revisions or conditions cannot match. With no specification revision selected, an otherwise matching observation qualifies regardless of that field.

Reject malformed evidence or a subject unknown to the complete project without replacing the last valid report.

## Rationale

A run against a previous service or a different workload can answer a different question.

## Supports

[Fewer unsupported conclusions](<../jobs/judge-whether-a-change-meets-its-requirements.job.spec-report.md#fewer-unsupported-conclusions>) and [Less time establishing what was checked](<../jobs/judge-whether-a-change-meets-its-requirements.job.spec-report.md#less-time-establishing-what-was-checked>).

## Related specifications

The [verification assessment](<../concepts/verification-assessment.concept.spec-report.md>) defines the comparison. [Competing results](<preserve-conflicting-verification-results.requirement.spec-report.md>) retain their own outcomes.

**Feature**

- [Verification results](<../features/verification-results.feature.spec-report.md>)

**Quality attribute**

- [Repeatability](<../quality/reliability/repeatability/repeatability.quality-attribute.spec-report.md>)

## Verification

- [Compare declared procedures independently](<../../../../internal/verification/assessment_test.go#L10>)
- [Compare observations across revisions and conditions](<../../../../internal/cli/product_test.go#L35>)
- [Assess repeated checks of a booking](<../../../../internal/cli/booking_review_test.go#L14>)
- [Catalog a suite and resolve its declarations](<../../../../internal/integration/testdata/catalog.txtar>)

---

[View source](<../../../../specs/requirements/match-observations.requirement.spec.md#distinguish-applicable-verification-results>)
