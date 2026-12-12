---
generated_by: dotspec
type: use-case-spec-report
source: "../../../../specs/use-cases/assess-results.use-case.spec.md#determine-whether-verification-results-apply-to-a-revision"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Use cases](<../dotspec.system.spec-report.md#use-cases>)

# Determine whether verification results apply to a revision

## Goal

Establish which observations apply to a particular promise under the conditions being reviewed.

## Primary actor

[Reviewer](<../dotspec.system.spec-report.md#reviewer>).

## Trigger

The replacement booking service is ready for assessment. A successful run on the old service is still on file.

## Preconditions

The reviewer knows the claim, the revision and the conditions of interest.

## Main success scenario

<!-- dotspec-doc {"type":"scenario-spec-report","documents":"../../../../specs/use-cases/assess-results.use-case.spec.md#main-success-scenario"} -->

1. The reviewer opens the requirement and checks that the [procedure](<../requirements/associate-verification-procedures-with-a-promise.requirement.spec-report.md>) inspects the original reservation after the decline.
2. The reviewer compares the selected revision and conditions with the assessment being requested.
3. The report separates [matching observations](<../requirements/distinguish-applicable-verification-results.requirement.spec-report.md>) from runs on the previous service.
4. The reviewer follows the observation links, reads the actual results and states what they establish about the original reservation.

## Extensions

[No selection or a different selection](<#no-selection-or-a-different-selection>) · [A procedure lacks a match](<#a-procedure-lacks-a-match>) · [Runs disagree](<#runs-disagree>) · [An applicable run is inconclusive](<#an-applicable-run-is-inconclusive>)

### No selection or a different selection

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/assess-results.use-case.spec.md#no-selection-or-a-different-selection"} -->

#### Handling

At step 2, the reviewer asks the evidence producer for the intended selection and a refreshed report before drawing a conclusion.

### A procedure lacks a match

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/assess-results.use-case.spec.md#a-procedure-lacks-a-match"} -->

#### Handling

At step 3, the report [identifies the gap](<../requirements/identify-missing-results-for-the-selected-assessment.requirement.spec-report.md>) for that procedure. The reviewer requests a run on the replacement service.

### Runs disagree

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/assess-results.use-case.spec.md#runs-disagree"} -->

#### Handling

At step 3, the report [retains both results](<../requirements/preserve-conflicting-verification-results.requirement.spec-report.md>). The reviewer opens both observations and asks what explains the difference.

### An applicable run is inconclusive

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/assess-results.use-case.spec.md#an-applicable-run-is-inconclusive"} -->

#### Handling

At step 4, the reviewer cites the inconclusive observation and requests a check that can settle the claim.

## Success guarantees

The reviewer can cite the applicable observations for each procedure or identify a gap in the evidence.

## Minimal guarantees

The reviewer can distinguish a missing result from a failed check and can inspect competing observations.

## System boundary

The Verification section of the generated specification and the observation links it provides.

## Goal level

User task (sea level).

## Sequence

Representative. A reviewer can begin with a surprising observation, then work back to the procedure and the selection before deciding what the result covers.

## Supports

[Less time establishing what was checked](<../jobs/judge-whether-a-change-meets-its-requirements.job.spec-report.md#less-time-establishing-what-was-checked>) and [Fewer unsupported conclusions](<../jobs/judge-whether-a-change-meets-its-requirements.job.spec-report.md#fewer-unsupported-conclusions>).

## Authority

The [verification assessment](<../concepts/verification-assessment.concept.spec-report.md>) describes selection and comparison. [Recording results](<../../../../docs/reference/generated-specification.md#record-verification-results>) explains the input supplied by the evidence producer.

## Related specifications

**Feature**

- [Verification results](<../features/verification-results.feature.spec-report.md>)

---

[View source](<../../../../specs/use-cases/assess-results.use-case.spec.md#determine-whether-verification-results-apply-to-a-revision>)
