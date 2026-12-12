---
generated_by: dotspec
type: concept-spec-report
source: "../../specs/concepts/specification-project.concept.spec.md#specification-project"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Concepts](<../dotspec.system.spec-report.md#concepts>)

# Specification project

## Purpose

Give a team a boundary within which it can inspect and publish a specification independently.

## State

A project has a name, a root directory marked by `dotspec.yaml`, a build policy and a set of sources. A file belongs to its nearest enclosing project. A project that declares systems has [one local root](<../requirements/identify-one-local-root-system.requirement.spec-report.md>). A system or component declares its architectural parent explicitly. A catalog of shared domains or quality models can stand alone.

## Actions

[Start a project](<#start-a-project>) · [Select a scope](<#select-a-scope>) · [Consult another project](<#consult-another-project>)

### Start a project

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../specs/concepts/specification-project.concept.spec.md#start-a-project"} -->

Declare the directory and its root system. A nested project takes responsibility for the files beneath its own root.

### Select a scope

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../specs/concepts/specification-project.concept.spec.md#select-a-scope"} -->

Choose the project or a narrower subtree. A narrower selection may still need enclosing subjects and direct reference targets as context.

### Consult another project

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../specs/concepts/specification-project.concept.spec.md#consult-another-project"} -->

Follow an explicit source reference across the project boundary. The referenced material retains its original owner.

## Operational principles

The hotel keeps a sample kiosk beside its booking service. Giving the kiosk its own project lets the team change a kiosk scenario without adding it to the service’s requirements. If the kiosk cites a reservation rule, its inspection still consults that rule. A workspace check reports each project separately.

## Related specifications

[Project isolation](<../requirements/isolate-specification-projects-in-a-workspace.requirement.spec-report.md>) defines the boundary used when [starting a project](<../use-cases/start-specification-project.use-case.spec-report.md>) or inspecting it.

---

[View source](<../../specs/concepts/specification-project.concept.spec.md#specification-project>)
