---
type: job-spec
id: develop-requirements
---
# Agree on what a change should do

## Job

Reach an agreement that lets the people affected and the people building the change predict the same results for the cases that matter.

## Performer

A [contributor](../dotspec.system.spec.md#contributor) working with [product stakeholders](../dotspec.system.spec.md#product-stakeholder) and [implementers](../dotspec.system.spec.md#implementer).

## Situation

A hotel asks us to prevent double bookings. Everyone agrees that two guests cannot have the same room. We haven’t discussed what to tell the second guest or what happens to the first guest’s confirmation.

## Supports

[Catch misunderstandings before building](../dotspec.system.spec.md#catch-misunderstandings-before-building).

## Steps

### Find out whose problem we are solving

Ask the clerk to walk through the last time two guests wanted the same room. What had the hotel already promised? Who had to put things right?

### Draw the boundary

Choose a case we can decide now. One guest has received confirmation before the second request arrives. Two requests arriving at the same instant raise a separate question.

### Describe an acceptable result

State what each guest can expect. Identify something we can observe afterward. The second guest gets a decline and the reservation list still contains the first guest’s booking.

### Evaluate the requirements

Ask the clerk and the implementer independently what the desk should do. Try an alternative that could satisfy the words and still leave a guest stranded. Check other policies for conflicting instructions.

### Settle differences and share the decision

Agree on the response and what must remain true afterward. Leave an unanswered question with the person who can settle it. Make clear whether work can proceed while that question is open.

## Outcomes

### Earlier discovery of missing needs

Reduce the chance that the team first learns about an affected person’s needs after implementation has begun.

#### Applies to

[Find out whose problem we are solving](#find-out-whose-problem-we-are-solving) and [Draw the boundary](#draw-the-boundary).

### Fewer conflicting interpretations

Reduce the chance that two people working from the same agreement predict different results for the same case.

#### Applies to

[Describe an acceptable result](#describe-an-acceptable-result) and [Evaluate the requirements](#evaluate-the-requirements).

### Earlier detection of conflicts

**ID:** OUT-009

Reduce the chance that the team starts work with two commitments it cannot keep together.

#### Applies to

[Evaluate the requirements](#evaluate-the-requirements) and [Settle differences and share the decision](#settle-differences-and-share-the-decision).

### Fewer assumptions mistaken for decisions

Reduce the chance that someone starts work believing the team settled a question it left open.

#### Applies to

[Draw the boundary](#draw-the-boundary) and [Settle differences and share the decision](#settle-differences-and-share-the-decision).

## Evidence

The [booking desk exercise](../../docs/cli-handbook/guides/build-your-first-specification.md) illustrates the job. The steps and outcomes are hypotheses. Ask a contributor about the last request two people interpreted differently. When did they notice, and what helped them reach agreement?
