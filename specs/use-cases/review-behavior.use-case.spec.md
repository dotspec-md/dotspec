---
type: use-case-spec
id: review-behavior
---

# Review proposed product behavior

## Goal

Decide whether a proposed response protects the people affected by it.

## System boundary

The dotspec reports and the sources they link to. The team makes the decision outside dotspec.

## Primary actor

[Product stakeholder](../dotspec.system.spec.md#product-stakeholder).

## Goal level

User task (sea level).

## Trigger

A hotel clerk is asked to review a change to what happens when two guests ask for the same room.

## Preconditions

The contributor has shared a specification for the proposed change.

## Minimal guarantees

The clerk can distinguish the proposal from a question the team still needs to settle.

## Success guarantees

The clerk can describe the expected result for both guests and tell the team whether it is acceptable.

## Main success scenario

1. The clerk opens the [system overview](../requirements/generated-specification.requirement.spec.md) and finds the behavior for a room already booked.
2. The report shows [the condition and the acceptance example together](../requirements/preserve-meaning.requirement.spec.md). The first guest already holds a confirmation.
3. The clerk tries a plausible alternative. Could the desk move the first guest and give the room to the second?
4. The clerk checks the required outcome for the original reservation and tells the team what the desk must preserve.

## Extensions

### The proposal protects only the second guest

#### Handling

At step 3, the proposal says to decline the new request but says nothing about the first guest. The clerk [identifies the unresolved decision](identify-open-decision.use-case.spec.md) and asks the contributor to add an example before agreeing.

### Requests arrive together

#### Handling

At step 2, neither guest has a confirmation. The clerk calls out the different starting condition and asks whether it needs a separate decision. The existing example cannot settle it.

## Sequence

Representative. The clerk may begin with the result for either guest and follow the example back to the starting condition.

## Supports

[Earlier discovery of missing needs](../jobs/develop-requirements.job.spec.md#earlier-discovery-of-missing-needs) and [Fewer conflicting interpretations](../jobs/develop-requirements.job.spec.md#fewer-conflicting-interpretations).

## Authority

The [booking desk example](../../docs/cli-handbook/guides/build-your-first-specification.md) supplies the situation. The clerk’s response is part of the team’s review.
