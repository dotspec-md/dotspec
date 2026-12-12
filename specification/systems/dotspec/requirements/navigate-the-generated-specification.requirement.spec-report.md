---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/generated-specification.requirement.spec.md#navigate-the-generated-specification"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Navigate the generated specification

## Statement

Publish a deterministic Markdown specification with one entry point. A reader must be able to reach every generated page, choose a subject from its authored preview and open the same promise through any directory that includes it.

## Applies to

**Targets:** [Report publisher](<../components/report-publisher/report-publisher.component.spec-report.md>).

### Conditions

Whole-project builds with reporting enabled. The default is enabled. A project can opt out with `build.enabled` set to `false`.

## Criterion

Each root system has one overview at `specification/systems/<name>/<name>.system.spec-report.md`. Adding another root with a different name preserves the original report's address. If two systems have the same source filename, distinguish their directories deterministically and preserve the address of the system initialized at the project root. System and component reports replace the source suffix `.spec.md` with `.spec-report.md`. Standalone collections sit beside the owner’s report and use plural names such as `goals.md`. Omit empty indexes.

For one root system, announce its report. For multiple root systems, external-system specifications or a reference-only catalog, announce `specification/<project>.project.spec-index.md`. This index links directly to each root system and to any project-level collections. Rebuilding retires the index when the project again has a single system and no external-system specifications.

Open the same requirement from its feature and the system’s Requirements directory. Both routes arrive at its canonical page or passage. Breadcrumbs on subjects and collections lead through the owners in order. The final subject breadcrumb opens its collection, using the relevant section when it lives on a system or component page. Collection citations follow the same rule.

Offer links to each named extension of a use case with several extensions. Provide the same navigation for concept actions and quality model attributes.

## Rationale

The clerk starts with a feature. An implementer may know only the promise. Both need the same decision.

## Supports

[Less time finding the governing source](<../jobs/work-out-which-behavior-to-implement.job.spec-report.md#less-time-finding-the-governing-source>) and [Fewer missed obligations](<../jobs/work-out-which-behavior-to-implement.job.spec-report.md#fewer-missed-obligations>).

## Related specifications

[Reading order](<orient-readers-on-a-specification-page.requirement.spec-report.md>), [directory membership](<list-the-subjects-that-apply-to-each-part.requirement.spec-report.md>), [preserved meaning](<preserve-the-meaning-of-a-published-requirement.requirement.spec-report.md>) and [source links](<locate-the-editable-source-of-a-passage.requirement.spec-report.md>) govern the pages along the way. A [project check](<identify-outdated-specification-reports.requirement.spec-report.md>) detects drift.

**Feature**

- [Specification reports](<../features/specification-reports.feature.spec-report.md>)

**Quality attribute**

- [Repeatability](<../quality/reliability/repeatability/repeatability.quality-attribute.spec-report.md>)
- [Usability](<../quality/usability/usability.quality-attribute.spec-report.md>)

## Verification

- [Follow a promise from feature and system indexes](<../../../../scripts/check-example/check.py>)
- [Check rendered source attribution and routes](<../../../../internal/specdoc/files_test.go#L52>)
- [Generate a specification with multiple roots](<../../../../internal/cli/build_test.go#L74>)
- [Keep distinct reports for systems with the same source filename](<../../../../internal/cli/build_test.go#L119>)
- [Read a reference-only catalog](<../../../../internal/cli/product_test.go#L126>)

---

[View source](<../../../../specs/requirements/generated-specification.requirement.spec.md#navigate-the-generated-specification>)
