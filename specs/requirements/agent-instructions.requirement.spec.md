---
type: requirement-spec
quality_attributes: [source-preservation]
verification:
  - name: Initialize, edit and remove team instructions independently of publication
    source: ../../internal/integration/testdata/init.txtar
  - name: Preserve existing guidance and leave ambiguous destinations for review
    source: ../../internal/project/start_test.go#TestAgentInstructions
---

# Direct coding agents to the current specification

## Applies to

**Targets:** [Project operations](../../internal/project/specs/project-operations.component.spec.md).

### Conditions

A contributor initializes a project, including in a repository with existing contributor guidance.

## Statement

After creating the manifest and root system, initialize a project-owned System specification section in the project root’s `AGENTS.md` once by default. Preserve existing guidance. Leave the file untouched when the contributor requests `--no-agent-instructions`.

## Criterion

Point directly to `specification/<system>.system.spec-report.md` before the first build and explain partial coverage, governing sources, verification procedures, editing, building, checking and the offline handbook. Append to an ordinary file or create it if absent. Leave existing links, ambiguous sections and unsafe targets for manual review. Report the outcome. Subsequent builds and freshness checks do not manage or require agent instructions. Changing personal instructions alone cannot change a generated report.

## Rationale

Future contributors need a starting point they can maintain in their own words.

## Supports

[Fewer missed decisions](../jobs/adopt-dotspec.job.spec.md#fewer-missed-decisions) and [Less time finding the governing source](../jobs/interpret-requirements.job.spec.md#less-time-finding-the-governing-source).
