---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/resolve-references.requirement.spec.md#resolve-references-to-files-and-definitions"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Resolve references to files and definitions

## Statement

Check direct local references against the addressed file and, for supported fragments, the indicated heading, identifier or native definition. Identify a broken reference at the referring occurrence.

## Applies to

**Targets:** [Source inspection](<../components/source-inspection/source-inspection.component.spec-report.md>).

### Conditions

Focused and project checks of successfully parsed selected sources and their enclosing system context.

## Criterion

Rename a cited scenario and check again. The finding identifies the referring source and the missing definition. Restore the name and the finding clears. A target outside the selected subtree can supply context without starting another traversal. Remote locators remain unfetched and uninspected fragments carry no claim of validation.

Apply the [reference contract](<../../../../docs/reference/inspection.md#references>) for supported addresses, repository boundaries, malformed targets and read failures.

## Rationale

An accessible file can still have lost the scenario that governed the change.

## Supports

[Less time finding the governing source](<../jobs/work-out-which-behavior-to-implement.job.spec-report.md#less-time-finding-the-governing-source>) and [Fewer overlooked dependencies](<../jobs/manage-requirements.job.spec-report.md#fewer-overlooked-dependencies>).

## Verification

- [Catalog a suite and resolve its declarations](<../../../../internal/integration/testdata/catalog.txtar>)
- [Reference resolution and repository boundaries](<../../../../internal/check/references_test.go#L113>)

## Related specifications

**Feature**

- [Specification catalog](<../features/specification-catalog.feature.spec-report.md>)
- [Specification checks](<../features/specification-checks.feature.spec-report.md>)

**Quality attribute**

- [Diagnosability](<../quality/usability/diagnosability/diagnosability.quality-attribute.spec-report.md>)

---

[View source](<../../../../specs/requirements/resolve-references.requirement.spec.md#resolve-references-to-files-and-definitions>)
