---
type: use-case-spec
id: prepare-specifications
---

# Prepare a change for review

## Goal

Give reviewers a readable account of proposed behavior and its related sources.

## System boundary

The contributor's specification preparation process, including editing tools and
the dotspec CLI. Code review and acceptance decisions follow this process.

## Primary actor

A [contributor](../dotspec.system.spec.md#contributor) proposing a product change.

## Goal level

Summary (kite).

## Supports

[Fewer conflicting interpretations](../jobs/develop-requirements.job.spec.md#fewer-conflicting-interpretations). Reviewers can compare their expectations against the same proposed behavior and raise questions before work begins.

## Trigger

The team has proposed a change to the booking response and wants the clerk to review it.

## Preconditions

A contributor has recorded the proposal in a project with reporting enabled.

## Minimal guarantees

Outstanding questions and gaps in inspection remain visible. The proposal still needs a review.

## Success guarantees

The contributor has assembled the proposed behavioral account, related sources,
and known unresolved questions for review. Preparation does not establish approval.

## Main success scenario

1. The contributor opens the proposed decision and its example, checking that they reflect the behavior the team intends.
2. The contributor links its governing rules and evidence, then
   [discovers specification sources](discover-specification-sources.use-case.spec.md).
3. The contributor [checks specifications](check-specifications.use-case.spec.md),
   [resolves findings](resolve-findings.use-case.spec.md) and identifies questions for reviewers.
4. The contributor [builds the generated specification](build-generated-specification.use-case.spec.md)
   so that reviewers can read the proposed behavior in context.
5. The contributor confirms that the [publication is current](../requirements/report-freshness.requirement.spec.md) and shares the report and remaining questions with the clerk.

## Extensions

### Behavior remains undecided

#### Handling

During steps 1–3, the team lacks an agreed response to an identified condition.
Record the condition and explicitly unresolved handling. Continue preparation for
review. The team must settle it before relying on that response.

### Inspection cannot finish

#### Handling

At step 3, the check follows its
[operational-failure branch](check-specifications.use-case.spec.md#unreadable-input-or-failed-discovery).
Repair the inspection scope or access and repeat step 3. If this cannot be done,
end with the gap visible.

## Sequence

Representative. Drafting, discovery, checking, and building can repeat in any useful order.

## Authority

The linked operations define what dotspec checks and publishes. The team chooses who [reviews the proposed behavior](review-behavior.use-case.spec.md) and who can approve it.
