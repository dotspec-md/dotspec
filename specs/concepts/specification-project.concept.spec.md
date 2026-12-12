---
type: concept-spec
---
# Specification project

## Purpose

Give a team a boundary within which it can inspect and publish a specification independently.

## State

A project has a name, a root directory marked by `dotspec.yaml`, a build policy and a set of sources. A file belongs to its nearest enclosing project. A project that declares systems has [one local root](../requirements/project-root.requirement.spec.md). A system or component declares its architectural parent explicitly. A catalog of shared domains or quality models can stand alone.

## Actions

### Start a project

Declare the directory and its root system. A nested project takes responsibility for the files beneath its own root.

### Select a scope

Choose the project or a narrower subtree. A narrower selection may still need enclosing subjects and direct reference targets as context.

### Consult another project

Follow an explicit source reference across the project boundary. The referenced material retains its original owner.

## Operational principles

The hotel keeps a sample kiosk beside its booking service. Giving the kiosk its own project lets the team change a kiosk scenario without adding it to the service’s requirements. If the kiosk cites a reservation rule, its inspection still consults that rule. A workspace check reports each project separately.

## Related specifications

[Project isolation](../requirements/specification-project-isolation.requirement.spec.md) defines the boundary used when [starting a project](../use-cases/start-specification-project.use-case.spec.md) or inspecting it.
