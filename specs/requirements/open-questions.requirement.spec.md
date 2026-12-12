---
type: requirement-spec
quality_attributes: [usability]
verification:
  - name: Follow an open question on a locally authored requirement for another system
    source: ../../internal/cli/product_test.go#TestProjectPublishingOnlyExternalRequirements
  - name: Add and resolve the last open question
    source: ../../internal/cli/build_test.go#TestGeneratedOpenQuestionsLifecycle
---

# Surface unresolved decisions across the project

## Applies to

**Targets:** [Report publisher](../../internal/specdoc/specs/report-publisher.component.spec.md).

### Conditions

A project with authored open questions or a rebuild after the final question is resolved.

## Statement

Direct readers from the project’s entry point to the open questions in its locally authored specifications, including those for other systems. Identify each subject and link its question to the passage where it was asked.

## Criterion

Add a question to a requirement. The authored question and subject appear in `specification/open-questions.md`. Follow the link to the full passage. Resolve the last question and rebuild. The index and the navigation link disappear together.

## Rationale

A question about simultaneous requests should reach the clerk even when it was recorded deep in a component.

## Supports

[Fewer assumptions mistaken for decisions](../jobs/develop-requirements.job.spec.md#fewer-assumptions-mistaken-for-decisions) and [Earlier discovery of missing needs](../jobs/develop-requirements.job.spec.md#earlier-discovery-of-missing-needs).
