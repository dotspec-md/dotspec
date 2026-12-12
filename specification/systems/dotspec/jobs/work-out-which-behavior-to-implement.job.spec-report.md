---
generated_by: dotspec
type: job-spec-report
source: "../../../../specs/jobs/interpret-requirements.job.spec.md#work-out-which-behavior-to-implement"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Jobs](<../dotspec.system.spec-report.md#jobs>)

# Work out which behavior to implement

## Job

Distinguish the results I have to deliver from the design choices I can make, and resolve uncertainties that could change my approach.

## Performer

An [implementer](<../dotspec.system.spec-report.md#implementer>) taking on a change, sometimes with help from a coding agent.

## Situation

I’m replacing the booking desk’s reservation service. An old demonstration ends when the second guest sees “Room unavailable.” The clerk expects the first reservation to survive. The existing service also suggests the nearest hotel. Which of those details does the replacement have to preserve?

## Supports

[Make the agreed behavior easy to find](<../goals.md#make-the-agreed-behavior-easy-to-find>) and [Preserve commitments through change](<../goals.md#preserve-commitments-through-change>).

## Steps

### Find the decision that applies

<!-- dotspec-doc {"type":"job-step-spec-report","documents":"../../../../specs/jobs/interpret-requirements.job.spec.md#find-the-decision-that-applies"} -->

Start with the guest’s request and locate the agreement for the room, night and order of events in question. Find out whether the proposed change to the response has been accepted.

**Applies here**

- [Less time finding the governing source](<#less-time-finding-the-governing-source>)

### Separate obligations from examples

<!-- dotspec-doc {"type":"job-step-spec-report","documents":"../../../../specs/jobs/interpret-requirements.job.spec.md#separate-obligations-from-examples"} -->

Check which source settles each question. A demonstration may show one way to decline the request. The hotel’s policy determines what happens to the confirmed reservation.

**Applies here**

- [Fewer accidental constraints](<#fewer-accidental-constraints>)
- [Less time finding the governing source](<#less-time-finding-the-governing-source>)

### Try a different implementation

<!-- dotspec-doc {"type":"job-step-spec-report","documents":"../../../../specs/jobs/interpret-requirements.job.spec.md#try-a-different-implementation"} -->

Could I use a different message or store reservations differently? Compare the results each approach would produce for both guests. Take any uncertainty that affects the choice back to the person responsible for the decision.

**Applies here**

- [Fewer accidental constraints](<#fewer-accidental-constraints>)

### Explain what must survive

<!-- dotspec-doc {"type":"job-step-spec-report","documents":"../../../../specs/jobs/interpret-requirements.job.spec.md#explain-what-must-survive"} -->

Give a colleague enough information to check a replacement independently. Say which results must agree with the original, which must change and which details can vary.

**Applies here**

- [Fewer missed obligations](<#fewer-missed-obligations>)

## Outcomes

### Less time finding the governing source

<!-- dotspec-doc {"type":"desired-outcome-spec-report","documents":"../../../../specs/jobs/interpret-requirements.job.spec.md#less-time-finding-the-governing-source"} -->

Reduce the time between encountering a question about expected behavior and finding the decision that answers it.

**Supported by**

- [Direct coding agents to the current specification](<../requirements/direct-coding-agents-to-the-current-specification.requirement.spec-report.md>)
- [Find a decision without knowing the repository layout](<../requirements/find-a-decision-without-knowing-the-repository-layout.requirement.spec-report.md>)
- [Find the requirement governing a behavior](<../use-cases/find-requirement.use-case.spec-report.md>)
- [Identify the governing source of a decision](<../requirements/identify-the-governing-source-of-a-decision.requirement.spec-report.md>)
- [Locate an executable specification](<../use-cases/locate-executable-specification.use-case.spec-report.md>)
- [Locate the editable source of a passage](<../requirements/locate-the-editable-source-of-a-passage.requirement.spec-report.md>)
- [Navigate the generated specification](<../requirements/navigate-the-generated-specification.requirement.spec-report.md>)
- [Orient readers on a specification page](<../requirements/orient-readers-on-a-specification-page.requirement.spec-report.md>)
- [Resolve references to files and definitions](<../requirements/resolve-references-to-files-and-definitions.requirement.spec-report.md>)
- [Specification catalog](<../features/specification-catalog.feature.spec-report.md>)
- [Specification reports](<../features/specification-reports.feature.spec-report.md>)

#### Applies to

[Find the decision that applies](<#find-the-decision-that-applies>) and [Separate obligations from examples](<#separate-obligations-from-examples>).

### Fewer accidental constraints

<!-- dotspec-doc {"type":"desired-outcome-spec-report","documents":"../../../../specs/jobs/interpret-requirements.job.spec.md#fewer-accidental-constraints"} -->

Reduce the chance of carrying an incidental detail of the old implementation into the new one because I mistook it for a requirement.

**Supported by**

- [Distinguish governing sources from contextual references](<../requirements/distinguish-governing-sources-from-contextual-references.requirement.spec-report.md>)
- [Find the requirement governing a behavior](<../use-cases/find-requirement.use-case.spec-report.md>)
- [Identify the governing source of a decision](<../requirements/identify-the-governing-source-of-a-decision.requirement.spec-report.md>)
- [Look up a term in its defining context](<../requirements/look-up-a-term-in-its-defining-context.requirement.spec-report.md>)
- [Preserve the meaning of a published requirement](<../requirements/preserve-the-meaning-of-a-published-requirement.requirement.spec-report.md>)
- [Show each system’s assessment of a domain](<../requirements/show-each-system-s-assessment-of-a-domain.requirement.spec-report.md>)
- [Specification catalog](<../features/specification-catalog.feature.spec-report.md>)

#### Applies to

[Separate obligations from examples](<#separate-obligations-from-examples>) and [Try a different implementation](<#try-a-different-implementation>).

### Fewer missed obligations

<!-- dotspec-doc {"type":"desired-outcome-spec-report","documents":"../../../../specs/jobs/interpret-requirements.job.spec.md#fewer-missed-obligations"} -->

Reduce the chance that someone working from my account omits a required result.

**Supported by**

- [Connect requirements to system qualities](<../requirements/connect-requirements-to-system-qualities.requirement.spec-report.md>)
- [List the subjects that apply to each part](<../requirements/list-the-subjects-that-apply-to-each-part.requirement.spec-report.md>)
- [Model export](<../features/model-export.feature.spec-report.md>)
- [Navigate the generated specification](<../requirements/navigate-the-generated-specification.requirement.spec-report.md>)
- [Preserve source and represented content in specification snapshots](<../requirements/model-source-fidelity.requirement.spec-report.md>)
- [Preserve the meaning of a published requirement](<../requirements/preserve-the-meaning-of-a-published-requirement.requirement.spec-report.md>)
- [Quality models](<../features/quality-models.feature.spec-report.md>)
- [Review a change against its requirements](<../use-cases/review-change.use-case.spec-report.md>)

#### Applies to

[Explain what must survive](<#explain-what-must-survive>).

## Evidence

This replacement scenario is hypothetical. The [guide to specification sources](<../../../../docs/cli-handbook/explanations/specification-sources.md>) illustrates the distinction between a decision and an example. Ask an implementer about the last time a test, a document and the running product disagreed. What settled the question?

---

[View source](<../../../../specs/jobs/interpret-requirements.job.spec.md#work-out-which-behavior-to-implement>)
