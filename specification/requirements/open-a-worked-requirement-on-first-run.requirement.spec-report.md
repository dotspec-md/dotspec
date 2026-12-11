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

First-time contributors using a public standalone installer and a new project directory.

## Criterion

The public installer retrieves the release archive for x64 or Arm64, verifies its SHA-256 against the selected release, installs for the current user and reports the running version. The contributor can run `dotspec init --example booking-desk` without a checkout. It creates a new directory, builds the specification and identifies the report that explains the double-booking decision, its editable source and the rebuild command. An existing example directory is preserved.

The website quickstart identifies the release selected by the public installers. Using that release, a contributor can edit the worked criterion, rebuild, check the project, and read the revision in the generated report.

## Evidence

The [quickstart check](<../../scripts/check-release/quickstart.py>) runs the website instructions with the displayed release and compares the edited criterion with the rebuilt report.

## Rationale

A visitor following the public quickstart needs instructions that work with the binary they receive even as the repository handbook moves on.

## Supports

[Earlier discovery of missing needs](<../jobs/develop-requirements.job.spec-report.md#earlier-discovery-of-missing-needs>).

## Requirements

### Linked

- [Booking desk first run](<../../internal/integration/testdata/init-example.txtar>)

## Verification

- [Published quickstart](<../../scripts/check-release/quickstart.py#L33>)

## Related specifications

**Feature**

- [Authoring handbook](<../features/authoring-handbook.feature.spec-report.md>)

**Quality attribute**

- [Usability](<../quality/usability/usability.quality-attribute.spec-report.md>)

---

[View source](<../../specs/requirements/first-run.requirement.spec.md#open-a-worked-requirement-on-first-run>)
