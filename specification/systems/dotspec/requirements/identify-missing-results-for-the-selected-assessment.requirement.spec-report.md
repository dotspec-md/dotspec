---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/missing-results.requirement.spec.md#identify-missing-results-for-the-selected-assessment"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Identify missing results for the selected assessment

## Statement

Identify the selected revision beside each declared procedure that lacks a matching observation. Omit the missing-result message when there is no selection.

## Applies to

**Targets:** [Verification assessment](<../components/verification-assessment/verification-assessment.component.spec-report.md>) and [Report publisher](<../components/report-publisher/report-publisher.component.spec-report.md>).

### Conditions

Reports with one or more procedures, with and without an explicit revision selection.

## Criterion

Select a new build with no observations, then supply a pass for the decline only. Only the check of the original reservation still lacks a result. An older pass cannot fill the gap. A matching failure or inconclusive run fills it without demonstrating success.

## Rationale

An unexamined promise needs a check. A failure needs investigation.

## Supports

[Less time establishing what was checked](<../jobs/judge-whether-a-change-meets-its-requirements.job.spec-report.md#less-time-establishing-what-was-checked>) and [Fewer unsupported conclusions](<../jobs/judge-whether-a-change-meets-its-requirements.job.spec-report.md#fewer-unsupported-conclusions>).

## Related specifications

Use the [matching rules](<distinguish-applicable-verification-results.requirement.spec-report.md>) for each procedure independently.

**Feature**

- [Verification results](<../features/verification-results.feature.spec-report.md>)

**Quality attribute**

- [Usability](<../quality/usability/usability.quality-attribute.spec-report.md>)

## Verification

- [Compare declared procedures independently](<../../../../internal/verification/assessment_test.go#L10>)
- [Assess repeated checks of a booking](<../../../../internal/cli/booking_review_test.go#L14>)
- [Catalog a suite and resolve its declarations](<../../../../internal/integration/testdata/catalog.txtar>)

---

[View source](<../../../../specs/requirements/missing-results.requirement.spec.md#identify-missing-results-for-the-selected-assessment>)
