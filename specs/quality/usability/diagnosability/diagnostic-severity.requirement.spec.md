---
type: requirement-spec
id: diagnostic-severity
quality_attributes: [diagnosability, accessibility]
verification:
  - name: CLI quality-contract test for severity without styling
    source: ../../../../internal/cli/quality_contracts_test.go#TestDiagnosticSeverityQualityContract
---

# Diagnostic severity is available without styling

## Applies to

**Targets:** [Command line adapter](../../../../internal/cli/specs/command-line-adapter.component.spec.md).

### Conditions

Human-readable reports from project-wide and focused specification checks.

## Statement

Every diagnostic must identify its severity using a text label independently
of terminal styling.

## Criterion

Use the text-label rule in [Statement](#statement), with supported severity values
defined by the [check report contract](../../../../docs/reference/inspection.md#check-specifications).

## Rationale

Contributors need to distinguish diagnostic severities when reading plain-text
logs or using tools that do not convey color. This criterion addresses that
specific need. Other accessibility concerns require separate checks.

## Related specifications

[Specification inspection](../../../concepts/specification-inspection.concept.spec.md)
describes the report and inspection behavior. The
[check report contract](../../../../docs/reference/inspection.md#check-specifications) defines the
supported severity values and report structure.

## Supports

[Less time finding affected decisions](../../../jobs/manage-requirements.job.spec.md#less-time-finding-affected-decisions).
