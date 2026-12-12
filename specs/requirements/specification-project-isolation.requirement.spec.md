---
type: requirement-spec
verification:
  - name: Publish sibling systems with the same name in independent projects
    source: ../../internal/cli/workspace_test.go#TestIndependentSiblingPublications
  - name: Compare project publication with focused inspection
    source: ../../internal/project/project_test.go#TestPublicationAndInspection
  - name: Select a workspace and check projects independently
    source: ../../internal/cli/workspace_test.go#TestChdirSelectsProjectAndSeparateWorkspaceResults
---
# Isolate specification projects in a workspace

## Applies to

**Targets:** [Source inspection](../../internal/check/specs/source-inspection.component.spec.md) and [Project operations](../../internal/project/specs/project-operations.component.spec.md).

### Conditions

Workspace-aware discovery and System context in checks, source inventories and
snapshot exports, CLI project selection by directory (`dotspec -C <dir>`) and the
workspace-wide check (`dotspec check --all`), the only workspace-wide
inspection. Repositories without project manifests retain their existing
discovery behavior.

## Statement

Each `dotspec.yaml` declares the name of the specification project rooted in
its directory. A spec belongs to the nearest enclosing project. Discovery must
exclude nested projects, and implicit System lookup must stop at the project
root. Explicit references may acquire context across project boundaries. A parent in another project retains its own publication. Each [local root](project-root.requirement.spec.md) starts a separate specification beside its manifest.

From anywhere in a Git worktree, contributors must be able to select a project
by naming a directory within it, and to check all discovered projects,
including when the worktree root has no manifest. A workspace-wide check must
preserve project identity, check every discovered project separately, and
return the highest exit code.

## Criterion

Place a second project under the first and introduce an error only in the nested project. The outer project passes independently. A workspace check identifies the failing project, reports both results and returns the highest exit status.

## Rationale

A reference app or unrelated monorepo product must not become part of dotspec's own
specification collection because of directory nesting. System relationships remain
explicit domain assertions, independent of tooling partitions.

## Evidence

Checks for this requirement include [discovery tests](../../internal/specfile/workspace_test.go), [CLI scenarios](../../internal/cli/workspace_test.go).

## Supports

[Fewer overlooked dependencies](../jobs/manage-requirements.job.spec.md#fewer-overlooked-dependencies).
