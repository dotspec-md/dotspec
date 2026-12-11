---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/advice-permits-success.requirement.spec.md#advice-permits-a-successful-check"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Advice permits a successful check

## Statement

When a completed check reports only advisory findings, dotspec must return
exit status zero.

## Applies to

**Targets:** [Command line adapter](<../components/command-line-adapter/command-line-adapter.component.spec-report.md>).

### Conditions

Project-wide and focused specification checks that complete without structural
errors or operational failures.

## Criterion

Check a draft containing advice only. The text and JSON forms both report the advice and exit successfully. Introduce a structural error and the same draft fails inspection.

## Rationale

Unfinished specifications remain useful working material. Suggestions should
not prevent contributors from checking a draft.

## Supports

[Fewer assumptions mistaken for decisions](<../jobs/develop-requirements.job.spec-report.md#fewer-assumptions-mistaken-for-decisions>).

## Related specifications

[Specification inspection](<../concepts/specification-inspection.concept.spec-report.md>)
provides the conceptual context. The
[report contract](<../../docs/reference/inspection.md#check-specifications>) defines other exit statuses.

**Feature**

- [Specification checks](<../features/specification-checks.feature.spec-report.md>)

## Verification

- [Advisory and incomplete checks](<../../internal/cli/check_test.go#L95>)

---

[View source](<../../specs/requirements/advice-permits-success.requirement.spec.md#advice-permits-a-successful-check>)
