---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/open-questions.requirement.spec.md#surface-unresolved-decisions-across-the-project"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Surface unresolved decisions across the project

## Statement

Direct readers from the project’s entry point to the open questions in its locally authored specifications, including those for other systems. Identify each subject and link its question to the passage where it was asked.

## Applies to

**Targets:** [Report publisher](<../components/report-publisher/report-publisher.component.spec-report.md>).

### Conditions

A project with authored open questions or a rebuild after the final question is resolved.

## Criterion

Add a question to a requirement. The authored question and subject appear in `specification/open-questions.md`. Follow the link to the full passage. Resolve the last question and rebuild. The index and the navigation link disappear together.

## Rationale

A question about simultaneous requests should reach the clerk even when it was recorded deep in a component.

## Supports

[Fewer assumptions mistaken for decisions](<../jobs/develop-requirements.job.spec-report.md#fewer-assumptions-mistaken-for-decisions>) and [Earlier discovery of missing needs](<../jobs/develop-requirements.job.spec-report.md#earlier-discovery-of-missing-needs>).

## Verification

- [Follow an open question on a locally authored requirement for another system](<../../internal/cli/product_test.go#L217>)
- [Add and resolve the last open question](<../../internal/cli/build_test.go#L300>)

## Related specifications

**Feature**

- [Specification reports](<../features/specification-reports.feature.spec-report.md>)

**Quality attribute**

- [Usability](<../quality/usability/usability.quality-attribute.spec-report.md>)

---

[View source](<../../specs/requirements/open-questions.requirement.spec.md#surface-unresolved-decisions-across-the-project>)
