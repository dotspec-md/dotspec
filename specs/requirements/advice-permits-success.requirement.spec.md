---
type: requirement-spec
id: advice-permits-success
verification:
  - name: Advisory and incomplete checks
    source: ../../internal/cli/check_test.go#TestProjectCheckEmptyAdvisoryAndIncomplete
---

# Advice permits a successful check

## Applies to

**Targets:** [Command line adapter](../../internal/cli/specs/command-line-adapter.component.spec.md).

### Conditions

Project-wide and focused specification checks that complete without structural
errors or operational failures.

## Statement

When a completed check reports only advisory findings, dotspec must return
exit status zero.

## Criterion

Check a draft containing advice only. The text and JSON forms both report the advice and exit successfully. Introduce a structural error and the same draft fails inspection.

## Rationale

Unfinished specifications remain useful working material. Suggestions should
not prevent contributors from checking a draft.

## Related specifications

[Specification inspection](../concepts/specification-inspection.concept.spec.md)
provides the conceptual context. The
[report contract](../../docs/reference/inspection.md#check-specifications) defines other exit statuses.

## Supports

[Fewer assumptions mistaken for decisions](../jobs/develop-requirements.job.spec.md#fewer-assumptions-mistaken-for-decisions).
