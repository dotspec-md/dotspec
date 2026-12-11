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

The website quickstart identifies the release selected by the public installers. Using that release, a contributor can edit the worked criterion, rebuild, check the project, and read the revision in the generated report.

## Evidence

The [quickstart check](../../scripts/check-release/quickstart.py) runs the website instructions with the displayed release and compares the edited criterion with the rebuilt report.

## Rationale

A visitor following the public quickstart needs instructions that work with the binary they receive even as the repository handbook moves on.

## Supports

[Earlier discovery of missing needs](../jobs/develop-requirements.job.spec.md#earlier-discovery-of-missing-needs).
