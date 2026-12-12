---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/domain-views.requirement.spec.md#show-each-systems-assessment-of-a-domain"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Show each system’s assessment of a domain

## Statement

Keep the domain definition independent and show its strategic role in the context of each assessing system.

## Applies to

**Targets:** [Specification model](<../components/specification-model/specification-model.component.spec-report.md>) and [Report publisher](<../components/report-publisher/report-publisher.component.spec-report.md>).

### Conditions

Reports that include domain assessments, responsibilities or terms.

## Criterion

Present assessments in source order. Each heading links to the domain and gives its role for that system, including Unassessed when omitted. Use the heading’s native Markdown fragment for assessment links. Show the activity, rationale and the assessing system’s own responsibilities in prose. A shared responsibility has one full-text home with links from the other assessments.

The domain page includes its optional glossary and links to the systems and components doing the work across the selected project. Citing a domain or term alone creates no responsibility.

## Rationale

One system can differentiate itself through a capability that another treats as routine.

## Supports

[Fewer accidental constraints](<../jobs/work-out-which-behavior-to-implement.job.spec-report.md#fewer-accidental-constraints>).

## Related specifications

[Architecture](<show-the-parts-and-interactions-of-a-system.requirement.spec-report.md>) shows the responsibilities of each immediate part.

**Feature**

- [Specification reports](<../features/specification-reports.feature.spec-report.md>)

**Quality attribute**

- [Source fidelity](<../quality/reliability/source-fidelity/source-fidelity.quality-attribute.spec-report.md>)

## Verification

- [Follow the strategic role of each dotspec domain to its responsible component](<../../../../scripts/check-specification/reader.py>)
- [Check system boundaries, domain roles and contracts in live and saved specifications](<../../../../internal/model/boundaries_test.go#L68>)
- [Compare two independent assessments](<../../../../internal/integration/testdata/domain-strategy.txtar>)
- [Follow published routes and detect regressions](<../../../../scripts/check-example/check.py>)

---

[View source](<../../../../specs/requirements/domain-views.requirement.spec.md#show-each-systems-assessment-of-a-domain>)
