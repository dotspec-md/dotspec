---
type: requirement-spec
quality_attributes: [source-fidelity]
verification:
  - name: Follow the strategic role of each dotspec domain to its responsible component
    source: ../../scripts/check-specification/reader.py
  - name: Check system boundaries, domain roles and contracts in live and saved specifications
    source: ../../internal/model/boundaries_test.go#TestSystemDomainAndContractQueries
  - name: Compare two independent assessments
    source: ../../internal/integration/testdata/domain-strategy.txtar
  - name: Follow published routes and detect regressions
    source: ../../scripts/check-example/check.py
---

# Show each system’s assessment of a domain

## Applies to

**Targets:** [Specification model](../../internal/model/specs/specification-model.component.spec.md) and [Report publisher](../../internal/specdoc/specs/report-publisher.component.spec.md).

### Conditions

Reports that include domain assessments, responsibilities or terms.

## Statement

Keep the domain definition independent and show its strategic role in the context of each assessing system.

## Criterion

Present assessments in source order. Each heading links to the domain and gives its role for that system, including Unassessed when omitted. Use the heading’s native Markdown fragment for assessment links. Show the activity, rationale and the assessing system’s own responsibilities in prose. A shared responsibility has one full-text home with links from the other assessments.

The domain page includes its optional glossary and links to the systems and components doing the work across the selected project. Citing a domain or term alone creates no responsibility.

## Rationale

One system can differentiate itself through a capability that another treats as routine.

## Supports

[Fewer accidental constraints](../jobs/interpret-requirements.job.spec.md#fewer-accidental-constraints).

## Related specifications

[Architecture](architecture-views.requirement.spec.md) shows the responsibilities of each immediate part.
