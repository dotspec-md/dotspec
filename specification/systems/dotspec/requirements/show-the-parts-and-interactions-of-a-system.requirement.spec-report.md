---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/architecture-views.requirement.spec.md#show-the-parts-and-interactions-of-a-system"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Show the parts and interactions of a system

## Statement

Distinguish what a system contains from what its parts communicate with and which contracts they depend on.

## Applies to

**Targets:** [Specification model](<../components/specification-model/specification-model.component.spec-report.md>) and [Report publisher](<../components/report-publisher/report-publisher.component.spec-report.md>).

### Conditions

System and component reports with parts, interactions or interfaces.

## Criterion

Lead the component view with authored Architecture content. Place immediate parts inside a labeled boundary. Identify declared external interaction partners. When both structure and context are available, present separate diagrams. Connect visible direct peers only for explicit interactions and draw a reciprocal interaction once. Draw an edge to a visible interface for an explicit Contracts link. A prose mention alone creates no edge.

List Subsystems, Components and Interfaces when populated. After a part’s description, list its explicit domain responsibilities. Label each domain link with the reporting system’s role or Unassessed. Keep strategic annotations out of the diagrams. Readers can open a subsystem to see the contributions of its own parts. Interface details identify the provider or consumer.

## Rationale

A change to a contract affects callers that a containment diagram alone cannot identify.

## Supports

[Fewer overlooked dependencies](<../jobs/manage-requirements.job.spec-report.md#fewer-overlooked-dependencies>).

## Verification

- [Find the same promise through assessment and publication](<../../../../scripts/check-specification/reader.py>)
- [Check system boundaries, domain roles and contracts in live and saved specifications](<../../../../internal/model/boundaries_test.go#L68>)
- [Distinguish interactions and contract edges](<../../../../internal/specdoc/render_test.go#L16>)
- [Follow published routes and detect regressions](<../../../../scripts/check-example/check.py>)

## Related specifications

**Feature**

- [Specification reports](<../features/specification-reports.feature.spec-report.md>)

**Quality attribute**

- [Usability](<../quality/usability/usability.quality-attribute.spec-report.md>)

---

[View source](<../../../../specs/requirements/architecture-views.requirement.spec.md#show-the-parts-and-interactions-of-a-system>)
