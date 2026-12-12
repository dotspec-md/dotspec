---
generated_by: dotspec
type: use-case-spec-report
source: "../../../../specs/use-cases/find-requirement.use-case.spec.md#find-the-requirement-governing-a-behavior"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Use cases](<../dotspec.system.spec-report.md#use-cases>)

# Find the requirement governing a behavior

## Goal

Identify the promise a change must preserve and what the implementer can choose.

## Primary actor

[Implementer](<../dotspec.system.spec-report.md#implementer>).

## Trigger

The booking desk team wants to suggest another room when the requested room is taken.

## Preconditions

The implementer has the project’s reports for the intended revision.

## Main success scenario

<!-- dotspec-doc {"type":"scenario-spec-report","documents":"../../../../specs/use-cases/find-requirement.use-case.spec.md#main-success-scenario"} -->

1. The implementer finds the booking behavior in the system’s [requirements directory](<../requirements/navigate-the-generated-specification.requirement.spec-report.md>).
2. The implementer reads the condition and criterion together. A confirmation exists before the new request arrives.
3. The implementer follows the [source link](<../requirements/locate-the-editable-source-of-a-passage.requirement.spec-report.md>) and checks which statements govern the decision.
4. The implementer explains that an offer can accompany the decline, but replacing the original reservation would break the promise.

## Extensions

[A contract governs the response](<#a-contract-governs-the-response>) · [The example gives more detail than the promise](<#the-example-gives-more-detail-than-the-promise>) · [The sources disagree](<#the-sources-disagree>)

### A contract governs the response

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/find-requirement.use-case.spec.md#a-contract-governs-the-response"} -->

#### Handling

At step 3, the report names an external suite. The implementer [locates the executable specification](<locate-executable-specification.use-case.spec-report.md>) and resumes at step 4.

### The example gives more detail than the promise

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/find-requirement.use-case.spec.md#the-example-gives-more-detail-than-the-promise"} -->

#### Handling

At step 3, the example names Room 12. The implementer [distinguishes illustration from authority](<../requirements/distinguish-governing-sources-from-contextual-references.requirement.spec-report.md>) and checks the general wording before applying it to Room 14.

### The sources disagree

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/find-requirement.use-case.spec.md#the-sources-disagree"} -->

#### Handling

At step 3, the implementer flags both passages and asks the contributor to resolve the difference. The choice remains open.

## Success guarantees

The implementer can point to the applicable condition and criterion and explain one acceptable change and one violation.

## Minimal guarantees

The implementer can identify gaps in the available material without treating examples as agreed constraints.

## System boundary

The dotspec reports and the sources they link to. The team makes the decision outside dotspec.

## Goal level

User task (sea level).

## Sequence

Representative. An implementer who knows the source can start there and follow references back to the behavior that depends on it.

## Supports

[Less time finding the governing source](<../jobs/work-out-which-behavior-to-implement.job.spec-report.md#less-time-finding-the-governing-source>) and [Fewer accidental constraints](<../jobs/work-out-which-behavior-to-implement.job.spec-report.md#fewer-accidental-constraints>).

## Authority

The [governing source](<../requirements/identify-the-governing-source-of-a-decision.requirement.spec-report.md>) supplies the decision. A successful check alone cannot establish its meaning.

## Related specifications

**Feature**

- [Specification catalog](<../features/specification-catalog.feature.spec-report.md>)

---

[View source](<../../../../specs/use-cases/find-requirement.use-case.spec.md#find-the-requirement-governing-a-behavior>)
