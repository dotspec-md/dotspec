---
type: use-case-spec
id: trace-change
---

# Identify commitments affected by a change

## Goal

Find the decisions and checks to revisit before changing a shared rule.

## System boundary

The dotspec source inventory and reports for the selected project.

## Primary actor

[Implementer](../dotspec.system.spec.md#implementer).

## Goal level

User task (sea level).

## Trigger

The team proposes changing when a reservation counts as confirmed.

## Preconditions

The implementer knows the file that contains the rule.

## Minimal guarantees

The implementer can report the boundary of the search and any unresolved references.

## Success guarantees

The implementer identifies the promises to keep, the ones to reconsider and the checks that depend on them.

## Main success scenario

1. The implementer requests [incoming references](../requirements/incoming-references.requirement.spec.md) for the file that defines confirmation.
2. Dotspec returns the referring passages in the project. The implementer opens each relevant declaration.
3. The implementer follows [declared relationships](../requirements/follow-relationships.requirement.spec.md) from the booking rule to the decline behavior and the procedure that inspects the reservation list.
4. The implementer tells the reviewer which commitments depend on confirmation and which callers still need investigation.

## Extensions

### Another decision depends indirectly on this one

#### Handling

At step 3, the implementer repeats step 1 for the newly discovered file. Each lookup exposes direct references within its own scope.

### No incoming links

#### Handling

At step 2, the implementer checks the search scope and asks maintainers about other consumers. An empty inventory cannot establish that the change is safe.

### Incomplete inventory

#### Handling

At step 2, the implementer records the unexamined scope and retries after access is restored or qualifies the review.

## Sequence

Representative. A maintainer can start with a caller and follow the link to the rule, or start with the rule and inspect its incoming references.

## Supports

[Fewer overlooked dependencies](../jobs/manage-requirements.job.spec.md#fewer-overlooked-dependencies) and [Less time finding affected decisions](../jobs/manage-requirements.job.spec.md#less-time-finding-affected-decisions).

## Authority

The [source inventory](discover-specification-sources.use-case.spec.md) and report links expose explicit references. The implementer assesses the consequences.
