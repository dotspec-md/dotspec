---
type: requirement-spec
quality_attributes: [usability, repeatability]
verification:
  - name: Keep same-named components and their requirements distinct
    source: ../../internal/cli/build_test.go#TestComponentReportNamesStayDistinct
  - name: Follow a promise from feature and system indexes
    source: ../../scripts/check-example/check.py
  - name: Check rendered source attribution and routes
    source: ../../internal/specdoc/files_test.go#TestCheckRenderedSourceAndRoutes
  - name: Follow a nested system and component hierarchy
    source: ../../internal/cli/build_test.go#TestRecursivePublication
  - name: Keep external obligations distinct from local obligations
    source: ../../internal/cli/product_test.go#TestLocallyAuthoredRequirementForExternalSystem
  - name: Keep distinct reports for systems with the same source filename
    source: ../../internal/cli/build_test.go#TestSystemReportNamesStayDistinct
  - name: Read a reference-only catalog
    source: ../../internal/cli/product_test.go#TestReferenceOnlyCatalog
---

# Navigate the generated specification

## Applies to

**Targets:** [Report publisher](../../internal/specdoc/specs/report-publisher.component.spec.md).

### Conditions

Whole-project builds with reporting enabled. The default is enabled. A project can opt out with `build.enabled` set to `false`.

## Statement

Publish a deterministic Markdown specification with one entry point. A reader must be able to reach every generated page, choose a subject from its authored preview and open the same promise through any directory that includes it.

## Criterion

Publish beside the project manifest under `specification/`. Announce `<system>.system.spec-report.md` in that directory for the [local root](project-root.requirement.spec.md), using the system source stem even when the project has a different name. Adding references, independently managed projects, subsystems or external obligations preserves that entry point. Only a publication with no local system uses `<project>.project.spec-index.md` to reach the available collections.

Place each immediate subsystem in `systems/<name>/` and each component in `components/<name>/` under its architectural parent. Repeat at each depth. Each directory holds the named report, replacing the source suffix `.spec.md` with `.spec-report.md`. Place ordinary subject reports in the appropriate collection under their owner. Give locally authored specifications for other systems separate collections such as `requirements-for-other-systems/`. Disambiguate competing destinations deterministically within a collection. Leave unrelated addresses alone.

List populated collections inline or provide a standalone index beside the owner's report, such as `requirements.md` beside `requirements/`. Omit empty indexes.

Open the same requirement from its feature and the system’s Requirements directory. Both routes arrive at its canonical page or passage. Breadcrumbs on subjects and collections lead through the owners in order. The final subject breadcrumb opens its collection, using the relevant section when it lives on a system or component page. Collection citations follow the same rule.

Offer links to each named extension of a use case with several extensions. Provide the same navigation for concept actions and quality model attributes.

## Rationale

The clerk starts with a feature. An implementer may know only the promise. Both need the same decision.

## Supports

[Less time finding the governing source](../jobs/interpret-requirements.job.spec.md#less-time-finding-the-governing-source) and [Fewer missed obligations](../jobs/interpret-requirements.job.spec.md#fewer-missed-obligations).

## Related specifications

[Reading order](report-layout.requirement.spec.md), [directory membership](report-directories.requirement.spec.md), [preserved meaning](preserve-meaning.requirement.spec.md) and [source links](editable-sources.requirement.spec.md) govern the pages along the way. A [project check](report-freshness.requirement.spec.md) detects drift.
