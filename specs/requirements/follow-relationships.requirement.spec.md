---
type: requirement-spec
quality_attributes: [usability]
verification:
  - name: Check ownership, applicability and feature links in live and saved specifications
    source: ../../internal/model/boundaries_test.go#TestObligationScopesAndTraceability
  - name: Preserve scoped links and named entries
    source: ../../internal/cli/build_test.go#TestNamedOverviewEntriesKeepScopedDetailAndLinks
  - name: Check the published connections
    source: ../../internal/specdoc/files_test.go#TestCheckScopedLinksAndIndexMembership
  - name: Follow a promise from feature and system indexes
    source: ../../scripts/check-example/check.py
---

# Follow declared relationships in both directions

## Applies to

**Targets:** [Specification model](../../internal/model/specs/specification-model.component.spec.md) and [Report publisher](../../internal/specdoc/specs/report-publisher.component.spec.md).

### Conditions

Generated pages for subjects, named entries and the relationships explicitly recorded between them.

## Statement

Let readers follow a declared relationship to its destination and return to the passage that made the connection. Keep the meaning and wording of the relationship visible.

## Criterion

A named goal or assumption on a system or component has a linked title and its statement preview when available. Open the exact entry in the owner’s collection and read its qualifications and references. Return from a prose citation through **Referenced by**. Only declared members populate a collection.

Follow a feature to a grouped requirement and back. Removing the link only in the report must produce a finding. Keep authored citations beside the component responsibilities they explain.

## Rationale

An implementer can work forward from a goal and a reviewer can trace a changed requirement back to the behaviors that rely on it.

## Supports

[Fewer overlooked dependencies](../jobs/manage-requirements.job.spec.md#fewer-overlooked-dependencies) and [Less time finding affected decisions](../jobs/manage-requirements.job.spec.md#less-time-finding-affected-decisions).

## Related specifications

[Direct incoming references](incoming-references.requirement.spec.md) provide the corresponding source lookup.
