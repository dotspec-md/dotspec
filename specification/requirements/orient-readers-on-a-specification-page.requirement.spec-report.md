---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/report-layout.requirement.spec.md#orient-readers-on-a-specification-page"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Orient readers on a specification page

## Statement

Open system and component reports with the subject’s name and authored description. Show Overview after Purpose wherever both appear, including on features. Let readers navigate by populated sections and browse separate collections.

## Applies to

**Targets:** [Report publisher](<../components/report-publisher/report-publisher.component.spec-report.md>).

### Conditions

System, component and feature reports with any combination of populated sections.

## Criterion

Start **On this page** and **Browse specifications** collapsed. The first links once to each visible top-level body section in reading order. The second offers an alphabetical list of collections with separate browsing destinations. On systems and components, group links under plain labels in the same order as the authoring guides. Let long rows wrap.

- **Context** covers Purpose, Overview, Goals, Stakeholders and Jobs, followed on a fresh row by Scope, Domains, Domain responsibilities, Environment, Assumptions, Constraints and Rules. A component presents Responsibilities and Domain responsibilities together before Scope.
- **Functionality** covers Features and Use cases.
- **Requirements** covers Requirements and Quality Attributes.
- **Design** covers Concepts, Synchronizations, Architecture and Contracts.

Omit empty groups. Show additional populated sections as direct links. Keep group labels in navigation and stakeholder needs in the body. Present scope before exclusions, with **Out of scope** as an addressable subsection even when it is the only scope content. Omit Scope when both are absent. Preserve local heading hierarchy.

Across reports keep purely navigational links in the page navigation. Body sections describe authored subjects and relationships. Definitions of dotspec categories belong in the handbook.

## Rationale

Readers can use a familiar route through a small specification or a large one.

## Supports

[Less time finding the governing source](<../jobs/work-out-which-behavior-to-implement.job.spec-report.md#less-time-finding-the-governing-source>).

## Verification

- [Read the system sections in order](<../../internal/cli/build_test.go#L419>)
- [Read optional context sections](<../../internal/cli/build_test.go#L528>)
- [Group system and component links with native sources](<../../internal/specdoc/catalog_test.go#L18>)
- [Preserve the section map on the website](<../../scripts/generate/web_test.go#L146>)
- [Place feature overview after purpose](<../../internal/cli/build_test.go#L932>)

## Related specifications

**Feature**

- [Specification reports](<../features/specification-reports.feature.spec-report.md>)

**Quality attribute**

- [Usability](<../quality/usability/usability.quality-attribute.spec-report.md>)

---

[View source](<../../specs/requirements/report-layout.requirement.spec.md#orient-readers-on-a-specification-page>)
