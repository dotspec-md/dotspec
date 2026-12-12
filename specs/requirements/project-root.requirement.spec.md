---
type: requirement-spec
verification:
  - name: Compare declared hierarchy in system lists and publications
    source: ../../internal/cli/build_test.go#TestRecursivePublication
  - name: Exclude partial and manifestless inspections from root validation
    source: ../../internal/model/project_test.go#TestProjectRootNeedsACompleteDeclaredSelection
  - name: Resolve local roots and reject invalid parent relationships
    source: ../../internal/model/project_test.go#TestProjectRoot
  - name: Compare checks, inventories, exports and builds across scopes
    source: ../../internal/cli/workspace_test.go#TestProjectRootInspections
  - name: Keep an independently managed subsystem local
    source: ../../internal/cli/product_test.go#TestProductWithStructuralParentInAnotherProject
---

# Identify one local root system

## Applies to

**Targets:** [Specification model](../../internal/model/specs/specification-model.component.spec.md) and [Project operations](../../internal/project/specs/project-operations.component.spec.md).

### Conditions

Complete inspections of a declared project, including checks with publication disabled, source inventories and snapshot exports.

## Statement

A project declaring systems must have one local root. Every other local system must reach that root through explicit, acyclic **Part of** links to local systems. A system whose declared parent belongs to another project is a local root. Directory nesting alone establishes no parent. A system list, a snapshot and a generated specification must agree about the declared hierarchy.

## Criterion

With two independent local systems, return a source error identifying every conflicting declaration in stable path order. Explain how to declare genuine subsystems or establish independent projects. A blocked build preserves the previous edition. After either remedy, each project passes independently.

Report broken, ambiguous or cyclic parent links before deciding how many roots exist. A focused or incomplete acquisition cannot establish project-wide cardinality. Exclude systems acquired only as context and systems managed by [nested projects](specification-project-isolation.requirement.spec.md). A project can publish reference material or specifications for other systems without declaring a local system.

## Rationale

A contributor needs one starting point for a product and a reliable way to separate decisions that another team publishes independently.

## Supports

[Fewer overlooked dependencies](../jobs/manage-requirements.job.spec.md#fewer-overlooked-dependencies).
