---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/competing-results.requirement.spec.md#preserve-conflicting-verification-results"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Preserve conflicting verification results

## Statement

Retain every observation with its outcome, product revision, conditions, specification revision when supplied and link to the observation. Show which observations match independently of their outcomes.

## Applies to

**Targets:** [Verification assessment](<../components/verification-assessment/verification-assessment.component.spec-report.md>) and [Report publisher](<../components/report-publisher/report-publisher.component.spec-report.md>).

### Conditions

Several recorded observations concern the same promise and procedure.

## Criterion

Supply a pass, a failure and an inconclusive observation for the same assessment. All three remain individually reachable under the same procedure in either input order. The report must not select a winner or derive an overall verdict.

## Rationale

A failure amid passing runs can indicate that a guest loses a booking only sometimes.

## Supports

[Fewer unsupported conclusions](<../jobs/judge-whether-a-change-meets-its-requirements.job.spec-report.md#fewer-unsupported-conclusions>).

## Related specifications

The reviewer [decides what the evidence supports](<../use-cases/review-change.use-case.spec-report.md>).

**Feature**

- [Verification results](<../features/verification-results.feature.spec-report.md>)

**Quality attribute**

- [Source fidelity](<../quality/reliability/source-fidelity/source-fidelity.quality-attribute.spec-report.md>)

## Verification

- [Compare declared procedures independently](<../../../../internal/verification/assessment_test.go#L10>)
- [Assess repeated checks of a booking](<../../../../internal/cli/booking_review_test.go#L14>)

---

[View source](<../../../../specs/requirements/competing-results.requirement.spec.md#preserve-conflicting-verification-results>)
