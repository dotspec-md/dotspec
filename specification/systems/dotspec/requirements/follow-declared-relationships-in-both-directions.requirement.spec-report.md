---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/follow-relationships.requirement.spec.md#follow-declared-relationships-in-both-directions"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Follow declared relationships in both directions

## Statement

Let readers follow a declared relationship to its destination and return to the passage that made the connection. Keep the meaning and wording of the relationship visible.

## Applies to

**Targets:** [Specification model](<../components/specification-model/specification-model.component.spec-report.md>) and [Report publisher](<../components/report-publisher/report-publisher.component.spec-report.md>).

### Conditions

Generated pages for subjects, named entries and the relationships explicitly recorded between them.

## Criterion

A named goal or assumption on a system or component has a linked title and its statement preview when available. Open the exact entry in the owner’s collection and read its qualifications and references. Return from a prose citation through **Referenced by**. Only declared members populate a collection.

Follow a feature to a grouped requirement and back. Removing the link only in the report must produce a finding. Keep authored citations beside the component responsibilities they explain.

## Rationale

An implementer can work forward from a goal and a reviewer can trace a changed requirement back to the behaviors that rely on it.

## Supports

[Fewer overlooked dependencies](<../jobs/manage-requirements.job.spec-report.md#fewer-overlooked-dependencies>) and [Less time finding affected decisions](<../jobs/manage-requirements.job.spec-report.md#less-time-finding-affected-decisions>).

## Related specifications

[Direct incoming references](<find-direct-references-to-a-source.requirement.spec-report.md>) provide the corresponding source lookup.

**Feature**

- [Requirements traceability](<../features/requirements-traceability.feature.spec-report.md>)

**Quality attribute**

- [Usability](<../quality/usability/usability.quality-attribute.spec-report.md>)

## Verification

- [Check ownership, applicability and feature links in live and saved specifications](<../../../../internal/model/boundaries_test.go#L9>)
- [Preserve scoped links and named entries](<../../../../internal/cli/build_test.go#L651>)
- [Check the published connections](<../../../../internal/specdoc/files_test.go#L163>)
- [Follow a promise from feature and system indexes](<../../../../scripts/check-example/check.py>)

---

[View source](<../../../../specs/requirements/follow-relationships.requirement.spec.md#follow-declared-relationships-in-both-directions>)
