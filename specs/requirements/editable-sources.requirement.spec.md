---
type: requirement-spec
quality_attributes: [usability, source-fidelity]
verification:
  - name: Check rendered source attribution and routes
    source: ../../internal/specdoc/files_test.go#TestCheckRenderedSourceAndRoutes
  - name: Identify both owners of a duplicate report
    source: ../../internal/specdoc/files_test.go#TestDuplicateReportClaimsIdentifyBothFiles
  - name: Follow a promise from feature and system indexes
    source: ../../scripts/check-example/check.py
---

# Locate the editable source of a passage

## Applies to

**Targets:** [Report publisher](../../internal/specdoc/specs/report-publisher.component.spec.md).

### Conditions

Published subject reports and collections that bring together material from one or more authored files.

## Statement

Let a reader open the authored source at the heading responsible for the text they are reading.

## Criterion

Identify the subject’s source file and heading once in the report’s YAML `source` field as a URI relative to that report. End the report with one **View source** link to that heading. Its attribution covers all embedded declarations and passages from that file. Record each embedded declaration’s exact heading in the report metadata.

On reports and indexes, the first full passage from each additional authored file introduces one visible source link. Other headings from that file share it. Linked previews open the subject report. Check for duplicate page claims and missing or misdirected source metadata.

## Rationale

The person correcting a decision needs to edit the source that will survive the next build.

## Supports

[Less time finding the governing source](../jobs/interpret-requirements.job.spec.md#less-time-finding-the-governing-source) and [Less work based on superseded decisions](../jobs/manage-requirements.job.spec.md#less-work-based-on-superseded-decisions).
