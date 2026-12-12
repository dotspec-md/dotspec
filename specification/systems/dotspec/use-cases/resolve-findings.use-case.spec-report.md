---
generated_by: dotspec
type: use-case-spec-report
source: "../../../../specs/use-cases/resolve-findings.use-case.spec.md#resolve-specification-problems"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Use cases](<../dotspec.system.spec-report.md#use-cases>)

# Resolve specification problems

## Goal

Correct a finding and establish whether the affected specification is ready to share.

## Primary actor

[Contributor](<../dotspec.system.spec-report.md#contributor>).

## Trigger

A check flags a reference after a booking scenario was renamed.

## Preconditions

The contributor has access to the affected sources and the check result.

## Main success scenario

<!-- dotspec-doc {"type":"scenario-spec-report","documents":"../../../../specs/use-cases/resolve-findings.use-case.spec.md#main-success-scenario"} -->

1. The contributor [locates the occurrence](<../requirements/locate-the-reference-that-needs-correction.requirement.spec-report.md>) identified by the finding.
2. The contributor compares the link to the [intended definition](<../requirements/resolve-references-to-files-and-definitions.requirement.spec-report.md>) and edits the referring source.
3. The contributor checks that file again. Dotspec reports its findings and the scope of the check.
4. The contributor [rebuilds](<build-generated-specification.use-case.spec-report.md>) when needed and [checks the whole project](<check-specifications.use-case.spec-report.md>) before sharing the result.

## Extensions

[Only the report is out of date](<#only-the-report-is-out-of-date>) · [Another error appears](<#another-error-appears>) · [Advice remains](<#advice-remains>) · [Discovery fails](<#discovery-fails>)

### Only the report is out of date

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/resolve-findings.use-case.spec.md#only-the-report-is-out-of-date"} -->

#### Handling

At step 1, the contributor verifies the source change and goes to step 4. Editing the published page would leave the [freshness check](<../requirements/identify-outdated-specification-reports.requirement.spec-report.md>) unresolved.

### Another error appears

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/resolve-findings.use-case.spec.md#another-error-appears"} -->

#### Handling

At step 3, correcting the first structural problem exposes another. Return to step 1 for that finding.

### Advice remains

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/resolve-findings.use-case.spec.md#advice-remains"} -->

#### Handling

At step 4, [advisories permit success](<../requirements/advice-permits-success.requirement.spec-report.md>). The contributor considers them separately and records unresolved decisions for the reviewer.

### Discovery fails

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/resolve-findings.use-case.spec.md#discovery-fails"} -->

#### Handling

At step 3 or 4, the contributor restores access and repeats the interrupted check or reports that review is incomplete.

## Success guarantees

The corrected source passes the relevant check and the contributor can tell which checks ran and which advice remains.

## Minimal guarantees

Checking leaves authored work intact. An incomplete scan remains visible to the contributor.

## System boundary

The dotspec CLI and the contributor’s editor. The contributor changes the authored files.

## Goal level

User task (sea level).

## Sequence

Representative. A contributor may fix several references before repeating a check. A focused check leaves the publication comparison for the whole project.

## Supports

[Less work based on superseded decisions](<../jobs/manage-requirements.job.spec-report.md#less-work-based-on-superseded-decisions>).

## Authority

The [diagnostic contract](<../../../../docs/reference/inspection.md#check-specifications>) defines the outcomes. The contributor judges whether the corrected destination is the right decision.

## Related specifications

**Feature**

- [Authoring handbook](<../features/authoring-handbook.feature.spec-report.md>)
- [Specification checks](<../features/specification-checks.feature.spec-report.md>)

---

[View source](<../../../../specs/use-cases/resolve-findings.use-case.spec.md#resolve-specification-problems>)
