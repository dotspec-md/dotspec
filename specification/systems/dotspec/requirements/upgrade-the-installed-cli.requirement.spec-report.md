---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/upgrade.requirement.spec.md#upgrade-the-installed-cli"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Upgrade the installed CLI

## Statement

A contributor must be able to preview and apply a verified upgrade of the running standalone installation or learn how to update a copy installed another way.

## Applies to

**Targets:** [Command line](<../components/command-line/command-line.component.spec-report.md>).

### Conditions

A person or agent explicitly requests an upgrade or preview, with or without a specification project.

## Criterion

`dotspec upgrade --dry-run` reports the running executable, version and installation method. For a standalone installation it compares the installed version with the release offered by the public installers. It downloads no executable and writes nothing. For other copies it gives installation guidance without contacting a release service.

`dotspec upgrade` replaces only the running executable at the standalone install location with a matching installer receipt. It never downgrades or moves a stable installation to a prerelease. It verifies the signature on the checksums, the platform archive digest and the candidate version before replacement. It verifies the installed version and refreshes the receipt. Failed verification preserves the previous installation. If recovery fails, the error identifies the saved executable.

Both invocations support `--json`. A preview, completed upgrade or unchanged current or newer installation exits 0. Refused updates and operational failures exit 2. An upgrade leaves project files, PATH, shell profiles and other installed copies untouched. Other commands never check for upgrades.

## Rationale

The same executable can be installed through a standalone installer, unpacked manually or run from an npm package. Replacing a package-owned copy would leave the package manager reporting the wrong version.

## Related specifications

**Feature**

- [Authoring handbook](<../features/authoring-handbook.feature.spec-report.md>)

**Quality attribute**

- [Usability](<../quality/usability/usability.quality-attribute.spec-report.md>)

---

[View source](<../../../../specs/requirements/upgrade.requirement.spec.md#upgrade-the-installed-cli>)
