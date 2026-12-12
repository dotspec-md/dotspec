---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/preserve-meaning.requirement.spec.md#preserve-the-meaning-of-a-published-requirement"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Preserve the meaning of a published requirement

## Statement

Present the authored statement, applicability, conditions and acceptance criteria together in full at the canonical destination. Preserve the author’s qualifications, citations, evidence and diagrams with the relevant passage.

## Applies to

**Targets:** [Report publisher](<../components/report-publisher/report-publisher.component.spec-report.md>).

### Conditions

A requirement reached through a directory, relationship or citation in a generated specification.

## Criterion

Read the booking promise from the report alone. Recover that the first confirmation precedes the second request, the second guest receives a decline and exactly the original booking remains. Neither a shortened preview nor a related page can replace this account. Follow supporting references where the author used them.

A project check must detect an altered condition even if the title and statement remain unchanged. Inspection locates unrecognized sections and misplaced collection prose in their sources.

## Rationale

Omitting the starting condition could make an example about consecutive bookings appear to settle simultaneous requests.

## Supports

[Fewer missed obligations](<../jobs/work-out-which-behavior-to-implement.job.spec-report.md#fewer-missed-obligations>) and [Fewer accidental constraints](<../jobs/work-out-which-behavior-to-implement.job.spec-report.md#fewer-accidental-constraints>).

## Verification

- [Check the published booking rule against its condition](<../../../../internal/cli/booking_review_test.go#L14>)
- [Check rendered source attribution and routes](<../../../../internal/specdoc/files_test.go#L52>)
- [Follow a promise from feature and system indexes](<../../../../scripts/check-example/check.py>)

## Related specifications

**Feature**

- [Specification reports](<../features/specification-reports.feature.spec-report.md>)

**Quality attribute**

- [Source fidelity](<../quality/reliability/source-fidelity/source-fidelity.quality-attribute.spec-report.md>)

---

[View source](<../../../../specs/requirements/preserve-meaning.requirement.spec.md#preserve-the-meaning-of-a-published-requirement>)
