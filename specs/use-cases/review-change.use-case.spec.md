---
type: use-case-spec
id: review-change
---

# Review a change against its requirements

## Goal

Decide whether a proposed implementation preserves the agreed behavior and explain what remains uncertain.

## System boundary

The team’s review of a proposed change, using dotspec reports, version history and externally produced observations.

## Primary actor

[Reviewer](../dotspec.system.spec.md#reviewer).

## Goal level

Summary (kite).

## Trigger

The booking team submits a replacement service for review.

## Preconditions

The reviewer knows the proposed revision and has its specification and proposed change.

## Minimal guarantees

The reviewer can report what remains unknown even if no result applies.

## Success guarantees

The reviewer can justify accepting the behavior, requesting a correction or asking for additional evidence.

## Main success scenario

1. The reviewer identifies the intended change and [traces the affected commitments](trace-change.use-case.spec.md).
2. The reviewer [opens the governing requirement](find-requirement.use-case.spec.md) and identifies both the decline and the unchanged reservation as obligations.
3. The reviewer reads the [procedure](../requirements/associate-procedures.requirement.spec.md) to see which obligations it actually exercises.
4. The reviewer [determines which observations apply](assess-results.use-case.spec.md) to this revision and these conditions.
5. The reviewer compares each claim with the observations and explains the recommendation to the team.

## Extensions

### Only the decline was observed

#### Handling

At step 3, the procedure stops at the message sent to the second guest. The reviewer requests an inspection of the first reservation and continues at step 4 for the narrower claim.

### An obligation failed

#### Handling

At step 4, the report links to a run that replaced the original booking. The reviewer cites the run and requests a correction.

### The promise is disputed

#### Handling

At step 2, the team disagrees about which booking should survive. The reviewer asks the clerk to [review the proposed behavior](review-behavior.use-case.spec.md) before judging delivery.

## Sequence

Representative. A reported failure may prompt the review. Trace it back to the relevant revision, promise and affected people before using it to support a recommendation.

## Supports

[Fewer unsupported conclusions](../jobs/assess-delivery.job.spec.md#fewer-unsupported-conclusions) and [Fewer missed obligations](../jobs/interpret-requirements.job.spec.md#fewer-missed-obligations).

## Authority

The reviewer makes the recommendation. A passing bounded model check supports the model within its checked bounds. Applying that result to a running service needs evidence connecting the service to the model.
