---
generated_by: dotspec
type: use-case-spec-report
source: "../../../../specs/use-cases/identify-open-decision.use-case.spec.md#identify-an-unresolved-decision"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Use cases](<../dotspec.system.spec-report.md#use-cases>)

# Identify an unresolved decision

## Goal

Find a question that needs an answer and explain which behavior depends on it.

## Primary actor

[Product stakeholder](<../dotspec.system.spec-report.md#product-stakeholder>).

## Trigger

The clerk needs to know whether an offer of another room is required after a decline.

## Preconditions

A contributor has shared the proposed specification.

## Main success scenario

<!-- dotspec-doc {"type":"scenario-spec-report","documents":"../../../../specs/use-cases/identify-open-decision.use-case.spec.md#main-success-scenario"} -->

1. The clerk opens the system’s [open questions](<../requirements/surface-unresolved-decisions-across-the-project.requirement.spec-report.md>) and looks for the question about alternatives.
2. The index names the affected subject and links to the authored question in context.
3. The clerk compares the proposal to offer another room with the existing obligation to keep the original booking.
4. The clerk tells the contributor which choice needs agreement and which promise already holds.

## Extensions

[No matching question](<#no-matching-question>) · [A decision has replaced the question](<#a-decision-has-replaced-the-question>)

### No matching question

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/identify-open-decision.use-case.spec.md#no-matching-question"} -->

#### Handling

At step 1, there is no index or the question is absent. The clerk reads the relevant [governing source](<../requirements/identify-the-governing-source-of-a-decision.requirement.spec-report.md>). If the issue remains, the clerk asks the contributor to [record it](<document-decision.use-case.spec-report.md>).

### A decision has replaced the question

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/identify-open-decision.use-case.spec.md#a-decision-has-replaced-the-question"} -->

#### Handling

At step 2, a newer report contains the decision. The clerk [reviews the revised behavior](<review-behavior.use-case.spec-report.md>) and follows the new source.

## Success guarantees

The clerk can point to the unresolved condition and its subject when asking for a decision.

## Minimal guarantees

The absence of a recorded question leaves the team free to raise a new one.

## System boundary

The dotspec reports and the sources they link to. The team makes the decision outside dotspec.

## Goal level

User task (sea level).

## Sequence

Representative. The clerk can reach the question through the affected subject or through the project index.

## Supports

[Fewer assumptions mistaken for decisions](<../jobs/develop-requirements.job.spec-report.md#fewer-assumptions-mistaken-for-decisions>).

## Authority

The [question index](<../requirements/surface-unresolved-decisions-across-the-project.requirement.spec-report.md>) covers recorded questions. People decide when an answer is sufficient.

## Related specifications

**Feature**

- [Specification reports](<../features/specification-reports.feature.spec-report.md>)

---

[View source](<../../../../specs/use-cases/identify-open-decision.use-case.spec.md#identify-an-unresolved-decision>)
