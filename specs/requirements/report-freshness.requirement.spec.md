---
type: requirement-spec
quality_attributes: [repeatability, source-preservation]
verification:
  - name: Compare project publication with focused inspection
    source: ../../internal/project/project_test.go#TestPublicationAndInspection
  - name: Detect missing and misdirected content
    source: ../../internal/specdoc/files_test.go#TestCheckRenderedSourceAndRoutes
  - name: Move an existing publication without touching team instructions
    source: ../../internal/cli/build_test.go#TestRebuildPreviousLayout
  - name: Preserve authored documents
    source: ../../internal/specdoc/files_test.go#TestWritePreservesAuthoredFiles
  - name: Restore the last edition if an authored file appears during installation
    source: ../../internal/specdoc/files_test.go#TestInstallPagesRollsBack
  - name: Stop at nested project and repository boundaries
    source: ../../internal/specdoc/files_test.go#TestWriteRespectsNestedProjectBoundaries
  - name: State exactly which checks ran
    source: ../../internal/cli/check_test.go#TestCheckTextStatesGeneratedSpecificationScope
  - name: Follow published routes and detect regressions
    source: ../../scripts/check-example/check.py
---

# Identify outdated specification reports

## Applies to

**Targets:** [Project operations](../../internal/project/specs/project-operations.component.spec.md) and [Report publisher](../../internal/specdoc/specs/report-publisher.component.spec.md).

### Conditions

Whole-project checks and builds with reporting enabled. A focused or subtree check excludes generated output.

## Statement

Compare the generated specification with the expected output from the current sources without changing files during a check. Report drift separately from an inspection that could not finish.

## Criterion

Alter an authored condition, remove a report link, move a member to the wrong directory or change a displayed observation. A project check identifies drift in each case. Rebuild to restore the expected output and retire obsolete generated pages under `specification/`. Preserve authored files and leave files outside the publication directory alone. This applies also when a previous build grouped the root under `systems/`. An ordinary build must leave one current edition. A second build with identical inputs writes and removes nothing.

If source errors prevent planning, leave the last publication in place. If installation fails, restore any pages already replaced or removed and discard newly installed pages. Preserve a file that became team-owned during installation. Distinguish checked, blocked, out-of-scope and incomplete inspections as defined by [the check contract](../../docs/reference/inspection.md#check-the-generated-requirements-specification). A completed comparison can still find stale pages.

## Rationale

A reviewer who reads an earlier rule could accept a change the team has since ruled out.

## Supports

[Less work based on superseded decisions](../jobs/manage-requirements.job.spec.md#less-work-based-on-superseded-decisions).
