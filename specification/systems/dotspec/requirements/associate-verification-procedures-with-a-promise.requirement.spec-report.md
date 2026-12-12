---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/associate-procedures.requirement.spec.md#associate-verification-procedures-with-a-promise"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Associate verification procedures with a promise

## Statement

Show each procedure by name beside the promise it assesses and group observations under the corresponding procedure.

## Applies to

**Targets:** [Verification assessment](<../components/verification-assessment/verification-assessment.component.spec-report.md>) and [Report publisher](<../components/report-publisher/report-publisher.component.spec-report.md>).

### Conditions

A subject or one of its named native specifications has declared procedures or recorded observations.

## Criterion

On a subject with no procedures or observations, omit Verification. Show a subject-level procedure by name. When a native specification has one procedure, show both in one entry. Nest multiple procedures under their declaration. A run of the native suite itself can use the suite as its own procedure.

A declaration remains reachable without any observations. Recording a run must leave product membership unchanged.

## Rationale

The reviewer needs to see whether a procedure checks the original reservation as well as the decline.

## Supports

[Less time establishing what was checked](<../jobs/judge-whether-a-change-meets-its-requirements.job.spec-report.md#less-time-establishing-what-was-checked>).

## Related specifications

The [assessment](<../concepts/verification-assessment.concept.spec-report.md>) distinguishes the procedure from an observation.

**Feature**

- [Requirements traceability](<../features/requirements-traceability.feature.spec-report.md>)
- [Verification results](<../features/verification-results.feature.spec-report.md>)

**Quality attribute**

- [Usability](<../quality/usability/usability.quality-attribute.spec-report.md>)

## Verification

- [Compare declared procedures independently](<../../../../internal/verification/assessment_test.go#L10>)
- [Catalog a suite and resolve its declarations](<../../../../internal/integration/testdata/catalog.txtar>)
- [Compare observations across revisions and conditions](<../../../../internal/cli/product_test.go#L35>)

---

[View source](<../../../../specs/requirements/associate-procedures.requirement.spec.md#associate-verification-procedures-with-a-promise>)
