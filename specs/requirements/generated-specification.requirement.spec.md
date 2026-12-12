---
type: requirement-spec
quality_attributes: [usability, repeatability]
verification:
  - name: Follow a promise from feature and system indexes
    source: ../../scripts/check-example/check.py
  - name: Check rendered source attribution and routes
    source: ../../internal/specdoc/files_test.go#TestCheckRenderedSourceAndRoutes
  - name: Generate a specification with multiple roots
    source: ../../internal/cli/build_test.go#TestGeneratedSpecificationMultipleRoots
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

Each root system has one overview at `specification/systems/<name>/<name>.system.spec-report.md`. Adding another root with a different name preserves the original report's address. If two systems have the same source filename, distinguish their directories deterministically and preserve the address of the system initialized at the project root. System and component reports replace the source suffix `.spec.md` with `.spec-report.md`. Standalone collections sit beside the owner’s report and use plural names such as `goals.md`. Omit empty indexes.

For one root system, announce its report. For multiple root systems, external-system specifications or a reference-only catalog, announce `specification/<project>.project.spec-index.md`. This index links directly to each root system and to any project-level collections. Rebuilding retires the index when the project again has a single system and no external-system specifications.

Open the same requirement from its feature and the system’s Requirements directory. Both routes arrive at its canonical page or passage. Breadcrumbs on subjects and collections lead through the owners in order. The final subject breadcrumb opens its collection, using the relevant section when it lives on a system or component page. Collection citations follow the same rule.

Offer links to each named extension of a use case with several extensions. Provide the same navigation for concept actions and quality model attributes.

## Rationale

The clerk starts with a feature. An implementer may know only the promise. Both need the same decision.

## Supports

[Less time finding the governing source](../jobs/interpret-requirements.job.spec.md#less-time-finding-the-governing-source) and [Fewer missed obligations](../jobs/interpret-requirements.job.spec.md#fewer-missed-obligations).

## Related specifications

[Reading order](report-layout.requirement.spec.md), [directory membership](report-directories.requirement.spec.md), [preserved meaning](preserve-meaning.requirement.spec.md) and [source links](editable-sources.requirement.spec.md) govern the pages along the way. A [project check](report-freshness.requirement.spec.md) detects drift.
