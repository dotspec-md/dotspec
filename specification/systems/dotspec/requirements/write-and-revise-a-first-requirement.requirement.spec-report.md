---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/first-run.requirement.spec.md#write-and-revise-a-first-requirement"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Write and revise a first requirement

## Statement

A contributor on macOS, Linux or Windows must be able to install the native CLI for their supported architecture and write, build, check and revise a first requirement without a repository checkout.

## Applies to

**Targets:** [Project operations](<../components/project-operations/project-operations.component.spec-report.md>) and [Report publisher](<../components/report-publisher/report-publisher.component.spec-report.md>).

### Conditions

Contributors installing the CLI directly or through a coding agent, then following the quickstart in an empty directory.

## Criterion

The homepage and repository README offer the same copyable agent request to set up dotspec in a repository. The quickstart and installation guide offer an installation-only request before the manual options. The installation guide also offers an [upgrade](<upgrade-the-installed-cli.requirement.spec-report.md>) request. All three direct the agent to the same [setup instructions](<../../../../mintlify/setup.mdx>) at `https://dotspec.md/setup.md`.

The guide tells the agent to reuse a working installation or choose the standalone installer for the user's platform, verify the executable path and version and report the outcome. Only an upgrade request calls for an update. Installation or upgrade alone leaves the project untouched.

When asked to set up a repository, the agent checks for an existing project before [initializing](<../use-cases/start-specification-project.use-case.spec-report.md>). A minimal new project describes the system boundary, preserves existing decisions and instructions, and gives future contributors a route to the report. The agent builds and checks the specification and reports the changes.

The public installer retrieves the release archive for x64 or Arm64, verifies its SHA-256 against the selected release, installs for the current user and reports the running version.

The website quickstart identifies the release selected by the public installers. On a first visit, the installer shows PowerShell on Windows and the shell command elsewhere. A contributor can switch methods, copy the selected command and keep that choice when both pages offer it. The installation guide gives a version check and a direct route to the first authoring step.

Using the displayed release, a contributor follows [the quickstart](<../../../../docs/cli-handbook/guides/build-your-first-specification.md>) to [start a project](<../use-cases/start-specification-project.use-case.spec-report.md>) with `dotspec init`, add a draft with `dotspec new requirement` and edit both sources. Running `dotspec build` then `dotspec check` produces a current specification with zero errors. The requirement report explains both the decline and the protection of the original reservation.

The contributor adds the hotel’s offer to the Statement and its observable result to the Criterion. A check before rebuilding must report [stale output](<identify-outdated-specification-reports.requirement.spec-report.md>). After a rebuild, the check passes and the report shows each addition in its section while retaining the original reservation guarantee.

## Evidence

The [quickstart check](<../../../../scripts/check-release/quickstart.py>) compares the published setup guide with the standalone installer commands and checks for the upgrade and initialization commands. It exercises the quickstart with the displayed release, follows the entry point from the project instructions and checks the published drafts, the original and revised sections in the report and the intervening stale finding.

## Rationale

A visitor following the public quickstart needs instructions that work with the binary they receive even as the repository handbook moves on.

## Supports

[Earlier discovery of missing needs](<../jobs/develop-requirements.job.spec-report.md#earlier-discovery-of-missing-needs>).

## Verification

- [Published quickstart](<../../../../scripts/check-release/quickstart.py#L74>)
- [Agent setup guide](<../../../../scripts/check-release/quickstart.py#L15>)

## Related specifications

**Feature**

- [Authoring handbook](<../features/authoring-handbook.feature.spec-report.md>)

**Quality attribute**

- [Usability](<../quality/usability/usability.quality-attribute.spec-report.md>)

---

[View source](<../../../../specs/requirements/first-run.requirement.spec.md#write-and-revise-a-first-requirement>)
