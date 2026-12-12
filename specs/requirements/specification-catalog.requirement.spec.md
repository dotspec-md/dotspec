---
type: requirement-spec
quality_attributes: [usability]
verification:
  - name: Add and retire the project catalog as the first additional subject changes
    source: ../../internal/cli/build_test.go#TestMinimalPublication
  - name: Check system boundaries, domain roles and contracts in live and saved specifications
    source: ../../internal/model/boundaries_test.go#TestSystemDomainAndContractQueries
  - name: Catalog a suite and resolve its declarations
    source: ../../internal/integration/testdata/catalog.txtar
  - name: Publish native sources under their declared categories
    source: ../../internal/specdoc/catalog_test.go#TestNativeSpecificationCategories
---

# Identify the governing source of a decision

## Applies to

**Targets:** [Specification model](../../internal/model/specs/specification-model.component.spec.md) and [Report publisher](../../internal/specdoc/specs/report-publisher.component.spec.md).

### Conditions

Published Markdown subjects and native sources declared under `specifications`. A declaration names what the source defines and addresses a file or an exact definition.

## Statement

Readers must be able to reach the decision from the declaring subject and from the applicable directory, whether it lives in authored Markdown or a native contract, model or executable suite.

## Criterion

From a feature and the system’s Requirements directory, reach the suite it declares. From its inventory entry, find the declaration. Adding a case inside the same suite requires no Markdown edit. Where the author names a particular definition, follow the link to that definition.

The project’s Specifications index includes both forms. Omit it when its only destination would be the project entry point. Each populated category lists ordinary subjects first, then a **Linked** group of declarations in alphabetical order, even when declarations are the only members. On the owner’s report the link opens the native source. Elsewhere in scope it opens the owner’s declaration entry, which links to the definition and its category. Changing a procedure leaves that entry’s address intact.

## Rationale

The booking rule can change in one place while several features continue to rely on it.

## Supports

[Less time finding the governing source](../jobs/interpret-requirements.job.spec.md#less-time-finding-the-governing-source) and [Fewer accidental constraints](../jobs/interpret-requirements.job.spec.md#fewer-accidental-constraints).

## Related specifications

[Governing source](../concepts/governing-source.concept.spec.md) explains the author’s choice. [Reference roles](reference-roles.requirement.spec.md) distinguishes a declaration from an example or a check.
