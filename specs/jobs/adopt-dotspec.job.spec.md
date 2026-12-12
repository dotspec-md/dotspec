---
type: job-spec
id: adopt-dotspec
---

# Introduce specification management into an existing project

## Job

Make an existing decision easier for the next contributor to find and check while preserving the team’s current sources of authority and development workflow.

## Performer

A [contributor](../dotspec.system.spec.md#contributor) introducing dotspec, directly or with a coding agent.

## Situation

The team already maintains a booking policy, automated acceptance cases and instructions for contributors. Rewriting those artifacts before publishing the first specification would delay adoption and could create competing definitions.

## Supports

[Make the agreed behavior easy to find](../dotspec.system.spec.md#make-the-agreed-behavior-easy-to-find).

## Steps

### Choose the first decision

Find an obligation that matters to the team, the source a reviewer would change and the procedure that tests it. Resolve uncertainty about ownership with the team.

### Publish a useful starting point

Describe the system and link to its existing decisions and procedures. Leave unrelated material in place.

### Check the handoff

Ask a new contributor to explain what governs the behavior and how to verify it without the original setup conversation.

## Outcomes

### Less disruption during adoption

Reduce the work needed before the first decision is discoverable, including duplicated definitions, changed build tooling and extra configuration.

#### Applies to

[Choose the first decision](#choose-the-first-decision) and [Publish a useful starting point](#publish-a-useful-starting-point).

### Fewer missed decisions

Reduce the chance that a contributor misses an existing obligation because the new specification covers only part of the product.

#### Applies to

[Check the handoff](#check-the-handoff).

## Evidence

In an existing repository, an adopting agent disabled instruction management even though the team wanted guidance alongside its current instructions. The [adoption exercise](../../docs/maintainers/reader-exercise.md#evaluate-adoption) tests whether a later contributor can locate an existing decision.
