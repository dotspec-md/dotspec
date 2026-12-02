---
type: requirement-spec
quality_attributes: [usability]
specifications:
  - name: Booking desk first run
    defines: requirements
    source: ../../internal/integration/testdata/init-example.txtar
---

# Open a worked requirement on first run

## Statement

A contributor on macOS, Linux or Windows must be able to install the native CLI for their supported architecture and generate a populated specification with one further command in the same terminal.

## Criterion

The public installer retrieves the release archive for x64 or Arm64, verifies its SHA-256 against the selected release, installs for the current user and reports the running version. The contributor can run `dotspec init --example booking-desk` without a checkout. It creates a new directory, builds the specification and identifies the report that explains the double-booking decision, its editable source and the rebuild command. An existing example directory is preserved.
