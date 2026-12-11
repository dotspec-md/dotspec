---
type: requirement-spec
quality_attributes: [usability, accessibility]
verification:
  - name: Follow the published decision and evidence links
    source: ../../../scripts/check-specification/reader.py#review
  - name: Review a booking promise from the report
    source: ../../../docs/maintainers/reader-exercise.md#review-a-booking-promise
---
# Find a decision without knowing the repository layout

## Applies to

**Targets:** [Report publisher](../../../internal/specdoc/specs/report-publisher.component.spec.md).

### Conditions

A reader has the current system report in a Markdown viewer with heading and link navigation. The reader can open repository files and has no prior knowledge of the source layout.

## Statement

The reader must be able to follow named links from a system report to a relevant requirement, identify when it applies and reach its editable source without a repository search, diagram or pointer device.

## Criterion

For Booking desk, follow the requirement title, find the prior confirmation condition and identify both outcomes. Open **View source** at the original heading. For dotspec, start with Verification results, find the rule for a missing observation and reach a named verification procedure. Each route must work from the textual headings and links alone.

## Rationale

A clerk reviewing the wording and an implementer looking for the file to edit can start from the same page.

## Evidence

The automated route check verifies the link destinations and visible text. The [reader exercise](../../../docs/maintainers/reader-exercise.md#review-a-booking-promise) tests whether an unfamiliar reader can discover and interpret them using their usual tools. Passing the route check alone leaves that question open.

## Supports

[Less time finding the governing source](../../jobs/interpret-requirements.job.spec.md#less-time-finding-the-governing-source).
