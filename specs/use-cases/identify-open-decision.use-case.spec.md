---
type: use-case-spec
id: identify-open-decision
---

# Identify an unresolved decision

## Goal

Find a question that needs an answer and explain which behavior depends on it.

## System boundary

The dotspec reports and the sources they link to. The team makes the decision outside dotspec.

## Primary actor

[Product stakeholder](../dotspec.system.spec.md#product-stakeholder).

## Goal level

User task (sea level).

## Trigger

The clerk needs to know whether an offer of another room is required after a decline.

## Preconditions

A contributor has shared the proposed specification.

## Minimal guarantees

The absence of a recorded question leaves the team free to raise a new one.

## Success guarantees

The clerk can point to the unresolved condition and its subject when asking for a decision.

## Main success scenario

1. The clerk opens the system’s [open questions](../requirements/open-questions.requirement.spec.md) and looks for the question about alternatives.
2. The index names the affected subject and links to the authored question in context.
3. The clerk compares the proposal to offer another room with the existing obligation to keep the original booking.
4. The clerk tells the contributor which choice needs agreement and which promise already holds.

## Extensions

### No matching question

#### Handling

At step 1, there is no index or the question is absent. The clerk reads the relevant [governing source](../requirements/specification-catalog.requirement.spec.md). If the issue remains, the clerk asks the contributor to [record it](document-decision.use-case.spec.md).

### A decision has replaced the question

#### Handling

At step 2, a newer report contains the decision. The clerk [reviews the revised behavior](review-behavior.use-case.spec.md) and follows the new source.

## Sequence

Representative. The clerk can reach the question through the affected subject or through the project’s open questions.

## Supports

[Fewer assumptions mistaken for decisions](../jobs/develop-requirements.job.spec.md#fewer-assumptions-mistaken-for-decisions).

## Authority

The [question index](../requirements/open-questions.requirement.spec.md) covers recorded questions. People decide when an answer is sufficient.
