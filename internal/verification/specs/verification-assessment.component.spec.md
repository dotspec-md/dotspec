---
type: component-spec
---
# Verification assessment

## Description

Compares observations with the requested revision and conditions for each procedure that checks a promise.

## Part of

[dotspec](../../../specs/dotspec.system.spec.md).

## Responsibilities

Identify which observations [apply to the selected revision](../../../specs/requirements/match-observations.requirement.spec.md). Keep every result available, even when two runs disagree. Indicate a missing result for each declared procedure with no match in the selected assessment. A check of the reply to the second guest cannot establish what happened to the first reservation.

## Domain responsibilities

Match observations to [the promise and procedure they actually checked](../../../specs/domains/requirements-verification.domain.spec.md). Preserve disagreements and show which procedures still lack a result.

## Boundary

An evidence producer runs the checks. The reviewer decides what to conclude. The [assessment](../../../specs/concepts/verification-assessment.concept.spec.md) supplies the observations and their applicability.

## Interacts with

Use the [Specification model](../../model/specs/specification-model.component.spec.md) to identify declared procedures and native suites by their project-relative addresses.

## Contracts

[Verification observations](../../../specs/dotspec.system.spec.md#verification-observations) describe the selection and individual runs.

## Implementation

The [evidence reader](../evidence.go) validates the input. The [comparison](../assessment.go) groups results by subject and procedure before any report is rendered.
