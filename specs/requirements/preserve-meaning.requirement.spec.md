---
type: requirement-spec
quality_attributes: [source-fidelity]
verification:
  - name: Check the published booking rule against its condition
    source: ../../internal/cli/booking_review_test.go#TestBookingReview
  - name: Check rendered source attribution and routes
    source: ../../internal/specdoc/files_test.go#TestCheckRenderedSourceAndRoutes
  - name: Follow a promise from feature and system indexes
    source: ../../scripts/check-example/check.py
---

# Preserve the meaning of a published requirement

## Applies to

**Targets:** [Report publisher](../../internal/specdoc/specs/report-publisher.component.spec.md).

### Conditions

A requirement reached through a directory, relationship or citation in a generated specification.

## Statement

Present the authored statement, applicability, conditions and acceptance criteria together in full at the canonical destination. Preserve the author’s qualifications, citations, evidence and diagrams with the relevant passage.

## Criterion

Read the booking promise from the report alone. Recover that the first confirmation precedes the second request, the second guest receives a decline and exactly the original booking remains. Neither a shortened preview nor a related page can replace this account. Follow supporting references where the author used them.

A project check must detect an altered condition even if the title and statement remain unchanged. Inspection locates unrecognized sections and misplaced collection prose in their sources.

## Rationale

Omitting the starting condition could make an example about consecutive bookings appear to settle simultaneous requests.

## Supports

[Fewer missed obligations](../jobs/interpret-requirements.job.spec.md#fewer-missed-obligations) and [Fewer accidental constraints](../jobs/interpret-requirements.job.spec.md#fewer-accidental-constraints).
