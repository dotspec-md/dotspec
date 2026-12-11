---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/quality/performance/responsiveness/focused-feedback.requirement.spec.md#get-faster-feedback-on-one-edited-requirement"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Get faster feedback on one edited requirement

## Statement

A contributor must receive a completed focused check of the task search requirement sooner than a check of the entire example under the comparison below.

## Applies to

**Targets:** [Command line adapter](<../components/command-line-adapter/command-line-adapter.component.spec-report.md>).

### Conditions

Use the same local executable, machine and cleanly checking To-do project with current reports on a local disk. Run the commands serially with JSON output and no concurrent builds. The focused check selects the task search requirement. The whole-project check includes the generated specification.

## Criterion

### Measure

After warming each command once, collect ten pairs, alternating which runs first. Measure elapsed time from process launch through receipt of the complete output. Confirm successful completion and the expected report scope before using a sample. Compare the median for each command.

### Target

The median elapsed time for the focused check is lower than the median for the project. This relative target applies to the stated workload. Record both medians and the operating environment so changes in absolute time remain visible.

## Rationale

A contributor can try a correction and inspect the result before paying the cost of checking every report. The team still needs a whole-project check before sharing the change.

## Evidence

After building the CLI, run `python3 scripts/check-example/responsiveness.py` at the repository root. The measurement includes process startup and output transfer. A comparison on a shared runner with other tests active would confound the two workloads.

## Supports

[Less work based on superseded decisions](<../jobs/manage-requirements.job.spec-report.md#less-work-based-on-superseded-decisions>).

## Verification

- [Compare focused and full checks in To-do](<../../scripts/check-example/responsiveness.py#L30>)

## Related specifications

**Feature**

- [Specification checks](<../features/specification-checks.feature.spec-report.md>)

**Quality attribute**

- [Responsiveness](<../quality/performance/responsiveness/responsiveness.quality-attribute.spec-report.md>)

---

[View source](<../../specs/quality/performance/responsiveness/focused-feedback.requirement.spec.md#get-faster-feedback-on-one-edited-requirement>)
