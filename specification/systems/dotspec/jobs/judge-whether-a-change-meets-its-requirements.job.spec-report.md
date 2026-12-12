---
generated_by: dotspec
type: job-spec-report
source: "../../../../specs/jobs/assess-delivery.job.spec.md#judge-whether-a-change-meets-its-requirements"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Jobs](<../dotspec.system.spec-report.md#jobs>)

# Judge whether a change meets its requirements

## Job

Give a recommendation that explains which claims the evidence supports and what still needs checking before we accept the change.

## Performer

A [reviewer](<../dotspec.system.spec-report.md#reviewer>) assessing a change on behalf of the people who rely on the product.

## Situation

The team says the replacement booking service passed its tests. One result shows the second guest receiving a decline. I need to know whether the first reservation survived and whether anyone checked the new offer to look for another room.

## Supports

[Know what the evidence establishes](<../goals.md#know-what-the-evidence-establishes>).

## Steps

### Identify the claim

<!-- dotspec-doc {"type":"job-step-spec-report","documents":"../../../../specs/jobs/assess-delivery.job.spec.md#identify-the-claim"} -->

Establish which version of the agreement applies to the proposed release. List the results that matter to each guest and the conditions under which each is promised.

### Examine what was checked

<!-- dotspec-doc {"type":"job-step-spec-report","documents":"../../../../specs/jobs/assess-delivery.job.spec.md#examine-what-was-checked"} -->

Compare the promised results with the procedure. A check that stops at the decline message cannot tell me whether the reservation is intact. Find out whether the procedure was run and what someone observed.

**Applies here**

- [Less time establishing what was checked](<#less-time-establishing-what-was-checked>)

### Check whether the result applies

<!-- dotspec-doc {"type":"job-step-spec-report","documents":"../../../../specs/jobs/assess-delivery.job.spec.md#check-whether-the-result-applies"} -->

Match the observation to the product and requirements under review. A successful run on the old service leaves the replacement untested. A run with two requests arriving in sequence tells me little about simultaneous requests.

**Applies here**

- [Fewer unsupported conclusions](<#fewer-unsupported-conclusions>)
- [Less time establishing what was checked](<#less-time-establishing-what-was-checked>)

### Recommend what to do next

<!-- dotspec-doc {"type":"job-step-spec-report","documents":"../../../../specs/jobs/assess-delivery.job.spec.md#recommend-what-to-do-next"} -->

Explain which claims are supported, which failed and which are still open. Ask for the missing check. If the desk behaves exactly as agreed but the clerk still cannot help the guest, take that concern back to the people who agreed on the behavior.

**Applies here**

- [Fewer unsupported conclusions](<#fewer-unsupported-conclusions>)

## Outcomes

### Less time establishing what was checked

<!-- dotspec-doc {"type":"desired-outcome-spec-report","documents":"../../../../specs/jobs/assess-delivery.job.spec.md#less-time-establishing-what-was-checked"} -->

Reduce the time it takes to connect a claim to the procedure, observed result and versions assessed, or establish that a result is missing.

**Supported by**

- [Associate verification procedures with a promise](<../requirements/associate-verification-procedures-with-a-promise.requirement.spec-report.md>)
- [Determine whether verification results apply to a revision](<../use-cases/assess-results.use-case.spec-report.md>)
- [Distinguish applicable verification results](<../requirements/distinguish-applicable-verification-results.requirement.spec-report.md>)
- [Identify missing results for the selected assessment](<../requirements/identify-missing-results-for-the-selected-assessment.requirement.spec-report.md>)
- [Verification results](<../features/verification-results.feature.spec-report.md>)

#### Applies to

[Examine what was checked](<#examine-what-was-checked>) and [Check whether the result applies](<#check-whether-the-result-applies>).

### Fewer unsupported conclusions

<!-- dotspec-doc {"type":"desired-outcome-spec-report","documents":"../../../../specs/jobs/assess-delivery.job.spec.md#fewer-unsupported-conclusions"} -->

Reduce the chance that I recommend accepting a change on the strength of a result that covers a different version, condition or behavior.

**Supported by**

- [Determine whether verification results apply to a revision](<../use-cases/assess-results.use-case.spec-report.md>)
- [Distinguish applicable verification results](<../requirements/distinguish-applicable-verification-results.requirement.spec-report.md>)
- [Identify missing results for the selected assessment](<../requirements/identify-missing-results-for-the-selected-assessment.requirement.spec-report.md>)
- [Preserve conflicting verification results](<../requirements/preserve-conflicting-verification-results.requirement.spec-report.md>)
- [Review a change against its requirements](<../use-cases/review-change.use-case.spec-report.md>)
- [Verification results](<../features/verification-results.feature.spec-report.md>)

#### Applies to

[Check whether the result applies](<#check-whether-the-result-applies>) and [Recommend what to do next](<#recommend-what-to-do-next>).

## Evidence

The [review exercise](<../../../../docs/cli-handbook/guides/review-a-set-of-requirements.md#decide-what-the-evidence-supports>) illustrates the judgment involved. The outcomes are hypotheses. Ask a reviewer to reconstruct a recent decision from the evidence they had at the time. Which question was hardest to answer?

---

[View source](<../../../../specs/jobs/assess-delivery.job.spec.md#judge-whether-a-change-meets-its-requirements>)
