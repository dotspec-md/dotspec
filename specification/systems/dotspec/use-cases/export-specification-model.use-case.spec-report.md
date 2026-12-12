---
generated_by: dotspec
type: use-case-spec-report
source: "../../../../specs/use-cases/export-specification-model.use-case.spec.md#export-a-specification-snapshot"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Use cases](<../dotspec.system.spec-report.md#use-cases>)

# Export a specification snapshot

## Goal

Obtain a faithful, structured snapshot of a project's specification content for
review or consumption by another tool.

## Primary actor

A [tool integrator](<../dotspec.system.spec-report.md#tool-integrator>) preparing a review tool to consume specification material.

## Trigger

A review tool needs to show a revised policy beside the requirements that cite it.

## Preconditions

The integrator has selected an existing project directory. Reading files and
repository discovery may still fail; those outcomes are handled below.

## Main success scenario

<!-- dotspec-doc {"type":"scenario-spec-report","documents":"../../../../specs/use-cases/export-specification-model.use-case.spec.md#main-success-scenario"} -->

1. The integrator selects the relevant project scope and requests a snapshot export.
2. Dotspec discovers specifications and their required enclosing context and
   records normalized Markdown and reference identities.
3. Dotspec represents ordered document content, maps explicit domain structures,
   and inspects direct references within the declared boundary.
4. Dotspec writes the snapshot with provenance, diagnostics and operation
   completion information.
5. The integrator saves or passes the snapshot to another tool and validates its
   representation when needed.

## Extensions

[Malformed specification](<#malformed-specification>) · [Unknown section or unfinished content](<#unknown-section-or-unfinished-content>) · [Unresolved or uninspected reference](<#unresolved-or-uninspected-reference>) · [Unreadable input or failed discovery](<#unreadable-input-or-failed-discovery>) · [Empty scope](<#empty-scope>) · [Invalid saved snapshot](<#invalid-saved-snapshot>)

### Malformed specification

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/export-specification-model.use-case.spec.md#malformed-specification"} -->

#### Handling

During steps 2–3, a specification fails syntax or authoring validation. Retain the
available text and locations, report the failure, omit an invalid domain object,
and continue with other files. Resume step 4 with the retained findings. A
complete snapshot containing authoring errors still achieves the review goal.

### Unknown section or unfinished content

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/export-specification-model.use-case.spec.md#unknown-section-or-unfinished-content"} -->

#### Handling

During step 3, a section has no named domain mapping, or the author leaves content
empty or handling explicitly unresolved. Preserve its content and appropriate
interpretation state, expose unknown sections and mapping gaps, and continue to
step 4. Do not invent missing behavior or claim stakeholder adequacy.

### Unresolved or uninspected reference

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/export-specification-model.use-case.spec.md#unresolved-or-uninspected-reference"} -->

#### Handling

During step 3, a target cannot be resolved or lies outside the traversal boundary.
Retain the occurrence and its resolution state. External resources are not
fetched, and links within direct targets do not trigger a recursive scan.
Continue to step 4 so the integrator can inspect the result.

### Unreadable input or failed discovery

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/export-specification-model.use-case.spec.md#unreadable-input-or-failed-discovery"} -->

#### Handling

During steps 2–3, an operational failure prevents completion. Retain acquired
material, identify the failed source or operation, and report an incomplete
snapshot when one is available. End without achieving the complete-snapshot
goal; the integrator can repair access and retry.

### Empty scope

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/export-specification-model.use-case.spec.md#empty-scope"} -->

#### Handling

At step 2, the selected scope contains no supported specifications. Report a
completed empty snapshot at step 4. This is an alternative successful outcome.

### Invalid saved snapshot

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/export-specification-model.use-case.spec.md#invalid-saved-snapshot"} -->

#### Handling

At step 5, validation finds a malformed representation, invalid source location,
invalid reference or invalid source range. Report the contract findings
without changing the snapshot or its source files. The integrator repairs or
regenerates the representation before relying on it.

## Success guarantees

The integrator receives a complete snapshot for the selected scope, with normalized
Markdown and native reference identities, ordered document content, named domain mappings,
located relationship occurrences, resolutions and diagnostics. Structural findings
about authored specifications can be part of this successful information-gathering
outcome. The integrator can validate the saved representation without rereading
its original source paths.

The [model contract](<../../../../docs/reference/specification-model.md>) defines command output,
validation and completion distinctions. A conforming snapshot does not establish
that its specifications are accepted, adequate or satisfied.

## Minimal guarantees

Export preserves source identity, normalized Markdown, and content order according to
the [model source-fidelity requirement](<../requirements/model-source-fidelity.requirement.spec-report.md>).
Failed reads and incomplete operations remain visible. References remain authored
occurrences unless resolution or an explicit mapping establishes more.

## System boundary

The dotspec CLI reading the selected project subtree, enclosing system context
and direct reference targets, then writing the snapshot and validating saved
snapshots against the embedded model contract.

## Goal level

User task (sea level).

## Supporting actors

Git supplies repository discovery information when the directory belongs to a
Git repository. A downstream tool may consume the JSON snapshot and its schema.

## Stakeholder interests

Contributors need their authored sources and qualifications preserved. Reviewers
need explicit domain roles, provenance, and visible unresolved or uninterpreted
content. Integrators need a checkable representation and an honest account of
which scope was inspected.

## Supports

[Fewer overlooked dependencies](<../jobs/manage-requirements.job.spec-report.md#fewer-overlooked-dependencies>). A review tool can retain the relationships and flag unexamined material.

## Sequence

Representative. The source-fidelity requirement and model contract govern
preservation, traversal, status and validation behavior. Numbered scenario order
does not impose an additional authoring workflow.

## Authority

The linked source-fidelity requirement specifies source preservation and location fidelity. The [Markdown mapping profile](<../../../../model/markdown-mapping.md>)
defines named mappings.

## Related specifications

[Specification inspection](<../concepts/specification-inspection.concept.spec-report.md>)
provides the existing inspection context. The source, document-content and domain
layers are explained in [Specification model](<../../../../docs/reference/specification-model.md>).

**Feature**

- [Model export](<../features/model-export.feature.spec-report.md>)

## Requirements

### Linked

- [Export and offline validation](<../../../../internal/integration/testdata/snapshot.txtar>)

---

[View source](<../../../../specs/use-cases/export-specification-model.use-case.spec.md#export-a-specification-snapshot>)
