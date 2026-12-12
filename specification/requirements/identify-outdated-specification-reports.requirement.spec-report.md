---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/report-freshness.requirement.spec.md#identify-outdated-specification-reports"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Identify outdated specification reports

## Statement

Compare the generated specification with the expected output from the current sources without changing files during a check. Report drift separately from an inspection that could not finish.

## Applies to

**Targets:** [Project operations](<../components/project-operations/project-operations.component.spec-report.md>) and [Report publisher](<../components/report-publisher/report-publisher.component.spec-report.md>).

### Conditions

Whole-project checks and builds with reporting enabled. A focused or subtree check excludes generated output.

## Criterion

Alter an authored condition, remove a report link, move a member to the wrong directory or change a displayed observation. A project check identifies drift in each case. Rebuild to restore the expected output and retire obsolete generated pages under `specification/`. Preserve authored files and leave files outside the publication directory alone. This applies also when a previous build grouped the root under `systems/`. An ordinary build must leave one current edition. A second build with identical inputs writes and removes nothing.

If source errors prevent planning, leave the last publication in place. If installation fails, restore any pages already replaced or removed and discard newly installed pages. Preserve a file that became team-owned during installation. Distinguish checked, blocked, out-of-scope and incomplete inspections as defined by [the check contract](<../../docs/reference/inspection.md#check-the-generated-requirements-specification>). A completed comparison can still find stale pages.

## Rationale

A reviewer who reads an earlier rule could accept a change the team has since ruled out.

## Supports

[Less work based on superseded decisions](<../jobs/manage-requirements.job.spec-report.md#less-work-based-on-superseded-decisions>).

## Verification

- [Compare project publication with focused inspection](<../../internal/project/project_test.go#L13>)
- [Detect missing and misdirected content](<../../internal/specdoc/files_test.go#L46>)
- [Move an existing publication without touching team instructions](<../../internal/cli/build_test.go#L1226>)
- [Preserve authored documents](<../../internal/specdoc/files_test.go#L81>)
- [Restore the last edition if an authored file appears during installation](<../../internal/specdoc/files_test.go#L125>)
- [Stop at nested project and repository boundaries](<../../internal/specdoc/files_test.go#L275>)
- [State exactly which checks ran](<../../internal/cli/check_test.go#L79>)
- [Follow published routes and detect regressions](<../../scripts/check-example/check.py>)

## Related specifications

**Feature**

- [Specification checks](<../features/specification-checks.feature.spec-report.md>)

**Quality attribute**

- [Repeatability](<../quality/reliability/repeatability/repeatability.quality-attribute.spec-report.md>)
- [Source preservation](<../quality/reliability/source-preservation/source-preservation.quality-attribute.spec-report.md>)

---

[View source](<../../specs/requirements/report-freshness.requirement.spec.md#identify-outdated-specification-reports>)
