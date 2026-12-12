---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/continue-after-invalid-spec.requirement.spec.md#continue-checking-after-a-structural-error"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Continue checking after a structural error

## Statement

When a discovered specification contains a structural error, dotspec must
continue inspecting the remaining discovered specifications.

## Applies to

**Targets:** [Source inspection](<../components/source-inspection/source-inspection.component.spec-report.md>).

### Conditions

Project-wide specification checks.

## Criterion

Put independent structural problems in two discovered files. The same completed scan identifies both files. Within each malformed source, report its first structural error and skip checks that depend on a valid structure.

## Rationale

One malformed specification must not hide problems in other files.

## Supports

[Fewer overlooked dependencies](<../jobs/manage-requirements.job.spec-report.md#fewer-overlooked-dependencies>).

## Related specifications

[Specification inspection](<../concepts/specification-inspection.concept.spec-report.md>)
provides the conceptual context. The
[report contract](<../../../../docs/reference/inspection.md#check-specifications>) describes report fields
and handling within an individual malformed file.

**Feature**

- [Specification checks](<../features/specification-checks.feature.spec-report.md>)

**Quality attribute**

- [Diagnosability](<../quality/usability/diagnosability/diagnosability.quality-attribute.spec-report.md>)

## Verification

- [Inspect other files after an error](<../../../../internal/check/check_test.go#L33>)

---

[View source](<../../../../specs/requirements/continue-after-invalid-spec.requirement.spec.md#continue-checking-after-a-structural-error>)
