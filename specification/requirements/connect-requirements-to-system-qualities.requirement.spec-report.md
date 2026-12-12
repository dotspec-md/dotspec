---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/classify-requirements.requirement.spec.md#connect-requirements-to-system-qualities"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Connect requirements to system qualities

## Statement

Resolve each classification against that system’s declarations. Identify missing attributes so a contributor can correct the reference or adopt the intended term.

## Applies to

**Targets:** [Source inspection](<../components/source-inspection/source-inspection.component.spec-report.md>) and [Specification model](<../components/specification-model/specification-model.component.spec-report.md>).

### Conditions

Requirements that identify one or more qualities adopted by their governing system.

## Criterion

Classify one requirement under two declared qualities. Both references resolve and both attribute reports lead to the same promise. Change one ID to an undeclared term and check that the advisory identifies the unresolved classification without causing the check to fail.

When a focused inspection cites a requirement owned by a component, use the system reached through the component’s **Part of** links unless the requirement selects a system explicitly. If the inspection lacks the component or its parent, leave that classification uninspected. An enclosing directory may describe an unrelated system.

## Rationale

An accessible diagnostic can also improve diagnosability. A reviewer of either quality needs to find the same requirement.

## Supports

[Fewer missed obligations](<../jobs/work-out-which-behavior-to-implement.job.spec-report.md#fewer-missed-obligations>).

## Related specifications

[Directory membership](<list-the-subjects-that-apply-to-each-part.requirement.spec-report.md>) governs the links from an attribute to its requirements.

**Feature**

- [Quality models](<../features/quality-models.feature.spec-report.md>)

**Quality attribute**

- [Diagnosability](<../quality/usability/diagnosability/diagnosability.quality-attribute.spec-report.md>)

## Verification

- [Check local quality classifications](<../../internal/integration/testdata/classified-requirements.txtar>)
- [Resolve a cited requirement through its own component and system](<../../internal/model/system_association_test.go#L199>)
- [Follow published routes and detect regressions](<../../scripts/check-example/check.py>)

---

[View source](<../../specs/requirements/classify-requirements.requirement.spec.md#connect-requirements-to-system-qualities>)
