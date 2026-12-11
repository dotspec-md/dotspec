---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/agent-instructions.requirement.spec.md#direct-coding-agents-to-the-current-specification"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Direct coding agents to the current specification

## Statement

By default maintain a System specification section pointing coding agents to the current entry point while preserving unrelated instructions and symlinks.

## Applies to

**Targets:** [Report publisher](<../components/report-publisher/report-publisher.component.spec-report.md>).

### Conditions

Builds and whole-project checks for projects with generated reports. The manifest can select instruction files or disable the pointer.

## Criterion

The text directs agents to the requirement, its governing source and verification procedures. It explains where to record behavior changes, how to rebuild and check from the project root and how to open the offline handbook. Change the selection and rebuild. Refresh only the marked section, remove obsolete blocks and leave authored instructions intact. A check reports pending changes without writing.

## Rationale

An agent starting a change needs the same project-specific reading route as a colleague.

## Supports

[Less time finding the governing source](<../jobs/work-out-which-behavior-to-implement.job.spec-report.md#less-time-finding-the-governing-source>) and [Less work based on superseded decisions](<../jobs/manage-requirements.job.spec-report.md#less-work-based-on-superseded-decisions>).

## Verification

- [Update and remove managed instruction blocks](<../../internal/specdoc/instructions_test.go#L15>)
- [Reject unsafe instruction targets](<../../internal/specdoc/instructions_test.go#L158>)

## Related specifications

**Feature**

- [Specification reports](<../features/specification-reports.feature.spec-report.md>)

**Quality attribute**

- [Source preservation](<../quality/reliability/source-preservation/source-preservation.quality-attribute.spec-report.md>)

---

[View source](<../../specs/requirements/agent-instructions.requirement.spec.md#direct-coding-agents-to-the-current-specification>)
