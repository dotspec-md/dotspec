---
type: requirement-spec
quality_attributes: [usability]
verification:
  - name: Published quickstart
    source: ../../scripts/check-release/quickstart.py#check
specifications:
  - name: Booking desk first run
    defines: requirements
    source: ../../internal/integration/testdata/init-example.txtar
---

# Open a worked requirement on first run

## Applies to

**Targets:** [Project operations](../../internal/project/specs/project-operations.component.spec.md) and [Report publisher](../../internal/specdoc/specs/report-publisher.component.spec.md).

### Conditions

First-time contributors using a public standalone installer and a new project directory.

## Statement

A contributor on macOS, Linux or Windows must be able to install the native CLI for their supported architecture and generate a populated specification with one further command in the same terminal.

## Criterion

The public installer retrieves the release archive for x64 or Arm64, verifies its SHA-256 against the selected release, installs for the current user and reports the running version. The contributor can run `dotspec init --example booking-desk` without a checkout. It creates a new directory, builds the specification and identifies the report that explains the double-booking decision, its editable source and the rebuild command. An existing example directory is preserved.

The website quickstart identifies the release selected by the public installers. On a first visit, the installer shows PowerShell on Windows and the shell command elsewhere. A contributor can switch methods, copy the selected command and keep that choice when both pages offer it. The installation guide gives a version check and a direct route to creating the example.

Using the displayed release, a contributor can add the hotel’s offer to the Statement and its observable result to the Criterion, rebuild and check the example. The generated report must show each addition in the corresponding section and retain the original reservation guarantee.

## Evidence

The [quickstart check](../../scripts/check-release/quickstart.py) runs the published commands with the displayed release. It checks the original and revised Statement and Criterion against the generated report.

## Rationale

A visitor following the public quickstart needs instructions that work with the binary they receive even as the repository handbook moves on.

## Supports

[Earlier discovery of missing needs](../jobs/develop-requirements.job.spec.md#earlier-discovery-of-missing-needs).
