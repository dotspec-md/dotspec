---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/response-time.requirement.spec.md#capture-a-task-and-open-today-promptly"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Requirements](<../personal-task-list.system.spec-report.md#requirements>)

# Capture a task and open Today promptly

## Statement

On the reference local workload, Inbox must show an acknowledged title and Today must become usable within their respective response-time budgets.

## Applies to

**Targets:** [Task list forms](<../interfaces/task-list-forms.interface.spec-report.md>).

### Conditions

One owner, one running service, local storage and loopback HTTP. The reference machine is an Apple M4 Pro running macOS 27.2.1 with headless Google Chrome 159 at 1280 × 800. Start with 200 tasks, including 20 in Inbox, ten selected for today and five suggestions, and one calendar appointment. The [browser procedure](<../../../../tests/quality-walkthrough.md#browser-checks-and-timing>) reproduces the workload.

## Criterion

### Measure

Measure capture from the browser’s submit event until the returned Inbox displays the new title. Measure opening Today from activation of its navigation link until a chosen task’s Remove from Today control is enabled. At each endpoint allow a paint opportunity before reading the browser clock. Discard five warm-up pairs and calculate the nearest-rank 95th percentile of 30 observations for each interaction separately.

### Target

On the reference configuration, p95 must be at most 150 ms for capture and 125 ms for opening Today. These initial regression budgets allow roughly twice the observed time on the reference workload. Rebaseline when the browser, workload or reference machine changes.

## Supports

[Less interruption](<../jobs/remember-something-for-later.job.spec-report.md#less-interruption>) and [Less time deciding what still fits](<../jobs/decide-what-i-can-get-done-today.job.spec-report.md#less-time-deciding-what-still-fits>).

## Rationale

A slow acknowledgement leaves the owner wondering whether the task was saved. A slow plan delays the decision about what to do next. Timing each interaction separately exposes either regression.

## Evidence

On 2026-12-11 two runs of the [browser procedure](<../../../../tests/browser_quality.py#L142>) on the reference machine with Chrome 159.0.8154.58 measured 84 and 83 ms p95 for capture and 66 and 68 ms p95 for opening Today. Each measurement covers 30 observations after warm-up. Both runs met the budgets with the revised forms, deadline controls and list navigation.

## Verification

- [Measure capture and opening Today in Chrome](<../../../../tests/browser_quality.py#L142>)

## Related specifications

**Feature**

- [Quick capture](<../features/quick-capture.feature.spec-report.md>)
- [Today’s plan](<../features/today-s-plan.feature.spec-report.md>)

**Quality attribute**

- [Responsiveness](<../quality/responsiveness/responsiveness.quality-attribute.spec-report.md>)

---

[View source](<../../../../specs/requirements/response-time.requirement.spec.md#capture-a-task-and-open-today-promptly>)
