---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/agent-instructions.requirement.spec.md#direct-coding-agents-to-the-current-specification"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Direct coding agents to the current specification

## Statement

After creating the manifest and root system, initialize a project-owned System specification section in the project root’s `AGENTS.md` once by default. Preserve existing guidance. Leave the file untouched when the contributor requests `--no-agent-instructions`.

## Applies to

**Targets:** [Project operations](<../components/project-operations/project-operations.component.spec-report.md>).

### Conditions

A contributor initializes a project, including in a repository with existing contributor guidance.

## Criterion

Point directly to `specification/<system>.system.spec-report.md` before the first build and explain partial coverage, governing sources, verification procedures, editing, building, checking and the offline handbook. Append to an ordinary file or create it if absent. Leave existing links, ambiguous sections and unsafe targets for manual review. Report the outcome. Subsequent builds and freshness checks do not manage or require agent instructions. Changing personal instructions alone cannot change a generated report.

## Rationale

Future contributors need a starting point they can maintain in their own words.

## Supports

[Fewer missed decisions](<../jobs/adopt-dotspec.job.spec-report.md#fewer-missed-decisions>) and [Less time finding the governing source](<../jobs/work-out-which-behavior-to-implement.job.spec-report.md#less-time-finding-the-governing-source>).

## Verification

- [Initialize, edit and remove team instructions independently of publication](<../../internal/integration/testdata/init.txtar>)
- [Preserve existing guidance and leave ambiguous destinations for review](<../../internal/project/start_test.go#L10>)

## Related specifications

**Feature**

- [Specification reports](<../features/specification-reports.feature.spec-report.md>)

**Quality attribute**

- [Source preservation](<../quality/reliability/source-preservation/source-preservation.quality-attribute.spec-report.md>)

---

[View source](<../../specs/requirements/agent-instructions.requirement.spec.md#direct-coding-agents-to-the-current-specification>)
