---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/first-run.requirement.spec.md#open-a-worked-requirement-on-first-run"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Open a worked requirement on first run

## Statement

A contributor on macOS, Linux or Windows must be able to install the native CLI for their supported architecture and generate a populated specification with one further command in the same terminal.

## Applies to

**Targets:** [Project operations](<../components/project-operations/project-operations.component.spec-report.md>) and [Report publisher](<../components/report-publisher/report-publisher.component.spec-report.md>).

### Conditions

Contributors installing the CLI directly or through a coding agent, then trying the example in a new directory.

## Criterion

The documentation homepage, quickstart, installation guide and repository README offer the same copyable agent prompt before the manual options. It directs the agent to `https://dotspec.md/install.md`. The Markdown instructions tell the agent to reuse a working installation or choose the standalone installer for the user's platform, verify the executable path and version, and report the outcome. Installing the CLI leaves the project untouched. Creating an example or initializing a project requires a separate choice.

The public installer retrieves the release archive for x64 or Arm64, verifies its SHA-256 against the selected release, installs for the current user and reports the running version. The contributor can run `dotspec init --example booking-desk` without a checkout. It creates a new directory, builds the specification and identifies the report that explains the double-booking decision, its editable source and the rebuild command. An existing example directory is preserved.

The website quickstart identifies the release selected by the public installers. On a first visit, the installer shows PowerShell on Windows and the shell command elsewhere. A contributor can switch methods, copy the selected command and keep that choice when both pages offer it. The installation guide gives a version check and a direct route to creating the example.

Using the displayed release, a contributor can add the hotel’s offer to the Statement and its observable result to the Criterion, rebuild and check the example. The generated report must show each addition in the corresponding section and retain the original reservation guarantee.

## Evidence

The [quickstart check](<../../scripts/check-release/quickstart.py>) compares the published agent instructions with the standalone installer commands and runs the example with the displayed release. It checks the original and revised Statement and Criterion against the generated report.

## Rationale

A visitor following the public quickstart needs instructions that work with the binary they receive even as the repository handbook moves on.

## Supports

[Earlier discovery of missing needs](<../jobs/develop-requirements.job.spec-report.md#earlier-discovery-of-missing-needs>).

## Requirements

### Linked

- [Booking desk first run](<../../internal/integration/testdata/init-example.txtar>)

## Verification

- [Published quickstart](<../../scripts/check-release/quickstart.py#L64>)
- [Agent installation guide](<../../scripts/check-release/quickstart.py#L15>)

## Related specifications

**Feature**

- [Authoring handbook](<../features/authoring-handbook.feature.spec-report.md>)

**Quality attribute**

- [Usability](<../quality/usability/usability.quality-attribute.spec-report.md>)

---

[View source](<../../specs/requirements/first-run.requirement.spec.md#open-a-worked-requirement-on-first-run>)
