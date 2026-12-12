---
type: use-case-spec
id: start-specification-project
specifications:
  - name: Starting a project, refusing to overwrite, and starting one inside another
    defines: requirements
    source: ../../internal/integration/testdata/init.txtar
---

# Start a specification project

## Goal

Declare a directory as a specification project with a named root system, so
that later checks and builds know which specifications belong together.

## System boundary

The dotspec CLI, the project manifest, the root system specification and
the [project’s agent instructions](../requirements/agent-instructions.requirement.spec.md).

## Primary actor

A [contributor](../dotspec.system.spec.md#contributor) beginning the
specifications for a product, or for a separately maintained part of one.

## Goal level

User task (sea level).

## Trigger

A team wants to keep its product decisions in a project it can inspect and publish independently.

## Preconditions

The contributor works in the directory that will own the project.

## Minimal guarantees

Existing files are preserved according to the
[reject-existing-target requirement](../requirements/reject-existing-target.requirement.spec.md).
An unsuccessful attempt leaves no new manifest.

## Success guarantees

The directory declares a named project whose root system specification carries
the chosen system name. The contributor knows the path of each file and how to
read the guidance for describing the system.

## Main success scenario

1. The contributor names the system and, optionally, the project, and requests
   a new project in the working directory.
2. Dotspec creates the manifest and root system specification. It adds guidance
   for future contributors once, unless the contributor skips it or the file needs
   review. It reports the outcome, both paths, the build and check commands and
   how to open the [adoption guide](../../docs/cli-handbook/guides/adoption.md).
   Without a chosen project name, the project takes the slug of the system name.
3. The contributor describes the system, then
   [creates other specification drafts](create-specification.use-case.spec.md)
   and [builds the generated specification](build-generated-specification.use-case.spec.md).

## Extensions

### Project or system already declared

#### Handling

At step 2, the directory already has a manifest or the proposed project would include an existing system. Dotspec identifies the conflict and writes nothing. The contributor reviews the existing declaration and the intended [project boundary](../requirements/project-root.requirement.spec.md).

### Invalid project name

#### Handling

At step 2, the supplied or derived project name is invalid. This includes an
explicitly empty name. Dotspec reports the problem and writes nothing. The
contributor chooses another name and repeats step 1.

### Directory inside another project

#### Handling

At step 2, the directory lies inside another project. Dotspec creates the new
project and names the enclosing one, whose discovery now stops at the new
manifest under the
[project isolation requirement](../requirements/specification-project-isolation.requirement.spec.md).
Continue at step 3.

## Supports

[Draw the boundary](../jobs/develop-requirements.job.spec.md#draw-the-boundary). The named system gives contributors a common starting point.

## Sequence

Representative. A contributor can also write the manifest by hand; the project
isolation requirement defines what it declares.

## Authority

The [init command](../../docs/reference/cli.md#dotspec-init) and the linked
requirements define command behavior.
