---
type: requirement-spec
id: continue-after-invalid-spec
quality_attributes: [diagnosability]
verification:
  - name: Inspect other files after an error
    source: ../../internal/check/check_test.go#TestProjectContinuesAcrossMalformedFiles
---

# Continue checking after a structural error

## Applies to

**Targets:** [Source inspection](../../internal/check/specs/source-inspection.component.spec.md).

### Conditions

Project-wide specification checks.

## Statement

When a discovered specification contains a structural error, dotspec must
continue inspecting the remaining discovered specifications.

## Criterion

Put independent structural problems in two discovered files. The same completed scan identifies both files. Within each malformed source, report its first structural error and skip checks that depend on a valid structure.

## Rationale

One malformed specification must not hide problems in other files.

## Related specifications

[Specification inspection](../concepts/specification-inspection.concept.spec.md)
provides the conceptual context. The
[report contract](../../docs/reference/inspection.md#check-specifications) describes report fields
and handling within an individual malformed file.

## Supports

[Fewer overlooked dependencies](../jobs/manage-requirements.job.spec.md#fewer-overlooked-dependencies).
