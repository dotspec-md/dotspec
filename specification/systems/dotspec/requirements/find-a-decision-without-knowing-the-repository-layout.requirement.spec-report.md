---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/quality/usability/find-decision.requirement.spec.md#find-a-decision-without-knowing-the-repository-layout"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Find a decision without knowing the repository layout

## Statement

The reader must be able to follow named links from a system report to a relevant requirement, identify when it applies and reach its editable source without a repository search, diagram or pointer device.

## Applies to

**Targets:** [Report publisher](<../components/report-publisher/report-publisher.component.spec-report.md>).

### Conditions

A reader has the current system report in a Markdown viewer with heading and link navigation. The reader can open repository files and has no prior knowledge of the source layout.

## Criterion

For Booking desk, follow the requirement title, find the prior confirmation condition and identify both outcomes. Open **View source** at the original heading. For dotspec, start with Verification results, find the rule for a missing observation and reach a named verification procedure. Each route must work from the textual headings and links alone.

## Rationale

A clerk reviewing the wording and an implementer looking for the file to edit can start from the same page.

## Evidence

The automated route check verifies the link destinations and visible text. The [reader exercise](<../../../../docs/maintainers/reader-exercise.md#review-a-booking-promise>) tests whether an unfamiliar reader can discover and interpret them using their usual tools. Passing the route check alone leaves that question open.

## Supports

[Less time finding the governing source](<../jobs/work-out-which-behavior-to-implement.job.spec-report.md#less-time-finding-the-governing-source>).

## Verification

- [Follow the published decision and evidence links](<../../../../scripts/check-specification/reader.py#L21>)
- [Review a booking promise from the report](<../../../../docs/maintainers/reader-exercise.md#review-a-booking-promise>)

## Related specifications

**Feature**

- [Specification reports](<../features/specification-reports.feature.spec-report.md>)

**Quality attribute**

- [Accessibility](<../quality/usability/accessibility/accessibility.quality-attribute.spec-report.md>)
- [Usability](<../quality/usability/usability.quality-attribute.spec-report.md>)

---

[View source](<../../../../specs/quality/usability/find-decision.requirement.spec.md#find-a-decision-without-knowing-the-repository-layout>)
