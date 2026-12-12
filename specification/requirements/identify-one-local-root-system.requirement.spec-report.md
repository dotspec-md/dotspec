---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/project-root.requirement.spec.md#identify-one-local-root-system"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Identify one local root system

## Statement

A project declaring systems must have one local root. Every other local system must reach that root through explicit, acyclic **Part of** links to local systems. A system whose declared parent belongs to another project is a local root. Directory nesting alone establishes no parent. A system list, a snapshot and a generated specification must agree about the declared hierarchy.

## Applies to

**Targets:** [Specification model](<../components/specification-model/specification-model.component.spec-report.md>) and [Project operations](<../components/project-operations/project-operations.component.spec-report.md>).

### Conditions

Complete inspections of a declared project, including checks with publication disabled, source inventories and snapshot exports.

## Criterion

With two independent local systems, return a source error identifying every conflicting declaration in stable path order. Explain how to declare genuine subsystems or establish independent projects. A blocked build preserves the previous edition. After either remedy, each project passes independently.

Report broken, ambiguous or cyclic parent links before deciding how many roots exist. A focused or incomplete acquisition cannot establish project-wide cardinality. Exclude systems acquired only as context and systems managed by [nested projects](<isolate-specification-projects-in-a-workspace.requirement.spec-report.md>). A project can publish reference material or specifications for other systems without declaring a local system.

## Rationale

A contributor needs one starting point for a product and a reliable way to separate decisions that another team publishes independently.

## Supports

[Fewer overlooked dependencies](<../jobs/manage-requirements.job.spec-report.md#fewer-overlooked-dependencies>).

## Verification

- [Compare declared hierarchy in system lists and publications](<../../internal/cli/build_test.go#L1130>)
- [Exclude partial and manifestless inspections from root validation](<../../internal/model/project_test.go#L170>)
- [Resolve local roots and reject invalid parent relationships](<../../internal/model/project_test.go#L111>)
- [Compare checks, inventories, exports and builds across scopes](<../../internal/cli/workspace_test.go#L207>)
- [Keep an independently managed subsystem local](<../../internal/cli/product_test.go#L151>)

---

[View source](<../../specs/requirements/project-root.requirement.spec.md#identify-one-local-root-system>)
