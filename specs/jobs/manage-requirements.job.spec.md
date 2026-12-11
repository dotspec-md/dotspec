---
type: job-spec
id: manage-requirements
---
# Change a product without losing existing commitments

## Job

Identify what a proposal affects and agree with the people who rely on the product about which promises to revise and which to keep.

## Performer

A [contributor](../dotspec.system.spec.md#contributor) responsible for keeping the product’s commitments current.

## Situation

The hotel wants the desk to offer to check another room when it declines a request. Someone suggests reusing the process for moving a guest to a different room. That process can release a reservation. Whose room would it release here?

## Supports

[Preserve commitments through change](../dotspec.system.spec.md#preserve-commitments-through-change).

## Steps

### Establish what holds today

Find the current policy for declining a request, who depends on it and the reason for protecting the confirmed reservation. Check that the policy applies to the version we are changing.

### Follow the consequences

Identify the other situations that rely on that policy. Compare a second guest asking for a room with the original guest asking to move. Find out who can authorize a release in each case.

### Decide what changes

Review the proposal with the clerk. Offering to look for another room changes the response to the second guest. The first guest keeps the original reservation. If we replace the booking software, both commitments still apply.

### Bring the affected work into agreement

Revise the decision where it is made. Check the other instructions and examples that rely on it. Make the revised agreement and any unresolved effects available to implementers and reviewers.

## Outcomes

### Less time finding affected decisions

Reduce the time it takes to locate the current commitments that a proposed change could affect.

#### Applies to

[Establish what holds today](#establish-what-holds-today) and [Follow the consequences](#follow-the-consequences).

### Fewer overlooked dependencies

Reduce the chance that a change breaks a promise in another situation that relies on the same decision.

#### Applies to

[Follow the consequences](#follow-the-consequences) and [Decide what changes](#decide-what-changes).

### Less work based on superseded decisions

Reduce the chance that someone implements or reviews the change using an agreement the team has replaced.

#### Applies to

[Bring the affected work into agreement](#bring-the-affected-work-into-agreement).

## Evidence

The [proposed offer](../../docs/cli-handbook/guides/build-your-first-specification.md#change-the-requirement) is a worked example. The risk of releasing a reservation is hypothetical. Ask a maintainer about the last change that surprised another team. Which earlier decision mattered, and how did they find it?
