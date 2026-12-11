---
type: requirement-spec
quality_attributes: [diagnosability]
verification:
  - name: Find the referring source and distinguish missing context
    source: ../../../../internal/cli/check_test.go#TestCheckTextLeadsWithFindingsAndListsExistingContext
  - name: Find a renamed scenario in a suite
    source: ../../../../internal/integration/testdata/catalog.txtar
---
# Locate the reference that needs correction

## Applies to

**Targets:** [Source inspection](../../../../internal/check/specs/source-inspection.component.spec.md) and [Command line adapter](../../../../internal/cli/specs/command-line-adapter.component.spec.md).

### Conditions

A contributor checks a readable source containing a relative reference to a missing file or a supported definition that has been renamed.

## Statement

The finding must identify the referring location and the address that failed so the contributor can correct the reference from the report.

## Criterion

Place a valid link beside a broken one. Identify the source path and occurrence of the broken link. In text output, show the finding before the summary, identify the missing target and exclude that missing file from the list of existing context files. For a renamed definition, identify the missing definition as well as the referring file. Restore the target and repeat the check to confirm the finding clears.

## Rationale

Telling a maintainer that a contract is missing leaves them guessing which of its callers still uses an old name.

## Supports

[Less time finding affected decisions](../../../jobs/manage-requirements.job.spec.md#less-time-finding-affected-decisions).
