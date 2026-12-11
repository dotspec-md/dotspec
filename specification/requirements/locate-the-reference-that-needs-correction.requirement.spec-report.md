---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/quality/usability/diagnosability/locate-finding.requirement.spec.md#locate-the-reference-that-needs-correction"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Locate the reference that needs correction

## Statement

The finding must identify the referring location and the address that failed so the contributor can correct the reference from the report.

## Applies to

**Targets:** [Source inspection](<../components/source-inspection/source-inspection.component.spec-report.md>) and [Command line adapter](<../components/command-line-adapter/command-line-adapter.component.spec-report.md>).

### Conditions

A contributor checks a readable source containing a relative reference to a missing file or a supported definition that has been renamed.

## Criterion

Place a valid link beside a broken one. Identify the source path and occurrence of the broken link. In text output, show the finding before the summary, identify the missing target and exclude that missing file from the list of existing context files. For a renamed definition, identify the missing definition as well as the referring file. Restore the target and repeat the check to confirm the finding clears.

## Rationale

Telling a maintainer that a contract is missing leaves them guessing which of its callers still uses an old name.

## Supports

[Less time finding affected decisions](<../jobs/manage-requirements.job.spec-report.md#less-time-finding-affected-decisions>).

## Verification

- [Find the referring source and distinguish missing context](<../../internal/cli/check_test.go#L49>)
- [Find a renamed scenario in a suite](<../../internal/integration/testdata/catalog.txtar>)

## Related specifications

**Feature**

- [Specification checks](<../features/specification-checks.feature.spec-report.md>)

**Quality attribute**

- [Diagnosability](<../quality/usability/diagnosability/diagnosability.quality-attribute.spec-report.md>)

---

[View source](<../../specs/quality/usability/diagnosability/locate-finding.requirement.spec.md#locate-the-reference-that-needs-correction>)
