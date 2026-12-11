---
generated_by: dotspec
type: job-spec-report
source: "../../specs/jobs/manage-requirements.job.spec.md#change-a-product-without-losing-existing-commitments"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Jobs](<../dotspec.system.spec-report.md#jobs>)

# Change a product without losing existing commitments

## Job

Identify what a proposal affects and agree with the people who rely on the product about which promises to revise and which to keep.

## Performer

A [contributor](<../dotspec.system.spec-report.md#contributor>) responsible for keeping the product’s commitments current.

## Situation

The hotel wants the desk to offer to check another room when it declines a request. Someone suggests reusing the process for moving a guest to a different room. That process can release a reservation. Whose room would it release here?

## Supports

[Preserve commitments through change](<../goals.md#preserve-commitments-through-change>).

## Steps

### Establish what holds today

<!-- dotspec-doc {"type":"job-step-spec-report","documents":"../../specs/jobs/manage-requirements.job.spec.md#establish-what-holds-today"} -->

Find the current policy for declining a request, who depends on it and the reason for protecting the confirmed reservation. Check that the policy applies to the version we are changing.

**Applies here**

- [Less time finding affected decisions](<#less-time-finding-affected-decisions>)

### Follow the consequences

<!-- dotspec-doc {"type":"job-step-spec-report","documents":"../../specs/jobs/manage-requirements.job.spec.md#follow-the-consequences"} -->

Identify the other situations that rely on that policy. Compare a second guest asking for a room with the original guest asking to move. Find out who can authorize a release in each case.

**Applies here**

- [Fewer overlooked dependencies](<#fewer-overlooked-dependencies>)
- [Less time finding affected decisions](<#less-time-finding-affected-decisions>)

### Decide what changes

<!-- dotspec-doc {"type":"job-step-spec-report","documents":"../../specs/jobs/manage-requirements.job.spec.md#decide-what-changes"} -->

Review the proposal with the clerk. Offering to look for another room changes the response to the second guest. The first guest keeps the original reservation. If we replace the booking software, both commitments still apply.

**Applies here**

- [Fewer overlooked dependencies](<#fewer-overlooked-dependencies>)

### Bring the affected work into agreement

<!-- dotspec-doc {"type":"job-step-spec-report","documents":"../../specs/jobs/manage-requirements.job.spec.md#bring-the-affected-work-into-agreement"} -->

Revise the decision where it is made. Check the other instructions and examples that rely on it. Make the revised agreement and any unresolved effects available to implementers and reviewers.

**Applies here**

- [Less work based on superseded decisions](<#less-work-based-on-superseded-decisions>)

## Outcomes

### Less time finding affected decisions

<!-- dotspec-doc {"type":"desired-outcome-spec-report","documents":"../../specs/jobs/manage-requirements.job.spec.md#less-time-finding-affected-decisions"} -->

Reduce the time it takes to locate the current commitments that a proposed change could affect.

**Supported by**

- [Diagnostic severity is available without styling](<../requirements/diagnostic-severity.requirement.spec-report.md>)
- [Discover specification sources](<../use-cases/discover-specification-sources.use-case.spec-report.md>)
- [Find direct references to a source](<../requirements/find-direct-references-to-a-source.requirement.spec-report.md>)
- [Follow declared relationships in both directions](<../requirements/follow-declared-relationships-in-both-directions.requirement.spec-report.md>)
- [Identify commitments affected by a change](<../use-cases/trace-change.use-case.spec-report.md>)
- [Locate the reference that needs correction](<../requirements/locate-the-reference-that-needs-correction.requirement.spec-report.md>)
- [Requirements traceability](<../features/requirements-traceability.feature.spec-report.md>)

#### Applies to

[Establish what holds today](<#establish-what-holds-today>) and [Follow the consequences](<#follow-the-consequences>).

### Fewer overlooked dependencies

<!-- dotspec-doc {"type":"desired-outcome-spec-report","documents":"../../specs/jobs/manage-requirements.job.spec.md#fewer-overlooked-dependencies"} -->

Reduce the chance that a change breaks a promise in another situation that relies on the same decision.

**Supported by**

- [Continue checking after a structural error](<../requirements/continue-after-invalid-spec.requirement.spec-report.md>)
- [Export a specification snapshot](<../use-cases/export-specification-model.use-case.spec-report.md>)
- [Find direct references to a source](<../requirements/find-direct-references-to-a-source.requirement.spec-report.md>)
- [Follow declared relationships in both directions](<../requirements/follow-declared-relationships-in-both-directions.requirement.spec-report.md>)
- [Identify commitments affected by a change](<../use-cases/trace-change.use-case.spec-report.md>)
- [Isolate specification projects in a workspace](<../requirements/isolate-specification-projects-in-a-workspace.requirement.spec-report.md>)
- [List the subjects that apply to each part](<../requirements/list-the-subjects-that-apply-to-each-part.requirement.spec-report.md>)
- [Model export](<../features/model-export.feature.spec-report.md>)
- [Requirements traceability](<../features/requirements-traceability.feature.spec-report.md>)
- [Resolve references to files and definitions](<../requirements/resolve-references-to-files-and-definitions.requirement.spec-report.md>)
- [Show the parts and interactions of a system](<../requirements/show-the-parts-and-interactions-of-a-system.requirement.spec-report.md>)
- [Specification checks](<../features/specification-checks.feature.spec-report.md>)

#### Applies to

[Follow the consequences](<#follow-the-consequences>) and [Decide what changes](<#decide-what-changes>).

### Less work based on superseded decisions

<!-- dotspec-doc {"type":"desired-outcome-spec-report","documents":"../../specs/jobs/manage-requirements.job.spec.md#less-work-based-on-superseded-decisions"} -->

Reduce the chance that someone implements or reviews the change using an agreement the team has replaced.

**Supported by**

- [Build the generated specification](<../use-cases/build-generated-specification.use-case.spec-report.md>)
- [Direct coding agents to the current specification](<../requirements/direct-coding-agents-to-the-current-specification.requirement.spec-report.md>)
- [Get faster feedback on one edited requirement](<../requirements/get-faster-feedback-on-one-edited-requirement.requirement.spec-report.md>)
- [Identify outdated specification reports](<../requirements/identify-outdated-specification-reports.requirement.spec-report.md>)
- [Inspection preserves source material](<../requirements/inspection-preserves-source.requirement.spec-report.md>)
- [Locate the editable source of a passage](<../requirements/locate-the-editable-source-of-a-passage.requirement.spec-report.md>)
- [Reject initialization at an existing target](<../requirements/reject-existing-target.requirement.spec-report.md>)
- [Resolve specification problems](<../use-cases/resolve-findings.use-case.spec-report.md>)
- [Specification checks](<../features/specification-checks.feature.spec-report.md>)

#### Applies to

[Bring the affected work into agreement](<#bring-the-affected-work-into-agreement>).

## Evidence

The [proposed offer](<../../docs/cli-handbook/guides/build-your-first-specification.md#change-the-requirement>) is a worked example. The risk of releasing a reservation is hypothetical. Ask a maintainer about the last change that surprised another team. Which earlier decision mattered, and how did they find it?

---

[View source](<../../specs/jobs/manage-requirements.job.spec.md#change-a-product-without-losing-existing-commitments>)
