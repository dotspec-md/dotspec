---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/specification-catalog.requirement.spec.md#identify-the-governing-source-of-a-decision"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Identify the governing source of a decision

## Statement

Readers must be able to reach the decision from the declaring subject and from the applicable directory, whether it lives in authored Markdown or a native contract, model or executable suite.

## Applies to

**Targets:** [Specification model](<../components/specification-model/specification-model.component.spec-report.md>) and [Report publisher](<../components/report-publisher/report-publisher.component.spec-report.md>).

### Conditions

Published Markdown subjects and native sources declared under `specifications`. A declaration names what the source defines and addresses a file or an exact definition.

## Criterion

From a feature and the system’s Requirements directory, reach the suite it declares. From its inventory entry, find the declaration. Adding a case inside the same suite requires no Markdown edit. Where the author names a particular definition, follow the link to that definition.

The project’s Specifications index includes both forms. Omit it when its only destination would be the project entry point. Each populated category lists ordinary subjects first, then a **Linked** group of declarations in alphabetical order, even when declarations are the only members. On the owner’s report the link opens the native source. Elsewhere in scope it opens the owner’s declaration entry, which links to the definition and its category. Changing a procedure leaves that entry’s address intact.

## Rationale

The booking rule can change in one place while several features continue to rely on it.

## Supports

[Less time finding the governing source](<../jobs/work-out-which-behavior-to-implement.job.spec-report.md#less-time-finding-the-governing-source>) and [Fewer accidental constraints](<../jobs/work-out-which-behavior-to-implement.job.spec-report.md#fewer-accidental-constraints>).

## Related specifications

[Governing source](<../concepts/governing-source.concept.spec-report.md>) explains the author’s choice. [Reference roles](<distinguish-governing-sources-from-contextual-references.requirement.spec-report.md>) distinguishes a declaration from an example or a check.

**Feature**

- [Specification catalog](<../features/specification-catalog.feature.spec-report.md>)

**Quality attribute**

- [Usability](<../quality/usability/usability.quality-attribute.spec-report.md>)

## Verification

- [Add and retire the project catalog as the first additional subject changes](<../../internal/cli/build_test.go#L1098>)
- [Check system boundaries, domain roles and contracts in live and saved specifications](<../../internal/model/boundaries_test.go#L68>)
- [Catalog a suite and resolve its declarations](<../../internal/integration/testdata/catalog.txtar>)
- [Publish native sources under their declared categories](<../../internal/specdoc/catalog_test.go#L18>)

---

[View source](<../../specs/requirements/specification-catalog.requirement.spec.md#identify-the-governing-source-of-a-decision>)
