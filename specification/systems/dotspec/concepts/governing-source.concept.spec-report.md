---
generated_by: dotspec
type: concept-spec-report
source: "../../../../specs/concepts/governing-source.concept.spec.md#governing-source"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Concepts](<../dotspec.system.spec-report.md#concepts>)

# Governing source

## Purpose

Tell an implementer which account of a decision the team maintains as authoritative.

## State

A decision can live in its authored Markdown or in a named native definition. A native declaration associates a subject with a name, the category it defines and a source address. Each citation and each procedure has its own role, even when they point at the same file.

## Actions

[Declare authority](<#declare-authority>) · [Consult the decision](<#consult-the-decision>) · [Change authority](<#change-authority>)

### Declare authority

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/governing-source.concept.spec.md#declare-authority"} -->

Record the promise in Markdown or name the contract, model, case or suite that defines it.

### Consult the decision

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/governing-source.concept.spec.md#consult-the-decision"} -->

Open the declared file or definition. A declaration of a whole suite covers its cases as the suite evolves.

### Change authority

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/governing-source.concept.spec.md#change-authority"} -->

Revise the declaration when the team moves the decision. Check references to the former address and review any procedures that still rely on it.

## Operational principles

The hotel moves its cancellation policy into a suite of examples. A maintainer adds a case for a late cancellation there. Readers following the suite see the new case without an edit to the feature. Adding a screenshot beside the declaration helps explain the interaction while leaving the suite in charge of the policy.

## Related specifications

[Locate an executable specification](<../use-cases/locate-executable-specification.use-case.spec-report.md>) uses the [source catalog](<../requirements/identify-the-governing-source-of-a-decision.requirement.spec-report.md>) and [reference roles](<../requirements/distinguish-governing-sources-from-contextual-references.requirement.spec-report.md>).

---

[View source](<../../../../specs/concepts/governing-source.concept.spec.md#governing-source>)
