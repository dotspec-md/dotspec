---
type: use-case-spec
id: assess-results
---

# Determine whether verification results apply to a revision

## Goal

Establish which observations apply to a particular promise under the conditions being reviewed.

## System boundary

The Verification section of the generated specification and the observation links it provides.

## Primary actor

[Reviewer](../dotspec.system.spec.md#reviewer).

## Goal level

User task (sea level).

## Trigger

The replacement booking service is ready for assessment. A successful run on the old service is still on file.

## Preconditions

The reviewer knows the claim, the revision and the conditions of interest.

## Minimal guarantees

The reviewer can distinguish a missing result from a failed check and can inspect competing observations.

## Success guarantees

The reviewer can cite the applicable observations for each procedure or identify a gap in the evidence.

## Main success scenario

1. The reviewer opens the requirement and checks that the [procedure](../requirements/associate-procedures.requirement.spec.md) inspects the original reservation after the decline.
2. The reviewer compares the selected revision and conditions with the assessment being requested.
3. The report separates [matching observations](../requirements/match-observations.requirement.spec.md) from runs on the previous service.
4. The reviewer follows the observation links, reads the actual results and states what they establish about the original reservation.

## Extensions

### No selection or a different selection

#### Handling

At step 2, the reviewer asks the evidence producer for the intended selection and a refreshed report before drawing a conclusion.

### A procedure lacks a match

#### Handling

At step 3, the report [identifies the gap](../requirements/missing-results.requirement.spec.md) for that procedure. The reviewer requests a run on the replacement service.

### Runs disagree

#### Handling

At step 3, the report [retains both results](../requirements/competing-results.requirement.spec.md). The reviewer opens both observations and asks what explains the difference.

### An applicable run is inconclusive

#### Handling

At step 4, the reviewer cites the inconclusive observation and requests a check that can settle the claim.

## Sequence

Representative. A reviewer can begin with a surprising observation, then work back to the procedure and the selection before deciding what the result covers.

## Supports

[Less time establishing what was checked](../jobs/assess-delivery.job.spec.md#less-time-establishing-what-was-checked) and [Fewer unsupported conclusions](../jobs/assess-delivery.job.spec.md#fewer-unsupported-conclusions).

## Authority

The [verification assessment](../concepts/verification-assessment.concept.spec.md) describes selection and comparison. [Recording results](../../docs/reference/generated-specification.md#record-verification-results) explains the input supplied by the evidence producer.
