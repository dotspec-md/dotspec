---
generated_by: dotspec
type: use-case-spec-report
source: "../../../../specs/use-cases/trace-change.use-case.spec.md#identify-commitments-affected-by-a-change"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Use cases](<../dotspec.system.spec-report.md#use-cases>)

# Identify commitments affected by a change

## Goal

Find the decisions and checks to revisit before changing a shared rule.

## Primary actor

[Implementer](<../dotspec.system.spec-report.md#implementer>).

## Trigger

The team proposes changing when a reservation counts as confirmed.

## Preconditions

The implementer knows the file that contains the rule.

## Main success scenario

<!-- dotspec-doc {"type":"scenario-spec-report","documents":"../../../../specs/use-cases/trace-change.use-case.spec.md#main-success-scenario"} -->

1. The implementer requests [incoming references](<../requirements/find-direct-references-to-a-source.requirement.spec-report.md>) for the file that defines confirmation.
2. Dotspec returns the referring passages in the project. The implementer opens each relevant declaration.
3. The implementer follows [declared relationships](<../requirements/follow-declared-relationships-in-both-directions.requirement.spec-report.md>) from the booking rule to the decline behavior and the procedure that inspects the reservation list.
4. The implementer tells the reviewer which commitments depend on confirmation and which callers still need investigation.

## Extensions

[Another decision depends indirectly on this one](<#another-decision-depends-indirectly-on-this-one>) · [No incoming links](<#no-incoming-links>) · [Incomplete inventory](<#incomplete-inventory>)

### Another decision depends indirectly on this one

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/trace-change.use-case.spec.md#another-decision-depends-indirectly-on-this-one"} -->

#### Handling

At step 3, the implementer repeats step 1 for the newly discovered file. Each lookup exposes direct references within its own scope.

### No incoming links

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/trace-change.use-case.spec.md#no-incoming-links"} -->

#### Handling

At step 2, the implementer checks the search scope and asks maintainers about other consumers. An empty inventory cannot establish that the change is safe.

### Incomplete inventory

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/trace-change.use-case.spec.md#incomplete-inventory"} -->

#### Handling

At step 2, the implementer records the unexamined scope and retries after access is restored or qualifies the review.

## Success guarantees

The implementer identifies the promises to keep, the ones to reconsider and the checks that depend on them.

## Minimal guarantees

The implementer can report the boundary of the search and any unresolved references.

## System boundary

The dotspec source inventory and reports for the selected project.

## Goal level

User task (sea level).

## Sequence

Representative. A maintainer can start with a caller and follow the link to the rule, or start with the rule and inspect its incoming references.

## Supports

[Fewer overlooked dependencies](<../jobs/manage-requirements.job.spec-report.md#fewer-overlooked-dependencies>) and [Less time finding affected decisions](<../jobs/manage-requirements.job.spec-report.md#less-time-finding-affected-decisions>).

## Authority

The [source inventory](<discover-specification-sources.use-case.spec-report.md>) and report links expose explicit references. The implementer assesses the consequences.

## Related specifications

**Feature**

- [Requirements traceability](<../features/requirements-traceability.feature.spec-report.md>)

---

[View source](<../../../../specs/use-cases/trace-change.use-case.spec.md#identify-commitments-affected-by-a-change>)
