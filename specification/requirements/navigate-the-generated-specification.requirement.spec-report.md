---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/generated-specification.requirement.spec.md#navigate-the-generated-specification"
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

Publish beside the project manifest under `specification/`. Announce `<system>.system.spec-report.md` in that directory for the [local root](<identify-one-local-root-system.requirement.spec-report.md>), using the system source stem even when the project has a different name. Adding references, independently managed projects, subsystems or external obligations preserves that entry point. Only a publication with no local system uses `<project>.project.spec-index.md` to reach the available collections.

Place each immediate subsystem in `systems/<name>/` and each component in `components/<name>/` under its architectural parent. Repeat at each depth. Each directory holds the named report, replacing the source suffix `.spec.md` with `.spec-report.md`. Place ordinary subject reports in the appropriate collection under their owner. Give locally authored specifications for other systems separate collections such as `requirements-for-other-systems/`. Disambiguate competing destinations deterministically within a collection. Leave unrelated addresses alone.

List populated collections inline or provide a standalone index beside the owner's report, such as `requirements.md` beside `requirements/`. Omit empty indexes.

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

- [Keep same-named components and their requirements distinct](<../../internal/cli/build_test.go#L1259>)
- [Follow a promise from feature and system indexes](<../../scripts/check-example/check.py>)
- [Check rendered source attribution and routes](<../../internal/specdoc/files_test.go#L46>)
- [Follow a nested system and component hierarchy](<../../internal/cli/build_test.go#L1130>)
- [Keep external obligations distinct from local obligations](<../../internal/cli/product_test.go#L172>)
- [Keep distinct reports for systems with the same source filename](<../../internal/cli/build_test.go#L1201>)
- [Read a reference-only catalog](<../../internal/cli/product_test.go#L127>)

---

[View source](<../../specs/requirements/generated-specification.requirement.spec.md#navigate-the-generated-specification>)
