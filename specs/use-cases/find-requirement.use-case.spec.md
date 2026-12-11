---
type: use-case-spec
id: find-requirement
---

# Find the requirement governing a behavior

## Goal

Identify the promise a change must preserve and what the implementer can choose.

## System boundary

The dotspec reports and the sources they link to. The team makes the decision outside dotspec.

## Primary actor

[Implementer](../dotspec.system.spec.md#implementer).

## Goal level

User task (sea level).

## Trigger

The booking desk team wants to suggest another room when the requested room is taken.

## Preconditions

The implementer has the project’s reports for the intended revision.

## Minimal guarantees

The implementer can identify gaps in the available material without treating examples as agreed constraints.

## Success guarantees

The implementer can point to the applicable condition and criterion and explain one acceptable change and one violation.

## Main success scenario

1. The implementer finds the booking behavior in the system’s [requirements directory](../requirements/generated-specification.requirement.spec.md).
2. The implementer reads the condition and criterion together. A confirmation exists before the new request arrives.
3. The implementer follows the [source link](../requirements/editable-sources.requirement.spec.md) and checks which statements govern the decision.
4. The implementer explains that an offer can accompany the decline, but replacing the original reservation would break the promise.

## Extensions

### A contract governs the response

#### Handling

At step 3, the report names an external suite. The implementer [locates the executable specification](locate-executable-specification.use-case.spec.md) and resumes at step 4.

### The example gives more detail than the promise

#### Handling

At step 3, the example names Room 12. The implementer [distinguishes illustration from authority](../requirements/reference-roles.requirement.spec.md) and checks the general wording before applying it to Room 14.

### The sources disagree

#### Handling

At step 3, the implementer flags both passages and asks the contributor to resolve the difference. The choice remains open.

## Sequence

Representative. An implementer who knows the source can start there and follow references back to the behavior that depends on it.

## Supports

[Less time finding the governing source](../jobs/interpret-requirements.job.spec.md#less-time-finding-the-governing-source) and [Fewer accidental constraints](../jobs/interpret-requirements.job.spec.md#fewer-accidental-constraints).

## Authority

The [governing source](../requirements/specification-catalog.requirement.spec.md) supplies the decision. A successful check alone cannot establish its meaning.
