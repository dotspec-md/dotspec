---
generated_by: dotspec
type: use-case-spec-report
source: "../../specs/use-cases/start-specification-project.use-case.spec.md#start-a-specification-project"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Use cases](<../dotspec.system.spec-report.md#use-cases>)

# Start a specification project

## Goal

Declare a directory as a specification project with a named root system, so
that later checks and builds know which specifications belong together.

## Primary actor

A [contributor](<../dotspec.system.spec-report.md#contributor>) beginning the
specifications for a product, or for a separately maintained part of one.

## Trigger

A team wants to keep its product decisions in a project it can inspect and publish independently.

## Preconditions

The contributor works in the directory that will own the project.

## Main success scenario

<!-- dotspec-doc {"type":"scenario-spec-report","documents":"../../specs/use-cases/start-specification-project.use-case.spec.md#main-success-scenario"} -->

1. The contributor names the system and, optionally, the project, and requests
   a new project in the working directory.
2. Dotspec creates the manifest and root system specification. It adds guidance
   for future contributors once, unless the contributor skips it or the file needs
   review. It reports the outcome, both paths, the build and check commands and
   how to open the [adoption guide](<../../docs/cli-handbook/guides/adoption.md>).
   Without a chosen project name, the project takes the slug of the system name.
3. The contributor describes the system, then
   [creates other specification drafts](<create-specification.use-case.spec-report.md>)
   and [builds the generated specification](<build-generated-specification.use-case.spec-report.md>).

## Extensions

[Project or system already declared](<#project-or-system-already-declared>) · [Invalid project name](<#invalid-project-name>) · [Directory inside another project](<#directory-inside-another-project>)

### Project or system already declared

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../specs/use-cases/start-specification-project.use-case.spec.md#project-or-system-already-declared"} -->

#### Handling

At step 2, the directory already has a manifest or the proposed project would include an existing system. Dotspec identifies the conflict and writes nothing. The contributor reviews the existing declaration and the intended [project boundary](<../requirements/identify-one-local-root-system.requirement.spec-report.md>).

### Invalid project name

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../specs/use-cases/start-specification-project.use-case.spec.md#invalid-project-name"} -->

#### Handling

At step 2, the supplied or derived project name is invalid. This includes an
explicitly empty name. Dotspec reports the problem and writes nothing. The
contributor chooses another name and repeats step 1.

### Directory inside another project

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../specs/use-cases/start-specification-project.use-case.spec.md#directory-inside-another-project"} -->

#### Handling

At step 2, the directory lies inside another project. Dotspec creates the new
project and names the enclosing one, whose discovery now stops at the new
manifest under the
[project isolation requirement](<../requirements/isolate-specification-projects-in-a-workspace.requirement.spec-report.md>).
Continue at step 3.

## Success guarantees

The directory declares a named project whose root system specification carries
the chosen system name. The contributor knows the path of each file and how to
read the guidance for describing the system.

## Minimal guarantees

Existing files are preserved according to the
[reject-existing-target requirement](<../requirements/reject-existing-target.requirement.spec-report.md>).
An unsuccessful attempt leaves no new manifest.

## System boundary

The dotspec CLI, the project manifest, the root system specification and
the [project’s agent instructions](<../requirements/direct-coding-agents-to-the-current-specification.requirement.spec-report.md>).

## Goal level

User task (sea level).

## Supports

[Draw the boundary](<../jobs/develop-requirements.job.spec-report.md#draw-the-boundary>). The named system gives contributors a common starting point.

## Sequence

Representative. A contributor can also write the manifest by hand; the project
isolation requirement defines what it declares.

## Authority

The [init command](<../../docs/reference/cli.md#dotspec-init>) and the linked
requirements define command behavior.

## Requirements

### Linked

- [Starting a project, refusing to overwrite, and starting one inside another](<../../internal/integration/testdata/init.txtar>)

## Related specifications

**Feature**

- [Specification templates](<../features/specification-templates.feature.spec-report.md>)

---

[View source](<../../specs/use-cases/start-specification-project.use-case.spec.md#start-a-specification-project>)
