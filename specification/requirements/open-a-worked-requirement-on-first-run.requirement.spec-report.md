---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/first-run.requirement.spec.md#open-a-worked-requirement-on-first-run"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Open a worked requirement on first run

## Statement

A contributor on macOS, Linux or Windows must be able to install the native CLI for their supported architecture and generate a populated specification with one further command in the same terminal.

## Criterion

The public installer retrieves the release archive for x64 or Arm64, verifies its SHA-256 against the selected release, installs for the current user and reports the running version. The contributor can run `dotspec init --example booking-desk` without a checkout. It creates a new directory, builds the specification and identifies the report that explains the double-booking decision, its editable source and the rebuild command. An existing example directory is preserved.

## Requirements

### Linked

- [Booking desk first run](<../../internal/integration/testdata/init-example.txtar>)

## Related specifications

**Quality attribute**

- [Usability](<../quality/usability/usability.quality-attribute.spec-report.md>)

---

[View source](<../../specs/requirements/first-run.requirement.spec.md#open-a-worked-requirement-on-first-run>)
