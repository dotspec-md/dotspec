---
type: requirement-spec
quality_attributes: [source-preservation]
verification:
  - name: Update and remove managed instruction blocks
    source: ../../internal/specdoc/instructions_test.go#TestInstructionLifecycle
  - name: Reject unsafe instruction targets
    source: ../../internal/specdoc/instructions_test.go#TestUnsafeInstructionSelectionAbortsBuild
---

# Direct coding agents to the current specification

## Applies to

**Targets:** [Report publisher](../../internal/specdoc/specs/report-publisher.component.spec.md).

### Conditions

Builds and whole-project checks for projects with generated reports. The manifest can select instruction files or disable the pointer.

## Statement

By default maintain a System specification section pointing coding agents to the current entry point while preserving unrelated instructions and symlinks.

## Criterion

The text directs agents to the requirement, its governing source and verification procedures. It explains where to record behavior changes, how to rebuild and check from the project root and how to open the offline handbook. Change the selection and rebuild. Refresh only the marked section, remove obsolete blocks and leave authored instructions intact. A check reports pending changes without writing.

## Rationale

An agent starting a change needs the same project-specific reading route as a colleague.

## Supports

[Less time finding the governing source](../jobs/interpret-requirements.job.spec.md#less-time-finding-the-governing-source) and [Less work based on superseded decisions](../jobs/manage-requirements.job.spec.md#less-work-based-on-superseded-decisions).
