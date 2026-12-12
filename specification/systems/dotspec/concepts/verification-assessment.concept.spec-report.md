---
generated_by: dotspec
type: concept-spec-report
source: "../../../../specs/concepts/verification-assessment.concept.spec.md#verification-assessment"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Concepts](<../dotspec.system.spec-report.md#concepts>)

# Verification assessment

## Purpose

Help a reviewer tell what was checked for the exact change under consideration.

## State

A subject has zero or more procedures. Each observation names the subject, procedure, product revision, conditions, outcome and a link to the evidence. It can also name the specification revision. A selection identifies the assessment of interest. Observations with the same subject, procedure and context can disagree.

## Actions

[Associate a procedure](<#associate-a-procedure>) · [Record an observation](<#record-an-observation>) · [Select an assessment](<#select-an-assessment>)

### Associate a procedure

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/verification-assessment.concept.spec.md#associate-a-procedure"} -->

Name a check of the promise or of one native declaration. A native suite can also supply observations from its own execution.

### Record an observation

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/verification-assessment.concept.spec.md#record-an-observation"} -->

An evidence producer supplies a pass, failure or inconclusive result with the conditions of that run. An additional observation can coexist with an earlier one.

### Select an assessment

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/verification-assessment.concept.spec.md#select-an-assessment"} -->

Choose a product revision and conditions, optionally narrowing by specification revision. Compare observations for each procedure independently. A different selection changes which results apply while the recorded runs keep their original meaning.

## Operational principles

The old service passed both booking checks. Select the replacement and record only the decline. A reviewer can now see a matching pass for the reply and a gap for preservation of the booking. Record a failure for preservation. The gap is filled, but the reviewer now has evidence that a guest can lose a room. A later pass leaves the failure available for investigation.

## Related specifications

[Review applicability](<../use-cases/assess-results.use-case.spec-report.md>) using [matching](<../requirements/distinguish-applicable-verification-results.requirement.spec-report.md>), [missing results](<../requirements/identify-missing-results-for-the-selected-assessment.requirement.spec-report.md>) and [conflicting observations](<../requirements/preserve-conflicting-verification-results.requirement.spec-report.md>).

---

[View source](<../../../../specs/concepts/verification-assessment.concept.spec.md#verification-assessment>)
