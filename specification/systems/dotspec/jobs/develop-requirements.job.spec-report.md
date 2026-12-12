---
generated_by: dotspec
type: job-spec-report
source: "../../../../specs/jobs/develop-requirements.job.spec.md#agree-on-what-a-change-should-do"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Jobs](<../dotspec.system.spec-report.md#jobs>)

# Agree on what a change should do

## Job

Reach an agreement that lets the people affected and the people building the change predict the same results for the cases that matter.

## Performer

A [contributor](<../dotspec.system.spec-report.md#contributor>) working with [product stakeholders](<../dotspec.system.spec-report.md#product-stakeholder>) and [implementers](<../dotspec.system.spec-report.md#implementer>).

## Situation

A hotel asks us to prevent double bookings. Everyone agrees that two guests cannot have the same room. We haven’t discussed what to tell the second guest or what happens to the first guest’s confirmation.

## Supports

[Catch misunderstandings before building](<../goals.md#catch-misunderstandings-before-building>).

## Steps

### Find out whose problem we are solving

<!-- dotspec-doc {"type":"job-step-spec-report","documents":"../../../../specs/jobs/develop-requirements.job.spec.md#find-out-whose-problem-we-are-solving"} -->

Ask the clerk to walk through the last time two guests wanted the same room. What had the hotel already promised? Who had to put things right?

**Applies here**

- [Earlier discovery of missing needs](<#earlier-discovery-of-missing-needs>)

### Draw the boundary

<!-- dotspec-doc {"type":"job-step-spec-report","documents":"../../../../specs/jobs/develop-requirements.job.spec.md#draw-the-boundary"} -->

Choose a case we can decide now. One guest has received confirmation before the second request arrives. Two requests arriving at the same instant raise a separate question.

**Applies here**

- [Earlier discovery of missing needs](<#earlier-discovery-of-missing-needs>)
- [Fewer assumptions mistaken for decisions](<#fewer-assumptions-mistaken-for-decisions>)

**Supported by**

- [Start a specification project](<../use-cases/start-specification-project.use-case.spec-report.md>)

### Describe an acceptable result

<!-- dotspec-doc {"type":"job-step-spec-report","documents":"../../../../specs/jobs/develop-requirements.job.spec.md#describe-an-acceptable-result"} -->

State what each guest can expect. Identify something we can observe afterward. The second guest gets a decline and the reservation list still contains the first guest’s booking.

**Applies here**

- [Fewer conflicting interpretations](<#fewer-conflicting-interpretations>)

**Supported by**

- [Adopt a quality attribute for a system](<../use-cases/adopt-quality-attribute.use-case.spec-report.md>)
- [Create a specification draft](<../use-cases/create-specification.use-case.spec-report.md>)

### Evaluate the requirements

<!-- dotspec-doc {"type":"job-step-spec-report","documents":"../../../../specs/jobs/develop-requirements.job.spec.md#evaluate-the-requirements"} -->

Ask the clerk and the implementer independently what the desk should do. Try an alternative that could satisfy the words and still leave a guest stranded. Check other policies for conflicting instructions.

**Applies here**

- [Earlier detection of conflicts](<#earlier-detection-of-conflicts>)
- [Fewer conflicting interpretations](<#fewer-conflicting-interpretations>)

**Supported by**

- [Check specifications before committing](<../use-cases/check-specifications.use-case.spec-report.md>)

### Settle differences and share the decision

<!-- dotspec-doc {"type":"job-step-spec-report","documents":"../../../../specs/jobs/develop-requirements.job.spec.md#settle-differences-and-share-the-decision"} -->

Agree on the response and what must remain true afterward. Leave an unanswered question with the person who can settle it. Make clear whether work can proceed while that question is open.

**Applies here**

- [Earlier detection of conflicts](<#earlier-detection-of-conflicts>)
- [Fewer assumptions mistaken for decisions](<#fewer-assumptions-mistaken-for-decisions>)

## Outcomes

### Earlier discovery of missing needs

<!-- dotspec-doc {"type":"desired-outcome-spec-report","documents":"../../../../specs/jobs/develop-requirements.job.spec.md#earlier-discovery-of-missing-needs"} -->

Reduce the chance that the team first learns about an affected person’s needs after implementation has begun.

**Supported by**

- [Authoring handbook](<../features/authoring-handbook.feature.spec-report.md>)
- [Review proposed product behavior](<../use-cases/review-behavior.use-case.spec-report.md>)
- [Specification reports](<../features/specification-reports.feature.spec-report.md>)
- [Surface unresolved decisions across the project](<../requirements/surface-unresolved-decisions-across-the-project.requirement.spec-report.md>)
- [Write and revise a first requirement](<../requirements/write-and-revise-a-first-requirement.requirement.spec-report.md>)

#### Applies to

[Find out whose problem we are solving](<#find-out-whose-problem-we-are-solving>) and [Draw the boundary](<#draw-the-boundary>).

### Fewer conflicting interpretations

<!-- dotspec-doc {"type":"desired-outcome-spec-report","documents":"../../../../specs/jobs/develop-requirements.job.spec.md#fewer-conflicting-interpretations"} -->

Reduce the chance that two people working from the same agreement predict different results for the same case.

**Supported by**

- [Authoring handbook](<../features/authoring-handbook.feature.spec-report.md>)
- [Document a product decision](<../use-cases/document-decision.use-case.spec-report.md>)
- [Find authoring guidance in the installed CLI](<../requirements/find-authoring-guidance-in-the-installed-cli.requirement.spec-report.md>)
- [Look up a term in its defining context](<../requirements/look-up-a-term-in-its-defining-context.requirement.spec-report.md>)
- [Prepare a change for review](<../use-cases/prepare-specifications.use-case.spec-report.md>)
- [Quality models](<../features/quality-models.feature.spec-report.md>)
- [Repeated inspections produce equivalent reports](<../requirements/repeatable-inspection.requirement.spec-report.md>)
- [Reuse a quality definition in a system](<../requirements/reuse-a-quality-definition-in-a-system.requirement.spec-report.md>)
- [Review proposed product behavior](<../use-cases/review-behavior.use-case.spec-report.md>)
- [Specification templates](<../features/specification-templates.feature.spec-report.md>)
- [Start an editable specification in the chosen format](<../requirements/start-an-editable-specification-in-the-chosen-format.requirement.spec-report.md>)

#### Applies to

[Describe an acceptable result](<#describe-an-acceptable-result>) and [Evaluate the requirements](<#evaluate-the-requirements>).

### Earlier detection of conflicts

<!-- dotspec-doc {"type":"desired-outcome-spec-report","documents":"../../../../specs/jobs/develop-requirements.job.spec.md#earlier-detection-of-conflicts"} -->

**ID:** OUT-009

Reduce the chance that the team starts work with two commitments it cannot keep together.

**Supported by**

- [Check specifications before committing](<../use-cases/check-specifications.use-case.spec-report.md>)

#### Applies to

[Evaluate the requirements](<#evaluate-the-requirements>) and [Settle differences and share the decision](<#settle-differences-and-share-the-decision>).

### Fewer assumptions mistaken for decisions

<!-- dotspec-doc {"type":"desired-outcome-spec-report","documents":"../../../../specs/jobs/develop-requirements.job.spec.md#fewer-assumptions-mistaken-for-decisions"} -->

Reduce the chance that someone starts work believing the team settled a question it left open.

**Supported by**

- [Advice permits a successful check](<../requirements/advice-permits-success.requirement.spec-report.md>)
- [Distinguish governing sources from contextual references](<../requirements/distinguish-governing-sources-from-contextual-references.requirement.spec-report.md>)
- [Identify an unresolved decision](<../use-cases/identify-open-decision.use-case.spec-report.md>)
- [Specification templates](<../features/specification-templates.feature.spec-report.md>)
- [Surface unresolved decisions across the project](<../requirements/surface-unresolved-decisions-across-the-project.requirement.spec-report.md>)

#### Applies to

[Draw the boundary](<#draw-the-boundary>) and [Settle differences and share the decision](<#settle-differences-and-share-the-decision>).

## Evidence

The [booking desk exercise](<../../../../docs/cli-handbook/guides/build-your-first-specification.md>) illustrates the job. The steps and outcomes are hypotheses. Ask a contributor about the last request two people interpreted differently. When did they notice, and what helped them reach agreement?

---

[View source](<../../../../specs/jobs/develop-requirements.job.spec.md#agree-on-what-a-change-should-do>)
