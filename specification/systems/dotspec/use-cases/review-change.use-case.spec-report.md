---
generated_by: dotspec
type: use-case-spec-report
source: "../../../../specs/use-cases/review-change.use-case.spec.md#review-a-change-against-its-requirements"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Use cases](<../dotspec.system.spec-report.md#use-cases>)

# Review a change against its requirements

## Goal

Decide whether a proposed implementation preserves the agreed behavior and explain what remains uncertain.

## Primary actor

[Reviewer](<../dotspec.system.spec-report.md#reviewer>).

## Trigger

The booking team submits a replacement service for review.

## Preconditions

The reviewer knows the proposed revision and has its specification and proposed change.

## Main success scenario

<!-- dotspec-doc {"type":"scenario-spec-report","documents":"../../../../specs/use-cases/review-change.use-case.spec.md#main-success-scenario"} -->

1. The reviewer identifies the intended change and [traces the affected commitments](<trace-change.use-case.spec-report.md>).
2. The reviewer [opens the governing requirement](<find-requirement.use-case.spec-report.md>) and identifies both the decline and the unchanged reservation as obligations.
3. The reviewer reads the [procedure](<../requirements/associate-verification-procedures-with-a-promise.requirement.spec-report.md>) to see which obligations it actually exercises.
4. The reviewer [determines which observations apply](<assess-results.use-case.spec-report.md>) to this revision and these conditions.
5. The reviewer compares each claim with the observations and explains the recommendation to the team.

## Extensions

[Only the decline was observed](<#only-the-decline-was-observed>) · [An obligation failed](<#an-obligation-failed>) · [The promise is disputed](<#the-promise-is-disputed>)

### Only the decline was observed

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/review-change.use-case.spec.md#only-the-decline-was-observed"} -->

#### Handling

At step 3, the procedure stops at the message sent to the second guest. The reviewer requests an inspection of the first reservation and continues at step 4 for the narrower claim.

### An obligation failed

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/review-change.use-case.spec.md#an-obligation-failed"} -->

#### Handling

At step 4, the report links to a run that replaced the original booking. The reviewer cites the run and requests a correction.

### The promise is disputed

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/review-change.use-case.spec.md#the-promise-is-disputed"} -->

#### Handling

At step 2, the team disagrees about which booking should survive. The reviewer asks the clerk to [review the proposed behavior](<review-behavior.use-case.spec-report.md>) before judging delivery.

## Success guarantees

The reviewer can justify accepting the behavior, requesting a correction or asking for additional evidence.

## Minimal guarantees

The reviewer can report what remains unknown even if no result applies.

## System boundary

The team’s review of a proposed change, using dotspec reports, version history and externally produced observations.

## Goal level

Summary (kite).

## Sequence

Representative. A reported failure may prompt the review. Trace it back to the relevant revision, promise and affected people before using it to support a recommendation.

## Supports

[Fewer unsupported conclusions](<../jobs/judge-whether-a-change-meets-its-requirements.job.spec-report.md#fewer-unsupported-conclusions>) and [Fewer missed obligations](<../jobs/work-out-which-behavior-to-implement.job.spec-report.md#fewer-missed-obligations>).

## Authority

The reviewer makes the recommendation. A passing bounded model check supports the model within its checked bounds. Applying that result to a running service needs evidence connecting the service to the model.

## Related specifications

**Feature**

- [Requirements traceability](<../features/requirements-traceability.feature.spec-report.md>)
- [Verification results](<../features/verification-results.feature.spec-report.md>)

---

[View source](<../../../../specs/use-cases/review-change.use-case.spec.md#review-a-change-against-its-requirements>)
