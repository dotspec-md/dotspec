---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/editable-sources.requirement.spec.md#locate-the-editable-source-of-a-passage"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Locate the editable source of a passage

## Statement

Let a reader open the authored source at the heading responsible for the text they are reading.

## Applies to

**Targets:** [Report publisher](<../components/report-publisher/report-publisher.component.spec-report.md>).

### Conditions

Published subject reports and collections that bring together material from one or more authored files.

## Criterion

Identify the subject’s source file and heading once in the report’s YAML `source` field as a URI relative to that report. End the report with one **View source** link to that heading. Its attribution covers all embedded declarations and passages from that file. Record each embedded declaration’s exact heading in the report metadata.

On reports and indexes, the first full passage from each additional authored file introduces one visible source link. Other headings from that file share it. Linked previews open the subject report. Check for duplicate page claims and missing or misdirected source metadata.

## Rationale

The person correcting a decision needs to edit the source that will survive the next build.

## Supports

[Less time finding the governing source](<../jobs/work-out-which-behavior-to-implement.job.spec-report.md#less-time-finding-the-governing-source>) and [Less work based on superseded decisions](<../jobs/manage-requirements.job.spec-report.md#less-work-based-on-superseded-decisions>).

## Verification

- [Check rendered source attribution and routes](<../../../../internal/specdoc/files_test.go#L52>)
- [Identify both owners of a duplicate report](<../../../../internal/specdoc/files_test.go#L271>)
- [Follow a promise from feature and system indexes](<../../../../scripts/check-example/check.py>)

## Related specifications

**Feature**

- [Specification reports](<../features/specification-reports.feature.spec-report.md>)

**Quality attribute**

- [Source fidelity](<../quality/reliability/source-fidelity/source-fidelity.quality-attribute.spec-report.md>)
- [Usability](<../quality/usability/usability.quality-attribute.spec-report.md>)

---

[View source](<../../../../specs/requirements/editable-sources.requirement.spec.md#locate-the-editable-source-of-a-passage>)
