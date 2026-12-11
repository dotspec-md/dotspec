---
type: use-case-spec
id: resolve-findings
---

# Resolve specification problems

## Goal

Correct a finding and establish whether the affected specification is ready to share.

## System boundary

The dotspec CLI and the contributor’s editor. The contributor changes the authored files.

## Primary actor

[Contributor](../dotspec.system.spec.md#contributor).

## Goal level

User task (sea level).

## Trigger

A check flags a reference after a booking scenario was renamed.

## Preconditions

The contributor has access to the affected sources and the check result.

## Minimal guarantees

Checking leaves authored work intact. An incomplete scan remains visible to the contributor.

## Success guarantees

The corrected source passes the relevant check and the contributor can tell which checks ran and which advice remains.

## Main success scenario

1. The contributor [locates the occurrence](../quality/usability/diagnosability/locate-finding.requirement.spec.md) identified by the finding.
2. The contributor compares the link to the [intended definition](../requirements/resolve-references.requirement.spec.md) and edits the referring source.
3. The contributor checks that file again. Dotspec reports its findings and the scope of the check.
4. The contributor [rebuilds](build-generated-specification.use-case.spec.md) when needed and [checks the whole project](check-specifications.use-case.spec.md) before sharing the result.

## Extensions

### Only the report is out of date

#### Handling

At step 1, the contributor verifies the source change and goes to step 4. Editing the published page would leave the [freshness check](../requirements/report-freshness.requirement.spec.md) unresolved.

### Another error appears

#### Handling

At step 3, correcting the first structural problem exposes another. Return to step 1 for that finding.

### Advice remains

#### Handling

At step 4, [advisories permit success](../requirements/advice-permits-success.requirement.spec.md). The contributor considers them separately and records unresolved decisions for the reviewer.

### Discovery fails

#### Handling

At step 3 or 4, the contributor restores access and repeats the interrupted check or reports that review is incomplete.

## Sequence

Representative. A contributor may fix several references before repeating a check. A focused check leaves the publication comparison for the whole project.

## Supports

[Less work based on superseded decisions](../jobs/manage-requirements.job.spec.md#less-work-based-on-superseded-decisions).

## Authority

The [diagnostic contract](../../docs/reference/inspection.md#check-specifications) defines the outcomes. The contributor judges whether the corrected destination is the right decision.
