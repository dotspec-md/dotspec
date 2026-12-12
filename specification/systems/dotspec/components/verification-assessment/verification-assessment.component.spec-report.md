---
generated_by: dotspec
type: component-spec-report
source: "../../../../../internal/verification/specs/verification-assessment.component.spec.md#verification-assessment"
---
[dotspec](<../../dotspec.system.spec-report.md>) › [Components](<../../dotspec.system.spec-report.md#components>)

# Verification assessment

Compares observations with the requested revision and conditions for each procedure that checks a promise.

<details>
<summary>On this page</summary>

**Context**\
[Responsibilities](<#responsibilities>) · [Domain responsibilities](<#domain-responsibilities>) · [Scope](<#scope>)

**Design**\
[Architecture](<#architecture>) · [Contracts](<#contracts>)

[Implementation](<#implementation>)

</details>

<details>
<summary>Browse specifications</summary>

- [Requirements](<requirements.md>)

</details>

## Responsibilities

Identify which observations [apply to the selected revision](<../../requirements/distinguish-applicable-verification-results.requirement.spec-report.md>). Keep every result available, even when two runs disagree. Indicate a missing result for each declared procedure with no match in the selected assessment. A check of the reply to the second guest cannot establish what happened to the first reservation.

## Domain responsibilities

Match observations to [the promise and procedure they actually checked](<../../domains/requirements-verification.domain.spec-report.md>). Preserve disagreements and show which procedures still lack a result.

## Scope

### Boundary

An evidence producer runs the checks. The reviewer decides what to conclude. The [assessment](<../../concepts/verification-assessment.concept.spec-report.md>) supplies the observations and their applicability.

## Architecture

### Part of

[dotspec](<../../dotspec.system.spec-report.md>).

### Component context

```mermaid
flowchart LR
    owner["Verification assessment"]
    owner ---|interacts with| n1["Specification model"]
```

### Interactions

Use the [Specification model](<../specification-model/specification-model.component.spec-report.md>) to identify declared procedures and native suites by their project-relative addresses.

## Contracts

[Verification observations](<../../interfaces/verification-observations.interface.spec-report.md>) describe the selection and individual runs.

## Implementation

The [evidence reader](<../../../../../internal/verification/evidence.go>) validates the input. The [comparison](<../../../../../internal/verification/assessment.go>) groups results by subject and procedure before any report is rendered.

---

[View source](<../../../../../internal/verification/specs/verification-assessment.component.spec.md#verification-assessment>)
