---
generated_by: dotspec
type: use-case-spec-report
source: "../../specs/use-cases/discover-specification-sources.use-case.spec.md#discover-specification-sources"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Use cases](<../dotspec.system.spec-report.md#use-cases>)

# Discover specification sources

## Goal

Find specification files and their directly linked context for review.

## Primary actor

A [contributor](<../dotspec.system.spec-report.md#contributor>) assembling material for review.

## Trigger

The contributor needs to know which sources refer to a shared decision.

## Preconditions

The contributor can identify the project or source to inspect.

## Main success scenario

<!-- dotspec-doc {"type":"scenario-spec-report","documents":"../../specs/use-cases/discover-specification-sources.use-case.spec.md#main-success-scenario"} -->

1. The contributor selects a project subtree and requests its source inventory.
2. Dotspec discovers specifications, their enclosing context, and direct references.
3. Dotspec reports the source inventory and findings for the contributor to inspect.

## Extensions

[Find who refers to a file](<#find-who-refers-to-a-file>) · [Unresolved reference](<#unresolved-reference>) · [Operational failure](<#operational-failure>) · [List specifications of one kind by system](<#list-specifications-of-one-kind-by-system>) · [Two sources have the same slug](<#two-sources-have-the-same-slug>)

### Find who refers to a file

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../specs/use-cases/discover-specification-sources.use-case.spec.md#find-who-refers-to-a-file"} -->

#### Handling

At step 1, the contributor names an existing file. Dotspec consults the [project inventory](<../requirements/find-direct-references-to-a-source.requirement.spec-report.md>) and selects the references to that file. At step 3 the contributor opens the indicated passages.

### Unresolved reference

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../specs/use-cases/discover-specification-sources.use-case.spec.md#unresolved-reference"} -->

#### Handling

At step 2, a reference target cannot be resolved. Report the finding with the
inventory according to the source-discovery contract. The contributor can repair
the link and request another inventory.

### Operational failure

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../specs/use-cases/discover-specification-sources.use-case.spec.md#operational-failure"} -->

#### Handling

During discovery or reading, an operational failure prevents completing the
inventory. Report the incomplete operation. End without achieving the goal;
the contributor can repair access and retry.

### List specifications of one kind by system

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../specs/use-cases/discover-specification-sources.use-case.spec.md#list-specifications-of-one-kind-by-system"} -->

#### Handling

At step 1, the contributor needs only the specifications of one kind, such as
the project's requirements. Dotspec lists the files of that kind in the enclosing
project, grouped by the system each belongs to, with each file's path. System and
component lists show declared **Part of** links. Each project's local system
starts the tree even when its parent belongs to another project. The contributor can
pass a listed path to a focused check or open the file, then continue at step 3
with the inventory of that kind.

### Two sources have the same slug

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../specs/use-cases/discover-specification-sources.use-case.spec.md#two-sources-have-the-same-slug"} -->

#### Handling

At step 3, two files of one kind share a slug in different directories. Each
listing and finding identifies a file by its source path, so the contributor
selects the intended source by that path.

## Success guarantees

The contributor receives a complete source inventory for the selected scope,
including findings about unresolved references and the locations and names of
declarations and procedures that point to each file. They can
follow the reported paths to consult the original files in their native form.

## Minimal guarantees

The inventory leaves the sources intact and identifies any interruption that kept the scan from finishing.

## System boundary

The dotspec CLI reading the selected project scope and direct reference targets.

## Goal level

Subfunction (fish level) of [preparing a change for review](<prepare-specifications.use-case.spec-report.md>).

## Supports

[Less time finding affected decisions](<../jobs/manage-requirements.job.spec-report.md#less-time-finding-affected-decisions>). When a contract changes, the contributor can start with the declarations that refer to it and investigate what else depends on them.

## Sequence

Representative. Discovery order is not a required order of authoring or review.

## Authority

The [source-discovery reference](<../../docs/reference/inspection.md#references>) describes link behavior. The [source layout](<../../docs/reference/layout.md>) defines directory ownership and source selection.
Contributors use the inventory to assemble the material for review and decide
whether it adequately specifies the system. The
[contributor guide](<../../CONTRIBUTING.md#specification-tests-and-implementation-tests>) explains how
this project assigns roles to those sources.

## Requirements

### Linked

- [Source inventory and incoming declarations](<../../internal/integration/testdata/sources.txtar>)

## Verification

- [Lists of every specification kind, grouped by system](<../../internal/cli/kinds_test.go>)

## Related specifications

**Feature**

- [Specification catalog](<../features/specification-catalog.feature.spec-report.md>)

---

[View source](<../../specs/use-cases/discover-specification-sources.use-case.spec.md#discover-specification-sources>)
